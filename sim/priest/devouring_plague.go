package priest

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var DevouringPlagueRankMap = spellData.DevouringPlague

func (priest *Priest) registerDevouringPlagueSpell(_ int32, rank *spelldata.Spell) {
	tick := rank.PeriodicEffect()

	config := priest.periodicDamageSpellConfig(rank, PriestSpellDevouringPlague)
	heal := priest.RegisterLeechHeal(config)
	// A tick meets the target's full resistance (EV-0142).
	config.Flags |= core.SpellFlagFullResistanceTicks
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		result := dot.Spell.CalcAndDealPeriodicDamage(sim, target, tick.Roll(sim), rank.TickOutcome(dot))
		heal(sim, target, result.Damage)
	}

	priest.RegisterSpell(config)
}
