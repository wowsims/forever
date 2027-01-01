package bulk

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

func scoreRequest(weights *proto.ScoreWeights, toBaseline bool) *proto.BulkSimRequest {
	request := metricRankingRequest(proto.PrecisionMetric_PrecisionMetricScore, toBaseline)
	request.ScoreWeights = weights
	return request
}

// Every metric's values by lane and round: a mean per lane with its own noise, DPS, HPS, TPS, DTPS and TMI in turn.
func noisyMetrics(means [][5]float64, spreadPct float64) func(lane, round int32) rounds.MetricValues {
	return func(lane, round int32) rounds.MetricValues {
		rng := rand.New(rand.NewPCG(uint64(lane), uint64(round)))
		var values rounds.MetricValues
		for index, mean := range means[lane] {
			values[index] = block(func(int) float64 { return mean * (1 + spreadPct/100*rng.NormFloat64()) })
		}
		return values
	}
}

func metricOf(t *testing.T, row *proto.BulkGearResult, metric proto.PrecisionMetric) *proto.BulkMetricResult {
	t.Helper()
	i := slices.IndexFunc(row.OtherMetrics, func(result *proto.BulkMetricResult) bool { return result.Metric == metric })
	if i < 0 {
		t.Fatalf("a row ranked on its Score carries no %v", metric)
	}
	return row.OtherMetrics[i]
}

// A row's Score is 1,000 plus 10 points per percent each weighted metric changes by, times its share of the weights, down
// for DTPS and TMI. It holds against the changes the row itself carries, also with rank_to_baseline, where a row's count
// differs from the baseline's.
func TestBulkRankingScoreIsTheWeightedSumOfTheChangesARowShows(t *testing.T) {
	means := [][5]float64{{500, 10, 1700, 540, 22}, {507, 10, 1720, 552, 23.3}, {505, 10, 1717, 520, 20}, {480, 10, 1600, 500, 15}}
	for _, toBaseline := range []bool{false, true} {
		// Shares of 10%, 75%, 10% and 5%.
		ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Dps: 2, Tps: 15, Dtps: 2, Tmi: 1}, toBaseline), 3, 3)
		runRankingBlocks(t, ranking, noisyMetrics(means, 4))
		result := bulkRankingResult(ranking, nil, []BulkSimCandidate{{Index: 0}, {Index: 1}, {Index: 2}}, 1, 1)
		if got := result.Baseline.DpsMetrics.Avg; math.Abs(got-1000) > 1e-6 {
			t.Errorf("to baseline %v: the baseline's Score is %v, want 1000", toBaseline, got)
		}
		var counts []int32
		for _, row := range result.TopResults {
			counts = append(counts, row.DpsMetrics.AggregatorData.N)
			want := 0.0
			for metric, share := range map[proto.PrecisionMetric]float64{
				proto.PrecisionMetric_PrecisionMetricDps: 0.1, proto.PrecisionMetric_PrecisionMetricTps: 0.75,
				proto.PrecisionMetric_PrecisionMetricDtps: -0.1, proto.PrecisionMetric_PrecisionMetricTmi: -0.05,
			} {
				want += 1000 * share * metricOf(t, row, metric).PairedDiffToBaseline / metricOf(t, result.Baseline, metric).Distribution.Avg
			}
			if math.Abs(row.PairedDiffToBaseline-want) > 1e-6 {
				t.Errorf("to baseline %v, candidate %d: a Score %v above the baseline's, want the %v its metrics add up to", toBaseline, row.CandidateIndex, row.PairedDiffToBaseline, want)
			}
			if row.PairedErrorToBaseline <= 0 {
				t.Errorf("to baseline %v, candidate %d: a Score without an error", toBaseline, row.CandidateIndex)
			}
		}
		// Candidate 0 has the most threat and candidate 1 the best Score.
		if got := result.TopResults[0].CandidateIndex; got != 1 {
			t.Errorf("to baseline %v: candidate %d ranks first, want 1", toBaseline, got)
		}
		if n := result.Baseline.DpsMetrics.AggregatorData.N; toBaseline && !slices.ContainsFunc(counts, func(count int32) bool { return count < n }) {
			t.Errorf("every row ran the baseline's %d iterations, so the rows prove nothing of a count of their own", n)
		}
	}
}

