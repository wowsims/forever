package rounds

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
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

func runWithin(t *testing.T, plan Plan[float64]) *proto.ErrorOutcome {
	t.Helper()
	done := make(chan *proto.ErrorOutcome, 1)
	go func() { done <- Run(plan) }()
	select {
	case failed := <-done:
		return failed
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
		return nil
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
			failed := runWithin(t, Plan[float64]{
				Lanes:     4,
				MaxRounds: 8,
				Workers:   workers,
				Rule:      rule,
				Block: func(lane, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
					now := running.Add(1)
					for seen := mostRunning.Load(); now > seen && !mostRunning.CompareAndSwap(seen, now); seen = mostRunning.Load() {
					}
					time.Sleep(delays[lane*8+round])
					running.Add(-1)
					return scriptedBlock(lane, round)
				},
				Signals: simsignals.CreateSignals(),
			})
			if rounds := len(rule.recorded()); failed != nil || rounds != 6 {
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
	failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 5,
		Workers:   3,
		Rule:      rule,
		Block: func(lane, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
			return scriptedBlock(lane, round)
		},
		Signals: simsignals.CreateSignals(),
	})
	if failed != nil || len(rule.recorded()) != 5 {
		t.Fatalf("%d steps, failed %v; want 5", len(rule.recorded()), failed)
	}
}

// A block of an lane that leaves is aborted while it runs, and its error is dropped.
func TestRunAbortsALeavingLane(t *testing.T) {
	rule := &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{1}}}}
	failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 3,
		Workers:   4,
		Rule:      rule,
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
			if lane == 1 && round > 0 {
				waitForAbort(abort)
				return abortedBlock()
			}
			return scriptedBlock(lane, round)
		},
		Signals: simsignals.CreateSignals(),
	})
	if rounds := len(rule.recorded()); failed != nil || rounds != 3 {
		t.Fatalf("%d rounds, failed %v; want 3 rounds", rounds, failed)
	}
}

