package bulk

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
)

// The race's walk tests (race_test.go) hold BulkRaceLookGuard and BulkRaceSettleZ to their stated error rates at
// these block and look sizes.
const (
	BulkRaceBlockIterations = rounds.BlockIterations
	BulkRaceFloorIterations = 100                    // The first look.
	BulkRaceResultFloor     = rounds.FloorIterations // No shown row and no baseline stops before this, except at the cap.
	BulkRaceMaxIterations   = 40000                  // The cap per lane.
	BulkRaceShownIterations = 10000                  // What the estimate counts per shown row, a typical stop: rows end where their order is clear or tied and their ± meets the target, or at the cap when a pair sits just outside the tie margin, which no constant counts. Also the horizon the race part projects to.
	BulkRaceLookGuard       = 0.9                    // Standard errors added to the cull multiplier, for the look after every block.
	BulkRaceSettleZ         = 3.0                    // Two shown rows are in settled order past this many paired standard errors.
	BulkRaceMaxValues       = 16000000               // The values the shown rows and the baseline may hold, through the cap; past 16,000 lanes the result floor holds the cap above it.
)

type raceLaneState int8

const (
	raceLaneLive raceLaneState = iota
	raceLaneDropped
	raceLaneFinished
)

type raceLane struct {
	blocks [][]float64 // Per-iteration raid DPS by block, kept while the lane runs or is shown.
	sums   rounds.Sums // Over every value, in iteration order.
	state  raceLaneState
}

// Batch's rule. Lane 0 is the baseline and lanes 1..C the candidates, all at the same seeds, and each round folds one
// block of every live lane. After the first look a candidate that cannot reach the shown rows leaves, at a threshold
// that pays for the look after every block, and the live field is held under a ceiling; once only shown rows run, they
// and the baseline run on together until every adjacent pair of them is in settled order or tied within the
// precision the run asks for, and every one of them meets the single sim's precision, so every shown row ends at the same count and ranks by mean over the same iterations. Every decision
// reads the values alone, so the rule decides the same on any worker count and platform.
type bulkRace struct {
	candidates     int32
	shown          int
	threshold      float64 // h(C), in paired standard errors.
	maxIterations  int32   // Per lane.
	finish         raceFinish
	lanes          []raceLane
	iterations     int32 // Every live lane's.
	spent          int64 // Every stepped block's iterations.
	held, peakHeld int64 // Values kept.
	fixed          bool  // No candidate outside the shown rows is live, so the shown rows are final.
	shownLanes     []int32
	stage          proto.BulkSimStage
	testDrops      int32
	duplicateDrops int32
	ceilingDrops   int32
	settledAt      int32             // The count at the first round from the result floor where the shown order was settled.
	pairs          []racePair        // The shown rows' adjacent pairs as the last round left them.
	race           raceStageSnapshot // At the round the race part ended, when there was one.
	errorPct       float64           // In the finalist part with a Target ±, the widest ± among the shown rows and the baseline at the last round; 0 otherwise.
	raceEndedAt    time.Time         // When the race part ended, for the result's stage durations; no decision reads it.
}

type raceStageSnapshot struct {
	iterations  int32
	shown       int32
	baselineAvg float64
	bestAvg     float64
}

// The single sim's precision rule, which the shown rows and the baseline meet before they finish: with Target ± each
// one's 95 % ± is at most the target percent of its mean, with a count each runs at least that many iterations.
type raceFinish struct {
	targetPct  float64 // 0 with a count.
	iterations int32   // Whole blocks, at most the cap; 0 with Target ±.
}

// Why a request's setting cannot finish the race: a precision whose target cannot run, or no precision and no count.
// Empty for one that can.
func bulkSimFinishError(options *proto.SimOptions) string {
	if core.SimTargeted(options) {
		if failed := core.SimTargetError(options.Precision); failed != nil {
			return "[Bulk sim] " + failed.Message
		}
		return ""
	}
	if options.GetIterations() <= 0 {
		return "[Bulk sim] A run needs a SimOptions.precision or SimOptions.iterations above 0."
	}
	return ""
}

// The request's own setting, which bulkSimFinishError has checked: its Target ±, else its iteration count. The race's
// cap, BulkRaceMaxIterations or lower, holds over the count and over the Target ±; the setting's Max and the cap a
// precision request carries in its iterations go unread.
func bulkRaceFinish(options *proto.SimOptions, maxIterations int32) raceFinish {
	if core.SimTargeted(options) {
		return raceFinish{targetPct: options.Precision.TargetErrorPct}
	}
	blocks := rounds.CeilDiv(int64(options.GetIterations()), BulkRaceBlockIterations)
	return raceFinish{iterations: int32(min(blocks*BulkRaceBlockIterations, int64(maxIterations)))}
}

