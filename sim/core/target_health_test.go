package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

func executeTestSim(duration, p20, p35 float64, numTargets int) *Simulation {
	return setupFakeRageSimFrom(executeTestRequest(duration, p20, p35, numTargets))
}

func executeTestRequest(duration, p20, p35 float64, numTargets int) *proto.RaidSimRequest {
	request := fakeRageSimRequest()
	request.Encounter.Duration = duration
	request.Encounter.ExecuteProportion_20 = p20
	request.Encounter.ExecuteProportion_35 = p35
	request.Encounter.Targets = nil
	for range numTargets {
		request.Encounter.Targets = append(request.Encounter.Targets,
			&proto.Target{Name: "target", Level: 63, MobType: proto.MobType_MobTypeHumanoid, SwingSpeed: 2})
	}
	return request
}

func TestPlainExecuteCrossingsFollowTheProportions(t *testing.T) {
	for _, tc := range []struct {
		duration, p20, p35 float64
	}{
		{180, 0.2, 0.35},
		{187.3, 0.137, 0.291},
		{300, 0, 0},
		{300, 1, 1},
		{60, 0, 1},
		{91.7, 0.25, 0.25},
	} {
		sim := executeTestSim(tc.duration, tc.p20, tc.p35, 1)
		target := sim.Encounter.AllTargets[0]
		want35 := time.Duration((1 - tc.p35) * float64(sim.Duration))
		want20 := time.Duration((1 - tc.p20) * float64(sim.Duration))
		want25 := want35 + (want20-want35)*2/3
		if got := target.executeAt25; math.Abs(float64(got-want25)) > 1 {
			t.Errorf("%v s with %v/%v: 25%% at %v, want %v, two thirds of the way from 35%% to 20%%", tc.duration, tc.p35, tc.p20, got, want25)
		}
		if got := target.executeAt35; got != want35 {
			t.Errorf("%v s with %v/%v: 35%% at %v, want %v", tc.duration, tc.p35, tc.p20, got, want35)
		}
		if got := target.executeAt20; got != want20 {
			t.Errorf("%v s with %v/%v: 20%% at %v, want %v", tc.duration, tc.p35, tc.p20, got, want20)
		}
	}
}

func TestExecutePhasesPerTarget(t *testing.T) {
	sim := executeTestSim(180, 0.2, 0.35, 2)
	first, second := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]
	player := &sim.Raid.Parties[0].Players[0].(*FakeRageWarrior).Unit
	rot := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior).Rotation

	// A plain encounter gives every target the same crossing times, so the test gives the two their own.
	first.executeAt35, first.executeAt25, first.executeAt20 = 50*time.Second, 70*time.Second, 80*time.Second
	second.executeAt35, second.executeAt25, second.executeAt20 = 15*time.Second, 18*time.Second, 20*time.Second
	sim.Encounter.updateNextExecuteDuration(sim)

	currentTarget20 := rot.newValueIsExecutePhase(&proto.APLValueIsExecutePhase{Threshold: proto.APLValueIsExecutePhase_E20}, nil)
	secondTarget20 := rot.newValueIsExecutePhase(&proto.APLValueIsExecutePhase{
		Threshold:  proto.APLValueIsExecutePhase_E20,
		TargetUnit: &proto.UnitReference{Type: proto.UnitReference_Target, Index: 1},
	}, nil)

	for _, step := range []struct {
		at                    time.Duration
		first, second         int32
		currentAPL, secondAPL bool
	}{
		{10 * time.Second, 0, 0, false, false},
		{17 * time.Second, 0, 35, false, false},
		{18 * time.Second, 0, 25, false, false},
		{20 * time.Second, 0, 20, false, true},
		{50 * time.Second, 35, 20, false, true},
		{70 * time.Second, 25, 20, false, true},
		{80 * time.Second, 20, 20, true, true},
	} {
		sim.advance(step.at)
		if first.executePhase != step.first || second.executePhase != step.second {
			t.Errorf("at %v the phases are %d and %d, want %d and %d", step.at, first.executePhase, second.executePhase, step.first, step.second)
		}
		if got := currentTarget20.GetBool(sim); got != step.currentAPL {
			t.Errorf("at %v the current target's execute phase 20 reads %t, want %t", step.at, got, step.currentAPL)
		}
		if got := secondTarget20.GetBool(sim); got != step.secondAPL {
			t.Errorf("at %v the second target's execute phase 20 reads %t, want %t", step.at, got, step.secondAPL)
		}
	}
	if player.IsExecutePhase35() {
		t.Error("the player is in the execute phase")
	}
}

