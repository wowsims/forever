package priest

import (
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (priest *Priest) registerPrayerOfMending(_ int32, rank *spelldata.Spell) {
	heal := rank.EffectN(1)
	triggerAura := spellData.PrayerOfMendingTriggered.ByID(401877)

	// Each heal is a proc the buff casts, not the cast's own landing, so Insight hears the bounces (EV-0161).
	bounceConfig := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing), spelldata.Proc(),
		spelldata.Flags(core.SpellFlagProc))
	bounceConfig.ActionID.Tag = 1
	// The cast row omits DefenseType, but its healing crits use the magic critical multiplier.
	bounceConfig.DefenseType = core.DefenseTypeMagic
	bounceConfig.ClassSpellMask = PriestSpellPrayerOfMending
	// The logged heal carries this flag of its own, which Twin Disciplines hears (EV-0242); no row links it to the cast.
	bounceConfig.ClassFlags.Mask[3] |= 0x200000 // TODO: Read the heal's class flags off 401863 once the store carries it.
	bounceConfig.BonusCoefficient = heal.Coeff()
	bounce := priest.RegisterSpell(bounceConfig)

	config := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ClassSpellMask = PriestSpellPrayerOfMending

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		raid := priest.Env.Raid
		if !slices.Contains(raid.AllPlayerUnits, target) {
			target = &priest.Unit
		}

		charges := priest.PrayerOfMendingJumps
		if charges <= 0 {
			charges = int32(triggerAura.MaxStack)
		}
		charges = min(charges, int32(triggerAura.MaxStack))
		firstDelay := min(5.0, priest.PrayerOfMendingFirstHealDelay)
		jumpDelay := min(5.0, priest.PrayerOfMendingDelay)

		// A recast takes the charges off the running chain's holder (EV-0242).
		if priest.prayerOfMendingHeal != nil {
			priest.prayerOfMendingHeal.Cancel(sim)
		}

		var scheduleHeal func(*core.Simulation, *core.Unit, int32, float64)
		scheduleHeal = func(sim *core.Simulation, healTarget *core.Unit, remainingJumps int32, after float64) {
			priest.prayerOfMendingHeal = core.NewDelayedAction(core.DelayedActionOptions{
				DoAt: sim.CurrentTime + core.DurationFromSeconds(after),
				OnAction: func(sim *core.Simulation) {
					bounce.CalcAndDealHealing(sim, healTarget, heal.Average(), bounce.OutcomeHealingCrit)
					if remainingJumps <= 0 {
						return
					}

					if nextTarget := raid.GetRandomPlayer(sim, "Prayer of Mending jump target", healTarget); nextTarget != nil {
						scheduleHeal(sim, nextTarget, remainingJumps-1, jumpDelay)
					}
				},
			})
			sim.AddPendingAction(priest.prayerOfMendingHeal)
		}

		scheduleHeal(sim, target, charges-1, firstDelay)
	}

	priest.RegisterSpell(config)
}
