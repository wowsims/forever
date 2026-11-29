package rounds

import (
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

func waitForAbort(abort simsignals.Signals) {
	for !abort.Abort.IsTriggered() {
		time.Sleep(100 * time.Microsecond)
	}
}

func abortedBlock() *proto.RaidSimResult {
	return &proto.RaidSimResult{Error: &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted}}
}

func runWithin(t *testing.T, plan Plan[float64]) (int32, *proto.ErrorOutcome) {
	t.Helper()
	type returned struct {
		rounds int32
		failed *proto.ErrorOutcome
	}
	done := make(chan returned, 1)
	go func() {
		rounds, failed := Run(plan)
		done <- returned{rounds, failed}
	}()
	select {
	case r := <-done:
		return r.rounds, r.failed
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
		return 0, nil
	}
}

// Blocks that finish in a random order on any worker count give the same steps, and no more than Workers blocks
// ever run at once.
func TestRunDecidesIndependentOfWorkers(t *testing.T) {
	for _, workers := range []int{1, 2, 3, 8} {
		for seed := range uint64(5) {
			rule := &scriptRule{decisions: leavingScript()}
			var running, mostRunning atomic.Int32
			rng := rand.New(rand.NewPCG(seed, uint64(workers)))
			delays := make([]time.Duration, 4*8)
			for i := range delays {
				delays[i] = time.Duration(rng.IntN(500)) * time.Microsecond
			}
			rounds, failed := runWithin(t, Plan[float64]{
				Lanes:     4,
				MaxRounds: 8,
				Workers:   workers,
				Rule:      rule,
				Block: func(lane, round int32, _ simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
					now := running.Add(1)
					for seen := mostRunning.Load(); now > seen && !mostRunning.CompareAndSwap(seen, now); seen = mostRunning.Load() {
					}
					time.Sleep(delays[lane*8+round])
					running.Add(-1)
					return scriptedBlock(lane, round)
				},
				Signals: simsignals.CreateSignals(),
			})
			if failed != nil || rounds != 6 {
				t.Fatalf("%d workers, seed %d: %d rounds, failed %v; want 6 rounds", workers, seed, rounds, failed)
			}
			if got := rule.recorded(); !slices.Equal(got, leavingSteps) {
				t.Fatalf("%d workers, seed %d: steps %q, want %q", workers, seed, got, leavingSteps)
			}
			if mostRunning.Load() > int32(workers) {
				t.Fatalf("%d workers: %d blocks ran at once", workers, mostRunning.Load())
			}
		}
	}
}

// With no end from the rule, the run steps every round below MaxRounds and returns.
func TestRunStopsAtMaxRounds(t *testing.T) {
	rule := &scriptRule{decisions: map[int32]Decision{}}
	rounds, failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 5,
		Workers:   3,
		Rule:      rule,
		Block: func(lane, round int32, _ simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
			return scriptedBlock(lane, round)
		},
		Signals: simsignals.CreateSignals(),
	})
	if failed != nil || rounds != 5 || len(rule.recorded()) != 5 {
		t.Fatalf("%d rounds, %d steps, failed %v; want 5 of each", rounds, len(rule.recorded()), failed)
	}
}

// A block of an lane that leaves is aborted while it runs, and its error is dropped.
func TestRunAbortsALeavingLane(t *testing.T) {
	rule := &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{1}}}}
	rounds, failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 3,
		Workers:   4,
		Rule:      rule,
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
			if lane == 1 && round > 0 {
				waitForAbort(abort)
				return abortedBlock()
			}
			return scriptedBlock(lane, round)
		},
		Signals: simsignals.CreateSignals(),
	})
	if failed != nil || rounds != 3 {
		t.Fatalf("%d rounds, failed %v; want 3 rounds", rounds, failed)
	}
}

// The parent's abort stops every running block and returns the aborted error.
func TestRunAbort(t *testing.T) {
	signals := simsignals.CreateSignals()
	var waiting, aborted atomic.Int32
	_, failed := runWithin(t, Plan[float64]{
		Lanes:     1,
		MaxRounds: 1000,
		Workers:   3,
		Rule:      &scriptRule{decisions: map[int32]Decision{}},
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
			if round == 5 {
				signals.Abort.Trigger()
			}
			if round < 5 {
				return scriptedBlock(lane, round)
			}
			waiting.Add(1)
			waitForAbort(abort)
			aborted.Add(1)
			return abortedBlock()
		},
		Signals: signals,
	})
	if failed.GetType() != proto.ErrorOutcomeType_ErrorOutcomeAborted {
		t.Fatalf("failed %v, want the aborted error", failed)
	}
	deadline := time.Now().Add(5 * time.Second)
	for aborted.Load() < waiting.Load() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if waiting.Load() == 0 || aborted.Load() != waiting.Load() {
		t.Fatalf("%d of %d running blocks aborted, want all of at least 1", aborted.Load(), waiting.Load())
	}
}

type panicRule struct{}

func (panicRule) Take(int32, *proto.RaidSimResult) float64 { return 0 }

func (panicRule) Step(int32, []int32, []float64) Decision { panic("the rule failed") }

