package shaman

import (
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var windfuryTotemRank = spellData.WindfuryTotem.Highest()

// Strength of Earth's rank 4 and Grace of Air's rank 2 are the last ranks the trainer teaches. The Tablet of
// Strength of Earth Totem V and Tablet of Grace of Air Totem III books teach the ranks above them.
var strengthOfEarthTotemRanks = []*spelldata.Spell{spellData.StrengthOfEarthTotem.Trained().Highest(), spellData.StrengthOfEarthTotem.BookRank()}
var graceOfAirTotemRanks = []*spelldata.Spell{spellData.GraceOfAirTotem.Trained().Highest(), spellData.GraceOfAirTotem.BookRank()}

var manaSpringTotemRank = spellData.ManaSpringTotem.Highest()
var flametongueTotemRank = spellData.FlametongueTotem.Highest()
var frostResistanceTotemRank = spellData.FrostResistanceTotem.Highest()
var stoneskinTotemRank = spellData.StoneskinTotem.Highest()
var windwallTotemRank = spellData.WindwallTotem.Highest()
var groundingTotemRank = spellData.GroundingTotem.Highest()

// A totem's cast: the spell's cost, GCD and cooldown, and nothing it hits.
func (shaman *Shaman) newTotemSpellConfig(rank *spelldata.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&shaman.Unit, rank, spelldata.Flags(core.SpellFlagAPL|SpellFlagShamanSpell|SpellFlagInstant))
	config.ProcMask = core.ProcMaskEmpty
	return config
}

// Stands a totem in its element's slot for the totem spell's duration, taking down the one there. The hits around the
// fire totem move to a new fire totem's spot after the old one is down, since Magma Totem can pulse as it goes.
func (shaman *Shaman) dropTotem(sim *core.Simulation, slot int, totem *core.Spell, duration time.Duration) {
	aura := totem.RelatedSelfBuff
	if current := shaman.TotemSpells[slot]; current != nil && current.RelatedSelfBuff != aura {
		current.RelatedSelfBuff.Deactivate(sim)
	}
	if slot == FireTotem {
		for _, area := range shaman.fireTotemAreas {
			area.LayArea()
		}
	}
	shaman.TotemSpells[slot] = totem
	shaman.TotemExpirations[slot] = sim.CurrentTime + duration
	aura.Activate(sim)
}

// Whether no water totem with a cooldown stands. Autocast would take it down before its time.
func (shaman *Shaman) waterSlotOpenToAutocast(_ *core.Simulation, _ *core.Character) bool {
	standing := shaman.TotemSpells[WaterTotem]
	return standing == nil || !standing.Flags.Matches(core.SpellFlagMCD) || !standing.RelatedSelfBuff.IsActive()
}

var totemicRecallRank = spellData.TotemicRecall.Highest()

// Takes down every totem the shaman has standing and returns the spell's share of their base mana
// costs, the costs before any talent lowers them.
func (shaman *Shaman) registerTotemicRecallSpell() {
	share := totemicRecallRank.EffectN(1).Percent()
	manaMetrics := shaman.NewManaMetrics(core.ActionID{SpellID: totemicRecallRank.ID})

	config := shaman.newTotemSpellConfig(totemicRecallRank)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		var baseCosts int32
		for slot, totem := range shaman.TotemSpells {
			if totem == nil || !totem.RelatedSelfBuff.IsActive() {
				continue
			}
			aura := totem.RelatedSelfBuff
			if totem.Cost != nil { // Enamored Water Spirit's totem costs nothing.
				baseCosts += totem.Cost.BaseCost
			}
			aura.Deactivate(sim)
			shaman.TotemExpirations[slot] = sim.CurrentTime
		}
		shaman.AddMana(sim, float64(baseCosts)*share, manaMetrics)
	}

	shaman.RegisterSpell(config)
}

// A totem the sim models as the buff it gives its caster, lasting as long as the totem stands.
func (shaman *Shaman) registerBuffTotem(rank *spelldata.Spell, slot int, buff *core.Aura) *core.Spell {
	duration := rank.Duration()
	buff.Duration = duration

	config := shaman.newTotemSpellConfig(rank)
	config.ClassSpellMask = SpellMaskBasicTotem
	config.RelatedSelfBuff = buff
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.dropTotem(sim, slot, spell, duration)
	}

	return shaman.RegisterSpell(config)
}

// The proc is core/buffs', shared with the raid buff of the same totem.
func (shaman *Shaman) registerWeaponTotem(rank *spelldata.Spell, slot int, category string, priority float64, procTrigger *core.Aura) *core.Spell {
	duration := rank.Duration()

	totemAura := shaman.RegisterAura(core.Aura{
		Label:    rank.Name + " (Self)",
		ActionID: core.ActionID{SpellID: rank.ID},
		Duration: duration,
	})
	totemAura.NewExclusiveEffect(category, false, core.ExclusiveEffect{
		Priority: priority,
		OnGain: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Activate(sim)
		},
		OnExpire: func(_ *core.ExclusiveEffect, sim *core.Simulation) {
			procTrigger.Deactivate(sim)
		},
	})

	config := shaman.newTotemSpellConfig(rank)
	config.ClassSpellMask = SpellMaskBasicTotem
	config.RelatedSelfBuff = totemAura
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		shaman.dropTotem(sim, slot, spell, duration)
	}
	return shaman.RegisterSpell(config)
}

