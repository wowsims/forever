package rounds

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

type Plan[B any] struct {
	Lanes           int32
	MaxRounds       int32 // No lane runs block MaxRounds or later.
	BlockIterations int32 // Block k starts at iteration k·BlockIterations.
	Workers         int
	Rule            Rule[B]
	// Runs one block and returns its result. report hears the block's finished iterations as its sim reports them.
	Block func(lane, round int32, abort simsignals.Signals, report func(done int32)) *proto.RaidSimResult
	// Called on the goroutine that calls Run, the one that calls Take and Step.
	Progress  func(Progress)
	Projected int64 // The progress bar's total until the first decision: exact or an upper bound, as a fraction shown against a lower total is held. A one-lane run counts only the blocks that start below it; 0 counts every block.
	Signals   simsignals.Signals
	InWasm    bool
}

type Progress struct {
	Completed, Total int64 // Iterations, every lane together.
	LanesDone, Lanes int32 // LanesDone have left the run.
}

type blockKey struct{ lane, round int32 }

type runningBlock struct {
	abort simsignals.Signals
	done  atomic.Int32
}

type blockJob struct {
	blockKey
	*runningBlock
}

type finishedBlock struct {
	blockKey
	result *proto.RaidSimResult
}

func abortedResult() *proto.RaidSimResult {
	return &proto.RaidSimResult{Error: &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted}}
}

// Runs blocks round first, at most Workers at a time, and takes blocks of the next round for the lanes live now while
// a round is still running. A block of a lane that leaves is aborted, and Run aborts every block still running when it
// returns or panics.
func Run[B any](plan Plan[B]) (rounds int32, failed *proto.ErrorOutcome) {
	workers := max(1, plan.Workers)
	ledger := NewLedger(plan.Lanes, plan.Rule)
	jobs := make(chan blockJob, workers)
	// At most workers blocks are in flight, so no worker waits to hand in a block after Run returns.
	finished := make(chan finishedBlock, workers)
	defer close(jobs)
	for range workers {
		go func() {
			for job := range jobs {
				// A job aborted while it waited in the queue is handed back unrun; the coordinator counts one result
				// per job.
				result := abortedResult()
				if !job.abort.Abort.IsTriggered() {
					result = plan.Block(job.lane, job.round, job.abort, job.done.Store)
				}
				finished <- finishedBlock{job.blockKey, result}
			}
		}()
	}

	inFlight := map[blockKey]*runningBlock{}
	defer func() {
		for _, block := range inFlight {
			block.abort.Abort.Trigger()
		}
	}()

	issueRound, lastIssued := int32(0), int32(-1)
	nextBlock := func() (blockKey, bool) {
		for issueRound < plan.MaxRounds {
			live := ledger.Live()
			if i, _ := slices.BinarySearch(live, lastIssued+1); i < len(live) {
				lastIssued = live[i]
				return blockKey{live[i], issueRound}, true
			}
			issueRound, lastIssued = issueRound+1, -1
		}
		return blockKey{}, false
	}

	// The blocks' sims watch only their own signals, so the parent's abort is polled.
	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()

	var ranByRound []int64 // The iterations of the finished blocks by round, every lane together.
	var shownCompleted, shownTotal int64
	projected := plan.Projected
	var lastProgress time.Time
	// A run of many lanes counts every block, finished, failed, aborted or running as far as it reported, and raises
	// the total to its count. A one-lane run counts the blocks of the rounds it stepped and, until it ends, those that
	// start below the projection (every block while there is none), so its last report reads its result's count and a
	// projection that falls takes the count back with it.
	counts := func(round int32, end bool) bool {
		return plan.Lanes > 1 || round < ledger.Round() || (!end && (projected <= 0 || int64(round)*int64(plan.BlockIterations) < projected))
	}
	// At most one report every 100 ms, and one at the end that shows the run done. Completed never reads above Total.
	reportProgress := func(end bool) {
		if plan.Progress == nil || (!end && time.Since(lastProgress) < 100*time.Millisecond) {
			return
		}
		var done int64
		for round, iterations := range ranByRound {
			if counts(int32(round), end) {
				done += iterations
			}
		}
		for key, block := range inFlight {
			if counts(key.round, end) {
				done += int64(block.done.Load())
			}
		}
		if done == 0 {
			return
		}
		total := projected
		if end || total <= 0 || (plan.Lanes > 1 && done > total) {
			total = done
		}
		done = min(done, total)
		// The bar only moves forward: where the fraction would fall, the total is held at the last fraction shown. The
		// products come before the division, so a fraction held with no new iterations keeps its total exactly.
		if shownCompleted > 0 && float64(done)*float64(shownTotal) < float64(total)*float64(shownCompleted) {
			total = max(done, int64(float64(done)*float64(shownTotal)/float64(shownCompleted)))
		}
		shownCompleted, shownTotal = done, total
		plan.Progress(Progress{Completed: done, Total: total, LanesDone: plan.Lanes - int32(len(ledger.Live())), Lanes: plan.Lanes})
		lastProgress = time.Now()
	}

	for {
		for len(inFlight) < workers {
			key, ok := nextBlock()
			if !ok {
				break
			}
			block := &runningBlock{abort: simsignals.CreateSignals()}
			inFlight[key] = block
			jobs <- blockJob{key, block}
		}
		if len(inFlight) == 0 {
			reportProgress(true)
			return ledger.Round(), nil
		}

		var f finishedBlock
		select {
		case <-poll.C:
			if plan.Signals.Abort.IsTriggered() {
				return ledger.Round(), abortedResult().Error
			}
			// Parks the coordinator so that, with no block running, wasm returns to the JS event loop.
			if plan.InWasm {
				time.Sleep(time.Millisecond)
			}
			reportProgress(false)
			continue
		case f = <-finished:
		}
		if plan.Signals.Abort.IsTriggered() {
			return ledger.Round(), abortedResult().Error
		}
		// An aborted or failed block keeps what it reported.
		if grow := int(f.round) + 1 - len(ranByRound); grow > 0 {
			ranByRound = append(ranByRound, make([]int64, grow)...)
		}
		ranByRound[f.round] += int64(max(f.result.IterationsDone, inFlight[f.blockKey].done.Load()))
		delete(inFlight, f.blockKey)
		decisions, failed := ledger.Add(f.lane, f.round, f.result)
		if failed != nil {
			return ledger.Round(), failed
		}
		if ledger.Ended() {
			reportProgress(true)
			return ledger.Round(), nil
		}
		for _, decision := range decisions {
			projected = decision.Projected
			if len(decision.Leave) > 0 {
				for key, block := range inFlight {
					if !ledger.IsLive(key.lane) {
						block.abort.Abort.Trigger()
					}
				}
			}
		}
		reportProgress(false)
		// A block's sim yields only at its progress reports, 100 ms apart, and wasm returns to the JS event loop, which
		// delivers an abort, only while every goroutine waits. So between two blocks the coordinator sleeps before it issues the next one, while the workers
		// wait for a job, and reads the abort after. It sleeps twice: the first timer is set against the event loop's
		// clock from before the block, so it is already due and fires before the loop reads its messages; the second
		// is set against a fresh clock, and the messages that came in during the block are read before it fires.
		if plan.InWasm {
			time.Sleep(time.Millisecond)
			time.Sleep(time.Millisecond)
			if plan.Signals.Abort.IsTriggered() {
				return ledger.Round(), abortedResult().Error
			}
		}
	}
}
