package shared

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Why the damage builders cannot run the spell, or nil where they can.
func DamageConsumableUnsupported(s *spelldata.Spell) []string {
	cloud, damage := DamageCloudOf(s)
	if cloud == spelldata.Nil {
		return nil
	}
	var unsupported []string
	periodic := damage.PeriodicDamageEffect()
	if cloud.DurationMs <= 0 {
		unsupported = append(unsupported, fmt.Sprintf("the cloud %d states no duration", cloud.ID))
	}
	if periodic.PeriodMs <= 0 {
		unsupported = append(unsupported, fmt.Sprintf("%d states no period for its damage over time", damage.ID))
	}
	if !periodic.HitsAnEnemy() {
		unsupported = append(unsupported, fmt.Sprintf("%d's damage over time lands on implicit target %d, not an enemy", damage.ID, periodic.Target[0]))
	}
	if !damage.AlwaysHits() {
		unsupported = append(unsupported, fmt.Sprintf("%d rolls a hit, which the cloud does not roll", damage.ID))
	}
	return unsupported
}

// The cloud a consumable's missile leaves where it lands, and the damage over time the cloud puts on
// the enemies inside it (Caustic Smog Potion's 1252525 fires 1252526, which puts 1252543 on the
// enemies).
func DamageCloudOf(row *spelldata.Spell) (cloud, damage *spelldata.Spell) {
	for i := range row.Effects {
		if row.Effects[i].Type != dbcenums.E_TRIGGER_MISSILE {
			continue
		}
		trigger := row.Effects[i].Trigger()
		if !slices.ContainsFunc(trigger.Effects, func(e spelldata.Effect) bool { return e.Type == dbcenums.E_CREATE_AREATRIGGER }) {
			continue
		}
		for _, s := range trigger.Triggered() {
			if s.PeriodicDamageEffect() != spelldata.NilEffect {
				return trigger, s
			}
		}
	}
	return spelldata.Nil, spelldata.Nil
}

// Whether a consumable's spell deals damage to enemies: a hit or a damage over time of its own, a
// cloud's, or the ticks of an aura on the user.
func ConsumableDamages(row *spelldata.Spell) bool {
	if cloud, _ := DamageCloudOf(row); cloud != spelldata.Nil {
		return true
	}
	return row.DamagesAnEnemy() || row.DamageTickAura() != spelldata.NilEffect
}

// The spell a consumable that damages enemies registers: its cloud's, its aura's ticks, or the damage
// its own spell deals.
func consumableDamageSpell(character *core.Character, itemID int32, row *spelldata.Spell) core.SpellConfig {
	if cloud, damage := DamageCloudOf(row); cloud != spelldata.Nil {
		return cloudDamageSpell(character, itemID, row, cloud, damage)
	}
	if row.DamageTickAura() != spelldata.NilEffect {
		return periodicDamageSpell(character, itemID, row)
	}

	config := procDamageSpell(character, row, false, true)
	if config.Dot.NumberOfTicks > 0 {
		// Brimstone casts the mage's own Fireball, whose burn has the plain name.
		config.Dot.Aura.Label += fmt.Sprintf(" (item %d)", itemID)
	}
	return config
}

// A cloud's damage, on every enemy around the target for as long as the cloud lasts, late ones included (EV-0343). The
// damage states Always Hit (DamageConsumableUnsupported), so it goes on each enemy unrolled. The ticks count under the
// item, tagged 2 apart from the damage to the user's tag 1 (registerCasterDamageSpell).
func cloudDamageSpell(character *core.Character, itemID int32, row, cloud, damage *spelldata.Spell) core.SpellConfig {
	lasting := *damage
	lasting.DurationMs = cloud.DurationMs
	tickConfig := spelldata.SpellConfig(&character.Unit, &lasting, damageShape(&lasting), castBy(true))
	tickConfig.ActionID = core.ActionID{ItemID: itemID}.WithTag(2)
	tickConfig.DefenseType = damageDefenseType(tickConfig.DefenseType, tickConfig.SpellSchool, false)
	tick := lasting.PeriodicDamageEffect()
	tickConfig.Dot = spelldata.DotConfig(&lasting, tick)
	layCloud := RegisterCloud(character, character.RegisterSpell(tickConfig), cloud.Duration(),
		func(left time.Duration) int32 { return int32(left / tick.Period()) })

	config := spelldata.SpellConfig(&character.Unit, row, castBy(false))
	config.ProcMask = core.ProcMaskEmpty
	// The missile states the cloud's radius, on an effect that names a point and no enemies.
	missile := row.FindEffect(dbcenums.E_TRIGGER_MISSILE, dbcenums.A_NONE, 0)
	config.Area = core.HitArea{Centre: core.HitAroundTarget, Radius: float64(missile.RadiusMax)}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.WaitTravelTime(sim, target, func(sim *core.Simulation) { layCloud(sim, spell) })
	}
	return config
}

