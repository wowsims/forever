package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// Threat per point of health a heal restores, before the spell's and the unit's threat multipliers.
const ThreatPerHealingDone = 0.5

// The game's regen tick, counted from the pull and kept at 2.02 s; no base health regenerates in combat (EV-0158).
const healthRegenTickDuration = time.Millisecond * 2020

type healthBar struct {
	unit *Unit

	currentHealth float64

	DamageTakenHealthMetrics *ResourceMetrics
	healthRegenMetrics       *ResourceMetrics
	nextHealthTick           time.Duration // NeverExpires once a tick finds the unit cannot regenerate, until a wake.
}

func (unit *Unit) EnableHealthBar() {
	unit.healthBar = healthBar{
		unit:                     unit,
		DamageTakenHealthMetrics: unit.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken}),
		healthRegenMetrics:       unit.NewHealthMetrics(ActionID{OtherID: proto.OtherAction_OtherActionHealthRegen}),
	}
}

func (hb *healthBar) RunTask(sim *Simulation) time.Duration {
	if sim.CurrentTime < hb.nextHealthTick {
		return hb.nextHealthTick
	}
	if hb.canRegenerate() {
		hb.GainHealth(sim, hb.unit.GetStat(stats.HP5)*healthRegenTickDuration.Seconds()/5, hb.healthRegenMetrics)
	}
	// A tick is an advance point for aura expiry, so one that has nothing to heal sleeps.
	if hb.canRegenerate() {
		hb.nextHealthTick += healthRegenTickDuration
	} else {
		hb.nextHealthTick = NeverExpires
	}
	return hb.nextHealthTick
}

// Whether a tick credits health; a pet that is away is not enabled.
func (hb *healthBar) canRegenerate() bool {
	return hb.unit.GetStat(stats.HP5) > 0 && hb.unit.IsEnabled() && !hb.unit.Metrics.Died && hb.currentHealth < hb.MaxHealth()
}

func (hb *healthBar) enable(sim *Simulation) {
	sim.AddTask(hb)
	hb.nextHealthTick = NeverExpires
	if hb.canRegenerate() {
		hb.nextHealthTick = healthRegenTickDuration
		sim.RescheduleTask(hb.nextHealthTick)
	}
}

// Wakes on the grid from the pull, which runs on through full health (EV-0158); the part of a tick before
// the wake earns nothing. A wake while the sim resets reads the last iteration's health, so enable decides then.
func (hb *healthBar) wakeHealthRegen(sim *Simulation) {
	if sim.isResetting || hb.nextHealthTick != NeverExpires || !hb.canRegenerate() {
		return
	}
	hb.nextHealthTick = (max(sim.CurrentTime, 0)/healthRegenTickDuration + 1) * healthRegenTickDuration
	sim.RescheduleTask(hb.nextHealthTick)
}

func (sim *Simulation) enableHealthTicks() {
	for _, unit := range sim.Raid.AllUnits {
		if unit.HasHealthBar() {
			unit.healthBar.enable(sim)
		}
	}
}

func (unit *Unit) HasHealthBar() bool {
	return unit.healthBar.unit != nil
}

func (hb *healthBar) reset(_ *Simulation) {
	if hb.unit == nil {
		return
	}
	hb.currentHealth = hb.MaxHealth()
}

func (hb *healthBar) MaxHealth() float64 {
	return hb.unit.stats[stats.Health]
}

func (hb *healthBar) CurrentHealth() float64 {
	return hb.currentHealth
}

func (hb *healthBar) CurrentHealthPercent() float64 {
	return hb.currentHealth / hb.unit.stats[stats.Health]
}

// Puts current health at a share of the maximum with no healing or damage, so no metrics or TMI entry move.
// It wakes no sleeping regen ticks, so health it puts below the maximum regenerates only after the next loss.
func (hb *healthBar) SetCurrentHealthPercent(percent float64) {
	hb.currentHealth = percent * hb.MaxHealth()
}

// Health healed, regen included. On a tanking unit the health it restores, overheal left out, offsets damage taken in TMI.
func (hb *healthBar) GainHealth(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	gained := hb.addHealth(sim, amount, metrics)
	if hb.unit.Metrics.isTanking && gained > 0 {
		hb.unit.Metrics.tmiList = append(hb.unit.Metrics.tmiList, tmiListItem{
			Timestamp:      sim.CurrentTime,
			WeightedDamage: -gained / hb.MaxHealth(),
		})
	}
}

func (hb *healthBar) addHealth(sim *Simulation, amount float64, metrics *ResourceMetrics) float64 {
	if amount < 0 {
		panic("Trying to gain negative health!")
	}

	oldHealth := hb.currentHealth
	newHealth := min(oldHealth+amount, hb.unit.MaxHealth())
	metrics.AddEvent(amount, newHealth-oldHealth)

	if sim.Log != nil {
		hb.unit.Log(sim, "Gained %0.3f health from %s (%0.3f --> %0.3f) of %0.0f total.", amount, metrics.ActionID, oldHealth, newHealth, hb.MaxHealth())
	}

	hb.currentHealth = newHealth
	return newHealth - oldHealth
}

