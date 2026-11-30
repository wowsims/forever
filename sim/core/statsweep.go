package core

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	googleProto "google.golang.org/protobuf/proto"
)

// The lanes of one stat's sweep, each the base request with its step's bonus stats and every iteration's values kept,
// and the rule they run by. With a target above 0 a lane runs at least FloorIterations and at most Max times it, or
// the int32 range without a Max; with a target at 0 or below every lane runs FloorIterations; without a target every
// lane runs the base request's count.
func buildStatSweepRequests(request *proto.StatSweepRequest) (*proto.StatSweepRequestsData, *proto.ErrorOutcome) {
	lanes := int32(len(request.BonusStats))
	parties := request.BaseRequest.GetRaid().GetParties()
	if request.BaseRequest.GetSimOptions() == nil || len(parties) == 0 || len(parties[0].GetPlayers()) == 0 || lanes == 0 {
		return nil, &proto.ErrorOutcome{Message: "A stat sweep needs a request with a player and at least one step."}
	}
	if request.UpwardLanes <= 0 || request.UpwardLanes > lanes {
		return nil, &proto.ErrorOutcome{Message: "A stat sweep's upward steps start with change 0 and are among its steps."}
	}
	maxIterations := request.BaseRequest.SimOptions.Iterations
	precision := &proto.StatSweepPrecision{Metric: request.Metric, Lanes: lanes, UpwardLanes: request.UpwardLanes}
	if target := request.Target; target != nil {
		maxIterations = rounds.FloorIterations
		if target.Ci > 0 {
			precision.TargetCi = target.Ci
			maxIterations = math.MaxInt32
			if target.MaxIterationMultiplier > 0 {
				maxIterations = int32(min(int64(target.MaxIterationMultiplier)*rounds.FloorIterations, math.MaxInt32))
			}
		}
	}
	data := &proto.StatSweepRequestsData{Rule: &proto.RoundRule{MaxIterations: maxIterations, Sweep: precision}}
	for _, bonusStats := range request.BonusStats {
		lane := googleProto.Clone(request.BaseRequest).(*proto.RaidSimRequest)
		lane.SimOptions.SaveAllValues = true
		lane.SimOptions.Precision = nil
		lane.Raid.Parties[0].Players[0].BonusStats = bonusStats
		data.Lanes = append(data.Lanes, lane)
	}
	return data, nil
}

// Runs one stat's steps as lanes of one run and returns every lane's result, the lanes that left before an abort or a
// failure included. Each progress message carries the lanes that have left so far.
func runStatSweep(request *proto.StatSweepRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.StatSweepResult {
	data, failed := buildStatSweepRequests(request)
	if failed != nil {
		return &proto.StatSweepResult{Error: failed}
	}
	rule := rounds.NewSweep(data.Rule)
	var onProgress func(rounds.Progress)
	if progress != nil {
		onProgress = func(p rounds.Progress) {
			completed, total := statWeightProgressCounts(p.Completed, p.Total)
			// Until the first round is stepped, a Target ± run's total is the cap, the int32 range without a Max, so the
			// run reports its count with no total.
			if data.Rule.Sweep.TargetCi > 0 && !rule.Stepped() {
				completed, total = int32(min(p.Completed, math.MaxInt32)), 0
			}
			progress <- &proto.ProgressMetrics{
				TotalIterations:     total,
				CompletedIterations: completed,
				CompletedSims:       p.LanesDone,
				TotalSims:           p.Lanes,
				SweepLanes:          rule.Result(),
				PrecisionError:      rule.ErrorCi,
				PrecisionTarget:     data.Rule.Sweep.TargetCi,
			}
		}
	}
	_, failed = RunLanes(LanesRun[rounds.SweepBlock]{
		Lanes:           data.Lanes,
		BlockIterations: rounds.BlockIterations,
		MaxIterations:   data.Rule.MaxIterations,
		Workers:         laneWorkers(request.BaseRequest.SimOptions),
		Rule:            rule,
		Progress:        onProgress,
		Projected:       int64(len(data.Lanes)) * int64(data.Rule.MaxIterations), // Every lane at the cap, the most the run can reach.
		Signals:         signals,
	})
	result := rule.Result()
	result.Error = failed
	return result
}
