package core

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

func enemyMove(index int32, at, yards, seconds float64) *proto.PlanEnemyMove {
	return &proto.PlanEnemyMove{Index: index, At: &proto.PlanTime{At: at}, Yards: yards, Seconds: seconds}
}

func waveMove(index int32, at, yards, seconds float64) *proto.PlanEnemyMove {
	move := enemyMove(index, at, yards, seconds)
	move.Wave = true
	return move
}

func near(a, b Spot) bool {
	return a.minus(b).length() < 1e-6
}

// The move sets off at 10 s and its end counts from the player's spot then. Creatures run at 8 yd a second.
func TestEnemyMovesWalkToTheirYardsFromThePlayer(t *testing.T) {
	const setsOff = 10 * time.Second
	for _, tc := range []struct {
		name           string
		player         float64
		standsAt       []float64
		moves          []*proto.PlanEnemyMove
		playerMovesTo  float64 // As the enemy sets off, 0 for not at all.
		enemy          int
		after, arrives time.Duration // Since it set off: when it is still on its way, and when it has arrived.
		dest           Spot
	}{
		{"the boss off a melee player", 5, nil, []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 0)}, 0, 0, 1870 * time.Millisecond, 1880 * time.Millisecond, Spot{X: -15}},
		{"an add from 30 yd to 5", 5, []float64{30}, []*proto.PlanEnemyMove{enemyMove(1, 0.1, 5, 0)}, 0, 1, 3120 * time.Millisecond, 3130 * time.Millisecond, Spot{5, 5}},
		{"in a time of its own", 5, []float64{30}, []*proto.PlanEnemyMove{enemyMove(1, 0.1, 5, 10)}, 0, 1, 9990 * time.Millisecond, 10 * time.Second, Spot{5, 5}},
		{"off the player's own spot", 0, nil, []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 0)}, 0, 0, 2490 * time.Millisecond, 2500 * time.Millisecond, Spot{X: -20}},
		{"the player walks meanwhile", 4.99, []float64{30}, []*proto.PlanEnemyMove{enemyMove(1, 0.1, 5, 0)}, 13.19, 1, 3120 * time.Millisecond, 3130 * time.Millisecond, Spot{4.99, 5}},
		{"without yards to the boss", 28, []float64{40}, []*proto.PlanEnemyMove{enemyMove(1, 0.1, 0, 0)}, 0, 1, 6100 * time.Millisecond, 6110 * time.Millisecond, Spot{}},
		{"without yards to where the boss is headed", 5, []float64{30}, []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 0), enemyMove(1, 0.1, 0, 0)}, 0, 1, 4500 * time.Millisecond, 4510 * time.Millisecond, Spot{X: -15}},
		{"the later of two takes over", 5, nil, []*proto.PlanEnemyMove{enemyMove(0, 0.1, 37, 0), enemyMove(0, 0.11, 5, 0)}, 0, 0, 1990 * time.Millisecond, 2010 * time.Millisecond, Spot{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := placementRequest(tc.player, tc.standsAt...)
			request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: tc.moves}
			sim, fw := setupPlanSim(request, nil)
			fw.AutoAttacks.AutoSwingMelee = false // Nothing runs after an enemy by itself.
			for range 2 {
				runLifecycleUntil(sim, setsOff)
				if tc.playerMovesTo > 0 {
					fw.MoveTo(&sim.Encounter.AllTargets[0].Unit, tc.playerMovesTo, sim)
				}
				enemy := sim.Encounter.AllTargets[tc.enemy]
				runLifecycleUntil(sim, setsOff+tc.after)
				if near(enemy.at, tc.dest) || enemy.movementAction == nil {
					t.Errorf("%v after it set off: at %v already", tc.after, enemy.at)
				}
				runLifecycleUntil(sim, setsOff+tc.arrives)
				if !near(enemy.at, tc.dest) || enemy.movementAction != nil {
					t.Errorf("%v after it set off: at %v, want it to stand at %v", tc.arrives, enemy.at, tc.dest)
				}
				sim.Cleanup()
				sim.Reset()
				sim.PrePull()
			}
		})
	}
}

