package rounds

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func blockResult(c *proto.PrecisionChunk) *proto.RaidSimResult {
	m := &proto.DistributionMetrics{Avg: c.Avg, AggregatorData: &proto.AggregatorData{N: c.N, SumSq: c.SumSq}}
	return &proto.RaidSimResult{
		IterationsDone: c.N,
		RaidMetrics:    &proto.RaidMetrics{Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{{Dps: m}}}}},
	}
}

func randomChunks(rng *rand.Rand, count int, maxIterations int32) []*proto.PrecisionChunk {
	out := make([]*proto.PrecisionChunk, count)
	mean, sd := 100+rng.Float64()*900, rng.Float64()*50
	for i := range out {
		n := min(BlockIterations, maxIterations-int32(i)*BlockIterations)
		avg := mean + rng.NormFloat64()*sd/10
		out[i] = &proto.PrecisionChunk{Avg: avg, N: n, SumSq: float64(n) * (sd*sd*(0.5+rng.Float64()) + avg*avg)}
	}
	return out
}

// The single rule fed one block at a time decides as Check does on each prefix, to the bit.
func TestSingleMatchesCheck(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for trial := range 500 {
		target := []float64{0.05, 0.1, 0.2, 0.5, 1}[trial%5]
		maxIterations := []int32{50, 500, 1550, 4000, 1 << 30}[trial/5%5]
		count := int(min(int64(60), (int64(maxIterations)+BlockIterations-1)/BlockIterations))
		prefix := randomChunks(rng, count, maxIterations)
		rule := NewSingle(&proto.SimPrecision{TargetErrorPct: target}, maxIterations)
		for k := 1; k <= count; k++ {
			want := Check(&proto.PrecisionCheckRequest{TargetErrorPct: target, MaxIterations: maxIterations, Prefix: prefix[:k]})
			got := rule.Step(int32(k-1), []int32{0}, []SingleBlock{rule.Take(0, blockResult(prefix[k-1]))})
			if got.End != want.Stop {
				t.Fatalf("trial %d, %d blocks: End %v, Check's Stop %v", trial, k, got.End, want.Stop)
			}
			pastFloor := k*BlockIterations >= FloorIterations || want.Stop
			if pastFloor && math.Float64bits(rule.ErrorPct) != math.Float64bits(want.ErrorPct) {
				t.Fatalf("trial %d, %d blocks: ErrorPct %v, Check's %v", trial, k, rule.ErrorPct, want.ErrorPct)
			}
			if !want.Stop && got.Projected != min(int64(want.ProjectedIterations), int64(maxIterations)) {
				t.Fatalf("trial %d, %d blocks: Projected %d, Check's %d", trial, k, got.Projected, want.ProjectedIterations)
			}
			if want.Stop {
				break
			}
		}
	}
}

func TestSingleFoldsTheChosenMetric(t *testing.T) {
	metrics := func(avg, sd float64) *proto.DistributionMetrics {
		return &proto.DistributionMetrics{Avg: avg, AggregatorData: &proto.AggregatorData{N: 100, SumSq: 100 * (sd*sd + avg*avg)}}
	}
	player := &proto.UnitMetrics{Dps: metrics(500, 50), Hps: metrics(300, 60), Threat: metrics(900, 20)}
	result := &proto.RaidSimResult{RaidMetrics: &proto.RaidMetrics{Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{player}}}}}
	for metric, m := range map[proto.PrecisionMetric]*proto.DistributionMetrics{
		proto.PrecisionMetric_PrecisionMetricDps: player.Dps,
		proto.PrecisionMetric_PrecisionMetricHps: player.Hps,
		proto.PrecisionMetric_PrecisionMetricTps: player.Threat,
	} {
		rule := NewSingle(&proto.SimPrecision{TargetErrorPct: 0.001, Metric: metric}, 1<<30)
		var want Sums
		for round := range int32(10) {
			rule.Step(round, []int32{0}, []SingleBlock{rule.Take(0, result)})
			want.AddBlock(m.Avg, m.AggregatorData.N, m.AggregatorData.SumSq)
		}
		if wantPct := want.HalfWidth(Z95) / want.Mean() * 100; rule.ErrorPct != wantPct {
			t.Errorf("%v: ErrorPct %v, want %v from the metric's ±", metric, rule.ErrorPct, wantPct)
		}
	}
}

func TestSumsAddIsBlocksOfOne(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	var byValue, byBlock Sums
	for range 1000 {
		v := rng.NormFloat64() * 1e3
		byValue.Add(v)
		byBlock.AddBlock(v, 1, v*v)
	}
	if byValue != byBlock {
		t.Fatalf("Add gives %+v, AddBlock of one-value blocks %+v", byValue, byBlock)
	}
}
