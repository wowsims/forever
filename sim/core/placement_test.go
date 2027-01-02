package core

import (
	"fmt"
	"slices"
	"strings"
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
	const left, right, behind, front = proto.EnemySide_EnemySideLeft, proto.EnemySide_EnemySideRight, proto.EnemySide_EnemySideBehind, proto.EnemySide_EnemySideFront
	for _, tc := range []struct {
		player, typed float64
		side          proto.EnemySide
		spot          Spot
		toBoss        float64
	}{
		{5, 30, left, Spot{5, 30}, 30.413813},
		{28, 10, left, Spot{28, 10}, 29.732137},
		{28, 28, left, Spot{28, 28}, 39.59798},
		{28, 28, right, Spot{28, -28}, 39.59798},
		{28, 10, behind, Spot{38, 0}, 38},
		{28, 10, front, Spot{18, 0}, 18},
		{5, 30, front, Spot{-25, 0}, 25},
		{0, 5, left, Spot{0, 5}, 5},
		{28, 0, right, Spot{}, 0},
	} {
		request := placementRequest(tc.player, tc.typed, 60)
		request.Encounter.Targets[1].Side = tc.side
		request.Encounter.Targets[0].StandsAt = 12 // Ignored: the player's own distance is the boss's.
		sim, fw := setupPlanSim(request, nil)
		runLifecycleUntil(sim, time.Millisecond)
		boss, enemy := &sim.Encounter.AllTargets[0].Unit, &sim.Encounter.AllTargets[1].Unit
		if enemy.at != tc.spot || boss.at.yardsTo(enemy.at) != tc.toBoss || tc.typed > 0 && fw.DistanceTo(enemy) != tc.typed || fw.DistanceTo(boss) != tc.player {
			t.Errorf("the player at %v yd, an enemy at %v, %v: got spot %v, %v yd from the boss, %v from the player and the boss at %v, want %v, %v from the boss",
				tc.player, tc.typed, tc.side, enemy.at, boss.at.yardsTo(enemy.at), fw.DistanceTo(enemy), fw.DistanceTo(boss), tc.spot, tc.toBoss)
		}
	}
}

// The enemies there from the pull stand, before the first prepull cast on, to the side of the place the player's rotation
// takes him to: after his prepull walks, the nearest range he walks to, if that is nearer than he stands.
func TestEnemiesStandWhereTheRunInWillEnd(t *testing.T) {
	weaves := func(on string) *proto.APLRotation {
		weave := &proto.APLListItem{Action: &proto.APLAction{Condition: constValue(on), Action: &proto.APLAction_GroupReference{GroupReference: &proto.APLActionGroupReference{GroupName: "weave"}}}}
		return &proto.APLRotation{
			Type:         proto.APLRotation_TypeAPL,
			PriorityList: append(aplItems(aplMove("13.19")), weave),
			Groups:       []*proto.APLGroup{{Name: "weave", Actions: aplItems(aplMove("4.99"))}},
		}
	}
	prepull := func(rotation *proto.APLRotation, at, yards string) *proto.APLRotation {
		rotation.PrepullActions = append(rotation.PrepullActions, &proto.APLPrepullAction{Action: aplMove(yards), DoAtValue: constValue(at)})
		return rotation
	}
	for _, tc := range []struct {
		name     string
		start    float64
		rotation *proto.APLRotation
		at       float64 // The player's yards from the boss when the run-in is over.
	}{
		{"no walk in the rotation", 28, walkingRotation(), 28},
		{"a walk into melee", 25, walkingRotation(aplWait("3s"), aplMove("5")), 5},
		{"the nearest of two walks", 25, walkingRotation(aplMove("13.19"), aplMove("4.99"), aplMove("13.19")), 4.99},
		{"closer than the walk leads", 12, walkingRotation(aplMove("28")), 12},
		{"out before the pull, in after it", 12, prepull(walkingRotation(aplMove("13.19")), "-19s", "25"), 13.19},
		{"the last of two walks before the pull", 12, prepull(prepull(walkingRotation(), "-5s", "20"), "-19s", "25"), 20},
		{"a walk in a group that is on", 25, weaves("true"), 4.99},
		{"a walk in a group that is off", 25, weaves("false"), 13.19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := placementRequest(tc.start, 30, 0)
			request.Raid.Parties[0].Players[0].Rotation = tc.rotation
			var beforePull []Spot
			sim, _ := setupPlanSim(request, func(char *Character) {
				char.RegisterPrepullAction(-30*time.Second, func(sim *Simulation) { beforePull = append(beforePull, sim.Encounter.AllTargetUnits[1].at) })
			})
			for range 2 {
				runLifecycleUntil(sim, 40*time.Second)
				for i, want := range []Spot{{}, {X: tc.at, Y: 30}, {}} {
					if got := sim.Encounter.AllTargetUnits[i].at; got != want {
						t.Errorf("target %d stands at %v, want %v", i, got, want)
					}
				}
				sim.Cleanup()
				sim.Reset()
				sim.PrePull()
			}
			if want := (Spot{X: tc.at, Y: 30}); len(beforePull) < 2 || beforePull[0] != want || beforePull[1] != want {
				t.Errorf("before the pull the enemy stands at %v, want %v", beforePull, want)
			}
		})
	}
}

