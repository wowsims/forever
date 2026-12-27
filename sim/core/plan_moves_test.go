package core

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func planMoveRequest(moves ...*proto.PlanMove) *proto.RaidSimRequest {
	return planTestRequest(1, &proto.EncounterPlan{Moves: moves})
}

// The player runs the yards out at 7 yd a second, stays there for the seconds and runs back.
func TestPlanMoveRunsThePlayerOutAndBack(t *testing.T) {
	const start = 4.0
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 14, Seconds: 3})
	request.Raid.Parties[0].Players[0].DistanceFromTarget = start
	sim, fw := setupPlanSim(request, nil)

	if at, duration := sim.Encounter.NextMoveAt(sim), sim.Encounter.NextMoveDuration(&fw.Unit); at != planAt(0.1) || duration != 7*time.Second {
		t.Errorf("next move before the pull: at %s for %s, want %s for 7s, 2s out, 3s there and 2s back", at, duration, planAt(0.1))
	}
	for _, look := range []struct {
		after  time.Duration
		yards  float64
		moving bool
	}{
		{-time.Millisecond, start, false},
		{0, start, true},
		{time.Second, start + 7, true},
		{2*time.Second + time.Millisecond, start + 14, false},
		{5*time.Second - time.Millisecond, start + 14, false},
		{6 * time.Second, start + 7, true},
		{7*time.Second + time.Millisecond, start, false},
	} {
		runLifecycleUntil(sim, planAt(0.1)+look.after)
		if got := fw.DistanceTo(fw.CurrentTarget); math.Abs(got-look.yards) > 1e-6 || fw.Moving != look.moving {
			t.Errorf("%s after the move's start: %v yd from the boss, moving %t, want %v and %t", look.after, got, fw.Moving, look.yards, look.moving)
		}
	}
	if at, duration := sim.Encounter.NextMoveAt(sim), sim.Encounter.NextMoveDuration(&fw.Unit); at != NeverExpires || duration != 0 {
		t.Errorf("next move after the only one: at %s for %s, want never and 0", at, duration)
	}
}

// A melee player swings at nothing while a move has him out, in a fight that states spots and in one that does not. His
// target's own walk, his rotation's Move and his Charge leave him there until he runs back, to where the target stands then.
func TestPlanMoveKeepsAMeleePlayerFromHisTarget(t *testing.T) {
	for _, tc := range []struct {
		name  string
		moves []*proto.PlanEnemyMove
		ends  Spot
	}{
		{"no spots", nil, Spot{X: 4.5}},
		{"the boss walks off meanwhile", []*proto.PlanEnemyMove{enemyMove(0, 0.12, 40, 0)}, Spot{}},
	} {
		request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 14, Seconds: 6})
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 4.5
		request.Raid.Parties[0].Players[0].Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(aplMove("4.5"))}
		request.Encounter.Plan.EnemyMoves = tc.moves
		var charge *Spell
		sim, fw := setupPlanSim(request, func(char *Character) {
			charge = char.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: 910210}, Flags: SpellFlagMovesToTarget, MaxRange: 60, ApplyEffects: func(*Simulation, *Unit, *Spell) {},
			})
		})
		charge.finalize()
		fw.AutoAttacks.mh.SwingSpeed = 1
		boss := sim.Encounter.AllTargets[0]

		runLifecycleUntil(sim, planAt(0.1)+100*time.Millisecond) // Out of range 0.5 yd on.
		swings := mhSwingsOn(fw, boss)
		if swings == 0 {
			t.Fatalf("%s: no swing before the move", tc.name)
		}
		runLifecycleUntil(sim, planAt(0.1)+8*time.Second-time.Millisecond) // 2 s out and 6 s there.
		if got := mhSwingsOn(fw, boss) - swings; got != 0 || fw.at != (Spot{X: 18.5}) || charge.CanCast(sim, &boss.Unit) {
			t.Errorf("%s, before he runs back: %d swings, on %v, Charge castable %t, want none from 18.5 yd out and no Charge", tc.name, got, fw.at, charge.CanCast(sim, &boss.Unit))
		}
		runLifecycleUntil(sim, planAt(0.1)+8*time.Second+time.Millisecond)
		if !fw.Moving || !charge.CanCast(sim, &boss.Unit) {
			t.Errorf("%s, as he runs back: moving %t, Charge castable %t, want both", tc.name, fw.Moving, charge.CanCast(sim, &boss.Unit))
		}
		runLifecycleUntil(sim, planAt(0.1)+16*time.Second)
		if got := fw.DistanceTo(&boss.Unit); got != 4.5 || mhSwingsOn(fw, boss) == swings {
			t.Errorf("%s, back: %v yd from the boss with %d swings since, want 4.5 and some", tc.name, got, mhSwingsOn(fw, boss)-swings)
		}
	}
}

