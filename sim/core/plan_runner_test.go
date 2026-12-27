package core

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

const planTestDuration = 100 * time.Second

func planTestTarget() *proto.Target {
	return &proto.Target{Name: "target", Level: 63, MobType: proto.MobType_MobTypeHumanoid}
}

func planTestRequest(numTargets int, plan *proto.EncounterPlan) *proto.RaidSimRequest {
	targets := make([]*proto.Target, numTargets)
	for i := range targets {
		targets[i] = planTestTarget()
	}
	return &proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: 100},
		Raid: &proto.Raid{
			Parties: []*proto.Party{{
				Players: []*proto.Player{{
					Name:      "Warrior",
					Class:     proto.Class_ClassWarrior,
					Race:      proto.Race_RaceHuman,
					Buffs:     &proto.IndividualBuffs{},
					Spec:      &proto.Player_ProtectionWarrior{},
					Equipment: &proto.EquipmentSpec{},
					Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
				}},
				Buffs: &proto.PartyBuffs{},
			}},
		},
		Encounter: &proto.Encounter{Targets: targets, Duration: planTestDuration.Seconds(), Plan: plan},
	}
}

// A sim of the fake Protection Warrior, which only auto attacks, reset and through the prepull. register runs
// while the environment is constructing, so it may register auras.
func setupPlanSim(request *proto.RaidSimRequest, register func(char *Character)) (*Simulation, *FakeFearWarrior) {
	sim := NewSim(request, simsignals.CreateSignals())
	fw := sim.Raid.Parties[0].Players[0].(*FakeFearWarrior)
	if register != nil {
		sim.Environment.State = Constructed
		register(&fw.Character)
		sim.Environment.State = Finalized
	}
	sim.Reset()
	sim.PrePull()
	return sim, fw
}

func planAt(fraction float64) time.Duration {
	return time.Duration(fraction * float64(planTestDuration))
}

func testAddWave(count int32, spawn, lifetime float64, repeat *proto.PlanRepeat) *proto.AddWave {
	adds := make([]*proto.Target, count)
	for i := range adds {
		adds[i] = planTestTarget()
	}
	return &proto.AddWave{
		Name:                 "adds",
		Adds:                 adds,
		Spawn:                &proto.PlanTime{At: spawn},
		Lifetime:             lifetime,
		Repeat:               repeat,
		ExecuteProportion_20: 0.25,
		ExecuteProportion_35: 0.5,
		KillShare:            1,
	}
}

// The times of every log line holding text, over one iteration.
func logTimes(sim *Simulation, text string) *[]time.Duration {
	times := &[]time.Duration{}
	sim.Log = func(message string, vals ...interface{}) {
		if strings.Contains(fmt.Sprintf(message, vals...), text) {
			*times = append(*times, sim.CurrentTime)
		}
	}
	return times
}

// Checks through Is Execute Phase on the target that it enters 35% at at35 and 20% at at20, fractions of the fight,
// each to the millisecond.
func checkExecuteCrossings(t *testing.T, sim *Simulation, rot *APLRotation, targetIndex int32, at35, at20 float64) {
	t.Helper()
	phase := func(threshold proto.APLValueIsExecutePhase_ExecutePhaseThreshold) APLValue {
		return planValue(t, rot, threshold.String(), &proto.APLValue{Value: &proto.APLValue_IsExecutePhase{
			IsExecutePhase: &proto.APLValueIsExecutePhase{Threshold: threshold, TargetUnit: planTargetRef(targetIndex)},
		}})
	}
	in35, in20 := phase(proto.APLValueIsExecutePhase_E35), phase(proto.APLValueIsExecutePhase_E20)
	for _, step := range []struct {
		at     time.Duration
		want35 bool
		want20 bool
	}{
		{planAt(at35) - time.Millisecond, false, false},
		{planAt(at35) + time.Millisecond, true, false},
		{planAt(at20) - time.Millisecond, true, false},
		{planAt(at20) + time.Millisecond, true, true},
	} {
		runLifecycleUntil(sim, step.at)
		if got35, got20 := in35.GetBool(sim), in20.GetBool(sim); got35 != step.want35 || got20 != step.want20 {
			t.Errorf("execute phases at %s: expected 35%% %v and 20%% %v, got %v and %v", step.at, step.want35, step.want20, got35, got20)
		}
	}
}

func TestPlanDowntimeTakesTheTargetAwayAndBringsItBack(t *testing.T) {
	plan := &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{
		{TargetIndex: 0, Start: &proto.PlanTime{At: 0.25}, End: &proto.PlanTime{At: 0.5}, ClearDebuffs: true},
		{TargetIndex: 1, Start: &proto.PlanTime{At: 0.25}, End: &proto.PlanTime{At: 0.5}},
	}}
	var cleared, kept *Aura
	sim, _ := setupPlanSim(planTestRequest(3, plan), func(char *Character) {
		// Timed, since clearing a target's debuffs leaves its permanent ones.
		cleared = char.Env.Encounter.AllTargets[0].RegisterAura(Aura{Label: "Cleared Debuff", Duration: 5 * time.Minute})
		kept = char.Env.Encounter.AllTargets[1].RegisterAura(Aura{Label: "Kept Debuff", Duration: 5 * time.Minute})
	})
	first, second := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]
	cleared.Activate(sim)
	kept.Activate(sim)

	runLifecycleUntil(sim, planAt(0.25)-time.Millisecond)
	if !first.IsEnabled() || !second.IsEnabled() {
		t.Fatal("before the downtime: expected both targets active")
	}

	runLifecycleUntil(sim, planAt(0.25))
	if first.IsEnabled() || second.IsEnabled() {
		t.Fatal("at the downtime's start: expected both targets gone")
	}
	if cleared.IsActive() {
		t.Error("a downtime that clears debuffs left the debuff on its target")
	}
	if !kept.IsActive() {
		t.Error("a downtime that keeps debuffs took the debuff off its target")
	}
	if got := first.NextActiveAt(sim); got != planAt(0.5) {
		t.Errorf("next active during the downtime: expected %s, got %s", planAt(0.5), got)
	}
	if got := first.DiesAt(sim); got != sim.Duration {
		t.Errorf("death of a target in a downtime: expected the fight's end %s, got %s", sim.Duration, got)
	}

	runLifecycleUntil(sim, planAt(0.5))
	if !first.IsEnabled() || !second.IsEnabled() {
		t.Fatal("at the downtime's end: expected both targets back")
	}
	if got := first.NextActiveAt(sim); got != sim.CurrentTime {
		t.Errorf("next active of an active target: expected now, got %s", got)
	}
}

func TestPlanBossKeyframesDriveHealthAndExecutePhases(t *testing.T) {
	plan := &proto.EncounterPlan{BossHealth: []*proto.HealthKeyframe{
		{At: 1, HealthPercent: 0},
		{At: 0, HealthPercent: 100},
		{At: 0.5, HealthPercent: 50},
		{At: 0.8, HealthPercent: 20},
	}}
	sim, _ := setupPlanSim(planTestRequest(1, plan), nil)
	boss := sim.Encounter.AllTargets[0]

	for _, step := range []struct {
		at    time.Duration
		phase int32
	}{
		{planAt(0.65) - time.Millisecond, 0},
		{planAt(0.65), 35},
		{planAt(0.75) - time.Millisecond, 35},
		{planAt(0.75), 25},
		{planAt(0.8) - time.Millisecond, 25},
		{planAt(0.8), 20},
	} {
		runLifecycleUntil(sim, step.at)
		if boss.executePhase != step.phase {
			t.Errorf("execute phase at %s: expected %d, got %d", step.at, step.phase, boss.executePhase)
		}
	}
}

// A keyframe below 35% crosses it from full health at the pull, and one above it falls on to 0 at the fight's end.
func TestPlanBossCurveStartsFullAndEndsDead(t *testing.T) {
	for _, tc := range []struct {
		percent    float64
		at35, at20 float64
	}{{20, 0.40625, 0.5}, {40, 0.5625, 0.75}} {
		plan := &proto.EncounterPlan{BossHealth: []*proto.HealthKeyframe{{At: 0.5, HealthPercent: tc.percent}}}
		sim, fw := setupPlanSim(planTestRequest(1, plan), nil)
		boss := planTargetRef(0)
		active := planValue(t, fw.Rotation, "active", &proto.APLValue{Value: &proto.APLValue_TargetIsActive{TargetIsActive: &proto.APLValueTargetIsActive{TargetUnit: boss}}})
		untilDies := planValue(t, fw.Rotation, "untilDies", &proto.APLValue{Value: &proto.APLValue_TimeUntilTargetDies{TimeUntilTargetDies: &proto.APLValueTimeUntilTargetDies{TargetUnit: boss}}})
		if !active.GetBool(sim) {
			t.Errorf("keyframe at %v%%: expected the boss active at the pull", tc.percent)
		}
		if got := untilDies.GetDuration(sim); got != planTestDuration {
			t.Errorf("keyframe at %v%%: expected the boss to die at the fight's end %s, got %s", tc.percent, planTestDuration, got)
		}
		checkExecuteCrossings(t, sim, fw.Rotation, 0, tc.at35, tc.at20)
	}
}

func TestPlanBossCurveKeepsTheKeyframesThatFit(t *testing.T) {
	var keyframes []*proto.HealthKeyframe
	for i := range 20 {
		keyframes = append(keyframes, &proto.HealthKeyframe{At: 0.05 * float64(i+1), HealthPercent: 95 - 5*float64(i)})
	}
	sim, _ := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{BossHealth: keyframes}), nil)
	sim.Cleanup()
	notes := logTimes(sim, "the first 16 are kept")
	sim.runOnce()
	if len(*notes) != 1 {
		t.Errorf("too many keyframes: expected one log line, got %d", len(*notes))
	}
	if got, want := sim.Encounter.AllTargets[0].health.executeAt35, planAt(0.65); got != want {
		t.Errorf("35%% crossing from the kept knots: expected %s, got %s", want, got)
	}
}

func TestPlanBossCurveKeepsTwelveKeyframes(t *testing.T) {
	var keyframes []*proto.HealthKeyframe
	for i := range 12 {
		keyframes = append(keyframes, &proto.HealthKeyframe{At: 0.08 * float64(i+1), HealthPercent: 100 - 8*float64(i+1)})
	}
	sim, fw := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{BossHealth: keyframes}), nil)
	sim.Cleanup()
	notes := logTimes(sim, "are kept")
	sim.reset()
	sim.PrePull()
	if len(*notes) != 0 {
		t.Errorf("12 keyframes fit: expected no log line, got %d", len(*notes))
	}
	// 35% falls between the eighth and ninth keyframes, 20% on the tenth.
	checkExecuteCrossings(t, sim, fw.Rotation, 0, 0.65, 0.8)
}

func TestPlanWaveSpawnsAddsThatDieAtTheirDespawn(t *testing.T) {
	plan := &proto.EncounterPlan{AddWaves: []*proto.AddWave{testAddWave(2, 0.1, 0.2, nil)}}
	kills := 0
	var listener *Aura
	sim, _ := setupPlanSim(planTestRequest(1, plan), func(char *Character) {
		listener = registerDeathListener(char, "Death Listener", nil, func(_ *Aura, _ *Simulation, _ *Unit) { kills++ })
	})
	listener.Activate(sim)

	if got := len(sim.Encounter.AllTargets); got != 3 {
		t.Fatalf("targets: expected the boss and a pool of 2, got %d", got)
	}
	adds := sim.Encounter.AllTargets[1:]
	if sim.Encounter.NumActiveAdds() != 0 {
		t.Fatal("before the spawn: expected no adds")
	}
	if got := adds[0].NextActiveAt(sim); got != planAt(0.1) {
		t.Errorf("next active of an add before its spawn: expected %s, got %s", planAt(0.1), got)
	}

	runLifecycleUntil(sim, planAt(0.15))
	if got := sim.Encounter.NumActiveAdds(); got != 2 {
		t.Fatalf("after the spawn: expected 2 adds, got %d", got)
	}
	for _, add := range adds {
		if got := add.DiesAt(sim); got != planAt(0.3) {
			t.Errorf("add death: expected %s, got %s", planAt(0.3), got)
		}
	}

	for _, step := range []struct {
		at    time.Duration
		phase int32
	}{
		{planAt(0.2) - time.Millisecond, 0},
		{planAt(0.2), 35},
		{planAt(0.25) - time.Millisecond, 25},
		{planAt(0.25), 20},
	} {
		runLifecycleUntil(sim, step.at)
		for i, add := range adds {
			if add.executePhase != step.phase {
				t.Errorf("execute phase of add %d at %s: expected %d, got %d", i, step.at, step.phase, add.executePhase)
			}
		}
	}

	runLifecycleUntil(sim, planAt(0.3))
	if got := sim.Encounter.NumActiveAdds(); got != 0 {
		t.Fatalf("after the despawn: expected no adds, got %d", got)
	}
	if kills != 2 {
		t.Errorf("kills at a kill share of 1: expected 2, got %d", kills)
	}
	for _, add := range adds {
		if got := add.DiesAt(sim); got != NeverExpires {
			t.Errorf("death of a dead add with no spawn left: expected never, got %s", got)
		}
	}
}

