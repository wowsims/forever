package paladin

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Only one seal is up at a time.
const SealCategory = "PaladinSeal"

// A white swing, with a Windfury Totem hit as one more swing: what Seal of Command, Seal of Fury
// and Seal of Righteousness fire off (EV-0002), and what refreshes the judgement debuffs (EV-0117).
// Seal of Light and Seal of Wisdom hear melee abilities through their spells, the Windfury Totem hit among them.
const swingMask = core.ProcMaskMeleeWhiteHit | core.ProcMaskMeleeMHSpecial

func hearsSwing(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
	return spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) || buffs.IsWindfuryTotemStrike(spell)
}

// One rank of one seal.
type sealConfig struct {
	rank      *spelldata.Spell
	classMask int64
	spell     *core.Spell
	aura      *core.Aura
	judgement *core.Spell

	// Unsealed Wrath: the Echo that stores this seal (0 for the seals none stores), and what one
	// stored copy does to the target when it is used, with the seal's own chance (nil where the
	// seal's effect has no place in the sim).
	echoID int32
	echo   func(sim *core.Simulation, target *core.Unit)
}

// The Echoes Unsealed Wrath stores, one per seal.
const (
	echoOfCommandID       = 1311703
	echoOfFuryID          = 1311701
	echoOfRighteousnessID = 1311704
	echoOfJusticeID       = 1311705
	echoOfLightID         = 1328198
	echoOfWisdomID        = 1328206
)

// Unsealed Wrath: the copy of a seal's hit that a used Echo casts.
func (paladin *Paladin) registerEchoHit(config core.SpellConfig, echoID int32) *core.Spell {
	if !paladin.Talents.UnsealedWrath {
		return nil
	}
	config.ActionID = config.ActionID.WithTag(echoID)
	return paladin.RegisterSpell(config)
}

// One Echo: its spell id, its aura on the paladin, and the seal rank whose effect it holds.
type sealEcho struct {
	id   int32
	aura *core.Aura
	seal *sealConfig
}

// The seal spells as the game files state them. Seal of Command is a talent and registers from
// registerTalentSpells.
var (
	SealOfRighteousnessRankMap = spellData.SealOfRighteousness
	SealOfCommandRankMap       = spellData.SealOfCommand
	SealOfLightRankMap         = spellData.SealOfLight
	SealOfWisdomRankMap        = spellData.SealOfWisdom
	SealOfTheCrusaderRankMap   = spellData.SealOfTheCrusader
	SealOfFuryRankMap          = spellData.SealOfFury
)

func (paladin *Paladin) registerSeals() {
	paladin.lastJudgements = make(core.AuraArray, len(paladin.Env.AllUnits))
	SealOfRighteousnessRankMap.Each(paladin.registerSealOfRighteousness)
	SealOfLightRankMap.Each(paladin.registerSealOfLight)
	SealOfWisdomRankMap.Each(paladin.registerSealOfWisdom)
	paladin.registerSealOfJustice()
	SealOfTheCrusaderRankMap.Each(paladin.registerSealOfTheCrusader)
	SealOfFuryRankMap.Each(paladin.registerSealOfFury)
}

// Every seal aura joins the seal category, so casting one seal drops the other.
func (paladin *Paladin) makeSealExclusive(aura *core.Aura) *core.Aura {
	aura.NewExclusiveEffect(SealCategory, true, core.ExclusiveEffect{})
	return aura
}

// The castable seal spell: instant, on the GCD, priced as the spell says.
func (paladin *Paladin) registerSealSpell(cfg *sealConfig) *core.Spell {
	config := spelldata.SpellConfig(&paladin.Unit, cfg.rank, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty
	config.ClassSpellMask = cfg.classMask

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		paladin.applySeal(sim, cfg)
	}

	config.RelatedSelfBuff = cfg.aura

	cfg.spell = paladin.RegisterSpell(config)
	return cfg.spell
}

func (paladin *Paladin) applySeal(sim *core.Simulation, cfg *sealConfig) {
	paladin.currentSeal = cfg
	// The seal category drops whatever seal was up. Recasting the same seal refreshes it.
	cfg.aura.Activate(sim)
}

