package core

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

var (
	strengthUnitStat = stats.UnitStatFromStat(stats.Strength)
	staminaUnitStat  = stats.UnitStatFromStat(stats.Stamina)
)

// How a made-up stat's lanes differ from the baseline per point of their step: DPS, HPS and DTPS gained, and the spread
// of noise each lane adds per iteration. A stat that repeats the baseline sims the baseline's values.
type madeUpStat struct {
	dps, hps, dtps                float64
	dpsNoise, hpsNoise, dtpsNoise float64
	repeatsBaseline               bool
}

// Each lane's noise is its own unless sharesNoiseWith names a stat whose lanes it copies. The ledger decides by decider,
// or by the rule itself when it is nil.
type madeUpRun struct {
	stats           map[stats.UnitStat]madeUpStat
	sharesNoiseWith map[stats.UnitStat]stats.UnitStat
	chanceOfDeath   func(lane, round int32) float64
	decider         rounds.Rule[statWeightBlock]
}

// The round each lane left in, and every decision in round order.
type decidedRun struct {
	leftIn    map[int32]int32
	live      [][]int32
	decisions []rounds.Decision
}

func madeUpNoise(lane int32, iteration int) float64 {
	return NewSplitMix(uint64(lane)<<32|uint64(iteration)).NextFloat64() - 0.5
}

func madeUpStatWeightRequests(statsToWeigh []proto.Stat, dpsReference, hpsReference proto.Stat) *proto.StatWeightRequestsData {
	return buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:     &proto.Player{},
		Encounter:  &proto.Encounter{},
		SimOptions: &proto.SimOptions{Iterations: StatWeightTargetProbeIterations, RandomSeed: 1},
		Plan:       dpsAndHpsPlan(statsToWeigh, dpsReference, hpsReference),
	})
}

// A rule over the requests' stats with the given target, floor and cap per lane. The target holds the targeted metrics,
// DPS alone when none is given.
func statWeightRuleOver(requests *proto.StatWeightRequestsData, target *proto.StatWeightsTarget, floor, maxIterations int32, targeted ...proto.EpMetric) *statWeightRule {
	precision := googleProto.Clone(requests.Rule.Weights).(*proto.StatWeightsRule)
	precision.Plan.Target, precision.FloorIterations = target, floor
	for _, metric := range precision.Plan.Metrics {
		metric.Targeted = slices.Contains(targeted, metric.Metric) || (len(targeted) == 0 && metric.Metric == dpsMetric)
	}
	return newStatWeightRule(&proto.RoundRule{MaxIterations: maxIterations, Weights: precision})
}

// A rule over made-up requests with every lane at the floor of a Target ± run, capped at maxIterations per lane.
func madeUpStatWeightRule(requests *proto.StatWeightRequestsData, target *proto.StatWeightsTarget, maxIterations int32, targeted ...proto.EpMetric) *statWeightRule {
	return statWeightRuleOver(requests, target, StatWeightTargetProbeIterations/2, maxIterations, targeted...)
}

func (rule *statWeightRule) targetedMetrics() []proto.EpMetric {
	var metrics []proto.EpMetric
	for _, metric := range rule.metrics {
		metrics = append(metrics, metric.Metric)
	}
	return metrics
}

// Runs the rule through a Ledger, block by block in lane order, until the run ends.
func decideMadeUpRun(t *testing.T, rule *statWeightRule, run madeUpRun) decidedRun {
	t.Helper()
	decider := run.decider
	if decider == nil {
		decider = rule
	}
	ledger := rounds.NewLedger(int32(len(rule.lanes)), decider)
	decided := decidedRun{leftIn: map[int32]int32{}}
	for round := int32(0); !ledger.Ended(); round++ {
		if round > 10000 {
			t.Fatal("the run never ends")
		}
		live := slices.Clone(ledger.Live())
		n := int(min(rounds.BlockIterations, rule.maxIterations-round*rounds.BlockIterations))
		for _, laneIndex := range live {
			lane := rule.lanes[laneIndex]
			dps, hps, dtps := make([]float64, n), make([]float64, n), make([]float64, n)
			for j := range n {
				i := int(round)*rounds.BlockIterations + j
				dps[j], hps[j], dtps[j] = 1000+20*madeUpNoise(0, i), 500+10*madeUpNoise(-1, i), 2000+20*madeUpNoise(1000, i)
				if laneIndex == 0 {
					continue
				}
				unitStat := rule.unitStat(lane.stat)
				stat := run.stats[unitStat]
				if stat.repeatsBaseline {
					continue
				}
				data := rule.precision.Stats[lane.stat]
				mod := Ternary(lane.low, data.ModLow, data.ModHigh)
				noiseLane := laneIndex
				if other, ok := run.sharesNoiseWith[unitStat]; ok {
					noiseLane = rule.statLanes[slices.IndexFunc(rule.precision.Stats, func(data *proto.StatWeightsStatData) bool {
						return data.UnitStat == int32(other)
					})][TernaryInt(lane.low, 0, 1)]
				}
				dps[j] += stat.dps*mod + stat.dpsNoise*madeUpNoise(noiseLane, i)
				hps[j] += stat.hps*mod + stat.hpsNoise*madeUpNoise(-noiseLane-1, i)
				dtps[j] += stat.dtps*mod + stat.dtpsNoise*madeUpNoise(noiseLane+1000, i)
			}
			result := statWeightRunWithHps(dps, hps)
			result.RaidMetrics.Parties[0].Players[0].Dtps = statWeightDistribution(dtps)
			if run.chanceOfDeath != nil {
				setChanceOfDeath(result, run.chanceOfDeath(laneIndex, round))
			}
			decisions, err := ledger.Add(laneIndex, round, result)
			if err != nil {
				t.Fatal(err.Message)
			}
			for _, decision := range decisions {
				decided.live = append(decided.live, live)
				decided.decisions = append(decided.decisions, decision)
				for _, left := range decision.Leave {
					decided.leftIn[left] = round
				}
				if decision.End {
					for _, left := range live {
						if _, ok := decided.leftIn[left]; !ok {
							decided.leftIn[left] = round
						}
					}
				}
			}
		}
	}
	return decided
}