// A move at the pull sends a melee player off before he has run in, and his rotation waits to be in range. The run back takes
// him to the boss, whether he tanks him or not.
func TestPlanMoveAtThePullBringsAMeleePlayerIn(t *testing.T) {
	inRange := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op: proto.APLValueCompare_OpLe, Lhs: &proto.APLValue{Value: &proto.APLValue_UnitDistance{UnitDistance: &proto.APLValueUnitDistance{}}}, Rhs: constValue("5"),
	}}}
	for _, tanks := range []bool{false, true} {
		request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{}, Yards: 3.5})
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 25
		request.Raid.Parties[0].Players[0].Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(
			aplMove("5"), &proto.APLAction{Action: &proto.APLAction_WaitUntil{WaitUntil: &proto.APLActionWaitUntil{Condition: inRange}}},
		)}
		if tanks {
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		}
		sim, fw := setupPlanSim(request, nil)
		runLifecycleUntil(sim, 6*time.Second)
		if boss := sim.Encounter.AllTargets[0]; fw.DistanceTo(&boss.Unit) > MaxMeleeRange || mhSwingsOn(fw, boss) == 0 {
			t.Errorf("tanks the boss %t: 6 s in he is %v yd from him with %d swings, want him in range and some", tanks, fw.DistanceTo(&boss.Unit), mhSwingsOn(fw, boss))
		}
	}
}

// The boss is down as a move from the pull ends. The player runs to where he stood, so he is there as the boss comes back.
func TestPlanMoveAtThePullBringsAMeleePlayerToADownedBoss(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{}, Yards: 3.5})
	request.Encounter.Plan.Downtimes = []*proto.PlanDowntime{downtime(0, 0.005, 0.05, false)}
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 25
	sim, fw := setupPlanSim(request, nil)
	runLifecycleUntil(sim, 8*time.Second)
	if boss := sim.Encounter.AllTargets[0]; mhSwingsOn(fw, boss) == 0 {
		t.Errorf("3 s after the boss is back: no swing on him from %v yd", fw.DistanceTo(&boss.Unit))
	}
}

// A Move Duration of the rotation takes the place of a walk that ends at that instant, so none is ready until the player is
// back from a move, the instants at which his runs end included. The next step of the move would never come otherwise.
func TestPlanMoveHoldsBackTheRotationsMoveDuration(t *testing.T) {
	sim, fw := setupPlanSim(planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 7, Seconds: 2}), nil)
	walk := fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL}).newActionMoveDuration(&proto.APLActionMoveDuration{Duration: constValue("1s")})
	for _, look := range []struct {
		after time.Duration
		ready bool
	}{{-time.Second, true}, {500 * time.Millisecond, false}, {time.Second, false}, {2 * time.Second, false}, {4 * time.Second, false}, {5 * time.Second, true}} {
		runLifecycleUntil(sim, planAt(0.1)+look.after-time.Millisecond)
		sim.advance(planAt(0.1) + look.after) // What ends at this instant has not run yet.
		if got := walk.IsReady(sim); got != look.ready {
			t.Errorf("%s after the move's start: a Move Duration is ready %t, want %t", look.after, got, look.ready)
		}
	}
}