// The boss goes down halfway through his 15 yd, stays there and comes back there. His move while he is down is skipped.
func TestAnEnemyThatGoesDownOnItsWayStopsThere(t *testing.T) {
	request := placementRequest(5)
	request.Encounter.Plan = &proto.EncounterPlan{
		Downtimes:  []*proto.PlanDowntime{downtime(0, 0.11, 0.3, false)},
		EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 0), enemyMove(0, 0.2, 40, 0)},
	}
	sim, _ := setupPlanSim(request, nil)
	boss := sim.Encounter.AllTargets[0]
	for _, at := range []float64{0.11, 0.25, 0.4} {
		runLifecycleUntil(sim, planAt(at))
		if !near(boss.at, Spot{X: -8}) {
			t.Errorf("at %v of the fight the boss is at %v, want him 8 yd out", at, boss.at)
		}
	}
}

// Each spawn of a wave moves at its own time, and an add that dies first takes its move with it.
func TestWaveMovesCountFromEachSpawn(t *testing.T) {
	wave := testAddWave(2, 0.1, 0.1, &proto.PlanRepeat{Interval: 0.2, Count: 1})
	wave.StandsAt = 40
	request := placementRequest(5)
	request.Encounter.Plan = &proto.EncounterPlan{
		AddWaves:   []*proto.AddWave{wave},
		EnemyMoves: []*proto.PlanEnemyMove{waveMove(0, 0.02, 5, 7), waveMove(0, 0.15, 20, 0)},
	}
	sim, _ := setupPlanSim(request, nil)
	for _, spawn := range []float64{0.1, 0.3} {
		for _, look := range []struct {
			after float64
			want  Spot
		}{{0.019, Spot{5, 40}}, {0.055, Spot{5, 22.5}}, {0.095, Spot{5, 5}}} {
			runLifecycleUntil(sim, planAt(spawn+look.after))
			for _, add := range sim.Encounter.AllTargets[1:3] {
				if !add.IsEnabled() || !near(add.at, look.want) {
					t.Errorf("%v of the fight after the spawn at %v: the add is up %t at %v, want %v", look.after, spawn, add.IsEnabled(), add.at, look.want)
				}
			}
		}
	}
}

// The boss runs 15.5 yd from a player who stands 4.5 yd off him, at 8 yd a second to the player's 7. He is out of reach from
// 0.5 s on and in it again when the player has closed in. At 3.1 yd a second the player keeps up.
func TestMeleePlayerFollowsAWalkingBoss(t *testing.T) {
	for _, tc := range []struct {
		seconds   float64
		out, back time.Duration // Since the boss set off, 0 for never.
	}{
		{0, 500 * time.Millisecond, 2143 * time.Millisecond},
		{5, 0, 0},
	} {
		request := placementRequest(4.5)
		request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, tc.seconds)}}
		sim, fw := setupPlanSim(request, nil)
		boss := &sim.Encounter.AllTargets[0].Unit
		var out, back time.Duration
		for at := 10 * time.Second; at < 20*time.Second; at += time.Millisecond {
			runLifecycleUntil(sim, at)
			switch inRange := fw.AutoAttacks.mh.enabled; {
			case !inRange && out == 0:
				out = at - 10*time.Second
			case inRange && out != 0 && back == 0:
				back = at - 10*time.Second
			}
			if yards := fw.DistanceTo(boss); (yards <= MaxMeleeRange) != fw.AutoAttacks.mh.enabled {
				t.Fatalf("at %v: %v yd from the boss, swinging %t", at, yards, fw.AutoAttacks.mh.enabled)
			}
		}
		if (out-tc.out).Abs() > 2*time.Millisecond || (back-tc.back).Abs() > 2*time.Millisecond {
			t.Errorf("a move of %v s: out of reach at %v and back at %v, want %v and %v", tc.seconds, out, back, tc.out, tc.back)
		}
		if yards := fw.DistanceTo(boss); math.Abs(yards-ChargeYards) > 0.25 || fw.Moving {
			t.Errorf("a move of %v s: the player ends %v yd from the boss, moving %t", tc.seconds, yards, fw.Moving)
		}
	}
}