// A target is below 25% health from its 25% crossing on, between its 35% and 20% ones, and each
// threshold reads its own phase.
func TestExecutePhase25StartsAtItsCrossing(t *testing.T) {
	sim := executeTestSim(180, 0.2, 0.35, 1)
	target := sim.Encounter.AllTargets[0]
	if !(target.executeAt35 < target.executeAt25 && target.executeAt25 < target.executeAt20) {
		t.Fatalf("the crossings are 35%% at %v, 25%% at %v and 20%% at %v, want them in that order", target.executeAt35, target.executeAt25, target.executeAt20)
	}
	for _, step := range []struct {
		at                        time.Duration
		below35, below25, below20 bool
	}{
		{target.executeAt35 - time.Second, false, false, false},
		{target.executeAt35, true, false, false},
		{target.executeAt25 - time.Millisecond, true, false, false},
		{target.executeAt25, true, true, false},
		{target.executeAt20, true, true, true},
	} {
		sim.advance(step.at)
		got := [3]bool{target.IsBelowExecuteHealth(35), target.IsBelowExecuteHealth(25), target.IsBelowExecuteHealth(20)}
		if want := [3]bool{step.below35, step.below25, step.below20}; got != want {
			t.Errorf("at %v below 35%%, 25%% and 20%% read %v, want %v", step.at, got, want)
		}
	}
	if !target.IsExecutePhase20() {
		t.Error("at the 20% crossing the target is not in phase 20")
	}
}

// Every bonus on one health percent adds up from that phase on, each percent starts with its own phase,
// and a bonus taken away is gone.
func TestStatsBelowHealthAddUpPerHealthPercent(t *testing.T) {
	sim := executeTestSim(180, 0.2, 0.35, 1)
	target := sim.Encounter.AllTargets[0]
	player := &sim.Raid.Parties[0].Players[0].GetCharacter().Unit
	table := player.AttackTables[target.UnitIndex]
	swing := &Spell{Unit: player, SpellSchool: SpellSchoolPhysical, ProcMask: ProcMaskMeleeMHAuto}
	shot := &Spell{Unit: player, SpellSchool: SpellSchoolPhysical, ProcMask: ProcMaskRangedAuto}
	bolt := &Spell{Unit: player, SpellSchool: SpellSchoolFire, ProcMask: ProcMaskSpellDamage}
	// Past the aura crit suppression, so every further point of crit counts in full.
	player.stats[stats.PhysicalCritPercent] += 20
	read := func() [7]float64 {
		return [7]float64{
			swing.MeleeAttackPower(&target.Unit), shot.RangedAttackPower(&target.Unit), swing.BonusDamage(table), bolt.BonusDamage(table),
			swing.PhysicalCritChance(table) * 100, shot.PhysicalCritChance(table) * 100, bolt.SpellCritChance(&target.Unit) * 100,
		}
	}
	base := read()
	expect := func(when string, want [7]float64) {
		t.Helper()
		for i, got := range read() {
			if !WithinToleranceFloat64(want[i], got-base[i], 1e-9) {
				t.Errorf("%s: read %d gains %v, want %v", when, i, got-base[i], want[i])
			}
		}
	}

	player.AddStatsBelowHealth(35, stats.Stats{stats.AttackPower: 10})
	player.AddStatsBelowHealth(25, stats.Stats{stats.AttackPower: 100, stats.RangedAttackPower: 50, stats.PhysicalCritPercent: 6, stats.SpellCritPercent: 5})
	second := stats.Stats{stats.PhysicalDamage: 7, stats.SpellDamage: 30, stats.PhysicalCritPercent: 2, stats.RangedCritPercent: 1}
	player.AddStatsBelowHealth(25, second)

	expect("above 35%", [7]float64{})
	sim.advance(target.executeAt35)
	expect("below 35%", [7]float64{10})
	sim.advance(target.executeAt25)
	expect("below 25%", [7]float64{110, 50, 7, 30, 8, 9, 5})
	player.AddStatsBelowHealth(25, second.Invert())
	expect("below 25% with the second bonus gone", [7]float64{110, 50, 0, 0, 6, 6, 5})
}

func TestExecutePhasesWaitForTheFirstAdvance(t *testing.T) {
	sim := executeTestSim(180, 1, 1, 2)
	targets := sim.Encounter.AllTargets

	if targets[0].IsExecutePhase35() {
		t.Error("the target is in the execute phase before the first advance")
	}
	sim.advance(0)
	for i, target := range targets {
		if !target.IsExecutePhase20() {
			t.Errorf("target %d is in phase %d after the first advance, want 20", i, target.executePhase)
		}
	}
}

func TestExecutePhasesAllocateNothing(t *testing.T) {
	sim := executeTestSim(180, 0.2, 0.35, 3)
	allocs := testing.AllocsPerRun(100, func() {
		sim.Encounter.resetExecutePhases(sim)
		sim.CurrentTime = sim.Duration
		sim.Encounter.advanceExecutePhases(sim)
	})
	if allocs != 0 {
		t.Errorf("an iteration's execute phases allocate %v times", allocs)
	}
}