// The round a stat's lanes left in. The helper fails the test when the stat's lanes left in different rounds.
func (decided decidedRun) statLeftIn(t *testing.T, rule *statWeightRule, stat stats.UnitStat) int32 {
	t.Helper()
	index := slices.IndexFunc(rule.precision.Stats, func(data *proto.StatWeightsStatData) bool { return data.UnitStat == int32(stat) })
	if index < 0 {
		t.Fatalf("stat %d has no lanes", stat)
	}
	lanes := rule.statLanes[index]
	round, ok := decided.leftIn[lanes[0]]
	if !ok {
		t.Fatalf("stat %d's lanes never left", stat)
	}
	for _, lane := range lanes[1:] {
		if decided.leftIn[lane] != round {
			t.Fatalf("stat %d's lanes left in rounds %d and %d", stat, round, decided.leftIn[lane])
		}
	}
	return round
}

const (
	madeUpFloorRound = StatWeightTargetProbeIterations/2/rounds.BlockIterations - 1
	quiet            = 0.1 // Within the target from the first round.
	noisy            = 100 // Needs about 45 rounds.
)

var madeUpTarget = &proto.StatWeightsTarget{EpCi: 0.05}

func agilityHitRequests() *proto.StatWeightRequestsData {
	return madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating}, proto.Stat_StatAgility, proto.Stat_StatAgility)
}

// No lane leaves before the floor, even with every EP within the target from the first round.
func TestStatWeightRuleRunsTheFloor(t *testing.T) {
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: quiet},
		hitRatingUnitStat: {dps: 3, dpsNoise: quiet},
	}})
	if len(decided.decisions) != madeUpFloorRound+1 || !decided.decisions[madeUpFloorRound].End {
		t.Fatalf("decisions %+v, want the run to end at round %d", decided.decisions, madeUpFloorRound)
	}
	for round, decision := range decided.decisions[:madeUpFloorRound] {
		if len(decision.Leave) > 0 || decision.End {
			t.Errorf("round %d decides %+v before the floor", round, decision)
		}
	}
}

// A stat whose runs repeat the baseline weighs 0 and leaves at the floor, while the reference stat still runs.
func TestStatWeightRuleLetsAStatWithNothingToMeasureLeaveAtTheFloor(t *testing.T) {
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {repeatsBaseline: true},
	}})
	if got := decided.statLeftIn(t, rule, hitRatingUnitStat); got != madeUpFloorRound {
		t.Errorf("hit rating left in round %d, want the floor's %d", got, madeUpFloorRound)
	}
	if got := decided.statLeftIn(t, rule, agilityUnitStat); got <= madeUpFloorRound {
		t.Errorf("noisy agility left in round %d, want after the floor", got)
	}
}

// The DPS and the HPS reference stats leave in the same round, the first in which both are within the target.
func TestStatWeightRuleLetsTheReferenceStatsLeaveTogether(t *testing.T) {
	intellect := stats.UnitStatFromStat(stats.Intellect)
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatIntellect}, proto.Stat_StatAgility, proto.Stat_StatIntellect)
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32, dpsMetric, hpsMetric)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat: {dps: 1, hps: 1, dpsNoise: quiet, hpsNoise: quiet},
		intellect:       {hps: 2, hpsNoise: 2 * noisy},
	}})
	agility, intellectLeft := decided.statLeftIn(t, rule, agilityUnitStat), decided.statLeftIn(t, rule, intellect)
	if agility != intellectLeft || agility <= madeUpFloorRound {
		t.Errorf("agility left in round %d and intellect in %d, want one round after the floor", agility, intellectLeft)
	}
	if !rule.refsDone {
		t.Error("the reference stats left and the rule does not know it")
	}
}

// A stat within the target leaves in the round the reference stat leaves, and one that needs more runs on after it,
// each leaving with both its lanes once the reference has.
func TestStatWeightRuleWaitsForTheReferenceStats(t *testing.T) {
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating, proto.Stat_StatStrength}, proto.Stat_StatAgility, proto.Stat_StatAgility)
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: quiet},
		strengthUnitStat:  {dps: 2, dpsNoise: 2 * noisy},
	}})
	reference := decided.statLeftIn(t, rule, agilityUnitStat)
	if reference <= madeUpFloorRound {
		t.Fatalf("noisy agility left in round %d, want after the floor", reference)
	}
	if got := decided.statLeftIn(t, rule, hitRatingUnitStat); got != reference {
		t.Errorf("quiet hit rating left in round %d, want the reference's %d", got, reference)
	}
	if got := decided.statLeftIn(t, rule, strengthUnitStat); got <= reference {
		t.Errorf("noisier strength left in round %d, want after the reference's %d", got, reference)
	}
}

