package bulk

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// One lane's block of BulkRaceBlockIterations values at round `round`.
type raceValues func(lane, round int32) []float64

type raceRound struct {
	live         []int32
	decision     rounds.Decision
	stage        proto.BulkSimStage
	ceilingDrops int32 // The ceiling's drops up to this round, this round's included.
	errorPct     float64
}

// Steps the rule over the values until it ends, as the ledger would, and returns every round.
func runRace(t *testing.T, race *bulkRace, values raceValues) []raceRound {
	t.Helper()
	live := make([]int32, race.candidates+1)
	for i := range live {
		live[i] = int32(i)
	}
	var steps []raceRound
	for round := int32(0); len(live) > 0; round++ {
		if round > race.maxIterations/BulkRaceBlockIterations {
			t.Fatalf("the race ran past its cap of %d iterations", race.maxIterations)
		}
		blocks := make([][]float64, len(live))
		for i, lane := range live {
			blocks[i] = values(lane, round)
		}
		decision := race.Step(round, slices.Clone(live), blocks)
		steps = append(steps, raceRound{live: slices.Clone(live), decision: decision, stage: race.stage, ceilingDrops: race.ceilingDrops, errorPct: race.errorPct})
		live = slices.DeleteFunc(live, func(lane int32) bool { return slices.Contains(decision.Leave, lane) })
		if decision.End {
			break
		}
	}
	return steps
}

// The round a lane leaves in, or -1.
func leftIn(steps []raceRound, lane int32) int {
	for round, step := range steps {
		if slices.Contains(step.decision.Leave, lane) {
			return round
		}
	}
	return -1
}

func block(value func(i int) float64) []float64 {
	values := make([]float64, BulkRaceBlockIterations)
	for i := range values {
		values[i] = value(i)
	}
	return values
}

// Values that trail steady(round, 0) by a paired difference of mean `gap` and standard deviation 10: alternate
// iterations sit 10 above and below the gap. Two lanes of opposite `phase` differ by twice the swing.
func trailing(round int32, gap float64, phase float64) []float64 {
	return block(func(i int) float64 {
		swing := 10 * phase
		if i%2 == 1 {
			swing = -swing
		}
		return 1000 + float64(round) - gap - swing
	})
}

func steady(round int32, offset float64) []float64 {
	return block(func(int) float64 { return 1000 + float64(round) + offset })
}

func TestBulkRaceThresholdAddsTheGuardToTheCullMultiplier(t *testing.T) {
	for _, tc := range []struct {
		candidates int32
		want       float64
	}{{2, 2.809188}, {10, 2.809188}, {100, 3.6}, {1000, 4.206811}, {5000, 4.571886}} {
		if got := bulkRaceThreshold(tc.candidates); got != tc.want {
			t.Errorf("h(%d) = %v, want %v", tc.candidates, got, tc.want)
		}
	}
}

func TestBulkRaceCapHoldsTheShownRowsUnderTheValueLimitInWholeBlocks(t *testing.T) {
	for _, tc := range []struct {
		candidates int32
		shown      int
		want       int32
	}{{1000, 5, 40000}, {1000, 1000, 15900}, {5000, 5000, 3100}, {100000, 100000, 1000}, {0, 0, 40000}} {
		if got := bulkRaceMaxIterations(tc.candidates, tc.shown); got != tc.want {
			t.Errorf("cap for %d candidates showing %d = %d, want %d", tc.candidates, tc.shown, got, tc.want)
		}
	}
}

// A request at the UI's default Target ±.
var defaultTarget = &proto.SimOptions{Precision: &proto.SimPrecision{TargetErrorPct: rounds.DefaultTargetErrorPct}}

// Each lane's mean is the fold of all its values in order, and the shown rows rank by mean, equal means by lane.
func TestBulkRaceRanksByMeanAndEqualMeansByLane(t *testing.T) {
	race := newBulkRace(4, 4, defaultTarget)
	offsets := []float64{-50, 1, 3, 3, 2}
	runRace(t, race, func(lane, round int32) []float64 { return steady(round, offsets[lane]) })
	if got, want := race.results(), []int32{2, 3, 4, 1}; !slices.Equal(got, want) {
		t.Fatalf("rows %v, want %v", got, want)
	}
	var sums rounds.Sums
	for round := range race.lanes[2].blocks {
		for _, value := range steady(int32(round), 3) {
			sums.Add(value)
		}
	}
	if race.lanes[2].sums != sums {
		t.Fatalf("lane 2 folded to %+v, want %+v", race.lanes[2].sums, sums)
	}
}