func newBulkRace(candidates int32, shown int, options *proto.SimOptions) *bulkRace {
	race := &bulkRace{
		candidates:    candidates,
		shown:         shown,
		threshold:     bulkRaceThreshold(candidates),
		maxIterations: bulkRaceMaxIterations(candidates, shown),
		lanes:         make([]raceLane, candidates+1),
		stage:         proto.BulkSimStage_BulkSimStageRace,
	}
	race.finish = bulkRaceFinish(options, race.maxIterations)
	if int(candidates) <= shown {
		race.stage = proto.BulkSimStage_BulkSimStageFinalist
	}
	return race
}

// h(C) = m(C) + BulkRaceLookGuard with m(C) = 1.35 · √2 · sqrt(max(1, log10(max(C, 10)))), rounded to six decimals so
// that a last-bit difference in math.Log10 between platforms cannot reach a decision.
func bulkRaceThreshold(candidates int32) float64 {
	m := BulkSimCullingCoefficient * BulkSimPairedIntervalConservatism * bulkSimCombinationErrorMultiplier(int(candidates))
	return math.Round((m+BulkRaceLookGuard)*1e6) / 1e6
}

// The cap per lane: BulkRaceMaxIterations, lowered in whole blocks so the K lanes that can run to it hold at most
// BulkRaceMaxValues values, and never under the result floor.
func bulkRaceMaxIterations(candidates int32, shown int) int32 {
	k := int64(min(int(candidates), shown+max(shown, 5))) + 1
	capped := min(int64(BulkRaceMaxIterations), BulkRaceMaxValues/k)
	return int32(max(capped/BulkRaceBlockIterations*BulkRaceBlockIterations, BulkRaceResultFloor))
}

// L(n): the most candidates live at n iterations, which holds a field of near-ties to about C·100·ln(n/100) iterations.
func bulkRaceCeiling(candidates int64, shown int, iterations int64) int64 {
	least := int64(shown + max(shown, 5))
	if iterations <= 0 {
		return max(least, candidates)
	}
	return max(least, rounds.CeilDiv(candidates*BulkRaceFloorIterations, iterations))
}

// The race reads raid DPS for every spec, whatever metric the request's precision names: its Target ± applies to raid
// DPS too.
// TODO: explore letting healers and tanks pick the metric the race reads (HPS, TPS, DTPS, TMI or chance of death).
func (race *bulkRace) Take(_ int32, result *proto.RaidSimResult) []float64 {
	return result.RaidMetrics.Dps.AllValues
}

func (race *bulkRace) Step(_ int32, live []int32, blocks [][]float64) rounds.Decision {
	for i, lane := range live {
		race.fold(lane, blocks[i])
	}
	race.iterations = race.lanes[0].sums.N
	n := race.iterations

	var leave []int32
	candidates := slices.DeleteFunc(slices.Clone(live), func(lane int32) bool { return lane == 0 })
	if !race.fixed {
		race.rank(candidates)
		race.shownLanes = candidates[:min(race.shown, len(candidates))]
		dropped := race.cull(candidates[len(race.shownLanes):], n)
		for _, lane := range dropped {
			race.drop(lane)
		}
		leave = append(leave, dropped...)
		if len(dropped) == len(candidates)-len(race.shownLanes) {
			race.snapshotRace(n)
			race.fixed = true
			race.stage = proto.BulkSimStage_BulkSimStageFinalist
		}
	}
	var pairs []racePair
	settled := race.fixed
	if race.fixed {
		pairs = race.shownPairs()
		for _, pair := range pairs {
			settled = settled && pair.settled()
		}
		race.pairs = pairs
		if race.finish.targetPct > 0 {
			race.errorPct = race.observedErrorPct()
		}
	}
	if settled && n >= BulkRaceResultFloor && race.settledAt == 0 {
		race.settledAt = n
	}
	if n >= race.maxIterations || (settled && n >= BulkRaceResultFloor && race.precise(n)) {
		for _, lane := range live {
			if race.lanes[lane].state != raceLaneLive {
				continue
			}
			if lane > 0 && !race.fixed && !slices.Contains(race.shownLanes, lane) {
				race.drop(lane)
			} else {
				race.lanes[lane].state = raceLaneFinished
			}
			leave = append(leave, lane)
		}
	}
	slices.Sort(leave)
	leave = slices.Compact(leave)
	end := race.lanes[0].state != raceLaneLive
	if end && !race.fixed {
		race.snapshotRace(n)
	}
	return rounds.Decision{Leave: leave, End: end, Projected: race.projected(pairs, settled)}
}

