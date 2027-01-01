package bulk

import (
	"log"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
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
			RankingStep: proto.BulkRankingStep_BulkRankingStepError,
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

		// A panic outside every sim's recover, in the setup or in the ranking's decision, ends the run with its error.
		result := func() (result *proto.BulkSimResult) {
			defer core.RecoverUnlessTest(request.GetBaseRequest().GetSimOptions().GetIsTest(), func(err *proto.ErrorOutcome) { result = &proto.BulkSimResult{Error: err} })
			return runBulkSim(request, progress, signals)
		}()
		if result != nil && result.Error != nil && result.Error.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted {
			log.Printf("[Bulk Sim] Cancelled")
		}
		progress <- &proto.ProgressMetrics{
			RankingStep:        proto.BulkRankingStep_BulkRankingStepComplete,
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
	workers := core.SimWorkers(request.BaseRequest.SimOptions)
	result := runBulkRanking(request, candidates, bulkSimTopResults(request, len(candidates)), workers, progress, signals)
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

// The rows a request shows: its top results, the default without them, every candidate with all results or
// rank_to_baseline, and never more than the candidates.
func bulkSimTopResults(request *proto.BulkSimRequest, candidateCount int) int {
	topResults := int(request.TopResults)
	if request.AllResults || request.RankToBaseline {
		topResults = candidateCount
	} else if topResults <= 0 {
		topResults = BulkSimDefaultTopResults
	}
	return min(topResults, candidateCount)
}

// One gear set's lane: the base request in that gear, its imbues fitted to the gear's weapons, at the run's seed. Every
// lane runs the same seeds and keeps its per-iteration values, so the ranking compares lanes by paired differences.
func bulkSimLaneRequest(request *proto.BulkSimRequest, gear *proto.EquipmentSpec, seed int64) *proto.RaidSimRequest {
	simRequest := googleProto.Clone(request.BaseRequest).(*proto.RaidSimRequest)
	simRequest.SimOptions.RandomSeed = seed
	simRequest.SimOptions.DebugFirstIteration = false
	simRequest.SimOptions.Debug = false
	simRequest.SimOptions.SaveAllValues = true
	player := simRequest.Raid.Parties[0].Players[0]
	player.Equipment = googleProto.Clone(gear).(*proto.EquipmentSpec)
	adjustCandidateImbues(player)
	return simRequest
}

// The ranking of a request's candidates, under its SimOptions, rank_to_baseline, ranking_metric and score_weights.
func newRequestRanking(request *proto.BulkSimRequest, candidateCount int, topResults int) *bulkRanking {
	ranking := newBulkRanking(int32(candidateCount), topResults, request.BaseRequest.SimOptions)
	ranking.toBaseline = request.RankToBaseline
	ranking.metric = request.RankingMetric
	if ranking.metric == proto.PrecisionMetric_PrecisionMetricScore {
		ranking.rankByScore(request.ScoreWeights, request.BaseRequest.SimOptions)
	}
	return ranking
}

// Runs the baseline and every candidate as lanes of one run under the ranking's rule, on `workers` goroutines.
func runBulkRanking(request *proto.BulkSimRequest, candidates []BulkSimCandidate, topResults int, workers int, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.BulkSimResult {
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

	ranking := newRequestRanking(request, len(candidates), topResults)
	log.Printf("[Bulk Sim] %s", formatBulkRankingStart(ranking, workers))
	narrowLogged := false
	onProgress := func(p rounds.Progress) {
		if !narrowLogged && !ranking.narrowEndedAt.IsZero() {
			narrowLogged = true
			log.Printf("[Bulk Sim] %s", formatBulkRankingNarrow(ranking, startedAt))
		}
		if progress == nil {
			return
		}
		completed, total, projected := bulkSimProgressCounts(p.Completed, p.Total, p.Projected)
		progress <- &proto.ProgressMetrics{
			RankingStep:         ranking.step,
			CompletedSims:       p.LanesDone,
			TotalSims:           p.Lanes,
			CompletedIterations: completed,
			TotalIterations:     total,
			ProjectedIterations: projected,
			Dps:                 ranking.baselineAvg(),
			PrecisionError:      ranking.errorPct,
			PrecisionTarget:     ranking.finish.targetErrorPct,
			SettledPairs:        ranking.settledPairs,
			TotalPairs:          ranking.totalPairs,
		}
	}
	err := core.RunLanes(core.RunLanesOptions[rounds.RankedValues]{
		LaneCount:     int32(len(candidates) + 1),
		LaneRequest:   laneRequest,
		MaxIterations: ranking.maxIterations,
		Workers:       workers,
		Rule:          ranking,
		OnProgress:    onProgress,
		InitialTotal:  ranking.estimatedIterations(),
		Signals:       signals,
	})
	if err != nil {
		if err.Type == proto.ErrorOutcomeType_ErrorOutcomeAborted {
			err = bulkSimAbortedError()
		}
		return &proto.BulkSimResult{Error: err}
	}
	if signals.Abort.IsTriggered() {
		return &proto.BulkSimResult{Error: bulkSimAbortedError()}
	}
	if ranking.err != nil {
		return &proto.BulkSimResult{Error: ranking.err}
	}

	return ranking.result(baselineGear, candidates, seed, workers, startedAt)
}

// The run's result, timed from startedAt.
func (ranking *bulkRanking) result(baselineGear *proto.EquipmentSpec, candidates []BulkSimCandidate, seed int64, workers int, startedAt time.Time) *proto.BulkSimResult {
	result := bulkRankingResult(ranking, baselineGear, candidates, seed, workers)
	endedAt := time.Now()
	narrowSeconds, sortSeconds := 0.0, endedAt.Sub(startedAt).Seconds()
	if !ranking.narrowEndedAt.IsZero() {
		narrowSeconds, sortSeconds = ranking.narrowEndedAt.Sub(startedAt).Seconds(), endedAt.Sub(ranking.narrowEndedAt).Seconds()
	}
	for _, metrics := range result.StepMetrics {
		if metrics.Step == proto.BulkRankingStep_BulkRankingStepNarrow {
			metrics.DurationSeconds = narrowSeconds
		} else {
			metrics.DurationSeconds = sortSeconds
			result.Timings.SortStepSeconds = sortSeconds
		}
	}
	result.Timings.SimmingSeconds = endedAt.Sub(startedAt).Seconds()
	log.Printf("[Bulk Sim] %s", formatBulkRankingSummary(ranking, result, candidates, narrowSeconds, sortSeconds))
	return result
}

// The baseline and the shown rows in rank order, each row's ranked metric from its values, its paired error to the
// baseline over the iterations both ran, its other metrics, and each row's tie group (BulkGearResult.tie_group). The
// step metrics hold the narrow step, when candidates outside the shown rows ran, and the sort step, when the shown rows
// ran alone, with the Target ± the rows met and the widest ± among them and the baseline, and the baseline alone with
// rank_to_baseline. Their durations are the caller's.
func bulkRankingResult(ranking *bulkRanking, baselineGear *proto.EquipmentSpec, candidates []BulkSimCandidate, seed int64, workers int) *proto.BulkSimResult {
	result := &proto.BulkSimResult{
		Baseline: &proto.BulkGearResult{
			CandidateIndex: -1,
			Gear:           baselineGear,
			DpsMetrics:     bulkSimDistributionMetrics(&ranking.lanes[0], seed),
			OtherMetrics:   ranking.otherMetricResults(0),
		},
		Timings: &proto.BulkSimTimings{},
	}
	rows := ranking.results()
	leader, tieGroup := int32(0), int32(0)
	for i, lane := range rows {
		candidate := candidates[lane-1]
		if i == 0 || pastSettleZ(ranking.paired(leader, lane)) {
			leader, tieGroup = lane, tieGroup+1
		}
		toBaseline := ranking.paired(lane, 0)
		row := &proto.BulkGearResult{
			CandidateIndex:        candidate.Index,
			Gear:                  candidate.Gear,
			DpsMetrics:            bulkSimDistributionMetrics(&ranking.lanes[lane], seed),
			PairedErrorToBaseline: pairedError(toBaseline),
			PairedDiffToBaseline:  toBaseline.Mean(),
			TieGroup:              tieGroup,
			OtherMetrics:          ranking.otherMetricResults(lane),
		}
		if ranking.scoreShares != nil {
			row.ScoreTargetErrorPct = ranking.finish.targetErrorPct * ranking.slack(lane, 0)
		}
		result.TopResults = append(result.TopResults, row)
	}

	if ranking.narrowSnapshot.iterations > 0 {
		result.StepMetrics = append(result.StepMetrics, &proto.BulkRankingStepMetrics{
			Step:                proto.BulkRankingStep_BulkRankingStepNarrow,
			InputGearSets:       ranking.candidateCount,
			Survivors:           ranking.narrowSnapshot.topResults,
			Iterations:          ranking.narrowSnapshot.iterations,
			Concurrency:         int32(workers),
			BaselineAvgDps:      ranking.narrowSnapshot.baselineAvg,
			BestCandidateAvgDps: ranking.narrowSnapshot.bestAvg,
		})
	}
	if ranking.narrowDone && len(rows) > 0 {
		result.StepMetrics = append(result.StepMetrics, &proto.BulkRankingStepMetrics{
			Step:                proto.BulkRankingStep_BulkRankingStepSort,
			InputGearSets:       int32(len(rows)),
			Survivors:           int32(len(rows)),
			Iterations:          ranking.iterations,
			Concurrency:         int32(workers),
			TargetErrorPct:      ranking.finish.targetErrorPct,
			ObservedErrorPct:    ranking.observedErrorPct(),
			BaselineAvgDps:      ranking.mean(0),
			BestCandidateAvgDps: ranking.mean(rows[0]),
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
	if err := validateBulkSimFinish(request.BaseRequest.SimOptions); err != "" {
		return err
	}
	if request.RankingMetric == proto.PrecisionMetric_PrecisionMetricScore {
		if err := rounds.ValidateScoreWeights(request.ScoreWeights); err != "" {
			return core.UserError + err
		}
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
