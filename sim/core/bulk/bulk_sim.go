package bulk

import (
	"log"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
)

const (
	BulkSimDefaultTopResults          = 5
	BulkSimCullingCoefficient         = 1.35
	BulkSimCombinationLogMin  float64 = 10
)

type BulkSimCandidate struct {
	Index int32
	Gear  *proto.EquipmentSpec
}

func BulkSimAsync(request *proto.BulkSimRequest, progress chan *proto.ProgressMetrics, requestId string) {
	signals, err := simsignals.RegisterWithId(requestId)
	if err != nil {
		progress <- &proto.ProgressMetrics{
			BulkStage: proto.BulkSimStage_BulkSimStageError,
			FinalBulkSimResult: &proto.BulkSimResult{
				Error: &proto.ErrorOutcome{Message: "Couldn't register for signal API: " + err.Error()},
			},
		}
		close(progress)
		return
	}

	go func() {
		defer simsignals.UnregisterId(requestId)
		defer close(progress)

		// A panic outside every sim's recover, in the setup or in the race's step, ends the run with its error.
		result := func() (result *proto.BulkSimResult) {
			if !request.GetBaseRequest().GetSimOptions().GetIsTest() {
				defer func() {
					if err := recover(); err != nil {
						result = &proto.BulkSimResult{Error: core.RecoveredError(err)}
					}
				}()
			}
			return runBulkSim(request, progress, signals)
		}()
		if result != nil && result.Error != nil && result.Error.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted {
			log.Printf("[Bulk Sim] Cancelled")
		}
		progress <- &proto.ProgressMetrics{
			BulkStage:          proto.BulkSimStage_BulkSimStageComplete,
			FinalBulkSimResult: result,
		}
	}()
}