// A melee player at the side of a boss on a long walk runs out at each move's own time.
func TestPlanMovesDoNotWaitForTheBossesWalk(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.2}, Yards: 7, Repeat: &proto.PlanRepeat{Interval: 0.1, Count: 2}})
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 4.5
	request.Encounter.Plan.EnemyMoves = []*proto.PlanEnemyMove{enemyMove(0, 0.1, 90, 40)}
	sim, fw := setupPlanSim(request, nil)
	for _, at := range []float64{0.2, 0.3, 0.4} {
		runLifecycleUntil(sim, planAt(at)-time.Millisecond)
		if !fw.Moving || fw.heldOut {
			t.Fatalf("before the move at %v: moving %t, held out %t, want him walking along with the boss", at, fw.Moving, fw.heldOut)
		}
		runLifecycleUntil(sim, planAt(at)+500*time.Millisecond)
		if !fw.heldOut {
			t.Errorf("0.5 s after the move at %v: he is not on his way out", at)
		}
	}
}

// A tank back from a move turns to an add that came to him meanwhile, as he would have without the move, if it is in his reach.
// One that was there before the move does not take him off the target he had turned to.
func TestPlanMoveTurnsATankToHisAddOnceItIsThere(t *testing.T) {
	const boss, add = 0, 1
	for _, tc := range []struct {
		name            string
		wave            *proto.AddWave
		tanksBoss, swap bool
		turnsToBoss     float64         // When he turns to the boss by his own choice, in seconds, 0 for never.
		on              map[float64]int // Whom he is on at each time, in seconds. A move has him out from 13 to 20 s and one from 33 to 40 s.
	}{
		{"came while he was out", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.1}, WalkInYards: 40}, false, false, 0, map[float64]int{14: boss, 25: add}},
		{"came during the first move", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.1}, WalkInYards: 40}, false, false, 26, map[float64]int{25: add, 45: boss}},
		{"came and died while he was out", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.14}, Lifetime: 0.03, WalkInYards: 1}, false, false, 0, map[float64]int{25: boss}},
		{"came to the tank of the boss", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.145}, WalkInYards: 1}, true, false, 0, map[float64]int{14: boss, 25: add}},
		{"was there before the move", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.1}, WalkInYards: 1}, false, false, 12, map[float64]int{11: add, 25: boss}},
		{"still walking in", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.1}, WalkInYards: 40, WalkInSeconds: 20}, false, false, 0, map[float64]int{29.9: boss, 31: add}},
		{"came during the run back", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.185}, WalkInYards: 1}, false, false, 0, map[float64]int{18.4: boss, 25: add}},
		{"the boss swapped off him", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.1}, WalkInYards: 40}, true, true, 0, map[float64]int{14: boss, 25: add}},
		{"out of his reach", &proto.AddWave{Spawn: &proto.PlanTime{At: 0.14}, StandsAt: 30}, false, false, 0, map[float64]int{25: boss, 40: boss}},
	} {
		request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.13}, Yards: 14, Seconds: 3, Repeat: &proto.PlanRepeat{Interval: 0.2, Count: 1}})
		tc.wave.Adds, tc.wave.Lifetime = []*proto.Target{planTestTarget()}, TernaryFloat64(tc.wave.Lifetime > 0, tc.wave.Lifetime, 0.5)
		tc.wave.Adds[0].TankIndex = 0
		request.Encounter.Plan.AddWaves = []*proto.AddWave{tc.wave}
		players := request.Raid.Parties[0].Players
		players[0].DistanceFromTarget = 4
		request.Raid.Parties[0].Players = append(players, googleProto.Clone(players[0]).(*proto.Player))
		request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}, {Type: proto.UnitReference_Player, Index: 1}}
		request.Encounter.Targets[0].TankIndex = TernaryInt32(tc.tanksBoss, 0, 1)
		request.Encounter.Targets[0].SecondTankIndex = 1
		if tc.swap {
			request.Encounter.Plan.TankSwaps = []*proto.PlanTankSwap{{Start: &proto.PlanTime{At: 0.05}, End: &proto.PlanTime{At: 0.5}}}
		}
		sim, fw := setupPlanSim(request, nil)
		for _, at := range slices.Sorted(maps.Keys(tc.on)) {
			if tc.turnsToBoss > 0 && at > tc.turnsToBoss {
				runLifecycleUntil(sim, DurationFromSeconds(tc.turnsToBoss))
				fw.SetCurrentTarget(sim, &sim.Encounter.AllTargets[boss].Unit)
			}
			runLifecycleUntil(sim, DurationFromSeconds(at))
			if want := sim.Encounter.AllTargets[tc.on[at]]; fw.CurrentTarget != &want.Unit {
				t.Errorf("%s: at %vs he is on %s, want %s", tc.name, at, unitLabel(fw.CurrentTarget), want.Label)
			}
		}
	}
}

