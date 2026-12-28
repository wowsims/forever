package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 5 last. Rank 1 is the talent's own spell. The ranks share
// one hit debuff, which a lower rank lands under a higher rank's dot while its own dot stays off.
func (druid *Druid) registerInsectSwarmSpell() {
	auras := druid.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return buffs.NewSpellDataInsectSwarmAura(target, true, 0)
	})
	spellData.InsectSwarm.Each(func(_ int32, rank *spelldata.Spell) {
		druid.InsectSwarm = druid.registerInsectSwarmRank(rank, auras)
	})
}

func (druid *Druid) registerInsectSwarmRank(rank *spelldata.Spell, auras core.AuraArray) *DruidSpell {
	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.Dot = spelldata.DotConfig(rank, rank.PeriodicEffect())
	// A tick takes its Spell Piercing bonus at the full share (EV-0142).
	config.Flags |= core.SpellFlagFullResistanceTicks
	// A duration mod such as Nature's Splendor's lengthens the hit debuff through it, as it does the dot.
	config.RelatedAuraArrays = auras.ToMap()

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
			auras.Get(target).Activate(sim)
		}
		spell.DealOutcome(sim, result)
	}

	return druid.RegisterSpell(config)
}
