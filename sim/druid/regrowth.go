package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Regrowth
// https://www.wowhead.com/forever/spell=9858
//
// Heals a friendly target for 965 to 1077 and another 994 over 21 sec.
//
// The ranks share one HoT: a lower rank on a target with a higher rank's HoT lands its direct heal and
// no HoT (EV-0274). The direct heal's base and its healing power part roll apart (EV-0267).
func (druid *Druid) registerRegrowth(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()
	tick := rank.PeriodicEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = spelldata.DotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicHealing(sim, target, tick.Average(), dot.Spell.OutcomeTickHealingCrit)
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		target = druid.healTarget(target)
		spell.CalcAndDealHealing(sim, target, heal.Roll(sim), spell.OutcomeHealingCrit)
		spell.Hot(target).Apply(sim)
	}

	druid.addHot(druid.RegisterSpell(config), tick)
}
