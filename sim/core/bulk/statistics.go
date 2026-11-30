package bulk

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// The factor by which two candidates' marginal half-widths added together overstate the standard error of their
// difference. m(C) keeps it, so pairing removes only the variance the shared seeds cancel.
const BulkSimPairedIntervalConservatism = math.Sqrt2

// The two-sided 95% z threshold the results UI tests ties at; gen_db -gen=go-to-ts writes it to the UI as BULK_SIM_Z95.
// The race settles the shown order at BulkRaceSettleZ.
const BulkSimZ95 = rounds.Z95

func bulkSimCombinationErrorMultiplier(candidateCount int) float64 {
	return math.Sqrt(math.Max(1, math.Log10(math.Max(float64(candidateCount), BulkSimCombinationLogMin))))
}

// A row's DPS metrics from its per-iteration values, iteration i at seed `seed + i`, as the sim computes them over one
// run: the first maximum and the last minimum keep their seeds. The values themselves and the histogram are left out.
func bulkSimDistributionMetrics(blocks [][]float64, seed int64) *proto.DistributionMetrics {
	var sums rounds.Sums
	metrics := &proto.DistributionMetrics{Min: -1}
	i := int64(0)
	for _, values := range blocks {
		for _, value := range values {
			sums.Add(value)
			if value > metrics.Max {
				metrics.Max, metrics.MaxSeed = value, seed+i
			}
			if value <= metrics.Min || metrics.Min < 0 {
				metrics.Min, metrics.MinSeed = value, seed+i
			}
			i++
		}
	}
	if sums.N == 0 {
		return &proto.DistributionMetrics{AggregatorData: &proto.AggregatorData{}}
	}
	metrics.Avg = sums.Mean()
	metrics.Stdev = sums.Stdev()
	metrics.AggregatorData = &proto.AggregatorData{N: sums.N, SumSq: sums.SumSq}
	return metrics
}
