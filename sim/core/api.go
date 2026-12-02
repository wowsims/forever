// Proto-based function interface for the simulator
package core

import (
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

/**
 * Returns character stats taking into account gear / buffs / consumes / etc
 */
func ComputeStats(csr *proto.ComputeStatsRequest) *proto.ComputeStatsResult {
	encounter := csr.Encounter
	if encounter == nil {
		encounter = &proto.Encounter{}
	}

	_, raidStats, encounterStats := NewEnvironment(csr.Raid, encounter, !csr.SkipRotation, csr.SkipRotation)

	return &proto.ComputeStatsResult{
		RaidStats:      raidStats,
		EncounterStats: encounterStats,
	}
}

// Builds a character from the request and returns its finalized StatDependencyManager. It
// resolves all stat dependencies but does not run the simulation.
func ComputeStatDependencies(request *proto.ComputeStatsRequest) *stats.StatDependencyManager {
	_, sdm, _ := ComputeStatsAndDeps(request)
	return sdm
}

// Combines a skip-rotation ComputeStats with ComputeStatDependencies in a single NewEnvironment
// call. It also returns which of block and parry the character's sheet shows.
func ComputeStatsAndDeps(request *proto.ComputeStatsRequest) (*proto.ComputeStatsResult, *stats.StatDependencyManager, SheetAvoidance) {
	encounter := request.Encounter
	if encounter == nil {
		encounter = &proto.Encounter{}
	}
	env, raidStats, encounterStats := NewEnvironment(request.Raid, encounter, false, true)
	result := &proto.ComputeStatsResult{
		RaidStats:      raidStats,
		EncounterStats: encounterStats,
	}
	if len(env.Raid.Parties) == 0 || len(env.Raid.Parties[0].Players) == 0 {
		return result, &stats.StatDependencyManager{}, SheetAvoidance{}
	}
	character := env.Raid.Parties[0].Players[0].GetCharacter()
	// FillPlayerStats activates build-phase auras to compute FinalStats then clears them.
	// Talent-phase dependencies are intentionally handled separately by the reforge optimizer.
	character.applyBuildPhaseAuras(CharacterBuildPhaseBase | CharacterBuildPhaseGear | CharacterBuildPhaseBuffs)
	sdm := character.StatDependencyManager
	return result, &sdm, character.sheetAvoidance()
}

/**
 * Returns stat weights and EP values, with standard deviations, for all stats.
 */
func StatWeights(request *proto.StatWeightsRequest) *proto.StatWeightsResult {
	return runStatWeights(request, nil, simsignals.CreateSignals())
}

// Runs run on its own goroutine with requestId's signals, or sends unregistered's message where the id does not register.
func runWithRequestId(requestId string, progress chan *proto.ProgressMetrics, unregistered func(*proto.ErrorOutcome) *proto.ProgressMetrics, run func(simsignals.Signals)) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- unregistered(&proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()})
		return
	}
	go func() {
		defer simsignals.UnregisterId(requestId)
		run(signals)
	}()
}

func StatWeightsAsync(request *proto.StatWeightsRequest, progress chan *proto.ProgressMetrics, requestId string) {
	runWithRequestId(requestId, progress, func(failed *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalWeightResult: &proto.StatWeightsResult{Error: failed}}
	}, func(signals simsignals.Signals) {
		// A panic outside every sim's recover, in the setup or in the rule's step, ends the run with its error.
		result := func() (result *proto.StatWeightsResult) {
			defer RecoverUnlessTest(request.GetSimOptions().GetIsTest(), func(failed *proto.ErrorOutcome) { result = &proto.StatWeightsResult{Error: failed} })
			return runStatWeights(request, progress, signals)
		}()
		progress <- &proto.ProgressMetrics{FinalWeightResult: result}
	})
}

// Get data for all requests needed for stat weights.
func StatWeightRequests(request *proto.StatWeightsRequest) *proto.StatWeightRequestsData {
	return buildStatWeightRequests(request)
}

func StatWeightCompute(request *proto.StatWeightsCalcRequest) *proto.StatWeightsResult {
	return computeStatWeights(request)
}

func StatSweepAsync(request *proto.StatSweepRequest, progress chan *proto.ProgressMetrics, requestId string) {
	runWithRequestId(requestId, progress, func(failed *proto.ErrorOutcome) *proto.ProgressMetrics {
		return &proto.ProgressMetrics{FinalSweepResult: &proto.StatSweepResult{Error: failed}}
	}, func(signals simsignals.Signals) {
		// A panic outside every sim's recover, in the setup or in the rule's step, ends the run with its error.
		result := func() (result *proto.StatSweepResult) {
			defer RecoverUnlessTest(request.GetBaseRequest().GetSimOptions().GetIsTest(), func(failed *proto.ErrorOutcome) { result = &proto.StatSweepResult{Error: failed} })
			return runStatSweep(request, progress, signals)
		}()
		progress <- &proto.ProgressMetrics{FinalSweepResult: result}
	})
}

// The lanes and rule of one stat's sweep, for a run the browser schedules.
func StatSweepRequests(request *proto.StatSweepRequest) *proto.StatSweepRequestsData {
	data, failed := buildStatSweepRequests(request)
	if failed != nil {
		return &proto.StatSweepRequestsData{Error: failed}
	}
	return data
}

/**
 * Runs multiple iterations of the sim with a full raid.
 */
func RunRaidSim(request *proto.RaidSimRequest) *proto.RaidSimResult {
	return RunSim(request, nil, simsignals.CreateSignals())
}

func raidSimUnregistered(failed *proto.ErrorOutcome) *proto.ProgressMetrics {
	return &proto.ProgressMetrics{FinalRaidResult: &proto.RaidSimResult{Error: failed}}
}

func RunRaidSimAsync(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, requestId string) {
	runWithRequestId(requestId, progress, raidSimUnregistered, func(signals simsignals.Signals) {
		RunSim(request, progress, signals)
	})
}

// The sim on LaneWorkers goroutines, one in wasm.
func RunRaidSimConcurrent(request *proto.RaidSimRequest) *proto.RaidSimResult {
	return runSim(request, nil, simsignals.CreateSignals(), LaneWorkers(request.SimOptions))
}

// The sim on LaneWorkers goroutines, one in wasm.
func RunRaidSimConcurrentAsync(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, requestId string) {
	runWithRequestId(requestId, progress, raidSimUnregistered, func(signals simsignals.Signals) {
		runSim(request, progress, signals, LaneWorkers(request.SimOptions))
	})
}

var runningInWasm = false

func SetRunningInWasm() {
	runningInWasm = true
}

func IsRunningInWasm() bool {
	return runningInWasm
}

// Whether the message carries an async run's final result, any endpoint's.
func IsFinalProgress(progress *proto.ProgressMetrics) bool {
	return progress.FinalRaidResult != nil || progress.FinalWeightResult != nil || progress.FinalBulkSimResult != nil || progress.FinalReforgeResult != nil ||
		progress.FinalSweepResult != nil
}
