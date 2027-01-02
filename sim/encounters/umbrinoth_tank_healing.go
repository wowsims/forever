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

func (ai *umbrinothAI) tankHealingBudgetSeconds(from, to time.Duration) float64 {
	var seconds float64
	var start time.Duration
	for _, window := range ai.healingWindows {
		covered := max(0, min(to, window.end)-max(from, start))
		seconds += covered.Seconds() * window.multiplier
		start = window.end
	}
	return seconds
}
