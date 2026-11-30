package core

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

// A distribution over values, with the aggregate data a sim result carries.
func statWeightDistribution(values []float64) *proto.DistributionMetrics {
	var aggr aggregator
	for _, value := range values {
		aggr.add(value)
	}
	mean, stdev := aggr.meanAndStdDev()
	return &proto.DistributionMetrics{Avg: mean, Stdev: stdev, AllValues: values, AggregatorData: &proto.AggregatorData{N: int32(aggr.n), SumSq: aggr.sumSq}}
}

func statWeightMetrics(dps float64) *proto.UnitMetrics {
	distribution := func(v float64) *proto.DistributionMetrics {
		return statWeightDistribution([]float64{v, v})
	}
	return &proto.UnitMetrics{Dps: distribution(dps), Hps: distribution(0), Threat: distribution(0), Dtps: distribution(0), Tmi: distribution(0)}
}

func statWeightResult(dps float64) *proto.RaidSimResult {
	return &proto.RaidSimResult{RaidMetrics: &proto.RaidMetrics{Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{statWeightMetrics(dps)}}}}}
}

// A stat's runs below and above the baseline; low is nil for a stat simulated above it only.
type statWeightStatRuns struct {
	statData  *proto.StatWeightsStatData
	low, high *proto.RaidSimResult
}

func isHitRatingRuns(runs statWeightStatRuns) bool {
	return runs.statData.UnitStat == int32(hitRatingUnitStat)
}

// A whole stat run paired with the baseline's first iterations, with the run's own chance of death.
func pairStatWeightRun(baseline statWeightRunValues, run *proto.RaidSimResult) *proto.StatWeightsSidePairs {
	var pairs statWeightPairs
	pairs.add(baseline, statWeightValuesOf(run))
	side := pairs.proto()
	side.ChanceOfDeath = run.RaidMetrics.Parties[0].Players[0].ChanceOfDeath
	return side
}

// The calc request for stat runs over the baseline's first iterations.
func pairedStatWeightCalc(requests *proto.StatWeightRequestsData, base *proto.RaidSimResult, runs []statWeightStatRuns) *proto.StatWeightsCalcRequest {
	baseline := statWeightValuesOf(base)
	calc := &proto.StatWeightsCalcRequest{
		EpReferenceStat:    requests.EpReferenceStat,
		HpsReferenceStat:   requests.HpsReferenceStat,
		ProbeIterations:    int32(len(baseline[0])),
		BaselineIterations: int32(len(baseline[0])),
		BaseChanceOfDeath:  base.RaidMetrics.Parties[0].Players[0].ChanceOfDeath,
	}
	for _, statRuns := range runs {
		pairs := &proto.StatWeightsStatPairs{StatData: statRuns.statData, High: pairStatWeightRun(baseline, statRuns.high)}
		if statRuns.low != nil {
			pairs.Low = pairStatWeightRun(baseline, statRuns.low)
		}
		calc.StatPairs = append(calc.StatPairs, pairs)
	}
	return calc
}

const syntheticBaselineDps = 1000.0

// Builds the stat weight requests and answers each sub-sim with what run gives for its stat and modifier,
// the baseline at a modifier of 0.
func syntheticStatWeightCalc(statsToWeigh []proto.Stat, pseudoStatsToWeigh []proto.PseudoStat, run func(stats.UnitStat, float64) *proto.RaidSimResult) (*proto.StatWeightRequestsData, *proto.StatWeightsCalcRequest) {
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:             &proto.Player{},
		Encounter:          &proto.Encounter{},
		SimOptions:         &proto.SimOptions{Iterations: 10, RandomSeed: 1},
		StatsToWeigh:       statsToWeigh,
		PseudoStatsToWeigh: pseudoStatsToWeigh,
		EpReferenceStat:    proto.Stat_StatAgility,
		HpsReferenceStat:   proto.Stat_StatAgility,
	})

	var runs []statWeightStatRuns
	for _, request := range requests.StatSimRequests {
		stat := stats.UnitStatFromIdx(int(request.StatData.UnitStat))
		statRuns := statWeightStatRuns{statData: request.StatData, high: run(stat, request.StatData.ModHigh)}
		if request.RequestLow != nil {
			statRuns.low = run(stat, request.StatData.ModLow)
		}
		runs = append(runs, statRuns)
	}

	return requests, pairedStatWeightCalc(requests, run(agilityUnitStat, 0), runs)
}

// Computes the weights with each sub-sim at the DPS dpsGain gives its stat and modifier over the baseline.
func runSyntheticStatWeightsWithDpsGain(statsToWeigh []proto.Stat, pseudoStatsToWeigh []proto.PseudoStat, dpsGain func(stats.UnitStat, float64) float64) (*proto.StatWeightRequestsData, *proto.StatWeightsResult) {
	requests, calc := syntheticStatWeightCalc(statsToWeigh, pseudoStatsToWeigh, func(stat stats.UnitStat, mod float64) *proto.RaidSimResult {
		return statWeightResult(syntheticBaselineDps + dpsGain(stat, mod))
	})
	return requests, computeStatWeights(calc)
}

// Computes the weights with every stat worth its dpsPerPoint for each point, however many it gains.
func runSyntheticStatWeights(t *testing.T, statsToWeigh []proto.Stat, pseudoStatsToWeigh []proto.PseudoStat, dpsPerPoint map[stats.UnitStat]float64) (*proto.StatWeightRequestsData, *proto.StatWeightsResult) {
	t.Helper()
	return runSyntheticStatWeightsWithDpsGain(statsToWeigh, pseudoStatsToWeigh, func(stat stats.UnitStat, mod float64) float64 {
		return dpsPerPoint[stat] * mod
	})
}

func protoUnitStat(unitStats *proto.UnitStats, stat stats.UnitStat) float64 {
	if stat.IsStat() {
		return unitStats.Stats[stat.StatIdx()]
	}
	return unitStats.PseudoStats[stat.PseudoStatIdx()]
}

func simulatesStat(requests *proto.StatWeightRequestsData, stat stats.UnitStat) bool {
	for _, request := range requests.StatSimRequests {
		if request.StatData.UnitStat == int32(stat) {
			return true
		}
	}
	return false
}

var (
	agilityUnitStat   = stats.UnitStatFromStat(stats.Agility)
	hitRatingUnitStat = stats.UnitStatFromStat(stats.HitRating)
	meleeHitUnitStat  = stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMeleeHitPercent)
	rangedHitUnitStat = stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedHitPercent)
	holyHitUnitStat   = stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatSchoolHitPercentHoly)
)

// A spec weighing melee and ranged hit percent, or a hunter weighing ranged hit percent alone, still
// simulates hit rating, and its weight is that sim's answer. Each percent sub-sim measures its own
// channel, so the rating is simulated directly to value all of its channels at once.
func TestStatWeightsSimulateHitRatingBesideItsPercents(t *testing.T) {
	for _, c := range []struct {
		name        string
		percents    []proto.PseudoStat
		dpsPerPoint map[stats.UnitStat]float64
		want        map[string]float64
	}{
		{"melee and ranged hit", []proto.PseudoStat{proto.PseudoStat_PseudoStatMeleeHitPercent, proto.PseudoStat_PseudoStatRangedHitPercent},
			map[stats.UnitStat]float64{agilityUnitStat: 1, hitRatingUnitStat: 3, meleeHitUnitStat: 25, rangedHitUnitStat: 10},
			map[string]float64{"hit rating weight": 3, "hit rating EP": 3, "melee hit percent weight": 25, "ranged hit percent weight": 10}},
		{"ranged hit alone", []proto.PseudoStat{proto.PseudoStat_PseudoStatRangedHitPercent},
			map[stats.UnitStat]float64{agilityUnitStat: 1, hitRatingUnitStat: 2, rangedHitUnitStat: 18},
			map[string]float64{"hit rating weight": 2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			requests, result := runSyntheticStatWeights(t, []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating}, c.percents, c.dpsPerPoint)

			if !simulatesStat(requests, hitRatingUnitStat) {
				t.Fatal("no sub-sim for hit rating")
			}
			got := map[string]float64{
				"hit rating weight":         protoUnitStat(result.Dps.Weights, hitRatingUnitStat),
				"hit rating EP":             protoUnitStat(result.Dps.EpValues, hitRatingUnitStat),
				"melee hit percent weight":  protoUnitStat(result.Dps.Weights, meleeHitUnitStat),
				"ranged hit percent weight": protoUnitStat(result.Dps.Weights, rangedHitUnitStat),
			}
			for name, want := range c.want {
				if math.Abs(got[name]-want) > 1e-9 {
					t.Errorf("%s = %v, want %v", name, got[name], want)
				}
			}
		})
	}
}