// Health lost to damage taken, booked under Damage Taken and counted in TMI on a tanking unit.
func (hb *healthBar) RemoveHealth(sim *Simulation, amount float64) {
	if amount < 0 {
		panic("Trying to remove negative health!")
	}

	// TMI calculations need timestamps and Max HP information for each damage taken event
	if hb.unit.Metrics.isTanking {
		entry := tmiListItem{
			Timestamp:      sim.CurrentTime,
			WeightedDamage: amount / hb.MaxHealth(),
		}
		hb.unit.Metrics.tmiList = append(hb.unit.Metrics.tmiList, entry)
	}

	hb.SpendHealth(sim, amount, hb.DamageTakenHealthMetrics)
}

// Health a spell takes from its own caster as a cost, booked under the spell's metrics. A self cost is
// not damage taken, so it adds no TMI entry.
func (hb *healthBar) SpendHealth(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to spend negative health!")
	}

	oldHealth := hb.currentHealth
	newHealth := max(oldHealth-amount, 0)
	metrics.AddEvent(-amount, newHealth-oldHealth)

	if sim.Log != nil {
		hb.unit.Log(sim, "Spent %0.3f health from %s (%0.3f --> %0.3f) of %0.0f total.", amount, metrics.ActionID, oldHealth, newHealth, hb.MaxHealth())
	}

	hb.currentHealth = newHealth
	hb.wakeHealthRegen(sim)
}

// The base health a "% of base health" cost reads: the class base plus the health of the base Stamina,
// whose first 20 points give 1 health each and every point after that 10. Gear, buffs and talents add
// nothing to it.
func (character *Character) BaseHealth() float64 {
	stamina := character.baseStats[stats.Stamina]
	return character.baseStats[stats.Health] + 20 + (stamina-20)*10
}

// A raise of maximum health adds as much current health, which TMI does not count as healing. Its fade takes
// that health away again, down to 1 at the lowest (EV-0235), as a loss under the effect's own metrics: no damage
// taken and no TMI entry.
func (hb *healthBar) UpdateMaxHealth(sim *Simulation, bonusHealth float64, metrics *ResourceMetrics) {
	// The gain or the loss below moves current health, so a change before the pull moves it once.
	currentHealth := hb.currentHealth
	hb.unit.AddStatsDynamic(sim, stats.Stats{stats.Health: bonusHealth})
	hb.currentHealth = currentHealth
	if bonusHealth >= 0 {
		hb.addHealth(sim, bonusHealth, metrics)
	} else {
		hb.SpendHealth(sim, max(0, min(-bonusHealth, currentHealth-1)), metrics)
	}
}

var ChanceOfDeathAuraLabel = "Chance of Death"

func (character *Character) trackChanceOfDeath(healingModel *proto.HealingModel) {
	character.Unit.Metrics.isTanking = false
	for _, target := range character.Env.Encounter.AllTargetUnits {
		if (target.CurrentTarget == &character.Unit) || (target.SecondaryTarget == &character.Unit) {
			character.Unit.Metrics.isTanking = true
		}
	}

	character.RegisterAura(Aura{
		Label:    ChanceOfDeathAuraLabel,
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				aura.Unit.RemoveHealth(sim, result.Damage)
				if aura.Unit.Rotation != nil {
					aura.Unit.ReactToEvent(sim, false, true)
				}

				if (aura.Unit.CurrentHealth() <= 0) && !aura.Unit.Metrics.Died {
					// Queue a pending action to let shield effects give health
					pa := sim.GetConsumedPendingActionFromPool()
					pa.NextActionAt = sim.CurrentTime

					pa.OnAction = func(sim *Simulation) {
						if (aura.Unit.CurrentHealth() <= 0) && !aura.Unit.Metrics.Died {
							character.Died(sim)
						}
					}

					sim.AddPendingAction(pa)
				}
			}
		},
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				aura.Unit.RemoveHealth(sim, result.Damage)

				if (aura.Unit.CurrentHealth() <= 0) && !aura.Unit.Metrics.Died {
					// Queue a pending action to let shield effects give health
					pa := sim.GetConsumedPendingActionFromPool()
					pa.NextActionAt = sim.CurrentTime

					pa.OnAction = func(sim *Simulation) {
						if (aura.Unit.CurrentHealth() <= 0) && !aura.Unit.Metrics.Died {
							character.Died(sim)
						}
					}

					sim.AddPendingAction(pa)
				}
			}
		},
	})

	if !character.Unit.Metrics.isTanking {
		return
	}

	if healingModel == nil {
		return
	}

	character.Unit.Metrics.tmiBin = healingModel.BurstWindow

	if healingModel.Hps != 0 {
		character.applyHealingModel(healingModel)
	}
}

func (character *Character) Died(sim *Simulation) {
	aura := character.GetAura(ChanceOfDeathAuraLabel)
	aura.Unit.Metrics.Died = true
	if sim.Log != nil {
		character.Log(sim, "Dead")
	}
}