// With a Target ± the shown rows run until each one's own ± and the ± of its difference to the baseline are within the
// target's percent of 1,000. Independent lanes make the second √2 times the first, so the first alone would stop early.
func TestBulkRankingScoreMeetsTheTarget(t *testing.T) {
	means := [][5]float64{{500, 10, 1700, 540, 22}, {520, 10, 1770, 530, 21}, {480, 10, 1630, 550, 23}}
	request := scoreRequest(&proto.ScoreWeights{Tps: 1, Dtps: 1}, false)
	ranking := newRequestRanking(request, 2, 2)
	decidedRounds := runRankingBlocks(t, ranking, noisyMetrics(means, 4))
	target := request.BaseRequest.SimOptions.Precision.TargetErrorPct
	widest := func(result *proto.BulkSimResult) (own, paired float64) {
		for _, row := range result.TopResults {
			own = max(own, rounds.Z95*row.DpsMetrics.Stdev/math.Sqrt(float64(row.DpsMetrics.AggregatorData.N)))
			paired = max(paired, rounds.Z95*row.PairedErrorToBaseline)
		}
		return own, paired
	}
	own, paired := widest(bulkRankingResult(ranking, nil, make([]BulkSimCandidate, 2), 1, 1))
	if limit := target * 10; own > limit || paired > limit || paired < 1.2*own {
		t.Errorf("the rows end at ±%v of their own and ±%v against the baseline, want both within %v and the second the wider", own, paired, limit)
	}
	last := len(decidedRounds) - 1
	if ranking.iterations >= ranking.maxIterations || decidedRounds[last].errorPct > target || decidedRounds[last-1].errorPct <= target {
		t.Errorf("the run ends at %d iterations and ±%v%% after a round at ±%v%%, want its first round within %v%%",
			ranking.iterations, decidedRounds[last].errorPct, decidedRounds[last-1].errorPct, target)
	}
}

// A Score of one metric ranks as that metric, and each row differs from the baseline by the same percent.
func TestBulkRankingScoreOfOneMetricRanksAsTheMetric(t *testing.T) {
	means := [][5]float64{{500, 10, 1700, 540, 22}, {500, 10, 1700, 560, 22}, {500, 10, 1700, 520, 22}, {500, 10, 1700, 530, 22}}
	run := func(request *proto.BulkSimRequest) (order []int32, pcts []float64) {
		ranking := newRequestRanking(request, 3, 3)
		runRankingBlocks(t, ranking, noisyMetrics(means, 1))
		result := bulkRankingResult(ranking, nil, []BulkSimCandidate{{Index: 0}, {Index: 1}, {Index: 2}}, 1, 1)
		for _, row := range result.TopResults {
			order = append(order, row.CandidateIndex)
			pcts = append(pcts, row.PairedDiffToBaseline/result.Baseline.DpsMetrics.Avg*100)
		}
		return order, pcts
	}
	scored, scorePcts := run(scoreRequest(&proto.ScoreWeights{Dtps: 3}, false))
	ranked, pcts := run(metricRankingRequest(proto.PrecisionMetric_PrecisionMetricDtps, false))
	if !slices.Equal(scored, ranked) || !slices.Equal(ranked, []int32{1, 2, 0}) {
		t.Fatalf("the Score ranks %v and DTPS %v, want [1 2 0] from both", scored, ranked)
	}
	for i := range pcts {
		if math.Abs(scorePcts[i]+pcts[i]) > 0.15 {
			t.Errorf("row %d: a Score %v%% above the baseline where DTPS changes by %v%%", i, scorePcts[i], pcts[i])
		}
	}
}

