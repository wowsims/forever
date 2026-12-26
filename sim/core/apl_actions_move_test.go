package core

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// A walk whose length rounds is still the walk to its range, so looking again does not start it anew.
func TestMoveRecheckKeepsOneWalk(t *testing.T) {
	sim := setupFakeRageSimFrom(fakeRageSimRequest())
	fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
	fw.Rotation = fw.newAPLRotation(&proto.APLRotation{
		Type: proto.APLRotation_TypeAPL,
		PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
			Action: &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: constValue("3.3"), RecheckWhileMoving: true}},
		}}},
	})
	fw.StartDistanceFromTarget = 27.4567
	starts := 0
	fw.RegisterMovementCallback(func(_ *Simulation, kind MovementUpdateType) {
		if kind == MovementStart {
			starts++
		}
	})
	sim.Cleanup()
	sim.Reset()
	sim.PrePull()
	ct := &channelTest{sim: sim, fw: fw, rot: fw.Rotation}
	ct.runUntil(5 * time.Second)

	if starts != 1 || fw.DistanceTo(fw.CurrentTarget) != 3.3 {
		t.Errorf("%d walks to %v yd, want one to 3.3", starts, fw.DistanceTo(fw.CurrentTarget))
	}
}

// A walk whose move re-checks while moving stops where it is once the move's condition turns false, and
// turns to the move's range when that changes. A move that does not re-check walks on to the range it set
// out for. A speed change on the way does not end the re-check.
func TestMoveRecheckWhileMoving(t *testing.T) {
	currentTime := &proto.APLValue{Value: &proto.APLValue_CurrentTime{CurrentTime: &proto.APLValueCurrentTime{}}}
	firstSecond := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op: proto.APLValueCompare_OpLt, Lhs: currentTime, Rhs: constValue("1s"),
	}}}
	// 20 yd at the pull, closing in at 30 yd a second, never under 3 yd.
	shrinking := &proto.APLValue{Value: &proto.APLValue_Max{Max: &proto.APLValueMax{Vals: []*proto.APLValue{
		constValue("3"),
		{Value: &proto.APLValue_Math{Math: &proto.APLValueMath{
			Op:  proto.APLValueMath_OpSub,
			Lhs: constValue("20"),
			Rhs: &proto.APLValue{Value: &proto.APLValue_Math{Math: &proto.APLValueMath{
				Op:  proto.APLValueMath_OpMul,
				Lhs: constValue("30"),
				Rhs: &proto.APLValue{Value: &proto.APLValue_Math{Math: &proto.APLValueMath{Op: proto.APLValueMath_OpDiv, Lhs: currentTime, Rhs: constValue("1s")}}},
			}}},
		}}},
	}}}}

	run := func(t *testing.T, condition, moveRange *proto.APLValue, recheck bool, until time.Duration, speedChanges ...float64) *FakeRageWarrior {
		sim := setupFakeRageSimFrom(fakeRageSimRequest())
		fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
		fw.Rotation = fw.newAPLRotation(&proto.APLRotation{
			Type: proto.APLRotation_TypeAPL,
			PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
				Condition: condition,
				Action:    &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: moveRange, RecheckWhileMoving: recheck}},
			}}},
		})
		sim.Cleanup()
		sim.Reset()
		sim.PrePull()
		sim.Step()
		fw.AutoAttacks.CancelAutoSwing(sim)

		// One change each 150ms, the first while the shrinking range still changes.
		for i, amount := range speedChanges {
			sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
				DoAt:     time.Duration(i+1) * 150 * time.Millisecond,
				OnAction: func(sim *Simulation) { fw.MultiplyMovementSpeed(sim, amount) },
			}))
		}

		ct := &channelTest{sim: sim, fw: fw, rot: fw.Rotation}
		ct.runUntil(until)
		fw.UpdatePosition(sim, false)
		return fw
	}

	t.Run("stops once its condition turns false", func(t *testing.T) {
		fw := run(t, firstSecond, constValue("20"), true, 3*time.Second)
		speed, reaction := fw.GetMovementSpeed(), fw.ReactionTime.Seconds()
		if fw.Moving {
			t.Fatalf("still walking at 3s")
		}
		if d := fw.DistanceTo(fw.CurrentTarget); d < speed*1 || d > speed*(1+reaction)+1e-6 {
			t.Errorf("stopped at %.3f yd, want %.3f to %.3f yd", d, speed, speed*(1+reaction))
		}
	})

	t.Run("walks on without the re-check", func(t *testing.T) {
		fw := run(t, firstSecond, constValue("20"), false, 3*time.Second)
		if d := fw.DistanceTo(fw.CurrentTarget); math.Abs(d-20) > 1e-6 {
			t.Errorf("ended at %.3f yd, want 20 yd", d)
		}
	})

	t.Run("turns to the range when it changes", func(t *testing.T) {
		fw := run(t, nil, shrinking, true, 2*time.Second)
		if d := fw.DistanceTo(fw.CurrentTarget); math.Abs(d-3) > 1e-6 {
			t.Errorf("at %.3f yd at 2s, want 3 yd", d)
		}
		without := run(t, nil, shrinking, false, 2*time.Second)
		if d := without.DistanceTo(without.CurrentTarget); d < 10 {
			t.Errorf("without the re-check, at %.3f yd at 2s, want it still on the way out to 20 yd", d)
		}
	})

	t.Run("stops once its condition turns false after speed changes", func(t *testing.T) {
		fw := run(t, firstSecond, constValue("20"), true, 3*time.Second, 2, 0.5)
		if fw.Moving {
			t.Fatalf("still walking at 3s")
		}
		// 150ms of the first second at twice the speed.
		speed, reaction := fw.GetMovementSpeed(), fw.ReactionTime.Seconds()
		if d := fw.DistanceTo(fw.CurrentTarget); d < speed*1.15-1e-6 || d > speed*(1.15+reaction)+1e-6 {
			t.Errorf("stopped at %.3f yd, want %.3f to %.3f yd", d, speed*1.15, speed*(1.15+reaction))
		}
	})

	t.Run("turns to the range when it changes after a speed change", func(t *testing.T) {
		fw := run(t, nil, shrinking, true, 2*time.Second, 2)
		if d := fw.DistanceTo(fw.CurrentTarget); math.Abs(d-3) > 1e-6 {
			t.Errorf("at %.3f yd at 2s, want 3 yd", d)
		}
	})
}