// The totem spells already carry Improved Weapon Totems, so nothing applies the talent.
func (shaman *Shaman) registerWindfuryTotemSpell() {
	shaman.WindfuryTotem = shaman.registerWeaponTotem(windfuryTotemRank, AirTotem, buffs.WindfuryTotemCategory,
		buffs.WindfuryTotemPriority(), buffs.NewWindfuryTotemProcTrigger(&shaman.Character))
	buffs.HoldOverWindfuryTotemRivals(shaman.WindfuryTotem.RelatedSelfBuff)
}

// Under a standing Windfury Totem, Flametongue Totem's proc does nothing.
func (shaman *Shaman) registerFlametongueTotemSpell() {
	shaman.FlametongueTotem = shaman.registerWeaponTotem(flametongueTotemRank, FireTotem, buffs.FlametongueTotemCategory,
		buffs.FlametongueTotemPriority(), buffs.NewFlametongueTotemProcTrigger(&shaman.Character))
}

func (shaman *Shaman) registerStrengthOfEarthTotemSpell() {
	// The totem spells already carry Enhancing Totems, so nothing applies the talent.
	for _, rank := range strengthOfEarthTotemRanks {
		shaman.registerBuffTotem(rank, EarthTotem,
			buffs.NewSpellDataStrengthOfEarthTotemRankAura(&shaman.Unit, spellData.StrengthOfEarthTotemTriggered.Rank(rank.RankNumber())))
	}
}

func (shaman *Shaman) registerGraceOfAirTotemSpell() {
	for _, rank := range graceOfAirTotemRanks {
		shaman.registerBuffTotem(rank, AirTotem,
			buffs.NewSpellDataGraceOfAirTotemRankAura(&shaman.Unit, spellData.GraceOfAirTotemTriggered.Rank(rank.RankNumber())))
	}
}

// The aura reads Restorative Totems' first effect, the Mana Spring share, from the talent points.
func (shaman *Shaman) registerManaSpringTotemSpell() {
	shaman.registerBuffTotem(manaSpringTotemRank, WaterTotem,
		buffs.NewSpellDataManaSpringTotemAura(&shaman.Unit, true, shaman.Talents.RestorativeTotems))
}

// A fire totem, so it stands in the slot Fire Nova radiates from.
func (shaman *Shaman) registerFrostResistanceTotemSpell() {
	shaman.registerBuffTotem(frostResistanceTotemRank, FireTotem,
		buffs.NewSpellDataFrostResistanceTotemAura(&shaman.Unit, true, 0))
}

// The aura reads Guardian Totems' first effect, the raise to the damage taken off, from the talent points.
func (shaman *Shaman) registerStoneskinTotemSpell() {
	shaman.registerBuffTotem(stoneskinTotemRank, EarthTotem,
		buffs.NewSpellDataStoneskinTotemAura(&shaman.Unit, true, shaman.Talents.GuardianTotems))
}

// No raid buff carries Windwall, so the aura is the rank's own.
func (shaman *Shaman) registerWindwallTotemSpell() {
	windwall := spellData.WindwallTotemTriggered.Rank(windwallTotemRank.RankNumber())
	aura := spelldata.RegisterBuff(&shaman.Character, windwall,
		spelldata.SkipAuras(dbcenums.A_MOD_DAMAGE_PERCENT_TAKEN), // No amount in game files, so it is left out as Stoneskin's is.
		spelldata.ScaledBy(spellData.GuardianTotems.Rank(shaman.Talents.GuardianTotems).EffectN(1)))

	shaman.registerBuffTotem(windwallTotemRank, AirTotem, aura)
}

// While the totem stands, the next harmful spell an enemy casts on the shaman alone lands on the totem, whose
// health does not outlast a spell that deals damage. The spell never reaches the shaman, so the modifier runs ahead
// of the absorb shields. The tooltip's "Will not redirect area of effect spells" lets through a spell that hits an
// area, as Onyxia's Flame Breath and Wing Buffet do.
//
// TODO: Verify in game that the totem redirects from the moment it is summoned. Its passive's first pulse comes
// a period later.
// TODO: A proc on a hit taken still sees the grounded spell, Water Shield's among them, as with a spell Ice Block
// takes.
func (shaman *Shaman) registerGroundingTotemSpell() {
	totem := shaman.RegisterAura(spelldata.AuraConfig(groundingTotemRank))

	shaman.AddDynamicDamageTakenModifierFirst(func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, isPeriodic bool) {
		if !totem.IsActive() || isPeriodic || spell.DefenseType != core.DefenseTypeMagic || !spell.Unit.IsOpponent(&shaman.Unit) {
			return
		}
		if row := spelldata.Find(spell.ActionID.SpellID); row != nil && slices.ContainsFunc(row.Effects, func(e spelldata.Effect) bool { return e.HitsAnArea() }) {
			return
		}
		result.Damage = 0
		totem.Deactivate(sim)
		shaman.TotemExpirations[AirTotem] = sim.CurrentTime
	})

	shaman.registerBuffTotem(groundingTotemRank, AirTotem, totem)
}