// From the first look a candidate outside the shown rows leaves when it trails the cutoff by more than h(C) paired
// standard errors, and stays within it.
func TestBulkRaceDropsACandidatePastTheThresholdAtTheFirstLook(t *testing.T) {
	h := bulkRaceThreshold(3)
	// At 100 iterations the paired standard error is 10 / sqrt(100) = 1, so a gap of h(C) sits on the threshold.
	gaps := map[int32]float64{2: h + 0.01, 3: h - 0.01}
	steps := runRace(t, newBulkRace(3, 1, defaultTarget), func(lane, round int32) []float64 {
		switch lane {
		case 0:
			return steady(round, -100)
		case 1:
			return steady(round, 0)
		}
		return trailing(round, gaps[lane], 1)
	})
	if got := leftIn(steps, 2); got != 0 {
		t.Errorf("the candidate past the threshold left in round %d, want 0", got)
	}
	if got := leftIn(steps, 3); got == 0 {
		t.Errorf("the candidate within the threshold left at the first look")
	}
}

// With no spread in the paired difference, a candidate behind the cutoff by the same amount in every iteration leaves
// at the first look, and one that sims the same as the cutoff stays until the result floor, where it leaves as a
// duplicate of a shown row.
func TestBulkRaceDropsAConstantGapAtOnceAndADuplicateAtTheResultFloor(t *testing.T) {
	offsets := []float64{-100, 0, -0.001, 0}
	steps := runRace(t, newBulkRace(3, 1, defaultTarget), func(lane, round int32) []float64 { return steady(round, offsets[lane]) })
	if got := leftIn(steps, 2); got != 0 {
		t.Errorf("the candidate behind by a constant left in round %d, want 0", got)
	}
	if got, want := leftIn(steps, 3), BulkRaceResultFloor/BulkRaceBlockIterations-1; got != want {
		t.Errorf("the duplicate of the cutoff left in round %d, want %d", got, want)
	}
}

// Two lanes with the same values take the same decision in the same round.
func TestBulkRaceDecidesIdenticalLanesAlike(t *testing.T) {
	gaps := map[int32]float64{2: 4, 3: 4, 4: 0.5, 5: 0.5}
	steps := runRace(t, newBulkRace(5, 1, defaultTarget), func(lane, round int32) []float64 {
		switch lane {
		case 0:
			return steady(round, -100)
		case 1:
			return steady(round, 0)
		}
		return trailing(round, gaps[lane], 1)
	})
	for _, pair := range [][2]int32{{2, 3}, {4, 5}} {
		if a, b := leftIn(steps, pair[0]), leftIn(steps, pair[1]); a != b {
			t.Errorf("identical lanes %d and %d left in rounds %d and %d", pair[0], pair[1], a, b)
		}
	}
}

// Past the tests the live candidates are held to L(n) = max(shown + max(shown, 5), ceil(C·100/n)), and the first look,
// where L(n) is C, drops none by the ceiling.
func TestBulkRaceHoldsTheLiveCandidatesUnderTheCeiling(t *testing.T) {
	const candidates = 1000
	rng := rand.New(rand.NewPCG(7, 11))
	noise := make([][]float64, candidates+1)
	for lane := range noise {
		noise[lane] = make([]float64, 20*BulkRaceBlockIterations)
		for i := range noise[lane] {
			noise[lane][i] = 10 * rng.NormFloat64()
		}
	}
	race := newBulkRace(candidates, 5, defaultTarget)
	steps := runRace(t, race, func(lane, round int32) []float64 {
		if lane == 0 {
			return steady(round, -100)
		}
		return block(func(i int) float64 {
			return 1000 + float64(lane)*0.0001 + noise[lane][(int(round)*BulkRaceBlockIterations+i)%len(noise[lane])]
		})
	})
	if race.ceilingDrops == 0 {
		t.Fatalf("the ceiling dropped no candidate")
	}
	for round, step := range steps[:10] {
		n := int64(round+1) * BulkRaceBlockIterations
		left := int64(len(step.live) - 1 - len(step.decision.Leave))
		if slices.Contains(step.decision.Leave, 0) {
			left++
		}
		if ceiling := bulkRaceCeiling(candidates, 5, n); left > ceiling {
			t.Errorf("round %d: %d candidates live, over the ceiling of %d", round, left, ceiling)
		}
	}
	if got := steps[0].ceilingDrops; got != 0 {
		t.Errorf("the first look dropped %d candidates by the ceiling, want none", got)
	}
}

