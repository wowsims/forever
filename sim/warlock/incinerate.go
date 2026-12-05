package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 3 last. Rank 1 is the talent's own spell.
func (warlock *Warlock) registerIncinerate() {
	spellData.Incinerate.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.Incinerate = warlock.registerIncinerateRank(rankedSpell)
	})
}

// Granted by the Incinerate talent: effect 2 is the bonus against a target afflicted by Immolate.
// TODO: Assumed any Immolate counts, not only this warlock's; confirm in-game.
func (warlock *Warlock) registerIncinerateRank(rankedSpell *spelldata.Spell) *core.Spell {
	incinerateHit := rankedSpell.DamageEffect()
	immolateMult := 1 + rankedSpell.EffectN(2).Percent()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellIncinerate

	// Roll the damage and to hit, raised if any Immolate burns on the target, then land it after travel
	// TODO: Confirm in game that the 25% raises the whole hit, spell power included.
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, incinerateHit.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		if target.HasActiveAuraWithTag(immolateTag) {
			scaleResult(sim, spell, result, immolateMult)
		}
		spell.DealDamageAfterTravel(sim, result)
	}

	// Calculate expected damage from the spell's average hit, raised if any Immolate burns on the target
	config.ExpectedInitialDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		result := spell.CalcDamage(sim, target, incinerateHit.Average(), spell.OutcomeExpectedMagicCrit)
		if target.HasActiveAuraWithTag(immolateTag) {
			scaleResult(sim, spell, result, immolateMult)
		}
		return result
	}

	return warlock.RegisterSpell(config)
}
