package bulk

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	googleProto "google.golang.org/protobuf/proto"
)

// Per-iteration DPS of 21 lanes that share most of their noise, with candidates spread around the baseline so the race
// drops some at once, some later and settles the rest.
func sessionTestValues() raceValues {
	rng := rand.New(rand.NewPCG(3, 5))
	const iterations = 4000
	shared := make([]float64, iterations)
	for i := range shared {
		shared[i] = 1000 + 40*rng.NormFloat64()
	}
	own := make([][]float64, 21)
	for lane := range own {
		own[lane] = make([]float64, iterations)
		for i := range own[lane] {
			own[lane][i] = 8 * rng.NormFloat64()
		}
	}
	return func(lane, round int32) []float64 {
		return block(func(i int) float64 {
			j := (int(round)*BulkRaceBlockIterations + i) % iterations
			return shared[j] + own[lane][j] + 0.4*float64(lane%7)*float64(lane%3)
		})
	}
}

// A message through its wire form, as it crosses to the worker and back.
func overTheWire[M googleProto.Message](t *testing.T, message M) M {
	t.Helper()
	bytes, err := googleProto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	decoded := message.ProtoReflect().New().Interface().(M)
	if err := googleProto.Unmarshal(bytes, decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

// Runs the session round by round on the values and returns each round's decision and ±, and the result. Fails when
// the session opens with another target than the rule's.
func runSession(t *testing.T, id string, request *proto.BulkSimRequest, values raceValues) ([]rounds.Decision, []float64, *proto.BulkSimResult) {
	t.Helper()
	opened := BulkRaceOpen(overTheWire(t, &proto.BulkRaceOpenRequest{Session: id, Request: request, Workers: 4}))
	if opened.Failed != nil {
		t.Fatalf("open: %s", opened.Failed.Message)
	}
	if want := bulkRaceFinish(request.BaseRequest.SimOptions, opened.MaxIterations).targetPct; opened.TargetErrorPct != want {
		t.Fatalf("the session opens with a target of %v, want the rule's %v", opened.TargetErrorPct, want)
	}
	live := make([]int32, opened.Lanes)
	for i := range live {
		live[i] = int32(i)
	}
	var decisions []rounds.Decision
	var errorPcts []float64
	for round := int32(0); ; round++ {
		step := &proto.BulkRaceStepRequest{Session: id, Round: round}
		for _, lane := range live {
			step.Blocks = append(step.Blocks, &proto.BulkRaceBlock{Lane: lane, Values: values(lane, round)})
		}
		result := overTheWire(t, BulkRaceStep(overTheWire(t, step)))
		if result.Failed != nil {
			t.Fatalf("round %d: %s", round, result.Failed.Message)
		}
		decisions = append(decisions, rounds.Decision{Leave: result.Leave, End: result.End, Projected: result.ProjectedIterations})
		errorPcts = append(errorPcts, result.ErrorPct)
		live = slices.DeleteFunc(live, func(lane int32) bool { return slices.Contains(result.Leave, lane) })
		if result.End {
			return decisions, errorPcts, result.Result
		}
	}
}

func sessionTestRequest() *proto.BulkSimRequest {
	request := bulkSimTestRequest(100, 20)
	request.TopResults = 3
	return request
}

// The session fed over the wire round by round decides as the rule held in memory, round for round, at the same ±, and
// returns the same result, with a count and with a Target ±.
func TestBulkRaceSessionMatchesTheRuleInMemory(t *testing.T) {
	for _, target := range []float64{0, 0.2} {
		request := sessionTestRequest()
		if target > 0 {
			request.BaseRequest.SimOptions.Precision = &proto.SimPrecision{TargetErrorPct: target}
		}
		values := sessionTestValues()
		race := newBulkRace(20, 3, request.BaseRequest.SimOptions)
		steps := runRace(t, race, values)
		want := bulkRaceResult(race, GetBulkSimBaselineGear(request), bulkSimCandidates(request), 101, 4)
		if race.testDrops == 0 || race.race.iterations == 0 || !race.fixed {
			t.Fatalf("target %v: the values drop nothing by test or never settle, so they prove little", target)
		}

		id := fmt.Sprintf("match %v", target)
		decisions, errorPcts, got := runSession(t, id, request, values)
		if len(decisions) != len(steps) {
			t.Fatalf("target %v: the session ran %d rounds, the rule %d", target, len(decisions), len(steps))
		}
		for round, step := range steps {
			if decision := decisions[round]; !slices.Equal(decision.Leave, step.decision.Leave) || decision.End != step.decision.End || decision.Projected != step.decision.Projected ||
				math.Float64bits(errorPcts[round]) != math.Float64bits(step.errorPct) {
				t.Fatalf("target %v, round %d: session decided %+v at ± %v, the rule %+v at ± %v", target, round, decision, errorPcts[round], step.decision, step.errorPct)
			}
		}
		if last := errorPcts[len(errorPcts)-1]; (last > 0) != (target > 0) {
			t.Errorf("target %v: the session ends at ± %v", target, last)
		}
		if !googleProto.Equal(withoutTimings(got), withoutTimings(want)) {
			t.Fatalf("target %v: session result %v, want %v", target, withoutTimings(got), withoutTimings(want))
		}
		if bulkRaceSessions.byID[id] != nil {
			t.Errorf("target %v: the session is still open after the race ended", target)
		}

		// One value off in a shown row's first block moves the result, so the comparison above can fail.
		shownLane := want.TopResults[0].CandidateIndex + 1
		mutated := func(lane, round int32) []float64 {
			block := values(lane, round)
			if lane == shownLane && round == 0 {
				block[17] += 500
			}
			return block
		}
		if _, _, moved := runSession(t, "mutated", request, mutated); googleProto.Equal(withoutTimings(moved), withoutTimings(want)) {
			t.Errorf("target %v: a changed value left the result as it was", target)
		}
	}
}

// A session that is not open, a round out of order, a block missing or a block's error ends the run with a plain error
// and closes the session.
func TestBulkRaceSessionEndsTheRunOnARoundItCannotStep(t *testing.T) {
	request := sessionTestRequest()
	values := sessionTestValues()
	blocks := func(round int32, lanes ...int32) []*proto.BulkRaceBlock {
		var out []*proto.BulkRaceBlock
		for _, lane := range lanes {
			out = append(out, &proto.BulkRaceBlock{Lane: lane, Values: values(lane, round)})
		}
		return out
	}
	every := make([]int32, 21)
	for i := range every {
		every[i] = int32(i)
	}
	for name, step := range map[string]func(id string) *proto.BulkRaceStepRequest{
		"not open": func(string) *proto.BulkRaceStepRequest {
			return &proto.BulkRaceStepRequest{Session: "never-opened", Blocks: blocks(0, every...)}
		},
		"round 1 first": func(id string) *proto.BulkRaceStepRequest {
			return &proto.BulkRaceStepRequest{Session: id, Round: 1, Blocks: blocks(1, every...)}
		},
		"lane missing": func(id string) *proto.BulkRaceStepRequest {
			return &proto.BulkRaceStepRequest{Session: id, Blocks: blocks(0, every[:20]...)}
		},
		"block's error": func(id string) *proto.BulkRaceStepRequest {
			step := &proto.BulkRaceStepRequest{Session: id, Blocks: blocks(0, every...)}
			step.Blocks[3] = &proto.BulkRaceBlock{Lane: 3, Error: &proto.ErrorOutcome{Message: "the block failed"}}
			return step
		},
	} {
		id := fmt.Sprintf("fails-%s", name)
		if opened := BulkRaceOpen(&proto.BulkRaceOpenRequest{Session: id, Request: request}); opened.Failed != nil {
			t.Fatalf("%s: open: %s", name, opened.Failed.Message)
		}
		result := BulkRaceStep(step(id))
		if result.Failed == nil || result.Failed.Message == "" || result.End || result.Result != nil {
			t.Errorf("%s: stepped to %v, want a plain error", name, result)
		}
		if bulkRaceSessions.byID[id] != nil && name != "not open" {
			t.Errorf("%s: the session is still open", name)
		}
		BulkRaceClose(&proto.BulkRaceCloseRequest{Session: id})
		if again := BulkRaceStep(step(id)); again.Failed == nil {
			t.Errorf("%s: a closed session stepped", name)
		}
	}
	if opened := BulkRaceOpen(&proto.BulkRaceOpenRequest{Session: "no-seed", Request: func() *proto.BulkSimRequest {
		request := sessionTestRequest()
		request.BaseRequest.SimOptions.RandomSeed = 0
		return request
	}()}); opened.Failed == nil {
		t.Errorf("a session opened without the run's seed")
	}
}
