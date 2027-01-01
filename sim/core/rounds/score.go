package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// The Score of what every other Score of a run is measured against.
const ScoreBaseline = 1000

// What a Target ± of 1% asks of the chance of death, in percentage points: a target of 0.1% is a ± of 1 point. A ± of 0.1
// point would take up to a million iterations. In a Score too the noise of the deaths counts as this fraction of itself.
const DeathTargetPoints = 10

// Each metric's share of the weights by RankedIndex, negative for DTPS, TMI and the chance of death, where less is better.
// HPS has none.
func ScoreShares(weights *proto.ScoreWeights) [6]float64 {
	sum := weights.Dps + weights.Tps + weights.Dtps + weights.Tmi + weights.ChanceOfDeath
	return [6]float64{weights.Dps / sum, 0, weights.Tps / sum, -weights.Dtps / sum, -weights.Tmi / sum, -weights.ChanceOfDeath / sum}
}

// Whether a Score counts a percentage point of the metric as it counts 1% of another: TMI and the chance of death are in
// percent themselves.
func ScoreInPoints(index int) bool {
	return index == TmiIndex || index == DeathIndex
}

// Why no Score can be made from the weights, or empty.
func ValidateScoreWeights(weights *proto.ScoreWeights) string {
	sum := 0.0
	for _, weight := range []float64{weights.GetDps(), weights.GetTps(), weights.GetDtps(), weights.GetTmi(), weights.GetChanceOfDeath()} {
		if math.IsNaN(weight) || weight < 0 {
			return "The Score mix can't hold a negative number."
		}
		sum += weight
	}
	if sum <= 0 || math.IsInf(sum, 0) {
		return "The Score mix needs at least one number above 0."
	}
	return ""
}