// Three adds from 10 s and again from 40 s live 20 s, give or take 15 s: up to 35 s, past the next spawn.
func TestPlanWaveAddsDieApartWithinTheirLifetimeJitter(t *testing.T) {
	wave := testAddWave(3, 0.1, 0.2, &proto.PlanRepeat{Interval: 0.3, Count: 1})
	wave.LifetimeJitter = 0.15
	sim, _ := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}), nil)
	sim.Cleanup()

	shortest, longest := NeverExpires, time.Duration(0)
	for seed := range int64(20) {
		sim.reseedRands(seed)
		skipped := logTimes(sim, "spawn skipped")
		sim.reset()
		sim.PrePull()
		for _, spawn := range []time.Duration{planAt(0.1), planAt(0.4)} {
			runLifecycleUntil(sim, spawn+time.Second)
			lives := map[time.Duration]bool{}
			for _, target := range sim.Encounter.ActiveTargets[1:] {
				life := target.DiesAt(sim) - spawn
				if life < planAt(0.05) {
					continue // One of the first spawn, still up.
				}
				lives[life] = true
				shortest, longest = min(shortest, life), max(longest, life)

				if at := target.health.executeAt35 - spawn; (at - life/2).Abs() > time.Microsecond {
					t.Errorf("seed %d: 35%% health in a life of %s: expected it halfway, got %s", seed, life, at)
				}
			}
			if len(lives) != 3 {
				t.Errorf("seed %d, spawn at %s: expected 3 adds with a lifetime each, got %v", seed, spawn, lives)
			}
		}
		if len(*skipped) > 0 {
			t.Errorf("seed %d: expected a free slot for every add, got %d skipped spawns", seed, len(*skipped))
		}
		sim.Cleanup()
	}
	if shortest < planAt(0.05) || longest > planAt(0.35) || longest-shortest < planAt(0.2) {
		t.Errorf("lifetimes of 20 s give or take 15 s: got %s to %s", shortest, longest)
	}
}

func TestPlanWaveSpawnsEachAddFromItsOwnTemplate(t *testing.T) {
	wave := testAddWave(0, 0.1, 0.2, nil)
	for i, mobType := range []proto.MobType{proto.MobType_MobTypeBeast, proto.MobType_MobTypeDemon, proto.MobType_MobTypeUndead} {
		armor := make([]float64, int(stats.Armor)+1)
		armor[stats.Armor] = float64(1000 * (i + 1))
		wave.Adds = append(wave.Adds, &proto.Target{Name: fmt.Sprintf("add %d", i+1), Level: int32(60 + i), MobType: mobType, Stats: armor})
	}
	plan := &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}
	kills := 0
	var listener *Aura
	sim, _ := setupPlanSim(planTestRequest(1, plan), func(char *Character) {
		listener = registerDeathListener(char, "Death Listener", nil, func(_ *Aura, _ *Simulation, _ *Unit) { kills++ })
	})
	listener.Activate(sim)

	if got := len(sim.Encounter.AllTargets); got != 1+len(wave.Adds) {
		t.Fatalf("targets: expected the boss and one slot per add, got %d", got)
	}
	adds := sim.Encounter.AllTargets[1:]
	for i, add := range adds {
		template := wave.Adds[i]
		if add.Level != template.Level || add.MobType != template.MobType || add.GetStat(stats.Armor) != template.Stats[stats.Armor] {
			t.Errorf("add %d: expected level %d, %s, armor %v from its template, got level %d, %s, armor %v",
				i+1, template.Level, template.MobType, template.Stats[stats.Armor], add.Level, add.MobType, add.GetStat(stats.Armor))
		}
	}

	runLifecycleUntil(sim, planAt(0.15))
	if got := sim.Encounter.NumActiveAdds(); got != len(adds) {
		t.Fatalf("after the spawn: expected %d adds, got %d", len(adds), got)
	}
	for i, add := range adds {
		if got := add.DiesAt(sim); got != planAt(0.3) {
			t.Errorf("add %d death: expected %s, got %s", i+1, planAt(0.3), got)
		}
	}

	runLifecycleUntil(sim, planAt(0.3))
	if got := sim.Encounter.NumActiveAdds(); got != 0 {
		t.Errorf("after the despawn: expected no adds, got %d", got)
	}
	if kills != len(adds) {
		t.Errorf("kills at a kill share of 1: expected %d, got %d", len(adds), kills)
	}
}

func TestPlanMetricsNameTheAddOfEachPoolTarget(t *testing.T) {
	wave := testAddWave(0, 0.1, 0.15, &proto.PlanRepeat{Interval: 0.1})
	wave.Adds = []*proto.Target{planTestTarget(), nil, planTestTarget()}
	encounter := NewEncounter(planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}).Encounter)

	targets := encounter.GetMetricsProto().Targets
	if len(targets) != 5 {
		t.Fatalf("targets: expected the boss and two slots for each add with a target, got %d", len(targets))
	}
	if targets[0].PlanAdd != nil {
		t.Errorf("the boss: expected no add of the plan, got %v", targets[0].PlanAdd)
	}
	for i, wantAdd := range []int32{0, 0, 2, 2} {
		if got := targets[i+1].PlanAdd; got == nil || got.WaveIndex != 0 || got.AddIndex != wantAdd {
			t.Errorf("pool target %d: expected wave 0 add %d, got %v", i+1, wantAdd, got)
		}
	}
}

func TestPlanWaveRepeatsCountTimesOrUntilTheEnd(t *testing.T) {
	for _, tc := range []struct {
		count int32
		want  []time.Duration
	}{
		{2, []time.Duration{planAt(0.1), planAt(0.3), planAt(0.5)}},
		{0, []time.Duration{planAt(0.1), planAt(0.3), planAt(0.5), planAt(0.7), planAt(0.9)}},
	} {
		plan := &proto.EncounterPlan{AddWaves: []*proto.AddWave{
			testAddWave(1, 0.1, 0.05, &proto.PlanRepeat{Interval: 0.2, Count: tc.count}),
		}}
		sim, _ := setupPlanSim(planTestRequest(1, plan), nil)
		sim.Cleanup()
		spawns := logTimes(sim, "spawned")
		sim.runOnce()
		if !slices.Equal(*spawns, tc.want) {
			t.Errorf("count %d: expected spawns at %v, got %v", tc.count, tc.want, *spawns)
		}
	}
}

func TestPlanJitterIsDeterministicAndIndependentOfGear(t *testing.T) {
	plan := &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{
			{TargetIndex: 0, Start: &proto.PlanTime{At: 0.4, Jitter: 0.05}, End: &proto.PlanTime{At: 0.5, Jitter: 0.05}},
		},
		AddWaves: []*proto.AddWave{
			testAddWave(1, 0.1, 0.1, &proto.PlanRepeat{Interval: 0.2, Jitter: 0.05}),
		},
	}
	plan.AddWaves[0].Spawn.Jitter = 0.05
	plan.AddWaves[0].KillShare = 0.5

	type iteration struct {
		spawns, downtimes []time.Duration
		kills             int
	}
	run := func(bonus stats.Stats) ([]iteration, float64) {
		request := planTestRequest(1, plan)
		request.Raid.Parties[0].Players[0].BonusStats = &proto.UnitStats{Stats: bonus.ToProtoArray()}
		kills := 0
		var listener *Aura
		sim, fw := setupPlanSim(request, func(char *Character) {
			listener = registerDeathListener(char, "Death Listener", nil, func(_ *Aura, _ *Simulation, _ *Unit) { kills++ })
		})
		sim.Cleanup()
		var iterations []iteration
		for i := range 20 {
			sim.reseedRands(int64(i))
			spawns := logTimes(sim, "spawned")
			logged := sim.Log
			var downtimes []time.Duration
			sim.Log = func(message string, vals ...interface{}) {
				if strings.Contains(message, "Downtime starts") {
					downtimes = append(downtimes, sim.CurrentTime)
				}
				logged(message, vals...)
			}
			kills = 0
			sim.reset()
			listener.Activate(sim)
			sim.PrePull()
			sim.runPendingActions()
			sim.Cleanup()
			iterations = append(iterations, iteration{spawns: *spawns, downtimes: downtimes, kills: kills})
		}
		return iterations, fw.Metrics.ToProto().Dps.Avg
	}

	base, baseDamage := run(stats.Stats{})
	again, _ := run(stats.Stats{})
	geared, gearedDamage := run(stats.Stats{stats.AttackPower: 1000, stats.HasteRating: 500})
	if baseDamage == gearedDamage {
		t.Fatal("test setup: the bonus stats deal the same damage, so the gear change moves nothing")
	}

	moved := false
	for i := range base {
		if !slices.Equal(base[i].spawns, again[i].spawns) || !slices.Equal(base[i].downtimes, again[i].downtimes) || base[i].kills != again[i].kills {
			t.Errorf("iteration %d: the same seed rolled a different timeline", i)
		}
		if !slices.Equal(base[i].spawns, geared[i].spawns) || !slices.Equal(base[i].downtimes, geared[i].downtimes) || base[i].kills != geared[i].kills {
			t.Errorf("iteration %d: other stats rolled a different timeline: %v / %v kills %d, against %v / %v kills %d",
				i, base[i].spawns, base[i].downtimes, base[i].kills, geared[i].spawns, geared[i].downtimes, geared[i].kills)
		}
		if i > 0 && !slices.Equal(base[i].spawns, base[0].spawns) {
			moved = true
		}
	}
	if !moved {
		t.Error("jitter: expected the spawns to move between iterations")
	}
}

func TestPlanPoolExhaustionSkipsTheSpawn(t *testing.T) {
	plan := &proto.EncounterPlan{AddWaves: []*proto.AddWave{
		testAddWave(1, 0, 1, &proto.PlanRepeat{Interval: 0.01}),
		{Name: "no adds", Lifetime: 0.1},
		{Name: "no template", Adds: []*proto.Target{nil}, Lifetime: 0.1},
		testAddWave(planMaxPoolTargets+1, 0.5, 0.1, nil),
		testAddWave(1, 0.5, 0, nil),
	}}
	sim, _ := setupPlanSim(planTestRequest(1, plan), nil)
	if got := len(sim.Encounter.AllTargets) - 1; got != planMaxPoolTargets {
		t.Fatalf("pool: expected the cap of %d targets, got %d", planMaxPoolTargets, got)
	}
	sim.Cleanup()
	skipped := logTimes(sim, "spawn skipped")
	skips := map[string]int{"spawns no adds": 0, "has no target": 0, "more than the": 0, "has no lifetime": 0}
	logged := sim.Log
	sim.Log = func(message string, vals ...interface{}) {
		line := fmt.Sprintf(message, vals...)
		for text := range skips {
			if strings.Contains(line, text) {
				skips[text]++
			}
		}
		logged(message, vals...)
	}
	sim.runOnce()
	if len(*skipped) == 0 {
		t.Error("pool exhaustion: expected a log line for each skipped spawn")
	}
	for text, lines := range skips {
		if lines != 1 {
			t.Errorf("a skipped wave that %q: expected one log line, got %d", text, lines)
		}
	}
	if got := sim.Encounter.NumActiveAdds(); got != planMaxPoolTargets {
		t.Errorf("adds at the end: expected the whole pool, got %d", got)
	}
}

func downtime(index int32, start, end float64, clear bool) *proto.PlanDowntime {
	return &proto.PlanDowntime{TargetIndex: index, Start: &proto.PlanTime{At: start}, End: &proto.PlanTime{At: end}, ClearDebuffs: clear}
}

func TestPlanOverlappingDowntimesAreAUnion(t *testing.T) {
	plan := &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{
		downtime(0, 0.2, 0.6, false),
		downtime(0, 0.3, 0.5, true),
	}}
	var debuff *Aura
	sim, _ := setupPlanSim(planTestRequest(2, plan), func(char *Character) {
		debuff = char.Env.Encounter.AllTargets[0].RegisterAura(Aura{Label: "Debuff", Duration: 5 * time.Minute})
	})
	target := sim.Encounter.AllTargets[0]
	debuff.Activate(sim)

	runLifecycleUntil(sim, planAt(0.25))
	if target.IsEnabled() || !debuff.IsActive() {
		t.Fatal("in the first downtime, which keeps debuffs: expected the target gone with its debuff")
	}
	if got := target.NextActiveAt(sim); got != planAt(0.6) {
		t.Errorf("next active in the first downtime: expected %s, got %s", planAt(0.6), got)
	}
	runLifecycleUntil(sim, planAt(0.35))
	if debuff.IsActive() {
		t.Error("a second downtime that clears debuffs on a target already down: expected the debuff gone")
	}
	if got := target.NextActiveAt(sim); got != planAt(0.6) {
		t.Errorf("next active in both downtimes: expected the latest end %s, got %s", planAt(0.6), got)
	}
	runLifecycleUntil(sim, planAt(0.55))
	if target.IsEnabled() {
		t.Fatal("after the inner downtime ends: expected the target still down for the outer one")
	}
	runLifecycleUntil(sim, planAt(0.6))
	if !target.IsEnabled() {
		t.Fatal("after the last downtime ends: expected the target back")
	}
}

