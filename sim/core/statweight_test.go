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
	return &proto.UnitMetrics{Dps: distribution(dps), EffectiveHps: distribution(0), Threat: distribution(0), Dtps: distribution(0), Tmi: distribution(0)}
}

func statWeightResult(dps float64) *proto.RaidSimResult {
	return onePlayerResult(statWeightMetrics(dps))
}

func TestStatWeightsRaidPreservesTheRequestedRoster(t *testing.T) {
	request := weaponTesterStatWeightsRequest(2)
	request.Raid = SinglePlayerRaidProto(request.Player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	request.Raid.TargetDummies = 9
	request.Raid.NumActiveParties = 2
	request.Raid.Parties = append(request.Raid.Parties, &proto.Party{Players: []*proto.Player{{Name: "Other party"}}})
	request.Raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 1}}
	request.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	original := googleProto.Clone(request.Raid).(*proto.Raid)
	request.Player = googleProto.Clone(request.Player).(*proto.Player)
	request.Player.Name = "Weighted player"

	got := statWeightsRaidProto(request)
	want := googleProto.Clone(original).(*proto.Raid)
	want.Parties[0].Players[0] = request.Player
	want.Tanks = request.Tanks
	if !googleProto.Equal(got, want) {
		t.Errorf("stat-weight raid = %v, want the requested roster with the weighted player and tanks", got)
	}
	if !googleProto.Equal(request.Raid, original) {
		t.Fatal("building the stat-weight raid changed the request's roster")
	}
	request.Raid = nil
	want = SinglePlayerRaidProto(request.Player, request.PartyBuffs, request.RaidBuffs, request.Debuffs)
	want.Tanks = request.Tanks
	if !googleProto.Equal(statWeightsRaidProto(request), want) {
		t.Fatal("a request without a roster did not use the single-player raid")
	}
}

// A stat's runs below and above the baseline, and low is nil for a stat simulated above it only.
type statWeightStatRuns struct {
	statData  *proto.StatWeightsStatData
	low, high *proto.RaidSimResult
}

func isHitRatingRuns(runs statWeightStatRuns) bool {
	return runs.statData.UnitStat == int32(hitRatingUnitStat)
}

// A whole stat run paired with the baseline's first iterations, with the run's own chance of death.
func pairStatWeightRun(baseline rounds.MetricValues, run *proto.RaidSimResult) *proto.StatWeightsSidePairs {
	var pairs statWeightPairs
	pairs.add(baseline, rounds.MetricValuesOf(run))
	side := pairs.proto()
	side.ChanceOfDeath = run.RaidMetrics.Parties[0].Players[0].ChanceOfDeath
	return side
}

