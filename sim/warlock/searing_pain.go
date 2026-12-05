package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every trainer rank, for downranking, with rank 6 last.
func (warlock *Warlock) registerSearingPain() {
	spellData.SearingPain.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.SearingPain = warlock.registerSearingPainRank(rankedSpell)
	})
}

func (warlock *Warlock) registerSearingPainRank(rankedSpell *spelldata.Spell) *core.Spell {
	searingPainHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellSearingPain
	// The tooltip's "Causes a high amount of threat" states no number and the spell has no threat effect.
	config.ThreatMultiplier = 2 // TODO: Measure Searing Pain's threat in game.

	// Roll the damage and to hit
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, searingPainHit.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealDamage(sim, result)
	}

	// Calculate expected damage from the spell's average hit
	config.ExpectedInitialDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcDamage(sim, target, searingPainHit.Average(), spell.OutcomeExpectedMagicCrit)
	}

	return warlock.RegisterSpell(config)
}
