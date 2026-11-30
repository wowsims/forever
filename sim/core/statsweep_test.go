package core

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

// The rule a sweep's request builds: the base request's count without a target, 1,000 with a target at 0 or below, and
// with a target above 0 a cap of Max × 1,000 or, without a Max, the int32 range.
func TestStatSweepRequestsBuildTheRule(t *testing.T) {
	for name, c := range map[string]struct {
		target         *proto.StatSweepTarget
		wantIterations int32
		wantTarget     float64
	}{
		"no target":            {nil, 2500, 0},
		"a target of 0":        {&proto.StatSweepTarget{MaxIterationMultiplier: 4}, 1000, 0},
		"a target below 0":     {&proto.StatSweepTarget{Ci: -1}, 1000, 0},
		"a target with a Max":  {&proto.StatSweepTarget{Ci: 1.5, MaxIterationMultiplier: 4}, 4000, 1.5},
		"a target with no Max": {&proto.StatSweepTarget{Ci: 1.5}, math.MaxInt32, 1.5},
	} {
		data := StatSweepRequests(&proto.StatSweepRequest{
			BaseRequest: &proto.RaidSimRequest{
				Raid:       &proto.Raid{Parties: []*proto.Party{{Players: []*proto.Player{{}}}}},
				SimOptions: &proto.SimOptions{Iterations: 2500, RandomSeed: 1},
			},
			BonusStats:  []*proto.UnitStats{{}, {}, {}},
			UpwardLanes: 2,
			Metric:      proto.PrecisionMetric_PrecisionMetricTps,
			Target:      c.target,
		})
		if data.Error != nil {
			t.Fatalf("%s: %v", name, data.Error)
		}
		sweep := data.Rule.Sweep
		if data.Rule.MaxIterations != c.wantIterations || sweep.TargetCi != c.wantTarget {
			t.Errorf("%s: at most %d iterations to a target of %v, want %d and %v", name, data.Rule.MaxIterations, sweep.TargetCi, c.wantIterations, c.wantTarget)
		}
		if sweep.Lanes != 3 || sweep.UpwardLanes != 2 || sweep.Metric != proto.PrecisionMetric_PrecisionMetricTps || len(data.Lanes) != 3 {
			t.Errorf("%s: the rule is %v over %d lanes, want 3 lanes, 2 of them upward, on TPS", name, sweep, len(data.Lanes))
		}
	}
}
