package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The 1 min cooldown is the spell's category cooldown, and the Soul Shard each cast takes is its reagent.
func (warlock *Warlock) registerSoulfire() {
	rankedSpell := spellData.SoulFire.ByID(17924)
	soulFireHit := rankedSpell.DamageEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellSoulFire

	config.ApplyEffects = spelldata.DealDamageAfterTravel(rankedSpell)

	config.ExpectedInitialDamage = spelldata.ExpectedHit(soulFireHit)

	warlock.useReagents(&config, rankedSpell)
	warlock.Soulfire = warlock.RegisterSpell(config)
}
