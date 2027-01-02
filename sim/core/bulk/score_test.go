package bulk

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

func scoreRequest(weights *proto.ScoreWeights, toBaseline bool) *proto.BulkSimRequest {
	request := metricRankingRequest(proto.PrecisionMetric_PrecisionMetricScore, toBaseline)
	request.ScoreWeights = weights
	return request
}

// Every metric's values by lane and round: a mean per lane with its own noise, DPS, HPS, TPS, DTPS and TMI in turn, then
// the chance of death in percent, each iteration a death or none.
func noisyMetrics(means [][6]float64, spreadPct float64) func(lane, round int32) rounds.RankedValues {
	return func(lane, round int32) rounds.RankedValues {
		rng := rand.New(rand.NewPCG(uint64(lane), uint64(round)))
		var values rounds.RankedValues
		for index, mean := range means[lane] {
			if index == rounds.DeathIndex {
				values[index] = block(func(int) float64 { return core.TernaryFloat64(100*rng.Float64() < mean, 100, 0) })
				continue
			}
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
// for DTPS. A percentage point of TMI or of the chance of death counts as such a percent, down too. It holds against the
// changes the row itself carries, also with rank_to_baseline, where a row's count differs from the baseline's.
func TestBulkRankingScoreIsTheWeightedSumOfTheChangesARowShows(t *testing.T) {
	means := [][6]float64{{500, 10, 1700, 540, 22, 40}, {507, 10, 1720, 552, 23, 46}, {505, 10, 1717, 520, 20, 35}, {480, 10, 1600, 500, 15, 0}}
	for _, toBaseline := range []bool{false, true} {
		// Shares of 10%, 70%, 10%, 5% and 5%.
		ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Dps: 2, Tps: 14, Dtps: 2, Tmi: 1, Cod: 1}, toBaseline), 3, 3)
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
				proto.PrecisionMetric_PrecisionMetricDps: 0.1, proto.PrecisionMetric_PrecisionMetricTps: 0.7,
				proto.PrecisionMetric_PrecisionMetricDtps: -0.1,
			} {
				want += 1000 * share * metricOf(t, row, metric).PairedDiffToBaseline / metricOf(t, result.Baseline, metric).Distribution.Avg
			}
			for _, inPoints := range []proto.PrecisionMetric{proto.PrecisionMetric_PrecisionMetricTmi, proto.PrecisionMetric_PrecisionMetricCod} {
				want -= 10 * 0.05 * metricOf(t, row, inPoints).PairedDiffToBaseline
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
	means := [][6]float64{{500, 10, 1700, 540, 22, 0}, {520, 10, 1770, 530, 21, 0}, {480, 10, 1630, 550, 23, 0}}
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
	means := [][6]float64{{500, 10, 1700, 540, 22, 0}, {500, 10, 1700, 560, 22, 0}, {500, 10, 1700, 520, 22, 0}, {500, 10, 1700, 530, 22, 0}}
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
// names it, in memory and in a session, which closes. Without a weight the metric is not read. TMI and the chance of death
// need none, so a TMI below 0 and nobody dying count as they are.
func TestBulkRankingScoreNeedsAWeightedMetricAboveZero(t *testing.T) {
	means := [][6]float64{{500, 10, 1700, -0.5, -2, 0}, {500, 10, 1720, 1, -2, 0}}
	values := noisyMetrics(means, 1)
	ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Tps: 1, Dtps: 1}, false), 1, 1)
	decidedRounds := runRankingBlocks(t, ranking, values)
	if ranking.err == nil || !strings.Contains(ranking.err.Message, "DTPS") || len(decidedRounds) != 1 || !slices.Equal(decidedRounds[0].decision.Leave, []int32{0, 1}) {
		t.Errorf("after %d rounds the error is %v, want one naming DTPS after the first, with every lane gone", len(decidedRounds), ranking.err)
	}

	unweighted := newRequestRanking(scoreRequest(&proto.ScoreWeights{Tps: 2, Tmi: 1, Cod: 1}, false), 1, 1)
	runRankingBlocks(t, unweighted, values)
	if unweighted.err != nil {
		t.Fatalf("a metric without a weight, a TMI below 0 or a chance of death of 0 ends the run: %v", unweighted.err)
	}
	row := bulkRankingResult(unweighted, nil, make([]BulkSimCandidate, 1), 1, 1).TopResults[0]
	if want := 5 * 2000.0 / 1700; math.Abs(row.PairedDiffToBaseline-want) > 0.5 {
		t.Errorf("half the Score on a level TMI and no deaths: %v points, want about the %v of the threat alone", row.PairedDiffToBaseline, want)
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

// The first looks may have seen none of a rare death. A rival ahead on its damage alone by then does not drop a candidate
// that beats it once its deaths come.
func TestBulkRankingScoreKeepsACandidateWhileARivalsDeathsMayBeUnseen(t *testing.T) {
	means := [][6]float64{{500, 10, 1700, 540, 22, 0}, {518, 10, 1700, 540, 22, 4}, {500, 10, 1700, 540, 22, 0}}
	safe := slices.Clone(means)
	safe[1][rounds.DeathIndex] = 0
	values := func(lane, round int32) rounds.RankedValues {
		if round == 0 {
			return noisyMetrics(safe, 6)(lane, round)
		}
		return noisyMetrics(means, 6)(lane, round)
	}
	ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Dps: 2, Cod: 3}, false), 2, 1)
	runRankingBlocks(t, ranking, values)
	if got := ranking.results(); !slices.Equal(got, []int32{2}) {
		t.Errorf("lane %v ranks first, want 2, whose rival dies in 4%% of the fights after the first look", got)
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
	request.RankingMetric, request.ScoreWeights = proto.PrecisionMetric_PrecisionMetricScore, &proto.ScoreWeights{Cod: 1}
	if err := validateBulkSimRequest(request); err != "" {
		t.Errorf("a weight on the chance of death alone: %s", err)
	}
}

