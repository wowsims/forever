package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A Rejuvenation or Regrowth rank, which Swiftmend reads and whose expiry Bloom heals on.
type druidHot struct {
	spell *DruidSpell
	tick  float64 // The tick's base amount, before healing power and multipliers.
}

func (druid *Druid) addHot(spell *DruidSpell, tick *spelldata.Effect) {
	druid.hots = append(druid.hots, druidHot{spell: spell, tick: tick.Average()})
}

// Swiftmend (talent)
// https://www.wowhead.com/forever/spell=18562
//
// Heals the target for one full duration of the druid's Rejuvenation or Regrowth on it, the larger
// when both are up, and consumes neither (EV-0274).
//
// The total is the HoT's own: every tick it would heal at the healing power of the cast, under the
// HoT's multipliers and over its tick count, Nature's Splendor included (EV-0274). Gift of Nature's and
// Genesis's direct effects name Swiftmend's class flags and add nothing on top.
func (druid *Druid) registerSwiftmend() {
	config := spelldata.SpellConfig(&druid.Unit, spellData.Swiftmend.Highest(), spelldata.Magic(core.ProcMaskSpellHealing))
	config.Flags |= core.SpellFlagIgnoreAttackerModifiers
	config.BonusCoefficient = 0
	config.DirectVariance = 0
	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return druid.swiftmendAmount(druid.healTarget(target)) > 0
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		target = druid.healTarget(target)
		spell.CalcAndDealHealing(sim, target, druid.swiftmendAmount(target), spell.OutcomeHealingCrit)
	}
	druid.Swiftmend = druid.RegisterSpell(config)
}

// The larger full-duration total of the druid's Rejuvenation and Regrowth on the target, or 0.
func (druid *Druid) swiftmendAmount(target *core.Unit) float64 {
	best := 0.0
	for _, hot := range druid.hots {
		dot := hot.spell.Hot(target)
		if dot == nil || !dot.IsActive() {
			continue
		}
		tick := (hot.tick + dot.BonusCoefficient*hot.spell.HealingPower(target)) * dot.CasterPeriodicHealingMultiplier()
		best = max(best, tick*float64(dot.ExpectedTickCount()))
	}
	return best
}