func TestPlanBackToBackJitteredDowntimesComeBackOnce(t *testing.T) {
	plan := &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{
		downtime(0, 0.2, 0.4, false),
		downtime(0, 0.4, 0.6, false),
	}}
	plan.Downtimes[0].End.Jitter = 0.05
	plan.Downtimes[1].Start.Jitter = 0.05
	sim, _ := setupPlanSim(planTestRequest(2, plan), nil)
	target := sim.Encounter.AllTargets[0]
	overlapped, apart := 0, 0
	for i := range 30 {
		sim.Cleanup()
		sim.reseedRands(int64(i))
		backs := logTimes(sim, "target back: true")
		sim.reset()
		sim.PrePull()
		first, second := sim.Encounter.plan.downtimes[0], sim.Encounter.plan.downtimes[1]
		joined := first.end >= second.start

		probes := []time.Duration{planAt(0.1), (first.start + first.end) / 2, (second.start + second.end) / 2, planAt(0.7)}
		want := []bool{true, false, false, true}
		if !joined {
			probes = append(probes, (first.end+second.start)/2)
			want = append(want, true)
			slices.SortFunc(probes, func(a, b time.Duration) int { return int(a - b) })
			want = []bool{true, false, true, false, true}
		}
		for j, at := range probes {
			runLifecycleUntil(sim, at)
			if target.IsEnabled() != want[j] {
				t.Errorf("iteration %d at %s: expected active %t, got %t", i, at, want[j], target.IsEnabled())
			}
		}
		wantBacks := 2
		if joined {
			wantBacks = 1
			overlapped++
		} else {
			apart++
		}
		if len(*backs) != wantBacks {
			t.Errorf("iteration %d: expected the target back %d times, got %d", i, wantBacks, len(*backs))
		}
	}
	if overlapped == 0 || apart == 0 {
		t.Errorf("test setup: expected both joined and apart downtimes, got %d and %d", overlapped, apart)
	}
}

func TestPlanDowntimeNeverTurnsOnATargetDisabledAtStart(t *testing.T) {
	request := planTestRequest(2, &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(1, 0.2, 0.4, false)}})
	request.Encounter.Targets[1].DisabledAtStart = true
	sim, _ := setupPlanSim(request, nil)
	target := sim.Encounter.AllTargets[1]

	runLifecycleUntil(sim, planAt(0.3))
	if got := target.NextActiveAt(sim); got != NeverExpires {
		t.Errorf("next active of a target off before its downtime: expected never, got %s", got)
	}
	runLifecycleUntil(sim, planAt(0.5))
	if target.IsEnabled() {
		t.Error("after the downtime: expected the target disabled at start to stay off")
	}
}

func TestPlanBossKeyframesAreClampedAndNeverRise(t *testing.T) {
	plan := &proto.EncounterPlan{BossHealth: []*proto.HealthKeyframe{
		{At: -0.1, HealthPercent: 120}, {At: 0.5, HealthPercent: 60}, {At: 0.7, HealthPercent: 80}, {At: 1.2, HealthPercent: 0},
	}}
	sim, fw := setupPlanSim(planTestRequest(1, plan), nil)
	sim.Cleanup()
	notes := logTimes(sim, "are clamped")
	sim.reset()
	sim.PrePull()
	if len(*notes) != 1 {
		t.Errorf("clamped keyframes: expected one log line, got %d", len(*notes))
	}
	// Clamped, the boss holds 60% from 0.5 to 0.7 and falls to 0 at the fight's end.
	checkExecuteCrossings(t, sim, fw.Rotation, 0, 0.825, 0.9)
}

func TestPlanResetBringsBackATargetTheLastIterationEndedWithout(t *testing.T) {
	plan := &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{
		{TargetIndex: 0, Start: &proto.PlanTime{At: 0.5}, End: &proto.PlanTime{At: 1}},
	}}
	request := planTestRequest(1, plan)
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim, fw := setupPlanSim(request, nil)
	boss := sim.Encounter.AllTargets[0]
	sim.runPendingActions()
	if boss.IsEnabled() {
		t.Fatal("test setup: expected the boss gone at the end of the first iteration")
	}
	sim.Cleanup()

	sim.reseedRands(1)
	sim.reset()
	sim.PrePull()
	if !boss.IsEnabled() || sim.ActiveTargetCount() != 1 {
		t.Fatal("after the reset: expected the boss active again")
	}
	if boss.CurrentTarget != &fw.Unit {
		t.Fatalf("boss's target after the reset: expected the tank, got %s", unitLabel(boss.CurrentTarget))
	}
	if fw.CurrentTarget != &boss.Unit {
		t.Fatalf("tank's target after the reset: expected the boss, got %s", unitLabel(fw.CurrentTarget))
	}
}

func TestPlanDowntimeOnTheOnlyTargetIdlesThePlayer(t *testing.T) {
	plan := &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{
		{TargetIndex: 0, Start: &proto.PlanTime{At: 0}, End: &proto.PlanTime{At: 1}},
	}}
	sim, fw := setupPlanSim(planTestRequest(1, plan), nil)
	target := sim.Encounter.AllTargets[0]

	runLifecycleUntil(sim, time.Second)
	if sim.ActiveTargetCount() != 0 {
		t.Fatalf("active targets: expected none, got %d", sim.ActiveTargetCount())
	}
	if aa := &fw.AutoAttacks; aa.mh.enabled || aa.oh.enabled {
		t.Fatal("auto attacks: expected them stopped with no target")
	}
	swings := mhSwingsOn(fw, target)
	sim.runPendingActions()
	if got := mhSwingsOn(fw, target); got != swings {
		t.Errorf("MH swings with no target: expected %d, got %d", swings, got)
	}
	if target.IsEnabled() {
		t.Error("a downtime to the fight's end: expected the target to stay gone")
	}
}

func TestPlanOnlyTargetDisabledAtStartIdlesThePlayerUntilATargetComes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		waves   []*proto.AddWave
		bringUp func(sim *Simulation) *Target
	}{
		{"an add spawns", []*proto.AddWave{testAddWave(1, 0.1, 0.5, nil)}, func(sim *Simulation) *Target { return sim.Encounter.AllTargets[1] }},
		{"the target is enabled", nil, func(sim *Simulation) *Target {
			sim.Encounter.AllTargets[0].Enable(sim)
			return sim.Encounter.AllTargets[0]
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := planTestRequest(1, &proto.EncounterPlan{AddWaves: tc.waves})
			request.Encounter.Targets[0].DisabledAtStart = true
			sim, fw := setupPlanSim(request, nil)
			boss := sim.Encounter.AllTargets[0]

			runLifecycleUntil(sim, planAt(0.1)-time.Millisecond)
			if aa := &fw.AutoAttacks; aa.mh.enabled || aa.oh.enabled {
				t.Error("auto attacks before a target comes: expected them stopped")
			}
			if got := mhSwingsOn(fw, boss); got != 0 {
				t.Errorf("MH swings at the target disabled at start: expected none, got %d", got)
			}

			runLifecycleUntil(sim, planAt(0.1))
			target := tc.bringUp(sim)
			runLifecycleUntil(sim, planAt(0.15))
			if fw.CurrentTarget != &target.Unit {
				t.Errorf("player's target once a target comes: expected %s, got %s", target.Label, unitLabel(fw.CurrentTarget))
			}
			if got := mhSwingsOn(fw, target); got == 0 {
				t.Error("MH swings once a target comes: expected some, got none")
			}
		})
	}
}

func TestPlanRaidStartsOnTheLowestTargetNotDisabledAtStart(t *testing.T) {
	request := planTestRequest(3, &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(2, 0.5, 0.6, false)}})
	request.Encounter.Targets[0].DisabledAtStart = true
	sim, fw := setupPlanSim(request, nil)
	first := sim.Encounter.AllTargets[1]

	runLifecycleUntil(sim, planAt(0.05))
	if fw.CurrentTarget != &first.Unit {
		t.Fatalf("player's target at the pull: expected %s, got %s", first.Label, unitLabel(fw.CurrentTarget))
	}
	if got := mhSwingsOn(fw, first); got == 0 {
		t.Error("MH swings at the first active target: expected some, got none")
	}
	if got := mhSwingsOn(fw, sim.Encounter.AllTargets[0]); got != 0 {
		t.Errorf("MH swings at the target disabled at start: expected none, got %d", got)
	}
}

// One boss and a wave of one add that spawns at 0.1 for half the fight and walks in to him from the player's left for walkIn
// seconds at its run speed, 8 yd a second.
func walkInRequest(walkIn float64) *proto.RaidSimRequest {
	wave := testAddWave(1, 0.1, 0.5, nil)
	wave.WalkInYards = 8 * walkIn
	return planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
}

// A spell that hits for 1 its target and the next active one, or every active target with area, and records whom it hit.
func registerWalkInCleave(char *Character, spellID int32, defenseType DefenseType, procMask ProcMask, area bool, hit *[]*Unit) *Spell {
	return char.RegisterSpell(SpellConfig{
		ActionID:         ActionID{SpellID: spellID},
		SpellSchool:      SpellSchoolPhysical,
		DefenseType:      defenseType,
		ProcMask:         procMask,
		DamageMultiplier: 1,
		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			results := spell.CalcAndDealCleaveDamage(sim, target, 2, 1, spell.OutcomeAlwaysHit)
			if area {
				results = spell.CalcAndDealAoeDamage(sim, 1, spell.OutcomeAlwaysHit)
			}
			for _, result := range results {
				*hit = append(*hit, result.Target)
			}
		},
	})
}

func TestPlanWalkInKeepsTheAddOutOfAreaHits(t *testing.T) {
	for _, tc := range []struct {
		walkIn     float64
		hitsBefore int
	}{
		{0, 1},
		{5, 0},
	} {
		t.Run(fmt.Sprintf("walk-in %vs", tc.walkIn), func(t *testing.T) {
			var meleeHit, areaHit []*Unit
			var melee, area *Spell
			sim, _ := setupPlanSim(walkInRequest(tc.walkIn), func(char *Character) {
				melee = registerWalkInCleave(char, 910201, DefenseTypeMelee, ProcMaskMeleeMHSpecial, false, &meleeHit)
				area = registerWalkInCleave(char, 910205, DefenseTypeMelee, ProcMaskMeleeMHSpecial, true, &areaHit)
			})
			melee.finalize()
			area.finalize()
			boss, add := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit
			hitsOn := func(hit []*Unit, unit *Unit) int {
				return len(slices.DeleteFunc(slices.Clone(hit), func(other *Unit) bool { return other != unit }))
			}

			runLifecycleUntil(sim, planAt(0.1)+4*time.Second)
			melee.SkipCastAndApplyEffects(sim, boss)
			area.SkipCastAndApplyEffects(sim, boss)
			if got := hitsOn(meleeHit, add); got != tc.hitsBefore {
				t.Errorf("melee cleave on the add before its arrival: expected %d hits, got %d", tc.hitsBefore, got)
			}
			if got := hitsOn(areaHit, add); got != tc.hitsBefore {
				t.Errorf("melee area hit on the add before its arrival: expected %d hits, got %d", tc.hitsBefore, got)
			}
			if got := hitsOn(meleeHit, boss); got != 1 {
				t.Errorf("melee cleave on the boss: expected 1 hit, got %d", got)
			}

			runLifecycleUntil(sim, planAt(0.1)+6*time.Second)
			meleeHit, areaHit = meleeHit[:0], areaHit[:0]
			melee.SkipCastAndApplyEffects(sim, boss)
			area.SkipCastAndApplyEffects(sim, boss)
			if got := hitsOn(meleeHit, add); got != 1 {
				t.Errorf("melee cleave on the add after its arrival: expected 1 hit, got %d", got)
			}
			if got := hitsOn(areaHit, add); got != 1 {
				t.Errorf("melee area hit on the add after its arrival: expected 1 hit, got %d", got)
			}
		})
	}
}

