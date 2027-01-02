package shared

import (
	"fmt"
	"slices"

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

// A cloud's damage, on every enemy for as long as the cloud lasts. The damage states Always Hit
// (DamageConsumableUnsupported), so it goes on each enemy unrolled. The ticks count under the item,
// tagged 2 apart from the damage to the user's tag 1 (registerCasterDamageSpell).
func cloudDamageSpell(character *core.Character, itemID int32, row, cloud, damage *spelldata.Spell) core.SpellConfig {
	lasting := *damage
	lasting.DurationMs = cloud.DurationMs
	tickConfig := spelldata.SpellConfig(&character.Unit, &lasting, damageShape(&lasting), castBy(true))
	tickConfig.ActionID = core.ActionID{ItemID: itemID}.WithTag(2)
	tickConfig.DefenseType = damageDefenseType(tickConfig.DefenseType, tickConfig.SpellSchool, false)
	tickConfig.Dot = spelldata.DotConfig(&lasting, lasting.PeriodicDamageEffect())
	tickSpell := character.RegisterSpell(tickConfig)

	config := spelldata.SpellConfig(&character.Unit, row, castBy(false))
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.WaitTravelTime(sim, tickSpell.ApplyAllDots)
	}
	return config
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
