package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// E_HEALTH_LEECH: the caster heals for the damage dealt, less what the target's level takes off. The fear (effect 2) does
// not affect sims.
func (warlock *Warlock) registerDeathCoil() {
	rankedSpell := spellData.DeathCoil.ByID(17926)
	deathCoilHit := rankedSpell.EffectN(1)

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellDeathCoil
	heal := warlock.RegisterLeechHeal(config)

	// Roll the damage and to hit, then land it after the travel time and heal for what it dealt
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, deathCoilHit.Roll(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealCastResult(sim, result)
		spell.WaitTravelTime(sim, target, func(sim *core.Simulation) {
			spell.DealDamage(sim, result)
			heal(sim, target, result.Damage*warlock.PseudoStats.SelfHealingMultiplier)
		})
	}

	config.ExpectedInitialDamage = spelldata.ExpectedHit(rankedSpell)

	warlock.RegisterSpell(config)
}
