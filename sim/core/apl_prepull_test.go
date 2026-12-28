package core

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

// A pre-pull cast of one of the fake swing caster's spells.
func prepullCastAt(spellID int32, doAt string) *proto.APLPrepullAction {
	return &proto.APLPrepullAction{
		DoAtValue: constValue(doAt),
		Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
			SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: spellID}},
		}}},
	}
}

// The warnings on each prepull action, as ComputeStats hands them to the UI.
func prepullWarningsInStats(prepullActions ...*proto.APLPrepullAction) []*proto.APLActionStats {
	request := fakeSwingCasterRequest()
	request.Raid.Parties[0].Players[0].Rotation.PrepullActions = prepullActions
	result := ComputeStats(&proto.ComputeStatsRequest{Raid: request.Raid, Encounter: request.Encounter})
	return result.RaidStats.Parties[0].Players[0].RotationStats.PrepullActions
}

// Two pre-pull casts back to back, the second at the instant the first one ends or pressed inside the
// spell queue window before it ends. The spell has no cooldown. Both complete before the pull.
func TestPrepullCastAtPreviousCastEnd(t *testing.T) {
	for _, secondAt := range []string{"-3s", "-3.2s"} {
		request := fakeSwingCasterRequest()
		request.Raid.Parties[0].Players[0].Rotation.PrepullActions = []*proto.APLPrepullAction{prepullCastAt(1, "-5s"), prepullCastAt(1, secondAt)}

		sim := NewSim(request, simsignals.CreateSignals())
		sim.Reset()
		sim.PrePull()
		fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
		stepSwingSim(t, sim, -time.Second/2)

		if casts := fc.Resetting.SpellMetrics[0].Casts; casts != 2 {
			t.Fatalf("second cast at %s: expected both pre-pull casts complete by -0.5s, got %d", secondAt, casts)
		}
	}
}

// A pre-pull cast pressed on a GCD held past the spell queue window warns, with the reason, on its own prepull action.
func TestPrepullCastFailureWarnsInStats(t *testing.T) {
	prepull := prepullWarningsInStats(prepullCastAt(4, "-3s"), prepullCastAt(4, "-2s"))

	wantWarnings(t, "cast that starts", prepull[0].Validations)
	wantWarnings(t, "cast pressed on its GCD", prepull[1].Validations, "{SpellID: 4} failed to cast 2s before the pull: GCD on cooldown for 500ms")
}

// A pre-pull hardcast that cannot complete warns on the prepull action that ran last before its end: its own, or one pressed during it.
func TestPrepullCastEndFailureWarnsOnTheLastActionRun(t *testing.T) {
	prepull := prepullWarningsInStats(prepullCastAt(3, "-5s"), prepullCastAt(1, "-2s"))
	wantWarnings(t, "cast that cannot complete", prepull[0].Validations, "{SpellID: 3} failed to cast 3s before the pull: extra spell condition")
	wantWarnings(t, "cast after it", prepull[1].Validations)

	prepull = prepullWarningsInStats(prepullCastAt(3, "-5s"), prepullCastAt(4, "-4s"))
	wantWarnings(t, "cast with a press during it", prepull[0].Validations)
	wantWarnings(t, "press during the cast", prepull[1].Validations, "{SpellID: 4} failed to cast 4s before the pull: GCD on cooldown", "{SpellID: 3} failed to cast 3s before the pull: extra spell condition")
}

// A prepull action that panics leaves the stats whole.
func TestPrepullPanicKeepsStats(t *testing.T) {
	prepull := prepullWarningsInStats(prepullCastAt(5, "-1s"))

	wantWarnings(t, "cast that panics", prepull[0].Validations)
}

// A pre-pull cast that fails is in the sim's log at its time.
func TestPrepullCastFailureIsLogged(t *testing.T) {
	request := fakeSwingCasterRequest()
	request.SimOptions.Debug, request.SimOptions.Iterations = true, 1
	request.Raid.Parties[0].Players[0].Rotation.PrepullActions = []*proto.APLPrepullAction{prepullCastAt(4, "-3s"), prepullCastAt(4, "-2s")}

	logs := RunRaidSim(request).Logs
	if want := "[-2.00] [Paladin (#1)] {SpellID: 4} failed to cast: GCD on cooldown"; !strings.Contains(logs, want) {
		t.Errorf("the log has no line %q", want)
	}
}

