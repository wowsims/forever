package bulk

import (
	"fmt"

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
func (ranking *bulkRanking) foldWeighted(lane int32, values rounds.MetricValues) {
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
// which move with every round. So a row's Score is the weighted sum of the changes its other metrics show. A weighted
// metric whose mean is 0 or less has no percent change, and the run ends with an error.
func (ranking *bulkRanking) rescore(lanes []int32) *proto.ErrorOutcome {
	start, points := float64(rounds.ScoreBaseline), [5]float64{} // points: the Score one unit of a metric is worth.
	for index, share := range ranking.scoreShares {
		if share == 0 {
			continue
		}
		mean := ranking.lanes[0].others[index].sums.Mean()
		if mean <= 0 {
			return &proto.ErrorOutcome{Message: core.UserError + fmt.Sprintf("%s averages 0 or less with your current gear, so it has no percent change. Set it to 0 in the Score mix.", scoreMetricNames[index])}
		}
		start -= float64(rounds.ScoreBaseline * share)
		points[index] = rounds.ScoreBaseline * share / mean
	}
	for _, lane := range lanes {
		l := &ranking.lanes[lane]
		l.sums = rounds.Sums{}
		for i, metrics := range l.weighted {
			scores := l.blocks[i]
			for j := range scores {
				scores[j] = start
			}
			for index, point := range points {
				for j, value := range metrics[index] {
					scores[j] += float64(point * value)
				}
			}
			for _, score := range scores {
				l.sums.Add(score)
			}
		}
	}
	return nil
}

// By rounds.MetricIndex.
var scoreMetricNames = [5]string{"DPS", "HPS", "TPS", "DTPS", "TMI"}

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

// A lane's 95 % ± in percent of its mean. A Score's is in percent of rounds.ScoreBaseline and the wider of two: the ± of
// its own metrics, and the ± of its paired difference to the baseline, which is the one its row shows.
func (ranking *bulkRanking) laneErrorPct(lane int32) float64 {
	sums := ranking.lanes[lane].sums
	if ranking.scoreShares == nil {
		return rounds.ErrorPct(sums)
	}
	standardError := sums.HalfWidth(1)
	if lane != 0 {
		standardError = max(standardError, pairedError(ranking.paired(lane, 0)))
	}
	return rounds.Z95 * standardError / rounds.ScoreBaseline * 100
}
