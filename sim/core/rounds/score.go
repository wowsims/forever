package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// The Score of what every other Score of a run is measured against.
const ScoreBaseline = 1000

// Each metric's share of the weights by MetricIndex, negative for DTPS and TMI, where less is better. HPS has none.
func ScoreShares(weights *proto.ScoreWeights) [5]float64 {
	sum := weights.Dps + weights.Tps + weights.Dtps + weights.Tmi
	return [5]float64{weights.Dps / sum, 0, weights.Tps / sum, -weights.Dtps / sum, -weights.Tmi / sum}
}

// Why no Score can be made from the weights, or empty.
func ValidateScoreWeights(weights *proto.ScoreWeights) string {
	sum := 0.0
	for _, weight := range []float64{weights.GetDps(), weights.GetTps(), weights.GetDtps(), weights.GetTmi()} {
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
