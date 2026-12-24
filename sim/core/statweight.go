package core

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

const DTPSReferenceStat = stats.Armor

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
func (s *UnitStats) Get(stat stats.UnitStat) float64 {
	if stat.IsStat() {
		return s.Stats[stat.StatIdx()]
	} else {
		return s.PseudoStats[stat.PseudoStatIdx()]
	}
}

func (s *UnitStats) ToProto() *proto.UnitStats {
	return &proto.UnitStats{
		Stats:       s.Stats.ToProtoArray(),
		PseudoStats: s.PseudoStats,
		ApiVersion:  GetCurrentProtoVersion(),
	}
}

type StatWeightValues struct {
	Weights       UnitStats
	WeightsStdev  UnitStats
	EpValues      UnitStats
	EpValuesStdev UnitStats
}

func NewStatWeightValues() StatWeightValues {
	return StatWeightValues{
		Weights:       NewUnitStats(),
		WeightsStdev:  NewUnitStats(),
		EpValues:      NewUnitStats(),
		EpValuesStdev: NewUnitStats(),
	}
}

func (swv *StatWeightValues) ToProto() *proto.StatWeightValues {
	return &proto.StatWeightValues{
		Weights:       swv.Weights.ToProto(),
		WeightsStdev:  swv.WeightsStdev.ToProto(),
		EpValues:      swv.EpValues.ToProto(),
		EpValuesStdev: swv.EpValuesStdev.ToProto(),
	}
}

type StatWeightsResult struct {
	Dps    StatWeightValues
	Hps    StatWeightValues
	Tps    StatWeightValues
	Dtps   StatWeightValues
	Tmi    StatWeightValues
	PDeath StatWeightValues

	SampleCounts UnitStats
	StepBelow    UnitStats
	StepAbove    UnitStats
}

func NewStatWeightsResult() *StatWeightsResult {
	return &StatWeightsResult{
		Dps:    NewStatWeightValues(),
		Hps:    NewStatWeightValues(),
		Tps:    NewStatWeightValues(),
		Dtps:   NewStatWeightValues(),
		Tmi:    NewStatWeightValues(),
		PDeath: NewStatWeightValues(),

		SampleCounts: NewUnitStats(),
		StepBelow:    NewUnitStats(),
		StepAbove:    NewUnitStats(),
	}
}

