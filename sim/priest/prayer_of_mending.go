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
	// The heal the game logs (401863, 1313379 and 1313381 by rank) takes the cast's modifiers and those of its own
	// class flags, which Twin Disciplines hears (EV-0242). No row links the heal to the cast.
	config.ClassFlags.Mask[3] |= 0x200000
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
		firstDelay := max(0, min(5.0, priest.PrayerOfMendingFirstHealDelay))
		jumpDelay := max(0, min(5.0, priest.PrayerOfMendingDelay))

		// A recast takes the charges off the running chain's holder (EV-0242).
		priest.prayerOfMendingChain++
		chain := priest.prayerOfMendingChain

		var scheduleHeal func(*core.Simulation, *core.Unit, int32, float64)
		scheduleHeal = func(sim *core.Simulation, healTarget *core.Unit, remainingJumps int32, after float64) {
			pa := sim.GetConsumedPendingActionFromPool()
			pa.NextActionAt = sim.CurrentTime + core.DurationFromSeconds(after)
			pa.OnAction = func(sim *core.Simulation) {
				if chain != priest.prayerOfMendingChain {
					return
				}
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
			}
			sim.AddPendingAction(pa)
		}

		scheduleHeal(sim, target, charges-1, firstDelay)
	}

	spell = priest.RegisterSpell(config)
}