// Once only shown rows run, they and the baseline leave together in the first round from the result floor where every
// adjacent pair of shown rows is settled, or at the cap: one pair that stays unsettled holds every row.
func TestBulkRaceFinishesTheShownRowsTogether(t *testing.T) {
	// Row 1 leads row 2 by 5 ± 10 per iteration, settled at 1,000 iterations. Row 3 trails row 2 by 5 ± 20, settled
	// too, or by 2.05 ± 140: a gap past the tie margin of 0.2 % of 1,000, 2.0, that only clears past 40,000 iterations.
	for _, tc := range []struct {
		name     string
		row3     func(round int32) []float64
		wantLast int
	}{
		{"settled", func(round int32) []float64 { return trailing(round, 5, -1) }, BulkRaceResultFloor/BulkRaceBlockIterations - 1},
		{"just outside the tie margin", func(int32) []float64 { return swinging(-2.05, -1, 70) }, BulkRaceMaxIterations/BulkRaceBlockIterations - 1},
	} {
		race := newBulkRace(3, 3, defaultTarget)
		steps := runRace(t, race, func(lane, round int32) []float64 {
			switch lane {
			case 0:
				return steady(round, -100)
			case 1:
				if tc.wantLast > BulkRaceResultFloor/BulkRaceBlockIterations {
					return swinging(40, 1, 10)
				}
				return steady(round, 5)
			case 2:
				if tc.wantLast > BulkRaceResultFloor/BulkRaceBlockIterations {
					return swinging(0, 1, 70)
				}
				return trailing(round, 0, 1)
			}
			return tc.row3(round)
		})
		if last := len(steps) - 1; last != tc.wantLast || !steps[last].decision.End || !slices.Equal(steps[last].decision.Leave, []int32{0, 1, 2, 3}) {
			t.Errorf("%s: the run ended in round %d with %+v, want every lane to leave in round %d", tc.name, last, steps[last].decision, tc.wantLast)
		}
		for _, lane := range []int32{1, 2, 3} {
			if n := race.lanes[lane].sums.N; n != race.lanes[0].sums.N {
				t.Errorf("%s: row %d ran %d iterations, the baseline %d", tc.name, lane, n, race.lanes[0].sums.N)
			}
		}
	}
}

