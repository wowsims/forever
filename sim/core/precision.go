package core

import (
	"fmt"
	"math"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// Whether a sim runs Target ±: it has a precision. Batch reads it from its base request.
func SimTargeted(options *proto.SimOptions) bool {
	return options.GetPrecision() != nil
}

// Why a precision cannot run: a target of 0 or below, or one that is not a number. Nil for one that can.
func SimTargetError(precision *proto.SimPrecision) *proto.ErrorOutcome {
	if target := precision.GetTargetErrorPct(); !(target > 0) {
		return &proto.ErrorOutcome{Message: fmt.Sprintf("A Target ± run needs a SimPrecision.target_error_pct above 0, not %v.", target)}
	}
	return nil
}

// A Target ± run's cap: Max thousand iterations, the unit the stat sweep's Max counts too; without a Max, the
// request's iterations, where a request without the field carries its cap; with neither, the int32 range.
func simTargetCap(options *proto.SimOptions) int32 {
	if multiplier := options.GetPrecision().GetMaxIterationMultiplier(); multiplier > 0 {
		return int32(min(int64(multiplier)*rounds.FloorIterations, math.MaxInt32))
	}
	if iterations := options.GetIterations(); iterations > 0 {
		return iterations
	}
	return math.MaxInt32
}

// Whether stat weights run Target ±: the request has a target.
func statWeightsTargeted(request *proto.StatWeightsRequest) bool {
	return request.GetTarget() != nil
}

// Why a stat weights target cannot run: an ep_ci of 0 or below, or one that is not a number. Nil for no target or one
// that can.
func statWeightsTargetError(target *proto.StatWeightsTarget) *proto.ErrorOutcome {
	if target == nil {
		return nil
	}
	if epCi := target.EpCi; !(epCi > 0) {
		return &proto.ErrorOutcome{Message: fmt.Sprintf("A Target ± stat weights run needs a StatWeightsTarget.ep_ci above 0, not %v.", epCi)}
	}
	return nil
}

// Whether a stat sweep runs Target ±: the request has a target.
func statSweepTargeted(request *proto.StatSweepRequest) bool {
	return request.GetTarget() != nil
}

// Why a stat sweep target cannot run: a ci of 0 or below, or one that is not a number. Nil for no target or one that can.
func statSweepTargetError(target *proto.StatSweepTarget) *proto.ErrorOutcome {
	if target == nil {
		return nil
	}
	if ci := target.Ci; !(ci > 0) {
		return &proto.ErrorOutcome{Message: fmt.Sprintf("A Target ± stat sweep needs a StatSweepTarget.ci above 0, not %v.", ci)}
	}
	return nil
}
