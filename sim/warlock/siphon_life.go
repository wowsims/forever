package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 4 last. Rank 1 is the talent's own spell.
func (warlock *Warlock) registerSiphonLifeSpell() {
	spellData.SiphonLife.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.SiphonLife = warlock.registerSiphonLifeRank(rankedSpell)
	})
}

// A periodic leech: each tick heals the caster for what it deals.
func (warlock *Warlock) registerSiphonLifeRank(rankedSpell *spelldata.Spell) *core.Spell {
	siphonLifeTick := rankedSpell.PeriodicEffect()

	healthMetrics := warlock.NewHealthMetrics(core.ActionID{SpellID: rankedSpell.ID})

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellSiphonLife

	// Tick the spell's average, rolling only the crit the spell allows, and heal for the damage dealt
	config.Dot = spelldata.DotConfig(rankedSpell, siphonLifeTick)
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		result := dot.Spell.CalcAndDealPeriodicDamage(sim, target, siphonLifeTick.Average(), rankedSpell.TickOutcome(dot))

		heal := result.Damage * warlock.PseudoStats.SelfHealingMultiplier * warlock.PseudoStats.HealingTakenMultiplier
		warlock.GainHealth(sim, heal, healthMetrics)
	}

	// Roll to hit and apply as dot
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
		spell.DealOutcome(sim, result)
	}

	// Calculate expected damage from the spell's average tick
	config.ExpectedTickDamage = func(sim *core.Simulation, target *core.Unit, spell *core.Spell, _ bool) *core.SpellResult {
		return spell.CalcPeriodicDamage(sim, target, siphonLifeTick.Average(), rankedSpell.ExpectedMagicTickOutcome(spell))
	}

	spell := warlock.RegisterSpell(config)
	warlock.afflictionDots = append(warlock.afflictionDots, spell)
	return spell
}