// With the boss gone, the player waits where the add is headed. It comes into range of a 30 yd spell on the way and into melee
// range 5 yd before its spot, which starts his swings.
func TestPlanAddWalksIntoRange(t *testing.T) {
	for _, tc := range []struct {
		walkIn      float64
		shot, melee time.Duration // Since the spawn: when a 30 yd spell and a melee swing reach the add.
	}{
		{0, 0, 0},
		{5, 1250 * time.Millisecond, 4375 * time.Millisecond},
	} {
		t.Run(fmt.Sprintf("walk-in %vs", tc.walkIn), func(t *testing.T) {
			request := walkInRequest(tc.walkIn)
			request.Encounter.Targets[0].DisabledAtStart = true
			var strike, bolt *Spell
			sim, fw := setupPlanSim(request, func(char *Character) {
				strike = char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: 910203}, DefenseType: DefenseTypeMelee, ProcMask: ProcMaskMeleeMHSpecial,
					MaxRange: MaxMeleeRange, ApplyEffects: func(*Simulation, *Unit, *Spell) {},
				})
				bolt = char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: 910204}, DefenseType: DefenseTypeMagic, ProcMask: ProcMaskSpellDamage,
					MaxRange: 30, ApplyEffects: func(*Simulation, *Unit, *Spell) {},
				})
			})
			strike.finalize()
			bolt.finalize()
			add := sim.Encounter.AllTargets[1]
			check := func(at time.Duration, shot, melee bool) {
				t.Helper()
				runLifecycleUntil(sim, planAt(0.1)+at)
				if fw.CurrentTarget != &add.Unit || fw.Moving {
					t.Fatalf("%s after the spawn the player is on %s, moving %t, want him to wait for %s", at, unitLabel(fw.CurrentTarget), fw.Moving, add.Label)
				}
				if got := bolt.CanCast(sim, &add.Unit); got != shot {
					t.Errorf("%s after the spawn: a 30 yd spell on the add castable %t, want %t", at, got, shot)
				}
				if got := strike.CanCast(sim, &add.Unit); got != melee {
					t.Errorf("%s after the spawn: a melee spell on the add castable %t, want %t", at, got, melee)
				}
				if got := mhSwingsOn(fw, add); (got > 0) != melee {
					t.Errorf("%s after the spawn: %d MH swings at the add, want some %t", at, got, melee)
				}
			}
			if tc.walkIn > 0 {
				check(tc.shot-time.Millisecond, false, false)
				check(tc.shot+time.Millisecond, true, false)
				check(tc.melee-time.Millisecond, true, false)
			}
			check(tc.melee+time.Millisecond, true, true)
		})
	}
}

// An add walks in from its side of the player to its place: beside the boss, or its yards from the player on that side. Its
// seconds set its pace, and none is run speed.
func TestPlanAddsWalkInFromTheirSide(t *testing.T) {
	for _, tc := range []struct {
		side            proto.EnemySide
		standsAt        float64
		seconds         float64
		start, half, at Spot
		takes           time.Duration
	}{
		{proto.EnemySide_EnemySideLeft, 0, 0, Spot{0, 40}, Spot{0, 20}, Spot{0, 0}, 5 * time.Second},
		{proto.EnemySide_EnemySideRight, 0, 10, Spot{0, -40}, Spot{0, -20}, Spot{0, 0}, 10 * time.Second},
		{proto.EnemySide_EnemySideLeft, 30, 0, Spot{28, 70}, Spot{28, 50}, Spot{28, 30}, 5 * time.Second},
		{proto.EnemySide_EnemySideRight, 30, 0, Spot{28, -70}, Spot{28, -50}, Spot{28, -30}, 5 * time.Second},
		{proto.EnemySide_EnemySideBehind, 5, 0, Spot{73, 0}, Spot{53, 0}, Spot{33, 0}, 5 * time.Second},
		{proto.EnemySide_EnemySideFront, 10, 0, Spot{-22, 0}, Spot{-2, 0}, Spot{18, 0}, 5 * time.Second},
	} {
		wave := testAddWave(1, 0.1, 0.5, nil)
		wave.StandsAt, wave.Side, wave.WalkInYards, wave.WalkInSeconds = tc.standsAt, tc.side, 40, tc.seconds
		request := placementRequest(28)
		request.Encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}
		sim, _ := setupPlanSim(request, nil)
		add := &sim.Encounter.AllTargets[len(sim.Encounter.AllTargets)-1].Unit
		for _, look := range []struct {
			after time.Duration
			want  Spot
		}{{0, tc.start}, {tc.takes / 2, tc.half}, {tc.takes, tc.at}, {tc.takes + time.Second, tc.at}} {
			runLifecycleUntil(sim, planAt(0.1)+look.after)
			if add.at.minus(look.want).length() > 1e-6 {
				t.Errorf("%v, %v yd from the player: %s after the spawn the add is on %v, want %v", tc.side, tc.standsAt, look.after, add.at, look.want)
			}
		}
	}
}

// Adds that walk in while the boss is on his way end up beside him, not on the spot he passed as they spawned.
func TestPlanAddsWalkInToWhereTheBossIsHeaded(t *testing.T) {
	wave := testAddWave(1, 0.12, 0.5, nil)
	wave.WalkInYards = 40
	request := placementRequest(5)
	request.Encounter.Plan = &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}, EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 40, 10)}}
	sim, _ := setupPlanSim(request, nil)
	runLifecycleUntil(sim, planAt(0.3))
	if boss, add := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit; add.at != boss.at || boss.at == (Spot{}) {
		t.Errorf("the add ends its walk on %v, want it beside the boss on %v", add.at, boss.at)
	}
}

// An add with a tank turns him to it as it ends its walk in his reach, and swings at him from its arrival. A move that sends it
// to where it stands just then changes nothing.
func TestPlanAddWalksInToItsTank(t *testing.T) {
	for name, moves := range map[string][]*proto.PlanEnemyMove{
		"no move":                    nil,
		"a move as its walk-in ends": {{Wave: true, At: &proto.PlanTime{At: 0.05}}},
	} {
		request := walkInRequest(5)
		request.Encounter.Plan.EnemyMoves = moves
		request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		request.Encounter.Targets[0].TankIndex = -1
		add := request.Encounter.Plan.AddWaves[0].Adds[0]
		add.TankIndex, add.MinBaseDamage, add.SwingSpeed = 0, 100, 1
		sim, fw := setupPlanSim(request, nil)
		boss, enemy := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]
		swings := func() int32 { return enemy.AutoAttacks.MHAuto().SpellMetrics[fw.UnitIndex].Casts }

		runLifecycleUntil(sim, planAt(0.1)+4300*time.Millisecond)
		if fw.CurrentTarget != &boss.Unit || swings() != 0 {
			t.Errorf("%s, the add on its way: its tank is on %s and it swung %d times, want him on %s and no swing", name, unitLabel(fw.CurrentTarget), swings(), boss.Label)
		}
		runLifecycleUntil(sim, planAt(0.1)+7*time.Second)
		if fw.CurrentTarget != &enemy.Unit || swings() == 0 {
			t.Errorf("%s, the add in place: its tank is on %s and it swung %d times, want him on %s and some", name, unitLabel(fw.CurrentTarget), swings(), enemy.Label)
		}
	}
}

// One wave of one add for each walk-in, spawning in order at each start and living for each lifetime, with the boss
// disabled at start, so the pool's indexes follow the waves.
func walkInWavesRequest(starts, lifetimes, walkIns []float64) *proto.RaidSimRequest {
	waves := make([]*proto.AddWave, len(starts))
	for i := range waves {
		waves[i] = testAddWave(1, starts[i], lifetimes[i], nil)
		waves[i].Name = fmt.Sprintf("wave %d", i)
		waves[i].WalkInYards = 8 * walkIns[i]
	}
	request := planTestRequest(1, &proto.EncounterPlan{AddWaves: waves})
	request.Encounter.Targets[0].DisabledAtStart = true
	return request
}

func TestPlanMeleePlayerMovesToAnAddInReachOverOneWalkingIn(t *testing.T) {
	for _, tc := range []struct {
		name   string
		melee  bool
		expect int // The pool target the player moves to: 2 walks in, 3 stands in reach.
	}{
		{"melee", true, 3},
		{"no melee auto attack", false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The first add dies at 25 s, while the second walks in until 40 s and the third stands in reach.
			request := walkInWavesRequest([]float64{0.05, 0.1, 0.15}, []float64{0.2, 0.5, 0.5}, []float64{0, 30, 0})
			sim, fw := setupPlanSim(request, func(char *Character) {
				char.AutoAttacks.AutoSwingMelee = tc.melee
			})
			first, expected := sim.Encounter.AllTargets[1], sim.Encounter.AllTargets[tc.expect]

			runLifecycleUntil(sim, planAt(0.05)+time.Millisecond)
			if fw.CurrentTarget != &first.Unit {
				t.Fatalf("player's target once the first add spawns: expected %s, got %s", first.Label, unitLabel(fw.CurrentTarget))
			}
			runLifecycleUntil(sim, planAt(0.25)+time.Millisecond)
			if fw.CurrentTarget != &expected.Unit {
				t.Errorf("player's target once the first add dies: expected %s, got %s", expected.Label, unitLabel(fw.CurrentTarget))
			}
		})
	}
}

func TestPlanSwingFollowsTheSwitchToAnAddInReach(t *testing.T) {
	// The first add walks in until 30 s and despawns at 20 s, with the second in reach from 15 s.
	request := walkInWavesRequest([]float64{0.1, 0.15}, []float64{0.1, 0.5}, []float64{20, 0})
	sim, fw := setupPlanSim(request, nil)
	walking, reachable := sim.Encounter.AllTargets[1], sim.Encounter.AllTargets[2]

	runLifecycleUntil(sim, planAt(0.2)-time.Millisecond)
	if fw.CurrentTarget != &walking.Unit {
		t.Fatalf("player's target before the walking add despawns: expected %s, got %s", walking.Label, unitLabel(fw.CurrentTarget))
	}
	runLifecycleUntil(sim, planAt(0.2)+time.Millisecond)
	if fw.CurrentTarget != &reachable.Unit {
		t.Fatalf("player's target once the walking add despawns: expected %s, got %s", reachable.Label, unitLabel(fw.CurrentTarget))
	}
	if got := mhSwingsOn(fw, reachable); got == 0 {
		t.Errorf("MH swings at the add in reach once the player switches to it at %s: expected one, got none", planAt(0.2))
	}
}

func TestPlanNextTargetInMeleeReachPassesOverAnAddWalkingIn(t *testing.T) {
	// The first add walks in for 5 s and the second stands in reach, both spawning beside the boss at 0.1.
	request := walkInWavesRequest([]float64{0.1, 0.1}, []float64{0.5, 0.5}, []float64{5, 0})
	request.Encounter.Targets[0].DisabledAtStart = false
	sim, fw := setupPlanSim(request, nil)
	boss, walking, reachable := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit, &sim.Encounter.AllTargets[2].Unit
	check := func(from, expected *Unit, when string) {
		t.Helper()
		if got := sim.Environment.NextActiveTargetUnitInMeleeReach(sim, &fw.Unit, from); got != expected {
			t.Errorf("next target in melee reach after %s %s: expected %s, got %s", from.Label, when, unitLabel(expected), unitLabel(got))
		}
	}

	runLifecycleUntil(sim, planAt(0.1)+time.Second)
	check(boss, reachable, "while the first add walks in")
	check(reachable, boss, "while the first add walks in")
	runLifecycleUntil(sim, planAt(0.1)+6*time.Second)
	check(boss, walking, "once the first add arrives")
}

func TestPlanNextTargetInMeleeReachIsNilWithOnlyAnAddWalkingIn(t *testing.T) {
	sim, fw := setupPlanSim(walkInRequest(5), nil)
	boss := &sim.Encounter.AllTargets[0].Unit

	runLifecycleUntil(sim, planAt(0.1)+time.Second)
	if got := sim.Environment.NextActiveTargetUnitInMeleeReach(sim, &fw.Unit, boss); got != nil {
		t.Errorf("next target in melee reach after the boss while the only add walks in: expected nil, got %s", unitLabel(got))
	}
}

// The boss with two waves of one add each, spawning beside it at 0.1 and up to 0.6: a far one that walks in for 2 s and
// stands farYards to the player's side, and a close one beside the boss.
func standsAtRequest(farYards float64) *proto.RaidSimRequest {
	far, close := testAddWave(1, 0.1, 0.5, nil), testAddWave(1, 0.1, 0.5, nil)
	far.Name, far.StandsAt, far.WalkInYards = "far", farYards, 16
	close.Name = "close"
	return planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{far, close}})
}