// A school hit weight and EP are per percentage point, like every other percent's.
func TestStatWeightsWeighSchoolHitPerPercent(t *testing.T) {
	_, result := runSyntheticStatWeights(t,
		[]proto.Stat{proto.Stat_StatAgility},
		[]proto.PseudoStat{proto.PseudoStat_PseudoStatSchoolHitPercentHoly},
		map[stats.UnitStat]float64{agilityUnitStat: 1, holyHitUnitStat: 23.2})

	if got := protoUnitStat(result.Dps.Weights, holyHitUnitStat); math.Abs(got-23.2) > 1e-9 {
		t.Errorf("Holy hit weight = %v, want 23.2 per percent", got)
	}
	if got := protoUnitStat(result.Dps.EpValues, holyHitUnitStat); math.Abs(got-23.2) > 1e-9 {
		t.Errorf("Holy hit EP = %v, want 23.2 per percent", got)
	}
}

// A percent the spec weighs without its rating leaves the rating unweighed.
func TestStatWeightsLeaveAnUnrequestedRatingAtZero(t *testing.T) {
	requests, result := runSyntheticStatWeights(t,
		[]proto.Stat{proto.Stat_StatAgility},
		[]proto.PseudoStat{proto.PseudoStat_PseudoStatMeleeHitPercent},
		map[stats.UnitStat]float64{agilityUnitStat: 1, meleeHitUnitStat: 25})

	if simulatesStat(requests, hitRatingUnitStat) {
		t.Error("a sub-sim for hit rating, which the request does not weigh")
	}
	if got := protoUnitStat(result.Dps.Weights, hitRatingUnitStat); got != 0 {
		t.Errorf("hit rating weight = %v, want 0", got)
	}
}

// Hit and expertise, as ratings and as percents, are simulated above the baseline only, and every other
// stat this request weighs on both sides.
func TestStatWeightsSimulateHitAndExpertiseAboveTheBaselineOnly(t *testing.T) {
	aboveOnly := []stats.UnitStat{
		hitRatingUnitStat,
		stats.UnitStatFromStat(stats.ExpertiseRating),
		meleeHitUnitStat,
		rangedHitUnitStat,
		stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatSpellHitPercent),
		holyHitUnitStat,
		stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatExpertisePercent),
	}
	requests, _ := runSyntheticStatWeights(t,
		[]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating, proto.Stat_StatExpertiseRating, proto.Stat_StatCritRating},
		[]proto.PseudoStat{
			proto.PseudoStat_PseudoStatMeleeHitPercent,
			proto.PseudoStat_PseudoStatRangedHitPercent,
			proto.PseudoStat_PseudoStatSpellHitPercent,
			proto.PseudoStat_PseudoStatSchoolHitPercentHoly,
			proto.PseudoStat_PseudoStatExpertisePercent,
			proto.PseudoStat_PseudoStatMeleeCritPercent,
			proto.PseudoStat_PseudoStatMainHandDps,
		},
		map[stats.UnitStat]float64{agilityUnitStat: 1})

	for _, request := range requests.StatSimRequests {
		stat := stats.UnitStatFromIdx(int(request.StatData.UnitStat))
		wantAboveOnly := slices.Contains(aboveOnly, stat)
		if got := request.RequestLow == nil; got != wantAboveOnly {
			t.Errorf("stat %d has no run below the baseline = %v, want %v", stat, got, wantAboveOnly)
		}
		if got := request.StatData.ModLow == 0; got != wantAboveOnly {
			t.Errorf("stat %d ModLow = %v, want it 0 = %v", stat, request.StatData.ModLow, wantAboveOnly)
		}
		if request.StatData.ModHigh <= 0 {
			t.Errorf("stat %d ModHigh = %v, want a run above the baseline", stat, request.StatData.ModHigh)
		}
	}
}

// The result reports how far each stat's runs moved it, also for a hard-capped stat that gets no weight.
func TestStatWeightsReportEachStatsSteps(t *testing.T) {
	_, result := runSyntheticStatWeights(t,
		[]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		nil,
		map[stats.UnitStat]float64{agilityUnitStat: 1})

	if got := protoUnitStat(result.StepAbove, agilityUnitStat); got != 10 {
		t.Errorf("agility step above = %v, want 10", got)
	}
	if got := protoUnitStat(result.StepBelow, agilityUnitStat); got != -10 {
		t.Errorf("agility step below = %v, want -10", got)
	}
	if got := protoUnitStat(result.Dps.Weights, hitRatingUnitStat); got != 0 {
		t.Fatalf("hit rating weight = %v, want the hard cap's 0", got)
	}
	if got := protoUnitStat(result.StepAbove, hitRatingUnitStat); got != 10 {
		t.Errorf("hit rating step above = %v, want 10", got)
	}
	if got := protoUnitStat(result.StepBelow, hitRatingUnitStat); got != 0 {
		t.Errorf("hit rating step below = %v, want 0", got)
	}
}

func TestStatWeightsRunEveryRequestAtAFixedCount(t *testing.T) {
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:          &proto.Player{},
		Encounter:       &proto.Encounter{},
		SimOptions:      &proto.SimOptions{Iterations: 1000, RandomSeed: 1, Precision: &proto.SimPrecision{TargetErrorPct: 0.2}},
		StatsToWeigh:    []proto.Stat{proto.Stat_StatStrength, proto.Stat_StatHitRating},
		EpReferenceStat: proto.Stat_StatStrength,
	})
	sims := []*proto.RaidSimRequest{requests.BaseRequest}
	for _, request := range requests.StatSimRequests {
		sims = append(sims, request.RequestHigh)
		if request.RequestLow != nil {
			sims = append(sims, request.RequestLow)
		}
	}
	for _, sim := range sims {
		if sim.SimOptions.Precision != nil {
			t.Fatalf("a stat weight request carries precision %v, want none", sim.SimOptions.Precision)
		}
	}
}

// A rating with a percent steps by its rating per percent and a percent pseudo stat by 1; defense, agility, armor penetration and weapon DPS keep their own steps.
func TestStatWeightsStepEachPercentStatByOnePercent(t *testing.T) {
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:     &proto.Player{},
		Encounter:  &proto.Encounter{},
		SimOptions: &proto.SimOptions{Iterations: 2, RandomSeed: 1},
		StatsToWeigh: []proto.Stat{
			proto.Stat_StatCritRating,
			proto.Stat_StatDodgeRating,
			proto.Stat_StatParryRating,
			proto.Stat_StatBlockRating,
			proto.Stat_StatHitRating,
			proto.Stat_StatHasteRating,
			proto.Stat_StatExpertiseRating,
			proto.Stat_StatDefenseRating,
			proto.Stat_StatAgility,
			proto.Stat_StatArmorPenetration,
		},
		PseudoStatsToWeigh: []proto.PseudoStat{
			proto.PseudoStat_PseudoStatRangedCritPercent,
			proto.PseudoStat_PseudoStatRangedHitPercent,
			proto.PseudoStat_PseudoStatMainHandDps,
		},
		EpReferenceStat:  proto.Stat_StatAgility,
		HpsReferenceStat: proto.Stat_StatAgility,
	})

	for _, c := range []struct {
		name string
		stat stats.UnitStat
		want float64
	}{
		{"crit rating", stats.UnitStatFromStat(stats.CritRating), CritRatingPerCritPercent},
		{"dodge rating", stats.UnitStatFromStat(stats.DodgeRating), DodgeRatingPerDodgePercent},
		{"parry rating", stats.UnitStatFromStat(stats.ParryRating), ParryRatingPerParryPercent},
		{"block rating", stats.UnitStatFromStat(stats.BlockRating), BlockRatingPerBlockPercent},
		{"hit rating", hitRatingUnitStat, HitRatingPerHitPercent},
		{"haste rating", stats.UnitStatFromStat(stats.HasteRating), HasteRatingPerHastePercent},
		{"expertise rating", stats.UnitStatFromStat(stats.ExpertiseRating), ExpertiseRatingPerExpertisePercent},
		{"defense rating", stats.UnitStatFromStat(stats.DefenseRating), 10},
		{"agility", agilityUnitStat, 10},
		{"armor penetration", stats.UnitStatFromStat(stats.ArmorPenetration), 100},
		{"ranged crit percent", stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedCritPercent), 1},
		{"ranged hit percent", rangedHitUnitStat, 1},
		{"main hand DPS", stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMainHandDps), 5},
	} {
		i := slices.IndexFunc(requests.StatSimRequests, func(r *proto.StatWeightsStatRequestData) bool {
			return r.StatData.UnitStat == int32(c.stat)
		})
		if i < 0 {
			t.Errorf("%s has no sub-sim", c.name)
			continue
		}
		if got := requests.StatSimRequests[i].StatData.ModHigh; got != c.want {
			t.Errorf("%s steps by %v, want %v", c.name, got, c.want)
		}
	}
}

