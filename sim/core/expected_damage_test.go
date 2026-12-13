package core

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core/stats"
)

func TestExpectedDamageSkipsWholeHitVariance(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
	spell := fa.Spell
	target := sim.Encounter.ActiveTargetUnits[0]

	spell.WholeHitVariance = 0.2
	spell.expectedInitialDamageInternal = func(sim *Simulation, target *Unit, spell *Spell, _ bool) *SpellResult {
		return spell.CalcDamage(sim, target, 100, spell.OutcomeExpectedMagicAlwaysHit)
	}

	expected := spell.ExpectedInitialDamage(sim, target)
	for range 20 {
		if again := spell.ExpectedInitialDamage(sim, target); again != expected {
			t.Fatalf("expected damage rolled: %.4f then %.4f", expected, again)
		}
	}

	rolled := map[float64]bool{}
	for range 20 {
		result := spell.CalcDamage(sim, target, 100, spell.OutcomeAlwaysHit)
		rolled[result.Damage] = true
		result.inUse = false
	}
	if len(rolled) < 2 {
		t.Fatalf("a cast's damage should still roll over WholeHitVariance, got %v", rolled)
	}
}

// A cast rolls only the spell power it adds, within ±BonusVariance/2, and an expected-damage call rolls nothing.
func TestBonusVarianceRollsTheBonusAlone(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
	spell := fa.Spell
	target := sim.Encounter.ActiveTargetUnits[0]
	spell.BonusVariance = 0.2
	spell.BonusCoefficient = 1

	hit := func() float64 {
		result := spell.CalcDamage(sim, target, 100, spell.OutcomeAlwaysHit)
		result.inUse = false
		return result.Damage
	}
	perPoint := hit() / 100
	for range 20 {
		if got := hit(); got != perPoint*100 {
			t.Fatalf("a cast with no spell power dealt %v, then %v: the base rolled", perPoint*100, got)
		}
	}

	fa.AddStatsDynamic(sim, stats.Stats{stats.SpellDamage: 100})
	rolled := map[float64]bool{}
	for range 20 {
		got := hit()
		if got < perPoint*190-1e-9 || got > perPoint*210+1e-9 {
			t.Fatalf("a cast dealt %v, want the base and 90 to 110 spell power, %v to %v", got, perPoint*190, perPoint*210)
		}
		rolled[got] = true
	}
	if len(rolled) < 2 {
		t.Fatalf("a cast's spell power should roll over BonusVariance, got %v", rolled)
	}

	spell.expectedInitialDamageInternal = func(sim *Simulation, target *Unit, spell *Spell, _ bool) *SpellResult {
		return spell.CalcDamage(sim, target, 100, spell.OutcomeExpectedMagicAlwaysHit)
	}
	for range 5 {
		if got := spell.ExpectedInitialDamage(sim, target); math.Abs(got-perPoint*200) > 1e-9 {
			t.Fatalf("expected damage is %v, want %v with the spell power unrolled", got, perPoint*200)
		}
	}
}