func (swr *StatWeightsResult) ToProto() *proto.StatWeightsResult {
	return &proto.StatWeightsResult{
		Dps:    swr.Dps.ToProto(),
		Hps:    swr.Hps.ToProto(),
		Tps:    swr.Tps.ToProto(),
		Dtps:   swr.Dtps.ToProto(),
		Tmi:    swr.Tmi.ToProto(),
		PDeath: swr.PDeath.ToProto(),

		SampleCounts: swr.SampleCounts.ToProto(),
		StepBelow:    swr.StepBelow.ToProto(),
		StepAbove:    swr.StepAbove.ToProto(),
	}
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

func buildStatWeightRequests(swr *proto.StatWeightsRequest) *proto.StatWeightRequestsData {
	if err := validateStatWeightsTarget(swr.Target); err != nil {
		return &proto.StatWeightRequestsData{Error: err}
	}
	if swr.Player.BonusStats == nil {
		swr.Player.BonusStats = &proto.UnitStats{}
	}
	if len(swr.Player.BonusStats.Stats) < stats.ProtoStatsLen {
		swr.Player.BonusStats.Stats = append(swr.Player.BonusStats.Stats, make([]float64, stats.ProtoStatsLen-len(swr.Player.BonusStats.Stats))...)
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

	hpsReferenceStat := swr.HpsReferenceStat

	swBaseResponse := &proto.StatWeightRequestsData{
		BaseRequest: &proto.RaidSimRequest{
			Raid:       raidProto,
			Encounter:  swr.Encounter,
			SimOptions: swr.SimOptions,
		},
		EpReferenceStat:  swr.EpReferenceStat,
		HpsReferenceStat: hpsReferenceStat,
		StatSimRequests:  []*proto.StatWeightsStatRequestData{},
	}

	// Do half the iterations with a positive, and half with a negative value for better accuracy.
	// Forward-only stats keep the positive half.
	const defaultStatMod = 10.0
	statMods := make([]float64, stats.UnitStatsLen)

	// Make sure the reference stats are included.
	for _, referenceStat := range []proto.Stat{swr.EpReferenceStat, hpsReferenceStat} {
		statMods[referenceStat] = defaultStatMod
	}

	statsToWeigh := stats.ProtoArrayToStatsList(swr.StatsToWeigh)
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

	for _, s := range swr.PseudoStatsToWeigh {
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
		} else if isWeaponSpeedTerm(stat) {
			continue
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
	swBaseResponse.StatSimRequests = append(swBaseResponse.StatSimRequests, weaponSpeedRequests(swr, swBaseResponse.BaseRequest, statMods)...)
	swBaseResponse.Rule = statWeightRoundRule(swr.Target, swBaseResponse)

	return swBaseResponse
}

func isWeaponSpeedTerm(stat stats.UnitStat) bool {
	return slices.ContainsFunc(weaponHands, func(hand weaponHand) bool { return stat == hand.averageHit || stat == hand.speed })
}

// The speeds most weapons of the kind come in, in the item database. Wands and thrown weapons take the bow range.
func weaponSpeedRange(weapon *Item) (float64, float64) {
	switch {
	case weapon.RangedWeaponType != proto.RangedWeaponType_RangedWeaponTypeUnknown:
		return 1.8, 3.3
	case weapon.HandType == proto.HandType_HandTypeTwoHand:
		return 2.6, 3.9
	case weapon.WeaponType == proto.WeaponType_WeaponTypeDagger:
		return 1.3, 2.0
	default:
		return 1.5, 2.9
	}
}

// A speed row for each hand whose DPS, average hit and speed the request weighs and that holds a weapon. Its runs change
// the weapon to the far end of its kind's speeds at the same DPS, and add bonus DPS below and above as the DPS row's do.
// The speed answer is curved, so a step near the weapon's own speed reads the slope there and misjudges the weapons far
// from it. solveWeaponSpeedWeights turns the row and the DPS row into the three weights.
func weaponSpeedRequests(swr *proto.StatWeightsRequest, baseRequest *proto.RaidSimRequest, statMods []float64) []*proto.StatWeightsStatRequestData {
	weighs := func(stat stats.UnitStat) bool {
		return slices.Contains(swr.PseudoStatsToWeigh, proto.PseudoStat(stat.PseudoStatIdx()))
	}
	if swr.Player.Database != nil {
		addToDatabase(swr.Player.Database)
	}
	equipped := swr.Player.GetEquipment().GetItems()
	var requests []*proto.StatWeightsStatRequestData
	for _, hand := range weaponHands {
		dpsStep := statMods[hand.dps]
		if dpsStep == 0 || !weighs(hand.averageHit) || !weighs(hand.speed) || int(hand.slot) >= len(equipped) {
			continue
		}
		weapon := GetItemByID(equipped[hand.slot].GetId())
		if weapon == nil || weapon.SwingSpeed == 0 {
			continue
		}
		low, high := weaponSpeedRange(weapon)
		otherSpeed := high
		if weapon.SwingSpeed-low > high-weapon.SwingSpeed {
			otherSpeed = low
		}
		speedBonus := hand.speedValue(otherSpeed) - hand.speedValue(weapon.SwingSpeed)
		withBonus := func(dps float64) *proto.RaidSimRequest {
			request := googleProto.Clone(baseRequest).(*proto.RaidSimRequest)
			bonusStats := request.Raid.Parties[0].Players[0].BonusStats
			hand.speed.AddToStatsProto(bonusStats, speedBonus)
			hand.dps.AddToStatsProto(bonusStats, dps)
			return request
		}
		requests = append(requests, &proto.StatWeightsStatRequestData{
			StatData: &proto.StatWeightsStatData{
				UnitStat: int32(hand.speed), ModLow: speedBonus, ModHigh: speedBonus,
				WeaponDps: (weapon.ScalingOptions[0].WeaponDamageMin + weapon.ScalingOptions[0].WeaponDamageMax) / 2 / weapon.SwingSpeed, WeaponSpeed: weapon.SwingSpeed,
			},
			RequestLow:  withBonus(-dpsStep),
			RequestHigh: withBonus(dpsStep),
		})
	}
	return requests
}

// A hand's weapon is worth a·DPS + b·DPS·S + k·v(S), with S its speed and v the hand's speed pseudo stat: a for its
// white hits, b for the specials that add a hit's damage, k for the rest the speed brings. At the weapon's speed S0 and
// DPS D0 and the other speed S1, the DPS row measures a + b·S0. The speed row's two sides differ by twice the DPS row's
// step times a + b·S1. Their mean is b·D0·(S1 - S0) + k·(v(S1) - v(S0)), which the row's weight holds per step of v.
func solveWeaponSpeedWeights(result *StatWeightsResult, hand weaponHand, pairs *proto.StatWeightsStatPairs) {
	data := pairs.StatData
	dpsStep := result.StepAbove.Get(hand.dps)
	speedStep := hand.speedValue(hand.speedValue(data.WeaponSpeed)+data.ModHigh) - data.WeaponSpeed
	// The DPS·S share of the speed row, per point of b.
	shareOfSpeedRow := data.WeaponDps * speedStep / data.ModHigh
	set := func(target *UnitStats, stat stats.UnitStat, value float64) {
		target.AddStat(stat, value-target.Get(stat))
	}
	// The DPS slope at the other speed, from the difference of the speed row's sides.
	slopeAtOther := func(low, high *proto.StatWeightsPairedSums) (float64, float64) {
		lo, hi := statWeightAggregator(low), statWeightAggregator(high)
		loMean, loSd := lo.meanAndStdDev()
		hiMean, hiSd := hi.meanAndStdDev()
		return (hiMean - loMean) / (2 * dpsStep), math.Hypot(hiSd, loSd) / (2 * dpsStep)
	}
	lows, highs := statWeightSideSums(pairs.Low), statWeightSideSums(pairs.High)
	metrics := []*StatWeightValues{&result.Dps, &result.Hps, &result.Tps, &result.Dtps, &result.Tmi}
	for metric, values := range append(metrics, &result.PDeath) {
		var atOther, atOtherSd float64
		if metric < len(metrics) {
			atOther, atOtherSd = slopeAtOther(*lows[metric], *highs[metric])
		} else {
			atOther = (pairs.High.ChanceOfDeath - pairs.Low.ChanceOfDeath) / (2 * dpsStep)
		}
		atSpeed, speed := values.Weights.Get(hand.dps), values.Weights.Get(hand.speed)
		atSpeedSd, speedSd := values.WeightsStdev.Get(hand.dps), values.WeightsStdev.Get(hand.speed)
		b := (atOther - atSpeed) / speedStep
		bSd := math.Hypot(atOtherSd, atSpeedSd) / math.Abs(speedStep)
		set(&values.Weights, hand.averageHit, b)
		set(&values.Weights, hand.dps, atSpeed-b*data.WeaponSpeed)
		set(&values.Weights, hand.speed, speed-b*shareOfSpeedRow)
		set(&values.WeightsStdev, hand.averageHit, bSd)
		set(&values.WeightsStdev, hand.dps, math.Hypot(atSpeedSd, bSd*data.WeaponSpeed))
		set(&values.WeightsStdev, hand.speed, math.Hypot(speedSd, bSd*math.Abs(shareOfSpeedRow)))
	}
	set(&result.SampleCounts, hand.averageHit, result.SampleCounts.Get(hand.speed))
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

func computeStatWeights(swcr *proto.StatWeightsCalcRequest) *proto.StatWeightsResult {
	result, err := calcStatWeights(swcr)
	if err != nil {
		return &proto.StatWeightsResult{Error: err}
	}
	// A dropped metric's EPs were not measured, so they read 0. Its weights were, and stay.
	for _, metric := range swcr.DroppedMetrics {
		values, _ := statWeightTargetValues(result, swcr.EpReferenceStat, swcr.HpsReferenceStat, metric)
		values.EpValues, values.EpValuesStdev = NewUnitStats(), NewUnitStats()
	}
	weights := result.ToProto()
	weights.DroppedMetrics = swcr.DroppedMetrics
	return weights
}

func calcStatWeights(swcr *proto.StatWeightsCalcRequest) (*StatWeightsResult, *proto.ErrorOutcome) {
	haveRefStat := false
	for _, statPairs := range swcr.StatPairs {
		if statPairs.StatData.UnitStat == int32(swcr.EpReferenceStat) {
			haveRefStat = true
			break
		}
	}
	if !haveRefStat {
		return nil, &proto.ErrorOutcome{Message: "No result for reference stat exists!"}
	}

	result := NewStatWeightsResult()

	for _, statPairs := range swcr.StatPairs {
		stat := stats.UnitStatFromIdx(int(statPairs.StatData.UnitStat))

		low, high := statPairs.Low, statPairs.High
		hasLowMeasurement := low != nil
		if high.Dps.N > swcr.BaselineIterations || low.GetDps().GetN() > swcr.BaselineIterations {
			return nil, &proto.ErrorOutcome{Message: "A stat run has more iterations than the baseline!"}
		}

		modLow, modHigh := statPairs.StatData.ModLow, statPairs.StatData.ModHigh
		result.StepBelow.AddStat(stat, modLow)
		result.StepAbove.AddStat(stat, modHigh)

		// Check for hard caps. Hard caps will have results identical to the baseline because RNG is fixed.
		if matchesBaseline(high) {
			continue
		}

		calcWeightResults := func(lowSums *proto.StatWeightsPairedSums, highSums *proto.StatWeightsPairedSums, weightResults *StatWeightValues) int {
			var lo aggregator
			if hasLowMeasurement {
				lo = statWeightAggregator(lowSums)
				lo.scale(1 / modLow)
			}

			hi := statWeightAggregator(highSums)
			hi.scale(1 / modHigh)

			var aggr = &hi
			if hasLowMeasurement {
				aggr = aggr.merge(&lo)
			}

			mean, stdev := aggr.meanAndStdDev()

			weightResults.Weights.AddStat(stat, mean)
			weightResults.WeightsStdev.AddStat(stat, stdev)
			return aggr.n
		}

		samples := calcWeightResults(low.GetDps(), high.Dps, &result.Dps)
		result.SampleCounts.AddStat(stat, float64(samples))
		calcWeightResults(low.GetHps(), high.Hps, &result.Hps)
		calcWeightResults(low.GetTps(), high.Tps, &result.Tps)
		calcWeightResults(low.GetDtps(), high.Dtps, &result.Dtps)
		calcWeightResults(low.GetTmi(), high.Tmi, &result.Tmi)

		meanLow := (low.GetChanceOfDeath() - swcr.BaseChanceOfDeath) / modLow
		meanHigh := (high.ChanceOfDeath - swcr.BaseChanceOfDeath) / modHigh

		pDeathAvg := meanHigh
		if hasLowMeasurement {
			pDeathAvg += meanLow
			pDeathAvg /= 2
		}

		result.PDeath.Weights.AddStat(stat, pDeathAvg)
		result.PDeath.WeightsStdev.AddStat(stat, 0)
	}

	// A solved hand's weights can be below 0, as a faster weapon can be worth more.
	signed := map[stats.UnitStat]bool{}
	weighed := make([]stats.UnitStat, 0, len(swcr.StatPairs))
	for _, statPairs := range swcr.StatPairs {
		stat := stats.UnitStatFromIdx(int(statPairs.StatData.UnitStat))
		weighed = append(weighed, stat)
		if i := slices.IndexFunc(weaponHands, func(hand weaponHand) bool { return hand.speed == stat }); i >= 0 {
			hand := weaponHands[i]
			solveWeaponSpeedWeights(result, hand, statPairs)
			weighed = append(weighed, hand.averageHit)
			signed[hand.dps], signed[hand.averageHit], signed[hand.speed] = true, true, true
		}
	}

	referenceStat := stats.Stat(swcr.EpReferenceStat)

	// Compute EP results.
	for _, stat := range weighed {
		calcEpResults := func(weightResults *StatWeightValues, refStat stats.Stat) {
			if weightResults.Weights.Stats[refStat] == 0 {
				return
			}
			mean := weightResults.Weights.Get(stat) / weightResults.Weights.Stats[refStat]
			stdev := weightResults.WeightsStdev.Get(stat) / math.Abs(weightResults.Weights.Stats[refStat])
			if !signed[stat] {
				mean = math.Abs(mean)
			}
			weightResults.EpValues.AddStat(stat, mean)
			weightResults.EpValuesStdev.AddStat(stat, math.Abs(stdev))
		}

		calcEpResults(&result.Dps, referenceStat)
		calcEpResults(&result.Hps, stats.Stat(swcr.HpsReferenceStat))
		calcEpResults(&result.Tps, referenceStat)
		calcEpResults(&result.Dtps, DTPSReferenceStat)
		calcEpResults(&result.Tmi, DTPSReferenceStat)
		calcEpResults(&result.PDeath, DTPSReferenceStat)
	}

	return result, nil
}

// The stat a targeted metric's EP divides by.
func statWeightReference(epReferenceStat, hpsReferenceStat proto.Stat, metric proto.StatWeightsTargetMetric) stats.Stat {
	if metric == proto.StatWeightsTargetMetric_StatWeightsTargetMetricHps {
		return stats.Stat(hpsReferenceStat)
	}
	return stats.Stat(epReferenceStat)
}

func statWeightTargetValues(result *StatWeightsResult, epReferenceStat, hpsReferenceStat proto.Stat, metric proto.StatWeightsTargetMetric) (*StatWeightValues, stats.Stat) {
	refStat := statWeightReference(epReferenceStat, hpsReferenceStat, metric)
	switch metric {
	case proto.StatWeightsTargetMetric_StatWeightsTargetMetricHps:
		return &result.Hps, refStat
	case proto.StatWeightsTargetMetric_StatWeightsTargetMetricTps:
		return &result.Tps, refStat
	default:
		return &result.Dps, refStat
	}
}

// The points in one unit of a stat, which the target's ± is per: a percent pseudo stat's rating points, and for a
// hand's speed the steps weapon speeds come in, 0.1 seconds or 0.01 attacks per second. Weapons of a kind differ by
// less than a whole second or attack per second, and a ± held per one of those takes millions of iterations.
func statWeightPointsPerUnit(stat stats.UnitStat) float64 {
	for _, hand := range weaponHands {
		if stat == hand.speed {
			return TernaryFloat64(hand.perAttack, 100, 10)
		}
	}
	_, ratingPerUnit, _ := ratingBehindStat(stat)
	return ratingPerUnit
}

// The stdev of a stat's EP in a targeted metric, per point, or 0 when the stat's or the reference's weight in it is 0.
// Every stat meets the target per point, so the ± the dialog shows per 1%, second or attack per second is the target
// times the stat's points in one (statWeightPointsPerUnit).
func statWeightEpStdev(result *StatWeightsResult, epReferenceStat, hpsReferenceStat proto.Stat, metric proto.StatWeightsTargetMetric, stat stats.UnitStat) float64 {
	values, refStat := statWeightTargetValues(result, epReferenceStat, hpsReferenceStat, metric)
	refWeight := values.Weights.Stats[refStat]
	if values.Weights.Get(stat) == 0 || refWeight == 0 {
		return 0
	}
	return values.WeightsStdev.Get(stat) / math.Abs(refWeight) / statWeightPointsPerUnit(stat)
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
		message.PrecisionError, message.PrecisionTarget, message.WeightStats = rule.errorCi, rule.target.GetEpCi(), rule.statProgress
	}, signals)
	if err != nil {
		return &proto.StatWeightsResult{Error: err}
	}
	return computeStatWeights(rule.calc())
}
