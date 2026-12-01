package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) RegisterDirectHeals() {
	for _, ladder := range []spelldata.Ladder{spellData.HealingWave, spellData.LesserHealingWave} {
		ladder.Each(func(_ int32, row *spelldata.Spell) {
			heal := row.HealEffect()
			config := shaman.healConfig(row)
			config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealHealing(sim, target, heal.Average(), spell.OutcomeHealingCrit)
			}
			shaman.RegisterSpell(config)
		})
	}
}

func (shaman *Shaman) healConfig(row *spelldata.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&shaman.Unit, row, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return target != nil && target.Type != core.EnemyUnit
	}
	return config
}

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

func (shaman *Shaman) registerRiptide() {
	spellData.Riptide.Each(func(_ int32, row *spelldata.Spell) {
		tick := row.PeriodicEffect()
		config := shaman.healConfig(row)
		config.Hot = spelldata.DotConfig(row, tick, spelldata.RankLabel(row, &shaman.Unit))
		config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.Spell.CalcAndDealPeriodicHealing(sim, target, tick.Average(), dot.Spell.OutcomeTickHealingCrit)
		}
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for _, rank := range shaman.riptides {
				if rank.spell != spell {
					rank.spell.Hot(target).Deactivate(sim)
				}
			}
			spell.Hot(target).Apply(sim)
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