// His add came to the tank's spot while a move had him out. He goes to it although he charges on the run back, the boss he was
// on has walked off, or another add of his came later and stands far off.
func TestPlanMoveBringsATankBackToHisAdd(t *testing.T) {
	for _, tc := range []string{"a charge on the run back", "the boss walks off", "a later add far off"} {
		wave := testAddWave(1, 0.14, 0.5, nil)
		wave.WalkInYards, wave.Adds[0].TankIndex = 1, 0
		request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.13}, Yards: 14, Seconds: 3})
		request.Raid.Parties[0].Players[0].DistanceFromTarget = 4
		request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		request.Encounter.Targets[0].TankIndex = -1
		request.Encounter.Plan.AddWaves = []*proto.AddWave{wave}
		switch tc {
		case "the boss walks off":
			request.Encounter.Plan.EnemyMoves = []*proto.PlanEnemyMove{enemyMove(0, 0.16, 60, 0)}
		case "a later add far off":
			far := googleProto.Clone(wave.Adds[0]).(*proto.Target)
			far.StandsAt = 30
			wave.Adds = append(wave.Adds, far)
		}
		sim, fw := setupPlanSim(request, nil)
		if tc == "a charge on the run back" {
			runLifecycleUntil(sim, planAt(0.18)+100*time.Millisecond)
			fw.MoveTo(fw.CurrentTarget, 3.5, sim)
		}
		runLifecycleUntil(sim, planAt(0.3))
		if add := sim.Encounter.AllTargets[1]; fw.CurrentTarget != &add.Unit || mhSwingsOn(fw, add) == 0 {
			t.Errorf("%s: 10 s after the move he is on %s with %d swings at his add", tc, unitLabel(fw.CurrentTarget), mhSwingsOn(fw, add))
		}
	}
}

// A walk stopped at the instant it is due to end has brought the unit to its destination. A run lasts whole milliseconds, so
// one of 14 yd at 9.1 yd a second is a hair short of it by then, which would leave him out of reach of an enemy at 5 yd.
func TestAWalkStoppedAsItEndsHasArrived(t *testing.T) {
	request := placementRequest(19)
	sim, fw := setupPlanSim(request, nil)
	fw.MultiplyMovementSpeed(sim, 1.3)
	fw.MoveTo(fw.CurrentTarget, MaxMeleeRange, sim)
	sim.advance(fw.movementAction.NextActionAt)
	fw.StopMoving(sim)
	if got := fw.DistanceTo(fw.CurrentTarget); got != MaxMeleeRange {
		t.Errorf("stopped as his run ends, he is %v yd from the boss, want 5", got)
	}
}

// The boss walks for 40 s. A move cuts short the walk of a Move that re-checks, while a tank keeps at his boss's side.
func TestPlanMoveDuringTheBossesWalkForAReCheckedMoveAndATank(t *testing.T) {
	for _, tanks := range []bool{false, true} {
		request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.2}, Yards: 7, Seconds: 1})
		player := request.Raid.Parties[0].Players[0]
		request.Encounter.Plan.EnemyMoves = []*proto.PlanEnemyMove{enemyMove(0, 0.1, 90, 40)}
		player.DistanceFromTarget = 4.5
		if tanks {
			request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		} else {
			move := aplMove("20")
			move.GetMove().RecheckWhileMoving = true
			player.DistanceFromTarget, player.Rotation = 20, &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(move)}
		}
		sim, fw := setupPlanSim(request, nil)
		fw.AutoAttacks.AutoSwingMelee = tanks
		runLifecycleUntil(sim, planAt(0.2)+500*time.Millisecond)
		if yards := fw.DistanceTo(fw.CurrentTarget); fw.heldOut == tanks || tanks && yards > MaxMeleeRange {
			t.Errorf("tanks the boss %t: 0.5 s into the move held out %t, %v yd from him", tanks, fw.heldOut, yards)
		}
	}
}

