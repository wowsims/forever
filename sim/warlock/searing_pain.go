package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (warlock *Warlock) registerSearingPainRank(rankedSpell *spelldata.Spell) *core.Spell {
	searingPainHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellSearingPain
	// The tooltip's "Causes a high amount of threat" states no number and the spell has no threat effect.
	config.ThreatMultiplier = 2 // TODO: Measure Searing Pain's threat in game.

	config.ApplyEffects = spelldata.DealDamage(rankedSpell)

	config.ExpectedInitialDamage = spelldata.ExpectedHit(searingPainHit)

	return warlock.RegisterSpell(config)
}