// An enemy that walks from the pull on is followed as any other: the boss who comes to a player on his way out to meet him, and
// an add on its way to the boss's place while he is down.
func TestMeleePlayerFollowsAnEnemyThatWalksFromThePull(t *testing.T) {
	for _, tc := range []struct {
		name      string
		rotation  *proto.APLRotation
		downtimes []*proto.PlanDowntime
		move      *proto.PlanEnemyMove
	}{
		{"the boss, who comes near the player's start", walkingRotation(aplMove("4.5")), nil, enemyMove(0, 0, 3, 5)},
		{"an add, to the boss's place", walkingRotation(), []*proto.PlanDowntime{downtime(0, 0, 0.9, false)}, enemyMove(1, 0, 0, 5)},
	} {
		request := placementRequest(25, 30)
		request.Raid.Parties[0].Players[0].Rotation = tc.rotation
		request.Encounter.Plan = &proto.EncounterPlan{Downtimes: tc.downtimes, EnemyMoves: []*proto.PlanEnemyMove{tc.move}}
		sim, fw := setupPlanSim(request, nil)
		runLifecycleUntil(sim, 10*time.Second)
		if yards := fw.DistanceTo(fw.CurrentTarget); fw.CurrentTarget.Index != tc.move.Index || yards > MaxMeleeRange {
			t.Errorf("%s: the player ends %v yd from %s, want him in reach of target %d", tc.name, yards, unitLabel(fw.CurrentTarget), tc.move.Index+1)
		}
	}
}

// A player who stands closer than he stops lets the boss walk off and then follows. He takes no step back.
func TestAChaseTakesNoStepBack(t *testing.T) {
	for _, start := range []float64{0.1, 2} {
		request := placementRequest(start)
		request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 25, 0)}}
		sim, fw := setupPlanSim(request, nil)
		for at := 10 * time.Second; at < 20*time.Second; at += 10 * time.Millisecond {
			if runLifecycleUntil(sim, at); fw.at.X > start {
				t.Fatalf("from %v yd: at %v the player is at %v, on the far side of his start", start, at, fw.at)
			}
		}
		if yards := fw.DistanceTo(fw.CurrentTarget); yards > MaxMeleeRange {
			t.Errorf("from %v yd: the player ends %v yd from the boss", start, yards)
		}
	}
}

// A boss walks from 20 yd to 8 yd from a hunter who stands: Auto Shot stops where he crosses its minimum range, though
// nothing else happens then.
func TestAutoShotStopsWhereTheBossComesTooClose(t *testing.T) {
	request := placementRequest(20)
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 8, 0)}}
	sim, hunter := setupRangedPlanSim(request, true)
	minRange := hunter.AutoAttacks.ranged.MinRange
	crosses := 10*time.Second + DurationFromSeconds((20-minRange)/8)
	runLifecycleUntil(sim, crosses-time.Millisecond)
	if !hunter.AutoAttacks.ranged.enabled {
		t.Errorf("Auto Shot is off with the boss %v yd away, before its minimum of %v", hunter.DistanceTo(hunter.CurrentTarget), minRange)
	}
	for sim.CurrentTime < crosses+time.Millisecond {
		sim.Step()
	}
	if hunter.AutoAttacks.ranged.enabled || hunter.Moving {
		t.Errorf("with the boss %v yd away: Auto Shot on %t, the hunter moving %t", hunter.DistanceTo(hunter.CurrentTarget), hunter.AutoAttacks.ranged.enabled, hunter.Moving)
	}
}

