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

func StatWeightsAsync(request *proto.StatWeightsRequest, progress chan *proto.ProgressMetrics, requestId string) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{
			FinalWeightResult: &proto.StatWeightsResult{
				Error: &proto.ErrorOutcome{
					Message: "Couldn't register for signal API: " + err.Error(),
				},
			},
		}
		return
	}
	go func() {
		defer simsignals.UnregisterId(requestId)
		// A panic outside every sim's recover, in the setup or in the rule's step, ends the run with its error.
		result := func() (result *proto.StatWeightsResult) {
			if !request.GetSimOptions().GetIsTest() {
				defer func() {
					if err := recover(); err != nil {
						result = &proto.StatWeightsResult{Error: RecoveredError(err)}
					}
				}()
			}
			return runStatWeights(request, progress, signals)
		}()
		progress <- &proto.ProgressMetrics{
			FinalWeightResult: result,
		}
	}()
}

// Get data for all requests needed for stat weights.
func StatWeightRequests(request *proto.StatWeightsRequest) *proto.StatWeightRequestsData {
	return buildStatWeightRequests(request)
}

func StatWeightCompute(request *proto.StatWeightsCalcRequest) *proto.StatWeightsResult {
	return computeStatWeights(request)
}

func StatSweepAsync(request *proto.StatSweepRequest, progress chan *proto.ProgressMetrics, requestId string) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{FinalSweepResult: &proto.StatSweepResult{
			Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()},
		}}
		return
	}
	go func() {
		defer simsignals.UnregisterId(requestId)
		// A panic outside every sim's recover, in the setup or in the rule's step, ends the run with its error.
		result := func() (result *proto.StatSweepResult) {
			if !request.GetBaseRequest().GetSimOptions().GetIsTest() {
				defer func() {
					if err := recover(); err != nil {
						result = &proto.StatSweepResult{Error: RecoveredError(err)}
					}
				}()
			}
			return runStatSweep(request, progress, signals)
		}()
		progress <- &proto.ProgressMetrics{FinalSweepResult: result}
	}()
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

func RunRaidSimAsync(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, requestId string) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{
			FinalRaidResult: &proto.RaidSimResult{
				Error: &proto.ErrorOutcome{
					Message: "Couldn't register for signal API: " + err.Error(),
				},
			},
		}
		return
	}
	go func() {
		defer simsignals.UnregisterId(requestId)
		RunSim(request, progress, signals)
	}()
}

// The sim on LaneWorkers goroutines, one in wasm.
func RunRaidSimConcurrent(request *proto.RaidSimRequest) *proto.RaidSimResult {
	return runSim(request, nil, simsignals.CreateSignals(), LaneWorkers(request.SimOptions))
}

// The sim on LaneWorkers goroutines, one in wasm.
func RunRaidSimConcurrentWithSignals(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.RaidSimResult {
	return runSim(request, progress, signals, LaneWorkers(request.SimOptions))
}

// The sim on LaneWorkers goroutines, one in wasm.
func RunRaidSimConcurrentAsync(request *proto.RaidSimRequest, progress chan *proto.ProgressMetrics, requestId string) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{
			FinalRaidResult: &proto.RaidSimResult{
				Error: &proto.ErrorOutcome{
					Message: "Couldn't register for signal API: " + err.Error(),
				},
			},
		}
		return
	}
	go func() {
		defer simsignals.UnregisterId(requestId)
		runSim(request, progress, signals, LaneWorkers(request.SimOptions))
	}()
}

var runningInWasm = false

func SetRunningInWasm() {
	runningInWasm = true
}

func IsRunningInWasm() bool {
	return runningInWasm
}