// During a tank swap the boss runs along with the tank he attacks, and the other one runs out alone.
func TestPlanMoveDuringATankSwap(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.2}, Yards: 14, Seconds: 3})
	players := request.Raid.Parties[0].Players
	second := googleProto.Clone(players[0]).(*proto.Player)
	players[0].DistanceFromTarget, second.DistanceFromTarget = 4, 4
	request.Raid.Parties[0].Players = append(players, second)
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}, {Type: proto.UnitReference_Player, Index: 1}}
	request.Encounter.Targets[0].TankIndex, request.Encounter.Targets[0].SecondTankIndex = 0, 1
	request.Encounter.Plan.TankSwaps = []*proto.PlanTankSwap{{Start: &proto.PlanTime{At: 0.1}, End: &proto.PlanTime{At: 0.5}}}
	sim, _ := setupPlanSim(request, nil)
	runLifecycleUntil(sim, planAt(0.15))
	for i, want := range []time.Duration{7 * time.Second, 4 * time.Second} {
		if got := sim.Encounter.NextMoveDuration(sim.Raid.AllPlayerUnits[i]); got != want {
			t.Errorf("next move duration of tank %d: %s, want %s", i+1, got, want)
		}
	}
	runLifecycleUntil(sim, planAt(0.2)+3*time.Second)
	for i, want := range []bool{true, false} {
		if got := sim.Raid.AllPlayerUnits[i].heldOut; got != want {
			t.Errorf("3 s into the move, tank %d is held out %t, want %t", i+1, got, want)
		}
	}
}

// The boss walks up to where a melee player waits out a move from the pull. The player's rotation meets him on the way once, and
// the player follows him from there.
func TestPlanMoveOverAMeleePlayerFollowsAWalkingBoss(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{}, Yards: 5, Seconds: 3})
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 25
	request.Raid.Parties[0].Players[0].Rotation = walkingRotation(aplWait("4.3s"), aplMove("5"))
	request.Encounter.Plan.EnemyMoves = []*proto.PlanEnemyMove{enemyMove(0, 0.03, 3, 0)}
	sim, fw := setupPlanSim(request, nil)
	boss := &sim.Encounter.AllTargets[0].Unit
	runLifecycleUntil(sim, 10*time.Second)
	if boss.at != (Spot{X: 27}) || fw.DistanceTo(boss) > MaxMeleeRange {
		t.Errorf("the boss stands at %v and the player %v yd from him, want him at 27 and in reach", boss.at, fw.DistanceTo(boss))
	}
}

// The boss runs along with the player who tanks him, who walks as long as he would out and back and keeps swinging.
func TestPlanMoveOfATankTakesTheBossAlong(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 14, Seconds: 6})
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim, fw := setupPlanSim(request, nil)
	fw.AutoAttacks.mh.SwingSpeed = 1
	boss := sim.Encounter.AllTargets[0]
	if got := sim.Encounter.NextMoveDuration(&fw.Unit); got != 4*time.Second {
		t.Errorf("next move duration: %s, want the 4s of running alone", got)
	}
	runLifecycleUntil(sim, planAt(0.1)+time.Millisecond)
	swings := mhSwingsOn(fw, boss)
	runLifecycleUntil(sim, planAt(0.1)+4*time.Second-time.Millisecond)
	if got := mhSwingsOn(fw, boss) - swings; got == 0 || !fw.Moving || fw.DistanceTo(&boss.Unit) != 0 {
		t.Errorf("on the run: %d swings, moving %t, %v yd from the boss, want some, moving, beside him", got, fw.Moving, fw.DistanceTo(&boss.Unit))
	}
	runLifecycleUntil(sim, planAt(0.1)+4*time.Second+time.Millisecond)
	if fw.Moving {
		t.Error("after the 28 yd: want the player standing")
	}
}

