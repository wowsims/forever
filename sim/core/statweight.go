package core

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/rounds"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

type UnitStats struct {
	Stats       stats.Stats
	PseudoStats []float64
}

func NewUnitStats() UnitStats {
	return UnitStats{
		PseudoStats: make([]float64, stats.PseudoStatsLen),
	}
}
func (s *UnitStats) AddStat(stat stats.UnitStat, value float64) {
	if stat.IsStat() {
		s.Stats[stat.StatIdx()] += value
	} else {
		s.PseudoStats[stat.PseudoStatIdx()] += value
	}
}

func (s *UnitStats) ToProto() *proto.UnitStats {
	return &proto.UnitStats{
		Stats:       s.Stats.ToProtoArray(),
		PseudoStats: s.PseudoStats,
		ApiVersion:  GetCurrentProtoVersion(),
	}
}

// One stat's weights, by EpMetric. The chance of death has no stdev.
type statWeights struct {
	unitStat int32
	samples  int32 // The paired samples of both sides together.
	noEffect bool  // The run above the baseline repeats it, and every weight is 0.
	mean     [6]float64
	stdev    [6]float64
}

func (weights statWeights) halfWidth(z float64, metric proto.EpMetric) float64 {
	return rounds.HalfWidth(z, weights.stdev[metric], float64(weights.samples))
}

// Whether the weight is within its own 50 % ± of 0, too close to it for an EP that divides by it.
func (weights statWeights) isUnmeasurable(metric proto.EpMetric) bool {
	return math.Abs(weights.mean[metric]) < weights.halfWidth(rounds.Z50, metric)
}

// The stat's EP and the EP's stdev, per point of the stat. A weight of 0, the stat's or the reference stat's, gives 0
// for both.
func (weights statWeights) ep(reference statWeights, metric proto.EpMetric) (ep, stdev float64) {
	weight, refWeight := weights.mean[metric], reference.mean[metric]
	if weight == 0 || refWeight == 0 {
		return 0, 0
	}
	return weight / refWeight, weights.stdev[metric] / math.Abs(refWeight)
}

// The reference stat's weights, which are all 0 for a stat the run did not weigh.
func referenceWeights(weights []statWeights, reference proto.Stat) (statWeights, bool) {
	for _, stat := range weights {
		if stat.unitStat == int32(reference) {
			return stat, true
		}
	}
	return statWeights{}, false
}

// Hit and expertise stop counting at a cap, so a run below the baseline near one measures points the
// player already has and overstates the next ones. A weapon skill point's value moves with the skill, and
// its weight is the average of the next points'. Feral Combat skill counts the same way. Spell Piercing
// below the player's would turn into target resistance the gear never meets, and its bonus starts only
// at a 1% share, so its weight is the next points' too. HP5 at or below 0 regenerates nothing, and most
// gear carries none.
func weighedAboveBaselineOnly(stat stats.UnitStat) bool {
	if isHandWeaponSkill(stat) || stat.EqualsPseudoStat(proto.PseudoStat_PseudoStatFeralCombatSkill) ||
		stat.EqualsStat(stats.SpellPiercing) || stat.EqualsStat(stats.HP5) {
		return true
	}
	rating, _, hasRating := ratingBehindStat(stat)
	return hasRating && (rating == stats.HitRating || rating == stats.ExpertiseRating)
}

func isHandWeaponSkill(stat stats.UnitStat) bool {
	return stat.EqualsPseudoStat(proto.PseudoStat_PseudoStatMainHandWeaponSkill) || stat.EqualsPseudoStat(proto.PseudoStat_PseudoStatOffHandWeaponSkill)
}

