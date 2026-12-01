package bulk

import (
	"fmt"
	"math"
	"strings"

	"github.com/wowsims/forever/sim/core/proto"
)

// The run's counts as ProgressMetrics carries them, scaled together past the int32 range so the fractions hold.
func bulkSimProgressCounts(completed, total, projected int64) (int32, int32, int32) {
	largest := max(total, projected)
	if largest <= math.MaxInt32 {
		return int32(completed), int32(total), int32(projected)
	}
	scale := math.MaxInt32 / float64(largest)
	return int32(float64(completed) * scale), int32(float64(total) * scale), int32(float64(projected) * scale)
}

func formatBulkRaceSummary(race *bulkRace, result *proto.BulkSimResult, candidates []BulkSimCandidate) string {
	var ties []string
	endedBy := "order clear"
	for _, pair := range race.pairs {
		if pair.tie && !pair.clear {
			ties = append(ties, fmt.Sprintf("%d-%d", candidates[pair.upper-1].Index, candidates[pair.lower-1].Index))
			endedBy = "tie within precision"
		}
	}
	switch {
	case race.iterations >= race.maxIterations:
		endedBy = "cap"
	case race.settledAt > 0 && race.settledAt < race.iterations:
		endedBy = "precision"
	}
	return fmt.Sprintf("Race finished: %d candidates, %d shown, h %.6f, %d test drops, %d duplicate drops, %d ceiling drops, "+
		"race part to %d iterations, run to %d, cap %d, %d iterations in all, at most %d values held, best %.2f DPS against the baseline's %.2f, "+
		"order settled at %d, finish %.2f %% or %d iterations, ended by %s, ties [%s]",
		race.candidates, race.shown, race.threshold, race.testDrops, race.duplicateDrops, race.ceilingDrops, race.race.iterations,
		race.iterations, race.maxIterations, race.spent, race.peakHeld, bestBulkSimDps(result), result.Baseline.GetDpsMetrics().GetAvg(),
		race.settledAt, race.finish.targetPct, race.finish.iterations, endedBy, strings.Join(ties, " "))
}

func bestBulkSimDps(result *proto.BulkSimResult) float64 {
	if len(result.TopResults) == 0 {
		return 0
	}
	return result.TopResults[0].GetDpsMetrics().GetAvg()
}