// Records the rule's ± after every decision, and the widest EP ± of the round's stats from that decision's weights.
type statWeightErrorRecorder struct {
	*statWeightRule
	errors, widest []float64
	progress       [][]*proto.StatWeightsStatProgress // After each round.
	targeted       [][]proto.EpMetric                 // After each round.
}

func (r *statWeightErrorRecorder) Decide(round int32, live []int32, blocks []statWeightBlock) rounds.Decision {
	decision := r.statWeightRule.Decide(round, live, blocks)
	r.progress = append(r.progress, r.statProgress)
	r.targeted = append(r.targeted, r.targetedMetrics())
	r.errors = append(r.errors, r.errorCi)
	widest := 0.0
	if r.target != nil {
		weights, _ := calcStatWeights(r.calc())
		for stat, lanes := range r.statLanes {
			if !slices.Contains(live, lanes[0]) {
				continue
			}
			for _, metric := range r.metrics {
				widest = max(widest, rounds.Z90*r.epStdev(weights, stat, metric)/math.Sqrt(float64(weights[stat].samples)))
			}
		}
	}
	r.widest = append(r.widest, widest)
	return decision
}

// With a target the rule carries the widest EP ± of the stats each round decided, over the target past the floor until
// the run ends. Without one, it carries none.
func TestStatWeightRuleCarriesTheWidestEpCiOfTheStatsItDecided(t *testing.T) {
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating, proto.Stat_StatStrength}, proto.Stat_StatAgility, proto.Stat_StatAgility)
	madeUp := map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: quiet},
		strengthUnitStat:  {dps: 2, dpsNoise: 2 * noisy},
	}
	for _, target := range []*proto.StatWeightsTarget{madeUpTarget, nil} {
		rule := &statWeightErrorRecorder{statWeightRule: madeUpStatWeightRule(requests, target, math.MaxInt32)}
		if target == nil {
			rule.statWeightRule = statWeightRuleOver(requests, nil, 1250, 1250)
		}
		if rule.errorCi != 0 {
			t.Fatalf("target %v: ± %v before the first round, want none", target, rule.errorCi)
		}
		for stat, row := range rule.statProgress {
			if row.UnitStat != rule.precision.Stats[stat].UnitStat || row.Progress != 0 || row.Done {
				t.Fatalf("stat %d before the first round is %v, want its unit stat at no progress and not done", stat, row)
			}
		}
		if len(rule.statProgress) != len(rule.statLanes) {
			t.Fatalf("target %v: %d stats before the first round, want %d", target, len(rule.statProgress), len(rule.statLanes))
		}
		decided := decideMadeUpRun(t, rule.statWeightRule, madeUpRun{stats: madeUp, decider: rule})
		last := len(decided.decisions) - 1
		for round, rows := range rule.progress {
			if round > 0 && &rows[0] == &rule.progress[round-1][0] {
				t.Fatalf("round %d reuses the list of the round before", round)
			}
			if target == nil {
				// A fixed count: every stat is as far as the count is run, and done with the last round.
				ran := min(float64(round+1)*rounds.BlockIterations/float64(rule.maxIterations), 1)
				for stat, row := range rows {
					if row.Progress != ran || row.Done != (round == last) {
						t.Errorf("round %d of a fixed count: stat %d is %v, want %v of the count and done only in the last round", round, stat, row, ran)
					}
				}
				continue
			}
			// No stat is further than the reference stat while that runs, and none is past the share of the floor the
			// round has run.
			reference, ofFloor := rows[slices.Index(rule.isReference, true)], float64(round+1)*rounds.BlockIterations/float64(rule.floor)
			for stat, row := range rows {
				left, gone := decided.leftIn[rule.statLanes[stat][0]]
				done := gone && left <= int32(round)
				if row.Done != done || (done && row.Progress != 1) {
					t.Errorf("round %d: stat %d is %v, want done %v, and 1 once done", round, stat, row, done)
				}
				if !done && (row.Progress <= 0 || row.Progress > min(1, ofFloor) || (!reference.Done && row.Progress > reference.Progress)) {
					t.Errorf("round %d: stat %d at %v, want above 0, at most the floor's share %v, and at most the reference stat's %v while that runs", round, stat, row.Progress, ofFloor, reference.Progress)
				}
			}
		}
		for round, got := range rule.errors {
			if got != rule.widest[round] || (target == nil && got != 0) {
				t.Fatalf("target %v, round %d: ± %v, want the widest of the round's stats, %v", target, round, got, rule.widest[round])
			}
			if target != nil && round > madeUpFloorRound && round < last && got <= target.EpCi {
				t.Errorf("round %d: the run goes on at ± %v, within the target", round, got)
			}
		}
		if target != nil && rule.errors[last] > target.EpCi {
			t.Errorf("the run ends at ± %v, over the target %v", rule.errors[last], target.EpCi)
		}
	}
}

