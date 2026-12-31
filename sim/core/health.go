package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// Threat per point of health a heal restores, before the spell's and the unit's threat multipliers.
const ThreatPerHealingDone = 0.5

// The game's regen tick, counted from the pull and kept at 2.02 s. No base health regenerates in combat (EV-0158).
const healthRegenTickDuration = time.Millisecond * 2020

// HealingModelPlan lets an encounter distribute the tank's aggregate healing budget over the pull.
type HealingModelPlan struct {
	// BudgetSeconds returns the seconds of configured HPS due over a scheduled heal's interval.
	BudgetSeconds func(sim *Simulation, from, to time.Duration) float64
	// ShouldAdvance can deliver a scheduled heal early. Its usual slot still sets the next interval.
	ShouldAdvance func(sim *Simulation, scheduledAt time.Duration) bool
}

func (unit *Unit) SetHealingModelPlan(plan HealingModelPlan) {
	unit.healingModelPlan = &plan
}

type healthBar struct {
	unit *Unit

	currentHealth float64

	DamageTakenHealthMetrics *ResourceMetrics
	healthRegenMetrics       *ResourceMetrics
	nextHealthTick           time.Duration         // NeverExpires once a tick finds the unit cannot regenerate, until a wake.
	spiritRegen              spiritHealthRegenRate // The class's out-of-combat Spirit regen, zero for a pet.
}

type spiritHealthRegenRate struct {
	baseHealthPerSpirit  float64
	bonusHealthPerSpirit float64
}

// Out-of-combat health a tick at level 60, before the 1.517 every class reads in the logs (EV-0158).
var spiritHealthRegenRates = map[proto.Class]spiritHealthRegenRate{
	proto.Class_ClassWarrior: {baseHealthPerSpirit: 5.0 / 8, bonusHealthPerSpirit: 1.0 / 2},
	proto.Class_ClassPaladin: {baseHealthPerSpirit: 5.0 / 19, bonusHealthPerSpirit: 1.0 / 8},
	proto.Class_ClassHunter:  {baseHealthPerSpirit: 5.0 / 25, bonusHealthPerSpirit: 1.0 / 8},
	proto.Class_ClassRogue:   {baseHealthPerSpirit: 5.0 / 14, bonusHealthPerSpirit: 1.0 / 3},
	proto.Class_ClassPriest:  {baseHealthPerSpirit: 5.0 / 26, bonusHealthPerSpirit: 1.0 / 24},
	proto.Class_ClassShaman:  {baseHealthPerSpirit: 5.0 / 29, bonusHealthPerSpirit: 1.0 / 14},
	proto.Class_ClassMage:    {baseHealthPerSpirit: 5.0 / 42, bonusHealthPerSpirit: 1.0 / 24},
	proto.Class_ClassWarlock: {baseHealthPerSpirit: 5.0 / 39, bonusHealthPerSpirit: 1.0 / 22},
	proto.Class_ClassDruid:   {baseHealthPerSpirit: 5.0 / 36, bonusHealthPerSpirit: 1.0 / 16},
}

const spiritHealthRegenScale = 1.517

// HP5, plus the share of the out-of-combat Spirit tick that goes on in combat. The health regen multiplier scales
// the Spirit part alone.
func (hb *healthBar) regenPerTick() float64 {
	regen := hb.unit.GetStat(stats.HP5) * healthRegenTickDuration.Seconds() / 5
	if share := min(hb.unit.PseudoStats.HealthRegenInCombatShare, 1); share > 0 {
		rate := hb.spiritRegen
		regen += regenFromSpirit(hb.unit.GetStat(stats.Spirit), rate.baseHealthPerSpirit, rate.bonusHealthPerSpirit) *
			spiritHealthRegenScale * share * hb.unit.PseudoStats.HealthRegenMultiplier
	}
	return regen
}