func TestPlanFarAddStaysOnItsSpotWhileThePlayerMoves(t *testing.T) {
	var strike, shot, missile, charge *Spell
	sim, fw := setupPlanSim(standsAtRequest(30), func(char *Character) {
		ranged := func(id int32, minRange, maxRange float64, flags SpellFlag) *Spell {
			return char.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: id}, Flags: flags, DefenseType: DefenseTypeMelee, ProcMask: ProcMaskMeleeMHSpecial,
				MinRange: minRange, MaxRange: maxRange, MissileSpeed: 20, ApplyEffects: func(*Simulation, *Unit, *Spell) {},
			})
		}
		strike, shot, missile = ranged(910206, 0, MaxMeleeRange, 0), ranged(910207, 8, 35, 0), ranged(910208, 0, 29, 0)
		charge = ranged(910210, 8, 35, SpellFlagMovesToTarget)
	})
	for _, spell := range []*Spell{strike, shot, missile, charge} {
		spell.finalize()
	}
	boss, far, close := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit, &sim.Encounter.AllTargets[2].Unit
	check := func(when string, spell *Spell, target *Unit, expected bool) {
		t.Helper()
		if got := spell.CanCast(sim, target); got != expected {
			t.Errorf("%s: %s with range %v to %v on %s: expected castable %t, got %t", when, spell.ActionID, spell.MinRange, spell.MaxRange, target.Label, expected, got)
		}
	}

	runLifecycleUntil(sim, planAt(0.1)+3*time.Second)
	for _, tc := range []struct {
		when    string
		yards   float64
		inMelee bool
	}{
		{"in melee", 0, true},
		{"after the walk out", 10, false},
	} {
		if tc.yards != fw.DistanceTo(boss) {
			fw.MoveTo(boss, tc.yards, sim)
			runLifecycleUntil(sim, sim.CurrentTime+4*time.Second)
		}
		for _, target := range []*Unit{boss, close} {
			check(tc.when, strike, target, tc.inMelee)
			check(tc.when, shot, target, !tc.inMelee)
			check(tc.when, charge, target, !tc.inMelee)
			if got, expected := missile.TravelTimeTo(target), DurationFromSeconds(tc.yards/20); got != expected {
				t.Errorf("%s: flight to %s: expected %s, got %s", tc.when, target.Label, expected, got)
			}
		}
		check(tc.when, strike, far, false)
		check(tc.when, shot, far, true)
		check(tc.when, charge, far, true)
		check(tc.when, missile, far, false)
		if got, expected := missile.TravelTimeTo(far), DurationFromSeconds(math.Hypot(tc.yards, 30)/20); (got - expected).Abs() > time.Microsecond {
			t.Errorf("%s: flight to the far add: expected %s, got %s", tc.when, expected, got)
		}
	}
}

// The player runs the 30 yd to the far add at 7 yd a second, stops 4.5 yd from it, and runs back when it dies or his
// rotation switches. No swing lands on the way.
func TestPlanMeleePlayerRunsToTheTargetOutOfHisReach(t *testing.T) {
	sim, fw := setupPlanSim(standsAtRequest(30), nil)
	boss, far := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]
	fw.AutoAttacks.mh.SwingSpeed = 1
	run := func(to *Target, yards float64) {
		t.Helper()
		left := sim.CurrentTime
		start := mhSwingsOn(fw, to)
		inReach := left + DurationFromSeconds((yards-MaxMeleeRange)/fw.GetMovementSpeed())
		runLifecycleUntil(sim, inReach-10*time.Millisecond)
		if got := mhSwingsOn(fw, to) - start; fw.CurrentTarget != &to.Unit || got != 0 {
			t.Errorf("%v into the run: on %s with %d swings at it, want %s and none", sim.CurrentTime-left, unitLabel(fw.CurrentTarget), got, to.Label)
		}
		runLifecycleUntil(sim, inReach+3*time.Second)
		if got := mhSwingsOn(fw, to) - start; got == 0 || fw.Moving || fw.DistanceTo(&to.Unit) != chaseYards {
			t.Errorf("3 s after the reach: %d swings at %s, moving %t, %v yd from it, want some, standing at 4.5", got, to.Label, fw.Moving, fw.DistanceTo(&to.Unit))
		}
	}

	runLifecycleUntil(sim, planAt(0.1)+3*time.Second)
	fw.SetCurrentTarget(sim, &far.Unit)
	run(far, 30)
	fw.SetCurrentTarget(sim, &boss.Unit)
	run(boss, 25.5)
	fw.SetCurrentTarget(sim, &far.Unit)
	runLifecycleUntil(sim, planAt(0.6))
	run(boss, 25.5)
}

// Both hands are ready when the player comes back to the boss. The main-hand swing goes first and switches to the far add,
// which stops the off-hand swing due at the same instant.
func TestPlanSwitchToAFarAddInsideASwingStopsTheOffHand(t *testing.T) {
	var far *Target
	sim, fw := setupPlanSim(standsAtRequest(30), func(char *Character) {
		char.RegisterAura(Aura{
			Label:    "Switch",
			Duration: NeverExpires,
			OnReset:  func(aura *Aura, sim *Simulation) { aura.Activate(sim) },
			OnSpellHitDealt: func(_ *Aura, sim *Simulation, spell *Spell, _ *SpellResult) {
				if far != nil && spell == char.AutoAttacks.MHAuto() {
					char.SetCurrentTarget(sim, &far.Unit)
				}
			},
		})
	})
	boss := sim.Encounter.AllTargets[0]
	oh := fw.AutoAttacks.OHAuto()

	runLifecycleUntil(sim, planAt(0.1)+3*time.Second)
	far = sim.Encounter.AllTargets[1]
	fw.SetCurrentTarget(sim, &far.Unit)
	runLifecycleUntil(sim, sim.CurrentTime+time.Second)
	mhBefore, ohBefore := mhSwingsOn(fw, boss), oh.SpellMetrics[boss.UnitIndex].Casts
	fw.SetCurrentTarget(sim, &boss.Unit)
	fw.AutoAttacks.mh.swingAt, fw.AutoAttacks.oh.swingAt = sim.CurrentTime, sim.CurrentTime
	runLifecycleUntil(sim, sim.CurrentTime+3*time.Second)
	if got := mhSwingsOn(fw, boss) - mhBefore; got != 1 {
		t.Errorf("MH swings at the boss after the switch back: expected 1, got %d", got)
	}
	if onBoss, onFar := oh.SpellMetrics[boss.UnitIndex].Casts-ohBefore, oh.SpellMetrics[far.UnitIndex].Casts; onBoss != 0 || onFar != 0 {
		t.Errorf("OH swings after the MH swing switched to the far add: expected none, got %d at the boss and %d at the far add", onBoss, onFar)
	}
}

// An add that stands within melee range is in reach of a player who stands off from the boss.
func TestPlanAddInMeleeRangeReachesAPlayerAwayFromTheBoss(t *testing.T) {
	request := standsAtRequest(3)
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 25
	sim, fw := setupPlanSim(request, nil)
	boss, add := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]

	runLifecycleUntil(sim, planAt(0.1)+3*time.Second)
	fw.SetCurrentTarget(sim, &add.Unit)
	runLifecycleUntil(sim, planAt(0.1)+8*time.Second)
	if mhSwingsOn(fw, add) == 0 || mhSwingsOn(fw, boss) != 0 {
		t.Errorf("MH swings from 25 yd: expected some at the add 3 yd away and none at the boss, got %d and %d", mhSwingsOn(fw, add), mhSwingsOn(fw, boss))
	}
}

// A far add does not swing at the player who tanks it. A target dummy stands nowhere, so its enemy reaches it.
func TestPlanFarAddDoesNotSwingAtThePlayer(t *testing.T) {
	for _, tc := range []struct {
		yards  float64
		tank   int32 // The raid index: 0 for the player, 1 for the target dummy.
		swings bool
	}{
		{0, 0, true},
		{30, 0, false},
		{0, 1, true},
		{30, 1, true},
	} {
		t.Run(fmt.Sprintf("%v yd, tank %d", tc.yards, tc.tank), func(t *testing.T) {
			wave := testAddWave(1, 0.1, 0.5, nil)
			wave.StandsAt = tc.yards
			wave.Adds[0].SwingSpeed, wave.Adds[0].MinBaseDamage = 2, 100
			request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
			request.Raid.TargetDummies = 1
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: tc.tank}}
			request.Encounter.Targets[0].TankIndex = -1
			sim, _ := setupPlanSim(request, nil)
			add, tank := sim.Encounter.AllTargets[1], sim.Raid.AllPlayerUnits[tc.tank]

			runLifecycleUntil(sim, planAt(0.1)+10*time.Second)
			if add.CurrentTarget != tank {
				t.Fatalf("the add's target: expected %s, got %s", tank.Label, unitLabel(add.CurrentTarget))
			}
			if got := add.AutoAttacks.MHAuto().SpellMetrics[tank.UnitIndex].Casts; (got > 0) != tc.swings {
				t.Errorf("the add's swings at %s: expected some %t, got %d", tank.Label, tc.swings, got)
			}
		})
	}
}

// Two plain adds live from 5 s to 60 s. Two adds to attack first are in place at 30 s, the first of which dies at 40 s and the
// other at 50 s.
func TestPlanPlayerLeavesHisTargetForAnAddToAttackFirst(t *testing.T) {
	const boss, plain, otherPlain, first, second = 0, 1, 2, 3, 4
	type look struct{ at, on int } // Seconds into the fight, and the player's target then, on which he has landed swings since the last look.
	bossDown := []*proto.PlanDowntime{downtime(boss, 0.1, 0.8, false)}
	both := []look{{29, plain}, {39, first}, {49, second}, {59, plain}}
	stays := []look{{29, plain}, {39, plain}, {59, plain}}
	for _, tc := range []struct {
		name      string
		downtimes []*proto.PlanDowntime
		walksIn   float64 // The yards the adds to attack first walk in from, for 10 s.
		standsAt  float64 // Their yards from the player.
		tanks     int     // The enemy that is on the player, -1 for none.
		swap      string  // Where a tank swap sends the boss from 20 s to 35 s, "" for none.
		turnsTo   int32   // The target his rotation turns to at 20 s, 0 for none.
		moves     []*proto.PlanMove
		looks     []look
	}{
		{"off a plain add", bossDown, 0, 0, -1, "", 0, nil, both},
		{"off the boss", nil, 0, 0, -1, "", 0, nil, []look{{29, boss}, {39, first}, {49, second}, {59, boss}}},
		{"walking in", bossDown, 40, 0, -1, "", 0, nil, both},
		{"far off", bossDown, 0, 30, -1, "", 0, nil, both},
		{"the tank of the add he is on", bossDown, 0, 0, plain, "", 0, nil, stays},
		{"the tank of the boss, in a swap", nil, 0, 0, boss, "from him", 0, nil, []look{{29, boss}, {39, boss}, {59, boss}}},
		{"the other tank of the boss, in a swap", nil, 0, 0, -1, "to him", 0, nil, []look{{29, boss}, {39, boss}, {59, boss}}},
		{"off his rotation's choice", bossDown, 0, 0, -1, "", otherPlain, nil, []look{{19, plain}, {29, otherPlain}, {39, otherPlain}, {59, otherPlain}}},
		{"out for a planned move", bossDown, 0, 0, -1, "", 0, []*proto.PlanMove{{At: &proto.PlanTime{At: 0.28}, Yards: 10, Seconds: 3}}, []look{{27, plain}, {39, first}, {49, second}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spawn := TernaryFloat64(tc.walksIn > 0, 0.2, 0.3)
			waves := []*proto.AddWave{testAddWave(2, 0.05, 0.55, nil), testAddWave(1, spawn, 0.4-spawn, nil), testAddWave(1, spawn, 0.5-spawn, nil)}
			for _, wave := range waves[1:] {
				wave.AttackFirst, wave.StandsAt, wave.WalkInYards, wave.WalkInSeconds = true, tc.standsAt, tc.walksIn, 10
			}
			request := planTestRequest(1, &proto.EncounterPlan{Downtimes: tc.downtimes, AddWaves: waves, Moves: tc.moves})
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
			enemies := []*proto.Target{request.Encounter.Targets[boss], waves[0].Adds[0], waves[0].Adds[1], waves[1].Adds[0], waves[2].Adds[0]}
			for i, enemy := range enemies {
				enemy.TankIndex, enemy.SecondTankIndex = TernaryInt32(i == tc.tanks, 0, -1), -1
			}
			if tc.swap != "" {
				request.Encounter.Plan.TankSwaps = []*proto.PlanTankSwap{testTankSwap(0.2, 0.35, nil)}
			}
			if tc.swap == "to him" {
				request.Raid.Tanks = []*proto.UnitReference{{}, {Type: proto.UnitReference_Player}}
				request.Encounter.Targets[boss].TankIndex, request.Encounter.Targets[boss].SecondTankIndex = 0, 1
			}
			if tc.turnsTo > 0 {
				request.Raid.Parties[0].Players[0].Rotation = walkingRotation(aplWait("20s"), &proto.APLAction{Action: &proto.APLAction_ChangeTarget{
					ChangeTarget: &proto.APLActionChangeTarget{NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: tc.turnsTo}},
				}})
			}
			sim, fw := setupPlanSim(request, nil)
			for _, look := range tc.looks {
				target := sim.Encounter.AllTargets[look.on]
				before := mhSwingsOn(fw, target)
				runLifecycleUntil(sim, time.Duration(look.at)*time.Second)
				if swings := mhSwingsOn(fw, target) - before; fw.CurrentTarget != &target.Unit || swings == 0 {
					t.Errorf("at %d s: %d swings on %s, now on %s", look.at, swings, target.Label, unitLabel(fw.CurrentTarget))
				}
			}
		})
	}
}