// A Move to a range ends there and is not ready again, wherever the boss has walked to. One under way when he sets off turns
// to where he is headed.
func TestMoveToABossThatHasWalkedOff(t *testing.T) {
	for _, yards := range []string{"13.19", "4.99", "0.1", "7.123456789"} {
		for _, bossTo := range []float64{17.3, 33.33} {
			for _, moveAt := range []time.Duration{9 * time.Second, 11 * time.Second, 20 * time.Second} {
				request := placementRequest(28)
				request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, bossTo, 0)}}
				sim, fw := setupPlanSim(request, nil)
				fw.AutoAttacks.AutoSwingMelee = false
				rot := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
				move := rot.newActionMove(&proto.APLActionMove{RangeFromTarget: constValue(yards)})
				runLifecycleUntil(sim, moveAt)
				move.Execute(sim)
				runLifecycleUntil(sim, 40*time.Second)
				want := constValue(yards).GetConst().Val
				if got := fmt.Sprint(fw.DistanceTo(fw.CurrentTarget)); fw.Moving || got[:min(len(got), 7)] != want[:min(len(want), 7)] {
					t.Errorf("a move to %s yd at %v, the boss off to %v: ends at %v, moving %t", yards, moveAt, bossTo, got, fw.Moving)
				}
				if move.IsReady(sim) {
					t.Errorf("a move to %s yd at %v, the boss off to %v: ready again at %v yd", yards, moveAt, bossTo, fw.DistanceTo(fw.CurrentTarget))
				}
			}
		}
	}
}

// A Move that re-checks walks along with a boss who walks on once it has him at its range, in one walk, and lets go where its
// condition turns false. Without the re-check a player at the range when he sets off stays put.
func TestARecheckedMoveWalksAlongWithTheBoss(t *testing.T) {
	timeIs := func(op proto.APLValueCompare_ComparisonOperator, seconds string) *proto.APLValue {
		return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
			Op:  op,
			Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentTime{CurrentTime: &proto.APLValueCurrentTime{}}},
			Rhs: constValue(seconds),
		}}}
	}
	for _, tc := range []struct {
		name             string
		moves            []*proto.PlanEnemyMove
		condition        *proto.APLValue
		recheck          bool
		walks            int
		yards12, yards20 float64 // From the boss at 12 s and at 20 s.
	}{
		{"off", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 5)}, nil, true, 1, 12, 12},
		{"off once he is caught up with", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 5)}, timeIs(proto.APLValueCompare_OpGt, "10.7s"), true, 1, 12, 12},
		{"closer", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 2, 5)}, nil, true, 1, 12, 12},
		{"off and back", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 5), enemyMove(0, 0.13, 2, 5)}, nil, true, 1, 12, 12},
		{"faster than the player", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 28, 2)}, nil, true, 1, 14, 12},
		{"off until the condition turns false", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 5)}, timeIs(proto.APLValueCompare_OpLt, "11s"), true, 1, 13.5, 18.3},
		{"off without the re-check", []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 5)}, timeIs(proto.APLValueCompare_OpLt, "10.01s"), false, 0, 15.2, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := placementRequest(12)
			request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: tc.moves}
			sim, fw := setupPlanSim(request, nil)
			fw.AutoAttacks.AutoSwingMelee = false
			move := &proto.APLActionMove{RangeFromTarget: constValue("12"), RecheckWhileMoving: tc.recheck}
			fw.Rotation = fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{
				{Action: &proto.APLAction{Condition: tc.condition, Action: &proto.APLAction_Move{Move: move}}},
			}})
			walks := 0
			fw.RegisterMovementCallback(func(_ *Simulation, kind MovementUpdateType) {
				if kind == MovementEnd {
					walks++
				}
			})
			for _, look := range []struct {
				at    time.Duration
				yards float64
			}{{12 * time.Second, tc.yards12}, {20 * time.Second, tc.yards20}} {
				runLifecycleUntil(sim, look.at)
				if got := fw.DistanceTo(fw.CurrentTarget); math.Abs(got-look.yards) > 0.3 {
					t.Errorf("at %v the player is %v yd from the boss, want %v", look.at, got, look.yards)
				}
			}
			if got := fw.DistanceTo(fw.CurrentTarget); tc.yards20 == 12 && got != 12 {
				t.Errorf("ends %v yd from the boss, want 12 to the last bit", got)
			}
			if walks != tc.walks || fw.Moving {
				t.Errorf("%d walks, moving at the end %t, want %d and at rest", walks, fw.Moving, tc.walks)
			}
		})
	}
}