// The parent's abort stops every running block and returns the aborted error.
func TestRunAbort(t *testing.T) {
	signals := simsignals.CreateSignals()
	var waiting, aborted atomic.Int32
	failed := runWithin(t, Plan[float64]{
		Lanes:     1,
		MaxRounds: 1000,
		Workers:   3,
		Rule:      &scriptRule{decisions: map[int32]Decision{}},
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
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
		Block: func(lane, round int32, abort simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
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

// A block's panic reaches the goroutine that called Run, so a test whose sim panics fails under its own name, with the
// block's stack in the message.
func TestRunPanicInABlockReachesTheCaller(t *testing.T) {
	for _, workers := range []int{1, 3} {
		recovered := make(chan any, 1)
		go func() {
			defer func() { recovered <- recover() }()
			Run(Plan[float64]{
				Lanes:     1,
				MaxRounds: 4,
				Workers:   workers,
				Rule:      &scriptRule{},
				Block: func(lane, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
					if round == 1 {
						panic("the block failed")
					}
					return scriptedBlock(lane, round)
				},
				Signals: simsignals.CreateSignals(),
			})
		}()
		select {
		case r := <-recovered:
			if message, ok := r.(string); !ok || !strings.HasPrefix(message, "the block failed") || !strings.Contains(message, "goroutine") {
				t.Fatalf("%d workers: recovered %v, want the block's panic with its stack", workers, r)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%d workers: Run did not panic", workers)
		}
	}
}

// In wasm the coordinator yields after it has handled a block and reads the run's abort before it issues the next
// one, so an abort that lands while a block is handled (here from the progress callback) starts no further block.
func TestRunInWasmChecksTheAbortBeforeTheNextBlock(t *testing.T) {
	signals := simsignals.CreateSignals()
	var started []int32
	rule := &scriptRule{decisions: map[int32]Decision{}}
	failed := runWithin(t, Plan[float64]{
		Lanes:     1,
		MaxRounds: 5,
		Workers:   1,
		Rule:      rule,
		Block: func(_, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
			started = append(started, round)
			return scriptedBlock(0, round)
		},
		Progress: func(Progress) { signals.Abort.Trigger() },
		Signals:  signals,
		InWasm:   true,
	})
	if rounds := len(rule.recorded()); failed.GetType() != proto.ErrorOutcomeType_ErrorOutcomeAborted || rounds != 1 || !slices.Equal(started, []int32{0}) {
		t.Fatalf("%d rounds, blocks %v started, failed %v; want the abort after round 0 and no other block", rounds, started, failed)
	}
}

// Lane 0's round 1 block has reported 90 iterations when lane 0 leaves after round 0; those leave Completed with it,
// the fraction shown never falls, and the last report reads the 10 + 3 × 100 iterations the run keeps.
func TestRunProgressNeverFallsWhenALaneLeaves(t *testing.T) {
	var reports []Progress
	rule := &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{0}, Projected: 1000}, 1: {Projected: 1000}}}
	failed := runWithin(t, Plan[float64]{
		Lanes:     2,
		MaxRounds: 3,
		Workers:   3,
		Rule:      rule,
		Block: func(lane, round int32, abort simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			switch {
			case lane == 0 && round == 0:
				time.Sleep(300 * time.Millisecond)
				return &proto.RaidSimResult{IterationsDone: 10}
			case lane == 0:
				report(90, Sums{}, Sums{})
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
	if rounds := len(rule.recorded()); failed != nil || rounds != 3 {
		t.Fatalf("%d rounds, failed %v; want 3 rounds", rounds, failed)
	}
	sawBlockReport, sawLeave := false, false
	for i, p := range reports {
		if p.Completed > p.Total {
			t.Errorf("report %d: %d of %d", i, p.Completed, p.Total)
		}
		if i > 0 {
			last := reports[i-1]
			if float64(p.Completed)/float64(p.Total) < float64(last.Completed)/float64(last.Total) {
				t.Errorf("report %d: %d of %d fell from %d of %d", i, p.Completed, p.Total, last.Completed, last.Total)
			}
		}
		sawBlockReport = sawBlockReport || (p.LanesDone == 0 && p.Completed == 190)
		sawLeave = sawLeave || p.LanesDone == 1
	}
	if !sawBlockReport || !sawLeave {
		t.Fatalf("reports %+v, want one counting the running block's 90 and one after lane 0 left", reports)
	}
	if end := reports[len(reports)-1]; end.Completed != 310 || end.Total != 310 {
		t.Fatalf("the last report is %d of %d, want the 310 kept", end.Completed, end.Total)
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
		failed := runWithin(t, Plan[float64]{
			Lanes:     1,
			MaxRounds: 3,
			Workers:   2,
			Rule:      &scriptRule{decisions: decisions},
			Block: func(lane, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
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

type timedProgress struct {
	Progress
	at time.Time
}

// The fraction never falls; the count steps back as a lane leaves with blocks run ahead, or with a one-lane run's
// projection that falls.
func checkProgressMovesForward(t *testing.T, name string, reports []timedProgress) {
	t.Helper()
	for i, p := range reports {
		if p.Completed > p.Total {
			t.Errorf("%s: report %d is %d of %d", name, i, p.Completed, p.Total)
		}
		if i == 0 {
			continue
		}
		last := reports[i-1]
		if float64(p.Completed)/float64(p.Total) < float64(last.Completed)/float64(last.Total) {
			t.Errorf("%s: report %d is %d of %d, after %d of %d", name, i, p.Completed, p.Total, last.Completed, last.Total)
		}
		// The report at the end comes whenever the run ends.
		if gap := p.at.Sub(last.at); i < len(reports)-1 && gap < 100*time.Millisecond {
			t.Errorf("%s: report %d came %v after the one before, want at least 100ms", name, i, gap)
		}
	}
	if end := reports[len(reports)-1]; end.Completed != end.Total {
		t.Errorf("%s: the last report is %d of %d, want the run shown done", name, end.Completed, end.Total)
	}
}

// Blocks that report part of their iterations as they run, finish in a random order and are aborted as their lane
// leaves: the bar never goes back, reports come at most every 100 ms, and the last one shows every kept iteration.
func TestRunProgressUnderShuffledPartialReports(t *testing.T) {
	for _, workers := range []int{1, 3, 8} {
		for seed := range uint64(3) {
			decisions := leavingScript()
			for round, projected := range []int64{1200, 4000, 900, 3000, 2500, 5000} {
				d := decisions[int32(round)]
				d.Projected = projected
				decisions[int32(round)] = d
			}
			rng := rand.New(rand.NewPCG(seed, uint64(workers)))
			delays := make([]time.Duration, 4*8)
			for i := range delays {
				delays[i] = time.Duration(rng.IntN(60)) * time.Millisecond
			}
			var reports []timedProgress
			name := fmt.Sprintf("%d workers, seed %d", workers, seed)
			rule := &scriptRule{decisions: decisions}
			failed := runWithin(t, Plan[float64]{
				Lanes:     4,
				MaxRounds: 8,
				Workers:   workers,
				Rule:      rule,
				Block: func(lane, round int32, abort simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
					for done := int32(10); done < 100; done += 10 {
						if abort.Abort.IsTriggered() {
							return abortedBlock()
						}
						report(done, Sums{}, Sums{})
						time.Sleep(delays[lane*8+round] / 9)
					}
					return scriptedBlock(lane, round)
				},
				Progress: func(p Progress) { reports = append(reports, timedProgress{p, time.Now()}) },
				Signals:  simsignals.CreateSignals(),
			})
			if rounds := len(rule.recorded()); failed != nil || rounds != 6 {
				t.Fatalf("%s: %d rounds, failed %v; want 6 rounds", name, rounds, failed)
			}
			if len(reports) == 0 {
				t.Fatalf("%s: no progress", name)
			}
			checkProgressMovesForward(t, name, reports)
			// The six stepped rounds keep 4, 4, 3, 3, 2 and 2 blocks; the blocks run ahead of a lane's leave never count.
			if end := reports[len(reports)-1].Completed; end != 1800 {
				t.Errorf("%s: %d iterations at the end, want the 1800 kept", name, end)
			}
		}
	}
}

// Lane 2 leaves after round 0 and lane 1 after round 2 while six workers have run every later block: a report before
// they leave counts those blocks, the fraction shown never falls, and the last report reads the 100 + 300 + 500
// iterations the run keeps.
func TestRunProgressEndsOnTheKeptCountWhenLanesLeaveWhileWorkersRunAhead(t *testing.T) {
	var reports []timedProgress
	rule := &scriptRule{decisions: map[int32]Decision{0: {Leave: []int32{2}, Projected: 1000}, 2: {Leave: []int32{1}, Projected: 900}}}
	failed := runWithin(t, Plan[float64]{
		Lanes:     3,
		MaxRounds: 5,
		Workers:   6,
		Rule:      rule,
		Block: func(lane, round int32, _ simsignals.Signals, _ func(int32, Sums, Sums)) *proto.RaidSimResult {
			if lane == 0 && round == 0 {
				time.Sleep(400 * time.Millisecond)
			}
			return scriptedBlock(lane, round)
		},
		Progress:  func(p Progress) { reports = append(reports, timedProgress{p, time.Now()}) },
		Projected: 1500,
		Signals:   simsignals.CreateSignals(),
	})
	if rounds := len(rule.recorded()); failed != nil || rounds != 5 {
		t.Fatalf("%d rounds, failed %v; want 5 rounds", rounds, failed)
	}
	checkProgressMovesForward(t, "run ahead", reports)
	if !slices.ContainsFunc(reports, func(p timedProgress) bool { return p.LanesDone == 0 && p.Completed > 900 }) {
		t.Errorf("reports %+v, want one counting the blocks run ahead before any lane left", reports)
	}
	if end := reports[len(reports)-1]; end.Completed != 900 || end.Total != 900 {
		t.Errorf("the last report is %d of %d, want the 900 kept", end.Completed, end.Total)
	}
}

// A running block's reports count before it ends: the bar moves while one long block runs.
func TestRunProgressCountsARunningBlock(t *testing.T) {
	var reports []timedProgress
	failed := runWithin(t, Plan[float64]{
		Lanes:     1,
		MaxRounds: 1,
		Workers:   1,
		Rule:      &scriptRule{decisions: map[int32]Decision{}},
		Block: func(lane, round int32, _ simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			for done := int32(1); done < 100; done++ {
				report(done, Sums{}, Sums{})
				time.Sleep(5 * time.Millisecond)
			}
			return scriptedBlock(lane, round)
		},
		Progress:  func(p Progress) { reports = append(reports, timedProgress{p, time.Now()}) },
		Projected: 100,
		Signals:   simsignals.CreateSignals(),
	})
	if failed != nil {
		t.Fatalf("failed %v", failed)
	}
	if len(reports) < 3 || reports[0].Completed >= 100 {
		t.Fatalf("reports %+v, want some while the block runs and one at its end", reports)
	}
	checkProgressMovesForward(t, "one block", reports)
}

type steppedRule struct {
	*scriptRule
	stepped bool
}

func (r *steppedRule) Step(round int32, live []int32, blocks []float64) Decision {
	r.stepped = true
	return r.scriptRule.Step(round, live, blocks)
}

// With the cap as the total until the first decision, what 16 running blocks report before it holds no fraction: the
// first report after it shows the run against the rule's projection.
func TestRunProgressHoldsNothingFromBeforeTheFirstDecision(t *testing.T) {
	rule := &steppedRule{scriptRule: &scriptRule{decisions: map[int32]Decision{0: {Projected: 3900}, 1: {Projected: 3900}, 2: {End: true}}}}
	reportedBefore, released := make(chan struct{}), make(chan struct{})
	var sawBefore bool
	var first *Progress
	await := func(signal chan struct{}) {
		select {
		case <-signal:
		case <-time.After(5 * time.Second):
			t.Error("no report came")
		}
	}
	failed := runWithin(t, Plan[float64]{
		Lanes:     1,
		MaxRounds: 100,
		Workers:   16,
		Rule:      rule,
		Block: func(lane, round int32, _ simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			switch {
			case round == 0:
				await(reportedBefore)
			case round < 16:
				report(90, Sums{}, Sums{})
				await(released)
			default:
				await(released)
			}
			return scriptedBlock(lane, round)
		},
		Progress: func(p Progress) {
			switch {
			case !rule.stepped && !sawBefore && p.Completed == 15*90:
				sawBefore = true
				close(reportedBefore)
			case rule.stepped && first == nil:
				first = &p
				close(released)
			}
		},
		Projected: 100 * 100,
		Signals:   simsignals.CreateSignals(),
	})
	if failed != nil {
		t.Fatalf("failed %v", failed)
	}
	if first == nil || first.Completed != 100+15*90 || first.Total != 3900 {
		t.Fatalf("first report after the decision %+v, want %d of 3900", first, 100+15*90)
	}
}

// A report carries the raid's DPS and HPS sums over the counted blocks whose round is not stepped: a running block's as
// it last reported them and a finished block's from its result. A stepped round's block leaves them.
func TestRunProgressSumsTheBlocksAheadOfTheSteppedRounds(t *testing.T) {
	rule := &steppedRule{scriptRule: &scriptRule{decisions: map[int32]Decision{0: {Projected: 100 * 100}, 1: {End: true}}}}
	sawRunning, sawFinished, sawStepped := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var running, finished, stepped *Progress
	await := func(signal chan struct{}) {
		select {
		case <-signal:
		case <-time.After(5 * time.Second): // The checks on the reports name what never came.
		}
	}
	// A metric at one value in every iteration.
	flat := func(n int32, value float64) Sums {
		return Sums{N: n, Sum: float64(n) * value, SumSq: float64(n) * value * value}
	}
	averaging := func(dps, hps float64) *proto.RaidSimResult {
		metric := func(avg float64) *proto.DistributionMetrics {
			return &proto.DistributionMetrics{Avg: avg, AggregatorData: &proto.AggregatorData{N: 100, SumSq: 100 * avg * avg}}
		}
		return &proto.RaidSimResult{IterationsDone: 100, RaidMetrics: &proto.RaidMetrics{Dps: metric(dps), Hps: metric(hps)}}
	}
	failed := runWithin(t, Plan[float64]{
		Lanes:           1,
		MaxRounds:       100,
		BlockIterations: 100,
		Workers:         3,
		Rule:            rule,
		Block: func(_, round int32, _ simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			switch round {
			case 0:
				await(sawFinished)
				return averaging(5000, 5000)
			case 1:
				report(50, flat(50, 800), flat(50, 80))
				await(sawStepped)
				return averaging(800, 80)
			case 2:
				await(sawRunning)
				return averaging(1100, 20)
			}
			await(sawStepped)
			return scriptedBlock(0, round)
		},
		Progress: func(p Progress) {
			switch {
			case !rule.stepped && running == nil && p.Completed == 50:
				running = &p
				close(sawRunning)
			case !rule.stepped && finished == nil && p.Completed == 150:
				finished = &p
				close(sawFinished)
			case rule.stepped && stepped == nil:
				stepped = &p
				close(sawStepped)
			}
		},
		Projected: 100 * 100,
		Signals:   simsignals.CreateSignals(),
	})
	if failed != nil {
		t.Fatalf("failed %v", failed)
	}
	if running == nil || running.AheadDps != flat(50, 800) || running.AheadHps != flat(50, 80) {
		t.Errorf("with block 1 at 50 iterations the report is %+v, want its sums at 800 DPS and 80 HPS", running)
	}
	ahead := Sums{N: 150, Sum: 50*800 + 100*1100, SumSq: 50*800*800 + 100*1100*1100}
	if finished == nil || finished.AheadDps != ahead || finished.AheadHps.Mean() != 40 {
		t.Errorf("with block 2 finished the report is %+v, want the sums of the 150 iterations at 1000 DPS and 40 HPS", finished)
	}
	if stepped == nil || stepped.Completed != 250 || stepped.AheadDps != ahead || stepped.Forecast {
		t.Errorf("the first report after the step is %+v, want 250 iterations with blocks 1 and 2 still ahead and no forecast", stepped)
	}
}

// Until round 0 is stepped the total is what ProjectAhead makes of the sums of every block that has reported, a block
// past that total among them, and the count runs against it. Once a round is stepped the rule's projection takes over.
func TestRunProgressForecastsTheTotalFromTheBlocksUntilTheFirstStep(t *testing.T) {
	rule := &steppedRule{scriptRule: &scriptRule{decisions: map[int32]Decision{0: {Projected: 700}, 1: {Projected: 700}, 2: {End: true}}}}
	sawForecast, sawStepped := make(chan struct{}), make(chan struct{})
	var forecast, stepped *Progress
	var asked []int32
	await := func(signal chan struct{}) {
		select {
		case <-signal:
		case <-time.After(5 * time.Second): // The checks on the reports name what never came.
		}
	}
	failed := runWithin(t, Plan[float64]{
		Lanes:           1,
		MaxRounds:       100,
		BlockIterations: 100,
		Workers:         4,
		Rule:            rule,
		Block: func(_, round int32, _ simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			if round == 0 {
				await(sawForecast)
				return scriptedBlock(0, round)
			}
			if round < 4 {
				report(60, Sums{N: 60, Sum: 60}, Sums{})
			}
			await(sawStepped)
			return scriptedBlock(0, round)
		},
		Progress: func(p Progress) {
			switch {
			case !rule.stepped && forecast == nil && p.Forecast:
				forecast = &p
				close(sawForecast)
			case rule.stepped && stepped == nil:
				stepped = &p
				close(sawStepped)
			}
		},
		Projected: 100 * 100,
		// Blocks 1 to 3 start at 100, 200 and 300; a total of 300 counts the first two of them.
		ProjectAhead: func(dps, _ Sums) int64 {
			asked = append(asked, dps.N)
			if dps.N < 180 {
				return 0
			}
			return 300
		},
		Signals: simsignals.CreateSignals(),
	})
	if failed != nil {
		t.Fatalf("failed %v", failed)
	}
	if forecast == nil || forecast.Total != 300 || forecast.Projected != 300 || forecast.Completed != 120 {
		t.Fatalf("the forecast report is %+v, want the two blocks below 300 counted, 120 of 300", forecast)
	}
	if !slices.Contains(asked, 180) {
		t.Errorf("ProjectAhead heard the counts %v, want the 180 of every block that reported", asked)
	}
	if stepped == nil || stepped.Forecast || stepped.Projected != 700 {
		t.Errorf("the first report after the step is %+v, want the rule's 700 and no forecast", stepped)
	}
}

// A one-lane run counts only the blocks below the projected stop. Three workers run ahead while block 0 holds the
// first decision; once it projects the stop at 200, the count steps back to block 0 and block 1's report, the blocks
// past the stop run on uncounted, and the last report reads the 200 iterations the run keeps.
func TestRunProgressOfOneLaneEndsOnTheKeptCount(t *testing.T) {
	rule := &steppedRule{scriptRule: &scriptRule{decisions: map[int32]Decision{0: {Projected: 200}, 1: {End: true}}}}
	ahead, stopShown := make(chan struct{}), make(chan struct{})
	var closeAhead, closeStopShown sync.Once
	await := func(signal chan struct{}) {
		select {
		case <-signal:
		case <-time.After(5 * time.Second): // The checks on the reports name what never came.
		}
	}
	var reports []timedProgress
	failed := runWithin(t, Plan[float64]{
		Lanes:           1,
		MaxRounds:       100,
		BlockIterations: 100,
		Workers:         4,
		Rule:            rule,
		Block: func(lane, round int32, abort simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
			switch {
			case round == 0:
				await(ahead)
			case round < 4:
				report(90, Sums{}, Sums{})
				await(stopShown)
			default:
				report(100, Sums{}, Sums{})
				waitForAbort(abort)
				return abortedBlock()
			}
			return scriptedBlock(lane, round)
		},
		Progress: func(p Progress) {
			reports = append(reports, timedProgress{p, time.Now()})
			if !rule.stepped && p.Completed == 3*90 {
				closeAhead.Do(func() { close(ahead) })
			}
			if rule.stepped && p.Total == 200 {
				closeStopShown.Do(func() { close(stopShown) })
			}
		},
		Projected: 100 * 100,
		Signals:   simsignals.CreateSignals(),
	})
	if failed != nil {
		t.Fatalf("failed %v", failed)
	}
	checkProgressMovesForward(t, "ahead of the stop", reports)
	steppedBack := slices.ContainsFunc(reports, func(p timedProgress) bool { return p.Completed == 100+90 && p.Total == 200 })
	if end := reports[len(reports)-1]; !steppedBack || end.Completed != 200 || end.Total != 200 {
		t.Fatalf("reports %+v, want 190 of 200 after the decision and 200 of 200 at the end", reports)
	}
}

// A projection that rises while no iteration comes in holds the total it showed, to the iteration: a total
// recomputed from the fraction as a float lands one under for these counts.
func TestRunProgressHoldsTheTotalExactly(t *testing.T) {
	for _, tc := range []struct{ shown, total int64 }{{900, 3700}, {1700, 3700}, {6100, 12500}, {10300, 12500}} {
		half := int32(tc.shown / 2)
		var reports []timedProgress
		// Round 1 ends once the fraction is shown, and round 2 once it is shown again after the projection rose.
		shownOnce, shownTwice := make(chan struct{}), make(chan struct{})
		atShown := 0
		await := func(shown chan struct{}) {
			select {
			case <-shown:
			case <-time.After(5 * time.Second):
				t.Errorf("%d of %d: no report of %d", tc.shown, tc.total, tc.shown)
			}
		}
		failed := runWithin(t, Plan[float64]{
			Lanes:     1,
			MaxRounds: 3,
			Workers:   1,
			Rule:      &scriptRule{decisions: map[int32]Decision{0: {Projected: tc.total}, 1: {Projected: 4 * tc.total}}},
			Block: func(_, round int32, _ simsignals.Signals, report func(int32, Sums, Sums)) *proto.RaidSimResult {
				switch round {
				case 1:
					report(half, Sums{}, Sums{}) // All of round 1 is reported before it ends, so its end adds nothing.
					await(shownOnce)
				case 2:
					await(shownTwice)
					return &proto.RaidSimResult{IterationsDone: 100}
				}
				return &proto.RaidSimResult{IterationsDone: half}
			},
			Progress: func(p Progress) {
				reports = append(reports, timedProgress{p, time.Now()})
				if p.Completed == tc.shown {
					atShown++
					switch atShown {
					case 1:
						close(shownOnce)
					case 2:
						close(shownTwice)
					}
				}
			},
			Projected: tc.total,
			Signals:   simsignals.CreateSignals(),
		})
		if failed != nil {
			t.Fatalf("%d of %d: failed %v", tc.shown, tc.total, failed)
		}
		held := 0
		var lastHeld Progress
		for _, p := range reports {
			if p.Completed == tc.shown && p.Total != tc.total {
				t.Errorf("%d of %d: reported %d of %d", tc.shown, tc.total, p.Completed, p.Total)
			}
			if p.Completed == tc.shown {
				held++
				lastHeld = p.Progress
			}
		}
		if held < 2 {
			t.Errorf("%d of %d: reports %+v, want the fraction shown before and after the projection rose", tc.shown, tc.total, reports)
		}
		if lastHeld.Projected != 4*tc.total {
			t.Errorf("%d of %d: the held report projects %d, want the risen %d", tc.shown, tc.total, lastHeld.Projected, 4*tc.total)
		}
		checkProgressMovesForward(t, fmt.Sprintf("%d of %d", tc.shown, tc.total), reports)
	}
}
