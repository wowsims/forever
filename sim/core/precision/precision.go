package precision

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

const ChunkIterations = 100  // Iterations per chunk; a chunk is the unit a run is checked after.
const FloorIterations = 1000 // A run stops before this many iterations only at its cap.
const Z95 = 1.96

func ChunkOf(player *proto.UnitMetrics, metric proto.PrecisionMetric) *proto.PrecisionChunk {
	m := player.Dps
	switch metric {
	case proto.PrecisionMetric_PrecisionMetricHps:
		m = player.Hps
	case proto.PrecisionMetric_PrecisionMetricTps:
		m = player.Threat
	}
	return &proto.PrecisionChunk{Avg: m.Avg, N: m.AggregatorData.N, SumSq: m.AggregatorData.SumSq}
}

// The Go and TS runners both stop through this rule, so a change here changes both. Both reject a cap of 0 or less
// before the first check, and check only a prefix of at least one chunk.
func Check(req *proto.PrecisionCheckRequest) *proto.PrecisionCheckResult {
	done := len(req.Prefix) * ChunkIterations
	capped := done >= int(req.MaxIterations)
	n, sum, sumSq := 0, 0.0, 0.0
	for _, c := range req.Prefix {
		n += int(c.N)
		sum += c.Avg * float64(c.N)
		sumSq += c.SumSq
	}
	errPct := 0.0 // Stays 0 for a prefix with no iterations, no spread or a mean of 0 or less.
	if n > 0 {
		mean := sum / float64(n)
		sd := math.Sqrt(math.Max(0, sumSq/float64(n)-mean*mean))
		if mean > 0 && sd > 0 {
			errPct = Z95 * sd / math.Sqrt(float64(n)) / mean * 100
		}
	}
	// Before the floor the run goes on whatever the error, and the error only sizes the progress bar.
	if done < FloorIterations && !capped {
		return &proto.PrecisionCheckResult{ProjectedIterations: max(FloorIterations, projectedIterations(n, errPct, req))}
	}
	if errPct <= req.TargetErrorPct || capped {
		return &proto.PrecisionCheckResult{Stop: true, ErrorPct: errPct}
	}
	return &proto.PrecisionCheckResult{ErrorPct: errPct, ProjectedIterations: projectedIterations(n, errPct, req)}
}

// The iterations at which n iterations' error would reach the target, in whole chunks, at most MaxIterations.
func projectedIterations(n int, errPct float64, req *proto.PrecisionCheckRequest) int32 {
	needed := math.Ceil(float64(n) * (errPct / req.TargetErrorPct) * (errPct / req.TargetErrorPct))
	return int32(math.Min(math.Ceil(needed/ChunkIterations)*ChunkIterations, float64(req.MaxIterations)))
}
