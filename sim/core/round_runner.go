package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

type LanesRun[B any] struct {
	Lanes           []*proto.RaidSimRequest // Lane 0 first. Every lane runs at the same seed.
	BlockIterations int32
	MaxIterations   int32 // Per lane.
	Workers         int
	Rule            rounds.Rule[B]
	Progress        func(rounds.Progress)
	Projected       int64              // The progress bar's total until the rule's first decision.
	OnPresim        func(running bool) // Hears true before lane 0's presim runs and false once it is done; nothing when there is nothing to presim.
	Signals         simsignals.Signals
}

// Runs each lane in blocks of BlockIterations, block k at seed RandomSeed + k·BlockIterations, and lets the rule decide
// after every round, and returns the rounds the rule stepped. A seed of 0 is drawn once for the run, and a lane with a
// seed of 0 takes the other lanes' seed.
func RunLanes[B any](run LanesRun[B]) (int32, *proto.ErrorOutcome) {
	if len(run.Lanes) == 0 {
		return 0, &proto.ErrorOutcome{Message: "A run needs at least one lane."}
	}
	if run.MaxIterations <= 0 {
		return 0, &proto.ErrorOutcome{Message: "Iterations can't be 0 or negative!"}
	}
	seed := int64(0)
	for _, lane := range run.Lanes {
		laneSeed := lane.SimOptions.RandomSeed
		if laneSeed != 0 && seed != 0 && laneSeed != seed {
			return 0, &proto.ErrorOutcome{Message: "Every lane of a run takes the same seed."}
		}
		if laneSeed != 0 {
			seed = laneSeed
		}
	}
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	bases := make([]*proto.RaidSimRequest, len(run.Lanes))
	for i, lane := range run.Lanes {
		base := googleProto.Clone(lane).(*proto.RaidSimRequest)
		// Without Precision a block, and the presim's own sim, runs as one fixed sim.
		base.SimOptions.Precision = nil
		base.SimOptions.RandomSeed = seed
		bases[i] = base
	}

	// The other lanes keep their configs and presim in every block, which gives the same sim as resolving them.
	presimRan := false
	resolved, presimFailed := resolvePresims(bases[0], run.Signals, func() {
		presimRan = true
		if run.OnPresim != nil {
			run.OnPresim(true)
		}
	})
	if presimFailed != nil {
		return 0, presimFailed
	}
	if presimRan && run.OnPresim != nil {
		run.OnPresim(false)
	}
	bases[0] = resolved

	block := func(lane, round int32, abort simsignals.Signals, _ func(done int32)) *proto.RaidSimResult {
		base := bases[lane]
		start := round * run.BlockIterations
		request := googleProto.Clone(base).(*proto.RaidSimRequest)
		request.SimOptions.Iterations = min(run.BlockIterations, run.MaxIterations-start)
		request.SimOptions.RandomSeed = seed + int64(start)
		request.SimOptions.DebugFirstIteration = lane == 0 && round == 0 && base.SimOptions.DebugFirstIteration
		return runSim(request, nil, false, abort, nil)
	}
	return rounds.Run(rounds.Plan[B]{
		Lanes:     int32(len(run.Lanes)),
		MaxRounds: int32((int64(run.MaxIterations) + int64(run.BlockIterations) - 1) / int64(run.BlockIterations)),
		Workers:   run.Workers,
		Rule:      run.Rule,
		Block:     block,
		Progress:  run.Progress,
		Projected: run.Projected,
		Signals:   run.Signals,
		InWasm:    IsRunningInWasm(),
	})
}