// Only a stat with a rating per percent, weapon DPS or a hand's weapon skill has a step to weigh it by; anything
// else, like a per-hand sheet value or reduced crit taken, panics.
func TestStatWeightsRefuseAnUnsupportedPseudoStat(t *testing.T) {
	for _, pseudoStat := range []proto.PseudoStat{
		proto.PseudoStat_PseudoStatMainHandHitRating,
		proto.PseudoStat_PseudoStatOffHandHitPercent,
		proto.PseudoStat_PseudoStatOffHandCritPercent,
		proto.PseudoStat_PseudoStatReducedCritTakenPercent,
	} {
		t.Run(pseudoStat.String(), func(t *testing.T) {
			defer func() {
				message, _ := recover().(string)
				if !strings.Contains(message, "Unsupported PseudoStat") {
					t.Errorf("panic = %q, want the unsupported pseudo stat one", message)
				}
			}()
			buildStatWeightRequests(&proto.StatWeightsRequest{
				Player:             &proto.Player{},
				Encounter:          &proto.Encounter{},
				SimOptions:         &proto.SimOptions{Iterations: 2, RandomSeed: 1},
				PseudoStatsToWeigh: []proto.PseudoStat{pseudoStat},
			})
		})
	}
}

// A hand's weapon skill is weighed per skill point from two points above the baseline. A hand that neither the
// gear nor the item swap puts a weapon in, by the sim's rule, gets no run: an empty hand, a shield or a
// held-in-off-hand item.
func TestStatWeightsWeighEachHandsWeaponSkillPerPoint(t *testing.T) {
	mhSkill := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMainHandWeaponSkill)
	ohSkill := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatOffHandWeaponSkill)
	const sword, shield, heldInOffHand = 900001, 900002, 900003
	database := &proto.SimDatabase{Items: []*proto.SimItem{
		{Id: sword, WeaponType: proto.WeaponType_WeaponTypeSword},
		{Id: shield, WeaponType: proto.WeaponType_WeaponTypeShield},
		{Id: heldInOffHand, WeaponType: proto.WeaponType_WeaponTypeOffHand},
	}}
	gear := func(mainHand, offHand int32) []*proto.ItemSpec {
		items := make([]*proto.ItemSpec, len(proto.ItemSlot_name))
		for slot := range items {
			items[slot] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotMainHand].Id = mainHand
		items[proto.ItemSlot_ItemSlotOffHand].Id = offHand
		return items
	}
	weaponSkillRequests := func(player *proto.Player) *proto.StatWeightRequestsData {
		player.Database = database
		return buildStatWeightRequests(&proto.StatWeightsRequest{
			Player:             player,
			Encounter:          &proto.Encounter{},
			SimOptions:         &proto.SimOptions{Iterations: 10, RandomSeed: 1},
			StatsToWeigh:       []proto.Stat{proto.Stat_StatAgility},
			PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandWeaponSkill, proto.PseudoStat_PseudoStatOffHandWeaponSkill},
			EpReferenceStat:    proto.Stat_StatAgility,
			HpsReferenceStat:   proto.Stat_StatAgility,
		})
	}

	requests := weaponSkillRequests(&proto.Player{Equipment: &proto.EquipmentSpec{Items: gear(sword, sword)}})
	for _, hand := range []struct {
		name string
		stat stats.UnitStat
	}{{"main hand", mhSkill}, {"off hand", ohSkill}} {
		i := slices.IndexFunc(requests.StatSimRequests, func(r *proto.StatWeightsStatRequestData) bool { return r.StatData.UnitStat == int32(hand.stat) })
		if i < 0 {
			t.Errorf("no run for the %s weapon skill", hand.name)
			continue
		}
		request := requests.StatSimRequests[i]
		if request.RequestLow != nil || request.StatData.ModHigh != 2 {
			t.Errorf("%s weapon skill runs below the baseline = %v and steps by %v, want two points above it only", hand.name, request.RequestLow != nil, request.StatData.ModHigh)
		}
		if got := protoUnitStat(request.RequestHigh.Raid.Parties[0].Players[0].BonusStats, hand.stat); got != 2 {
			t.Errorf("%s weapon skill run carries %v bonus points, want 2", hand.name, got)
		}
	}

	dpsPerPoint := map[stats.UnitStat]float64{agilityUnitStat: 2, mhSkill: 7, ohSkill: 3}
	var runs []statWeightStatRuns
	for _, request := range requests.StatSimRequests {
		stat := stats.UnitStatFromIdx(int(request.StatData.UnitStat))
		statRuns := statWeightStatRuns{statData: request.StatData, high: statWeightResult(syntheticBaselineDps + dpsPerPoint[stat]*request.StatData.ModHigh)}
		if request.RequestLow != nil {
			statRuns.low = statWeightResult(syntheticBaselineDps + dpsPerPoint[stat]*request.StatData.ModLow)
		}
		runs = append(runs, statRuns)
	}
	result := computeStatWeights(pairedStatWeightCalc(requests, statWeightResult(syntheticBaselineDps), runs))
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"main hand weapon skill weight", protoUnitStat(result.Dps.Weights, mhSkill), 7},
		{"main hand weapon skill EP", protoUnitStat(result.Dps.EpValues, mhSkill), 3.5},
		{"off hand weapon skill weight", protoUnitStat(result.Dps.Weights, ohSkill), 3},
		{"off hand weapon skill EP", protoUnitStat(result.Dps.EpValues, ohSkill), 1.5},
	} {
		if math.Abs(c.got-c.want) > 1e-9 {
			t.Errorf("%s = %v, want %v per point", c.name, c.got, c.want)
		}
	}

	for _, c := range []struct {
		name          string
		offHand       int32
		swapOffHand   int32
		swapEnabled   bool
		weighsOffHand bool
	}{
		{"empty off hand", 0, 0, false, false},
		{"shield", shield, 0, false, false},
		{"held-in-off-hand item", heldInOffHand, 0, false, false},
		{"shield with a swap shield", shield, shield, true, false},
		{"shield with a swap weapon", shield, sword, true, true},
		{"shield with a swap weapon, swap off", shield, sword, false, false},
	} {
		requests := weaponSkillRequests(&proto.Player{
			Equipment:      &proto.EquipmentSpec{Items: gear(sword, c.offHand)},
			EnableItemSwap: c.swapEnabled,
			ItemSwap:       &proto.ItemSwap{Items: gear(0, c.swapOffHand)},
		})
		if got := simulatesStat(requests, ohSkill); got != c.weighsOffHand {
			t.Errorf("%s: off hand weapon skill has a run = %v, want %v", c.name, got, c.weighsOffHand)
		}
	}
}

// Inside the last step before a cap, a percent and its rating both read what the points left are worth.
func TestStatWeightsAgreeOnAPercentAndItsRatingNearACap(t *testing.T) {
	const dpsPerRating = 3.0
	const ratingToCap = 5.0
	_, result := runSyntheticStatWeightsWithDpsGain(
		[]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		[]proto.PseudoStat{proto.PseudoStat_PseudoStatRangedHitPercent},
		func(stat stats.UnitStat, mod float64) float64 {
			switch stat {
			case hitRatingUnitStat:
				return dpsPerRating * math.Min(mod, ratingToCap)
			case rangedHitUnitStat:
				return dpsPerRating * math.Min(mod*HitRatingPerHitPercent, ratingToCap)
			}
			return mod
		})

	rating := protoUnitStat(result.Dps.Weights, hitRatingUnitStat)
	percentPerRating := protoUnitStat(result.Dps.Weights, rangedHitUnitStat) / HitRatingPerHitPercent
	if rating <= 0 || math.Abs(percentPerRating-rating) > 1e-9 {
		t.Errorf("ranged hit percent per rating = %v, hit rating = %v, want them equal and above 0", percentPerRating, rating)
	}
}

// A stat simulated below and above its baseline pools both sides' samples, and hit rating has only the
// side above.
func TestStatWeightsReportSampleCounts(t *testing.T) {
	_, result := runSyntheticStatWeights(t,
		[]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		nil,
		map[stats.UnitStat]float64{agilityUnitStat: 1, hitRatingUnitStat: 3})

	perSide := float64(len(statWeightMetrics(syntheticBaselineDps).Dps.AllValues))
	if got := protoUnitStat(result.SampleCounts, agilityUnitStat); got != 2*perSide {
		t.Errorf("agility samples = %v, want %v", got, 2*perSide)
	}
	if got := protoUnitStat(result.SampleCounts, hitRatingUnitStat); got != perSide {
		t.Errorf("hit rating samples = %v, want %v", got, perSide)
	}
}