// Two rows whose whole paired difference lies within the precision the run asks for are equal at that precision: the
// pair ties and the rows leave, with a Target ± or, with a count, at the UI's default target. Until it ties,
// the projection is the count its tie is projected at, from the pair's spread. The session decides the same.
func TestBulkRaceTiesAPairWithinThePrecision(t *testing.T) {
	// Row 1 leads row 2 by 0.4 ± 20 per iteration. Its order clears past 22,500 iterations; within the margin of 0.2 % of
	// 1,000, 2.0, it ties once 0.4 + 3 · 20 / sqrt(n) is at most 2.0, at 1,407 iterations, the round of 1,500.
	values := func(lane, _ int32) []float64 {
		return [][]float64{swinging(-100, 1, 10), swinging(0.4, 1, 10), swinging(0, -1, 10)}[lane]
	}
	for _, options := range []*proto.SimOptions{{Iterations: 1000}, {Precision: &proto.SimPrecision{TargetErrorPct: 0.2}}} {
		race := newBulkRace(2, 2, options)
		steps := runRace(t, race, values)
		if got := int32(len(steps)) * BulkRaceBlockIterations; got != 1500 {
			t.Errorf("%v: the rows finished at %d iterations, want the tie at 1,500", options, got)
		}
		if pair := race.pairs[0]; !pair.tie || pair.clear {
			t.Errorf("%v: the pair ended %+v, want a tie with its order unclear", options, pair)
		}
		for round, step := range steps[:len(steps)-1] {
			if step.decision.Projected != 3*1500 {
				t.Errorf("%v: round %d projects %d, want every lane to the tie, %d", options, round, step.decision.Projected, 3*1500)
			}
		}
	}

	request := bulkSimTestRequest(100, 2)
	decisions, _, _ := runSession(t, "tie", request, values)
	steps := runRace(t, newBulkRace(2, 2, request.BaseRequest.SimOptions), values)
	if len(decisions) != len(steps) {
		t.Fatalf("the session ran %d rounds, the rule %d", len(decisions), len(steps))
	}
	for round, step := range steps {
		if d := decisions[round]; !slices.Equal(d.Leave, step.decision.Leave) || d.End != step.decision.End || d.Projected != step.decision.Projected {
			t.Errorf("round %d: the session decided %+v, the rule %+v", round, d, step.decision)
		}
	}
}

// A pair tied within the precision shows as tied however far its gap is past Z95 paired standard errors: the upper row
// leads the lower by 0.8 ± 10 per iteration, which at the result floor is 2.5 paired standard errors, inside 3.0 with
// the whole difference within the margin of 2.0. The rule's result and the session's carry the tie on the pair's upper
// row, first or not; a clear pair carries none.
func TestBulkRaceResultCarriesATieInsideTheSettleBand(t *testing.T) {
	baseline := swinging(-100, 1, 10)
	for _, tc := range []struct {
		name  string
		lanes [][]float64
		tied  []bool
	}{
		{"tied past Z95", [][]float64{baseline, swinging(0.8, 1, 5), swinging(0, -1, 5)}, []bool{true, false}},
		{"clear", [][]float64{baseline, swinging(5, 1, 5), swinging(0, -1, 5)}, []bool{false, false}},
		{"tied below the first row", [][]float64{baseline, swinging(20, 1, 5), swinging(0.8, 1, 5), swinging(0, -1, 5)}, []bool{false, true, false}},
	} {
		values := func(lane, _ int32) []float64 { return tc.lanes[lane] }
		candidates := len(tc.lanes) - 1
		request := bulkSimTestRequest(100, candidates)
		race := newBulkRace(int32(candidates), candidates, request.BaseRequest.SimOptions)
		runRace(t, race, values)
		want := bulkRaceResult(race, GetBulkSimBaselineGear(request), bulkSimCandidates(request), 101, 1)
		_, _, got := runSession(t, tc.name, request, values)
		for source, result := range map[string]*proto.BulkSimResult{"rule": want, "session": got} {
			if len(result.TopResults) != len(tc.tied) {
				t.Fatalf("%s, %s: %d rows, want %d", tc.name, source, len(result.TopResults), len(tc.tied))
			}
			for i, row := range result.TopResults {
				if row.TiedWithNextResult != tc.tied[i] {
					t.Errorf("%s, %s: row %d tied %v, want %v", tc.name, source, i, row.TiedWithNextResult, tc.tied[i])
				}
				if !tc.tied[i] {
					continue
				}
				gap := row.DpsMetrics.Avg - result.TopResults[i+1].DpsMetrics.Avg
				if z := gap / row.PairedErrorToNextResult; z <= rounds.Z95 || z >= BulkRaceSettleZ {
					t.Errorf("%s, %s: the gap is %v paired standard errors, want it between Z95 and the settle z", tc.name, source, z)
				}
			}
		}
	}
}