// Looking again and again while the boss walks off, a Move without the re-check never overtakes him.
func TestAMoveNeverRunsAheadOfTheBoss(t *testing.T) {
	for _, seconds := range []float64{3, 5, 9, 60} {
		request := placementRequest(12)
		request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, seconds)}}
		sim, fw := setupPlanSim(request, nil)
		fw.AutoAttacks.AutoSwingMelee = false
		fw.Rotation = fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(aplMove("12"))})
		for at := 10 * time.Second; at < 80*time.Second; at += 50 * time.Millisecond {
			runLifecycleUntil(sim, at)
			if yards := fw.DistanceTo(fw.CurrentTarget); math.Abs(yards-12) > 0.5 {
				t.Fatalf("a walk of %v s: %v yd from the boss at %v, want about 12", seconds, yards, at)
			}
		}
	}
}

// A step cuts a windup short, so a hunter told to stand at 13 yd shoots on until the boss is 2 yd off that and steps then.
func TestAHunterShootsWhileTheBossWalksOff(t *testing.T) {
	request := placementRequest(13)
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 18, 5)}}
	sim, hunter := setupRangedPlanSim(request, true)
	hunter.Rotation = hunter.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(aplMove("13"))})
	var steps []float64
	hunter.RegisterMovementCallback(func(_ *Simulation, kind MovementUpdateType) {
		if kind == MovementStart {
			steps = append(steps, hunter.DistanceTo(hunter.CurrentTarget))
		}
	})
	runLifecycleUntil(sim, 20*time.Second)
	if len(steps) != 3 || steps[0] < 15 || steps[1] < 15 || steps[0] > 15.3 || steps[1] > 15.3 || hunter.DistanceTo(hunter.CurrentTarget) != 13 {
		t.Errorf("steps from %v yd, at %v at the end, want two from 15 and one to 13 once the boss stands", steps, hunter.DistanceTo(hunter.CurrentTarget))
	}
}

// Two moves at the pull send the boss off and hold him where he is. A melee player on his way in at that moment still gets to him.
func TestAMeleePlayerRunsInToABossWhoseMoveIsCutShortAtThePull(t *testing.T) {
	request := placementRequest(25)
	request.Raid.Parties[0].Players[0].Rotation = walkingRotation()
	request.Raid.Parties[0].Players[0].Rotation.PrepullActions = []*proto.APLPrepullAction{{Action: aplMove("4.5"), DoAtValue: constValue("-1s")}}
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0, 30, 0), enemyMove(0, 0, 0, 0)}}
	sim, fw := setupPlanSim(request, nil)
	runLifecycleUntil(sim, 5*time.Second)
	if boss := &sim.Encounter.AllTargets[0].Unit; boss.at != (Spot{}) || fw.DistanceTo(boss) > MaxMeleeRange {
		t.Errorf("the boss stands at %v and the player %v yd from him, want him on his first spot and in reach", boss.at, fw.DistanceTo(boss))
	}
}

// A melee player who turns to a far enemy and back to the boss at the pull stays with the boss.
func TestATurnBackAtThePullEndsTheRun(t *testing.T) {
	sim, fw := setupPlanSim(placementRequest(5, 30), nil)
	runLifecycleUntil(sim, 0)
	fw.SetCurrentTarget(sim, &sim.Encounter.AllTargets[1].Unit)
	fw.SetCurrentTarget(sim, &sim.Encounter.AllTargets[0].Unit)
	runLifecycleUntil(sim, 10*time.Second)
	if fw.at != (Spot{X: 5}) || fw.Moving {
		t.Errorf("at %v, moving %t, want the player to stand at the boss", fw.at, fw.Moving)
	}
}

// A pet dismissed on its way walks no further, once it is out again either.
func TestADismissedPetEndsItsWalk(t *testing.T) {
	request := placementRequest(28, 20)
	request.Raid.Parties[0].Players[0].Spec = &proto.Player_RestorationShaman{}
	sim, char := setupPlanAgentSim(request, nil)
	pet := char.PetAgents[0].(*planPet)
	pet.MoveTo(pet.CurrentTarget, 4, sim)
	runLifecycleUntil(sim, time.Second)
	at := pet.at
	pet.Disable(sim)
	runLifecycleUntil(sim, 2*time.Second)
	pet.Enable(sim, pet)
	runLifecycleUntil(sim, 10*time.Second)
	if pet.Moving || pet.at != at || at.X < 10 {
		t.Errorf("dismissed at %v, back at %v, moving %t, want it to stand where it was dismissed", at, pet.at, pet.Moving)
	}
}

