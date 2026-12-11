package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Tranquility
// https://www.wowhead.com/forever/spell=9863
//
// A channel that heals the druid's party for 285 every 2 sec for 10 sec.
//
// Its ticks take Genesis but not Gift of Nature, and crit as the other heals do (EV-0274). Each tick
// heals the whole party, pets included.
func (druid *Druid) registerTranquility(_ int32, rank *spelldata.Spell) {
	// A party area aura, which PeriodicEffect does not read.
	tick := rank.Effect(dbcenums.A_PERIODIC_HEAL, 0)

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = spelldata.DotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	// The channel ticks faster with cast speed, as Hurricane's does.
	config.Hot.AffectedByCastSpeed = true
	config.Hot.OnTick = func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
		for _, agent := range druid.Party.PlayersAndPets {
			dot.Spell.CalcAndDealPeriodicHealing(sim, &agent.GetCharacter().Unit, tick.Average(), dot.Spell.OutcomeTickHealingCrit)
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.Hot(&druid.Unit).Apply(sim)
	}

	druid.RegisterSpell(config)
}
