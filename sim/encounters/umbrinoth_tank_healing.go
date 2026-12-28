package encounters

import (
	"time"

	"github.com/wowsims/forever/sim/core"
)

// The first imp wave and the final portals bound the healing windows fitted from logs (EV-0317).
var umbrinothHealingWindowEnds = [...]float64{0.20, 0.34, 0.84, 1.0}

type umbrinothHealingWindow struct {
	end        time.Duration
	multiplier float64
}

func (ai *umbrinothAI) registerTankHealing() {
	tank := ai.boss.CurrentTarget
	if tank == nil {
		return
	}

	var lowSince time.Duration
	tank.RegisterResetEffect(func(_ *core.Simulation) { lowSince = core.NeverExpires })
	tank.SetHealingModelPlan(core.HealingModelPlan{
		BudgetSeconds: ai.tankHealingBudgetSeconds,
		ShouldAdvance: func(sim *core.Simulation, scheduledAt time.Duration) bool {
			health := tank.CurrentHealthPercent()
			if health > 0 && health <= 0.4 {
				lowSince = min(lowSince, sim.CurrentTime)
			} else {
				lowSince = core.NeverExpires
			}
			if health <= 0 {
				return false
			}
			if lowSince != core.NeverExpires && sim.CurrentTime-lowSince >= 300*time.Millisecond {
				return true
			}

			cast := &ai.boss.Hardcast
			remaining := cast.Expires - sim.CurrentTime
			return health < 0.8 && cast.ActionID == ai.slash.ActionID && cast.Target == tank &&
				remaining > 0 && remaining <= 1100*time.Millisecond && scheduledAt > cast.Expires
		},
	})
}

func (ai *umbrinothAI) setTankHealingWindows(sim *core.Simulation, pull umbrinothPullProfile) {
	ends := umbrinothHealingWindowEnds
	ends[2] = core.Clamp(ends[2]+0.20-sim.Encounter.ExecuteProportion_20, ends[1], 1)
	var averageHPS, previousEnd float64
	for i, end := range ends {
		averageHPS += pull.healingByPhase[i] * (end - previousEnd)
		previousEnd = end
	}
	normalization := pull.healingHPS / (averageHPS * umbrinothReferenceHPS)
	for i, end := range ends {
		ai.healingWindows[i] = umbrinothHealingWindow{
			end:        time.Duration(float64(sim.Duration) * end),
			multiplier: pull.healingByPhase[i] * normalization,
		}
	}
}

func (ai *umbrinothAI) tankHealingBudgetSeconds(_ *core.Simulation, from, to time.Duration) float64 {
	var seconds float64
	var start time.Duration
	for _, window := range ai.healingWindows {
		covered := max(0, min(to, window.end)-max(from, start))
		seconds += covered.Seconds() * window.multiplier
		start = window.end
	}
	return seconds
}