// Wakes a tick that sleeps at no regen, after a change to the pseudo stats it reads. Before the sim runs, enable
// starts the tick, so a change then wakes nothing.
func (unit *Unit) WakeHealthRegen(sim *Simulation) {
	if sim != nil && unit.HasHealthBar() {
		unit.wakeHealthRegen(sim)
	}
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
	if amount := hb.regenPerTick(); amount > 0 && hb.canGainHealth() {
		hb.GainHealth(sim, amount, hb.healthRegenMetrics)
	}
	// A tick that has nothing to heal sleeps, so it adds no step to the sim.
	if hb.canRegenerate() {
		hb.nextHealthTick += healthRegenTickDuration
	} else {
		hb.nextHealthTick = NeverExpires
	}
	return hb.nextHealthTick
}

// Whether a tick credits health. A pet that is away is not enabled.
func (hb *healthBar) canRegenerate() bool {
	return hb.canGainHealth() && hb.regenPerTick() > 0
}

func (hb *healthBar) canGainHealth() bool {
	return hb.unit.IsEnabled() && !hb.unit.Metrics.Died && hb.currentHealth < hb.MaxHealth()
}

func (hb *healthBar) enable(sim *Simulation) {
	sim.AddTask(hb)
	hb.nextHealthTick = NeverExpires
	if hb.canRegenerate() {
		hb.nextHealthTick = healthRegenTickDuration
		sim.RescheduleTask(hb.nextHealthTick)
	}
}

// Wakes on the grid from the pull, which runs on through full health (EV-0158). The part of a tick before
// the wake earns nothing. A wake while the sim resets reads the last iteration's health, so enable decides then.
func (hb *healthBar) wakeHealthRegen(sim *Simulation) {
	if sim.isResetting || hb.nextHealthTick != NeverExpires || !hb.canRegenerate() {
		return
	}
	hb.nextHealthTick = (max(sim.CurrentTime, 0)/healthRegenTickDuration + 1) * healthRegenTickDuration
	sim.RescheduleTask(hb.nextHealthTick)
}

// A player's health bar, which regenerates from Spirit at its class's rate.
func (character *Character) enablePlayerHealthBar() {
	character.EnableHealthBar()
	character.healthBar.spiritRegen = spiritHealthRegenRates[character.Class]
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

// The tag on a leech's heal, which the UI names "(Heal)" (LEECH_HEAL_TAG in ui/sim/proto/action_id/index.ts).
const leechHealTag = 99996

// The heal a leech makes on its caster for the damage it dealt (EV-0251), under the leech's id with its own tag: an
// action with healing drops out of the damage and threat tabs. Only the target's level (EV-0355) and the caster's healing
// taken scale it. It never crits, reads no healing power and takes no healing done bonus. It makes heal threat, an owner
// ruling the logs cannot check. Its proc mask is empty, so only an on-heal listener that names no proc mask hears it.
func (unit *Unit) RegisterLeechHeal(leech SpellConfig) func(sim *Simulation, target *Unit, dealt float64) {
	heal := unit.RegisterSpell(SpellConfig{
		ActionID:    leech.ActionID.WithTag(leechHealTag),
		SpellSchool: leech.SpellSchool,
		ProcMask:    ProcMaskEmpty,
		Flags: SpellFlagHelpful | SpellFlagPassiveSpell | SpellFlagNoOnCastComplete |
			SpellFlagIgnoreAttackerModifiers | SpellFlagNoSpellMods,
		Rank: leech.Rank,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})
	return func(sim *Simulation, target *Unit, dealt float64) {
		if dealt > 0 {
			heal.CalcAndDealHealing(sim, unit, dealt*target.LevelBasedDamageMultiplier(), heal.OutcomeHealing)
		}
	}
}

// The share of a hit on this unit that a copy, burn, bleed, shield or leech heal made of the hit keeps (EV-0355): above
// level 60, a level 60 creature's health over one of the unit's level. A level past 63 counts as 63. The hit itself
// takes none of it.
func (unit *Unit) LevelBasedDamageMultiplier() float64 {
	level := min(unit.Level, CharacterLevel+3)
	if level <= CharacterLevel {
		return 1
	}
	return CreatureHealthMaxLevel / CreatureStatsByLevel[level].Health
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

// A "% of base health" cost reads the class base health alone, with no Stamina's health in it (EV-0245).
func (character *Character) BaseHealth() float64 {
	return character.baseStats[stats.Health]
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
	if character.Env.Encounter.plan.swapsOnto(&character.Unit) {
		character.Unit.Metrics.isTanking = true
	}

	MakePermanent(character.RegisterAura(Aura{
		Label: ChanceOfDeathAuraLabel,
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				aura.Unit.RemoveHealth(sim, result.Damage)
				if aura.Unit.Rotation != nil {
					aura.Unit.ReactToEvent(sim, false, true)
				}
				character.dieIfOutOfHealth(sim)
			}
		},
		OnPeriodicDamageTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if result.Damage > 0 {
				aura.Unit.RemoveHealth(sim, result.Damage)
				character.dieIfOutOfHealth(sim)
			}
		},
	}))

	if !character.Unit.Metrics.isTanking {
		return
	}

	if healingModel == nil {
		return
	}

	character.Unit.Metrics.tmiBin = healingModel.BurstWindow

	if healingModel.Hps != 0 || healingModel.Presimmed {
		character.applyHealingModel(healingModel)
	}
}