// The seal the paladin is under, if any.
func (paladin *Paladin) activeSeal() *sealConfig {
	if paladin.currentSeal != nil && paladin.currentSeal.aura.IsActive() {
		return paladin.currentSeal
	}
	return nil
}

// A seal's per-hit damage lands a batch window after the swing that fired it, the way the game
// resolves the proc after the melee hit. dealt, if set, runs after the deal.
func (paladin *Paladin) dealAfterBatch(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, dealt func(*core.Simulation, *core.SpellResult)) {
	var deal *pendingDeal
	if n := len(paladin.freeDeals); n > 0 {
		deal = paladin.freeDeals[n-1]
		paladin.freeDeals = paladin.freeDeals[:n-1]
	} else {
		deal = &pendingDeal{}
		deal.pa.OnAction = func(sim *core.Simulation) {
			deal.spell.DealDamage(sim, deal.result)
			if deal.dealt != nil {
				deal.dealt(sim, deal.result)
			}
			paladin.freeDeals = append(paladin.freeDeals, deal)
		}
		deal.cleanUp = func(*core.Simulation) { paladin.freeDeals = append(paladin.freeDeals, deal) }
	}
	deal.spell, deal.result, deal.dealt = spell, result, dealt
	deal.pa.NextActionAt = sim.CurrentTime + core.SpellBatchWindow
	deal.pa.Priority = core.ActionPriorityLow
	deal.pa.CleanUp = deal.cleanUp // Cancel clears it.
	sim.AddPendingAction(&deal.pa)
}

// A seal hit waiting for its deal.
type pendingDeal struct {
	pa      core.PendingAction
	spell   *core.Spell
	result  *core.SpellResult
	dealt   func(*core.Simulation, *core.SpellResult)
	cleanUp func(*core.Simulation)
}

// Runs the action a batch window from now.
func afterBatch(sim *core.Simulation, priority core.ActionPriority, onAction func(*core.Simulation)) {
	sim.RunAt(sim.CurrentTime+core.SpellBatchWindow, priority, onAction)
}

// The judgement debuffs Light, Wisdom, Justice and the Crusader put up.
func (paladin *Paladin) newJudgementAuras(makeAura func(target *core.Unit) *core.Aura) core.AuraArray {
	auras := paladin.NewEnemyAuraArray(makeAura)
	paladin.JudgementAuras = append(paladin.JudgementAuras, auras)
	return auras
}

// A judgement that only puts its debuff up. Its spell is ranged in SpellCategories and Always Hit, so it lands without a
// roll.
func (paladin *Paladin) registerJudgementDebuff(row *spelldata.Spell, classMask int64, auras core.AuraArray) *core.Spell {
	config := spelldata.SpellConfig(&paladin.Unit, row, spelldata.Melee(core.ProcMaskEmpty), spelldata.RemoveFlags(core.SpellFlagAPL))
	config.ClassSpellMask = classMask
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
		paladin.applyJudgement(sim, target, auras)
	}
	config.RelatedAuraArrays = auras.ToMap()
	return paladin.RegisterSpell(config)
}

// Puts up a judgement debuff on the target. Only one judgement per paladin is active at a time, so
// the one this paladin last put on the target fades first, even another rank of the same seal.
func (paladin *Paladin) applyJudgement(sim *core.Simulation, target *core.Unit, judged core.AuraArray) {
	aura := judged.Get(target)
	if last := paladin.lastJudgements.Get(target); last != nil && last != aura {
		last.Deactivate(sim)
	}
	paladin.lastJudgements[target.UnitIndex] = aura
	aura.Activate(sim)
}

// Refreshes every judgement debuff this paladin has on the target.
func (paladin *Paladin) refreshJudgements(sim *core.Simulation, target *core.Unit) {
	for _, auras := range paladin.JudgementAuras {
		if aura := auras.Get(target); aura.IsActive() {
			aura.Refresh(sim)
		}
	}
}

var sealDuration = time.Second * 30
