package rounds

import "github.com/wowsims/forever/sim/core/proto"

// The single sim's rule for a fixed count: every block up to the count, kept in block order.
type Fixed struct {
	count           int32
	blockIterations int32
	Results         []*proto.RaidSimResult // Every block of the stepped rounds, in block order.
}

func NewFixed(count, blockIterations int32) *Fixed {
	return &Fixed{count: count, blockIterations: blockIterations}
}

func (f *Fixed) Take(_ int32, result *proto.RaidSimResult) *proto.RaidSimResult {
	return result
}

func (f *Fixed) Step(round int32, _ []int32, blocks []*proto.RaidSimResult) Decision {
	f.Results = append(f.Results, blocks[0])
	if int64(round+1)*int64(f.blockIterations) >= int64(f.count) {
		return Decision{End: true}
	}
	return Decision{Projected: int64(f.count)}
}