// A permanent speed aura comes back after the plan's reset, and the lookahead still reads the walk it gives.
func TestPlanNextMoveDurationReadsTheRunSpeedNow(t *testing.T) {
	config := &proto.PlanMove{At: &proto.PlanTime{At: 0.5}, Yards: 7}
	var speed *Aura
	sim, fw := setupPlanSim(planMoveRequest(config), func(char *Character) {
		speed = char.NewPassiveMovementSpeedAura("Test Speed", ActionID{SpellID: 993200}, 1.4)
	})
	if !speed.IsActive() {
		t.Fatal("test setup: expected the speed aura up at the pull")
	}
	want := DurationFromSeconds(2 * config.Yards / fw.GetMovementSpeed())
	if got := sim.Encounter.NextMoveDuration(&fw.Unit); got != want {
		t.Errorf("next move duration at the pull: expected %s, got %s", want, got)
	}

	sim.Cleanup()
	sim.Reset()
	sim.PrePull()
	if got := sim.Encounter.NextMoveDuration(&fw.Unit); got != want {
		t.Errorf("next move duration in the next iteration: expected %s, got %s", want, got)
	}
}

// The run out waits for a hardcast that cannot move, and so does the run back.
func TestPlanMoveWaitsForACastThatCannotMove(t *testing.T) {
	for _, canMove := range []bool{false, true} {
		sim, fw := setupPlanSim(planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 7, Seconds: 2}), nil)
		out, delay := planAt(0.1), TernaryDuration(canMove, 0, 500*time.Millisecond)
		for _, leg := range []struct {
			name string
			due  time.Duration
		}{{"out", out}, {"back", out + delay + 3*time.Second}} {
			runLifecycleUntil(sim, leg.due-100*time.Millisecond)
			fw.Hardcast = Hardcast{Expires: leg.due + 500*time.Millisecond, CanMove: canMove}
			if delay > 0 {
				runLifecycleUntil(sim, leg.due+delay-time.Millisecond)
				if fw.Moving {
					t.Errorf("%s, during the cast: want the run to wait", leg.name)
				}
			}
			runLifecycleUntil(sim, leg.due+delay)
			if !fw.Moving {
				t.Errorf("%s, a cast that can move %t: want the player running at %s", leg.name, canMove, leg.due+delay)
			}
		}
	}
}

// A melee player who starts out of range walks in at the pull, as Charge does, and a move at the same time takes him out once
// he arrives.
func TestPlanMoveWaitsForAWalkToAnotherRange(t *testing.T) {
	request := planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{}, Yards: 7})
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 25
	sim, fw := setupPlanSim(request, nil)
	fw.MoveTo(fw.CurrentTarget, 0, sim)
	arrival := DurationFromSeconds(25 / fw.GetMovementSpeed())

	runLifecycleUntil(sim, arrival)
	if got := fw.DistanceTo(fw.CurrentTarget); got > 0.01 {
		t.Errorf("after the walk in: expected the player at 0 yards, got %.2f", got)
	}
	runLifecycleUntil(sim, arrival+time.Second)
	if got := fw.DistanceTo(fw.CurrentTarget); math.Abs(got-7) > 0.01 {
		t.Errorf("1s after the arrival: expected the player 7 yards out, got %.2f", got)
	}
	runLifecycleUntil(sim, 10*time.Second)
	if fw.Moving || fw.DistanceTo(fw.CurrentTarget) != 0 {
		t.Errorf("after the move: moving %t at %.2f yards, expected him standing at 0", fw.Moving, fw.DistanceTo(fw.CurrentTarget))
	}
	if mhSwingsOn(fw, sim.Encounter.AllTargets[0]) == 0 {
		t.Error("in melee range: expected main-hand swings")
	}
}

func TestPlanMoveRepeatsFollowTheCount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		repeat *proto.PlanRepeat
		want   []float64
	}{
		{"count 2", &proto.PlanRepeat{Interval: 0.3, Count: 2}, []float64{0.1, 0.4, 0.7}},
		{"until the fight ends", &proto.PlanRepeat{Interval: 0.25}, []float64{0.1, 0.35, 0.6, 0.85}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, _ := setupPlanSim(planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Yards: 3.5, Repeat: tc.repeat}), nil)
			for i, fraction := range tc.want {
				if got := sim.Encounter.NextMoveAt(sim); got != planAt(fraction) {
					t.Errorf("next move before move %d: expected %s, got %s", i+1, planAt(fraction), got)
				}
				runLifecycleUntil(sim, planAt(fraction))
			}
			if got := sim.Encounter.NextMoveAt(sim); got != NeverExpires {
				t.Errorf("next move after the last: expected never, got %s", got)
			}
		})
	}
}