func statWeightRun(dps []float64) *proto.RaidSimResult {
	return statWeightRunWithHps(dps, make([]float64, len(dps)))
}

func statWeightRunWithHps(dps, hps []float64) *proto.RaidSimResult {
	zeros := make([]float64, len(dps))
	return &proto.RaidSimResult{RaidMetrics: &proto.RaidMetrics{Parties: []*proto.PartyMetrics{{Players: []*proto.UnitMetrics{{
		Dps:    statWeightDistribution(dps),
		Hps:    statWeightDistribution(hps),
		Threat: statWeightDistribution(zeros),
		Dtps:   statWeightDistribution(zeros),
		Tmi:    statWeightDistribution(zeros),
	}}}}}}
}

// A block pairs each of its iterations with the baseline block's at the same seed, metric by metric.
func TestStatWeightPairsFoldEachIterationWithTheBaselines(t *testing.T) {
	baseline := statWeightValuesOf(statWeightRunWithHps([]float64{1000, 1010}, []float64{4, 5}))
	var pairs statWeightPairs
	pairs.add(baseline, statWeightValuesOf(statWeightRunWithHps([]float64{995, 1013}, []float64{6, 3})))

	want := &proto.StatWeightsSidePairs{
		Dps:  &proto.StatWeightsPairedSums{N: 2, Sum: -5 + 3, SumSq: 5*5 + 3*3},
		Hps:  &proto.StatWeightsPairedSums{N: 2, Sum: 2 - 2, SumSq: 2*2 + 2*2},
		Tps:  &proto.StatWeightsPairedSums{N: 2},
		Dtps: &proto.StatWeightsPairedSums{N: 2},
		Tmi:  &proto.StatWeightsPairedSums{N: 2},
	}
	if got := pairs.proto(); !googleProto.Equal(got, want) {
		t.Errorf("pairs = %v, want %v", got, want)
	}
}

// Pairs folded block by block hold the bits of one fold over the whole run, the sums one unsplit run per lane gives.
func TestStatWeightPairsFoldedByBlockKeepTheBitsOfOneFold(t *testing.T) {
	const iterations = 250
	rand := NewSplitMix(7)
	values := func() []float64 {
		v := make([]float64, iterations)
		for i := range v {
			v[i] = 1000 * rand.NextFloat64()
		}
		return v
	}
	baseline, run := statWeightValuesOf(statWeightRunWithHps(values(), values())), statWeightValuesOf(statWeightRunWithHps(values(), values()))

	var pairs statWeightPairs
	for start := 0; start < iterations; start += 100 {
		end := min(start+100, iterations)
		var baseBlock, runBlock statWeightRunValues
		for metric := range baseline {
			baseBlock[metric], runBlock[metric] = baseline[metric][start:end], run[metric][start:end]
		}
		pairs.add(baseBlock, runBlock)
	}
	for metric := range baseline {
		var aggr aggregator
		for i, value := range run[metric] {
			aggr.add(value - baseline[metric][i])
		}
		if got := pairs[metric]; int(got.N) != aggr.n || got.Sum != aggr.sum || got.SumSq != aggr.sumSq {
			t.Errorf("metric %d pairs by block = %+v, want one fold's %+v", metric, got, aggr)
		}
	}
}

var noisyDpsPerPoint = map[stats.UnitStat]float64{agilityUnitStat: 1, hitRatingUnitStat: 3}

// Agility, the reference, simulated below and above the baseline, and hit rating above it only.
func noisyStatWeightRequests() *proto.StatWeightRequestsData {
	return buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:           &proto.Player{},
		Encounter:        &proto.Encounter{},
		SimOptions:       &proto.SimOptions{Iterations: 2, RandomSeed: 1},
		StatsToWeigh:     []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		EpReferenceStat:  proto.Stat_StatAgility,
		HpsReferenceStat: proto.Stat_StatAgility,
	})
}

// The baseline and every stat's runs over iterations [from, to). Each iteration has a DPS shared by
// all runs, and each run adds its stat's worth and noise of its own, so the paired differences vary.
func noisyStatWeightResults(requests *proto.StatWeightRequestsData, from, to int) (*proto.RaidSimResult, []statWeightStatRuns) {
	values := func(run int, shift float64) []float64 {
		var dps []float64
		for i := from; i < to; i++ {
			dps = append(dps, syntheticBaselineDps+float64((i*7)%13)+shift+float64(((i+1)*(run+3)*5)%7))
		}
		return dps
	}

	var runs []statWeightStatRuns
	for j, request := range requests.StatSimRequests {
		worth := noisyDpsPerPoint[stats.UnitStatFromIdx(int(request.StatData.UnitStat))]
		statRuns := statWeightStatRuns{
			statData: request.StatData,
			high:     statWeightRun(values(2*j+2, worth*request.StatData.ModHigh)),
		}
		if request.RequestLow != nil {
			statRuns.low = statWeightRun(values(2*j+1, worth*request.StatData.ModLow))
		}
		runs = append(runs, statRuns)
	}
	return statWeightRun(values(0, 0)), runs
}

func noisyStatWeightCalc(perSide int) *proto.StatWeightsCalcRequest {
	requests := noisyStatWeightRequests()
	base, runs := noisyStatWeightResults(requests, 0, perSide)
	return pairedStatWeightCalc(requests, base, runs)
}

// A stat whose run above the baseline repeats it has hit a hard cap and gets no weight. One whose
// differences only cancel out is weighed, as is one that moves threat or DTPS alone.
func TestStatWeightsSkipAStatWhoseRunRepeatsTheBaseline(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	base, runs := noisyStatWeightResults(requests, 0, perSide)
	baseDps := base.RaidMetrics.Parties[0].Players[0].Dps.AllValues
	hit := slices.IndexFunc(runs, isHitRatingRuns)

	runs[hit].high = statWeightRun(slices.Clone(baseDps))
	capped := computeStatWeights(pairedStatWeightCalc(requests, base, runs))
	if got := protoUnitStat(capped.SampleCounts, hitRatingUnitStat); got != 0 {
		t.Errorf("hard-capped hit rating has %v samples, want none", got)
	}
	if got := protoUnitStat(capped.Dps.Weights, hitRatingUnitStat); got != 0 {
		t.Errorf("hard-capped hit rating weight = %v, want 0", got)
	}

	cancelling := slices.Clone(baseDps)
	for i := range cancelling {
		cancelling[i] += float64(1 - 2*(i%2))
	}
	runs[hit].high = statWeightRun(cancelling)
	weighed := computeStatWeights(pairedStatWeightCalc(requests, base, runs))
	if got := protoUnitStat(weighed.SampleCounts, hitRatingUnitStat); got != perSide {
		t.Errorf("hit rating whose differences cancel out has %v samples, want %d", got, perSide)
	}

	for _, metric := range []string{"threat", "DTPS"} {
		moved := make([]float64, perSide)
		for i := range moved {
			moved[i] = float64(i % 3)
		}
		runs[hit].high = statWeightRun(slices.Clone(baseDps))
		player := runs[hit].high.RaidMetrics.Parties[0].Players[0]
		if metric == "threat" {
			player.Threat = statWeightDistribution(moved)
		} else {
			player.Dtps = statWeightDistribution(moved)
		}
		weighed := computeStatWeights(pairedStatWeightCalc(requests, base, runs))
		if got := protoUnitStat(weighed.SampleCounts, hitRatingUnitStat); got != perSide {
			t.Errorf("hit rating that moves only %s has %v samples, want %d", metric, got, perSide)
		}
	}
}

// A target of 0 or below, or one that is not a number, plans nothing.
func TestStatWeightTopUpPlanNeedsATargetAboveZero(t *testing.T) {
	calc := noisyStatWeightCalc(20)
	if plan := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: &proto.StatWeightsTarget{EpCi: 1e-3}}); len(plan.Stats) == 0 {
		t.Fatal("a target above 0 plans nothing, want a top-up")
	}
	for _, target := range []float64{0, -0.01, math.NaN()} {
		if plan := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: &proto.StatWeightsTarget{EpCi: target}}); len(plan.Stats) != 0 {
			t.Errorf("target %v plans %v, want nothing", target, plannedIterations(plan))
		}
	}
}

