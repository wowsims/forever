package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) registerRiptide() {
	spellData.Riptide.Each(func(_ int32, row *spelldata.Spell) {
		tick := row.PeriodicEffect()
		config := shaman.healConfig(row)
		config.Hot = spelldata.DotConfig(row, tick, spelldata.RankLabel(row, &shaman.Unit))
		// Different ranks from one caster can coexist (EV-0281).
		config.Hot.RankGroup = ""
		config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.Spell.CalcAndDealPeriodicHealing(sim, target, tick.Average(), dot.Spell.OutcomeTickHealingCrit)
		}
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			hot := spell.Hot(target)
			hot.Apply(sim)
			if spelldata.RestorationTuningPreview && hot.IsActive() {
				hot.TickOnce(sim)
			}
		}
		shaman.riptides = append(shaman.riptides, riptideRank{
			spell:      shaman.RegisterSpell(config),
			multiplier: 1 + row.EffectN(3).Percent(),
		})
	})
}

type riptideRank struct {
	spell      *core.Spell
	multiplier float64
}

// The primary target's HoT boosts the cast without removing the HoT.
func (shaman *Shaman) riptideChainHealMultiplier(target *core.Unit) float64 {
	for _, riptide := range shaman.riptides {
		if riptide.spell.Hot(target).IsActive() {
			return riptide.multiplier
		}
	}
	return 1
}