// A lane keeps its weighted metrics' values beside the Score's, and a run that shows many rows holds no more values for it.
func TestBulkRankingScoreCountsTheValuesItsMetricsKeep(t *testing.T) {
	ranking := newRequestRanking(scoreRequest(&proto.ScoreWeights{Dps: 1, Tps: 1, Dtps: 1, Tmi: 1, Cod: 1}, false), 1000, 1000)
	if lanes := int64(1001); int64(ranking.maxIterations)*lanes*6 > BulkRankingMaxValues || ranking.maxIterations != 2600 {
		t.Errorf("1,000 shown rows run to %d iterations, want 2600", ranking.maxIterations)
	}
}

// On the chance of death alone the fewest deaths rank first, and a Target ± of 0.2% asks for a ± of two percentage
// points, whatever the mean. Where nobody dies every row ties with the baseline at the result floor.
func TestBulkRankingOnTheChanceOfDeathMeetsItsTargetInPoints(t *testing.T) {
	metric := proto.PrecisionMetric_PrecisionMetricCod
	run := func(chances ...float64) (*bulkRanking, *proto.BulkSimResult) {
		means := make([][6]float64, len(chances))
		for lane, chance := range chances {
			means[lane][rounds.DeathIndex] = chance
		}
		rows := len(chances) - 1
		ranking := newRequestRanking(metricRankingRequest(metric, false), rows, rows)
		runRankingBlocks(t, ranking, noisyMetrics(means, 0))
		return ranking, bulkRankingResult(ranking, nil, []BulkSimCandidate{{Index: 0}, {Index: 1}, {Index: 2}}[:rows], 1, 1)
	}

	ranking, result := run(40, 50, 2, 30)
	var order []int32
	for _, row := range result.TopResults {
		order = append(order, row.CandidateIndex)
	}
	// A chance of 50% is the widest, at 50 points of spread: a ± of 2 points takes (1.96 * 50 / 2)² = 2,401 iterations.
	if !slices.Equal(order, []int32{1, 2, 0}) || ranking.iterations != 2500 || ranking.errorPct > 0.2 || ranking.errorPct < 0.19 {
		t.Errorf("rows %v at %d iterations and ±%v of the target, want [1 2 0] at 2500 within 0.2", order, ranking.iterations, ranking.errorPct)
	}

	ranking, result = run(0, 0, 0)
	if ranking.iterations != BulkRankingResultFloorIterations || result.TopResults[1].TieGroup != 1 || result.TopResults[1].PairedDiffToBaseline != 0 {
		t.Errorf("with no deaths the run ends at %d iterations, its last row in tie group %d, want %d and 1", ranking.iterations, result.TopResults[1].TieGroup, BulkRankingResultFloorIterations)
	}
}