// Shown rows that share most of their noise rank by mean over the same iterations, so the order the rule settled is the
// order they are shown in, whatever the noise of a row's own mean.
func TestBulkRaceShowsTheRowsInTheirSettledOrder(t *testing.T) {
	const runs = 100
	offsets := []float64{-10, 0.8, 0, -0.8}
	for seed := range uint64(runs) {
		rng := rand.New(rand.NewPCG(seed, 99))
		shared := make([]float64, BulkRaceMaxIterations)
		own := make([][]float64, len(offsets))
		for i := range shared {
			shared[i] = 1000 + 50*rng.NormFloat64()
		}
		for lane := range own {
			own[lane] = make([]float64, BulkRaceMaxIterations)
			for i := range own[lane] {
				own[lane][i] = 5 * rng.NormFloat64()
			}
		}
		race := newBulkRace(3, 3, defaultTarget)
		runRace(t, race, func(lane, round int32) []float64 {
			return block(func(i int) float64 {
				j := int(round)*BulkRaceBlockIterations + i
				return shared[j] + offsets[lane] + own[lane][j]
			})
		})
		rows := race.results()
		for i := 1; i < len(rows); i++ {
			d := race.paired(rows[i-1], rows[i])
			if race.lanes[rows[i]].sums.N != race.lanes[rows[i-1]].sums.N || d.Mean() <= 0 {
				t.Fatalf("seed %d: row %d shows above row %d, which leads it by %v over the iterations both ran", seed, rows[i-1], rows[i], d.Mean())
			}
			if pair := race.pairs[i-1]; race.iterations < race.maxIterations && !pair.settled() {
				t.Fatalf("seed %d: rows %d and %d left with their order neither clear nor tied", seed, rows[i-1], rows[i])
			}
		}
	}
}

// The stage is Race while a candidate outside the shown rows runs, Finalist after.
func TestBulkRaceReportsTheRaceStageUntilOnlyShownRowsRun(t *testing.T) {
	gaps := map[int32]float64{2: 2, 3: 0.3}
	race := newBulkRace(3, 1, defaultTarget)
	steps := runRace(t, race, func(lane, round int32) []float64 {
		switch lane {
		case 0:
			return steady(round, -100)
		case 1:
			return steady(round, 0)
		}
		return trailing(round, gaps[lane], 1)
	})
	ended := max(leftIn(steps, 2), leftIn(steps, 3))
	for round, step := range steps {
		want := proto.BulkSimStage_BulkSimStageRace
		if round >= ended {
			want = proto.BulkSimStage_BulkSimStageFinalist
		}
		if step.stage != want {
			t.Fatalf("round %d reports %v, want %v", round, step.stage, want)
		}
	}
	if race.race.iterations != int32(ended+1)*BulkRaceBlockIterations {
		t.Errorf("the race part ended at %d iterations, want %d", race.race.iterations, (ended+1)*BulkRaceBlockIterations)
	}
}

// At the cap every live lane leaves and the run ends, the shown rows as they stand.
func TestBulkRaceEndsEveryLaneAtTheCap(t *testing.T) {
	race := newBulkRace(2, 2, defaultTarget)
	steps := runRace(t, race, func(lane, round int32) []float64 {
		if lane == 0 {
			return steady(round, -100)
		}
		// A gap of 2.05 ± 140: past the tie margin, and clear only past 40,000 iterations.
		return swinging(-2.05*float64(lane-1), float64(3-2*lane), 70)
	})
	last := steps[len(steps)-1]
	if !last.decision.End || !slices.Equal(last.decision.Leave, []int32{0, 1, 2}) {
		t.Fatalf("the last round decided %+v, want every lane to leave and the run to end", last.decision)
	}
	if got := int32(len(steps)) * BulkRaceBlockIterations; got != race.maxIterations {
		t.Errorf("the run ended at %d iterations, want the cap %d", got, race.maxIterations)
	}
	if got := race.results(); len(got) != 2 {
		t.Errorf("rows %v, want both candidates", got)
	}
}

// With no candidate the baseline runs alone to the single sim's rule: a Target ± from the result floor, a count when
// the request sets one.
func TestBulkRaceRunsALoneBaselineToTheSingleSimsRule(t *testing.T) {
	for _, tc := range []struct {
		options *proto.SimOptions
		want    int32
	}{{defaultTarget, BulkRaceResultFloor}, {&proto.SimOptions{Iterations: 2450}, 2500}} {
		race := newBulkRace(0, 0, tc.options)
		steps := runRace(t, race, func(_, round int32) []float64 { return steady(round, 0) })
		if got := int32(len(steps)) * BulkRaceBlockIterations; got != tc.want {
			t.Errorf("%v: the baseline ran %d iterations, want %d", tc.options, got, tc.want)
		}
		if got := steps[0].decision.Projected; got != int64(tc.want) {
			t.Errorf("%v: the first projection is %d, want %d", tc.options, got, tc.want)
		}
	}
}