// The add to attack first walks in from 20 s to 30 s, and the first of two plain adds dies at 22 s.
func TestPlanPlayerHitsAnotherAddUntilTheOneToAttackFirstIsInPlace(t *testing.T) {
	const otherPlain, first = 2, 3
	walksIn := testAddWave(1, 0.2, 0.5, nil)
	walksIn.AttackFirst, walksIn.WalkInYards, walksIn.WalkInSeconds = true, 40, 10
	sim, fw := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{downtime(0, 0.1, 0.8, false)},
		AddWaves:  []*proto.AddWave{testAddWave(1, 0.05, 0.17, nil), testAddWave(1, 0.05, 0.55, nil), walksIn},
	}), nil)
	for _, look := range []struct{ at, on int }{{29, otherPlain}, {39, first}} {
		target := sim.Encounter.AllTargets[look.on]
		before := mhSwingsOn(fw, target)
		runLifecycleUntil(sim, time.Duration(look.at)*time.Second)
		if swings := mhSwingsOn(fw, target) - before; fw.CurrentTarget != &target.Unit || swings < 3 {
			t.Errorf("at %d s: %d swings on %s, now on %s", look.at, swings, target.Label, unitLabel(fw.CurrentTarget))
		}
	}
}

// The rotation turns to an add that died at 10 s, 20 s into the fight, while an add to attack first walks in until 28 s.
func TestPlanPlayerLeavesAChosenTargetThatIsGoneForAnAddToAttackFirst(t *testing.T) {
	const gone, first = 1, 2
	walksIn := testAddWave(1, 0.18, 0.5, nil)
	walksIn.AttackFirst, walksIn.WalkInYards, walksIn.WalkInSeconds = true, 40, 10
	request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{testAddWave(1, 0.05, 0.05, nil), walksIn}})
	request.Raid.Parties[0].Players[0].Rotation = walkingRotation(aplWait("20s"), &proto.APLAction{Action: &proto.APLAction_ChangeTarget{
		ChangeTarget: &proto.APLActionChangeTarget{NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: gone}},
	}})
	sim, fw := setupPlanSim(request, nil)
	for _, look := range []struct{ at, on int }{{27, gone}, {29, first}} {
		runLifecycleUntil(sim, time.Duration(look.at)*time.Second)
		if target := sim.Encounter.AllTargets[look.on]; fw.CurrentTarget != &target.Unit {
			t.Errorf("at %d s: expected the player on %s, got %s", look.at, target.Label, unitLabel(fw.CurrentTarget))
		}
	}
}

// The boss and an add that dies at 30 s are on the player. Three more adds are up from 20 s: a plain one, one to attack first and
// one that is either.
func TestPlanTankTakesWhatIsOnHimBeforeAnAddToAttackFirst(t *testing.T) {
	const boss, plain, first, third = 0, 2, 3, 4
	bossDown := []*proto.PlanDowntime{downtime(boss, 0.25, 0.6, false)}
	for _, tc := range []struct {
		name       string
		downtimes  []*proto.PlanDowntime
		tanks      int // Which of the three is on him too, -1 for none.
		thirdFirst bool
		on         int
	}{
		{"the boss", nil, -1, false, boss},
		{"nothing while the boss is down", bossDown, -1, false, first},
		{"the third, plain, while the boss is down", bossDown, third, false, third},
		{"the boss and the third, to attack first", nil, third, true, third},
		{"the third, to attack first, while the boss is down", bossDown, third, true, third},
		{"the boss and the plain one", nil, plain, false, boss},
	} {
		his := testAddWave(1, 0.1, 0.2, nil)
		more := []*proto.AddWave{testAddWave(1, 0.2, 0.5, nil), testAddWave(1, 0.2, 0.5, nil), testAddWave(1, 0.2, 0.5, nil)}
		more[1].AttackFirst, more[2].AttackFirst = true, tc.thirdFirst
		for i, wave := range more {
			wave.Adds[0].TankIndex, wave.Adds[0].SecondTankIndex = TernaryInt32(plain+i == tc.tanks, 0, -1), -1
		}
		request := planTestRequest(1, &proto.EncounterPlan{Downtimes: tc.downtimes, AddWaves: append([]*proto.AddWave{his}, more...)})
		request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
		sim, fw := setupPlanSim(request, nil)
		runLifecycleUntil(sim, planAt(0.21))
		fw.SetCurrentTarget(sim, &sim.Encounter.AllTargets[1].Unit)
		runLifecycleUntil(sim, planAt(0.31))
		if target := sim.Encounter.AllTargets[tc.on]; fw.CurrentTarget != &target.Unit {
			t.Errorf("he tanks %s, once his add is dead: expected him on %s, got %s", tc.name, target.Label, unitLabel(fw.CurrentTarget))
		}
	}
}

// Both targets are on the player, and the second is down from 10 s to 30 s.
func TestPlanTankStaysOnTheTargetThatComesBackToHim(t *testing.T) {
	const second = 1
	request := planTestRequest(2, &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(second, 0.1, 0.3, false), downtime(0, 0.05, 0.08, false)}})
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
	sim, fw := setupPlanSim(request, nil)
	for _, at := range []float64{0.3, 0.6} {
		runLifecycleUntil(sim, planAt(at)+time.Second)
		if target := sim.Encounter.AllTargets[second]; fw.CurrentTarget != &target.Unit {
			t.Errorf("at %.0f%% of the fight: expected the tank on %s, got %s", at*100, target.Label, unitLabel(fw.CurrentTarget))
		}
	}
}

// The boss comes back from its downtime while the far wave is up, and a close add spawns. The player goes on to the boss
// once the far add is dead.
func TestPlanMeleePlayerFinishesTheFarAddOnceTheBossIsBack(t *testing.T) {
	far, close := testAddWave(1, 0.1, 0.6, nil), testAddWave(1, 0.3, 0.6, nil)
	far.StandsAt = 30
	sim, fw := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{downtime(0, 0.2, 0.5, false)},
		AddWaves:  []*proto.AddWave{far, close},
	}), nil)

	for _, tc := range []struct {
		until, on int // Percent of the fight and the player's target from the check before to then.
	}{{19, 0}, {29, 1}, {69, 1}, {80, 0}} {
		target := sim.Encounter.AllTargets[tc.on]
		before := mhSwingsOn(fw, target)
		runLifecycleUntil(sim, planAt(float64(tc.until)/100))
		if swings := mhSwingsOn(fw, target) - before; fw.CurrentTarget != &target.Unit || swings == 0 {
			t.Errorf("at %d%% of the fight: expected the player to swing at %s, got %d swings on %s", tc.until, target.Label, swings, unitLabel(fw.CurrentTarget))
		}
	}
}

// The boss is down from 0.2 to 0.5, and the only other target of the encounter's own stands 30 yd off for the whole fight. The
// player leaves it for the boss once he is back, whether he went there from the boss or from a wave's add, and stays on it if
// his rotation chose it.
func TestPlanMeleePlayerGoesBackToTheBossFromATargetThatNeverDies(t *testing.T) {
	const boss, second, add = 0, 1, 2
	type look struct{ until, on int } // Percent of the fight, and the player's target then, on which he has landed swings since the last look.
	switchTo := func(index int32) *proto.APLRotation {
		return walkingRotation(aplWait("10s"), &proto.APLAction{Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{
			NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: index},
		}}})
	}
	bossDown := downtime(boss, 0.2, 0.5, false)
	for _, tc := range []struct {
		name      string
		downtimes []*proto.PlanDowntime
		waves     []*proto.AddWave
		rotation  *proto.APLRotation
		tanks     int32 // The enemy on the player, -1 for none.
		looks     []look
	}{
		{"off the second target", []*proto.PlanDowntime{bossDown}, nil, nil, -1, []look{{19, boss}, {49, second}, {60, boss}}},
		{"off the second target, his rotation's choice", []*proto.PlanDowntime{bossDown}, nil, switchTo(second), -1, []look{{9, boss}, {49, second}, {60, second}}},
		{"the second target goes down first", []*proto.PlanDowntime{bossDown, downtime(second, 0.3, 0.4, false)}, nil, nil, -1, []look{{29, second}, {49, second}, {60, boss}}},
		{"the second target goes down after the boss is back", []*proto.PlanDowntime{bossDown, downtime(second, 0.45, 0.7, false)}, nil, nil, -1, []look{{44, second}, {60, boss}, {80, boss}}},
		{"the second target is down first and back first", []*proto.PlanDowntime{downtime(second, 0.05, 0.4, false), bossDown}, nil, nil, -1, []look{{19, boss}, {49, second}, {60, boss}}},
		{"the same for the boss's tank", []*proto.PlanDowntime{downtime(second, 0.05, 0.4, false), bossDown}, nil, nil, boss, []look{{19, boss}, {49, second}, {60, boss}}},
		{"the same the other way round for the second target's tank", []*proto.PlanDowntime{downtime(boss, 0.15, 0.4, false), downtime(second, 0.2, 0.5, false)}, nil, nil, second, []look{{19, second}, {49, boss}, {60, second}}},
		{"an add beside the second target outlives the downtime", []*proto.PlanDowntime{bossDown, downtime(second, 0.15, 0.3, false)}, []*proto.AddWave{testAddWave(1, 0.18, 0.5, nil)}, nil, -1,
			[]look{{17, boss}, {49, add}, {67, add}, {80, boss}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, wave := range tc.waves {
				wave.StandsAt = 30
			}
			request := placementRequest(4.5, 30)
			request.Encounter.Plan = &proto.EncounterPlan{Downtimes: tc.downtimes, AddWaves: tc.waves}
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
			for i, target := range request.Encounter.Targets {
				target.TankIndex, target.SecondTankIndex = TernaryInt32(int32(i) == tc.tanks, 0, -1), -1
			}
			if tc.rotation != nil {
				request.Raid.Parties[0].Players[0].Rotation = tc.rotation
			}
			sim, fw := setupPlanSim(request, nil)
			for _, look := range tc.looks {
				target := sim.Encounter.AllTargets[look.on]
				before := mhSwingsOn(fw, target)
				runLifecycleUntil(sim, planAt(float64(look.until)/100))
				if swings := mhSwingsOn(fw, target) - before; fw.CurrentTarget != &target.Unit || swings == 0 {
					t.Errorf("at %d%% of the fight: %d swings on %s, now on %s", look.until, swings, target.Label, unitLabel(fw.CurrentTarget))
				}
			}
		})
	}
}

// A tank goes back to the enemy that is on him, else to the boss, with and without distances. A player who tanks nothing goes to
// the boss, and from another enemy back to him only once distances spread the enemies.
func TestPlanMeleeTankGoesBackToTheTargetHeTanks(t *testing.T) {
	const boss, second, third, add = 0, 1, 2, 3
	type look struct{ percent, on int }
	wave := testAddWave(1, 0.2, 0.1, nil)
	for _, tc := range []struct {
		name      string
		tanks     int32 // The enemy on the player, -1 for none.
		waveOn    bool  // Whether the wave's adds are on him too.
		swapped   bool  // Whether a tank swap late in the fight brings the boss onto him.
		downtimes []*proto.PlanDowntime
		looks     []look // Whom he is on at that percent of the fight.
		unspread  []look // The same without distances where that differs.
	}{
		{"tank of the second, after a wave's add", second, true, false, nil, []look{{10, second}, {25, add}, {40, second}}, nil},
		{"tank of the second, after its downtime", second, false, false, []*proto.PlanDowntime{downtime(second, 0.4, 0.6, false)}, []look{{39, second}, {50, boss}, {70, second}}, nil},
		{"tank of the second, both down", second, false, false, []*proto.PlanDowntime{downtime(second, 0.4, 0.8, false), downtime(boss, 0.4, 0.6, false)},
			[]look{{50, third}, {70, boss}, {90, second}}, nil},
		{"the boss's other tank in a swap", -1, false, true, []*proto.PlanDowntime{downtime(boss, 0.4, 0.6, false)}, []look{{25, boss}, {50, second}, {70, boss}}, nil},
		{"tank of the boss", boss, true, false, []*proto.PlanDowntime{downtime(boss, 0.4, 0.6, false)}, []look{{25, add}, {35, boss}, {50, second}, {70, boss}}, nil},
		{"no tank", -1, false, false, []*proto.PlanDowntime{downtime(boss, 0.4, 0.6, false)}, []look{{25, boss}, {50, second}, {70, boss}}, []look{{25, boss}, {50, second}, {70, second}}},
	} {
		for _, spread := range []bool{false, true} {
			request := placementRequest(4.5, 0, 0)
			if spread {
				request = placementRequest(4.5, 3, 3)
			}
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
			for i, target := range request.Encounter.Targets {
				target.TankIndex, target.SecondTankIndex = TernaryInt32(int32(i) == tc.tanks, 0, -1), -1
			}
			wave.Adds[0].TankIndex, wave.Adds[0].SecondTankIndex = TernaryInt32(tc.waveOn, 0, -1), -1
			request.Encounter.Plan = &proto.EncounterPlan{Downtimes: tc.downtimes, AddWaves: []*proto.AddWave{wave}}
			if tc.swapped {
				request.Raid.Tanks = []*proto.UnitReference{{}, {Type: proto.UnitReference_Player}}
				request.Encounter.Targets[boss].TankIndex, request.Encounter.Targets[boss].SecondTankIndex = 0, 1
				request.Encounter.Plan.TankSwaps = []*proto.PlanTankSwap{testTankSwap(0.9, 1, nil)}
			}
			sim, fw := setupPlanSim(request, nil)
			looks := tc.looks
			if !spread && tc.unspread != nil {
				looks = tc.unspread
			}
			for _, look := range looks {
				runLifecycleUntil(sim, planAt(float64(look.percent)/100))
				if want := &sim.Encounter.AllTargets[look.on].Unit; fw.CurrentTarget != want {
					t.Errorf("%s, distances %t, at %d%% of the fight: on %s, want %s", tc.name, spread, look.percent, unitLabel(fw.CurrentTarget), want.Label)
				}
			}
		}
	}
}

