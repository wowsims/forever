package core

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// A presim is a full simulation run with multiple iterations, as a preparation
// step for testing out settings before starting the recorded iterations.
type Presimmer interface {
	GetPresimOptions(*proto.Player) *PresimOptions
}

// Controls the presim behavior for 1 Agent.
type PresimOptions struct {
	// Called once before each presim round.
	//
	// Modify the player parameter to use whatever player options are desired
	// for the presim.
	SetPresimPlayerOptions func(player *proto.Player)

	// Called once after each presim round to provide the results.
	//
	// Should return true if this Agent is done running presims, and false otherwise.
	OnPresimResult func(presimResult *proto.UnitMetrics, iterations int32, duration time.Duration) bool

	// Called once OnPresimResult reported this Agent done, when the presims are
	// resolved once for a whole run.
	//
	// Writes the presim's outcome into the player config, so a later sim of that
	// config needs no presim. Nil when the Agent has nothing to write.
	ApplyToConfig func(player *proto.Player)
}

// Runs the request's presims once, for the wasm worker call. The result's request is a clone with each presimmer's
// outcome written into its player config, so sims of the clone run no presim; a request with nothing to presim comes
// back unchanged, and no sim runs. An outcome is applied only when it leaves its config presim-free (a written Hps
// above 0); otherwise that player keeps its original config and presims again in every sim of the clone. A failed
// presim, or a panic, comes back as the result's error, as a sim's does.
func ResolvePresimsProto(request *proto.RaidSimRequest) (result *proto.PresimResolveResult) {
	defer func() {
		if err := recover(); err != nil {
			result = &proto.PresimResolveResult{Error: &proto.ErrorOutcome{
				Message: fmt.Sprint(err) + "\nStack Trace:\n" + string(debug.Stack()),
			}}
		}
	}()
	resolved, failed := resolvePresims(request, simsignals.CreateSignals(), nil)
	if failed != nil {
		return &proto.PresimResolveResult{Error: failed.Error}
	}
	return &proto.PresimResolveResult{Request: resolved}
}

func resolvePresims(request *proto.RaidSimRequest, signals simsignals.Signals, onStart func()) (*proto.RaidSimRequest, *proto.RaidSimResult) {
	type resolvedPlayer struct {
		partyIdx, playerIdx int
		apply               func(player *proto.Player)
	}
	var done []resolvedPlayer

	sim := NewSim(request, signals)
	result := sim.runPresimsWith(request, onStart, func(partyIdx, playerIdx int, options *PresimOptions) {
		if options.ApplyToConfig != nil {
			done = append(done, resolvedPlayer{partyIdx, playerIdx, options.ApplyToConfig})
		}
	})
	if result != nil && result.Error != nil {
		return request, result
	}
	if len(done) == 0 {
		return request, nil
	}

	resolved := googleProto.Clone(request).(*proto.RaidSimRequest)
	for _, d := range done {
		d.apply(resolved.Raid.Parties[d.partyIdx].Players[d.playerIdx])
	}
	return resolved, nil
}

func (sim *Simulation) runPresims(request *proto.RaidSimRequest) *proto.RaidSimResult {
	return sim.runPresimsWith(request, nil, nil)
}

// onStart is called once before the first round when there is anything to presim, and onDone with each Agent's party
// and player index and options once that Agent is done.
func (sim *Simulation) runPresimsWith(request *proto.RaidSimRequest, onStart func(), onDone func(partyIdx, playerIdx int, options *PresimOptions)) *proto.RaidSimResult {
	const numPresimIterations = 100

	// Run presims if requested.
	raidPresimOptions := make([]*PresimOptions, 25)
	remainingAgents := 0
	for _, party := range sim.Raid.Parties {
		for _, player := range party.Players {
			presimmer, ok := player.(Presimmer)
			if !ok {
				continue
			}

			partyConfig := request.Raid.Parties[player.GetCharacter().Party.Index]
			if player.GetCharacter().PartyIndex >= len(partyConfig.Players) {
				// This happens for target dummies.
				continue
			}
			playerConfig := partyConfig.Players[player.GetCharacter().PartyIndex]

			presimOptions := presimmer.GetPresimOptions(playerConfig)
			if presimOptions == nil {
				continue
			}

			raidPresimOptions[player.GetCharacter().Index] = presimOptions
			remainingAgents++
		}
	}

	// Nothing to presim: skip before cloning the request, which is otherwise paid
	// by every sim for no reason.
	if remainingAgents == 0 {
		return nil
	}
	if onStart != nil {
		onStart()
	}

	// Base presim request.
	// Define this outside the loop so that, as Agents iteratively update their
	// settings, we keep the most recent settings even after that Agent is
	// done with presims.
	presimRequest := googleProto.Clone(request).(*proto.RaidSimRequest)
	presimRequest.SimOptions.RandomSeed = 1
	presimRequest.SimOptions.Debug = false
	presimRequest.SimOptions.DebugFirstIteration = false
	presimRequest.SimOptions.Iterations = numPresimIterations
	presimRequest.SimOptions.Precision = nil
	duration := DurationFromSeconds(presimRequest.Encounter.Duration)

	var lastResult *proto.RaidSimResult

	for remainingAgents > 0 {
		// ** Run a presim round. **

		// Let each Agent modify their own settings.
		for partyIdx, party := range sim.Raid.Parties {
			partyConfig := presimRequest.Raid.Parties[partyIdx]
			for _, player := range party.Players {
				playerConfig := partyConfig.Players[player.GetCharacter().PartyIndex]

				presimOptions := raidPresimOptions[player.GetCharacter().Index]
				if presimOptions == nil {
					continue
				}

				presimOptions.SetPresimPlayerOptions(playerConfig)
			}
		}

		// Run the presim.
		presimResult := runSim(presimRequest, nil, true, sim.Signals, nil)
		lastResult = presimResult

		if presimResult.Error != nil {
			break
		}

		// Provide each Agent with their own results.
		for partyIdx, party := range sim.Raid.Parties {
			partyMetrics := presimResult.RaidMetrics.Parties[partyIdx]
			for _, player := range party.Players {
				playerMetrics := partyMetrics.Players[player.GetCharacter().PartyIndex]
				presimOptions := raidPresimOptions[player.GetCharacter().Index]
				if presimOptions != nil {
					done := presimOptions.OnPresimResult(playerMetrics, numPresimIterations, duration)
					if done {
						if onDone != nil {
							onDone(partyIdx, player.GetCharacter().PartyIndex, presimOptions)
						}
						raidPresimOptions[player.GetCharacter().Index] = nil
						remainingAgents--
					}
				}
			}
		}
	}
	return lastResult
}
