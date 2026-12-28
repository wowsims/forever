package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Nightfall's Shadow Trance makes it instant through the cast time modifier parsed onto that aura.
func (warlock *Warlock) registerShadowBoltRank(rankedSpell *spelldata.Spell) *core.Spell {
	shadowBoltHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellShadowBolt

	config.ApplyEffects = spelldata.DealDamageAfterTravel(rankedSpell)

	config.ExpectedInitialDamage = spelldata.ExpectedHit(shadowBoltHit)

	return warlock.RegisterSpell(config)
}
