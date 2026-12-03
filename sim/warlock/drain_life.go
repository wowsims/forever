package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every trainer rank, for downranking, with rank 6 last.
func (warlock *Warlock) registerDrainLife() {
	spellData.DrainLife.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.DrainLife = warlock.registerDrainLifeRank(rankedSpell)
	})
}

func (warlock *Warlock) registerDrainLifeRank(rankedSpell *spelldata.Spell) *core.Spell {
	drainLifeTick := rankedSpell.PeriodicEffect()

	var heal func(sim *core.Simulation, dealt float64)
	// Heal for the damage each tick dealt
	healOnTick := func(sim *core.Simulation, result *core.SpellResult) {
		heal(sim, result.Damage*warlock.PseudoStats.SelfHealingMultiplier)
	}

	config := warlock.soulSiphonChannelConfig(rankedSpell, drainLifeTick, healOnTick)
	config.ClassSpellMask = WarlockSpellDrainLife
	heal = warlock.RegisterLeechHeal(config)

	return warlock.RegisterSpell(config)
}