func runBulkSim(request *proto.BulkSimRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.BulkSimResult {
	startedAt := time.Now()
	if err := validateBulkSimRequest(request); err != "" {
		return &proto.BulkSimResult{Error: &proto.ErrorOutcome{Message: err}}
	}

	candidates := bulkSimCandidates(request)
	workers := core.LaneWorkers(request.BaseRequest.SimOptions)
	result := runBulkRace(request, candidates, bulkSimShownResults(request, len(candidates)), workers, progress, signals)
	if result.Timings != nil {
		result.Timings.TotalSeconds = time.Since(startedAt).Seconds()
	}
	return result
}

// The request's candidates with gear, in request order: lane i is the i-th.
func bulkSimCandidates(request *proto.BulkSimRequest) []BulkSimCandidate {
	candidates := make([]BulkSimCandidate, 0, len(request.Candidates))
	for _, candidate := range request.Candidates {
		if candidate == nil || candidate.Gear == nil {
			continue
		}
		candidates = append(candidates, BulkSimCandidate{Index: candidate.Index, Gear: candidate.Gear})
	}
	return candidates
}

// The rows a request shows: its top results, the default without them, every candidate with all results, and never
// more than the candidates.
func bulkSimShownResults(request *proto.BulkSimRequest, candidates int) int {
	topResults := int(request.TopResults)
	if request.AllResults {
		topResults = candidates
	} else if topResults <= 0 {
		topResults = BulkSimDefaultTopResults
	}
	return min(topResults, candidates)
}

// The race with its clock: the race part ends at the first round in the finalist stage, or at the run's end.
type timedBulkRace struct {
	*bulkRace
	raceEndedAt time.Time
}

func (timed *timedBulkRace) Step(round int32, live []int32, blocks [][]float64) rounds.Decision {
	racing := timed.stage == proto.BulkSimStage_BulkSimStageRace
	decision := timed.bulkRace.Step(round, live, blocks)
	if racing && (timed.stage != proto.BulkSimStage_BulkSimStageRace || decision.End) {
		timed.raceEndedAt = time.Now()
	}
	return decision
}

// Runs the baseline and every candidate as lanes of one run under the race's rule, on `workers` goroutines.
func runBulkRace(request *proto.BulkSimRequest, candidates []BulkSimCandidate, shown int, workers int, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.BulkSimResult {
	startedAt := time.Now()
	baselineGear := GetBulkSimBaselineGear(request)
	// A lane's imbues read its weapons, which a request without the item database knows only from its own.
	if database := request.BaseRequest.Raid.Parties[0].Players[0].Database; database != nil {
		core.AddToDatabase(database)
	}
	seed := request.BaseRequest.SimOptions.RandomSeed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	// A block builds its lane's request when it runs, so a run of many candidates holds no request per candidate.
	laneRequest := func(lane int32) *proto.RaidSimRequest {
		if lane == 0 {
			return bulkSimLaneRequest(request, baselineGear, seed)
		}
		return bulkSimLaneRequest(request, candidates[lane-1].Gear, seed)
	}

	race := &timedBulkRace{bulkRace: newBulkRace(int32(len(candidates)), shown, request.BaseRequest.SimOptions)}
	var onProgress func(rounds.Progress)
	if progress != nil {
		onProgress = func(p rounds.Progress) {
			completed, total, projected := bulkSimProgressCounts(p.Completed, p.Total, p.Projected)
			errorPct, target := race.precisionProgress()
			progress <- &proto.ProgressMetrics{
				BulkStage:           race.stage,
				CompletedSims:       p.LanesDone,
				TotalSims:           p.Lanes,
				CompletedIterations: completed,
				TotalIterations:     total,
				ProjectedIterations: projected,
				Dps:                 race.baselineAvg(),
				PrecisionError:      errorPct,
				PrecisionTarget:     target,
			}
		}
	}
	_, failed := core.RunLanes(core.LanesRun[[]float64]{
		Lanes:         int32(len(candidates) + 1),
		Lane:          laneRequest,
		MaxIterations: race.maxIterations,
		Workers:       workers,
		Rule:          race,
		Progress:      onProgress,
		Projected:     estimateBulkSimIterations(len(candidates), shown),
		Signals:       signals,
	})
	if failed != nil {
		if failed.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted {
			failed = bulkSimAbortedError()
		}
		return &proto.BulkSimResult{Error: failed}
	}
	if signals.Abort.IsTriggered() {
		return &proto.BulkSimResult{Error: bulkSimAbortedError()}
	}

	return race.result(baselineGear, candidates, seed, workers, startedAt)
}

// The run's result, timed from startedAt.
func (race *timedBulkRace) result(baselineGear *proto.EquipmentSpec, candidates []BulkSimCandidate, seed int64, workers int, startedAt time.Time) *proto.BulkSimResult {
	result := bulkRaceResult(race.bulkRace, baselineGear, candidates, seed, workers)
	endedAt := time.Now()
	raceSeconds, finalistSeconds := 0.0, endedAt.Sub(startedAt).Seconds()
	if !race.raceEndedAt.IsZero() {
		raceSeconds, finalistSeconds = race.raceEndedAt.Sub(startedAt).Seconds(), endedAt.Sub(race.raceEndedAt).Seconds()
	}
	for _, metrics := range result.StageMetrics {
		if metrics.Stage == proto.BulkSimStage_BulkSimStageRace {
			metrics.DurationSeconds = raceSeconds
		} else {
			metrics.DurationSeconds = finalistSeconds
			result.Timings.FinalistStageSeconds = finalistSeconds
		}
	}
	result.Timings.SimmingSeconds = endedAt.Sub(startedAt).Seconds()
	log.Printf("[Bulk Sim] %s", formatBulkRaceSummary(race.bulkRace, result, candidates))
	return result
}

// The baseline and the shown rows by mean, each row's metrics from its values, the paired errors over the iterations
// both rows ran, and whether a row ties with the next within the precision while their order is not clear. The stage
// metrics hold the race part, when candidates outside the shown rows ran, and the
// finalist part, when the shown rows ran alone, with the Target ± the rows met and the widest ± among them and the
// baseline; their durations are the caller's.
func bulkRaceResult(race *bulkRace, baselineGear *proto.EquipmentSpec, candidates []BulkSimCandidate, seed int64, workers int) *proto.BulkSimResult {
	result := &proto.BulkSimResult{
		Baseline: &proto.BulkGearResult{CandidateIndex: -1, Gear: baselineGear, DpsMetrics: bulkSimDistributionMetrics(race.lanes[0].blocks, seed)},
		Timings:  &proto.BulkSimTimings{},
	}
	rows := race.results()
	for i, lane := range rows {
		candidate := candidates[lane-1]
		row := &proto.BulkGearResult{
			CandidateIndex:        candidate.Index,
			Gear:                  candidate.Gear,
			DpsMetrics:            bulkSimDistributionMetrics(race.lanes[lane].blocks, seed),
			PairedErrorToBaseline: pairedError(race.paired(lane, 0)),
		}
		if i+1 < len(rows) {
			row.PairedErrorToNextResult = pairedError(race.paired(lane, rows[i+1]))
			// The pairs are the rows' adjacent pairs in this order, as the last round ranked them; none while candidates
			// outside the shown rows still ran.
			if i < len(race.pairs) {
				pair := race.pairs[i]
				row.TiedWithNextResult = pair.upper == lane && pair.lower == rows[i+1] && pair.tie && !pair.clear
			}
		}
		result.TopResults = append(result.TopResults, row)
	}

	if race.race.iterations > 0 {
		result.StageMetrics = append(result.StageMetrics, &proto.BulkSimStageMetrics{
			Stage:               proto.BulkSimStage_BulkSimStageRace,
			InputGearSets:       race.candidates,
			Survivors:           race.race.shown,
			Iterations:          race.race.iterations,
			Concurrency:         int32(workers),
			BaselineAvgDps:      race.race.baselineAvg,
			BestCandidateAvgDps: race.race.bestAvg,
		})
	}
	if race.fixed && len(rows) > 0 {
		result.StageMetrics = append(result.StageMetrics, &proto.BulkSimStageMetrics{
			Stage:               proto.BulkSimStage_BulkSimStageFinalist,
			InputGearSets:       int32(len(rows)),
			Survivors:           int32(len(rows)),
			Iterations:          race.iterations,
			Concurrency:         int32(workers),
			TargetErrorPct:      race.finish.targetPct,
			ObservedErrorPct:    race.observedErrorPct(),
			BaselineAvgDps:      race.mean(0),
			BestCandidateAvgDps: race.mean(rows[0]),
		})
	}
	return result
}

func validateBulkSimRequest(request *proto.BulkSimRequest) string {
	if request == nil {
		return "[Bulk sim] Request is empty"
	}
	if request.BaseRequest == nil {
		return "[Bulk sim] Base request is empty"
	}
	if request.BaseRequest.Raid == nil {
		return "[Bulk sim] Raid is empty"
	}
	if request.BaseRequest.SimOptions == nil {
		return "[Bulk sim] Sim options are empty"
	}
	if err := bulkSimFinishError(request.BaseRequest.SimOptions); err != "" {
		return err
	}
	player, err := getBulkSimPlayer(request.BaseRequest.Raid)
	if err != "" {
		return err
	}
	if player.GetEquipment() == nil {
		return "[Bulk sim] Baseline gear is empty"
	}
	return ""
}

func getBulkSimPlayer(raid *proto.Raid) (*proto.Player, string) {
	if raid == nil {
		return nil, "[Bulk Sim] Raid is empty"
	}
	if len(raid.Parties) == 0 || raid.Parties[0] == nil || len(raid.Parties[0].Players) == 0 {
		return nil, "[Bulk Sim] First party has no players"
	}

	player := raid.Parties[0].Players[0]
	if player == nil || player.Class == proto.Class_ClassUnknown {
		return nil, "[Bulk Sim] First player is empty"
	}

	return player, ""
}

// The raid's single bulk player's equipment, or nil.
func GetBulkSimBaselineGear(request *proto.BulkSimRequest) *proto.EquipmentSpec {
	player, _ := getBulkSimPlayer(request.GetBaseRequest().GetRaid())
	if player == nil {
		return nil
	}
	return player.GetEquipment()
}

func bulkSimAbortedError() *proto.ErrorOutcome {
	return &proto.ErrorOutcome{Type: proto.ErrorOutcomeType_ErrorOutcomeAborted, Message: "Bulk Sim Aborted"}
}
