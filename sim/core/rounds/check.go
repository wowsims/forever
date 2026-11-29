package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// The TS runner stops through this rule and the Go runner through Single, which holds the same arithmetic, so a change
// here goes into both. Both runners reject a cap of 0 or less before the first check, and check only a prefix of at
// least one chunk.
func Check(req *proto.PrecisionCheckRequest) *proto.PrecisionCheckResult {
	done := len(req.Prefix) * BlockIterations
	capped := done >= int(req.MaxIterations)
	var sums Sums
	for _, c := range req.Prefix {
		sums.AddBlock(c.Avg, c.N, c.SumSq)
	}
	n := int(sums.N)
	errPct := errorPct(sums)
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
	return int32(math.Min(math.Ceil(needed/BlockIterations)*BlockIterations, float64(req.MaxIterations)))
}