// A stat that left is in no later round, its sums stay as they were, and the EP ± the result shows is within the
// target, judged against the reference stat's final weight.
func TestStatWeightRuleReopensNothing(t *testing.T) {
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating, proto.Stat_StatStrength}, proto.Stat_StatAgility, proto.Stat_StatAgility)
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: noisy},
		strengthUnitStat:  {dps: 2, dpsNoise: 3 * noisy},
	}})
	for lane, left := range decided.leftIn {
		for round := left + 1; round < int32(len(decided.live)); round++ {
			if slices.Contains(decided.live[round], lane) {
				t.Errorf("lane %d left in round %d and is live in round %d", lane, left, round)
			}
		}
		if lane != 0 {
			if got, want := rule.lanes[lane].pairs[0].N, (left+1)*rounds.BlockIterations; got != want {
				t.Errorf("lane %d left in round %d with %d pairs, want %d", lane, left, got, want)
			}
		}
	}
	weights, err := calcStatWeights(rule.calc())
	if err != nil {
		t.Fatal(err.Message)
	}
	for stat := range rule.statLanes {
		if !rule.meetsTarget(weights, stat) {
			t.Errorf("stat %d ends over the target", rule.unitStat(stat))
		}
	}
}

// Under a reference stat that weighs nothing every EP ± is 0, so a run with nothing to divide by ends at the floor
// whatever its other stats measure, and the result says why it has no EPs.
func TestStatWeightRuleEndsAtTheFloorWithoutAReferenceWeight(t *testing.T) {
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, 3000)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {repeatsBaseline: true},
		hitRatingUnitStat: {dps: 3, dpsNoise: noisy},
	}})
	if last := len(decided.decisions) - 1; last != madeUpFloorRound || !decided.decisions[last].End {
		t.Errorf("the run ends in round %d, want the floor's %d", last, madeUpFloorRound)
	}
	result := computeStatWeights(rule.calc())
	if got := metricResultOf(result, dpsMetric).Status; got != proto.EpMetricStatus_EpMetricStatusReferenceWeighsNothing {
		t.Errorf("DPS is %v, want its reference stat to weigh nothing", got)
	}
	if value := EpValueOf(result, dpsMetric, hitRatingUnitStat); value.Weight == 0 || value.WeightCi == 0 || value.Ep != 0 || value.EpCi != 0 {
		t.Errorf("hit rating reads %v, want its weight and ± without an EP", value)
	}
}

// Only the references of the targeted metrics are reference stats: with DPS alone targeted, the HPS reference stat is
// judged as any other stat and holds back no one.
func TestStatWeightRuleCountsTheTargetedMetricsReferencesAlone(t *testing.T) {
	intellect := stats.UnitStatFromStat(stats.Intellect)
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatIntellect}, proto.Stat_StatAgility, proto.Stat_StatIntellect)
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat: {dps: 1, dpsNoise: quiet},
		intellect:       {dps: 2, dpsNoise: 2 * noisy},
	}})
	if got := decided.statLeftIn(t, rule, agilityUnitStat); got != madeUpFloorRound {
		t.Errorf("agility, the DPS reference, left in round %d, want the floor's %d", got, madeUpFloorRound)
	}
	if got := decided.statLeftIn(t, rule, intellect); got <= madeUpFloorRound {
		t.Errorf("noisy intellect left in round %d, want after the floor", got)
	}
}

// The target can hold a metric outside DPS, HPS and TPS: with DTPS targeted alone its reference stat leaves first, the run
// goes on past the floor for the DTPS EPs, and every one ends within the target, where a noisy DPS EP does not.
func TestStatWeightRuleTargetsDtps(t *testing.T) {
	dtpsMetric := proto.EpMetric_EpMetricDtps
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatStrength, proto.Stat_StatStamina}, proto.Stat_StatAgility, proto.Stat_StatAgility)
	plan := requests.Rule.Weights.Plan
	plan.Metrics = append(plan.Metrics, &proto.EpPlanMetric{Metric: dtpsMetric, Reference: proto.Stat_StatStamina})
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32, dtpsMetric)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:  {dps: 1, dtps: -0.5, dpsNoise: 20 * noisy, dtpsNoise: quiet},
		strengthUnitStat: {dps: 2, dtps: 0.5, dpsNoise: quiet, dtpsNoise: 2 * noisy},
		staminaUnitStat:  {dtps: -1, dtpsNoise: noisy},
	}})
	if stamina, strength := decided.statLeftIn(t, rule, staminaUnitStat), decided.statLeftIn(t, rule, strengthUnitStat); stamina <= madeUpFloorRound || strength <= stamina {
		t.Errorf("stamina, the reference, left in round %d and noisier strength in %d, want both after the floor and stamina first", stamina, strength)
	}
	result := computeStatWeights(rule.calc())
	if dtps := metricResultOf(result, dtpsMetric); dtps.Status != proto.EpMetricStatus_EpMetricStatusMeasured || !dtps.Targeted {
		t.Errorf("DTPS is %v and targeted %v, want it measured and targeted", dtps.Status, dtps.Targeted)
	}
	for _, stat := range []stats.UnitStat{agilityUnitStat, strengthUnitStat, staminaUnitStat} {
		if value := EpValueOf(result, dtpsMetric, stat); value.Ep == 0 || value.EpCi == 0 || value.EpCi > madeUpTarget.EpCi {
			t.Errorf("stat %d has a DTPS EP of %v ± %v, want one within the target %v", stat, value.Ep, value.EpCi, madeUpTarget.EpCi)
		}
	}
	if ci := EpValueOf(result, dpsMetric, agilityUnitStat).EpCi; ci <= madeUpTarget.EpCi || metricResultOf(result, dpsMetric).Targeted {
		t.Errorf("agility's DPS EP ends at ± %v, want it over the target, which does not hold DPS", ci)
	}
}