// The calc request for stat runs over the baseline's first iterations.
func pairedStatWeightCalc(requests *proto.StatWeightRequestsData, base *proto.RaidSimResult, runs []statWeightStatRuns) *proto.StatWeightsCalcRequest {
	baseline := rounds.MetricValuesOf(base)
	calc := &proto.StatWeightsCalcRequest{
		EpReferenceStat:    requests.EpReferenceStat,
		HpsReferenceStat:   requests.HpsReferenceStat,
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

// A rating with a percent steps by its rating per percent and a percent pseudo stat by 1. Defense, agility, armor
// penetration and weapon DPS keep their own steps.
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

// Only a stat with a rating per percent, weapon DPS or a hand's weapon skill has a step to weigh it by. Anything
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
	return onePlayerResult(&proto.UnitMetrics{
		Dps:          statWeightDistribution(dps),
		EffectiveHps: statWeightDistribution(hps),
		Threat:       statWeightDistribution(zeros),
		Dtps:         statWeightDistribution(zeros),
		Tmi:          statWeightDistribution(zeros),
	})
}

// A block pairs each of its iterations with the baseline block's at the same seed, metric by metric.
func TestStatWeightPairsFoldEachIterationWithTheBaselines(t *testing.T) {
	baseline := rounds.MetricValuesOf(statWeightRunWithHps([]float64{1000, 1010}, []float64{4, 5}))
	var pairs statWeightPairs
	pairs.add(baseline, rounds.MetricValuesOf(statWeightRunWithHps([]float64{995, 1013}, []float64{6, 3})))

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
	baseline, run := rounds.MetricValuesOf(statWeightRunWithHps(values(), values())), rounds.MetricValuesOf(statWeightRunWithHps(values(), values()))

	var pairs statWeightPairs
	for start := 0; start < iterations; start += 100 {
		end := min(start+100, iterations)
		var baseBlock, runBlock rounds.MetricValues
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

// A target caps each lane at Max times the floor, or at the int32 range without a Max. No target runs every lane the
// request's count.
func TestStatWeightRoundRuleCapsATarget(t *testing.T) {
	const floor = StatWeightTargetProbeIterations / 2
	for _, c := range []struct {
		target         *proto.StatWeightsTarget
		floor          int32
		cap            int32
		isPrecisionRun bool
	}{
		{nil, 2000, 2000, false},
		{&proto.StatWeightsTarget{EpCi: 0.05, MaxIterationMultiplier: 3}, floor, 3 * floor, true},
		{&proto.StatWeightsTarget{EpCi: 0.05}, floor, math.MaxInt32, true},
		{&proto.StatWeightsTarget{EpCi: 0.05, MaxIterationMultiplier: math.MaxInt32}, floor, math.MaxInt32, true},
	} {
		requests := buildStatWeightRequests(&proto.StatWeightsRequest{
			Player:           &proto.Player{},
			Encounter:        &proto.Encounter{},
			SimOptions:       &proto.SimOptions{Iterations: 4000, RandomSeed: 1},
			StatsToWeigh:     []proto.Stat{proto.Stat_StatAgility, proto.Stat_StatHitRating},
			EpReferenceStat:  proto.Stat_StatAgility,
			HpsReferenceStat: proto.Stat_StatStrength,
			Target:           c.target,
		})
		rule := requests.Rule
		if rule.MaxIterations != c.cap || rule.Weights.FloorIterations != c.floor || (rule.Weights.Target != nil) != c.isPrecisionRun {
			t.Errorf("target %v: cap %d, floor %d, target %v; want %d, %d, precision run %v", c.target, rule.MaxIterations, rule.Weights.FloorIterations, rule.Weights.Target, c.cap, c.floor, c.isPrecisionRun)
		}
		if rule.Weights.EpReferenceStat != proto.Stat_StatAgility || rule.Weights.HpsReferenceStat != proto.Stat_StatStrength || len(rule.Weights.Stats) != len(requests.StatSimRequests) {
			t.Fatalf("target %v: rule %v, want the requests' references and stats", c.target, rule.Weights)
		}
		for i, request := range requests.StatSimRequests {
			if !googleProto.Equal(rule.Weights.Stats[i], request.StatData) {
				t.Errorf("target %v: stat %d is %v, want %v", c.target, i, rule.Weights.Stats[i], request.StatData)
			}
		}
	}
}

// A target of 0 or below, or one that is not a number, ends the run with an error that names ep_ci: from the requests
// the browser runs, from the native run, and from a round decision of a rule that carries one.
func TestStatWeightsTargetOfZeroIsAnError(t *testing.T) {
	for _, epCi := range []float64{0, -0.01, math.NaN()} {
		request := func() *proto.StatWeightsRequest {
			return &proto.StatWeightsRequest{
				Player:          &proto.Player{},
				Encounter:       &proto.Encounter{},
				SimOptions:      &proto.SimOptions{Iterations: 4000, RandomSeed: 1, IsTest: true},
				StatsToWeigh:    []proto.Stat{proto.Stat_StatAgility},
				EpReferenceStat: proto.Stat_StatAgility,
				Target:          &proto.StatWeightsTarget{EpCi: epCi, MaxIterationMultiplier: 4},
			}
		}
		if data := StatWeightRequests(request()); !strings.Contains(data.Error.GetMessage(), "ep_ci") || data.Rule != nil {
			t.Errorf("ep_ci %v: the requests are %v, want only an error naming ep_ci", epCi, data)
		}
		if result := StatWeights(request()); !strings.Contains(result.Error.GetMessage(), "ep_ci") {
			t.Errorf("ep_ci %v: the run ended with %v, want an error naming ep_ci", epCi, result.Error)
		}
		decided := RoundDecide(&proto.RoundDecideRequest{
			Rule: &proto.RoundRule{MaxIterations: 1000, Weights: &proto.StatWeightsRule{
				Target: &proto.StatWeightsTarget{EpCi: epCi},
				Stats:  []*proto.StatWeightsStatData{{UnitStat: int32(stats.Agility), ModHigh: 10}},
			}},
			Live:   []int32{0, 1},
			Blocks: []*proto.RoundBlock{{Lane: 0, Player: &proto.UnitMetrics{}}, {Lane: 1, Player: &proto.UnitMetrics{}}},
		})
		if !strings.Contains(decided.Error.GetMessage(), "ep_ci") {
			t.Errorf("ep_ci %v: deciding the round gave %v, want a refusal naming ep_ci", epCi, decided)
		}
	}
}

func shownEpCi(result *proto.StatWeightsResult, stat stats.UnitStat) float64 {
	return rounds.Z90 * protoUnitStat(result.Dps.EpValuesStdev, stat) / math.Sqrt(protoUnitStat(result.SampleCounts, stat))
}

// A stat that stopped early pairs with the baseline's first iterations, so it weighs as if every run
// had stopped where it did.
func TestStatWeightsPairAStatThatStoppedEarlyWithTheBaselinePrefix(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	firstBase, firstRuns := noisyStatWeightResults(requests, 0, perSide)
	longBase, longRuns := noisyStatWeightResults(requests, 0, 2*perSide)

	// Hit rating keeps only its first iterations. Agility and the baseline run on.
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

// The weights of the request's lanes run on the given number of workers, wired as runStatWeights wires them.
func statWeightsOnWorkers(t *testing.T, request *proto.StatWeightsRequest, workers int) *proto.StatWeightsResult {
	t.Helper()
	requests := buildStatWeightRequests(googleProto.Clone(request).(*proto.StatWeightsRequest))
	rule := newStatWeightRule(requests.Rule)
	lanes := statWeightLaneRequests(requests)
	if err := RunLanes(RunLanesOptions[statWeightBlock]{
		LaneCount:     int32(len(lanes)),
		LaneRequest:   func(lane int32) *proto.RaidSimRequest { return googleProto.Clone(lanes[lane]).(*proto.RaidSimRequest) },
		MaxIterations: requests.Rule.MaxIterations,
		Workers:       workers,
		Rule:          rule,
		Signals:       simsignals.CreateSignals(),
	}); err != nil {
		t.Fatal(err.Message)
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

func weaponTesterHitStatWeightsRequest() *proto.StatWeightsRequest {
	request := weaponTesterStatWeightsRequest(StatWeightTargetProbeIterations)
	request.StatsToWeigh = []proto.Stat{proto.Stat_StatAttackPower, proto.Stat_StatHitRating}
	return request
}

// The probe of weaponTesterHitStatWeightsRequest, and the same request at a Target ± of half the probe's hit rating EP
// ±, Max 8, with that run's result and progress reports. Run once for every test that reads them. Read only.
type weaponTesterTargetRuns struct {
	probe   *proto.StatWeightsResult
	request *proto.StatWeightsRequest
	result  *proto.StatWeightsResult
	reports []*proto.ProgressMetrics
}

var weaponTesterTarget *weaponTesterTargetRuns

func weaponTesterTargetRun() *weaponTesterTargetRuns {
	if weaponTesterTarget == nil {
		request := weaponTesterHitStatWeightsRequest()
		probe := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), nil, simsignals.CreateSignals())
		request.Target = &proto.StatWeightsTarget{EpCi: shownEpCi(probe, hitRatingUnitStat) / 2, MaxIterationMultiplier: 8}
		progress := make(chan *proto.ProgressMetrics, 10000)
		result := runStatWeights(googleProto.Clone(request).(*proto.StatWeightsRequest), progress, simsignals.CreateSignals())
		close(progress)
		var reports []*proto.ProgressMetrics
		for metrics := range progress {
			reports = append(reports, metrics)
		}
		weaponTesterTarget = &weaponTesterTargetRuns{probe: probe, request: request, result: result, reports: reports}
	}
	return weaponTesterTarget
}

// A Target ± run stops each stat in the same round on any number of workers, so its weights keep their bits.
func TestStatWeightsTargetRunDecidesAlikeOnAnyWorkerCount(t *testing.T) {
	run := weaponTesterTargetRun()
	request, want := run.request, run.result
	if samples := protoUnitStat(want.SampleCounts, hitRatingUnitStat); samples <= protoUnitStat(run.probe.SampleCounts, hitRatingUnitStat) || samples >= float64(request.Target.MaxIterationMultiplier)*StatWeightTargetProbeIterations/2 {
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
			if target == nil && (metrics.PrecisionError != 0 || metrics.PrecisionTarget != 0) {
				t.Fatalf("a run with no target reports ± %v against %v", metrics.PrecisionError, metrics.PrecisionTarget)
			}
		}
		if last == nil || last.CompletedSims != last.TotalSims || last.CompletedIterations != last.TotalIterations {
			t.Errorf("target %v: last progress %v, want every lane and iteration done", target, last)
		}
	}
}

// Before its first round is decided a Target ± run reports a rising count with no total and the target with no ±, and
// from then on a fraction that never falls and the widest EP ± of the stats running, within the target at the end.
func TestStatWeightsTargetRunCountsBeforeItsFirstDecision(t *testing.T) {
	run := weaponTesterTargetRun()
	request := run.request
	if run.result.Error != nil {
		t.Fatal(run.result.Error.Message)
	}

	var counts []int32
	var fractions []float64
	var last *proto.ProgressMetrics
	for _, metrics := range run.reports {
		if metrics.PrecisionTarget != request.Target.EpCi {
			t.Fatalf("a report against a target of %v, want %v", metrics.PrecisionTarget, request.Target.EpCi)
		}
		if metrics.TotalIterations == 0 {
			if len(fractions) > 0 || metrics.PrecisionError != 0 {
				t.Fatalf("a report with no total after the first decision, or with a ±: %v", metrics)
			}
			counts = append(counts, metrics.CompletedIterations)
			continue
		}
		if metrics.PrecisionError <= 0 {
			t.Fatalf("a report after the first decision with no ±: %v", metrics)
		}
		fractions = append(fractions, float64(metrics.CompletedIterations)/float64(metrics.TotalIterations))
		last = metrics
	}
	if last == nil || last.PrecisionError > request.Target.EpCi {
		t.Errorf("the run ends at %v, want a ± within the target %v", last, request.Target.EpCi)
	}
	if len(counts) == 0 || counts[0] <= 0 || !slices.IsSorted(counts) {
		t.Errorf("counts before the first decision %v, want at least one, rising from above 0", counts)
	}
	if len(fractions) < 3 || !slices.IsSorted(fractions) {
		t.Errorf("fractions from the first decision on %v, want several that never fall", fractions)
	}
}

// A Target ± run whose stats all reach the cap gives, bit for bit, the fixed run of the same count while nobody dies:
// Target ± counts deaths over the floor's rounds and a fixed run over every round, so a chance of death weight can
// differ between the two.
func TestStatWeightsTargetRunAtTheCapIsTheFixedRun(t *testing.T) {
	const multiplier = 2
	precisionRun := weaponTesterStatWeightsRequest(1)
	precisionRun.Target = &proto.StatWeightsTarget{EpCi: 1e-9, MaxIterationMultiplier: multiplier}
	got := runStatWeights(precisionRun, nil, simsignals.CreateSignals())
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
	weighed := []stats.UnitStat{attackPowerUnitStat, hitRatingUnitStat}
	scales := map[stats.UnitStat]float64{attackPowerUnitStat: 1, hitRatingUnitStat: HitRatingPerHitPercent}

	probe := weaponTesterTargetRun().probe
	target := math.Inf(1)
	for _, stat := range weighed {
		target = min(target, shownEpCi(probe, stat)/scales[stat]/2)
	}
	if target == 0 {
		t.Fatal("a stat has no spread, so there is nothing to top up")
	}

	request := weaponTesterHitStatWeightsRequest()
	request.Target = &proto.StatWeightsTarget{EpCi: target, MaxIterationMultiplier: multiplier}
	result := runStatWeights(request, nil, simsignals.CreateSignals())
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
// refused.
func TestStatWeightsRefuseAStatRunLongerThanTheBaseline(t *testing.T) {
	const perSide = 12
	requests := noisyStatWeightRequests()
	longBase, longRuns := noisyStatWeightResults(requests, 0, 2*perSide)
	calc := pairedStatWeightCalc(requests, longBase, longRuns)
	calc.BaselineIterations = perSide

	if result := computeStatWeights(calc); result.Error == nil {
		t.Error("weights computed for stat runs longer than the baseline, want an error")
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

func TestStatWeightsSolveARangedWeaponsSpeedTerms(t *testing.T) {
	const bow = 900011
	const speed0, dps0 = 3.0, 30.0
	const a, b, k = 2.0, 0.15, 90.0
	dpsStat := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedDps)
	averageHitStat := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedAverageHit)
	speedStat := stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedAttacksPerSecond)
	items := make([]*proto.ItemSpec, len(proto.ItemSlot_name))
	for slot := range items {
		items[slot] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotRanged].Id = bow
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player: &proto.Player{
			Equipment: &proto.EquipmentSpec{Items: items},
			Database: &proto.SimDatabase{Items: []*proto.SimItem{{
				Id: bow, Type: proto.ItemType_ItemTypeRanged, RangedWeaponType: proto.RangedWeaponType_RangedWeaponTypeBow, WeaponSpeed: speed0,
				ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {WeaponDamageMin: 80, WeaponDamageMax: 100}},
			}}},
		},
		Encounter:          &proto.Encounter{},
		SimOptions:         &proto.SimOptions{Iterations: 10, RandomSeed: 1},
		StatsToWeigh:       []proto.Stat{proto.Stat_StatAgility},
		PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatRangedDps, proto.PseudoStat_PseudoStatRangedAverageHit, proto.PseudoStat_PseudoStatRangedAttacksPerSecond},
		EpReferenceStat:    proto.Stat_StatAgility,
		HpsReferenceStat:   proto.Stat_StatAgility,
	})

	// The bow is worth a·DPS + b·DPS·S + k/S, and a point of Agility 1 DPS.
	worth := func(request *proto.RaidSimRequest) *proto.RaidSimResult {
		bonus := request.Raid.Parties[0].Players[0].BonusStats
		speed := 1 / (1/speed0 + protoUnitStat(bonus, speedStat))
		dps := dps0 + protoUnitStat(bonus, dpsStat)
		return statWeightResult(syntheticBaselineDps + protoUnitStat(bonus, agilityUnitStat) + a*(dps-dps0) + b*(dps*speed-dps0*speed0) + k*(1/speed-1/speed0))
	}
	var runs []statWeightStatRuns
	for _, request := range requests.StatSimRequests {
		statRuns := statWeightStatRuns{statData: request.StatData, high: worth(request.RequestHigh)}
		if request.RequestLow != nil {
			statRuns.low = worth(request.RequestLow)
		}
		runs = append(runs, statRuns)
	}
	result := computeStatWeights(pairedStatWeightCalc(requests, statWeightResult(syntheticBaselineDps), runs))
	for _, c := range []struct {
		name string
		stat stats.UnitStat
		want float64
	}{{"DPS", dpsStat, a}, {"average hit", averageHitStat, b}, {"attacks per second", speedStat, k}} {
		if got := protoUnitStat(result.Dps.EpValues, c.stat); math.Abs(got-c.want) > 1e-6 {
			t.Errorf("ranged %s EP = %v, want %v", c.name, got, c.want)
		}
	}
}

// A caller of the API can leave out the stats at the end of the bonus stats.
func TestStatWeightsTakeBonusStatsThatEndEarly(t *testing.T) {
	requests := buildStatWeightRequests(&proto.StatWeightsRequest{
		Player:          &proto.Player{BonusStats: &proto.UnitStats{Stats: []float64{1}}},
		Encounter:       &proto.Encounter{},
		SimOptions:      &proto.SimOptions{Iterations: 10, RandomSeed: 1},
		StatsToWeigh:    []proto.Stat{proto.Stat_StatAttackPower},
		EpReferenceStat: proto.Stat_StatAttackPower,
	})
	if requests.Error != nil || len(requests.StatSimRequests) == 0 {
		t.Errorf("error %v and %d requests, want a request for Attack Power", requests.Error, len(requests.StatSimRequests))
	}
}
