package buffs

import (
	"time"

	"github.com/wowsims/forever/sim/core"
)

func SlowAura(target *core.Unit) *core.Aura {
	return castSlowReductionAura(target, "Slow", 31589, 1.5, time.Second*15)
}

func castSlowReductionAura(target *core.Unit, label string, spellID int32, multiplier float64, duration time.Duration) *core.Aura {
	aura := target.GetOrRegisterAura(core.Aura{Label: label, ActionID: core.ActionID{SpellID: spellID}, Duration: duration})
	slowEffect(aura, "CastSpdReduction", multiplier, func(unit *core.Unit, sim *core.Simulation, factor float64) {
		unit.MultiplyCastSpeed(sim, factor)
		unit.MultiplyRangedSpeed(sim, factor)
	})
	return aura
}

// A slow on casts alone, in the category Slow's cast and ranged slow takes: only the strongest applies.
func CastSpeedReductionEffect(aura *core.Aura, castTimeMultiplier float64) *core.ExclusiveEffect {
	return slowEffect(aura, "CastSpdReduction", castTimeMultiplier, (*core.Unit).MultiplyCastSpeed)
}

// The slot every slow on attacks bids in: the one Thunder Clap's melee haste takes, so only the
// strongest applies.
var AtkSpeedReductionCategory = core.ExclusiveStatCategory(ThunderClapCategory, "MeleeSpeedMultiplier", true)

func AtkSpeedReductionEffect(aura *core.Aura, speedMultiplier float64) *core.ExclusiveEffect {
	return slowEffect(aura, AtkSpeedReductionCategory, speedMultiplier, (*core.Unit).MultiplyAttackSpeed)
}

// The aura's slow in the category, where only the strongest applies. On an aura that stacks, multiplier is one stack's and
// each stack lengthens the time by as much again.
func slowEffect(aura *core.Aura, category string, multiplier float64, apply func(*core.Unit, *core.Simulation, float64)) *core.ExclusiveEffect {
	// How far from 1 the applied factor is, which is the scale every member of the category bids on.
	bid := func(stacks int32) float64 { return 1 - 1/(1+(multiplier-1)*float64(stacks)) }
	effect := aura.NewExclusiveEffect(category, false, core.ExclusiveEffect{
		Priority: bid(core.TernaryInt32(aura.MaxStacks > 0, 0, 1)),
		OnGain:   func(ee *core.ExclusiveEffect, sim *core.Simulation) { apply(ee.Aura.Unit, sim, 1-ee.Priority) },
		OnExpire: func(ee *core.ExclusiveEffect, sim *core.Simulation) { apply(ee.Aura.Unit, sim, 1/(1-ee.Priority)) },
	})
	if aura.MaxStacks > 0 {
		aura.ApplyOnStacksChange(func(_ *core.Aura, sim *core.Simulation, _ int32, stacks int32) {
			effect.SetPriority(sim, bid(stacks))
		})
	}
	return effect
}