// Values around 1000 + offset that swing `amplitude` either way on alternate iterations, with no drift from round to
// round, so a lane's ± falls as the single sim's does with the iterations alone.
func swinging(offset, phase, amplitude float64) []float64 {
	return block(func(i int) float64 {
		swing := amplitude * phase
		if i%2 == 1 {
			swing = -swing
		}
		return 1000 + offset + swing
	})
}

// With a Target ± the finalist part carries the widest ± of the shown rows and the baseline, narrowing to the result's;
// the race part and a run with a count carry none.
func TestBulkRaceCarriesTheFinalistPartsWidestError(t *testing.T) {
	values := func(lane, _ int32) []float64 {
		// Lane 3 trails lane 1 by 1 ± 20 and leaves after about 3,200 iterations; lane 2 trails by 55 and leaves at once.
		return [][]float64{swinging(-100, 1, 10), swinging(5, 1, 10), swinging(-50, 1, 10), swinging(4, -1, 10)}[lane]
	}
	const target = 0.03
	request := bulkSimTestRequest(100, 3)
	for _, options := range []*proto.SimOptions{{Precision: &proto.SimPrecision{TargetErrorPct: target}}, {Iterations: 2000}} {
		race := newBulkRace(3, 1, options)
		steps := runRace(t, race, values)
		last := len(steps) - 1
		racing, previous := 0, math.Inf(1)
		for round, step := range steps {
			if step.stage == proto.BulkSimStage_BulkSimStageRace {
				racing++
			}
			if step.stage == proto.BulkSimStage_BulkSimStageRace || options.Precision == nil {
				if step.errorPct != 0 {
					t.Fatalf("%v, round %d in stage %v: ± %v, want none", options, round, step.stage, step.errorPct)
				}
				continue
			}
			if step.errorPct <= 0 || step.errorPct > previous || (round < last && (round+1)*BulkRaceBlockIterations >= BulkRaceResultFloor && step.errorPct <= target) {
				t.Fatalf("%v, round %d: ± %v after %v, want one that narrows and stays over the target %v until the end", options, round, step.errorPct, previous, target)
			}
			previous = step.errorPct
		}
		if racing == 0 {
			t.Fatalf("%v: no round in the race part, so the check above proves little", options)
		}
		if options.Precision == nil {
			continue
		}
		result := bulkRaceResult(race, GetBulkSimBaselineGear(request), bulkSimCandidates(request), 101, 1)
		if observed := result.StageMetrics[len(result.StageMetrics)-1].ObservedErrorPct; steps[last].errorPct != observed {
			t.Errorf("%v: the run ends at ± %v, the result's widest ± is %v", options, steps[last].errorPct, observed)
		}
	}
}

