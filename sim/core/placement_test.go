package core

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// The boss and one more enemy per entry, at its yards to the side of a player that many yards from the boss.
func placementRequest(player float64, standsAt ...float64) *proto.RaidSimRequest {
	request := planTestRequest(len(standsAt)+1, nil)
	request.Raid.Parties[0].Players[0].DistanceFromTarget = player
	for i, yards := range standsAt {
		request.Encounter.Targets[i+1].StandsAt = yards
	}
	return request
}

// A rotation that runs through the steps once.
func walkingRotation(steps ...*proto.APLAction) *proto.APLRotation {
	return &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: aplItems(
		&proto.APLAction{Action: &proto.APLAction_Sequence{Sequence: &proto.APLActionSequence{Name: "walk", Actions: steps}}},
	)}
}

func aplMove(yards string) *proto.APLAction {
	return &proto.APLAction{Action: &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: constValue(yards)}}}
}

func aplWait(duration string) *proto.APLAction {
	return &proto.APLAction{Action: &proto.APLAction_Wait{Wait: &proto.APLActionWait{Duration: constValue(duration)}}}
}

func TestAnEnemyStandsItsYardsToThePlayersSide(t *testing.T) {
	for _, tc := range []struct {
		player, typed float64
		spot          Spot
		toBoss        float64
	}{
		{5, 30, Spot{5, 30}, 30.413813},
		{28, 10, Spot{28, 10}, 29.732137},
		{28, 28, Spot{28, 28}, 39.59798},
		{0, 5, Spot{0, 5}, 5},
		{28, 0, Spot{}, 0},
	} {
		request := placementRequest(tc.player, tc.typed, 60)
		request.Encounter.Targets[0].StandsAt = 12 // Ignored: the player's own distance is the boss's.
		sim, fw := setupPlanSim(request, nil)
		runLifecycleUntil(sim, time.Millisecond)
		boss, enemy := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit
		if enemy.at != tc.spot || boss.at.yardsTo(enemy.at) != tc.toBoss || tc.typed > 0 && fw.DistanceTo(enemy) != tc.typed || fw.DistanceTo(boss) != tc.player {
			t.Errorf("the player at %v yd, an enemy at %v: got spot %v, %v yd from the boss, %v from the player and the boss at %v, want %v, %v from the boss",
				tc.player, tc.typed, enemy.at, boss.at.yardsTo(enemy.at), fw.DistanceTo(enemy), fw.DistanceTo(boss), tc.spot, tc.toBoss)
		}
	}
}

// The enemies there from the pull stand beside the boss until the run-in ends, then at the player's side where he stands.
func TestEnemiesArePlacedWhereTheRunInEnds(t *testing.T) {
	pacing := make([]*proto.APLAction, 0, 40)
	for range 20 {
		pacing = append(pacing, aplMove("20"), aplMove("25"))
	}
	pacing = append(pacing, aplMove("5"))
	for _, tc := range []struct {
		name     string
		start    float64
		rotation *proto.APLRotation
		before   time.Duration // The enemy still stands beside the boss then.
		after    time.Duration
		at       float64 // The player's yards from the boss as the enemy is placed.
	}{
		{"no walk in the rotation", 28, walkingRotation(), 0, time.Millisecond, 28},
		{"in melee range from the start", 5, walkingRotation(aplWait("3s"), aplMove("25")), 0, time.Millisecond, 5},
		{"a run into melee", 25, walkingRotation(aplMove("5")), 2800 * time.Millisecond, 3 * time.Second, 5},
		{"stops on the way into melee", 25, walkingRotation(aplWait("1.3s"), aplMove("15"), aplWait("2.8s"), aplMove("5")), 5400 * time.Millisecond, 5800 * time.Millisecond, 5},
		{"a spot at range", 25, walkingRotation(aplWait("1.3s"), aplMove("13.19")), 2900 * time.Millisecond, 3100 * time.Millisecond, 13.19},
		{"a long stop on the way to a spot at range", 25, walkingRotation(aplMove("20"), aplWait("6s"), aplMove("13.19")), 6900 * time.Millisecond, 7100 * time.Millisecond, 13.19},
		{"closer than the walk leads", 20, walkingRotation(aplWait("60s"), aplMove("28")), 1900 * time.Millisecond, 2100 * time.Millisecond, 20},
		{"a walk that never starts", 25, walkingRotation(aplWait("60s"), aplMove("5")), 9900 * time.Millisecond, 10100 * time.Millisecond, 25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := placementRequest(tc.start, 30)
			request.Raid.Parties[0].Players[0].Rotation = tc.rotation
			sim, _ := setupPlanSim(request, nil)
			for range 2 { // The second iteration places it anew.
				enemy := &sim.Encounter.AllTargets[1].Unit
				if tc.before > 0 {
					runLifecycleUntil(sim, tc.before)
					if enemy.at != (Spot{}) {
						t.Errorf("at %v: the enemy stands at %v, want it beside the boss", tc.before, enemy.at)
					}
				}
				runLifecycleUntil(sim, tc.after)
				if want := (Spot{X: tc.at, Y: 30}); enemy.at != want {
					t.Errorf("at %v: the enemy stands at %v, want %v", tc.after, enemy.at, want)
				}
				sim.Cleanup()
				sim.Reset()
				sim.PrePull()
			}
		})
	}

	t.Run("a player who never arrives", func(t *testing.T) {
		request := placementRequest(25, 30)
		request.Raid.Parties[0].Players[0].Rotation = walkingRotation(pacing...)
		sim, fw := setupPlanSim(request, nil)
		enemy := &sim.Encounter.AllTargets[1].Unit
		runLifecycleUntil(sim, 10*time.Second-time.Millisecond)
		early := enemy.at
		runLifecycleUntil(sim, 10*time.Second)
		if early != (Spot{}) || enemy.at.yardsTo(fw.at) != 30 {
			t.Errorf("the enemy stands at %v before 10 s and %v from the player at 10 s, want it beside the boss and at 30 yd", early, enemy.at.yardsTo(fw.at))
		}
	})
}

// A wave and a target back from its downtime count from the player's spot at that moment. An add there at the pull waits for
// the run-in, and one with no yards comes in beside the boss.
func TestEnemiesThatComeInLaterCountFromThePlayersSpotThen(t *testing.T) {
	early, late := testAddWave(1, 0, 0.9, nil), testAddWave(1, 0.2, 0.7, nil)
	early.StandsAt, late.StandsAt = 20, 30
	request := placementRequest(25, 10)
	request.Raid.Parties[0].Players[0].Rotation = walkingRotation(aplMove("5"), aplWait("10s"), aplMove("15"))
	request.Encounter.Plan = &proto.EncounterPlan{
		Downtimes: []*proto.PlanDowntime{downtime(1, 0.3, 0.5, false)},
		AddWaves:  []*proto.AddWave{early, late, testAddWave(1, 0.2, 0.7, nil)},
	}
	sim, _ := setupPlanSim(request, nil)
	check := func(at float64, want ...Spot) {
		t.Helper()
		runLifecycleUntil(sim, planAt(at))
		for i, spot := range want {
			if got := sim.Encounter.AllTargetUnits[i].at; got != spot {
				t.Errorf("at %v of the fight, target %d: at %v, want %v", at, i, got, spot)
			}
		}
	}
	check(0.005, Spot{}, Spot{}, Spot{})
	check(0.1, Spot{}, Spot{5, 10}, Spot{5, 20})
	check(0.6, Spot{}, Spot{15, 10}, Spot{5, 20}, Spot{15, 30}, Spot{})
}