// Agility is the DPS reference, noisy in DPS, and intellect the HPS reference. Every other weight is quiet, intellect's
// HPS weight aside.
func referenceWeightRun(intellectHps, intellectHpsNoise float64) (*proto.StatWeightRequestsData, map[stats.UnitStat]madeUpStat) {
	intellect := stats.UnitStatFromStat(stats.Intellect)
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatIntellect, proto.Stat_StatHitRating}, proto.Stat_StatAgility, proto.Stat_StatIntellect)
	return requests, map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, hps: 1, dpsNoise: noisy, hpsNoise: quiet},
		intellect:         {dps: 2, hps: intellectHps, dpsNoise: quiet, hpsNoise: intellectHpsNoise},
		hitRatingUnitStat: {dps: 3, hps: 3, dpsNoise: quiet, hpsNoise: quiet},
	}
}

// A targeted metric leaves the target in a round from the floor on whose reference weight is within its ± of 0, and
// stays out, through Save and Load and after the weight grows clear of 0. The HPS reference then holds no stat back, so
// every stat leaves in the round it leaves when DPS alone is targeted. The result reads the dropped metric's EPs as 0
// and keeps its weights.
func TestStatWeightRuleDropsAMetricWhoseReferenceWeighsNothing(t *testing.T) {
	for _, c := range []struct {
		name         string
		intellectHps float64
		endsClear    bool // Its weight ends outside its ± of 0, where a rule that tested a drop again would let HPS back in.
	}{
		{"a weight of 0", 0, false},
		{"a small weight, unclear for a few rounds", 0.08, true},
	} {
		requests, madeUp := referenceWeightRun(c.intellectHps, noisy)
		rule := &statWeightErrorRecorder{statWeightRule: madeUpStatWeightRule(requests, madeUpTarget, 50000, dpsMetric, hpsMetric)}
		plan := googleProto.Clone(rule.precision.Plan).(*proto.EpPlan)
		decided := decideMadeUpRun(t, rule.statWeightRule, madeUpRun{stats: madeUp, decider: rule})
		dpsAlone := madeUpStatWeightRule(requests, madeUpTarget, 50000)
		decidedDpsAlone := decideMadeUpRun(t, dpsAlone, madeUpRun{stats: madeUp})

		dropped := slices.IndexFunc(rule.targeted, func(metrics []proto.EpMetric) bool { return !slices.Contains(metrics, hpsMetric) })
		if dropped < 0 {
			t.Fatalf("%s: HPS never left the target", c.name)
		}
		if dropped < madeUpFloorRound {
			t.Fatalf("%s: HPS left the target in round %d, want a round from the floor's %d on", c.name, dropped, madeUpFloorRound)
		}
		for round, metrics := range rule.targeted[dropped:] {
			if !slices.Equal(metrics, []proto.EpMetric{dpsMetric}) {
				t.Fatalf("%s: HPS left the target in round %d, and round %d targets %v", c.name, dropped, dropped+round, metrics)
			}
		}
		result := computeStatWeights(rule.calc())
		if !slices.Equal(result.Measurement.DroppedMetrics, []proto.EpMetric{hpsMetric}) {
			t.Errorf("%s: the measurement names %v as dropped, want HPS", c.name, result.Measurement.DroppedMetrics)
		}
		if dps, hps := metricResultOf(result, dpsMetric), metricResultOf(result, hpsMetric); dps.Status != proto.EpMetricStatus_EpMetricStatusMeasured || hps.Status != proto.EpMetricStatus_EpMetricStatusDropped || !hps.Targeted {
			t.Errorf("%s: DPS is %v and HPS %v, targeted %v; want DPS measured and HPS dropped from the target", c.name, dps.Status, hps.Status, hps.Targeted)
		}
		if isClear := clearOfZero(result, hpsMetric, intellectUnitStat); c.endsClear && !isClear {
			t.Errorf("%s: intellect's HPS weight ends at %v, want it clear of 0", c.name, EpValueOf(result, hpsMetric, intellectUnitStat))
		}
		if value := EpValueOf(result, hpsMetric, agilityUnitStat); value.Ep != 0 || value.EpCi != 0 || value.Weight == 0 || value.WeightCi == 0 {
			t.Errorf("%s: agility reads %v in HPS, want its weight kept and its EP 0 ± 0", c.name, value)
		}
		if ep := EpValueOf(result, dpsMetric, agilityUnitStat).Ep; ep != 1 {
			t.Errorf("%s: agility, the reference, has a DPS EP of %v, want 1", c.name, ep)
		}
		if !googleProto.Equal(rule.precision.Plan, plan) {
			t.Errorf("%s: the rule's plan is %v, want the one it was built from, %v", c.name, rule.precision.Plan, plan)
		}
		for _, data := range requests.Rule.Weights.Stats {
			stat := stats.UnitStatFromIdx(int(data.UnitStat))
			if got, want := decided.statLeftIn(t, rule.statWeightRule, stat), decidedDpsAlone.statLeftIn(t, dpsAlone, stat); got != want {
				t.Errorf("%s: stat %d left in round %d, want round %d, as with DPS alone targeted", c.name, stat, got, want)
			}
		}
		reloaded := newStatWeightRule(&proto.RoundRule{MaxIterations: rule.maxIterations, Weights: rule.precision})
		reloaded.Load(roundTrip(t, rule.Save()))
		if !slices.Equal(reloaded.metrics, rule.metrics) || !slices.Equal(reloaded.isReference, rule.isReference) {
			t.Errorf("%s: after Save and Load the rule targets %v with reference stats %v, want %v and %v", c.name, reloaded.metrics, reloaded.isReference, rule.metrics, rule.isReference)
		}
	}
}