// A move that sets off at the instant the last one ends runs its own time: the end of the old walk does not finish it.
func TestEnemyMoveAtTheEndOfAnEnemyMove(t *testing.T) {
	request := placementRequest(5)
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 21, 2), enemyMove(0, 0.12, 5, 2), enemyMove(0, 0.14, 21, 2)}}
	sim, fw := setupPlanSim(request, nil)
	fw.AutoAttacks.AutoSwingMelee = false
	boss := sim.Encounter.AllTargets[0]
	for _, look := range []struct {
		at time.Duration
		x  float64
	}{{11 * time.Second, -8}, {12 * time.Second, -16}, {13 * time.Second, -8}, {15 * time.Second, -8}, {16 * time.Second, -16}} {
		runLifecycleUntil(sim, look.at)
		if !near(boss.at, Spot{X: look.x}) {
			t.Errorf("at %v the boss is at %v, want him at %v", look.at, boss.at, look.x)
		}
	}
}

func TestEnemyMovesThatCannotRunAreSkipped(t *testing.T) {
	request := placementRequest(5)
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(3, 0.1, 5, 0), waveMove(0, 0, 5, 0), enemyMove(0, 0.1, -5, 0)}}
	sim, _ := setupPlanSim(request, nil)
	if notes := sim.Encounter.plan.constructNotes; len(notes) != 3 || sim.Encounter.spread {
		t.Errorf("notes %q, spread %t, want one for each move and an encounter that spreads no enemy", notes, sim.Encounter.spread)
	}
}

// Moves of every speed and distance, two at a time and one right after the other, leave no walk that ends as it starts and
// starts again forever. The player ends in reach.
func TestAChaseAlwaysEnds(t *testing.T) {
	for yards := 1.0; yards <= 40; yards += 6.5 {
		for _, seconds := range []float64{0, 1, 2, 3, 5} {
			request := placementRequest(4.5, 30)
			request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{
				enemyMove(0, 0.1, yards, seconds), enemyMove(0, 0.12, 41-yards, seconds), enemyMove(1, 0.1, 5, seconds), enemyMove(0, 0.3, yards/2, seconds),
			}}
			sim, fw := setupPlanSim(request, nil)
			fw.StandAt(sim, 4.5)
			for steps := 0; !sim.Step() && sim.CurrentTime < 60*time.Second; steps++ {
				if steps > 100000 {
					t.Fatalf("moves of %v yd over %v s: stuck at %v", yards, seconds, sim.CurrentTime)
				}
			}
			if got := fw.DistanceTo(fw.CurrentTarget); got > MaxMeleeRange || fw.Moving {
				t.Errorf("moves of %v yd over %v s: the player ends %v yd from the boss, moving %t", yards, seconds, got, fw.Moving)
			}
		}
	}
}

// The boss walks 15 yd off and goes on swinging at the target dummy that tanks him.
func TestAWalkingBossKeepsHittingATargetDummy(t *testing.T) {
	request := placementRequest(5)
	request.Raid.TargetDummies = 1
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 1}}
	request.Encounter.Targets[0].SwingSpeed, request.Encounter.Targets[0].MinBaseDamage = 2, 100
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 20, 0)}}
	sim, _ := setupPlanSim(request, nil)
	dummy, swing := sim.Raid.AllPlayerUnits[1], sim.Encounter.AllTargets[0].AutoAttacks.MHAuto()
	runLifecycleUntil(sim, 15*time.Second)
	before := swing.SpellMetrics[dummy.UnitIndex].Casts
	runLifecycleUntil(sim, 25*time.Second)
	if got := swing.SpellMetrics[dummy.UnitIndex].Casts - before; got != 5 {
		t.Errorf("a boss with a 2 s swing hits the dummy %d times in 10 s, want 5", got)
	}
}