// Whether the request's gear or enabled item swap puts a weapon in the hand that weapon skill pseudo stat
// raises, by GetMHWeapon's and GetOHWeapon's rule. Without one its runs would repeat the baseline. An item
// neither the request's database nor the loaded one knows counts as a weapon.
func handHoldsWeapon(player *proto.Player, stat stats.UnitStat) bool {
	slot := proto.ItemSlot_ItemSlotMainHand
	if stat.EqualsPseudoStat(proto.PseudoStat_PseudoStatOffHandWeaponSkill) {
		slot = proto.ItemSlot_ItemSlotOffHand
	}
	isWeapon := func(id int32) bool {
		if slot != proto.ItemSlot_ItemSlotOffHand {
			return true
		}
		weaponType := proto.WeaponType_WeaponTypeUnknown
		requestItems := player.GetDatabase().GetItems()
		if i := slices.IndexFunc(requestItems, func(item *proto.SimItem) bool { return item.Id == id }); i >= 0 {
			weaponType = requestItems[i].WeaponType
		} else if item := GetItemByID(id); item != nil {
			weaponType = item.WeaponType
		}
		return weaponType != proto.WeaponType_WeaponTypeShield && weaponType != proto.WeaponType_WeaponTypeOffHand
	}
	holds := func(items []*proto.ItemSpec) bool {
		return int(slot) < len(items) && items[slot].GetId() != 0 && isWeapon(items[slot].GetId())
	}
	return holds(player.GetEquipment().GetItems()) || (player.GetEnableItemSwap() && holds(player.GetItemSwap().GetItems()))
}

// Why a plan cannot run, or nil for one that can.
func validateEpPlan(plan *proto.EpPlan) *proto.ErrorOutcome {
	if len(plan.GetMetrics()) == 0 {
		return &proto.ErrorOutcome{Message: "A stat weights plan needs at least one metric."}
	}
	hasTargeted := false
	for i, metric := range plan.Metrics {
		if _, known := proto.EpMetric_name[int32(metric.Metric)]; !known {
			return &proto.ErrorOutcome{Message: fmt.Sprintf("The stat weights plan lists the unknown metric %d.", metric.Metric)}
		}
		if slices.ContainsFunc(plan.Metrics[:i], func(other *proto.EpPlanMetric) bool { return other.Metric == metric.Metric }) {
			return &proto.ErrorOutcome{Message: fmt.Sprintf("The stat weights plan lists %v twice.", metric.Metric)}
		}
		if !slices.Contains(plan.Stats, metric.Reference) {
			return &proto.ErrorOutcome{Message: fmt.Sprintf("The stat weights plan does not weigh %v, the reference stat of %v.", metric.Reference, metric.Metric)}
		}
		if metric.Targeted && metric.Metric == proto.EpMetric_EpMetricDeath {
			return &proto.ErrorOutcome{Message: fmt.Sprintf("The stat weights plan targets %v, which has no ±.", metric.Metric)}
		}
		hasTargeted = hasTargeted || metric.Targeted
	}
	if err := validateStatWeightsTarget(plan.Target); err != nil {
		return err
	}
	if plan.Target != nil && !hasTargeted {
		return &proto.ErrorOutcome{Message: "A Target ± stat weights run needs at least one targeted metric."}
	}
	return nil
}

