package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// The single sim's rule: it stops once the 95 % ± of the role metric's mean is at most the target percent, or at the
// cap, and never before FloorIterations below the cap. On a Score its ± is the sum of the weighted metrics' own, each in
// percent of its mean, or in percentage points (ScoreInPoints), times its share of the weights. That is the widest the
// Score's can be, as the blocks carry no values to tell how the metrics move together. The chance of death's ± counts as
// 1 / DeathTargetPoints of itself.
type PrecisionTarget struct {
	target        float64
	metric        proto.PrecisionMetric
	maxIterations int32
	tracked       []trackedMetric            // The role metric, or a Score's weighted ones.
	sums          []Sums                     // By tracked.
	Combine       func(*proto.RaidSimResult) // Hears every block of the decided rounds, in block order; nil hears none.
	ErrorPct      float64                    // The ± at the last decided round.
}

type trackedMetric struct {
	index int     // In RankedMetrics.
	share float64 // How much of the metric's ± the rule's holds.
}

// The tracked metrics of one block, beside the block's result.
type PrecisionTargetBlock struct {
	Sums   []Sums
	Result *proto.RaidSimResult
}

func NewPrecisionTarget(precision *proto.SimPrecision, maxIterations int32) *PrecisionTarget {
	rule := &PrecisionTarget{target: precision.TargetErrorPct, metric: precision.Metric, maxIterations: maxIterations}
	if rule.metric == proto.PrecisionMetric_PrecisionMetricScore {
		for index, share := range ScoreShares(precision.ScoreWeights) {
			if share != 0 {
				rule.tracked = append(rule.tracked, trackedMetric{index, math.Abs(share)})
			}
		}
	} else {
		rule.tracked = []trackedMetric{{RankedIndex(rule.metric), 1}}
	}
	rule.sums = make([]Sums, len(rule.tracked))
	return rule
}

// What the rule needs to go on after the rounds it decided. Rounds is left for the caller to set.
func (s *PrecisionTarget) Save() *proto.RoundState {
	if s.metric != proto.PrecisionMetric_PrecisionMetricScore {
		return &proto.RoundState{MetricSums: s.sums[0].Proto()}
	}
	state := &proto.RoundState{}
	for _, sums := range s.sums {
		state.ScoreSums = append(state.ScoreSums, sums.Proto())
	}
	return state
}

func (s *PrecisionTarget) Load(state *proto.RoundState) {
	if s.metric != proto.PrecisionMetric_PrecisionMetricScore {
		s.sums[0] = SumsOf(state.GetMetricSums())
		return
	}
	for i, sums := range state.GetScoreSums() {
		s.sums[i] = SumsOf(sums)
	}
}

func (s *PrecisionTarget) Extract(_ int32, result *proto.RaidSimResult) PrecisionTargetBlock {
	block := PrecisionTargetBlock{Result: result}
	for _, metric := range s.MetricsOf(result.RaidMetrics.Parties[0].Players[0]) {
		block.Sums = append(block.Sums, SumsOfMetric(metric))
	}
	return block
}

func (s *PrecisionTarget) Decide(round int32, _ []int32, blocks []PrecisionTargetBlock) Decision {
	block := blocks[0]
	if s.Combine != nil {
		s.Combine(block.Result)
	}
	s.ErrorPct = 0
	for i, metric := range s.tracked {
		s.sums[i] = s.sums[i].merge(block.Sums[i])
		errorPct := ErrorPct(s.sums[i])
		if s.metric == proto.PrecisionMetric_PrecisionMetricScore && ScoreInPoints(metric.index) && s.sums[i].N > 0 {
			errorPct = s.sums[i].HalfWidth(Z95)
			if metric.index == DeathIndex {
				errorPct /= DeathTargetPoints
			}
		}
		s.ErrorPct += float64(metric.share * errorPct)
	}

	done := int64(round+1) * BlockIterations
	capped := done >= int64(s.maxIterations)
	// Before the floor the run goes on whatever the error, and the error only sizes the progress bar.
	if done < FloorIterations && !capped {
		return Decision{ProjectedIterations: s.withinFloorAndCap(s.projected())}
	}
	if s.ErrorPct <= s.target || capped {
		return Decision{End: true}
	}
	return Decision{ProjectedIterations: s.projected()}
}

func (s *PrecisionTarget) projected() int64 {
	return IterationsToTarget(s.sums[0].N, s.ErrorPct, s.target, s.maxIterations)
}

func (s *PrecisionTarget) withinFloorAndCap(iterations int64) int64 {
	return min(max(FloorIterations, iterations), int64(s.maxIterations))
}

// The run's total as the blocks that have reported forecast it before a round is decided, from the raid's DPS or HPS
// sums over their iterations, held between the floor and the cap as Decide holds its own. 0 for no forecast: under
// ForecastFloorIterations, with no spread, or for a metric the blocks do not report while they run.
func (s *PrecisionTarget) Forecast(dps, hps Sums) int64 {
	sums := dps
	switch s.metric {
	case proto.PrecisionMetric_PrecisionMetricDps:
	case proto.PrecisionMetric_PrecisionMetricHps:
		sums = hps
	default:
		return 0
	}
	if sums.N < ForecastFloorIterations || ErrorPct(sums) == 0 {
		return 0
	}
	return s.withinFloorAndCap(ProjectedIterations(sums, s.target, s.maxIterations))
}

// The iterations at which the sums' error would reach the target, in whole blocks, at most maxIterations.
func ProjectedIterations(sums Sums, target float64, maxIterations int32) int64 {
	return IterationsToTarget(sums.N, ErrorPct(sums), target, maxIterations)
}

// The iterations at which an error of errorPct after n would reach the target, in whole blocks, at most maxIterations.
func IterationsToTarget(n int32, errorPct, target float64, maxIterations int32) int64 {
	ratio := errorPct / target
	needed := math.Ceil(float64(n) * ratio * ratio)
	return int64(math.Min(WholeBlocks(needed), float64(maxIterations)))
}

// The player's metrics the rule reads, in tracked order.
func (s *PrecisionTarget) MetricsOf(player *proto.UnitMetrics) []*proto.DistributionMetrics {
	metrics := make([]*proto.DistributionMetrics, len(s.tracked))
	for i, metric := range s.tracked {
		metrics[i] = RankedMetrics(player)[metric.index]
	}
	return metrics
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
