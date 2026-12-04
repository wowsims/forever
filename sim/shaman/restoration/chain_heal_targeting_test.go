package restoration

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/stats"
)

func TestChainHealPrefersLargerHealthDeficits(t *testing.T) {
	const seed = 79
	sim, sh, targets := healingFixture(t, "")
	chain := sh.GetSpell(core.ActionID{SpellID: 10623})
	if chain == nil {
		t.Fatal("Chain Heal is not registered")
	}
	for i, v := range targets {
		v.EnableHealthBar()
		want := 10000.0
		if i == 1 {
			want = 5000
		}
		v.AddStatDynamic(sim, stats.Health, want-v.MaxHealth())
		if math.Abs(v.MaxHealth()-want) > .01 {
			t.Fatalf("dummy %d max health = %g want %g", i, v.MaxHealth(), want)
		}
	}
	// Index 1: 4000/5000 (80%, 1000 missing); index 3 in the first
	// cast: 8500/10000 (85%, 1500 missing). Absolute and percentage
	// priorities differ for the second overall hit.
	cast := func(pct [4]float64, want [4]bool) (raw, effective float64, amounts [4]float64) {
		t.Helper()
		var before [4]float64
		for i, v := range targets {
			v.SetCurrentHealthPercent(pct[i])
			before[i] = chain.SpellMetrics[v.UnitIndex].TotalHealing
		}
		sim.Reseed(seed)
		chain.SkipCastAndApplyEffects(sim, &targets[0].Unit)
		for i, v := range targets {
			amount := chain.SpellMetrics[v.UnitIndex].TotalHealing - before[i]
			amounts[i] = amount
			raw += amount
			effective += v.CurrentHealth() - pct[i]*v.MaxHealth()
			if (amount > 0) != want[i] {
				t.Errorf("dummy %d raw heal = %.2f; want hit %t", i, amount, want[i])
			}
		}
		return
	}
	fullRaw, fullEffective, full := cast([4]float64{1, 1, 1, 1}, [4]bool{true, true, true, false})
	raw, eff, priority := cast([4]float64{.7, .8, 1, .85}, [4]bool{true, true, false, true})
	if priority[3] <= priority[1] {
		t.Error("Expected larger-deficit dummy to take the higher second hit")
	}
	if math.Abs(raw-fullRaw) > .01 || fullEffective != 0 {
		t.Fatalf("raw %.2f vs %.2f; full health effective %.2f", raw, fullRaw, fullEffective)
	}
	oldEffective := full[0] + math.Min(full[1], 1000)
	t.Logf("same seed / same cast: raw %.2f, synthetic effective %.2f smart vs %.2f original roster on the same injury profile; all-full effective %.2f", raw, eff, oldEffective, fullEffective)
	if eff <= oldEffective {
		t.Fatal("injury-aware route did not improve this synthetic case")
	}
	_, _, moved := cast([4]float64{.7, 1, .8, 1}, [4]bool{true, true, true, false})
	if moved[2] <= moved[1] {
		t.Error("Expected newly injured dummy before a full-health fallback")
	}
}
