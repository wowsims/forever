package core

import (
	"runtime/debug"
	"sync"
	"time"

	"github.com/wowsims/forever/sim/core/precision"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// A Target ± run: chunks of precision.ChunkIterations at seeds RandomSeed + k·C, spread over workers, combined
// up to the first prefix length precision.Check stops at. The prefix is checked one length at a time, in order,
// whichever chunks finish first, so every worker count and the browser's runner stop at the same chunk.
func runSimChunked(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals, workers int) (result *proto.RaidSimResult) {
	const C = precision.ChunkIterations

	var mu sync.Mutex
	next, stopped := 0, false
	inFlight := map[int]simsignals.Signals{}
	quit := make(chan struct{})
	// Aborts every chunk still running and issues no more; chunk signals are only triggered here, under mu.
	stop := func() {
		mu.Lock()
		defer mu.Unlock()
		stopped = true
		for _, s := range inFlight {
			s.Abort.Trigger()
		}
	}

	final := &proto.ProgressMetrics{}
	defer func() {
		if !request.SimOptions.IsTest {
			if err := recover(); err != nil {
				errStr := ""
				switch errt := err.(type) {
				case string:
					errStr = errt
				case error:
					errStr = errt.Error()
				}
				errStr += "\nStack Trace:\n" + string(debug.Stack())
				result = &proto.RaidSimResult{Error: &proto.ErrorOutcome{Message: errStr}}
				final = &proto.ProgressMetrics{}
			}
		}
		stop()
		close(quit)
		if progress != nil {
			final.FinalRaidResult = result
			progress <- final
			close(progress)
		}
	}()

	base := googleProto.Clone(request).(*proto.RaidSimRequest)
	base.SimOptions.Precision = nil
	if base.SimOptions.RandomSeed == 0 {
		base.SimOptions.RandomSeed = time.Now().UnixNano()
	}
	maxIterations := int(base.SimOptions.Iterations)
	if maxIterations <= 0 {
		return &proto.RaidSimResult{Error: &proto.ErrorOutcome{Message: "Iterations can't be 0 or negative!"}}
	}
	startTotal := int32(min(precision.FloorIterations, maxIterations))
	presimRan := false
	base, presimFailed := resolvePresims(base, signals, func() {
		presimRan = true
		if progress != nil {
			progress <- &proto.ProgressMetrics{TotalIterations: startTotal, PresimRunning: true}
		}
	})
	if presimFailed != nil {
		return presimFailed
	}
	if presimRan && progress != nil {
		progress <- &proto.ProgressMetrics{TotalIterations: startTotal, PresimRunning: false}
	}

	numChunks := (maxIterations + C - 1) / C
	take := func() (int, simsignals.Signals, bool) {
		mu.Lock()
		defer mu.Unlock()
		if stopped || next >= numChunks {
			return 0, simsignals.Signals{}, false
		}
		k := next
		next++
		inFlight[k] = simsignals.CreateSignals()
		return k, inFlight[k], true
	}

	type chunkResult struct {
		k      int
		result *proto.RaidSimResult
	}
	finished := make(chan chunkResult, workers)
	for range workers {
		go func() {
			for {
				k, chunkSignals, ok := take()
				if !ok {
					return
				}
				chunk := googleProto.Clone(base).(*proto.RaidSimRequest)
				chunk.SimOptions.Iterations = int32(min(C, maxIterations-k*C))
				chunk.SimOptions.RandomSeed = base.SimOptions.RandomSeed + int64(k*C)
				chunk.SimOptions.DebugFirstIteration = k == 0 && base.SimOptions.DebugFirstIteration
				r := runSim(chunk, nil, false, chunkSignals, nil)

				mu.Lock()
				delete(inFlight, k)
				mu.Unlock()
				select {
				case finished <- chunkResult{k, r}:
				case <-quit:
					return
				}
				// A chunk's sim never yields, and wasm returns to the JS event loop, which delivers an abort, only while every
				// goroutine waits and no timer is due. The sleep has to outlast the coordinator's turn with the chunk: a
				// microsecond is past due before the scheduler idles unless the clock is coarse.
				if IsRunningInWasm() {
					time.Sleep(time.Millisecond)
				}
			}
		}()
	}

	aborted := func() *proto.RaidSimResult {
		return &proto.RaidSimResult{Error: &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted}}
	}
	metric := func(r *proto.RaidSimResult) *proto.DistributionMetrics {
		player := r.RaidMetrics.Parties[0].Players[0]
		switch request.SimOptions.Precision.Metric {
		case proto.PrecisionMetric_PrecisionMetricHps:
			return player.Hps
		case proto.PrecisionMetric_PrecisionMetricTps:
			return player.Threat
		default:
			return player.Dps
		}
	}

	// The sims of the chunks only watch their own signals, so the parent's abort is polled.
	abortPoll := time.NewTicker(50 * time.Millisecond)
	defer abortPoll.Stop()

	waiting := map[int]*proto.RaidSimResult{}
	var prefix []*proto.RaidSimResult
	var prefixChunks []precision.Chunk
	doneChunks, prefixIterations := 0, 0
	prefixDps, prefixHps := 0.0, 0.0
	var decision precision.Decision
	var lastProgress time.Time
	shownCompleted, shownTotal := 0, 0
	for {
		var f chunkResult
		select {
		case <-abortPoll.C:
			if signals.Abort.IsTriggered() {
				return aborted()
			}
			if IsRunningInWasm() {
				time.Sleep(time.Millisecond)
			}
			continue
		case f = <-finished:
		}
		if signals.Abort.IsTriggered() {
			return aborted()
		}
		doneChunks++
		waiting[f.k] = f.result

		for waiting[len(prefix)] != nil {
			r := waiting[len(prefix)]
			delete(waiting, len(prefix))
			// A chunk's error counts only once the chunk joins the prefix, so a chunk past the stop never fails the run.
			if r.Error != nil {
				return r
			}
			prefix = append(prefix, r)
			prefixChunks = append(prefixChunks, precision.ChunkOf(metric(r)))
			n := float64(r.IterationsDone)
			prefixDps = (prefixDps*float64(prefixIterations) + r.RaidMetrics.Dps.Avg*n) / (float64(prefixIterations) + n)
			prefixHps = (prefixHps*float64(prefixIterations) + r.RaidMetrics.Hps.Avg*n) / (float64(prefixIterations) + n)
			prefixIterations += int(r.IterationsDone)

			decision = precision.Check(precision.Input{
				TargetPct:     request.SimOptions.Precision.TargetErrorPct,
				MaxIterations: maxIterations,
				Prefix:        prefixChunks,
			})
			if decision.Stop {
				stop()
				result = CombineConcurrentSimResults(prefix, base.SimOptions.Debug)
				result.ErrorPct = decision.ErrorPct
				final = &proto.ProgressMetrics{
					TotalIterations:     result.IterationsDone,
					CompletedIterations: result.IterationsDone,
					Dps:                 prefixDps,
					Hps:                 prefixHps,
				}
				return result
			}
		}

		if progress != nil && len(prefix) > 0 && time.Since(lastProgress) > 100*time.Millisecond {
			total := min(decision.ProjectedIterations, maxIterations)
			completed := min(doneChunks*C, total)
			// The bar only moves forward: a projection that rises holds the total at the last fraction shown.
			if shownCompleted > 0 {
				total = min(total, completed*shownTotal/shownCompleted)
			}
			shownCompleted, shownTotal = completed, total
			progress <- &proto.ProgressMetrics{
				TotalIterations:     int32(total),
				CompletedIterations: int32(completed),
				Dps:                 prefixDps,
				Hps:                 prefixHps,
			}
			lastProgress = time.Now()
		}
	}
}