func buildStatWeightRequests(swr *proto.StatWeightsRequest) *proto.StatWeightRequestsData {
	if err := validateEpPlan(swr.Plan); err != nil {
		return &proto.StatWeightRequestsData{Error: err}
	}
	if swr.Player.BonusStats == nil {
		swr.Player.BonusStats = &proto.UnitStats{}
	}
	if swr.Player.BonusStats.Stats == nil {
		swr.Player.BonusStats.Stats = make([]float64, stats.ProtoStatsLen)
	}
	if len(swr.Player.BonusStats.PseudoStats) < stats.PseudoStatsLen {
		swr.Player.BonusStats.PseudoStats = append(swr.Player.BonusStats.PseudoStats, make([]float64, stats.PseudoStatsLen-len(swr.Player.BonusStats.PseudoStats))...)
	}

	raidProto := statWeightsRaidProto(swr)

	swr.SimOptions.SaveAllValues = true
	// The pairing needs every run at its exact count. A browser block goes through dispatchSim, which would run a request
	// that kept its precision to the target instead.
	swr.SimOptions.Precision = nil

	if isStatWeightsPrecisionRun(swr) {
		swr.SimOptions.Iterations = StatWeightTargetProbeIterations
	}

	// Cut in half since we're doing above and below separately.
	// This number needs to be the same for the baseline sim too, so that RNG lines up perfectly.
	// At least 1, since RunLanes refuses a count of 0.
	swr.SimOptions.Iterations = max(swr.SimOptions.Iterations/2, 1)

	// Make sure an RNG seed is always set because it gives more consistent results.
	// When there is no user-supplied seed it needs to be a randomly-selected seed
	// though, so that run-run differences still exist.
	if swr.SimOptions.RandomSeed == 0 {
		swr.SimOptions.RandomSeed = time.Now().UnixNano()
	}

	// Reduce variance even more by using test-level RNG controls.
	swr.SimOptions.UseLabeledRands = true

	swBaseResponse := &proto.StatWeightRequestsData{
		BaseRequest: &proto.RaidSimRequest{
			Raid:       raidProto,
			Encounter:  swr.Encounter,
			SimOptions: swr.SimOptions,
		},
		StatSimRequests: []*proto.StatWeightsStatRequestData{},
	}

	// Do half the iterations with a positive, and half with a negative value for better accuracy.
	// Forward-only stats keep the positive half.
	const defaultStatMod = 10.0
	statMods := make([]float64, stats.UnitStatsLen)

	statsToWeigh := stats.ProtoArrayToStatsList(swr.Plan.Stats)
	// An Armor weight is per point of armor from items, which the armor modifiers scale, so armor
	// they leave alone is weighed beside it.
	if slices.Contains(statsToWeigh, stats.Armor) && !slices.Contains(statsToWeigh, stats.ArmorNoMods) {
		statsToWeigh = append(statsToWeigh, stats.ArmorNoMods)
	}
	for _, s := range statsToWeigh {
		stat := stats.UnitStatFromStat(s)
		statMod := defaultStatMod
		if stat.EqualsStat(stats.Armor) || stat.EqualsStat(stats.BonusArmor) || stat.EqualsStat(stats.ArmorNoMods) || stat.EqualsStat(stats.ArmorPenetration) {
			statMod = defaultStatMod * 10
		} else if perPercent, ok := ratingPerPercent(s); ok {
			statMod = perPercent
		}
		statMods[stat] = statMod
	}

	for _, s := range swr.Plan.PseudoStats {
		stat := stats.UnitStatFromPseudoStat(s)
		statName := proto.PseudoStat_name[int32(s)]

		// Scale down the stat increment depending on the type of PseudoStat
		statMod := defaultStatMod

		if _, _, hasRating := ratingBehindStat(stat); hasRating {
			statMod = 1
		} else if isHandWeaponSkill(stat) || stat.EqualsPseudoStat(proto.PseudoStat_PseudoStatFeralCombatSkill) {
			if isHandWeaponSkill(stat) && !handHoldsWeapon(swr.Player, stat) {
				continue
			}
			// One skill point changes too few attack rolls to measure cheaply, and most items grant one or two
			// points, so the step is 2 points and the weight their average per point. A wider step would average
			// over breakpoints past what an item reaches.
			statMod = 2
		} else if strings.Contains(statName, "Dps") {
			statMod *= 0.5
		} else {
			panic(fmt.Sprintf("Unsupported PseudoStat in stat weights request: %s", statName))
		}

		statMods[stat] = statMod
	}

	for i, statMod := range statMods {
		if statMod == 0 {
			continue
		}
		stat := stats.UnitStatFromIdx(i)

		var modLow float64
		var lowSimRequest *proto.RaidSimRequest
		if !weighedAboveBaselineOnly(stat) {
			modLow = -statMod
			lowSimRequest = googleProto.Clone(swBaseResponse.BaseRequest).(*proto.RaidSimRequest)
			stat.AddToStatsProto(lowSimRequest.Raid.Parties[0].Players[0].BonusStats, modLow)
		}

		highSimRequest := googleProto.Clone(swBaseResponse.BaseRequest).(*proto.RaidSimRequest)
		stat.AddToStatsProto(highSimRequest.Raid.Parties[0].Players[0].BonusStats, statMod)

		swBaseResponse.StatSimRequests = append(swBaseResponse.StatSimRequests, &proto.StatWeightsStatRequestData{
			StatData: &proto.StatWeightsStatData{
				UnitStat: int32(stat),
				ModLow:   modLow,
				ModHigh:  statMod,
			},
			RequestLow:  lowSimRequest,
			RequestHigh: highSimRequest,
		})
	}
	swBaseResponse.Rule = statWeightRoundRule(swr.Plan, swBaseResponse)

	return swBaseResponse
}

