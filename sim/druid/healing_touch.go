package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Healing Touch
// https://www.wowhead.com/forever/spell=9889
//
// Heals a friendly target for 1788 to 2105.
//
// The base and the healing power part roll apart (EV-0267).
func (druid *Druid) registerHealingTouch(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealHealing(sim, druid.healTarget(target), heal.Roll(sim), spell.OutcomeHealingCrit)
	}

	druid.RegisterSpell(config)
}
