package precision

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func chunks(k int, avg, sd float64) []*proto.PrecisionChunk {
	out := make([]*proto.PrecisionChunk, k)
	for i := range out {
		out[i] = &proto.PrecisionChunk{Avg: avg, N: 100, SumSq: 100 * (sd*sd + avg*avg)}
	}
	return out
}

func check(target float64, maxIterations int32, prefix []*proto.PrecisionChunk) *proto.PrecisionCheckResult {
	return Check(&proto.PrecisionCheckRequest{TargetErrorPct: target, MaxIterations: maxIterations, Prefix: prefix})
}

func TestCheckBeforeFloorContinues(t *testing.T) {
	for _, tc := range []struct {
		target float64
		prefix []*proto.PrecisionChunk
		want   int32
	}{
		{0.1, chunks(9, 100, 10), 38500},
		{0.7, chunks(9, 100, 10), 1000},
		{0.1, chunks(9, 100, 0), 1000},
		{0.1, nil, 1000},
	} {
		d := check(tc.target, 1<<31-1, tc.prefix)
		if d.Stop || d.ProjectedIterations != tc.want {
			t.Errorf("target %v, %d chunks: got %v, want Stop false and %d projected", tc.target, len(tc.prefix), d, tc.want)
		}
	}
	if d := check(0.001, 50000, chunks(1, 100, 10)); d.Stop || d.ProjectedIterations != 50000 {
		t.Errorf("got %v, want the projection held at the cap", d)
	}
}

func TestCheckStopsUnderTarget(t *testing.T) {
	d := check(0.7, 1<<31-1, chunks(10, 100, 10))
	want := 1.96 * 10 / math.Sqrt(1000) / 100 * 100
	if !d.Stop || math.Abs(d.ErrorPct-want) > 1e-9 {
		t.Fatalf("got %v, want Stop true and ErrorPct %v", d, want)
	}
}

func TestCheckCapStops(t *testing.T) {
	d := check(0.01, 2000, chunks(20, 100, 10))
	if !d.Stop || d.ErrorPct <= 0.01 {
		t.Fatalf("got %v, want Stop true above the target", d)
	}
	d = check(0.1, 30000, chunks(10, 100, 10))
	if d.Stop || d.ProjectedIterations != 30000 {
		t.Fatalf("got %v, want the projection capped at 30000", d)
	}
}

// A prefix with no spread, a mean of 0 or no iterations has no ± and stops at the floor.
func TestCheckNoErrorStopsAtFloor(t *testing.T) {
	empty := make([]*proto.PrecisionChunk, 10)
	for i := range empty {
		empty[i] = &proto.PrecisionChunk{}
	}
	for name, prefix := range map[string][]*proto.PrecisionChunk{
		"no spread":     chunks(10, 100, 0),
		"mean of 0":     chunks(10, 0, 0),
		"no iterations": empty,
	} {
		if d := check(0.1, 1<<20, prefix); !d.Stop || d.ErrorPct != 0 {
			t.Errorf("%s: got %v, want Stop true and ErrorPct 0", name, d)
		}
	}
}

func TestCheckCapBelowFloorStops(t *testing.T) {
	if d := check(0.1, 500, chunks(5, 100, 10)); !d.Stop {
		t.Fatalf("got %v, want Stop true at the cap", d)
	}
}

func TestChunkOfReadsAggregator(t *testing.T) {
	metrics := func(avg float64) *proto.DistributionMetrics {
		return &proto.DistributionMetrics{Avg: avg, Stdev: 9, AggregatorData: &proto.AggregatorData{N: 100, SumSq: avg + 2}}
	}
	player := &proto.UnitMetrics{Dps: metrics(5), Hps: metrics(6), Threat: metrics(7)}
	for metric, avg := range map[proto.PrecisionMetric]float64{
		proto.PrecisionMetric_PrecisionMetricDps: 5,
		proto.PrecisionMetric_PrecisionMetricHps: 6,
		proto.PrecisionMetric_PrecisionMetricTps: 7,
	} {
		if got, want := ChunkOf(player, metric), (&proto.PrecisionChunk{Avg: avg, N: 100, SumSq: avg + 2}); !googleProto.Equal(got, want) {
			t.Fatalf("%v: got %v, want %v", metric, got, want)
		}
	}
}