const (
	StatWeightTargetProbeIterations = 1000 // With a target, the iterations every stat runs first, both sides together, and the unit of Max; the request's own count plays no part.
)

// The side's sums in rounds.Metrics order.
func statWeightSideSums(side *proto.StatWeightsSidePairs) [5]**proto.StatWeightsPairedSums {
	return [5]**proto.StatWeightsPairedSums{&side.Dps, &side.Hps, &side.Tps, &side.Dtps, &side.Tmi}
}

func statWeightAggregator(sums *proto.StatWeightsPairedSums) aggregator {
	return aggregator{n: int(sums.N), sum: sums.Sum, sumSq: sums.SumSq}
}

// Whether every paired difference of the side is 0, as for a stat whose runs repeat the baseline.
func matchesBaseline(side *proto.StatWeightsSidePairs) bool {
	for _, sums := range statWeightSideSums(side) {
		if (*sums).SumSq != 0 {
			return false
		}
	}
	return true
}

// The result of a run's measurement under the plan's reference stats, or under those calc.references names.
func computeStatWeights(calc *proto.StatWeightsCalcRequest) *proto.StatWeightsResult {
	// The plan as run: a reference stat the run did not weigh is the metric's status, not an error.
	if err := validateEpPlan(calc.Plan); err != nil {
		return &proto.StatWeightsResult{Error: err}
	}
	plan := googleProto.Clone(calc.Plan).(*proto.EpPlan)
	for _, pick := range calc.References {
		i := slices.IndexFunc(plan.Metrics, func(metric *proto.EpPlanMetric) bool { return metric.Metric == pick.Metric })
		if i < 0 {
			return &proto.StatWeightsResult{Error: &proto.ErrorOutcome{Message: fmt.Sprintf("The stat weights plan does not hold %v, which a reference stat is set for.", pick.Metric)}}
		}
		plan.Metrics[i].Reference = pick.Reference
	}
	weights, err := calcStatWeights(calc)
	if err != nil {
		return &proto.StatWeightsResult{Error: err}
	}

	measurement := googleProto.Clone(calc).(*proto.StatWeightsCalcRequest)
	measurement.References = nil
	result := &proto.StatWeightsResult{Plan: plan, Measurement: measurement}
	for i, stat := range weights {
		data := calc.StatPairs[i].StatData
		result.Stats = append(result.Stats, &proto.EpStatResult{
			UnitStat:  stat.unitStat,
			State:     Ternary(stat.noEffect, proto.EpStatState_EpStatStateNoEffect, proto.EpStatState_EpStatStateMeasured),
			Samples:   stat.samples,
			StepBelow: data.ModLow,
			StepAbove: data.ModHigh,
		})
	}
	for i, planned := range plan.Metrics {
		metric := planned.Metric
		wasTargeted := plan.Target != nil && planned.Targeted
		underRunReference := planned.Reference == calc.Plan.Metrics[i].Reference
		reference, isWeighed := referenceWeights(weights, planned.Reference)

		status := proto.EpMetricStatus_EpMetricStatusMeasured
		switch {
		case !isWeighed:
			status = proto.EpMetricStatus_EpMetricStatusReferenceNotWeighed
		case underRunReference && slices.Contains(calc.DroppedMetrics, metric):
			status = proto.EpMetricStatus_EpMetricStatusDropped
		case reference.mean[metric] == 0:
			status = proto.EpMetricStatus_EpMetricStatusReferenceWeighsNothing
		case wasTargeted && !underRunReference && reference.isUnmeasurable(metric):
			status = proto.EpMetricStatus_EpMetricStatusDropped
		}

		metricResult := &proto.EpMetricResult{Metric: metric, Reference: planned.Reference, Targeted: wasTargeted && underRunReference, Status: status}
		for _, stat := range weights {
			value := &proto.EpValue{Weight: stat.mean[metric], WeightCi: stat.halfWidth(rounds.Z90, metric)}
			if status == proto.EpMetricStatus_EpMetricStatusMeasured {
				ep, epStdev := stat.ep(reference, metric)
				value.Ep, value.EpCi = ep, rounds.HalfWidth(rounds.Z90, epStdev, float64(stat.samples))
			}
			metricResult.Values = append(metricResult.Values, value)
		}
		result.Metrics = append(result.Metrics, metricResult)
	}
	return result
}