// Computed again under another reference stat, a targeted metric meets the run's test once, on the final sums: HPS,
// dropped under intellect, is measured under agility, and DPS, measured under agility, drops under strength, whose weight
// is within its ± of 0. The target held neither under the new reference. Under the run's own reference each keeps its
// status, and a metric the run did not target is not tested.
func TestComputeStatWeightsTestsATargetedMetricUnderAnotherReference(t *testing.T) {
	measured, dropped := proto.EpMetricStatus_EpMetricStatusMeasured, proto.EpMetricStatus_EpMetricStatusDropped
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatIntellect, proto.Stat_StatStrength}, proto.Stat_StatAgility, proto.Stat_StatIntellect)
	madeUp := map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, hps: 1, dpsNoise: quiet, hpsNoise: quiet},
		intellectUnitStat: {dps: 2, hps: 0, dpsNoise: quiet, hpsNoise: noisy},
		strengthUnitStat:  {dps: -0.0002, hps: 2, dpsNoise: 0.5, hpsNoise: quiet},
	}
	targeted := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32, dpsMetric, hpsMetric)
	decideMadeUpRun(t, targeted, madeUpRun{stats: madeUp})
	hpsAlone := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32, hpsMetric)
	decideMadeUpRun(t, hpsAlone, madeUpRun{stats: madeUp})
	for _, c := range []struct {
		name      string
		rule      *statWeightRule
		metric    proto.EpMetric
		reference proto.Stat
		status    proto.EpMetricStatus
		targeted  bool
	}{
		{"HPS under the run's intellect", targeted, hpsMetric, proto.Stat_StatIntellect, dropped, true},
		{"HPS under agility", targeted, hpsMetric, proto.Stat_StatAgility, measured, false},
		{"DPS under the run's agility", targeted, dpsMetric, proto.Stat_StatAgility, measured, true},
		{"DPS under strength", targeted, dpsMetric, proto.Stat_StatStrength, dropped, false},
		{"untargeted DPS under strength", hpsAlone, dpsMetric, proto.Stat_StatStrength, measured, false},
	} {
		calc := c.rule.calc()
		calc.References = []*proto.EpPlanMetric{{Metric: c.metric, Reference: c.reference}}
		result := computeStatWeights(calc)
		if c.reference == proto.Stat_StatStrength && (clearOfZero(result, dpsMetric, strengthUnitStat) || EpValueOf(result, dpsMetric, strengthUnitStat).Weight == 0) {
			t.Fatalf("%s: strength weighs %v in DPS, want a weight other than 0 and within its ± of it", c.name, EpValueOf(result, dpsMetric, strengthUnitStat))
		}
		if got := metricResultOf(result, c.metric); got.Status != c.status || got.Targeted != c.targeted {
			t.Errorf("%s is %v and targeted %v, want %v and %v", c.name, got.Status, got.Targeted, c.status, c.targeted)
		}
		if value := EpValueOf(result, c.metric, agilityUnitStat); (value.Ep != 0) != (c.status == measured) || (value.EpCi != 0) != (c.status == measured) {
			t.Errorf("%s: agility's EP is %v ± %v, want one only where the metric is measured", c.name, value.Ep, value.EpCi)
		}
	}
}

// A targeted metric whose reference weight is small but clear of 0 stays targeted, its EPs hold the run past the round
// it ends in when DPS alone is targeted, and every EP in it ends within the target.
func TestStatWeightRuleKeepsAMetricWhoseReferenceWeighsLittle(t *testing.T) {
	requests, madeUp := referenceWeightRun(0.4, noisy)
	rule := &statWeightErrorRecorder{statWeightRule: madeUpStatWeightRule(requests, madeUpTarget, 50000, dpsMetric, hpsMetric)}
	decided := decideMadeUpRun(t, rule.statWeightRule, madeUpRun{stats: madeUp, decider: rule})
	dpsAlone := madeUpStatWeightRule(requests, madeUpTarget, 50000)
	decidedDpsAlone := decideMadeUpRun(t, dpsAlone, madeUpRun{stats: madeUp})
	for round, metrics := range rule.targeted {
		if !slices.Equal(metrics, []proto.EpMetric{dpsMetric, hpsMetric}) {
			t.Fatalf("round %d targets %v, want DPS and HPS", round, metrics)
		}
	}
	result := computeStatWeights(rule.calc())
	for stat := range rule.statLanes {
		if value := EpValueOf(result, hpsMetric, rule.unitStat(stat)); value.Ep == 0 || value.EpCi > madeUpTarget.EpCi {
			t.Errorf("stat %d ends at an HPS EP of %v ± %v, want one within the target", rule.unitStat(stat), value.Ep, value.EpCi)
		}
	}
	if got, dpsOnly := len(decided.decisions), len(decidedDpsAlone.decisions); got <= dpsOnly {
		t.Errorf("the run ends after %d rounds, want more than the %d it runs with DPS alone targeted", got, dpsOnly)
	}
}