func TestPrepullActionCondition(t *testing.T) {
	// A pre-pull Change Target to the second target, run only when the encounter has more targets than minTargets.
	runPrepull := func(minTargets string) (current *Unit, second *Unit) {
		request := fakeRageSimRequest()
		request.Encounter.Targets = append(request.Encounter.Targets, &proto.Target{Name: "second target", Level: 63, MobType: proto.MobType_MobTypeHumanoid, SwingSpeed: 2})
		request.Raid.Parties[0].Players[0].Rotation.PrepullActions = []*proto.APLPrepullAction{{
			DoAtValue: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "-1s"}}},
			Action: &proto.APLAction{
				Condition: &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
					Op:  proto.APLValueCompare_OpGt,
					Lhs: &proto.APLValue{Value: &proto.APLValue_NumberTargets{NumberTargets: &proto.APLValueNumberTargets{}}},
					Rhs: constValue(minTargets),
				}}},
				Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{
					NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: 1},
				}},
			},
		}}

		sim := setupFakeRageSimFrom(request)
		fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
		for _, prepull := range sim.prepullActions {
			prepull.Action(sim)
		}
		return fw.CurrentTarget, sim.Encounter.AllTargetUnits[1]
	}

	if current, second := runPrepull("1"); current != second {
		t.Errorf("2 targets > 1: current target is %q, want %q", current.Label, second.Label)
	}
	if current, second := runPrepull("2"); current == second {
		t.Errorf("2 targets > 2: current target is %q, want the first target", current.Label)
	}
}

// A 'Do At' that reads the encounter, here the current time, or that is not a time leaves its prepull action out
// with a warning. One that is a whole number of seconds is read as that many seconds.
func TestPrepullDoAtValues(t *testing.T) {
	currentTime := &proto.APLValue{Value: &proto.APLValue_CurrentTime{CurrentTime: &proto.APLValueCurrentTime{}}}
	minusTwo := &proto.APLValue{Value: &proto.APLValue_Math{Math: &proto.APLValueMath{Op: proto.APLValueMath_OpMul, Lhs: constValue("-1"), Rhs: constValue("2")}}}
	cases := []struct {
		doAt *proto.APLValue
		want []string
	}{
		{currentTime, []string{"cannot be read before the pull"}},
		{yesNoValue(), []string{"Cannot read a yes/no value as a duration", "'Do At' needs a time"}},
		{minusTwo, nil},
	}
	request := fakeRageSimRequest()
	for _, tc := range cases {
		request.Raid.Parties[0].Players[0].Rotation.PrepullActions = append(request.Raid.Parties[0].Players[0].Rotation.PrepullActions, &proto.APLPrepullAction{
			DoAtValue: tc.doAt,
			Action: &proto.APLAction{Action: &proto.APLAction_ChangeTarget{ChangeTarget: &proto.APLActionChangeTarget{
				NewTarget: &proto.UnitReference{Type: proto.UnitReference_Target, Index: 0},
			}}},
		})
	}
	sim := setupFakeRageSimFrom(request)
	rot := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior).Rotation

	for i, tc := range cases {
		wantWarnings(t, fmt.Sprintf("Do At %d", i), rot.prepullValidations[i], tc.want...)
	}
	if len(rot.prepullActions) != 1 || len(sim.prepullActions) != 1 || sim.prepullActions[0].DoAt != -2*time.Second {
		t.Errorf("%d prepull actions, want the one at -2s; the sim runs %v", len(rot.prepullActions), sim.prepullActions)
	}
}

// Each prepull action's condition reads the state at its own time, through a variable as written directly: the rage is
// 0 at the first of two actions and 80 at the second.
func TestPrepullConditionReadsAVariableAnew(t *testing.T) {
	overFifty := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  proto.APLValueCompare_OpGt,
		Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentRage{CurrentRage: &proto.APLValueCurrentRage{}}},
		Rhs: constValue("50"),
	}}}
	for name, condition := range map[string]*proto.APLValue{
		"written directly":   overFifty,
		"through a variable": {Value: &proto.APLValue_VariableRef{VariableRef: &proto.APLValueVariableRef{Name: "over fifty"}}},
	} {
		request := fakeRageSimRequest()
		request.Encounter.Targets = append(request.Encounter.Targets, request.Encounter.Targets[0])
		rotation := request.Raid.Parties[0].Players[0].Rotation
		rotation.ValueVariables = []*proto.APLValueVariable{{Name: "over fifty", Value: overFifty}}
		for _, doAt := range []string{"-3s", "-1s"} {
			changeTarget := changeTargetTo(1)
			changeTarget.Condition = condition
			rotation.PrepullActions = append(rotation.PrepullActions, &proto.APLPrepullAction{DoAtValue: constValue(doAt), Action: changeTarget})
		}
		sim := setupFakeRageSimFrom(request)
		fw := sim.Raid.Parties[0].Players[0].(*FakeRageWarrior)
		second := sim.Encounter.AllTargetUnits[1]

		sim.prepullActions[0].Action(sim)
		if fw.CurrentTarget == second {
			t.Errorf("%s: the first action ran at 0 rage", name)
		}
		fw.currentRage = 80
		sim.prepullActions[1].Action(sim)
		if fw.CurrentTarget != second {
			t.Errorf("%s: the second action did not run at 80 rage", name)
		}
	}
}