// Every stat's weights, in the order of stat_pairs.
func calcStatWeights(calc *proto.StatWeightsCalcRequest) ([]statWeights, *proto.ErrorOutcome) {
	weights := make([]statWeights, len(calc.StatPairs))
	for i, statPairs := range calc.StatPairs {
		low, high := statPairs.Low, statPairs.High
		if high.Dps.N > calc.BaselineIterations || low.GetDps().GetN() > calc.BaselineIterations {
			return nil, &proto.ErrorOutcome{Message: "A stat run has more iterations than the baseline!"}
		}

		stat := &weights[i]
		stat.unitStat, stat.samples = statPairs.StatData.UnitStat, high.Dps.N+low.GetDps().GetN()

		// Check for hard caps. Hard caps will have results identical to the baseline because RNG is fixed.
		if matchesBaseline(high) {
			stat.noEffect = true
			continue
		}

		modLow, modHigh := statPairs.StatData.ModLow, statPairs.StatData.ModHigh
		for metric, highSums := range statWeightSideSums(high) {
			aggr := statWeightAggregator(*highSums)
			aggr.scale(1 / modHigh)
			if low != nil {
				lo := statWeightAggregator(*statWeightSideSums(low)[metric])
				lo.scale(1 / modLow)
				aggr = *aggr.merge(&lo)
			}
			stat.mean[metric], stat.stdev[metric] = aggr.meanAndStdDev()
		}

		pDeath := (high.ChanceOfDeath - calc.BaseChanceOfDeath) / modHigh
		if low != nil {
			pDeath += (low.ChanceOfDeath - calc.BaseChanceOfDeath) / modLow
			pDeath /= 2
		}
		stat.mean[proto.EpMetric_EpMetricDeath] = pDeath
	}
	return weights, nil
}

// Runs the baseline and every stat's runs as lanes of one run and computes the weights. With a target each stat runs
// until its EP ± reaches it (statWeightRule). Without one every lane runs the count buildStatWeightRequests sets.
func runStatWeights(request *proto.StatWeightsRequest, progress chan *proto.ProgressMetrics, signals simsignals.Signals) *proto.StatWeightsResult {
	requestData := buildStatWeightRequests(request)
	if requestData.Error != nil {
		return &proto.StatWeightsResult{Error: requestData.Error}
	}
	rule := newStatWeightRule(requestData.Rule)
	err := runRequestsAsLanes(statWeightLaneRequests(requestData), requestData.Rule.MaxIterations, request.SimOptions, rule, isStatWeightsPrecisionRun(request), progress, func(message *proto.ProgressMetrics) {
		message.PrecisionError, message.PrecisionTarget = rule.errorCi, rule.target.GetEpCi()
		message.WeightStats, message.WeightDroppedMetrics = rule.statProgress, rule.dropped
	}, signals)
	if err != nil {
		return &proto.StatWeightsResult{Error: err}
	}
	return computeStatWeights(rule.calc())
}