// With every targeted metric dropped no EP holds a lane, and the run ends at the floor.
func TestStatWeightRuleEndsAtTheFloorWhenEveryMetricDrops(t *testing.T) {
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, 3000)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: noisy},
	}})
	if last := len(decided.decisions) - 1; last != madeUpFloorRound || !decided.decisions[last].End {
		t.Errorf("the run ends in round %d, want the floor's %d", last, madeUpFloorRound)
	}
	if len(rule.metrics) != 0 {
		t.Errorf("the rule still targets %v, want none", rule.metrics)
	}
}

// While the reference stat runs, a stat already within the target is projected to run as far as the reference: one
// more lane at the reference's count, so 4 lanes' worth against the 3 of the reference and the baseline alone.
func TestStatWeightRuleProjectsTheWaitForTheReferenceStats(t *testing.T) {
	agility := madeUpStat{dps: 1, dpsNoise: noisy}
	withHit := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, math.MaxInt32)
	decidedWithHit := decideMadeUpRun(t, withHit, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   agility,
		hitRatingUnitStat: {dps: 3, dpsNoise: quiet},
	}})
	alone := madeUpStatWeightRule(madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility}, proto.Stat_StatAgility, proto.Stat_StatAgility), madeUpTarget, math.MaxInt32)
	decidedAlone := decideMadeUpRun(t, alone, madeUpRun{stats: map[stats.UnitStat]madeUpStat{agilityUnitStat: agility}})

	reference := decidedAlone.statLeftIn(t, alone, agilityUnitStat)
	if got := decidedWithHit.statLeftIn(t, withHit, agilityUnitStat); got != reference || reference <= madeUpFloorRound {
		t.Fatalf("agility left in rounds %d and %d, want the same round after the floor", got, reference)
	}
	for round := range reference {
		if got, want := decidedWithHit.decisions[round].ProjectedIterations, decidedAlone.decisions[round].ProjectedIterations; got*3 != want*4 {
			t.Errorf("round %d projects %d with hit rating and %d without, want 4 lanes' worth against 3", round, got, want)
		}
	}
}

// The baseline stays in every round until the last stat leaves, and leaves with it in the round that ends the run.
func TestStatWeightRuleLetsTheBaselineLeaveLast(t *testing.T) {
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: quiet},
		hitRatingUnitStat: {dps: 3, dpsNoise: 2 * noisy},
	}})
	last := len(decided.decisions) - 1
	for round, decision := range decided.decisions {
		if ends := round == last; decision.End != ends || slices.Contains(decision.Leave, 0) != ends {
			t.Errorf("round %d ends %v and lets the baseline leave %v, want both only in the last round", round, decision.End, slices.Contains(decision.Leave, 0))
		}
	}
	if got := decided.statLeftIn(t, rule, hitRatingUnitStat); got != int32(last) {
		t.Errorf("the last stat left in round %d, the run ends in %d", got, last)
	}
	if got, want := decided.decisions[last].Leave, decided.live[last]; !slices.Equal(got, want) {
		t.Errorf("the last round lets %v leave, want every lane live in it, %v", got, want)
	}
}

// At the cap every lane leaves, the reference stats included, whatever the target asks.
func TestStatWeightRuleStopsAtTheCap(t *testing.T) {
	const maxIterations = 700
	rule := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, maxIterations)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: noisy},
	}})
	capRound := int32(maxIterations/rounds.BlockIterations - 1)
	if got := int32(len(decided.decisions) - 1); got != capRound || !decided.decisions[capRound].End {
		t.Fatalf("the run ends in round %d, want the cap's %d", got, capRound)
	}
	for round, decision := range decided.decisions {
		if decision.End {
			continue
		}
		if len(decision.Leave) > 0 {
			t.Errorf("round %d lets %v leave before the cap", round, decision.Leave)
		}
		if lanes := int64(len(rule.lanes)); decision.ProjectedIterations < lanes*int64(rule.floor) || decision.ProjectedIterations > lanes*maxIterations {
			t.Errorf("round %d projects %d iterations, want between the floor's %d and the cap's %d", round, decision.ProjectedIterations, lanes*int64(rule.floor), lanes*maxIterations)
		}
	}
}