// Kills the character at no health once the current event is over, so a shield effect can give health back first.
func (character *Character) dieIfOutOfHealth(sim *Simulation) {
	if character.CurrentHealth() > 0 || character.Metrics.Died {
		return
	}
	sim.RunAt(sim.CurrentTime, ActionPriorityGCD, func(sim *Simulation) {
		if character.CurrentHealth() <= 0 && !character.Metrics.Died {
			character.Died(sim)
		}
	})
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
	plan := character.healingModelPlan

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
		var timeToNextHeal time.Duration
		healPerTick = 0.0
		pa := &PendingAction{}

		applyHeal := func(sim *Simulation) {
			budgetSeconds := float64(timeToNextHeal) / float64(time.Second)
			if plan != nil && plan.BudgetSeconds != nil {
				budgetSeconds = plan.BudgetSeconds(sim, pa.NextActionAt-timeToNextHeal, pa.NextActionAt)
			}
			healPerTick = healingModel.Hps * budgetSeconds * character.PseudoStats.HealingTakenMultiplier * character.PseudoStats.ExternalHealingTakenMultiplier

			if healPerTick > 0 {
				// Execute the direct portion of the heal
				character.GainHealth(sim, healPerTick*(1.0-absorbFrac), healthMetrics)

				// Turn the remainder into an absorb shield
				if absorbShield != nil {
					absorbShield.Activate(sim)
				}
			}

		}

		advanced := false
		pa.OnAction = func(sim *Simulation) {
			if !advanced {
				applyHeal(sim)
			}
			advanced = false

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
		if plan != nil && plan.ShouldAdvance != nil {
			StartPeriodicAction(sim, PeriodicActionOptions{
				Period: 150 * time.Millisecond,
				OnAction: func(sim *Simulation) {
					if plan.ShouldAdvance(sim, pa.NextActionAt) && !advanced && pa.NextActionAt > sim.CurrentTime && pa.NextActionAt < sim.endOfCombatDuration {
						advanced = true
						applyHeal(sim)
					}
				},
			})
		}
	})
}

func healingModelNeedsPresim(playerConfig *proto.Player) bool {
	healingModel := playerConfig.GetHealingModel()
	// If Hps is not 0, or a presim already set it, then we don't need to run the presim.
	// Tank sims should always have nonzero Cadence set, even if disabled
	return healingModel != nil && !healingModel.Presimmed && healingModel.Hps == 0 && healingModel.CadenceSeconds != 0
}

func (character *Character) GetPresimOptions(playerConfig *proto.Player) *PresimOptions {
	if !healingModelNeedsPresim(playerConfig) {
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
			presimmed.Presimmed = true
			character.applyHealingModel(presimmed)
			return true
		},
		ApplyToConfig: func(player *proto.Player) {
			player.HealingModel = presimmed
		},
	}
}
