package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// The single sim's rule: it stops once the 95 % ± of the role metric's mean is at most the target percent, or at the
// cap, and never before FloorIterations below the cap.
type Single struct {
	target        float64
	metric        proto.PrecisionMetric
	maxIterations int32
	sums          Sums
	Results       []*proto.RaidSimResult // Every block of the stepped rounds, in block order.
	ErrorPct      float64                // The ± at the last stepped round.
}

// The role metric of one block, beside the block's result.
type SingleBlock struct {
	Avg    float64
	N      int32
	SumSq  float64
	Result *proto.RaidSimResult
}

func NewSingle(precision *proto.SimPrecision, maxIterations int32) *Single {
	return &Single{target: precision.TargetErrorPct, metric: precision.Metric, maxIterations: maxIterations}
}

// What the rule needs to go on after the rounds it stepped. Rounds is left for the caller to set.
func (s *Single) Save() *proto.RoundState {
	return &proto.RoundState{Metric: s.sums.Proto()}
}

func (s *Single) Load(state *proto.RoundState) {
	s.sums = SumsOf(state.GetMetric())
}

func (s *Single) Take(_ int32, result *proto.RaidSimResult) SingleBlock {
	m := s.MetricOf(result.RaidMetrics.Parties[0].Players[0])
	return SingleBlock{Avg: m.Avg, N: m.AggregatorData.N, SumSq: m.AggregatorData.SumSq, Result: result}
}

func (s *Single) Step(round int32, _ []int32, blocks []SingleBlock) Decision {
	block := blocks[0]
	s.Results = append(s.Results, block.Result)
	s.sums.AddBlock(block.Avg, block.N, block.SumSq)

	done := int64(round+1) * BlockIterations
	capped := done >= int64(s.maxIterations)
	s.ErrorPct = ErrorPct(s.sums)
	// Before the floor the run goes on whatever the error, and the error only sizes the progress bar.
	if done < FloorIterations && !capped {
		return Decision{Projected: min(max(FloorIterations, s.projected()), int64(s.maxIterations))}
	}
	if s.ErrorPct <= s.target || capped {
		return Decision{End: true}
	}
	return Decision{Projected: s.projected()}
}

func (s *Single) projected() int64 {
	return ProjectedIterations(s.sums, s.target, s.maxIterations)
}

// The run's total as the blocks that have reported forecast it before a round is stepped, from the raid's DPS or HPS
// sums over their iterations, held between the floor and the cap as Step holds its own. 0 for no forecast: under
// AheadFloorIterations, with no spread, or for a metric the blocks do not report while they run.
func (s *Single) ProjectAhead(dps, hps Sums) int64 {
	sums := dps
	switch s.metric {
	case proto.PrecisionMetric_PrecisionMetricDps:
	case proto.PrecisionMetric_PrecisionMetricHps:
		sums = hps
	default:
		return 0
	}
	if sums.N < AheadFloorIterations || ErrorPct(sums) == 0 {
		return 0
	}
	return min(max(FloorIterations, ProjectedIterations(sums, s.target, s.maxIterations)), int64(s.maxIterations))
}

// The iterations at which the sums' error would reach the target, in whole blocks, at most maxIterations.
func ProjectedIterations(sums Sums, target float64, maxIterations int32) int64 {
	ratio := ErrorPct(sums) / target
	needed := math.Ceil(float64(sums.N) * ratio * ratio)
	return int64(math.Min(math.Ceil(needed/BlockIterations)*BlockIterations, float64(maxIterations)))
}

func (s *Single) MetricOf(player *proto.UnitMetrics) *proto.DistributionMetrics {
	switch s.metric {
	case proto.PrecisionMetric_PrecisionMetricHps:
		return player.Hps
	case proto.PrecisionMetric_PrecisionMetricTps:
		return player.Threat
	case proto.PrecisionMetric_PrecisionMetricDtps:
		return player.Dtps
	case proto.PrecisionMetric_PrecisionMetricTmi:
		return player.Tmi
	}
	return player.Dps
}

// The single sim's 95 % ± of the mean in percent of the mean. It stays 0 with no iterations, no spread or a mean of 0
// or less.
func ErrorPct(sums Sums) float64 {
	if sums.N == 0 {
		return 0
	}
	if mean, sd := sums.Mean(), sums.Stdev(); mean > 0 && sd > 0 {
		return sums.HalfWidth(Z95) / mean * 100
	}
	return 0
}
