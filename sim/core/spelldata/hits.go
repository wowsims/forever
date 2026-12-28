package spelldata

import "github.com/wowsims/forever/sim/core"

// The outcome a direct magic hit of the spell rolls.
func magicHit(cannotCrit bool, spell *core.Spell) core.OutcomeApplier {
	if cannotCrit {
		return spell.OutcomeMagicHit
	}
	return spell.OutcomeMagicHitAndCrit
}

// The effects of a cast that deals one roll of the spell's damage effect on the magic hit table.
func DealDamage(s *Spell) core.ApplySpellResults {
	damage, cannotCrit := s.DamageEffect(), s.CannotCrit()
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage.Roll(sim), magicHit(cannotCrit, spell))
	}
}

// The same for a missile: rolled at the cast, dealt when it lands.
func DealDamageAfterTravel(s *Spell) core.ApplySpellResults {
	damage, cannotCrit := s.DamageEffect(), s.CannotCrit()
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.DealDamageAfterTravel(sim, spell.CalcDamage(sim, target, damage.Roll(sim), magicHit(cannotCrit, spell)))
	}
}

// The same on every enemy in the area, one roll for each.
func DealAreaDamage(s *Spell) core.ApplySpellResults {
	damage, cannotCrit := s.DamageEffect(), s.CannotCrit()
	return func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, magicHit(cannotCrit, spell), damage.RollPerTarget)
	}
}

// What a direct magic hit of the spell's damage effect is expected to deal.
func ExpectedHit(s *Spell) core.ExpectedDamageCalculator {
	damage, cannotCrit := s.DamageEffect(), s.CannotCrit()
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		if cannotCrit {
			return spell.CalcDamage(sim, target, damage.Average(), spell.OutcomeExpectedMagicAlwaysHit)
		}
		return spell.CalcDamage(sim, target, damage.Average(), spell.OutcomeExpectedMagicCrit)
	}
}

// What a tick of the spell's effect is expected to deal.
func ExpectedTick(s *Spell, e *Effect) core.ExpectedDamageCalculator {
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcPeriodicDamage(sim, target, e.Average(), s.ExpectedMagicTickOutcome(spell))
	}
}