func (character *Character) applyHealingModel(healingModel *proto.HealingModel) {
	// Store variance parameters for healing cadence. Note that low rolls on
	// cadence are special cased here so that the model is still well-behaved
	// when CadenceVariation exceeds CadenceSeconds.
	medianCadence := healingModel.CadenceSeconds
	if medianCadence == 0 {
		medianCadence = 2.0
	}
	minCadence := max(0.0, medianCadence-healingModel.CadenceVariation)
	cadenceVariationLow := medianCadence - minCadence

	healingModelActionID := ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}
	healthMetrics := character.NewHealthMetrics(healingModelActionID)

	// Register a shield aura on the tank to model the aggregate impact of
	// shield spells that contribute towards the total modeled HPS.
	var healPerTick float64
	var absorbShield *DamageAbsorptionAura

	absorbFrac := Clamp(healingModel.AbsorbFrac, 0, 1)

	if absorbFrac > 0 {
		absorbShield = character.NewDamageAbsorptionAura(AbsorptionAuraConfig{
			Aura: Aura{
				Label:    "Healing Model Absorb Shield" + character.Label,
				ActionID: healingModelActionID,
			},
			ShieldStrengthCalculator: func(_ *Unit) float64 {
				return max(absorbShield.ShieldStrength, healPerTick*absorbFrac)
			},
		})
	}

	character.RegisterResetEffect(func(sim *Simulation) {
		// Hack since we don't have OnHealingReceived aura handlers yet.
		//ardentDefenderAura := character.GetAura("Ardent Defender")
		//willOfTheNecropolisAura := character.GetAura("Will of The Necropolis")

		// Initialize randomized cadence model
		timeToNextHeal := DurationFromSeconds(0.0)
		healPerTick = 0.0
		pa := &PendingAction{
			NextActionAt: timeToNextHeal,
		}

		pa.OnAction = func(sim *Simulation) {
			// Use modeled HPS to scale heal per tick based on random cadence
			healPerTick = healingModel.Hps * (float64(timeToNextHeal) / float64(time.Second)) * character.PseudoStats.HealingTakenMultiplier * character.PseudoStats.ExternalHealingTakenMultiplier

			if healPerTick > 0 {
				// Execute the direct portion of the heal
				character.GainHealth(sim, healPerTick*(1.0-absorbFrac), healthMetrics)

				// Turn the remainder into an absorb shield
				if absorbShield != nil {
					absorbShield.Activate(sim)
				}
			}

			// Might use this again in the future to track "absorb" metrics but currently disabled
			//if ardentDefenderAura != nil && character.CurrentHealthPercent() >= 0.35 {
			//	ardentDefenderAura.Deactivate(sim)
			//}

			// if willOfTheNecropolisAura != nil && character.CurrentHealthPercent() > 0.35 {
			// 	willOfTheNecropolisAura.Deactivate(sim)
			// }

			// Random roll for time to next heal. In the case where CadenceVariation exceeds CadenceSeconds, then
			// CadenceSeconds is treated as the median, with two separate uniform distributions to the left and right
			// of it.
			signRoll := sim.RandomFloat("Healing Cadence Variation Sign")
			magnitudeRoll := sim.RandomFloat("Healing Cadence Variation Magnitude")

			if signRoll < 0.5 {
				timeToNextHeal = DurationFromSeconds(minCadence + magnitudeRoll*cadenceVariationLow)
			} else {
				timeToNextHeal = DurationFromSeconds(medianCadence + magnitudeRoll*healingModel.CadenceVariation)
			}

			// Refresh action
			pa.NextActionAt = sim.CurrentTime + timeToNextHeal
			sim.AddPendingAction(pa)
		}

		sim.AddPendingAction(pa)
	})
}

func presimsHealingModel(playerConfig *proto.Player) bool {
	healingModel := playerConfig.GetHealingModel()
	// If Hps is not 0, then we don't need to run the presim.
	// Tank sims should always have nonzero Cadence set, even if disabled
	return healingModel != nil && healingModel.Hps == 0 && healingModel.CadenceSeconds != 0
}

func (character *Character) GetPresimOptions(playerConfig *proto.Player) *PresimOptions {
	if !presimsHealingModel(playerConfig) {
		return nil
	}
	healingModel := playerConfig.HealingModel
	var presimmed *proto.HealingModel
	return &PresimOptions{
		SetPresimPlayerOptions: func(player *proto.Player) {
			player.HealingModel = nil
		},
		OnPresimResult: func(presimResult *proto.UnitMetrics, iterations int32, duration time.Duration) bool {
			// The presimmed model keeps the rest of the config's model (the burst window and the
			// Inspiration uptime) and runs with no cadence variation and no absorb.
			presimmed = googleProto.Clone(healingModel).(*proto.HealingModel)
			presimmed.Hps = presimResult.Dtps.Avg * 1.50
			presimmed.CadenceVariation = 0
			presimmed.AbsorbFrac = 0
			character.applyHealingModel(presimmed)
			return true
		},
		ApplyToConfig: func(player *proto.Player) {
			// A presimmed Hps of 0 leaves the config presimming, and the in-sim path would
			// still register the cadence action for it, so the config stays as it was.
			if presimmed.Hps > 0 {
				player.HealingModel = presimmed
			}
		},
	}
}