// A wave and a target back from its downtime count from the player's spot at that moment. An add that spawns at the pull
// counts from where the run-in ends, and one with no yards comes in beside the boss.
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
	check(0.005, Spot{}, Spot{5, 10}, Spot{5, 20})
	check(0.1, Spot{}, Spot{5, 10}, Spot{5, 20})
	check(0.6, Spot{}, Spot{15, 10}, Spot{5, 20}, Spot{15, 30}, Spot{})
}

// At the pull the log says where each unit stands, but for one still on a walk from before it, whose line says where it is.
func TestThePullLogsWhereTheUnitsStandThatDoNotWalk(t *testing.T) {
	request := placementRequest(25, 30)
	request.Raid.Parties[0].Players[0].Rotation = walkingRotation()
	request.Raid.Parties[0].Players[0].Rotation.PrepullActions = []*proto.APLPrepullAction{{Action: aplMove("5"), DoAtValue: constValue("-1s")}}
	sim, _ := setupPlanSim(request, nil)
	var stands, walks []string
	sim.Log = func(message string, vals ...interface{}) {
		switch line := fmt.Sprintf(message, vals...); {
		case strings.Contains(line, "Stands at"):
			stands = append(stands, line)
		case strings.Contains(line, "Walking from"):
			walks = append(walks, line)
		}
	}
	runLifecycleUntil(sim, 0)
	if len(walks) != 1 || len(stands) != 2 || strings.Contains(strings.Join(stands, ""), "Warrior") {
		t.Errorf("walks %q, stands %q, want the player's walk and the places of the two enemies", walks, stands)
	}
}

// The log says whom the player targets at the pull and at each switch after it, by his rotation or because his target went.
func TestTheLogNamesThePlayersTarget(t *testing.T) {
	request := placementRequest(4, 30)
	request.Encounter.Plan = &proto.EncounterPlan{Downtimes: []*proto.PlanDowntime{downtime(0, 0.1, 0.2, false)}}
	sim, fw := setupPlanSim(request, nil)
	var targets []string
	sim.Log = func(message string, vals ...interface{}) {
		if _, target, found := strings.Cut(fmt.Sprintf(message, vals...), "[Warrior (#1)] Targets "); found {
			targets = append(targets, target)
		}
	}
	runLifecycleUntil(sim, planAt(0.3))
	fw.SetCurrentTarget(sim, sim.Encounter.AllTargetUnits[1])
	fw.SetCurrentTarget(sim, sim.Encounter.AllTargetUnits[1])
	if want := []string{"Target 1", "Target 2", "Target 1", "Target 2"}; !slices.Equal(targets, want) {
		t.Errorf("the log names %q, want %q: the pull, the boss down, the boss back and a switch", targets, want)
	}
}
