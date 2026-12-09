package bulk

import (
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

func rankingBy(metric proto.PrecisionMetric, candidateCount int, topResults int) *bulkRanking {
	return newBulkRequestRanking(&proto.BulkSimRequest{Metric: metric, BaseRequest: &proto.RaidSimRequest{SimOptions: targetOptions}}, candidateCount, topResults)
}

func TestBulkRankingReadsItsMetricFromTheRaidOrTheFirstPlayer(t *testing.T) {
	values := func(value float64) *proto.DistributionMetrics {
		return &proto.DistributionMetrics{AllValues: []float64{value}}
	}
	result := &proto.RaidSimResult{RaidMetrics: &proto.RaidMetrics{
		Dps: values(1),
		Hps: values(2),
		Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{{
			Dps: values(10), Hps: values(20), Threat: values(3), Dtps: values(4), Tmi: values(5),
		}}}},
	}}
	for metric, want := range map[proto.PrecisionMetric]float64{
		proto.PrecisionMetric_PrecisionMetricDps:  1,
		proto.PrecisionMetric_PrecisionMetricHps:  2,
		proto.PrecisionMetric_PrecisionMetricTps:  3,
		proto.PrecisionMetric_PrecisionMetricDtps: 4,
		proto.PrecisionMetric_PrecisionMetricTmi:  5,
	} {
		if got := rankingBy(metric, 1, 1).Extract(0, result); !slices.Equal(got, []float64{want}) {
			t.Errorf("%s reads %v, want [%v]", metric, got, want)
		}
	}
}

// DTPS and TMI rank the lowest mean first, equal means by lane, and the other metrics the highest.
func TestBulkRankingRanksLowerValuesFirstForDtpsAndTmi(t *testing.T) {
	offsets := []float64{50, 1, 3, 3, 2}
	for metric, want := range map[proto.PrecisionMetric][]int32{
		proto.PrecisionMetric_PrecisionMetricDtps: {1, 4, 2, 3},
		proto.PrecisionMetric_PrecisionMetricTmi:  {1, 4, 2, 3},
		proto.PrecisionMetric_PrecisionMetricTps:  {2, 3, 4, 1},
		proto.PrecisionMetric_PrecisionMetricHps:  {2, 3, 4, 1},
	} {
		ranking := rankingBy(metric, 4, 4)
		runRanking(t, ranking, func(lane, round int32) []float64 { return steady(round, offsets[lane]) })
		if got := ranking.results(); !slices.Equal(got, want) {
			t.Errorf("%s ranks the rows %v, want %v", metric, got, want)
		}
	}
}

// By DTPS a candidate outside the shown rows leaves at the first look when it takes more than the cutoff by more than
// h(C) paired standard errors, and one that takes less than the cutoff by as much stays and takes its row.
func TestBulkRankingDropsACandidateThatTakesMoreByDtps(t *testing.T) {
	h := bulkRankingThreshold(3)
	// At 100 iterations the paired standard error is 10 / sqrt(100) = 1. trailing subtracts its gap, so a negative gap is
	// more damage taken.
	gaps := map[int32]float64{2: -(h + 0.01), 3: h + 0.01}
	ranking := rankingBy(proto.PrecisionMetric_PrecisionMetricDtps, 3, 1)
	decidedRounds := runRanking(t, ranking, func(lane, round int32) []float64 {
		switch lane {
		case 0:
			return steady(round, 100)
		case 1:
			return steady(round, 0)
		}
		return trailing(round, gaps[lane], 1)
	})
	if got := leftIn(decidedRounds, 2); got != 0 {
		t.Errorf("the candidate that takes more left in round %d, want 0", got)
	}
	if got := ranking.results(); !slices.Equal(got, []int32{3}) {
		t.Errorf("the shown row is %v, want the candidate that takes least, lane 3", got)
	}
}

// A run ranked by HPS reports the raid's healing in every row, none for a warrior that heals nothing, where every lane
// sims the same in every iteration: it ends at the result floor and names the metric in its result.
func TestBulkSimRanksByTheRequestsMetric(t *testing.T) {
	request := bulkSimWeaponRequest(6, 10, 0)
	request.Metric = proto.PrecisionMetric_PrecisionMetricHps
	result := runBulkRanking(request, bulkRankingCandidates(request), 3, 2, nil, simsignals.CreateSignals())
	if result.Error != nil {
		t.Fatalf("error %v", result.Error)
	}
	if result.Metric != proto.PrecisionMetric_PrecisionMetricHps {
		t.Errorf("the result names %s, want HPS", result.Metric)
	}
	if len(result.TopResults) != 3 {
		t.Fatalf("%d rows, want 3", len(result.TopResults))
	}
	for i, row := range append([]*proto.BulkGearResult{result.Baseline}, result.TopResults...) {
		if metrics := row.DpsMetrics; metrics.Avg != 0 || metrics.AggregatorData.N != BulkRankingResultFloorIterations {
			t.Errorf("row %d heals %v over %d iterations, want 0 over %d", i, metrics.Avg, metrics.AggregatorData.N, BulkRankingResultFloorIterations)
		}
	}
}