// A cloud on the ground that keeps the poison's dot on every enemy in it. The function returned lays it where the last cast
// of the spell with its area put it. An enemy that an encounter plan brings in later takes the ticks left in the cloud's life
// as it comes inside, and loses the dot as it leaves.
func RegisterCloud(character *core.Character, poison *core.Spell, duration time.Duration, ticksIn func(left time.Duration) int32) func(sim *core.Simulation, area *core.Spell) {
	var cloud *core.Spell
	var end time.Duration
	character.RegisterResetEffect(func(*core.Simulation) { end = 0 })
	character.Env.Encounter.OnEnemyArrival(func(sim *core.Simulation, enemy *core.Unit) {
		ticks, dot := ticksIn(end-sim.CurrentTime), poison.Dot(enemy)
		// A target back from a downtime that kept its debuffs still carries it, and one that walked out of the cloud loses it.
		if reached := ticks > 0 && cloud.Reaches(sim, enemy); !reached || dot.IsActive() {
			if ticks > 0 && !reached {
				dot.Deactivate(sim)
			}
			return
		}
		full := dot.BaseTickCount
		dot.BaseTickCount = ticks
		dot.Apply(sim)
		dot.BaseTickCount = full
	})
	return func(sim *core.Simulation, area *core.Spell) {
		area.LayArea()
		area.WatchArea(sim, duration)
		cloud, end = area, sim.CurrentTime+duration
		for _, enemy := range area.ReachedTargets(sim) {
			poison.Dot(enemy).Apply(sim)
		}
	}
}

// An explosive used from the bar: the damage its on-use spell deals, on the item's cooldown and the
// category cooldown every explosive shares.
func NewSpellDataExplosive(itemID int32) {
	core.NewSpellDataConsumableEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		consumable := core.GetConsumableByID(itemID)
		if !character.MeetsProfession(consumable.RequiredProfession, consumable.ReqProfRank) {
			return
		}

		for _, itemEffect := range consumable.OnUseEffects() {
			row := spelldata.MustFind(itemEffect.BuffId)
			config := consumableDamageSpell(character, itemID, row)
			config.ActionID = core.ActionID{ItemID: itemID}
			config.Flags |= core.SpellFlagExplosive
			config.Cast = ConsumableCast(character, itemEffect, row)
			if config.Cast.DefaultCast.CastTime > 0 {
				config.Flags |= core.SpellFlagDropsQueuedSwing
			}
			if self := row.CasterDamageEffect(); self != spelldata.NilEffect {
				withCasterDamage(character, &config, core.SpellConfig{
					ActionID:         config.ActionID,
					SpellSchool:      config.SpellSchool,
					DefenseType:      config.DefenseType,
					ProcMask:         core.ProcMaskSpellDamage,
					Flags:            core.SpellFlagExplosive,
					DamageMultiplier: 1,
					ThreatMultiplier: 1,
				}, self)
			}

			// An explosive with a cooldown of its own, such as the sapper, goes before the ones only the
			// shared category holds back, which would otherwise delay it by that category's cooldown.
			priority := int32(core.CooldownPriorityLow)
			if config.Cast.CD.Duration > 0 {
				priority += 10
			}
			character.AddMajorCooldown(core.MajorCooldown{
				Spell:    character.RegisterSpell(config),
				Type:     core.CooldownTypeDPS | core.CooldownTypeExplosive,
				Priority: priority,
			})
		}
	})
}

// The damage a spell deals its own caster, as a spell of its own tagged 1, so that it reaches
// the character as a harmful spell hit, which is what a listener on spell damage taken hears.
func registerCasterDamageSpell(character *core.Character, config core.SpellConfig, e *spelldata.Effect) *core.Spell {
	row := spelldata.Find(e.SpellID)
	config.ActionID = config.ActionID.WithTag(1)
	config.BonusVariance = e.BonusVariance()
	// With no defense type of its own, the spell's damage to its caster meets no resistance (EV-0352).
	if row.DefenseTypeCore() == core.DefenseTypeNone {
		config.Flags |= core.SpellFlagNoPartialResist
	}
	var outcome core.OutcomeApplier
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, e.Roll(sim), outcome)
	}
	spell := character.RegisterSpell(config)
	outcome = casterDamageOutcome(spell, row.CannotCrit())
	return spell
}

// Damage a spell deals to its own caster always lands. It can still crit, on the crit of its defense
// type, unless the spell says it cannot. With no defense type it crits at the class base spell crit (EV-0324).
func casterDamageOutcome(spell *core.Spell, cannotCrit bool) core.OutcomeApplier {
	switch {
	case cannotCrit:
		return spell.OutcomeAlwaysHit
	case spell.DefenseType == core.DefenseTypeNone:
		return spell.OutcomeBaseSpellCrit
	case spell.DefenseType == core.DefenseTypeMelee:
		return spell.OutcomeMeleeSpecialCritOnly
	case spell.DefenseType == core.DefenseTypeRanged:
		return spell.OutcomeRangedCritOnly
	default:
		return spell.OutcomeMagicCrit
	}
}