func TestPlanMoveLookaheadTakesTheEarliestMove(t *testing.T) {
	sim, fw := setupPlanSim(planMoveRequest(
		&proto.PlanMove{At: &proto.PlanTime{At: 0.5}, Yards: 3.5, Seconds: 2},
		&proto.PlanMove{At: &proto.PlanTime{At: 0.2}, Yards: 3.5},
	), nil)

	if at, duration := sim.Encounter.NextMoveAt(sim), sim.Encounter.NextMoveDuration(&fw.Unit); at != planAt(0.2) || duration != time.Second {
		t.Errorf("first lookahead: expected the 1s move at %s, got %s at %s", planAt(0.2), duration, at)
	}
	runLifecycleUntil(sim, planAt(0.2))
	if at, duration := sim.Encounter.NextMoveAt(sim), sim.Encounter.NextMoveDuration(&fw.Unit); at != planAt(0.5) || duration != 3*time.Second {
		t.Errorf("second lookahead: expected the 3s move at %s, got %s at %s", planAt(0.5), duration, at)
	}
}

func TestPlanMoveRunsEveryIteration(t *testing.T) {
	sim, _ := setupPlanSim(planMoveRequest(&proto.PlanMove{
		At:     &proto.PlanTime{At: 0.1, Jitter: 0.05},
		Yards:  3.5,
		Repeat: &proto.PlanRepeat{Interval: 0.3, Count: 2},
	}), nil)
	sim.Cleanup()
	walks := 0
	gained := "Aura gained: " + ActionID{OtherID: proto.OtherAction_OtherActionMove}.String()
	sim.Log = func(message string, vals ...interface{}) {
		if strings.Contains(fmt.Sprintf(message, vals...), gained) {
			walks++
		}
	}
	for i := range 3 {
		walks = 0
		sim.runOnce()
		if walks != 3 {
			t.Errorf("walks in iteration %d: expected 3, got %d", i+1, walks)
		}
	}
}

func TestPlanMoveWithoutDistanceIsSkipped(t *testing.T) {
	sim, _ := setupPlanSim(planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Seconds: 2}), nil)
	if got := sim.Encounter.NextMoveAt(sim); got != NeverExpires {
		t.Errorf("next move of a move that walks nothing: expected never, got %s", got)
	}
}

// The first of two players is out on a planned move and back at 24 s. What he comes back to concerns nobody else: the second one
// stays on the far target he was put on, up or down.
func TestPlanPlayerBackFromAMoveTurnsNobodyElse(t *testing.T) {
	for name, tc := range map[string]struct {
		downtimes []*proto.PlanDowntime
		onHimself bool // Whether the first player targets himself, as a rotation can.
	}{
		"both enemies up":                         {nil, false},
		"both enemies down, the first on himself": {[]*proto.PlanDowntime{downtime(0, 0.22, 0.6, false), downtime(1, 0.22, 0.6, false)}, true},
	} {
		request := placementRequest(4.5, 30)
		request.Encounter.Plan = &proto.EncounterPlan{Downtimes: tc.downtimes, Moves: []*proto.PlanMove{{At: &proto.PlanTime{At: 0.2}, Yards: 10, Seconds: 1}}}
		for _, target := range request.Encounter.Targets {
			target.TankIndex, target.SecondTankIndex = -1, -1
		}
		players := &request.Raid.Parties[0].Players
		*players = append(*players, googleProto.Clone((*players)[0]).(*proto.Player))
		sim, fw := setupPlanSim(request, nil)
		far, second := &sim.Encounter.AllTargets[1].Unit, sim.Raid.AllPlayerUnits[1]

		runLifecycleUntil(sim, planAt(0.21))
		second.SetCurrentTarget(sim, far)
		if tc.onHimself {
			fw.SetCurrentTarget(sim, &fw.Unit)
		}
		runLifecycleUntil(sim, planAt(0.3))
		if second.CurrentTarget != far {
			t.Errorf("%s: expected the second player on %s, got %s", name, far.Label, unitLabel(second.CurrentTarget))
		}
	}
}