// Two stats whose lanes sim the same values leave in the same round.
func TestStatWeightRuleDecidesIdenticalLanesAlike(t *testing.T) {
	requests := madeUpStatWeightRequests([]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatStrength, proto.Stat_StatStamina}, proto.Stat_StatAgility, proto.Stat_StatAgility)
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{
		stats: map[stats.UnitStat]madeUpStat{
			agilityUnitStat:  {dps: 1, dpsNoise: quiet},
			strengthUnitStat: {dps: 2, dpsNoise: 2 * noisy},
			staminaUnitStat:  {dps: 2, dpsNoise: 2 * noisy},
		},
		sharesNoiseWith: map[stats.UnitStat]stats.UnitStat{staminaUnitStat: strengthUnitStat},
	})
	strength, stamina := decided.statLeftIn(t, rule, strengthUnitStat), decided.statLeftIn(t, rule, staminaUnitStat)
	if strength != stamina || strength <= madeUpFloorRound {
		t.Errorf("strength left in round %d and stamina in %d, want the same round after the floor", strength, stamina)
	}
}

// A percent stat meets the target per rating point: crit percent, whose runs move the sim as far as crit rating's
// percent worth of rating does, leaves in crit rating's round.
func TestStatWeightRuleJudgesAPercentStatPerRatingPoint(t *testing.T) {
	critRating := stats.UnitStatFromStat(stats.CritRating)
	critPercent := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedCritPercent)
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:     &proto.Player{},
		Encounter:  &proto.Encounter{},
		SimOptions: &proto.SimOptions{Iterations: StatWeightTargetProbeIterations, RandomSeed: 1},
		Plan:       dpsPlan(proto.Stat_StatAgility, []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatCritRating}, proto.PseudoStat_PseudoStatRangedCritPercent),
	})
	rule := madeUpStatWeightRule(requests, madeUpTarget, math.MaxInt32)
	decided := decideMadeUpRun(t, rule, madeUpRun{
		stats: map[stats.UnitStat]madeUpStat{
			agilityUnitStat: {dps: 1, dpsNoise: quiet},
			critRating:      {dps: 3, dpsNoise: noisy},
			critPercent:     {dps: 3 * CritRatingPerCritPercent, dpsNoise: noisy},
		},
		sharesNoiseWith: map[stats.UnitStat]stats.UnitStat{critPercent: critRating},
	})
	rating, percent := decided.statLeftIn(t, rule, critRating), decided.statLeftIn(t, rule, critPercent)
	if rating != percent || rating <= madeUpFloorRound {
		t.Errorf("crit rating left in round %d and crit percent in %d, want the same round after the floor", rating, percent)
	}
}

// Without a target every lane runs the count and leaves in the last round, and every round projects that count.
func TestStatWeightRuleRunsAFixedCount(t *testing.T) {
	const iterations = 250
	rule := statWeightRuleOver(agilityHitRequests(), nil, iterations, iterations)
	decided := decideMadeUpRun(t, rule, madeUpRun{stats: map[stats.UnitStat]madeUpStat{
		agilityUnitStat:   {dps: 1, dpsNoise: noisy},
		hitRatingUnitStat: {dps: 3, dpsNoise: noisy},
	}})
	if len(decided.decisions) != 3 || !decided.decisions[2].End {
		t.Fatalf("decisions %+v, want 3 rounds, the last one ending the run", decided.decisions)
	}
	for round, decision := range decided.decisions[:2] {
		if len(decision.Leave) > 0 || decision.End || decision.ProjectedIterations != int64(len(rule.lanes))*iterations {
			t.Errorf("round %d decides %+v, want every lane on at %d iterations each", round, decision, iterations)
		}
	}
}

// Each lane's deaths count as whole iterations: over the floor's rounds with a target, which every lane runs, and over
// every round without one.
func TestStatWeightRuleCountsDeathsOverTheSharedRounds(t *testing.T) {
	// Lane 0 dies in 10 of every block's 100 iterations, every other lane in 30, and 90 of 100 after the floor.
	chance := func(lane, round int32) float64 {
		if round > madeUpFloorRound {
			return 0.9
		}
		return Ternary(lane == 0, 0.1, 0.3)
	}
	madeUp := map[stats.UnitStat]madeUpStat{agilityUnitStat: {dps: 1, dpsNoise: noisy}, hitRatingUnitStat: {dps: 3, dpsNoise: noisy}}

	targeted := madeUpStatWeightRule(agilityHitRequests(), madeUpTarget, 1000)
	decideMadeUpRun(t, targeted, madeUpRun{stats: madeUp, chanceOfDeath: chance})
	calc := targeted.calc()
	if calc.BaseChanceOfDeath != 0.1 || calc.StatPairs[0].High.ChanceOfDeath != 0.3 {
		t.Errorf("Target ±: chances of death %v and %v past the floor, want the floor's 0.1 and 0.3", calc.BaseChanceOfDeath, calc.StatPairs[0].High.ChanceOfDeath)
	}

	fixed := statWeightRuleOver(agilityHitRequests(), nil, 1000, 1000)
	decideMadeUpRun(t, fixed, madeUpRun{stats: madeUp, chanceOfDeath: chance})
	calc = fixed.calc()
	if calc.BaseChanceOfDeath != 0.5 || calc.StatPairs[0].High.ChanceOfDeath != 0.6 {
		t.Errorf("fixed: chances of death %v and %v, want every round's 0.5 and 0.6", calc.BaseChanceOfDeath, calc.StatPairs[0].High.ChanceOfDeath)
	}
}
