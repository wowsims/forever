package bulk

import (
	"fmt"
	"math"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// Ranks on the Score of the weights. A lane keeps its weighted metrics' values beside the Score's, which lowers the cap
// of a run that shows many rows.
func (ranking *bulkRanking) rankByScore(weights *proto.ScoreWeights, options *proto.SimOptions) {
	shares := rounds.ScoreShares(weights)
	ranking.scoreShares = &shares
	for _, share := range shares {
		if share != 0 {
			ranking.valuesPerIteration++
		}
	}
	ranking.maxIterations = bulkRankingMaxIterations(ranking.candidateCount, ranking.topResults, ranking.valuesPerIteration)
	ranking.finish = bulkRankingFinish(options, ranking.maxIterations)
}

// Keeps a block's weighted metrics and folds an empty block in the Score's place, which rescore fills.
func (ranking *bulkRanking) foldWeighted(lane int32, values rounds.RankedValues) {
	iterations := len(values[0])
	for index, share := range ranking.scoreShares {
		if share == 0 {
			values[index] = nil
		}
	}
	ranking.lanes[lane].weighted = append(ranking.lanes[lane].weighted, values)
	ranking.fold(lane, make([]float64, iterations))
}

// Writes the lanes' Scores from their weighted metrics, every iteration again: a Score is against the baseline's means,
// which move with every round. So a row's Score is 1,000 plus the weighted changes its other metrics show, in percent or
// in percentage points (rounds.ScoreInPoints). Any other weighted metric whose mean is 0 or less has no percent change,
// and the run ends with an error.
func (ranking *bulkRanking) rescore(lanes []int32) *proto.ErrorOutcome {
	start, points := float64(rounds.ScoreBaseline), [6]float64{} // points: the Score one unit of a metric is worth.
	for index, share := range ranking.scoreShares {
		if share == 0 {
			continue
		}
		mean := ranking.lanes[0].others[index].sums.Mean()
		if rounds.ScoreInPoints(index) {
			points[index] = rounds.ScoreBaseline * share / 100
			start -= float64(points[index] * mean)
			continue
		}
		if mean <= 0 {
			return &proto.ErrorOutcome{Message: core.UserError + fmt.Sprintf("%s averages 0 or less with your current gear, so it has no percent change. Set it to 0 in the Score mix.", scoreMetricNames[index])}
		}
		start -= float64(rounds.ScoreBaseline * share)
		points[index] = rounds.ScoreBaseline * share / mean
	}
	for _, lane := range lanes {
		l := &ranking.lanes[lane]
		l.sums = rounds.Sums{}
		var others rounds.Sums // The Scores without their deaths.
		for i, metrics := range l.weighted {
			scores := l.blocks[i]
			for j := range scores {
				scores[j] = start
			}
			for index, point := range points[:rounds.DeathIndex] {
				for j, value := range metrics[index] {
					scores[j] += float64(point * value)
				}
			}
			deaths := metrics[rounds.DeathIndex] // Nil without a weight.
			for j := range scores {
				others.Add(scores[j])
				if deaths != nil {
					scores[j] += float64(points[rounds.DeathIndex] * deaths[j])
				}
				l.sums.Add(scores[j])
			}
		}
		deathPoint := points[rounds.DeathIndex]
		l.slack = deathSlack(float64(deathPoint*deathPoint*l.others[rounds.DeathIndex].sums.Variance()), others.Variance())
	}
	return nil
}

// How many times the Target ± a Score may be off by, from the variance its deaths bring and that of the rest. The noise of
// the deaths counts as 1 / rounds.DeathTargetPoints of itself, taken as independent of the rest's: it is that many times
// where the deaths are all there is, and 1 where nobody dies.
func deathSlack(deaths, rest float64) float64 {
	if deaths <= 0 {
		return 1
	}
	rest = max(0, rest)
	return math.Sqrt((rest + deaths) / (rest + deaths/(rounds.DeathTargetPoints*rounds.DeathTargetPoints)))
}

// The paired standard error that cull holds against its threshold. On a Score it counts one death more than the lanes have
// seen: a rare one may still be to come after the first looks, and until then neither the means nor the error show it.
func (ranking *bulkRanking) cullError(standardError float64, n int32) float64 {
	if ranking.scoreShares == nil {
		return standardError
	}
	death := rounds.ScoreBaseline * ranking.scoreShares[rounds.DeathIndex] / float64(n)
	return math.Sqrt(float64(standardError*standardError) + float64(death*death))
}

// How many times the Target ± the difference of two lanes may be off by: the noisier lane's on a Score, and on the chance
// of death the percentage points a percent of the target asks for.
func (ranking *bulkRanking) slack(a, b int32) float64 {
	switch ranking.metric {
	case proto.PrecisionMetric_PrecisionMetricScore:
		return max(ranking.lanes[a].slack, ranking.lanes[b].slack)
	case proto.PrecisionMetric_PrecisionMetricCod:
		return rounds.DeathTargetPoints
	}
	return 1
}

// By rounds.RankedIndex, those rounds.ScoreInPoints names left out.
var scoreMetricNames = [...]string{"DPS", "HPS", "TPS", "DTPS"}

// The baseline and the candidates whose values the ranking still holds.
func (ranking *bulkRanking) keptLanes() []int32 {
	var lanes []int32
	for lane := range ranking.lanes {
		if ranking.lanes[lane].blocks != nil {
			lanes = append(lanes, int32(lane))
		}
	}
	return lanes
}

// A lane's 95 % ± divided by its slack, to compare with the Target ±. It is in percent of the lane's mean, and in
// percentage points on the chance of death. A Score's is in percent of rounds.ScoreBaseline and the wider of two: the ± of
// its own metrics, and the ± of its paired difference to the baseline, which is the one its row shows.
func (ranking *bulkRanking) laneErrorPct(lane int32) float64 {
	sums := ranking.lanes[lane].sums
	if ranking.metric == proto.PrecisionMetric_PrecisionMetricCod {
		return sums.HalfWidth(rounds.Z95) / ranking.slack(lane, lane)
	}
	if ranking.scoreShares == nil {
		return rounds.ErrorPct(sums)
	}
	standardError := sums.HalfWidth(1)
	if lane != 0 {
		standardError = max(standardError, pairedError(ranking.paired(lane, 0)))
	}
	return rounds.Z95 * standardError / rounds.ScoreBaseline * 100 / ranking.slack(lane, 0)
}