func (race *bulkRace) fold(lane int32, values []float64) {
	l := &race.lanes[lane]
	l.blocks = append(l.blocks, values)
	for _, value := range values {
		l.sums.Add(value)
	}
	race.spent += int64(len(values))
	race.held += int64(len(values))
	race.peakHeld = max(race.peakHeld, race.held)
}

func (race *bulkRace) drop(lane int32) {
	l := &race.lanes[lane]
	race.held -= int64(l.sums.N)
	l.blocks = nil
	l.state = raceLaneDropped
}

func (race *bulkRace) mean(lane int32) float64 {
	return race.lanes[lane].sums.Mean()
}

// The baseline's mean so far, 0 before its first block.
func (race *bulkRace) baselineAvg() float64 {
	if race.lanes[0].sums.N == 0 {
		return 0
	}
	return race.mean(0)
}

// Highest mean first; equal means rank by lane index.
func (race *bulkRace) rank(lanes []int32) {
	slices.SortStableFunc(lanes, func(a, b int32) int {
		if c := cmp.Compare(race.mean(b), race.mean(a)); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
}

// The candidates outside the shown rows, given in rank order, that leave. From the first look one that trails the
// cutoff, the last shown row, by more than h(C) paired standard errors leaves; one that trails it by the same amount in
// every iteration leaves, and one that sims the same as it stays. From the result floor one that sims the same as the
// cutoff in every iteration leaves too. Then the lowest means leave until at most L(n) candidates are live.
func (race *bulkRace) cull(outside []int32, n int32) []int32 {
	if len(outside) == 0 {
		return nil
	}
	cutoff := race.shownLanes[len(race.shownLanes)-1]
	var kept, dropped []int32
	for _, lane := range outside {
		if n >= BulkRaceFloorIterations {
			d := race.paired(cutoff, lane)
			if d.Mean() > race.threshold*pairedError(d) {
				race.testDrops++
				dropped = append(dropped, lane)
				continue
			}
			if n >= BulkRaceResultFloor && d.SumSq == 0 {
				race.duplicateDrops++
				dropped = append(dropped, lane)
				continue
			}
		}
		kept = append(kept, lane)
	}
	room := int(bulkRaceCeiling(int64(race.candidates), race.shown, int64(n))) - len(race.shownLanes)
	if len(kept) > room {
		race.ceilingDrops += int32(len(kept) - room)
		dropped = append(dropped, kept[room:]...)
	}
	return dropped
}

// Records the race part's end, the first round with no candidate outside the shown rows live or the cap.
func (race *bulkRace) snapshotRace(n int32) {
	if race.stage != proto.BulkSimStage_BulkSimStageRace {
		return
	}
	race.race = raceStageSnapshot{
		iterations:  n,
		shown:       int32(len(race.shownLanes)),
		baselineAvg: race.mean(0),
		bestAvg:     race.mean(race.shownLanes[0]),
	}
	race.raceEndedAt = time.Now()
}

// An adjacent pair of shown rows, upper by mean first, and how far its order is settled.
type racePair struct {
	upper, lower int32
	clear        bool  // Its paired difference is past BulkRaceSettleZ paired standard errors, or has no spread.
	tie          bool  // The whole difference, BulkRaceSettleZ paired standard errors around it, is within the tie margin.
	tieAt        int64 // Unsettled with its difference inside the margin: the count at which the tie is projected, in whole blocks.
}

func (pair racePair) settled() bool {
	return pair.clear || pair.tie
}

// The precision target a pair's difference ties within: the request's Target ±, or the single sim's default with a
// count.
func (race *bulkRace) tieMarginPct() float64 {
	if race.finish.targetPct > 0 {
		return race.finish.targetPct
	}
	return rounds.DefaultTargetErrorPct
}

// The adjacent pairs of shown rows, ranked by mean. A pair is settled when its order is clear, or when its rows are
// equal at the precision the run asks for: its difference, BulkRaceSettleZ paired standard errors either way, is
// within the tie margin of the lower row's mean. The lower mean gives the larger percentage of the two, so the
// difference is within the margin of both rows.
func (race *bulkRace) shownPairs() []racePair {
	race.rank(race.shownLanes)
	margin := race.tieMarginPct()
	var pairs []racePair
	for i := 1; i < len(race.shownLanes); i++ {
		pair := racePair{upper: race.shownLanes[i-1], lower: race.shownLanes[i]}
		d := race.paired(pair.upper, pair.lower)
		se, gap := pairedError(d), math.Abs(d.Mean())
		pair.clear = se == 0 || gap > BulkRaceSettleZ*se
		if lower := min(race.mean(pair.upper), race.mean(pair.lower)); lower > 0 {
			limit := margin * lower / 100
			pair.tie = gap+float64(BulkRaceSettleZ*se) <= limit // The product rounds before the sum, so no platform fuses the two.
			if !pair.settled() && gap < limit {
				needed := math.Ceil(math.Pow(BulkRaceSettleZ*d.Stdev()/(limit-gap), 2))
				pair.tieAt = int64(rounds.WholeBlocks(needed))
			}
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

// The baseline and every shown row meet the single sim's precision rule at n iterations. With Target ± it reads
// errorPct, which Step sets in the same round once the shown rows are fixed.
func (race *bulkRace) precise(n int32) bool {
	if race.finish.targetPct == 0 {
		return n >= race.finish.iterations
	}
	return race.errorPct <= race.finish.targetPct
}

// The widest 95 % ± among the baseline and the shown rows, in percent of each one's mean.
func (race *bulkRace) observedErrorPct() float64 {
	widest := 0.0
	for _, lane := range race.finishingLanes() {
		widest = max(widest, rounds.ErrorPct(race.lanes[lane].sums))
	}
	return widest
}

// The ± the finalist part stops on and its target, as progress carries them: both 0 in the race part and with a count.
func (race *bulkRace) precisionProgress() (errorPct, target float64) {
	if race.stage != proto.BulkSimStage_BulkSimStageFinalist {
		return 0, 0
	}
	return race.errorPct, race.finish.targetPct
}

func (race *bulkRace) finishingLanes() []int32 {
	return append([]int32{0}, race.shownLanes...)
}

// The sums of a[i] - b[i] over the iterations both lanes ran, folded from iteration 0 in order.
func (race *bulkRace) paired(a, b int32) rounds.Sums {
	var d rounds.Sums
	blocksA, blocksB := race.lanes[a].blocks, race.lanes[b].blocks
	for k := range min(len(blocksA), len(blocksB)) {
		d.AddDifferences(blocksA[k][:min(len(blocksA[k]), len(blocksB[k]))], blocksB[k])
	}
	return d
}

func pairedError(d rounds.Sums) float64 {
	if d.N == 0 {
		return 0
	}
	return d.HalfWidth(1)
}

// The iterations the run is expected to reach, every lane together: those stepped, then what the live lanes are still
// expected to run. While candidates outside the shown rows run, that is per later round the baseline and the
// candidates the ceiling lets run to the result floor, the shown rows to BulkRaceShownIterations, and past that the live
// lanes to twice their count, within the cap. Once only the shown rows and the baseline run, it is the worst case that
// is known: all of them to the cap while a pair is unsettled and outside the tie margin, to the count its tie is
// projected at while it is inside, and to the count the single sim's rule projects for the one that needs longest, at
// least the result floor.
func (race *bulkRace) projected(pairs []racePair, settled bool) int64 {
	live := int64(0)
	for _, lane := range race.lanes[1:] {
		if lane.state == raceLaneLive {
			live++
		}
	}
	if race.lanes[0].state != raceLaneLive {
		return race.spent
	}
	n := int64(race.iterations)
	if race.fixed {
		target := max(int64(BulkRaceResultFloor), int64(race.finish.iterations))
		if race.finish.targetPct > 0 {
			for _, lane := range race.finishingLanes() {
				target = max(target, rounds.ProjectedIterations(race.lanes[lane].sums, race.finish.targetPct, race.maxIterations))
			}
		}
		if !settled {
			for _, pair := range pairs {
				if pair.settled() {
					continue
				}
				if pair.tieAt == 0 {
					target = int64(race.maxIterations)
				}
				target = max(target, pair.tieAt)
			}
		}
		return race.spent + (live+1)*max(0, min(target, int64(race.maxIterations))-n)
	}
	horizon := int64(BulkRaceShownIterations)
	if n >= horizon {
		horizon = 2 * n
	}
	horizon = min(horizon, int64(race.maxIterations))
	projected := race.spent
	for next := n + BulkRaceBlockIterations; next <= horizon; next += BulkRaceBlockIterations {
		lanes := min(live, int64(race.shown))
		if next <= BulkRaceResultFloor {
			lanes = min(live, bulkRaceCeiling(int64(race.candidates), race.shown, next))
		}
		projected += (lanes + 1) * BulkRaceBlockIterations
	}
	return projected
}

// The shown rows, ranked by mean, each over its own iterations.
func (race *bulkRace) results() []int32 {
	rows := slices.Clone(race.shownLanes)
	race.rank(rows)
	return rows
}
