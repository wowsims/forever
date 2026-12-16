package shaman

import (
	"cmp"
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The dummy roster represents allies in jump range. Known health deficits take priority;
// equal deficits and untracked health use roster order.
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
			for _, dummy := range chainHealBounceOrder(dummies, target) {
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

func chainHealBounceOrder(dummies []*core.TargetDummy, primary *core.Unit) []*core.TargetDummy {
	missingHealth := func(dummy *core.TargetDummy) float64 {
		if &dummy.Unit == primary || !dummy.HasHealthBar() {
			return 0
		}
		return max(0, dummy.MaxHealth()-dummy.CurrentHealth())
	}
	for _, dummy := range dummies {
		if missingHealth(dummy) > 0 {
			ordered := slices.Clone(dummies)
			slices.SortStableFunc(ordered, func(a, b *core.TargetDummy) int {
				return cmp.Compare(missingHealth(b), missingHealth(a))
			})
			return ordered
		}
	}
	return dummies
}