// The progress counts stay in the int32 range and keep their ratio past it.
func TestStatWeightProgressCountsFitInt32(t *testing.T) {
	if done, total := statWeightProgressCounts(250, 1000); done != 250 || total != 1000 {
		t.Errorf("progress 250/1000 = %v/%v, want it as is", done, total)
	}
	total := 3 * int64(math.MaxInt32)
	done, scaledTotal := statWeightProgressCounts(total/3, total)
	if scaledTotal != math.MaxInt32 || done <= 0 || math.Abs(float64(done)/float64(scaledTotal)-1.0/3) > 1e-6 {
		t.Errorf("progress %v/%v = %v/%v, want a third of MaxInt32", total/3, total, done, scaledTotal)
	}
}

func shownEpCi(result *proto.StatWeightsResult, stat stats.UnitStat) float64 {
	return StatWeightZ90 * protoUnitStat(result.Dps.EpValuesStdev, stat) / math.Sqrt(protoUnitStat(result.SampleCounts, stat))
}

func plannedIterations(plan *proto.StatWeightsTopUpPlan) map[stats.UnitStat]int32 {
	planned := make(map[stats.UnitStat]int32)
	for _, stat := range plan.Stats {
		planned[stats.UnitStatFromIdx(int(stat.UnitStat))] = stat.Iterations
	}
	return planned
}

// Every stat is sized at the target per rating point, so a percent and its rating plan the same count, and
// agility, which has no percent, the count its own stdev per point asks for.
func TestStatWeightTopUpPlanSizesEveryStatAtTheTargetPerRatingPoint(t *testing.T) {
	const perSide = 20
	_, calc := syntheticStatWeightCalc(
		[]proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		[]proto.PseudoStat{proto.PseudoStat_PseudoStatRangedHitPercent, proto.PseudoStat_PseudoStatRangedCritPercent, proto.PseudoStat_PseudoStatExpertisePercent},
		func(_ stats.UnitStat, mod float64) *proto.RaidSimResult {
			values := make([]float64, perSide)
			for i := range values {
				values[i] = syntheticBaselineDps + mod
				if mod > 0 {
					values[i] += float64(i%5) - 2
				}
			}
			return statWeightRun(values)
		})

	const target = 0.0001
	plan := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: &proto.StatWeightsTarget{EpCi: target}})
	planned := plannedIterations(plan)
	hitRating := planned[hitRatingUnitStat]
	if hitRating == 0 {
		t.Fatal("hit rating needs no top-up, want one to compare the percents against")
	}
	if got := planned[rangedHitUnitStat]; got < hitRating-1 || got > hitRating+1 {
		t.Errorf("ranged hit percent planned %d iterations, want hit rating's %d", got, hitRating)
	}
	result := computeStatWeights(calc)
	for _, c := range []struct {
		stat             stats.UnitStat
		ratingPerPercent float64
		stdevPerPercent  bool
		sides            float64
	}{
		{agilityUnitStat, 1, false, 2},
		{stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedCritPercent), CritRatingPerCritPercent, true, 2},
		{stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatExpertisePercent), ExpertiseRatingPerExpertisePercent, true, 1},
	} {
		stdevPerPoint := protoUnitStat(result.Dps.EpValuesStdev, c.stat)
		if c.stdevPerPercent {
			stdevPerPoint /= c.ratingPerPercent
		}
		want := int32(math.Ceil(math.Pow(StatWeightZ90*stdevPerPoint/target, 2) / c.sides))
		if got := planned[c.stat]; got != want {
			t.Errorf("stat %d planned %d iterations, want %d", c.stat, got, want)
		}
	}
}

// The plan sizes each stat for the target from its EP spread and pooled sides, caps it at a multiple
// of the first baseline run, runs the baseline as far as the furthest stat, and leaves out every stat
// already at or under the target.
func TestStatWeightTopUpPlanSizesEachStatForTheTarget(t *testing.T) {
	const perSide = 20
	calc := noisyStatWeightCalc(perSide)
	result := computeStatWeights(calc)
	agilityCi, hitCi := shownEpCi(result, agilityUnitStat), shownEpCi(result, hitRatingUnitStat)
	if agilityCi == 0 || hitCi == 0 || agilityCi == hitCi {
		t.Fatalf("shown ± agility %v, hit rating %v: want two different spreads", agilityCi, hitCi)
	}
	sized := func(stat stats.UnitStat, target, sides float64) int32 {
		stdev := protoUnitStat(result.Dps.EpValuesStdev, stat)
		return int32(math.Ceil(math.Pow(StatWeightZ90*stdev/target, 2) / sides))
	}
	const uncapped = math.MaxInt32 / perSide
	plan := func(target float64, multiplier int32) *proto.StatWeightsTopUpPlan {
		return planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: &proto.StatWeightsTarget{EpCi: target, MaxIterationMultiplier: multiplier}})
	}

	t.Run("sized by the formula", func(t *testing.T) {
		target := min(agilityCi, hitCi) / 4
		got := plan(target, uncapped)
		want := map[stats.UnitStat]int32{agilityUnitStat: sized(agilityUnitStat, target, 2), hitRatingUnitStat: sized(hitRatingUnitStat, target, 1)}
		for stat, iterations := range want {
			if plannedIterations(got)[stat] != iterations {
				t.Errorf("stat %d planned %d iterations per side, want %d", stat, plannedIterations(got)[stat], iterations)
			}
		}
		if got.BaselineIterations != max(want[agilityUnitStat], want[hitRatingUnitStat]) {
			t.Errorf("baseline planned %d iterations, want the furthest stat's", got.BaselineIterations)
		}
	})

	t.Run("capped", func(t *testing.T) {
		const multiplier = 2
		got := plan(min(agilityCi, hitCi)/4, multiplier)
		for _, stat := range []stats.UnitStat{agilityUnitStat, hitRatingUnitStat} {
			if plannedIterations(got)[stat] != multiplier*perSide {
				t.Errorf("stat %d planned %d iterations per side, want the cap", stat, plannedIterations(got)[stat])
			}
		}
		if got.BaselineIterations != multiplier*perSide {
			t.Errorf("baseline planned %d iterations, want the cap", got.BaselineIterations)
		}
	})

	t.Run("capped by the first baseline run, the baseline counted over all of them", func(t *testing.T) {
		const multiplier = 3
		topped := googleProto.Clone(calc).(*proto.StatWeightsCalcRequest)
		topped.BaselineIterations += perSide
		got := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: topped, Target: &proto.StatWeightsTarget{EpCi: min(agilityCi, hitCi) / 4, MaxIterationMultiplier: multiplier}})
		for _, stat := range []stats.UnitStat{agilityUnitStat, hitRatingUnitStat} {
			if plannedIterations(got)[stat] != multiplier*perSide {
				t.Errorf("stat %d planned %d iterations per side, want the cap", stat, plannedIterations(got)[stat])
			}
		}
		done := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: topped, Target: &proto.StatWeightsTarget{EpCi: max(agilityCi, hitCi), MaxIterationMultiplier: multiplier}})
		if done.BaselineIterations != 2*perSide {
			t.Errorf("baseline holds %d iterations, want both runs' %d", done.BaselineIterations, 2*perSide)
		}
	})

	t.Run("uncapped when unset", func(t *testing.T) {
		target := min(agilityCi, hitCi) / 100
		got := plan(target, 0)
		want := map[stats.UnitStat]int32{agilityUnitStat: sized(agilityUnitStat, target, 2), hitRatingUnitStat: sized(hitRatingUnitStat, target, 1)}
		for stat, iterations := range want {
			if plannedIterations(got)[stat] != iterations {
				t.Errorf("stat %d planned %d iterations per side, want %d", stat, plannedIterations(got)[stat], iterations)
			}
		}
		if got.BaselineIterations != max(want[agilityUnitStat], want[hitRatingUnitStat]) {
			t.Errorf("baseline planned %d iterations, want the furthest stat's", got.BaselineIterations)
		}
	})

	t.Run("a stat at its target is left out", func(t *testing.T) {
		got := plannedIterations(plan((agilityCi+hitCi)/2, uncapped))
		wider, narrower := agilityUnitStat, hitRatingUnitStat
		if hitCi > agilityCi {
			wider, narrower = narrower, wider
		}
		if _, ok := got[narrower]; ok {
			t.Errorf("stat %d is under the target and still planned", narrower)
		}
		if _, ok := got[wider]; !ok {
			t.Errorf("stat %d is over the target and not planned", wider)
		}
	})

	t.Run("done once every stat is at its target", func(t *testing.T) {
		got := plan(max(agilityCi, hitCi), uncapped)
		if len(got.Stats) != 0 || got.BaselineIterations != perSide {
			t.Errorf("plan = %v, want no stats and the baseline's own count", got)
		}
	})

	t.Run("done once the passes have run", func(t *testing.T) {
		target := &proto.StatWeightsTarget{EpCi: min(agilityCi, hitCi) / 4, MaxIterationMultiplier: uncapped}
		after := func(passes int32) *proto.StatWeightsTopUpPlan {
			return planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: target, Passes: passes})
		}
		if got := after(StatWeightMaxTopUpPasses - 1); len(got.Stats) == 0 {
			t.Errorf("plan after %d passes = %v, want stats", StatWeightMaxTopUpPasses-1, got)
		}
		if got := after(StatWeightMaxTopUpPasses); len(got.Stats) != 0 {
			t.Errorf("plan after %d passes = %v, want no stats", StatWeightMaxTopUpPasses, got)
		}
	})
}