// The noise of deaths counts as a tenth of itself: a Score on them alone may be off by 10 times the target, one in which
// nobody dies ends where its other metrics alone end, and every row says how far off it may be.
func TestBulkRankingScoreCountsTheNoiseOfDeathsAsATenth(t *testing.T) {
	run := func(chance float64, request *proto.BulkSimRequest) (*bulkRanking, *proto.BulkGearResult) {
		means := [][6]float64{{500, 10, 1700, 540, 22, chance}, {520, 10, 1770, 530, 21, chance}}
		ranking := newRequestRanking(request, 1, 1)
		runRankingBlocks(t, ranking, noisyMetrics(means, 8))
		return ranking, bulkRankingResult(ranking, nil, make([]BulkSimCandidate, 1), 1, 1).TopResults[0]
	}
	target := targetOptions.Precision.TargetErrorPct
	deathsOnly := &proto.ScoreWeights{Cod: 1}
	half := &proto.ScoreWeights{Dps: 1, Cod: 1}

	// 50 points of spread in each of the two rows, to ±2 points.
	all, allRow := run(50, scoreRequest(deathsOnly, false))
	if want := math.Pow(1.96*50*math.Sqrt2/2, 2); math.Abs(float64(all.iterations)-want) > 0.05*want || math.Abs(allRow.ScoreTargetErrorPct-10*target) > 1e-6 {
		t.Errorf("a Score on deaths alone ends at %d iterations for ±%v%%, want about %.0f for ±%v%%", all.iterations, allRow.ScoreTargetErrorPct, want, 10*target)
	}
	// At half the Score each, 8% of DPS and 50 points of deaths as 5: √(4² + 2.5²)% to meet the target by.
	mixed, mixedRow := run(50, scoreRequest(half, false))
	if want := math.Pow(1.96*math.Hypot(4, 2.5)*math.Sqrt2/0.2, 2); math.Abs(float64(mixed.iterations)-want) > 0.1*want || mixed.errorPct > target {
		t.Errorf("half a Score on deaths ends at %d iterations and ±%v%%, want about %.0f within ±%v%%", mixed.iterations, mixed.errorPct, want, target)
	}
	if own := rounds.Z95 * mixedRow.PairedErrorToBaseline / 10; own > mixedRow.ScoreTargetErrorPct || own < 0.9*mixedRow.ScoreTargetErrorPct {
		t.Errorf("the row ends at ±%v%% and may be ±%v%% off, want it just within", own, mixedRow.ScoreTargetErrorPct)
	}
	safe, safeRow := run(0, scoreRequest(half, false))
	if want := math.Pow(1.96*4*math.Sqrt2/0.2, 2); math.Abs(float64(safe.iterations)-want) > 0.1*want || safeRow.ScoreTargetErrorPct != target {
		t.Errorf("with no deaths the Score ends at %d iterations for ±%v%%, want about %.0f for ±%v%%", safe.iterations, safeRow.ScoreTargetErrorPct, want, target)
	}
}