// The boss cannot reach a tank 20 yd off, until the tank lands on him as Cat Form's Feral Charge does.
func TestABossSwingsAtATankWhoLandsBesideHim(t *testing.T) {
	request := placementRequest(20)
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player}}
	request.Encounter.Targets[0].SwingSpeed, request.Encounter.Targets[0].MinBaseDamage = 2, 100
	request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.9, 20, 0)}}
	sim, fw := setupPlanSim(request, nil)
	swing := sim.Encounter.AllTargets[0].AutoAttacks.MHAuto()
	runLifecycleUntil(sim, 10*time.Second)
	before := swing.SpellMetrics[fw.UnitIndex].Casts
	fw.StandAt(sim, 0)
	runLifecycleUntil(sim, 20*time.Second)
	if got := swing.SpellMetrics[fw.UnitIndex].Casts; before != 0 || got < 4 {
		t.Errorf("%d swings at the tank before he lands and %d in the 10 s after, want none and one each 2 s", before, got)
	}
}

// The boss sets off for 25 yd and goes down on the way there, or a second move leaves him where he is. The player who runs after
// him stops beside him, not where he was headed.
func TestAChaseEndsWhereTheBossIsCutShort(t *testing.T) {
	for _, tc := range []struct {
		name string
		plan *proto.EncounterPlan
	}{
		{"a downtime", &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 25, 1.5)}, Downtimes: []*proto.PlanDowntime{downtime(0, 0.11, 0.4, false)}}},
		{"a move to the spot he has reached", &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 25, 0), enemyMove(0, 0.11, 5.5, 0)}}},
	} {
		request := placementRequest(4.5)
		request.Encounter.Plan = tc.plan
		sim, fw := setupPlanSim(request, nil)
		boss := &sim.Encounter.AllTargets[0].Unit
		runLifecycleUntil(sim, planAt(0.3))
		if yards := fw.DistanceTo(boss); yards != ChargeYards || fw.Moving || fw.at.X < boss.at.X {
			t.Errorf("%s: the player ends at %v, %v yd from the boss at %v, moving %t", tc.name, fw.at, yards, boss.at, fw.Moving)
		}
	}
}

// Two units walk side by side, but for the last bit of their speeds. Neither reaches the other's range on the way, and the sim
// is not woken for it over and over.
func TestUnitsWalkingSideBySideCrossNoRange(t *testing.T) {
	sim, fw := setupPlanSim(placementRequest(4.5, 30), nil)
	runLifecycleUntil(sim, time.Second)
	boss := &sim.Encounter.AllTargets[0].Unit
	for _, bit := range []float64{0, 1e-15, -1e-15, 1e-9} {
		boss.movementAction = &MovementAction{PendingAction: PendingAction{NextActionAt: time.Minute}, velocity: Spot{X: -8}}
		fw.movementAction = &MovementAction{PendingAction: PendingAction{NextActionAt: time.Minute}, velocity: Spot{X: -8 + bit}}
		if at := fw.reaches(sim, boss, MaxMeleeRange); at != NeverExpires {
			t.Errorf("speeds %v apart: wakes at %v, want never", bit, at)
		}
	}
	fw.movementAction, fw.at = nil, Spot{X: -100, Y: 30}
	if at := fw.reaches(sim, boss, MaxMeleeRange); at != NeverExpires {
		t.Errorf("a boss who walks by 30 yd off: wakes at %v, want never", at)
	}
}