// A stat that stopped early pairs with the baseline's first iterations, so it weighs as if every run
// had stopped where it did.
func TestStatWeightsPairAStatThatStoppedEarlyWithTheBaselinePrefix(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	firstBase, firstRuns := noisyStatWeightResults(requests, 0, perSide)
	longBase, longRuns := noisyStatWeightResults(requests, 0, 2*perSide)

	// Hit rating keeps only its first iterations; agility and the baseline run on.
	longRuns[slices.IndexFunc(longRuns, isHitRatingRuns)] = firstRuns[slices.IndexFunc(firstRuns, isHitRatingRuns)]
	early := computeStatWeights(pairedStatWeightCalc(requests, longBase, longRuns))
	trimmed := computeStatWeights(pairedStatWeightCalc(requests, firstBase, firstRuns))

	if protoUnitStat(early.SampleCounts, hitRatingUnitStat) != perSide {
		t.Fatalf("hit rating samples = %v, want its own iterations", protoUnitStat(early.SampleCounts, hitRatingUnitStat))
	}
	for field, pair := range map[string][2]*proto.UnitStats{
		"weight":  {early.Dps.Weights, trimmed.Dps.Weights},
		"stdev":   {early.Dps.WeightsStdev, trimmed.Dps.WeightsStdev},
		"samples": {early.SampleCounts, trimmed.SampleCounts},
	} {
		if g, w := protoUnitStat(pair[0], hitRatingUnitStat), protoUnitStat(pair[1], hitRatingUnitStat); math.Abs(g-w) > 1e-9 {
			t.Errorf("stopped early hit rating %s = %v, want %v", field, g, w)
		}
	}
}

var attackPowerUnitStat = stats.UnitStatFromStat(stats.AttackPower)

// The weapon tester weighing attack power, its reference, in a test sim. It auto-shoots, so it holds
// a bow: an empty ranged slot deals NaN damage.
func weaponTesterStatWeightsRequest(iterations int32) *proto.StatWeightsRequest {
	return &proto.StatWeightsRequest{
		Player:           weaponTestRaid(proto.Race_RaceHuman, WeaponTestSlots(WeaponTestSwordID, 0, WeaponTestBowID), nil).Parties[0].Players[0],
		Encounter:        MakeSingleTargetEncounter(0),
		SimOptions:       &proto.SimOptions{Iterations: iterations, RandomSeed: 1, IsTest: true},
		StatsToWeigh:     []proto.Stat{proto.Stat_StatAttackPower},
		EpReferenceStat:  proto.Stat_StatAttackPower,
		HpsReferenceStat: proto.Stat_StatAttackPower,
	}
}

// The weights of the request's lanes run on the given number of workers, wired as runStatWeights wires them. A target
// needs a Max.
func statWeightsOnWorkers(t *testing.T, request *proto.StatWeightsRequest, workers int) *proto.StatWeightsResult {
	t.Helper()
	requests := buildStatWeightRequests(googleProto.Clone(request).(*proto.StatWeightsRequest))
	floor := requests.BaseRequest.SimOptions.Iterations
	maxIterations := floor
	if request.Target != nil {
		maxIterations = floor * request.Target.MaxIterationMultiplier
	}
	rule := newStatWeightRule(requests, request.Target, floor, maxIterations)
	if _, failed := RunLanes(LanesRun[statWeightBlock]{
		Lanes:           rule.laneRequests(),
		BlockIterations: rounds.BlockIterations,
		MaxIterations:   maxIterations,
		Workers:         workers,
		Rule:            rule,
		Signals:         simsignals.CreateSignals(),
	}); failed != nil {
		t.Fatal(failed.Message)
	}
	return computeStatWeights(rule.calc())
}

// A fixed-count run sims every lane in blocks on any number of workers and gives, bit for bit, the weights of one
// unsplit run per lane paired whole.
func TestStatWeightsFixedRunIsOneUnsplitRunPerLane(t *testing.T) {
	request := weaponTesterStatWeightsRequest(2 * 250)
	request.StatsToWeigh = []proto.Stat{proto.Stat_StatAttackPower, proto.Stat_StatHitRating}
	requests := buildStatWeightRequests(googleProto.Clone(request).(*proto.StatWeightsRequest))
	unsplit := func(simRequest *proto.RaidSimRequest) *proto.RaidSimResult {
		return RunSim(simRequest, nil, simsignals.CreateSignals())
	}
	var runs []statWeightStatRuns
	for _, statRequest := range requests.StatSimRequests {
		statRuns := statWeightStatRuns{statData: statRequest.StatData, high: unsplit(statRequest.RequestHigh)}
		if statRequest.RequestLow != nil {
			statRuns.low = unsplit(statRequest.RequestLow)
		}
		runs = append(runs, statRuns)
	}
	want := computeStatWeights(pairedStatWeightCalc(requests, unsplit(requests.BaseRequest), runs))
	if protoUnitStat(want.Dps.Weights, attackPowerUnitStat) == 0 {
		t.Fatal("attack power has no weight, so the runs cannot be told apart")
	}

	if got := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), nil, simsignals.CreateSignals()); !googleProto.Equal(got, want) {
		t.Errorf("weights %v, want %v", got, want)
	}
	for _, workers := range []int{1, 8} {
		if got := statWeightsOnWorkers(t, request, workers); !googleProto.Equal(got, want) {
			t.Errorf("%d workers: weights %v, want %v", workers, got, want)
		}
	}
}

// A Target ± run stops each stat in the same round on any number of workers, so its weights keep their bits.
func TestStatWeightsTargetRunDecidesAlikeOnAnyWorkerCount(t *testing.T) {
	const multiplier = 8
	request := weaponTesterStatWeightsRequest(StatWeightTargetProbeIterations)
	request.StatsToWeigh = []proto.Stat{proto.Stat_StatAttackPower, proto.Stat_StatHitRating}
	probe := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), nil, simsignals.CreateSignals())
	request.Target = &proto.StatWeightsTarget{EpCi: shownEpCi(probe, hitRatingUnitStat) / 2, MaxIterationMultiplier: multiplier}

	want := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), nil, simsignals.CreateSignals())
	if samples := protoUnitStat(want.SampleCounts, hitRatingUnitStat); samples <= protoUnitStat(probe.SampleCounts, hitRatingUnitStat) || samples >= multiplier*StatWeightTargetProbeIterations/2 {
		t.Fatalf("hit rating stops at %v samples, want a stop past the floor and before the cap", samples)
	}
	for _, workers := range []int{1, 8} {
		if got := statWeightsOnWorkers(t, request, workers); !googleProto.Equal(got, want) {
			t.Errorf("%d workers: weights %v, want %v", workers, got, want)
		}
	}
}

// The last report counts every lane done at the iterations the run reached, with a target and without.
func TestStatWeightsProgressEndsWithEveryLaneDone(t *testing.T) {
	for _, target := range []*proto.StatWeightsTarget{nil, {EpCi: 1e-9, MaxIterationMultiplier: 2}} {
		request := weaponTesterStatWeightsRequest(2 * 350)
		request.Target = target
		progress := make(chan *proto.ProgressMetrics, 10000)
		if result := runStatWeights(request, progress, simsignals.CreateSignals()); result.Error != nil {
			t.Fatal(result.Error.Message)
		}
		close(progress)
		var last *proto.ProgressMetrics
		for metrics := range progress {
			last = metrics
		}
		if last == nil || last.CompletedSims != last.TotalSims || last.CompletedIterations != last.TotalIterations {
			t.Errorf("target %v: last progress %v, want every lane and iteration done", target, last)
		}
	}
}

