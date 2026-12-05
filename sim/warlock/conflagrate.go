package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 6 last. Rank 1 is the talent's own spell.
func (warlock *Warlock) registerConflagrate() {
	spellData.Conflagrate.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.Conflagrate = warlock.registerConflagrateRank(rankedSpell)
	})
}

// Granted by the Conflagrate talent: ignites the warlock's own Immolate and consumes it, unless Shadow and
// Flame keeps it burning.
func (warlock *Warlock) registerConflagrateRank(rankedSpell *spelldata.Spell) *core.Spell {
	conflagrateHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellConflagrate

	// Needs this warlock's Immolate on the target. Immolate registers after the talents, so it is read here.
	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return warlock.activeImmolate(target) != nil
	}

	// Roll the damage and to hit, then consume the Immolate unless Shadow and Flame keeps it
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, conflagrateHit.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		if result.Landed() && !sim.Proc(warlock.conflagrateKeepsImmolate, "Shadow and Flame") {
			warlock.activeImmolate(target).Deactivate(sim)
		}
	}

	// Calculate expected damage from the spell's average hit
	config.ExpectedInitialDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcDamage(sim, target, conflagrateHit.Average(), spell.OutcomeExpectedMagicCrit)
	}

	return warlock.RegisterSpell(config)
}
