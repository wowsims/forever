package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Bounces use the configured friendly dummies in roster order. Live ally selection is not modeled.
func (shaman *Shaman) RegisterChainHeal() {
	dummies := shaman.Env.Raid.GetTargetDummies()
	spellData.ChainHeal.Each(func(_ int32, row *spelldata.Spell) {
		heal := row.HealEffect()
		config := shaman.healConfig(row)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			base := spell.DamageMultiplier
			multiplier := base * shaman.riptideChainHealMultiplier(target)
			results := make([]*core.SpellResult, 0, int(heal.ChainTargets))
			hit := func(unit *core.Unit) {
				spell.DamageMultiplier = multiplier
				results = append(results, spell.CalcHealing(sim, unit, heal.Average(), spell.OutcomeHealingCrit))
				multiplier *= float64(heal.ChainAmp)
			}
			hit(target)
			for _, dummy := range dummies {
				if len(results) >= int(heal.ChainTargets) {
					break
				}
				if &dummy.Unit != target {
					hit(&dummy.Unit)
				}
			}
			spell.DamageMultiplier = base
			for _, result := range results {
				spell.DealHealing(sim, result)
			}
		}
		shaman.RegisterSpell(config)
	})
}