// The second target is down from 10 s to 20 s. A player who turns to it at 12 s attacks neither it nor the boss he left until it
// is back, and then with what reaches it: a hunter swings at one 3 yd off and shoots one 20 yd off.
func TestPlanAttacksWaitForATargetTurnedToWhileItIsDown(t *testing.T) {
	for _, tc := range []struct {
		hunter         bool
		yards, second  float64
		swings, shoots bool
	}{{false, 4.5, 3, true, false}, {true, 12, 3, true, false}, {true, 12, 20, false, true}} {
		request := placementRequest(tc.yards, tc.second)
		request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(1, 0.1, 0.2, false)}}
		var sim *Simulation
		var unit *Unit
		if tc.hunter {
			ranged, hunter := setupRangedPlanSim(request, true)
			sim, unit = ranged, &hunter.Unit
		} else {
			melee, fw := setupPlanSim(request, nil)
			sim, unit = melee, &fw.Unit
		}
		aa := &unit.AutoAttacks
		runLifecycleUntil(sim, 12*time.Second)
		unit.SetCurrentTarget(sim, &sim.Encounter.AllTargets[1].Unit)
		runLifecycleUntil(sim, 15*time.Second)
		if aa.mh.enabled || aa.ranged.enabled {
			t.Errorf("hunter %t, %v yd to the target: attacks one that is down, melee %t, ranged %t", tc.hunter, tc.second, aa.mh.enabled, aa.ranged.enabled)
		}
		runLifecycleUntil(sim, 25*time.Second)
		if aa.mh.enabled != tc.swings || aa.ranged.enabled != tc.shoots {
			t.Errorf("hunter %t, %v yd to the target: melee %t and ranged %t once it is back, want %t and %t", tc.hunter, tc.second, aa.mh.enabled, aa.ranged.enabled, tc.swings, tc.shoots)
		}
	}
}

// The boss is back at 20 s, and the hunter's rotation turns to a third target at once, which is down until 40 s.
func TestPlanAttacksWaitWhenTheRotationTurnsToATargetThatIsDown(t *testing.T) {
	request := placementRequest(12, 3, 20)
	request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.12, 0.2, false), downtime(1, 0.05, 0.4, false), downtime(2, 0.05, 0.4, false)}}
	sim, hunter := setupRangedPlanSim(request, true)
	third := &sim.Encounter.AllTargets[2].Unit
	runLifecycleUntil(sim, 14*time.Second)
	hunter.SetCurrentTarget(sim, &sim.Encounter.AllTargets[1].Unit)
	hunter.SetCurrentTarget(sim, third)
	hunter.Rotation = hunter.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(
		&proto.APLAction{Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: 2}}}},
	)})
	for _, look := range []struct {
		at     time.Duration
		shoots bool
	}{{25 * time.Second, false}, {39 * time.Second, false}, {45 * time.Second, true}} {
		runLifecycleUntil(sim, look.at)
		if got := hunter.AutoAttacks.ranged.enabled; got != look.shoots || hunter.CurrentTarget != third {
			t.Errorf("at %v: shoots %t at %s, want %t at %s", look.at, got, unitLabel(hunter.CurrentTarget), look.shoots, third.Label)
		}
	}
}

// What starts an auto attack while the target is down, such as Cat Form's Feral Charge landing or Sniper Shot's range running
// out, starts it at the target's return.
func TestPlanAttacksStartedInADowntimeWaitForItsEnd(t *testing.T) {
	for _, hunter := range []bool{false, true} {
		request := placementRequest(TernaryFloat64(hunter, 20, 4.5))
		request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.1, 0.2, false)}}
		var sim *Simulation
		var aa *AutoAttacks
		var attack *WeaponAttack
		if hunter {
			ranged, char := setupRangedPlanSim(request, true)
			sim, aa, attack = ranged, &char.AutoAttacks, &char.AutoAttacks.ranged
			runLifecycleUntil(sim, 15*time.Second)
			aa.UpdateRangedRange(sim)
		} else {
			melee, fw := setupPlanSim(request, nil)
			sim, aa, attack = melee, &fw.AutoAttacks, &fw.AutoAttacks.mh
			runLifecycleUntil(sim, 9900*time.Millisecond)
			aa.CancelMeleeSwing(sim)
			runLifecycleUntil(sim, 15*time.Second)
			aa.EnableMeleeSwing(sim)
		}
		if attack.enabled {
			t.Errorf("hunter %t: attacks the boss who is down", hunter)
		}
		runLifecycleUntil(sim, 25*time.Second)
		if !attack.enabled {
			t.Errorf("hunter %t: no attack once the boss is back", hunter)
		}
	}
}

func TestPlanMeleeTankStaysOnTheBossWhenItsFarAddSpawns(t *testing.T) {
	for _, tc := range []struct {
		yards  float64
		expect int
	}{
		{0, 1},
		{30, 0},
	} {
		t.Run(fmt.Sprintf("%v yd", tc.yards), func(t *testing.T) {
			wave := testAddWave(1, 0.1, 0.5, nil)
			wave.StandsAt = tc.yards
			request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
			sim, fw := setupPlanSim(request, nil)
			add, expected := sim.Encounter.AllTargets[1], sim.Encounter.AllTargets[tc.expect]

			runLifecycleUntil(sim, planAt(0.1)-time.Millisecond)
			before := mhSwingsOn(fw, expected)
			runLifecycleUntil(sim, planAt(0.1)+10*time.Second)
			if got := mhSwingsOn(fw, expected) - before; fw.CurrentTarget != &expected.Unit || got == 0 {
				t.Errorf("10 s after the add spawns: expected the tank to swing at %s, got %d swings on %s", expected.Label, got, unitLabel(fw.CurrentTarget))
			}
			if add.CurrentTarget != &fw.Unit {
				t.Errorf("the add's target: expected %s, got %s", fw.Label, unitLabel(add.CurrentTarget))
			}
		})
	}
}

// A sim of a player that does not fight in melee alone: a caster or, with a bow, a hunter. The caster's rotation casts a
// 20 yd and a 36 yd attack, a 40 yd heal and a 100 yd debuff, and the player knows a 50 yd attack it never casts.
func setupRangedPlanSim(request *proto.RaidSimRequest, hunter bool) (*Simulation, *Character) {
	player := request.Raid.Parties[0].Players[0]
	player.Class, player.Spec = proto.Class_ClassShaman, &proto.Player_RestorationShaman{}
	if hunter {
		tester := weaponTestRaid(proto.Race_RaceOrc, WeaponTestSlots(WeaponTestSwordID, 0, WeaponTestBowID), nil).Parties[0].Players[0]
		tester.DistanceFromTarget = player.DistanceFromTarget
		request.Raid.Parties[0].Players[0] = tester
	}

	var spells []*Spell
	sim, char := setupPlanAgentSim(request, func(char *Character) {
		for _, spell := range []struct {
			id       int32
			yards    float64
			procMask ProcMask
		}{{910501, 20, ProcMaskSpellDamage}, {910502, 36, ProcMaskSpellDamage}, {910503, 40, ProcMaskSpellHealing}, {910504, 100, ProcMaskEmpty}, {910505, 50, ProcMaskSpellDamage}} {
			spells = append(spells, char.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: spell.id}, Flags: SpellFlagAPL, ProcMask: spell.procMask, MaxRange: spell.yards,
				Cast:         CastConfig{DefaultCast: Cast{GCD: GCDDefault}},
				ApplyEffects: func(*Simulation, *Unit, *Spell) {},
			}))
		}
	})
	for _, spell := range spells {
		spell.finalize()
	}
	if !hunter {
		char.Rotation = char.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(
			aplCast(910501), aplCast(910502), aplCast(910503), aplCast(910504),
		)})
	}
	sim.Cleanup()
	sim.Reset()
	sim.PrePull()
	return sim, char
}

// The boss goes down with both adds up.
func TestPlanRangedPlayerMovesToAnAddInReach(t *testing.T) {
	for _, tc := range []struct {
		name         string
		hunter       bool
		own          float64 // The player's yards from the boss.
		first, other float64 // The adds' yards to the player's side, 0 beside the boss.
		expect       int
	}{
		{"caster, the first out of reach", false, 20, 45, 20, 2},
		{"caster, one attack reaches the first", false, 20, 33, 20, 1},
		{"caster, both out of reach", false, 20, 45, 50, 1},
		{"caster, the first beside the boss out of reach", false, 45, 0, 20, 2},
		{"hunter, the first out of reach", true, 20, 45, 20, 2},
		{"hunter, the first too close to shoot and too far to strike", true, 20, 8, 20, 1},
		{"hunter, the first in melee reach", true, 20, 3, 20, 1},
		{"weaving hunter, the first out of reach", true, 0, 45, 0, 2},
		{"weaving hunter on its way out, the first beside the boss", true, 8, 0, 20, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, other := testAddWave(1, 0.1, 0.8, nil), testAddWave(1, 0.1, 0.8, nil)
			first.StandsAt, other.StandsAt = tc.first, tc.other
			request := planTestRequest(1, &proto.EncounterPlan{
				Downtimes: []*proto.PlanDowntime{downtime(0, 0.2, 0.5, false)},
				AddWaves:  []*proto.AddWave{first, other},
			})
			request.Raid.Parties[0].Players[0].DistanceFromTarget = tc.own
			sim, char := setupRangedPlanSim(request, tc.hunter)

			runLifecycleUntil(sim, planAt(0.2)+time.Second)
			if expected := &sim.Encounter.AllTargets[tc.expect].Unit; char.CurrentTarget != expected {
				t.Errorf("once the boss is down, with adds at %v and %v yd: expected %s, got %s", tc.first, tc.other, expected.Label, unitLabel(char.CurrentTarget))
			}
		})
	}
}

// A caster 20 yd from the boss, whose attacks reach 36 yd.
func TestPlanRangedPlayerLeavesTheBossForAnAddToAttackFirstInReach(t *testing.T) {
	for _, tc := range []struct {
		yards  float64
		expect int
	}{{30, 1}, {45, 0}} {
		wave := testAddWave(1, 0.1, 0.5, nil)
		wave.AttackFirst, wave.StandsAt = true, tc.yards
		request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
		sim, char := setupRangedPlanSim(request, false)

		runLifecycleUntil(sim, planAt(0.2))
		if expected := &sim.Encounter.AllTargets[tc.expect].Unit; char.CurrentTarget != expected {
			t.Errorf("an add to attack first at %v yd: expected the caster on %s, got %s", tc.yards, expected.Label, unitLabel(char.CurrentTarget))
		}
	}
}

// The caster, whose attacks reach 36 yd, is out on a planned move from his 20 yd as the add to attack first spawns at 23 s. Its
// reach counts once he is back.
func TestPlanRangedPlayerTurnsToAnAddToAttackFirstOnceHeIsBack(t *testing.T) {
	for _, tc := range []struct {
		name           string
		yards          float64 // The add's yards to the side of the spot he is out on, 0 beside the boss.
		out            float64
		expect         int
		reachedFromOut bool
	}{
		{"34 yd to the side of 35 yd", 34, 15, 0, true},
		{"beside the boss, 40 yd away", 0, 20, 1, false},
	} {
		wave := testAddWave(1, 0.23, 0.5, nil)
		wave.AttackFirst, wave.StandsAt = true, tc.yards
		request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}, Moves: []*proto.PlanMove{{At: &proto.PlanTime{At: 0.2}, Yards: tc.out, Seconds: 5}}})
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
		sim, char := setupRangedPlanSim(request, false)
		boss, add := sim.Encounter.AllTargets[0], sim.Encounter.AllTargets[1]

		runLifecycleUntil(sim, planAt(0.24))
		if char.CurrentTarget != &boss.Unit || char.inReach(&add.Unit) != tc.reachedFromOut {
			t.Errorf("%s, out: on %s with the add in reach %t, want him on %s and %t", tc.name, unitLabel(char.CurrentTarget), char.inReach(&add.Unit), boss.Label, tc.reachedFromOut)
		}
		runLifecycleUntil(sim, planAt(0.4))
		if expected := &sim.Encounter.AllTargets[tc.expect].Unit; char.CurrentTarget != expected {
			t.Errorf("%s, back: expected the caster on %s, got %s", tc.name, expected.Label, unitLabel(char.CurrentTarget))
		}
	}
}