// A weighted metric that averages 0 or less has no percent change, so the run ends at the first round with an error that
// names it, in memory and in a session, which closes. Without a weight the metric is not read.
func TestBulkRankingScoreNeedsAWeightedMetricAboveZero(t *testing.T) {
	means := [][5]float64{{500, 10, 1700, 540, -0.5}, {500, 10, 1720, 540, 1}}
	values := noisyMetrics(means, 1)
	ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Tps: 1, Tmi: 1}, false), 1, 1)
	decidedRounds := runRankingBlocks(t, ranking, values)
	if ranking.err == nil || !strings.Contains(ranking.err.Message, "TMI") || len(decidedRounds) != 1 || !slices.Equal(decidedRounds[0].decision.Leave, []int32{0, 1}) {
		t.Errorf("after %d rounds the error is %v, want one naming TMI after the first, with every lane gone", len(decidedRounds), ranking.err)
	}

	unweighted := newRequestRanking(scoreRequest(&proto.ScoreWeights{Tps: 1}, false), 1, 1)
	if runRankingBlocks(t, unweighted, values); unweighted.err != nil {
		t.Errorf("a metric without a weight ends the run: %v", unweighted.err)
	}

	request := sessionTestRequest()
	request.Candidates = request.Candidates[:1]
	request.RankingMetric, request.ScoreWeights = proto.PrecisionMetric_PrecisionMetricScore, &proto.ScoreWeights{Dtps: 1}
	if opened := BulkRankingOpen(&proto.BulkRankingOpenRequest{Session: "zero", Request: request, Workers: 1}); opened.Error != nil {
		t.Fatal(opened.Error.Message)
	}
	zeros := func(int32, int32) []float64 { return block(func(int) float64 { return 0 }) }
	answer := BulkRankingDecide(&proto.BulkRankingDecideRequest{Session: "zero", Blocks: []*proto.BulkRankingBlock{
		sessionBlock(request.RankingMetric, 0, zeros(0, 0)), sessionBlock(request.RankingMetric, 1, zeros(1, 0)),
	}})
	if answer.Error == nil || !strings.Contains(answer.Error.Message, "DTPS") || bulkRankingSessions.byID["zero"] != nil {
		t.Errorf("the session answers %v and is open: %v, want an error naming DTPS and a closed session", answer.Error, bulkRankingSessions.byID["zero"] != nil)
	}
}

func TestBulkSimRefusesAScoreWithoutUsableWeights(t *testing.T) {
	for name, weights := range map[string]*proto.ScoreWeights{"none": nil, "all 0": {}, "negative": {Tps: 2, Tmi: -1}, "not a number": {Tps: math.NaN()}} {
		request := sessionTestRequest()
		request.RankingMetric, request.ScoreWeights = proto.PrecisionMetric_PrecisionMetricScore, weights
		if validateBulkSimRequest(request) == "" {
			t.Errorf("%s: the request passes", name)
		}
	}
	request := sessionTestRequest()
	request.RankingMetric, request.ScoreWeights = proto.PrecisionMetric_PrecisionMetricScore, &proto.ScoreWeights{Tmi: 1}
	if err := validateBulkSimRequest(request); err != "" {
		t.Errorf("a weight on TMI alone: %s", err)
	}
}

// A lane keeps its weighted metrics' values beside the Score's, and a run that shows many rows holds no more values for it.
func TestBulkRankingScoreCountsTheValuesItsMetricsKeep(t *testing.T) {
	ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Dps: 1, Tps: 1, Dtps: 1, Tmi: 1}, false), 1000, 1000)
	if lanes := int64(1001); int64(ranking.maxIterations)*lanes*5 > BulkRankingMaxValues || ranking.maxIterations != 3100 {
		t.Errorf("1,000 shown rows run to %d iterations, want 3100", ranking.maxIterations)
	}
}