// Settled rows go on with the baseline until every one of them meets the request's Target ±, and leave in the first
// round that holds it; a request with a count runs them to it. While a pair is unsettled the projection is every lane
// at the cap.
func TestBulkRaceFinishesTheShownRowsAtTheSingleSimsPrecision(t *testing.T) {
	values := func(lane, _ int32) []float64 {
		return [][]float64{swinging(-100, 1, 10), swinging(5, 1, 10), swinging(0, -1, 10)}[lane]
	}
	const target = 0.03
	race := newBulkRace(2, 2, &proto.SimOptions{Precision: &proto.SimPrecision{TargetErrorPct: target}})
	steps := runRace(t, race, values)
	end := int32(len(steps)) * BulkRaceBlockIterations
	// The first round from the result floor where every lane's own ± is within the target, by the single sim's sums.
	want := int32(0)
	for n := int32(BulkRaceResultFloor); want == 0; n += BulkRaceBlockIterations {
		met := true
		for lane := range int32(3) {
			var sums rounds.Sums
			for round := range n / BulkRaceBlockIterations {
				for _, value := range values(lane, round) {
					sums.Add(value)
				}
			}
			met = met && rounds.ErrorPct(sums) <= target
		}
		if met {
			want = n
		}
	}
	if want <= BulkRaceResultFloor || end != want {
		t.Fatalf("the rows finished at %d iterations, want %d, past the result floor", end, want)
	}
	if got := steps[0].decision.Projected; got != 3*int64(race.maxIterations) {
		t.Errorf("the projection while the rows are unsettled is %d, want every lane at the cap, %d", got, 3*race.maxIterations)
	}
	if got := steps[len(steps)-2].decision.Projected; got >= 3*int64(race.maxIterations) || got < race.spent-3*BulkRaceBlockIterations {
		t.Errorf("the projection once the rows settled is %d, want the single sim's, under the cap", got)
	}

	counted := newBulkRace(2, 2, &proto.SimOptions{Iterations: 3333})
	if got := int32(len(runRace(t, counted, values))) * BulkRaceBlockIterations; got != 3400 {
		t.Errorf("with a count of 3,333 the rows finished at %d iterations, want 3,400", got)
	}
}

// The chance that a seeded Gaussian walk, one standard normal draw per look, crosses a boundary of `z` standard errors
// at any look from `first` to `last`, by its largest standardized sum, one-sided and two-sided.
func walkCrossingRates(walks int, first, last int, bounds []float64) (oneSided, twoSided []int) {
	rng := rand.New(rand.NewPCG(2026, 1130))
	oneSided, twoSided = make([]int, len(bounds)), make([]int, len(bounds))
	for range walks {
		var sum, highest, widest float64
		for look := 1; look <= last; look++ {
			sum += rng.NormFloat64()
			if look < first {
				continue
			}
			z := sum / math.Sqrt(float64(look))
			highest = max(highest, z)
			widest = max(widest, math.Abs(z))
		}
		for i, bound := range bounds {
			if highest > bound {
				oneSided[i]++
			}
			if widest > bound {
				twoSided[i]++
			}
		}
	}
	return oneSided, twoSided
}

// Watched after every block from the first look to BulkRaceMaxIterations, h(C) drops a candidate against a rival that
// is no better at most α(C) = 2·(1 − Φ(m(C))) of the time.
func TestBulkRaceLookGuardHoldsTheCullErrorOverEveryLook(t *testing.T) {
	const walks = 200000
	sizes := []int32{10, 100, 1000}
	bounds := make([]float64, len(sizes))
	for i, size := range sizes {
		bounds[i] = bulkRaceThreshold(size)
	}
	looks := BulkRaceMaxIterations / BulkRaceBlockIterations
	crossed, _ := walkCrossingRates(walks, BulkRaceFloorIterations/BulkRaceBlockIterations, looks, bounds)
	for i, size := range sizes {
		m := bounds[i] - BulkRaceLookGuard
		alpha := math.Erfc(m / math.Sqrt2)
		rate := float64(crossed[i]) / walks
		t.Logf("C %d: h %.6f, crossing rate %.5f, allowed %.5f", size, bounds[i], rate, alpha)
		if rate > alpha {
			t.Errorf("C %d: h %.6f is crossed in %.5f of walks, over the %.5f allowed", size, bounds[i], rate, alpha)
		}
	}
}

// Watched after every block from the result floor to BulkRaceMaxIterations, a pair of shown rows with no true gap is
// called settled at most 5 % of the time.
func TestBulkRaceSettleZHoldsTheOrderErrorOverEveryLook(t *testing.T) {
	const walks = 200000
	_, crossed := walkCrossingRates(walks, BulkRaceResultFloor/BulkRaceBlockIterations, BulkRaceMaxIterations/BulkRaceBlockIterations, []float64{BulkRaceSettleZ})
	rate := float64(crossed[0]) / walks
	t.Logf("settle z %.2f: two-sided crossing rate %.5f", BulkRaceSettleZ, rate)
	if rate > 0.05 {
		t.Errorf("a settle z of %.2f is crossed in %.5f of walks, over 0.05", BulkRaceSettleZ, rate)
	}
}