// Before its first round is stepped a Target ± run reports a rising count with no total, and from then on a fraction
// that never falls.
func TestStatWeightsTargetRunCountsBeforeItsFirstStep(t *testing.T) {
	request := weaponTesterStatWeightsRequest(StatWeightTargetProbeIterations)
	request.StatsToWeigh = []proto.Stat{proto.Stat_StatAttackPower, proto.Stat_StatHitRating}
	probe := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), nil, simsignals.CreateSignals())
	request.Target = &proto.StatWeightsTarget{EpCi: shownEpCi(probe, hitRatingUnitStat) / 2, MaxIterationMultiplier: 8}
	progress := make(chan *proto.ProgressMetrics, 10000)
	if result := runStatWeights(request, progress, simsignals.CreateSignals()); result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	close(progress)

	var counts []int32
	var fractions []float64
	for metrics := range progress {
		if metrics.TotalIterations == 0 {
			if len(fractions) > 0 {
				t.Fatalf("a report with no total after the first step: %v", metrics)
			}
			counts = append(counts, metrics.CompletedIterations)
			continue
		}
		fractions = append(fractions, float64(metrics.CompletedIterations)/float64(metrics.TotalIterations))
	}
	if len(counts) == 0 || counts[0] <= 0 || !slices.IsSorted(counts) {
		t.Errorf("counts before the first step %v, want at least one, rising from above 0", counts)
	}
	if len(fractions) < 3 || !slices.IsSorted(fractions) {
		t.Errorf("fractions from the first step on %v, want several that never fall", fractions)
	}
}

// A Target ± run whose stats all reach the cap gives, bit for bit, the fixed run of the same count while nobody dies:
// Target ± counts deaths over the floor's rounds and a fixed run over every round, so a chance of death weight can
// differ between the two.
func TestStatWeightsTargetRunAtTheCapIsTheFixedRun(t *testing.T) {
	const multiplier = 2
	targeted := weaponTesterStatWeightsRequest(1)
	targeted.Target = &proto.StatWeightsTarget{EpCi: 1e-9, MaxIterationMultiplier: multiplier}
	got := runStatWeights(targeted, nil, simsignals.CreateSignals())
	want := runStatWeights(weaponTesterStatWeightsRequest(multiplier*StatWeightTargetProbeIterations), nil, simsignals.CreateSignals())
	if protoUnitStat(want.SampleCounts, attackPowerUnitStat) != multiplier*StatWeightTargetProbeIterations {
		t.Fatalf("the fixed run has %v samples, want %d", protoUnitStat(want.SampleCounts, attackPowerUnitStat), multiplier*StatWeightTargetProbeIterations)
	}
	if !googleProto.Equal(got, want) {
		t.Errorf("weights at the cap %v, want the fixed run's %v", got, want)
	}
}

// With a target ±, the runs go on until every DPS EP shows a ± at or under it or its runs reach the
// cap, and a run that needs more iterations gets them.
func TestStatWeightsTargetModeRunsToTheTargetOrTheCap(t *testing.T) {
	const probePerSide, multiplier = StatWeightTargetProbeIterations / 2, 4
	weigh := func(target float64) *proto.StatWeightsResult {
		request := weaponTesterStatWeightsRequest(StatWeightTargetProbeIterations)
		request.StatsToWeigh = []proto.Stat{proto.Stat_StatAttackPower, proto.Stat_StatHitRating}
		if target > 0 {
			request.Target = &proto.StatWeightsTarget{EpCi: target, MaxIterationMultiplier: multiplier}
		}
		return runStatWeights(request, nil, simsignals.CreateSignals())
	}
	weighed := []stats.UnitStat{attackPowerUnitStat, hitRatingUnitStat}
	scales := map[stats.UnitStat]float64{attackPowerUnitStat: 1, hitRatingUnitStat: HitRatingPerHitPercent}

	probe := weigh(0)
	target := math.Inf(1)
	for _, stat := range weighed {
		target = min(target, shownEpCi(probe, stat)/scales[stat]/2)
	}
	if target == 0 {
		t.Fatal("a stat has no spread, so there is nothing to top up")
	}

	result := weigh(target)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	for _, stat := range weighed {
		sides := map[stats.UnitStat]float64{attackPowerUnitStat: 2, hitRatingUnitStat: 1}[stat]
		samples := protoUnitStat(result.SampleCounts, stat)
		if samples <= protoUnitStat(probe.SampleCounts, stat) {
			t.Errorf("stat %d kept its probe's %v samples", stat, samples)
		}
		if ci := shownEpCi(result, stat) / scales[stat]; ci > target && samples != sides*probePerSide*multiplier {
			t.Errorf("stat %d shows ± %v over the target %v with %v samples, under the cap", stat, ci, target, samples)
		}
	}
}

var (
	intellectUnitStat  = stats.UnitStatFromStat(stats.Intellect)
	healingDpsPerPoint = map[stats.UnitStat]float64{agilityUnitStat: 1, hitRatingUnitStat: 3}
	healingHpsPerPoint = map[stats.UnitStat]float64{agilityUnitStat: 0.5, hitRatingUnitStat: 0.2, intellectUnitStat: 2}
)

// Agility and hit rating weighed with agility as the DPS reference and hpsReferenceStat as the HPS one.
func healingStatWeightsRequest(hpsReferenceStat proto.Stat) *proto.StatWeightsRequest {
	return &proto.StatWeightsRequest{
		Player:           &proto.Player{},
		Encounter:        &proto.Encounter{},
		SimOptions:       &proto.SimOptions{Iterations: 2, RandomSeed: 1},
		StatsToWeigh:     []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		EpReferenceStat:  proto.Stat_StatAgility,
		HpsReferenceStat: hpsReferenceStat,
	}
}

// The runs over perSide iterations with intellect as the HPS reference. Every run's DPS differs from
// the baseline's by its stat's worth alone, so each DPS ± is 0, and each run's HPS carries noise of
// its own.
func healingStatWeightCalc(perSide int) *proto.StatWeightsCalcRequest {
	requests := buildStatWeightRequests(healingStatWeightsRequest(proto.Stat_StatIntellect))
	run := func(index int, stat stats.UnitStat, mod float64) *proto.RaidSimResult {
		var dps, hps []float64
		for i := range perSide {
			dps = append(dps, syntheticBaselineDps+float64((i*7)%13)+healingDpsPerPoint[stat]*mod)
			hps = append(hps, syntheticBaselineDps+float64((i*5)%11)+healingHpsPerPoint[stat]*mod+float64(((i+1)*(index+3)*5)%7))
		}
		return statWeightRunWithHps(dps, hps)
	}

	var runs []statWeightStatRuns
	for j, request := range requests.StatSimRequests {
		stat := stats.UnitStatFromIdx(int(request.StatData.UnitStat))
		statRuns := statWeightStatRuns{statData: request.StatData, high: run(2*j+2, stat, request.StatData.ModHigh)}
		if request.RequestLow != nil {
			statRuns.low = run(2*j+1, stat, request.StatData.ModLow)
		}
		runs = append(runs, statRuns)
	}
	return pairedStatWeightCalc(requests, run(0, 0, 0), runs)
}

// The HPS reference stat is simulated, below and above its baseline like the DPS one, and one equal to
// the DPS reference stat adds no runs.
func TestStatWeightsSimulateTheHpsReferenceStat(t *testing.T) {
	set := buildStatWeightRequests(healingStatWeightsRequest(proto.Stat_StatIntellect))
	index := slices.IndexFunc(set.StatSimRequests, func(request *proto.StatWeightsStatRequestData) bool {
		return request.StatData.UnitStat == int32(intellectUnitStat)
	})
	if index < 0 {
		t.Fatal("no sub-sim for intellect, the HPS reference stat")
	}
	if statData := set.StatSimRequests[index].StatData; statData.ModLow >= 0 || statData.ModHigh <= 0 {
		t.Errorf("intellect modifiers %v and %v, want one below and one above", statData.ModLow, statData.ModHigh)
	}

	same := buildStatWeightRequests(healingStatWeightsRequest(proto.Stat_StatAgility))
	if len(same.StatSimRequests) != len(set.StatSimRequests)-1 || simulatesStat(same, intellectUnitStat) {
		t.Errorf("HPS reference equal to the DPS one simulates %d stats, want the weighed ones alone", len(same.StatSimRequests))
	}
	if same.HpsReferenceStat != proto.Stat_StatAgility {
		t.Errorf("HPS reference = %v, want agility", same.HpsReferenceStat)
	}
}

