package rounds

import (
	"math"

	"github.com/wowsims/forever/sim/core/proto"
)

// Every product that feeds a sum is wrapped in float64(...), which Go defines as a rounding point, so no platform
// fuses it into a multiply-add and native and wasm fold the same values to the same bits.
type Sums struct {
	N     int32
	Sum   float64
	SumSq float64
}

func (s *Sums) Add(v float64) {
	s.N++
	s.Sum += v
	s.SumSq += float64(v * v)
}

func (s *Sums) AddBlock(avg float64, n int32, sumSq float64) {
	s.N += n
	s.Sum += float64(avg * float64(n))
	s.SumSq += sumSq
}

func (s Sums) Mean() float64 {
	return s.Sum / float64(s.N)
}

func (s Sums) Stdev() float64 {
	mean := s.Mean()
	return math.Sqrt(math.Max(0, s.SumSq/float64(s.N)-float64(mean*mean)))
}

func (s Sums) HalfWidth(z float64) float64 {
	return z * s.Stdev() / math.Sqrt(float64(s.N))
}

func (s Sums) Proto() *proto.RoundSums {
	return &proto.RoundSums{N: s.N, Sum: s.Sum, SumSq: s.SumSq}
}

// A finished run's metric as sums; empty for a metric that is not there.
func SumsOfMetric(metric *proto.DistributionMetrics) Sums {
	n := metric.GetAggregatorData().GetN()
	return Sums{N: n, Sum: float64(metric.GetAvg() * float64(n)), SumSq: metric.GetAggregatorData().GetSumSq()}
}

func SumsOf(p *proto.RoundSums) Sums {
	return Sums{N: p.GetN(), Sum: p.GetSum(), SumSq: p.GetSumSq()}
}
