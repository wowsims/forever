package rounds

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

type Plan[B any] struct {
	Lanes     int32
	MaxRounds int32 // No lane runs block MaxRounds or later.
	Workers   int
	Rule      Rule[B]
	// Runs one block and returns its result. report hears the block's finished iterations as its sim reports them.
	Block func(lane, round int32, abort simsignals.Signals, report func(done int32)) *proto.RaidSimResult
	// Called on the goroutine that calls Run, the one that calls Take and Step.
	Progress  func(Progress)
	Projected int64 // The progress bar's total until the first decision.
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

	var completed, shownCompleted, shownTotal int64
	projected := plan.Projected
	var lastProgress time.Time
	reportProgress := func() {
		if plan.Progress == nil || time.Since(lastProgress) < 100*time.Millisecond {
			return
		}
		done := completed
		for _, block := range inFlight {
			done += int64(block.done.Load())
		}
		if done == 0 {
			return
		}
		total := max(projected, done)
		// The bar only moves forward: a projection that rises holds the total at the last fraction shown.
		if shownCompleted > 0 {
			held := float64(done) * (float64(shownTotal) / float64(shownCompleted))
			total = max(done, min(total, int64(held)))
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
			reportProgress()
			continue
		case f = <-finished:
		}
		if plan.Signals.Abort.IsTriggered() {
			return ledger.Round(), abortedResult().Error
		}
		// A block of a lane that left keeps what it reported, so Completed never falls.
		if ledger.IsLive(f.lane) {
			completed += int64(f.result.IterationsDone)
		} else {
			completed += int64(inFlight[f.blockKey].done.Load())
		}
		delete(inFlight, f.blockKey)
		decisions, failed := ledger.Add(f.lane, f.round, f.result)
		if failed != nil {
			return ledger.Round(), failed
		}
		if ledger.Ended() {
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
		reportProgress()
		// A block's sim never yields, and wasm returns to the JS event loop, which delivers an abort, only while every
		// goroutine waits. So between two blocks the coordinator sleeps before it issues the next one, while the workers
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