// A walk logs where it starts, where it is headed and how long it takes, a stop logs where the unit ended up, and
// a speed change on the way logs the rest of the walk from where the unit is, so the log alone places a walking
// unit at every moment.
func TestWalksLogWhereTheUnitIs(t *testing.T) {
	sim := setupFakeRageSimFrom(fakeRageSimRequest())
	fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
	sim.Cleanup()
	sim.Reset()
	sim.PrePull()
	sim.Step()
	fw.AutoAttacks.CancelAutoSwing(sim)
	ct := &channelTest{sim: sim, fw: fw, rot: fw.Rotation}

	var logs []string
	sim.Log = func(message string, vals ...any) { logs = append(logs, fmt.Sprintf(message, vals...)) }
	// The walk's time is whole milliseconds, so the logged seconds sit within one of the exact time.
	walked := func(from, to float64, over time.Duration) {
		t.Helper()
		prefix := fmt.Sprintf("Walking from %.2f to %.2f yards over ", from, to)
		for _, line := range logs {
			if _, rest, ok := strings.Cut(line, prefix); ok {
				var seconds float64
				if _, err := fmt.Sscanf(rest, "%fs", &seconds); err == nil && (DurationFromSeconds(seconds)-over).Abs() <= time.Millisecond {
					return
				}
			}
		}
		t.Errorf("no log line walks from %.2f to %.2f yards over %v; the walks logged: %q", from, to, over, FilterSlice(logs, func(line string) bool { return strings.Contains(line, "walking") || strings.Contains(line, "Walking") }))
	}
	stopped := func(at float64) {
		t.Helper()
		want := fmt.Sprintf("Stopped walking at %.2f yards", at)
		if !slices.ContainsFunc(logs, func(line string) bool { return strings.Contains(line, want) }) {
			t.Errorf("no log line holds %q", want)
		}
	}

	start, speed := fw.DistanceTo(fw.CurrentTarget), fw.GetMovementSpeed()
	fw.MoveTo(fw.CurrentTarget, start+20, sim)
	walked(start, start+20, DurationFromSeconds(20/speed))
	ct.runUntil(sim.CurrentTime + 4*time.Second)
	stopped(start + 20)

	fw.MoveTo(fw.CurrentTarget, start, sim)
	ct.runUntil(sim.CurrentTime + time.Second)
	fw.MultiplyMovementSpeed(sim, 2)
	walked(start+20-speed, start, DurationFromSeconds((20-speed)/(2*speed)))
	ct.runUntil(sim.CurrentTime + 500*time.Millisecond)
	fw.StopMoving(sim)
	stopped(start + 20 - 2*speed)
}