func TestRunPanicInStepAbortsRunningBlocks(t *testing.T) {
	var entered, aborted atomic.Int32
	plan := Plan[float64]{
		Lanes:     1,
		MaxRounds: 10,
		Workers:   3,
		Rule:      panicRule{},
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
			if round == 0 {
				for entered.Load() < 2 {
					time.Sleep(100 * time.Microsecond)
				}
				return scriptedBlock(lane, round)
			}
			entered.Add(1)
			waitForAbort(abort)
			aborted.Add(1)
			return abortedBlock()
		},
		Signals: simsignals.CreateSignals(),
	}
	recovered := make(chan any, 1)
	go func() {
		defer func() { recovered <- recover() }()
		Run(plan)
	}()
	select {
	case r := <-recovered:
		if r != "the rule failed" {
			t.Fatalf("recovered %v, want the rule's panic", r)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not panic")
	}
	deadline := time.Now().Add(5 * time.Second)
	for aborted.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if aborted.Load() != 2 {
		t.Fatalf("%d of the 2 running blocks saw their abort", aborted.Load())
	}
}

// Lane 0 leaves at round 0 while its round 1 block waits in the queue, behind the 1 ms wasm sleep of both workers.
// That block is handed back unrun. Timing decides whether it reaches the queue in time, so the run repeats until it
// does, and a block never starts with its abort already triggered.
func TestRunSkipsABlockAbortedInTheQueue(t *testing.T) {
	skipped := false
	for attempt := 0; attempt < 20 && !skipped; attempt++ {
		var ranLeftLane, ranAborted atomic.Int32
		zeroDone := make(chan struct{})
		rounds, failed := runWithin(t, Plan[float64]{
			Lanes:     2,
			MaxRounds: 3,
			Workers:   2,
			Rule:      &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{0}}}},
			Block: func(lane, round int32, abort simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
				if abort.Abort.IsTriggered() {
					ranAborted.Add(1)
				}
				switch {
				case lane == 0 && round == 0:
					defer close(zeroDone)
				case lane == 1 && round == 0:
					<-zeroDone
				case lane == 0:
					ranLeftLane.Add(1)
				}
				return scriptedBlock(lane, round)
			},
			Signals: simsignals.CreateSignals(),
			InWasm:  true,
		})
		if failed != nil || rounds != 3 {
			t.Fatalf("%d rounds, failed %v; want 3 rounds", rounds, failed)
		}
		if ranAborted.Load() > 0 {
			t.Fatalf("%d blocks started with their abort already triggered", ranAborted.Load())
		}
		skipped = ranLeftLane.Load() == 0
	}
	if !skipped {
		t.Fatal("lane 0's round 1 block ran in every attempt")
	}
}

// Lane 0's round 1 block has reported 90 iterations when lane 0 leaves; those stay in Completed, and the fraction
// shown never falls.
func TestRunProgressNeverFallsWhenALaneLeaves(t *testing.T) {
	var reports []Progress
	rounds, failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 3,
		Workers:   3,
		Rule:      &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{0}, Projected: 1000}, 1: {Projected: 1000}}},
		Block: func(lane, round int32, abort simsignals.Signals, report func(int32)) *proto.RaidSimResult {
			switch {
			case lane == 0 && round == 0:
				time.Sleep(300 * time.Millisecond)
				return &proto.RaidSimResult{IterationsDone: 10}
			case lane == 0:
				report(90)
				waitForAbort(abort)
				return abortedBlock()
			case round > 0:
				time.Sleep(700 * time.Millisecond)
			}
			return scriptedBlock(lane, round)
		},
		Progress:  func(p Progress) { reports = append(reports, p) },
		Projected: 1000,
		Signals:   simsignals.CreateSignals(),
	})
	if failed != nil || rounds != 3 {
		t.Fatalf("%d rounds, failed %v; want 3 rounds", rounds, failed)
	}
	sawBlockReport, sawLeave := false, false
	for i, p := range reports {
		if p.Completed > p.Total {
			t.Errorf("report %d: %d of %d", i, p.Completed, p.Total)
		}
		if i > 0 {
			last := reports[i-1]
			if p.Completed < last.Completed || float64(p.Completed)/float64(p.Total) < float64(last.Completed)/float64(last.Total) {
				t.Errorf("report %d: %d of %d fell from %d of %d", i, p.Completed, p.Total, last.Completed, last.Total)
			}
		}
		sawBlockReport = sawBlockReport || (p.LanesDone == 0 && p.Completed == 190)
		sawLeave = sawLeave || p.LanesDone == 1
	}
	if !sawBlockReport || !sawLeave {
		t.Fatalf("reports %+v, want one counting the running block's 90 and one after lane 0 left", reports)
	}
}

// An error in a block past the end never fails the run; one in a stepped round does.
func TestRunErrorCountsWhenItsRoundSteps(t *testing.T) {
	for _, endAtRound0 := range []bool{true, false} {
		decisions := map[int32]Decision{}
		if endAtRound0 {
			decisions[0] = Decision{End: true}
		}
		roundOneDone := make(chan struct{})
		_, failed := runWithin(t, Plan[float64]{
			Lanes:     1,
			MaxRounds: 3,
			Workers:   2,
			Rule:      &scriptRule{decisions: decisions},
			Block: func(lane, round int32, _ simsignals.Signals, _ func(int32)) *proto.RaidSimResult {
				switch round {
				case 0:
					<-roundOneDone
					time.Sleep(20 * time.Millisecond) // Round 1's error reaches the coordinator before round 0 completes.
					return scriptedBlock(lane, round)
				case 1:
					defer close(roundOneDone)
					return erroredBlock("round 1")
				}
				return scriptedBlock(lane, round)
			},
			Signals: simsignals.CreateSignals(),
		})
		if endAtRound0 && failed != nil {
			t.Fatalf("ending at round 0: failed %v, want no error", failed)
		}
		if !endAtRound0 && failed.GetMessage() != "round 1" {
			t.Fatalf("running on: failed %v, want round 1's error", failed)
		}
	}
}
