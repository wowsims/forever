package paladin

import (
	"fmt"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Seal of Fury
// https://www.wowhead.com/forever/spell=20423
//
// Fills the Paladin with divine fury for 30 sec, causing melee attacks to deal an additional 29 Holy
// damage. While a shield is equipped, each attack also grants an absorb shield equal to 100% of the
// Holy damage dealt. Only one Seal can be active on the Paladin at any one time.
//
// Unleashing this Seal's energy causes 126 to 137 Holy damage to an enemy and taunts the target to
// attack you for 3 sec.
func (paladin *Paladin) registerSealOfFury(_ int32, rank *spelldata.Spell) {
	judgementRank := spellData.SealOfFuryTriggered.ByID(int32(rank.EffectN(3).BaseValue()))
	judgementDamage := judgementRank.DamageEffect()
	procRank := rank.Refs()[0]
	procDamage := procRank.DamageEffect()

	if paladin.sealOfFuryTaunt == nil {
		tauntRank := spellData.SealOfFuryTriggered.Rank(3)

		tauntAuras := paladin.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(spelldata.AuraConfig(tauntRank))
		})

		tauntSpellConfig := spelldata.SpellConfig(&paladin.Unit, tauntRank, spelldata.Flags(core.SpellFlagNoOnCastComplete))
		tauntSpellConfig.ProcMask = core.ProcMaskEmpty
		tauntSpellConfig.Cast.DefaultCast.NonEmpty = true
		tauntSpellConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
			if result.Landed() {
				tauntAuras.Get(target).Activate(sim)
			}
			// The outcome is never dealt, so the spell's result goes back to it here.
			spell.DisposeResult(result)
		}

		paladin.sealOfFuryTaunt = paladin.RegisterSpell(tauntSpellConfig)
	}

	// Ranged in SpellCategories with No Active Defense: hit and crit on the ranged table, never
	// blocked, and a ranged attack to procs. The seal's hit and the judgement set no BonusCoefficient:
	// they take no spell damage against the target's creature type (EV-0143), so they add their
	// spell power by hand. Base and spell power in EV-0262.
	judgementCoefficient := judgementDamage.Coeff()
	judgementConfig := spelldata.SpellConfig(&paladin.Unit, judgementRank, spelldata.Melee(core.ProcMaskRangedSpecial), spelldata.RemoveFlags(core.SpellFlagAPL))
	judgementConfig.ClassSpellMask = SpellMaskJudgementOfFury
	judgementConfig.TakenBonusCoefficient = judgementCoefficient
	judgementConfig.DirectVariance = judgementDamage.DirectVariance()
	judgementConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, judgementDamage.Average()+judgementCoefficient*spell.SpellDamage(target), spell.OutcomeRangedHitAndCrit)
		paladin.sealOfFuryTaunt.Cast(sim, target)
	}
	judgement := paladin.RegisterSpell(judgementConfig)

	// Shield share and dungeon scaling in EV-0022. The sim's targets carry no base level, so every target
	// gets the open world's flat share.
	shieldShare := rank.EffectN(2).Percent()
	var pendingShield float64
	shield := paladin.NewDamageAbsorptionAura(core.AbsorptionAuraConfig{
		Aura: core.Aura{
			Label:     fmt.Sprintf("Seal of Fury Shield%s Rank %d", paladin.Label, rank.RankNumber()),
			ActionID:  core.ActionID{SpellID: rank.ID}.WithTag(1),
			Duration:  sealDuration,
			MenuGroup: menuPaladinSeals,
		},
		ShieldStrengthCalculator: func(_ *core.Unit) float64 {
			return pendingShield
		},
	})

	damage := procDamage.Mean()
	procCoefficient := procDamage.Coeff()
	// The damage spells are procs themselves with no Suppress Weapon Procs, so a weapon's "Chance on
	// hit" rolls on the seal's hit too. No BonusCoefficient, as on the judgement.
	procConfig := spelldata.SpellConfig(&paladin.Unit, procRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial), spelldata.Proc(), spelldata.Flags(core.SpellFlagProc))
	procConfig.ClassSpellMask = SpellMaskSealOfFuryProc
	procConfig.TakenBonusCoefficient = procCoefficient
	// A hit waits for its deal in a record from this free list, shared with the echo's copy.
	type pendingHit struct {
		pa      core.PendingAction
		spell   *core.Spell
		result  *core.SpellResult
		cleanUp func(*core.Simulation)
	}
	var freeHits []*pendingHit
	procConfig.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage+procCoefficient*spell.SpellDamage(target), spell.OutcomeMeleeSpecialCritOnly)
		var hit *pendingHit
		if n := len(freeHits); n > 0 {
			hit = freeHits[n-1]
			freeHits = freeHits[:n-1]
		} else {
			hit = &pendingHit{}
			release := func() {
				hit.spell, hit.result = nil, nil
				freeHits = append(freeHits, hit)
			}
			hit.pa.OnAction = func(sim *core.Simulation) {
				hit.spell.DealDamage(sim, hit.result)
				if paladin.PseudoStats.CanBlock && hit.result.Damage > 0 {
					pendingShield = hit.result.Damage * shieldShare
					shield.Activate(sim)
				}
				release()
			}
			hit.cleanUp = func(*core.Simulation) { release() }
		}
		hit.spell, hit.result = spell, result
		hit.pa.NextActionAt = sim.CurrentTime + core.SpellBatchWindow
		hit.pa.Priority = core.ActionPriorityLow
		hit.pa.CleanUp = hit.cleanUp
		sim.AddPendingAction(&hit.pa)
	}
	procSpell := paladin.RegisterSpell(procConfig)
	echoSpell := paladin.registerEchoHit(procConfig, echoOfFuryID)

	aura := paladin.makeSealExclusive(paladin.MakeProcTriggerAura(core.ProcTrigger{
		Name:            rank.RankedLabel(&paladin.Unit),
		ActionID:        core.ActionID{SpellID: rank.ID},
		MetricsActionID: core.ActionID{SpellID: rank.ID},
		Duration:        sealDuration,
		Callback:        core.CallbackOnSpellHitDealt,
		ProcMask:        swingMask,
		Outcome:         core.OutcomeLanded,
		ExtraCondition:  hearsSwing,
		Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			procSpell.Cast(sim, result.Target)
		},
	}))

	paladin.registerSealSpell(&sealConfig{
		rank:      rank,
		classMask: SpellMaskSealOfFury,
		aura:      aura,
		judgement: judgement,
		echoID:    echoOfFuryID,
		echo: func(sim *core.Simulation, target *core.Unit) {
			echoSpell.Cast(sim, target)
		},
	})
}