// The caster, whose attacks reach 36 yd, is 35 yd from the boss on a planned move from 20 s to 28 s. The boss goes down at 25 s,
// with an add to attack first in reach from there and not from the caster's own 20 yd, and a plain one beside the boss.
func TestPlanRangedPlayerOutOnAMoveTakesTheAddHeReachesOnceBack(t *testing.T) {
	first, plain := testAddWave(1, 0.23, 0.6, nil), testAddWave(1, 0.23, 0.6, nil)
	first.AttackFirst, first.StandsAt = true, 34
	request := planTestRequest(1, &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{downtime(0, 0.25, 0.9, false)},
		AddWaves:  []*proto.AddWave{first, plain},
		Moves:     []*proto.PlanMove{{At: &proto.PlanTime{At: 0.2}, Yards: 15, Seconds: 5}},
	})
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
	sim, char := setupRangedPlanSim(request, false)
	runLifecycleUntil(sim, planAt(0.4))
	if expected := &sim.Encounter.AllTargets[2].Unit; char.CurrentTarget != expected {
		t.Errorf("back from the move: expected the caster on %s, got %s", expected.Label, unitLabel(char.CurrentTarget))
	}
}

// The caster tanks the boss, who goes down at 25 s, and a plain add 50 yd off. An add to attack first that is not on him stands
// 30 yd off.
func TestPlanRangedTankTakesNoEnemyOnHimOutOfHisReach(t *testing.T) {
	his, first := testAddWave(1, 0.1, 0.8, nil), testAddWave(1, 0.1, 0.8, nil)
	his.StandsAt, first.StandsAt, first.AttackFirst = 50, 30, true
	first.Adds[0].TankIndex, first.Adds[0].SecondTankIndex = -1, -1
	request := planTestRequest(1, &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.25, 0.9, false)}, AddWaves: []*proto.AddWave{his, first}})
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
	sim, char := setupRangedPlanSim(request, false)
	runLifecycleUntil(sim, planAt(0.3))
	if expected := &sim.Encounter.AllTargets[2].Unit; char.CurrentTarget != expected {
		t.Errorf("once the boss is down: expected the caster on %s, got %s", expected.Label, unitLabel(char.CurrentTarget))
	}
}

// The warrior tanks the boss, who goes down at 25 s, and a plain add 50 yd off. An add to attack first that is not on him stands
// 30 yd off.
func TestPlanMeleeTankRunsToTheEnemyOnHim(t *testing.T) {
	his, first := testAddWave(1, 0.1, 0.8, nil), testAddWave(1, 0.1, 0.8, nil)
	his.StandsAt, first.StandsAt, first.AttackFirst = 50, 30, true
	first.Adds[0].TankIndex, first.Adds[0].SecondTankIndex = -1, -1
	request := planTestRequest(1, &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.25, 0.9, false)}, AddWaves: []*proto.AddWave{his, first}})
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 4
	sim, fw := setupPlanSim(request, nil)
	runLifecycleUntil(sim, planAt(0.3))
	if expected := &sim.Encounter.AllTargets[1].Unit; fw.CurrentTarget != expected {
		t.Errorf("once the boss is down: expected the warrior on %s, got %s", expected.Label, unitLabel(fw.CurrentTarget))
	}
}

// The caster, whose attacks reach 36 yd, comes back from a planned move to his spot 40 yd from the boss and 50 yd from the other
// enemy. Both are down.
func TestPlanRangedPlayerBackFromAMoveWithNoEnemyUpKeepsHisTarget(t *testing.T) {
	for _, onHimself := range []bool{false, true} { // Whether he targets himself, as a rotation can.
		request := placementRequest(40, 50)
		request.Encounter.Plan = &proto.EncounterPlan{
			Downtimes: []*proto.PlanDowntime{downtime(0, 0.22, 0.6, false), downtime(1, 0.22, 0.6, false)},
			Moves:     []*proto.PlanMove{{At: &proto.PlanTime{At: 0.2}, Yards: 10, Seconds: 1}},
		}
		sim, char := setupRangedPlanSim(request, false)
		runLifecycleUntil(sim, planAt(0.21))
		if onHimself {
			char.SetCurrentTarget(sim, &char.Unit)
		}
		runLifecycleUntil(sim, planAt(0.23))
		target := char.CurrentTarget
		runLifecycleUntil(sim, planAt(0.3))
		if char.CurrentTarget != target {
			t.Errorf("on himself %t: expected the caster still on %s, got %s", onHimself, unitLabel(target), unitLabel(char.CurrentTarget))
		}
	}
}

// The caster stands on a far add while the boss is down from 0.2 to 0.5, and leaves it for the first target up that it reaches.
func TestPlanRangedPlayerLeavesAnAddOutOfReachOnceAnotherTargetIsUp(t *testing.T) {
	near, alsoFar := testAddWave(1, 0.3, 0.6, nil), testAddWave(1, 0.3, 0.6, nil)
	near.StandsAt, alsoFar.StandsAt = 20, 50
	for _, tc := range []struct {
		name   string
		yards  float64
		waves  []*proto.AddWave
		at     float64
		expect int
	}{
		{"the boss is back", 45, nil, 0.5, 0},
		{"a near add spawns", 45, []*proto.AddWave{near}, 0.3, 2},
		{"another far add spawns", 45, []*proto.AddWave{alsoFar}, 0.3, 1},
		{"the boss is back, the add in reach", 30, nil, 0.5, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := testAddWave(1, 0.1, 0.8, nil)
			first.StandsAt = tc.yards
			request := planTestRequest(1, &proto.EncounterPlan{
				Downtimes: []*proto.PlanDowntime{downtime(0, 0.2, 0.5, false)},
				AddWaves:  append([]*proto.AddWave{first}, tc.waves...),
			})
			request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
			sim, char := setupRangedPlanSim(request, false)

			runLifecycleUntil(sim, planAt(tc.at)-time.Millisecond)
			if add := &sim.Encounter.AllTargets[1].Unit; char.CurrentTarget != add {
				t.Fatalf("with only the first add up: expected %s, got %s", add.Label, unitLabel(char.CurrentTarget))
			}
			runLifecycleUntil(sim, planAt(tc.at)+time.Second)
			if expected := &sim.Encounter.AllTargets[tc.expect].Unit; char.CurrentTarget != expected {
				t.Errorf("1 s later: expected %s, got %s", expected.Label, unitLabel(char.CurrentTarget))
			}
		})
	}
}

func TestPlanRangedTankStaysOnTheBossWhenItsAddSpawnsOutOfReach(t *testing.T) {
	for yards, expect := range map[float64]int{30: 1, 45: 0} {
		wave := testAddWave(1, 0.1, 0.5, nil)
		wave.StandsAt = yards
		request := planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}})
		request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 20
		sim, char := setupRangedPlanSim(request, false)

		runLifecycleUntil(sim, planAt(0.1)+time.Second)
		if expected := &sim.Encounter.AllTargets[expect].Unit; char.CurrentTarget != expected {
			t.Errorf("the add at %v yd: expected the tank on %s, got %s", yards, expected.Label, unitLabel(char.CurrentTarget))
		}
	}
}

// Vanish stops the auto attacks this way.
func TestPlanSwitchWithinReachLeavesStoppedAutoAttacksStopped(t *testing.T) {
	sim, fw := setupPlanSim(standsAtRequest(3), nil)
	add := sim.Encounter.AllTargets[1]

	runLifecycleUntil(sim, planAt(0.1)+3*time.Second)
	fw.AutoAttacks.CancelAutoSwing(sim)
	fw.SetCurrentTarget(sim, &add.Unit)
	runLifecycleUntil(sim, planAt(0.1)+8*time.Second)
	if got := mhSwingsOn(fw, add); got != 0 {
		t.Errorf("MH swings at an add in reach with the auto attacks stopped: expected none, got %d", got)
	}
}

func TestPlanAddWithItsOwnDistanceLeavesItsWaves(t *testing.T) {
	wave := testAddWave(2, 0.1, 0.5, nil)
	wave.StandsAt = 30
	wave.Adds[0].StandsAt = 12
	sim, fw := setupPlanSim(planTestRequest(1, &proto.EncounterPlan{AddWaves: []*proto.AddWave{wave}}), nil)
	runLifecycleUntil(sim, planAt(0.1)+time.Second)
	for i, expected := range []float64{0, 12, 30} {
		if got := fw.DistanceTo(sim.Encounter.AllTargetUnits[i]); got != expected {
			t.Errorf("target %d: expected %v yd, got %v", i, expected, got)
		}
	}
}

// The boss goes down while the player walks in to him, once with nothing but the downtime in the plan. No swing lands on a boss
// who is down, and the swings start as he comes back.
func TestPlanWalkInToADownedBossStartsTheSwingsAsHeComesBack(t *testing.T) {
	for _, spread := range []bool{false, true} {
		request := placementRequest(25)
		request.Raid.Parties[0].Players[0].Rotation = walkingRotation(aplMove("4.5"))
		request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.01, 0.4, false)}}
		if spread {
			request.Encounter.Plan.EnemyMoves = []*proto.PlanEnemyMove{enemyMove(0, 0.9, 20, 0)}
		}
		sim, fw := setupPlanSim(request, nil)
		boss := sim.Encounter.AllTargets[0]
		runLifecycleUntil(sim, planAt(0.4)-time.Millisecond)
		if got := mhSwingsOn(fw, boss); got != 0 || fw.DistanceTo(&boss.Unit) != 4.5 {
			t.Errorf("distances %t, the boss down: %d swings on him from %v yd, want none from 4.5", spread, got, fw.DistanceTo(&boss.Unit))
		}
		runLifecycleUntil(sim, planAt(0.5))
		if mhSwingsOn(fw, boss) == 0 {
			t.Errorf("distances %t, 10 s after the boss is back: no swing on him", spread)
		}
	}
}

// With the boss gone, each spawn of a wave takes the slot of the add before it, which ran out of the player's reach before it
// died. The auto attack starts again on each.
func TestPlanAutoAttacksStartOnASlotsNextAddAfterOneThatDiedOutOfReach(t *testing.T) {
	for _, hunter := range []bool{false, true} {
		player, wave, move := 4.5, testAddWave(1, 0.15, 0.03, &proto.PlanRepeat{Interval: 0.1, Count: 2}), waveMove(0, 0.001, 45, 0)
		wave.StandsAt = 4
		if hunter {
			player, wave.StandsAt, move = 20, 20, waveMove(0, 0.005, 3, 0.5)
		}
		request := placementRequest(player)
		request.Encounter.Plan = &proto.EncounterPlan{
			Downtimes:  []*proto.PlanDowntime{downtime(0, 0.1, 0.9, false)},
			AddWaves:   []*proto.AddWave{wave},
			EnemyMoves: []*proto.PlanEnemyMove{move},
		}
		var sim *Simulation
		var auto *WeaponAttack
		if hunter {
			s, char := setupRangedPlanSim(request, true)
			sim, auto = s, &char.AutoAttacks.ranged
		} else {
			s, fw := setupPlanSim(request, nil)
			sim, auto = s, &fw.AutoAttacks.mh
		}
		for _, spawn := range []float64{0.15, 0.25, 0.35} {
			runLifecycleUntil(sim, planAt(spawn)+50*time.Millisecond)
			if !auto.IsInRange() || !auto.enabled {
				t.Errorf("hunter %t, the spawn at %v: in range %t with the auto attack on %t, want both", hunter, spawn, auto.IsInRange(), auto.enabled)
			}
			if runLifecycleUntil(sim, planAt(spawn+0.029)); auto.IsInRange() || auto.enabled {
				t.Fatalf("hunter %t, before the add dies: in range %t with the auto attack on %t, want neither", hunter, auto.IsInRange(), auto.enabled)
			}
		}
	}
}

// A hunter shoots as the boss goes down and comes back. His melee attack stays off.
func TestPlanDowntimeLeavesAShootingHuntersMeleeAttackOff(t *testing.T) {
	request := placementRequest(20)
	request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.1, 0.2, false)}}
	sim, hunter := setupRangedPlanSim(request, true)
	hunter.AutoAttacks.IsDualWielding = true
	runLifecycleUntil(sim, planAt(0.2)+time.Millisecond)
	if aa := &hunter.AutoAttacks; !aa.ranged.enabled || aa.meleeAttackOn {
		t.Errorf("once the boss is back: Auto Shot on %t, the melee attack on %t, want Auto Shot alone", aa.ranged.enabled, aa.meleeAttackOn)
	}
}
