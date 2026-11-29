package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/stats"
)

// A gain in maximum mana or health before the pull raises the current amount by as much, and keeps
// what the prepull spent spent. From the pull on, a gain raises only the maximum.
func TestPrepullMaxResourceGainRaisesCurrent(t *testing.T) {
	for _, tc := range []struct {
		name    string
		at      time.Duration
		want    func(before, gain float64) float64
		current func(*FakeRageWarrior) float64
		stat    stats.Stat
		spend   func(*Simulation, *FakeRageWarrior)
	}{
		{"mana before the pull", -time.Second, func(b, g float64) float64 { return b + g },
			(*FakeRageWarrior).CurrentMana, stats.Mana,
			func(sim *Simulation, fw *FakeRageWarrior) { fw.SpendMana(sim, 300, fw.manaCastingMetrics) }},
		{"mana at the pull", 0, func(b, _ float64) float64 { return b },
			(*FakeRageWarrior).CurrentMana, stats.Mana,
			func(sim *Simulation, fw *FakeRageWarrior) { fw.SpendMana(sim, 300, fw.manaCastingMetrics) }},
		{"health before the pull", -time.Second, func(b, g float64) float64 { return b + g },
			(*FakeRageWarrior).CurrentHealth, stats.Health,
			func(sim *Simulation, fw *FakeRageWarrior) { fw.RemoveHealth(sim, 300) }},
		{"health at the pull", 0, func(b, _ float64) float64 { return b },
			(*FakeRageWarrior).CurrentHealth, stats.Health,
			func(sim *Simulation, fw *FakeRageWarrior) { fw.RemoveHealth(sim, 300) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ct := newManaTickTest(func(char *Character) *Spell {
				char.initialStats[stats.Health] = 10000
				char.initialStatsWithoutDeps[stats.Health] = 10000
				return char.RegisterSpell(recordedSpellConfig(910400, new([]time.Duration)))
			})
			ct.sim.CurrentTime = tc.at
			tc.spend(ct.sim, ct.fw)
			before := tc.current(ct.fw)
			ct.fw.AddStatDynamic(ct.sim, tc.stat, 500)
			if got, want := tc.current(ct.fw), tc.want(before, 500); math.Abs(got-want) > 1e-9 {
				t.Errorf("current %v after a gain of 500 from %v, want %v", got, before, want)
			}
		})
	}
}