// HPS EP divides by the HPS reference stat's HPS weight.
func TestStatWeightsDivideHpsEpByTheHpsReference(t *testing.T) {
	calc := healingStatWeightCalc(20)
	for _, ref := range []stats.UnitStat{intellectUnitStat, agilityUnitStat} {
		calc.HpsReferenceStat = proto.Stat(ref)
		result := computeStatWeights(calc)
		want := math.Abs(protoUnitStat(result.Hps.Weights, hitRatingUnitStat) / protoUnitStat(result.Hps.Weights, ref))
		if got := protoUnitStat(result.Hps.EpValues, hitRatingUnitStat); want == 0 || math.Abs(got-want) > 1e-12 {
			t.Errorf("hit rating HPS EP against stat %d = %v, want %v", ref, got, want)
		}
	}
}

// A stat whose DPS ± is under the target and whose HPS ± is over it is planned only when HPS is
// targeted, and its HPS ± divides by the HPS reference stat's weight.
func TestStatWeightTopUpPlanSizesTargetedHpsByTheHpsReference(t *testing.T) {
	const perSide = 20
	calc := healingStatWeightCalc(perSide)
	result := computeStatWeights(calc)
	samples := protoUnitStat(result.SampleCounts, agilityUnitStat)
	hpsEpStdev := func(stat stats.UnitStat, ref stats.UnitStat) float64 {
		return protoUnitStat(result.Hps.WeightsStdev, stat) / math.Abs(protoUnitStat(result.Hps.Weights, ref))
	}
	agilityHpsCi := StatWeightZ90 * hpsEpStdev(agilityUnitStat, intellectUnitStat) / math.Sqrt(samples)
	if agilityHpsCi == 0 || !(shownEpCi(result, agilityUnitStat) < agilityHpsCi/4) {
		t.Fatalf("agility shows DPS ± %v and HPS ± %v: want the DPS one well under the HPS one", shownEpCi(result, agilityUnitStat), agilityHpsCi)
	}
	target := agilityHpsCi / 4
	plan := func(metrics []proto.StatWeightsTargetMetric) map[stats.UnitStat]int32 {
		return plannedIterations(planStatWeightTopUp(&proto.StatWeightsTopUpRequest{
			Calc:   calc,
			Target: &proto.StatWeightsTarget{EpCi: target, MaxIterationMultiplier: math.MaxInt32 / perSide, Metrics: metrics},
		}))
	}

	if got := plan(nil); len(got) != 0 {
		t.Errorf("DPS alone planned %v, want nothing: every DPS ± is 0", got)
	}

	got := plan([]proto.StatWeightsTargetMetric{proto.StatWeightsTargetMetric_StatWeightsTargetMetricDps, proto.StatWeightsTargetMetric_StatWeightsTargetMetricHps})
	sized := func(ref stats.UnitStat) int32 {
		return int32(math.Ceil(math.Pow(StatWeightZ90*hpsEpStdev(agilityUnitStat, ref)/target, 2) / 2))
	}
	if sized(intellectUnitStat) == sized(agilityUnitStat) {
		t.Fatal("intellect and agility have the same HPS weight, so the references cannot be told apart")
	}
	if got[agilityUnitStat] != sized(intellectUnitStat) {
		t.Errorf("agility planned %d iterations per side, want %d from the HPS reference's weight", got[agilityUnitStat], sized(intellectUnitStat))
	}
}

func setChanceOfDeath(run *proto.RaidSimResult, chance float64) {
	if run != nil {
		run.RaidMetrics.Parties[0].Players[0].ChanceOfDeath = chance
	}
}

// A chance of death weight is the side's chance of death less the baseline's, per point of the side's step.
func TestStatWeightsWeighTheChanceOfDeathPerPoint(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	base, runs := noisyStatWeightResults(requests, 0, perSide)
	setChanceOfDeath(base, 0.1)
	for _, statRuns := range runs {
		setChanceOfDeath(statRuns.high, 0.3)
		setChanceOfDeath(statRuns.low, 0.05)
	}
	result := computeStatWeights(pairedStatWeightCalc(requests, base, runs))
	hitModHigh := runs[slices.IndexFunc(runs, isHitRatingRuns)].statData.ModHigh
	if got, want := protoUnitStat(result.PDeath.Weights, hitRatingUnitStat), (0.3-0.1)/hitModHigh; math.Abs(got-want) > 1e-12 {
		t.Errorf("hit rating chance of death weight = %v, want %v", got, want)
	}
}

func TestStatWeightRequestsRunAtLeastOneIterationPerSide(t *testing.T) {
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:           &proto.Player{},
		Encounter:        &proto.Encounter{},
		SimOptions:       &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		StatsToWeigh:     []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
		EpReferenceStat:  proto.Stat_StatAgility,
		HpsReferenceStat: proto.Stat_StatAgility,
	})
	if got := requests.BaseRequest.SimOptions.Iterations; got != 1 {
		t.Errorf("baseline runs %d iterations, want 1", got)
	}
	for _, request := range requests.StatSimRequests {
		for _, simRequest := range []*proto.RaidSimRequest{request.RequestLow, request.RequestHigh} {
			if simRequest != nil && simRequest.SimOptions.Iterations != 1 {
				t.Errorf("stat %d runs %d iterations, want 1", request.StatData.UnitStat, simRequest.SimOptions.Iterations)
			}
		}
	}
}

// A request with a target probes at a fixed count whatever its iteration count, and one without runs
// its count.
func TestStatWeightRequestsProbeATargetAtAFixedCount(t *testing.T) {
	for _, target := range []*proto.StatWeightsTarget{nil, {EpCi: 0.01}} {
		for _, iterations := range []int32{10, 100 * StatWeightTargetProbeIterations} {
			requests := buildStatWeightRequests(&proto.StatWeightsRequest{
				Player:           &proto.Player{},
				Encounter:        &proto.Encounter{},
				SimOptions:       &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
				StatsToWeigh:     []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
				EpReferenceStat:  proto.Stat_StatAgility,
				HpsReferenceStat: proto.Stat_StatAgility,
				Target:           target,
			})
			want := iterations / 2
			if target != nil {
				want = StatWeightTargetProbeIterations / 2
			}
			if got := requests.BaseRequest.SimOptions.Iterations; got != want {
				t.Errorf("target %v, %d requested: baseline runs %d iterations, want %d", target, iterations, got, want)
			}
			for _, request := range requests.StatSimRequests {
				for _, simRequest := range []*proto.RaidSimRequest{request.RequestLow, request.RequestHigh} {
					if simRequest != nil && simRequest.SimOptions.Iterations != want {
						t.Errorf("target %v, %d requested: stat %d runs %d iterations, want %d", target, iterations, request.StatData.UnitStat, simRequest.SimOptions.Iterations, want)
					}
				}
			}
		}
	}
}

// Pairs over more iterations than the baseline holds have nothing to pair with, so the weights are
// refused and the plan asks for nothing more.
func TestStatWeightsRefuseAStatRunLongerThanTheBaseline(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	longBase, longRuns := noisyStatWeightResults(requests, 0, 2*perSide)
	calc := pairedStatWeightCalc(requests, longBase, longRuns)
	calc.ProbeIterations, calc.BaselineIterations = perSide, perSide

	if result := computeStatWeights(calc); result.Error == nil {
		t.Error("weights computed for stat runs longer than the baseline, want an error")
	}
	if plan := planStatWeightTopUp(&proto.StatWeightsTopUpRequest{Calc: calc, Target: &proto.StatWeightsTarget{EpCi: 1e-9}}); len(plan.Stats) != 0 {
		t.Errorf("plan = %v, want no stats", plan)
	}
}

func TestStatWeightsMeasureTheNextFeralSkillPointsWithOlderArrays(t *testing.T) {
	old := make([]float64, int(proto.PseudoStat_PseudoStatFeralCombatSkill))
	old[proto.PseudoStat_PseudoStatMainHandDps] = 2
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{Player: &proto.Player{BonusStats: &proto.UnitStats{PseudoStats: old}}, Encounter: &proto.Encounter{}, SimOptions: &proto.SimOptions{Iterations: 2, RandomSeed: 1}, PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatFeralCombatSkill}})
	unitStat := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatFeralCombatSkill)
	for _, request := range requests.StatSimRequests {
		if request.StatData.UnitStat != int32(unitStat) {
			continue
		}
		if request.RequestLow != nil || request.StatData.ModLow != 0 || request.StatData.ModHigh != 2 {
			t.Fatal("Feral skill must measure only the next two points")
		}
		ps := request.RequestHigh.Raid.Parties[0].Players[0].BonusStats.PseudoStats
		if ps[proto.PseudoStat_PseudoStatFeralCombatSkill] != 2 || ps[proto.PseudoStat_PseudoStatMainHandDps] != 2 {
			t.Fatal("Skill perturbation did not preserve older bonus stats")
		}
		return
	}
	t.Fatal("Feral skill request missing")
}
