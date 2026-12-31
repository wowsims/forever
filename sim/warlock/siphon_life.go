package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A periodic leech: each tick heals the caster for what it deals, less what the target's level takes off.
func (warlock *Warlock) registerSiphonLifeRank(rankedSpell *spelldata.Spell) *core.Spell {
	siphonLifeTick := rankedSpell.PeriodicEffect()

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellSiphonLife
	heal := warlock.RegisterLeechHeal(config)

	// Tick the spell's average, rolling only the crit the spell allows, and heal for the damage dealt
	config.Dot = spelldata.DotConfig(rankedSpell, siphonLifeTick)
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		result := dot.Spell.CalcAndDealPeriodicDamage(sim, target, siphonLifeTick.Average(), rankedSpell.TickOutcome(dot))
		heal(sim, target, result.Damage*warlock.PseudoStats.SelfHealingMultiplier)
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndApplyDot(sim, target, spell.OutcomeMagicHitNoHitCounter)
	}

	config.ExpectedTickDamage = spelldata.ExpectedTick(rankedSpell, siphonLifeTick)

	spell := warlock.RegisterSpell(config)
	warlock.afflictionDots = append(warlock.afflictionDots, spell)
	return spell
}