// A spell is in range from its minimum range to its maximum after the range mods.
func TestSpellInRange(t *testing.T) {
	const shotID = 910105
	sim := setupFakeRageSimFrom(fakeRageSimRequest())
	fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
	sim.Environment.State = Constructed
	shot := fw.RegisterSpell(SpellConfig{
		ActionID:     ActionID{SpellID: shotID},
		Flags:        SpellFlagAPL,
		MinRange:     8,
		MaxRange:     30,
		ApplyEffects: func(*Simulation, *Unit, *Spell) {},
	})
	sim.Environment.State = Finalized
	shot.finalize()
	fw.Rotation = fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
	inRange := fw.Rotation.newAPLValue(&proto.APLValue{Value: &proto.APLValue_SpellInRange{SpellInRange: &proto.APLValueSpellInRange{SpellId: ActionID{SpellID: shotID}.ToProto()}}})

	for _, tc := range []struct {
		distance, rangeMultiplier float64
		want                      bool
	}{
		{5, 1, false},
		{10, 1, true},
		{30, 1, true},
		{35, 1, false},
		{35, 1.2, true},
	} {
		fw.StandAt(sim, tc.distance)
		shot.RangeMultiplier = tc.rangeMultiplier
		if got := inRange.GetBool(sim); got != tc.want {
			t.Errorf("at %v yd with range x%v: in range %v, want %v", tc.distance, tc.rangeMultiplier, got, tc.want)
		}
	}
}

// A Move, a Move Duration, a Wait or a Wait Until without a value it can read is left out of the rotation with
// a warning saying why.
func TestMoveAndWaitWithoutValue(t *testing.T) {
	yesNo := yesNoValue()
	text := &proto.APLValue{Value: &proto.APLValue_VariableRef{VariableRef: &proto.APLValueVariableRef{Name: "text"}}}
	cases := []struct {
		action *proto.APLAction
		want   []string
	}{
		{&proto.APLAction{Action: &proto.APLAction_Move{Move: &proto.APLActionMove{}}}, []string{"Move needs a range"}},
		{&proto.APLAction{Action: &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: text}}}, []string{"Cannot read text as a number", "Move needs a range"}},
		{&proto.APLAction{Action: &proto.APLAction_MoveDuration{MoveDuration: &proto.APLActionMoveDuration{}}}, []string{"Move Duration needs a duration"}},
		{&proto.APLAction{Action: &proto.APLAction_MoveDuration{MoveDuration: &proto.APLActionMoveDuration{Duration: yesNo}}}, []string{"Cannot read a yes/no value as a duration", "Move Duration needs a duration"}},
		{&proto.APLAction{Action: &proto.APLAction_Wait{Wait: &proto.APLActionWait{}}}, []string{"Wait needs a duration"}},
		{&proto.APLAction{Action: &proto.APLAction_Wait{Wait: &proto.APLActionWait{Duration: yesNo}}}, []string{"Cannot read a yes/no value as a duration", "Wait needs a duration"}},
		{&proto.APLAction{Action: &proto.APLAction_WaitUntil{WaitUntil: &proto.APLActionWaitUntil{}}}, []string{"Wait Until needs a condition"}},
	}
	config := &proto.APLRotation{
		Type:           proto.APLRotation_TypeAPL,
		ValueVariables: []*proto.APLValueVariable{{Name: "text", Value: constValue("far")}},
	}
	for _, tc := range cases {
		config.PriorityList = append(config.PriorityList, &proto.APLListItem{Action: tc.action})
	}
	sim := setupFakeRageSimFrom(fakeRageSimRequest())
	fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
	rot := fw.newAPLRotation(config)

	if len(rot.priorityList) != 0 {
		t.Errorf("priority list has %d actions, want none", len(rot.priorityList))
	}
	for i, tc := range cases {
		wantWarnings(t, fmt.Sprintf("action %d", i), rot.priorityListValidations[i], tc.want...)
	}
}
