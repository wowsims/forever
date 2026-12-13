package core

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/stats"
)

var prepullResources = []struct {
	stat    stats.Stat
	current func(*FakeRageWarrior) float64
	spend   func(*Simulation, *FakeRageWarrior)
}{
	{stats.Mana, (*FakeRageWarrior).CurrentMana,
		func(sim *Simulation, fw *FakeRageWarrior) { fw.SpendMana(sim, 300, fw.manaCastingMetrics) }},
	{stats.Health, (*FakeRageWarrior).CurrentHealth,
		func(sim *Simulation, fw *FakeRageWarrior) { fw.RemoveHealth(sim, 300) }},
}

func newPrepullResourceTest(at time.Duration) *channelTest {
	ct := newManaTickTest(func(char *Character) *Spell {
		char.initialStats[stats.Health] = 10000
		char.initialStatsWithoutDeps[stats.Health] = 10000
		return char.RegisterSpell(recordedSpellConfig(910400, new([]time.Duration)))
	})
	ct.sim.CurrentTime = at
	return ct
}

// A gain in maximum mana or health before the pull raises the current amount by as much, and what the
// prepull took stays lost. From the pull on, a gain raises only the maximum.
func TestPrepullMaxResourceGainRaisesCurrent(t *testing.T) {
	for _, tc := range prepullResources {
		for _, at := range []time.Duration{-time.Second, 0} {
			t.Run(fmt.Sprintf("%s at %v", tc.stat.StatName(), at), func(t *testing.T) {
				ct := newPrepullResourceTest(at)
				tc.spend(ct.sim, ct.fw)
				before := tc.current(ct.fw)
				ct.fw.AddStatDynamic(ct.sim, tc.stat, 500)
				want := before
				if at < 0 {
					want += 500
				}
				if got := tc.current(ct.fw); math.Abs(got-want) > 1e-9 {
					t.Errorf("current %v after a gain of 500 from %v, want %v", got, before, want)
				}
			})
		}
	}
}

// A gain taken back before the pull leaves the current amount where the prepull left it.
func TestPrepullMaxResourceGainThenLossKeepsCurrent(t *testing.T) {
	for _, tc := range prepullResources {
		t.Run(tc.stat.StatName(), func(t *testing.T) {
			ct := newPrepullResourceTest(-time.Second)
			tc.spend(ct.sim, ct.fw)
			before := tc.current(ct.fw)
			ct.fw.AddStatDynamic(ct.sim, tc.stat, 500)
			ct.fw.AddStatDynamic(ct.sim, tc.stat, -500)
			if got := tc.current(ct.fw); math.Abs(got-before) > 1e-9 {
				t.Errorf("current %v after a gain of 500 and its loss, want %v", got, before)
			}
		})
	}
}

// An effect that heals by its own gain before the pull heals by that gain once.
func TestPrepullUpdateMaxHealthHealsOnce(t *testing.T) {
	ct := newPrepullResourceTest(-time.Second)
	ct.fw.RemoveHealth(ct.sim, 300)
	before := ct.fw.CurrentHealth()
	ct.fw.UpdateMaxHealth(ct.sim, 500, ct.fw.NewHealthMetrics(ActionID{SpellID: 910401}))
	if got := ct.fw.CurrentHealth(); math.Abs(got-(before+500)) > 1e-9 {
		t.Errorf("current health %v after a 500 gain from %v, want %v", got, before, before+500)
	}
}
