package precision

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func chunks(k int, avg, sd float64) []Chunk {
	out := make([]Chunk, k)
	for i := range out {
		out[i] = Chunk{Avg: avg, N: 100, SumSq: 100 * (sd*sd + avg*avg)}
	}
	return out
}

func TestCheckBeforeFloorContinues(t *testing.T) {
	for _, tc := range []struct {
		target float64
		prefix []Chunk
		want   int
	}{
		{0.1, chunks(9, 100, 10), 38500},
		{0.7, chunks(9, 100, 10), 1000},
		{0.1, chunks(9, 100, 0), 1000},
		{0.1, nil, 1000},
	} {
		d := Check(Input{TargetPct: tc.target, MaxIterations: 1<<31 - 1, Prefix: tc.prefix})
		if d.Stop || d.ProjectedIterations != tc.want {
			t.Errorf("target %v, %d chunks: got %+v, want Stop false and %d projected", tc.target, len(tc.prefix), d, tc.want)
		}
	}
	if d := Check(Input{TargetPct: 0.001, MaxIterations: 50000, Prefix: chunks(1, 100, 10)}); d.Stop || d.ProjectedIterations != 50000 {
		t.Errorf("got %+v, want the projection held at the cap", d)
	}
}

func TestCheckStopsUnderTarget(t *testing.T) {
	d := Check(Input{TargetPct: 0.7, MaxIterations: 1<<31 - 1, Prefix: chunks(10, 100, 10)})
	want := 1.96 * 10 / math.Sqrt(1000) / 100 * 100
	if !d.Stop || math.Abs(d.ErrorPct-want) > 1e-9 {
		t.Fatalf("got %+v, want Stop true and ErrorPct %v", d, want)
	}
}

func TestCheckProjects(t *testing.T) {
	d := Check(Input{TargetPct: 0.1, MaxIterations: 1<<31 - 1, Prefix: chunks(10, 100, 10)})
	if d.Stop || d.ProjectedIterations != 38500 {
		t.Fatalf("got %+v, want Stop false and 38500 projected", d)
	}
}

func TestCheckCapStops(t *testing.T) {
	d := Check(Input{TargetPct: 0.01, MaxIterations: 2000, Prefix: chunks(20, 100, 10)})
	if !d.Stop || d.ErrorPct <= 0.01 {
		t.Fatalf("got %+v, want Stop true above the target", d)
	}
	d = Check(Input{TargetPct: 0.1, MaxIterations: 30000, Prefix: chunks(10, 100, 10)})
	if d.Stop || d.ProjectedIterations != 30000 {
		t.Fatalf("got %+v, want the projection capped at 30000", d)
	}
}

func TestCheckZeroSpreadStopsAtFloor(t *testing.T) {
	d := Check(Input{TargetPct: 0.1, MaxIterations: 1 << 20, Prefix: chunks(10, 100, 0)})
	if !d.Stop || d.ErrorPct != 0 {
		t.Fatalf("got %+v, want Stop true and ErrorPct 0", d)
	}
}

func TestCheckZeroMeanStopsAtFloor(t *testing.T) {
	d := Check(Input{TargetPct: 0.1, MaxIterations: 1 << 20, Prefix: chunks(10, 0, 0)})
	if !d.Stop || d.ErrorPct != 0 {
		t.Fatalf("got %+v, want Stop true and ErrorPct 0", d)
	}
}

func TestCheckProtoMatchesCheck(t *testing.T) {
	in := Input{TargetPct: 0.1, MaxIterations: 1<<31 - 1, Prefix: chunks(10, 100, 10)}
	want := Check(in)
	req := &proto.PrecisionCheckRequest{TargetErrorPct: in.TargetPct, MaxIterations: int32(in.MaxIterations)}
	for _, c := range in.Prefix {
		req.Prefix = append(req.Prefix, &proto.PrecisionChunk{Avg: c.Avg, N: int32(c.N), SumSq: c.SumSq})
	}
	got := CheckProto(req)
	if got.Stop != want.Stop || got.ErrorPct != want.ErrorPct || int(got.ProjectedIterations) != want.ProjectedIterations {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCheckCapBelowFloorStops(t *testing.T) {
	d := Check(Input{TargetPct: 0.1, MaxIterations: 500, Prefix: chunks(5, 100, 10)})
	if !d.Stop {
		t.Fatalf("got %+v, want Stop true at the cap", d)
	}
}

func TestCheckEmptyChunksStop(t *testing.T) {
	d := Check(Input{TargetPct: 0.1, MaxIterations: 1 << 20, Prefix: make([]Chunk, 10)})
	if !d.Stop || d.ErrorPct != 0 {
		t.Fatalf("got %+v, want Stop true and ErrorPct 0", d)
	}
}

func TestChunkOfReadsAggregator(t *testing.T) {
	m := &proto.DistributionMetrics{Avg: 5, Stdev: 9, AggregatorData: &proto.AggregatorData{N: 100, SumSq: 7}}
	if got, want := ChunkOf(m), (Chunk{Avg: 5, N: 100, SumSq: 7}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
