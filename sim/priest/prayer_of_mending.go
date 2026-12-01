package priest

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (priest *Priest) registerPrayerOfMending(_ int32, rank *spelldata.Spell) {
	heal := rank.EffectN(1)
	triggerAura := spellData.PrayerOfMendingTriggered.ByID(401877)

	config := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ClassSpellMask = PriestSpellPrayerOfMending
	// The logged heal carries this flag of its own, which Twin Disciplines hears (EV-0242); no row links it to the cast.
	config.ClassFlags.Mask[3] |= 0x200000 // TODO: Read the heal's class flags off 401863 once the store carries it.
	config.BonusCoefficient = heal.Coeff()
	var spell *core.Spell

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		isPartyMember := false
		if priest.Party != nil {
			for _, member := range priest.Party.Players {
				if target == &member.GetCharacter().Unit {
					isPartyMember = true
					break
				}
			}
		}
		if !isPartyMember {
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
					spell.CalcAndDealHealing(sim, healTarget, heal.Average(), spell.OutcomeHealingCrit)
					if remainingJumps <= 0 || priest.Party == nil {
						return
					}

					candidates := make([]*core.Unit, 0, len(priest.Party.Players))
					for _, member := range priest.Party.Players {
						candidate := &member.GetCharacter().Unit
						if candidate != healTarget {
							candidates = append(candidates, candidate)
						}
					}
					if len(candidates) == 0 {
						return
					}

					nextTarget := candidates[int(sim.RandomFloat("Prayer of Mending jump target")*float64(len(candidates)))]
					scheduleHeal(sim, nextTarget, remainingJumps-1, jumpDelay)
				},
			})
			sim.AddPendingAction(priest.prayerOfMendingHeal)
		}

		scheduleHeal(sim, target, charges-1, firstDelay)
	}

	spell = priest.RegisterSpell(config)
}
