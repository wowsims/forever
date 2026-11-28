package precision

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

const ChunkIterations = 100  // Iterations per chunk; a chunk is the unit a run is checked after.
const FloorIterations = 1000 // A run never stops before this many iterations.
const Z95 = 1.96

// One chunk's metric: its average, iteration count and sum of squared per-iteration values.
type Chunk struct {
	Avg   float64
	N     int
	SumSq float64
}

func ChunkOf(m *proto.DistributionMetrics) Chunk {
	return Chunk{Avg: m.Avg, N: int(m.AggregatorData.N), SumSq: m.AggregatorData.SumSq}
}

type Input struct {
	TargetPct     float64 // The 95% ± to reach, in percent of the mean.
	MaxIterations int
	Prefix        []Chunk // Every chunk run so far, in order.
}

type Decision struct {
	Stop                bool
	ErrorPct            float64
	ProjectedIterations int // The progress bar's total.
}

// The Go and TS runners both stop through this rule, so a change here changes both.
func Check(in Input) Decision {
	done := len(in.Prefix) * ChunkIterations
	capped := done > 0 && done >= in.MaxIterations
	if done < FloorIterations && !capped {
		return Decision{ProjectedIterations: FloorIterations}
	}
	n, sum, sumSq := 0, 0.0, 0.0
	for _, c := range in.Prefix {
		n += c.N
		sum += c.Avg * float64(c.N)
		sumSq += c.SumSq
	}
	if n == 0 {
		return Decision{Stop: true}
	}
	mean := sum / float64(n)
	sd := math.Sqrt(math.Max(0, sumSq/float64(n)-mean*mean))
	if mean <= 0 || sd == 0 {
		return Decision{Stop: true}
	}
	errPct := Z95 * sd / math.Sqrt(float64(n)) / mean * 100
	if errPct <= in.TargetPct || capped {
		return Decision{Stop: true, ErrorPct: errPct}
	}
	needed := math.Ceil(float64(n) * (errPct / in.TargetPct) * (errPct / in.TargetPct))
	projected := int(math.Ceil(needed/ChunkIterations)) * ChunkIterations
	return Decision{ErrorPct: errPct, ProjectedIterations: min(projected, in.MaxIterations)}
}

func CheckProto(req *proto.PrecisionCheckRequest) *proto.PrecisionCheckResult {
	in := Input{TargetPct: req.TargetErrorPct, MaxIterations: int(req.MaxIterations)}
	for _, c := range req.Prefix {
		in.Prefix = append(in.Prefix, Chunk{Avg: c.Avg, N: int(c.N), SumSq: c.SumSq})
	}
	d := Check(in)
	return &proto.PrecisionCheckResult{Stop: d.Stop, ErrorPct: d.ErrorPct, ProjectedIterations: int32(d.ProjectedIterations)}
}
