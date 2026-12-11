package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rejuvenation
// https://www.wowhead.com/forever/spell=9841
//
// Heals the target for 644 over 12 sec.
//
// Each tick reads healing power when it lands and rolls its own crit (EV-0274).
func (druid *Druid) registerRejuvenation(_ int32, rank *spelldata.Spell) *DruidSpell {
	tick := rank.PeriodicEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = spelldata.DotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicHealing(sim, target, tick.Average(), dot.Spell.OutcomeTickHealingCrit)
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Hot(druid.healTarget(target)).Apply(sim)
	}

	spell := druid.RegisterSpell(config)
	druid.addHot(spell, tick)
	return spell
}