// The boss walks from 30 yd to 60. A cast on a friend stays in range, and so does a heal or buff with the boss targeted, which
// lands on its caster. Without a move or distances each reads the yards to the boss, 60 from the start here.
func TestFriendsAreInRangeOnceEnemiesWalk(t *testing.T) {
	for _, walks := range []bool{true, false} {
		request := placementRequest(TernaryFloat64(walks, 30, 60))
		request.Raid.TargetDummies = 1
		if walks {
			request.Encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 60, 1)}}
		}
		var heal, groupHeal, buff, attack, sideEffect *Spell
		sim, fw := setupPlanSim(request, func(char *Character) {
			register := func(id int32, flags SpellFlag, mask ProcMask) *Spell {
				return char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: id}, Flags: flags, ProcMask: mask, MinRange: 8, MaxRange: 40, ApplyEffects: func(*Simulation, *Unit, *Spell) {},
				})
			}
			heal, groupHeal = register(910601, SpellFlagHelpful, ProcMaskSpellHealing), register(910602, 0, ProcMaskSpellHealing)
			buff, attack = register(910603, SpellFlagHelpful, ProcMaskEmpty), register(910604, 0, ProcMaskSpellDamage)
			sideEffect = register(910605, SpellFlagHelpful, ProcMaskSpellDamage)
		})
		fw.AutoAttacks.AutoSwingMelee = false // He stands.
		runLifecycleUntil(sim, 20*time.Second)
		self, dummy, boss := &fw.Unit, sim.Raid.AllPlayerUnits[1], sim.Encounter.AllTargetUnits[0]
		for _, tc := range []struct {
			name   string
			spell  *Spell
			target *Unit
			want   bool
		}{
			{"a heal on himself", heal, self, walks},
			{"a heal on another", heal, dummy, walks},
			{"a heal with the boss targeted", heal, boss, walks},
			{"a group heal with the boss targeted", groupHeal, boss, walks},
			{"a buff with the boss targeted", buff, boss, walks},
			{"an attack", attack, boss, false},
			{"an attack with a side effect on himself", sideEffect, boss, false},
		} {
			if got := tc.spell.CanCast(sim, tc.target); got != tc.want {
				t.Errorf("the boss walks %t, %s with the boss %v yd off: castable %t, want %t", walks, tc.name, fw.DistanceTo(boss), got, tc.want)
			}
		}
	}
}

// A move at the instant its enemy comes in goes off: a target's as its downtime ends, and an add's at 0 s after the spawn. Of two
// moves of one enemy at one instant the later in the plan counts, and an enemy sent to the boss as he sets off follows him.
func TestEnemyMovesAtTheInstantOfAnotherEvent(t *testing.T) {
	wave := func() *proto.AddWave {
		wave := testAddWave(1, 0.2, 0.5, &proto.PlanRepeat{Interval: 0.5, Count: 1})
		wave.StandsAt = 20
		return wave
	}
	for _, tc := range []struct {
		name   string
		plan   *proto.EncounterPlan
		at     float64
		target int
		want   Spot
	}{
		{"as the downtime ends", &proto.EncounterPlan{
			Downtimes:  []*proto.PlanDowntime{downtime(0, 0.1, 0.3, false)},
			EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.3, 20, 1)},
		}, 0.32, 0, Spot{X: -15}},
		{"as the wave spawns", &proto.EncounterPlan{
			AddWaves:   []*proto.AddWave{wave()},
			EnemyMoves: []*proto.PlanEnemyMove{waveMove(0, 0, 5, 1)},
		}, 0.22, 2, Spot{5, 5}},
		{"as the wave spawns in the slot of an add that dies then", &proto.EncounterPlan{
			AddWaves:   []*proto.AddWave{wave()},
			EnemyMoves: []*proto.PlanEnemyMove{waveMove(0, 0, 5, 1)},
		}, 0.72, 2, Spot{5, 5}},
		{"two moves", &proto.EncounterPlan{
			EnemyMoves: []*proto.PlanEnemyMove{enemyMove(0, 0.1, 10, 1), enemyMove(0, 0.1, 20, 1)},
		}, 0.12, 0, Spot{X: -15}},
		{"the boss, and another target to him", &proto.EncounterPlan{
			EnemyMoves: []*proto.PlanEnemyMove{enemyMove(1, 0.1, 0, 2), enemyMove(0, 0.1, 20, 1)},
		}, 0.13, 1, Spot{X: -15}},
	} {
		request := placementRequest(5, 30)
		request.Encounter.Plan = tc.plan
		sim, fw := setupPlanSim(request, nil)
		fw.AutoAttacks.AutoSwingMelee = false // He stands.
		runLifecycleUntil(sim, planAt(tc.at))
		if target := sim.Encounter.AllTargets[tc.target]; !target.IsEnabled() || !near(target.at, tc.want) {
			t.Errorf("%s: %s is up %t at %v, want it at %v", tc.name, target.Label, target.IsEnabled(), target.at, tc.want)
		}
	}
}
