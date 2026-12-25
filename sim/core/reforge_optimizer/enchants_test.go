package reforgeoptimizer

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// The EP the coefficients give at the weights, as the solve's objective adds them up.
func coeffsEP(coeffs map[string]float64, weights core.UnitStats) float64 {
	ep := 0.0
	for key, value := range coeffs {
		switch key {
		case statCoeffKey(proto.Stat_StatHitRating):
			ep += value * weights.Stats[stats.HitRating]
		case statCoeffKey(proto.Stat_StatHasteRating):
			ep += value * weights.Stats[stats.HasteRating]
		case pseudoStatCoeffKey(proto.PseudoStat_PseudoStatRangedHitPercent):
			ep += value * getUnitStat(weights, stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedHitPercent))
		}
	}
	return ep
}

func TestApplyPseudoStatsFallsBackOnTheChannelsTheSpecShows(t *testing.T) {
	ratingWeights := core.NewUnitStats()
	ratingWeights.Stats[stats.HitRating] = 5
	ratingWeights.Stats[stats.HasteRating] = 2
	rangedHitWeights := core.NewUnitStats()
	rangedHitWeights.Stats[stats.HitRating] = 5
	rangedHitWeights = setUnitStat(rangedHitWeights, stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatRangedHitPercent), 2)

	// 2523 Biznicks 247x128 Accurascope's 3% ranged hit, a 1% hit that reaches melee and ranged attacks, and a
	// 1% haste that reaches them.
	scope := pseudoStatsProto(map[proto.PseudoStat]float64{proto.PseudoStat_PseudoStatRangedHitPercent: 3}).PseudoStats
	physicalHit := pseudoStatsProto(map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatMeleeHitPercent:  1,
		proto.PseudoStat_PseudoStatRangedHitPercent: 1,
	}).PseudoStats
	physicalHaste := pseudoStatsProto(map[proto.PseudoStat]float64{
		proto.PseudoStat_PseudoStatMeleeHastePercent:  1,
		proto.PseudoStat_PseudoStatRangedHastePercent: 1,
	}).PseudoStats

	// The channel percents the warrior, Elemental, Enhancement, Retribution and hunter specs show.
	melee := []proto.PseudoStat{proto.PseudoStat_PseudoStatMeleeHitPercent, proto.PseudoStat_PseudoStatMeleeCritPercent, proto.PseudoStat_PseudoStatMeleeHastePercent}
	ranged := []proto.PseudoStat{proto.PseudoStat_PseudoStatRangedHitPercent, proto.PseudoStat_PseudoStatRangedCritPercent, proto.PseudoStat_PseudoStatRangedHastePercent}
	spell := []proto.PseudoStat{proto.PseudoStat_PseudoStatSpellHitPercent, proto.PseudoStat_PseudoStatSpellCritPercent, proto.PseudoStat_PseudoStatSpellHastePercent}
	warrior := melee
	elemental := spell
	meleeAndSpell := append(slices.Clone(melee), spell...)
	hunter := append(slices.Clone(melee), ranged...)

	for _, test := range []struct {
		name        string
		pseudoStats []float64
		weights     core.UnitStats
		epChannels  []proto.PseudoStat
		want        float64
	}{
		{"scope on a warrior", scope, ratingWeights, warrior, 0},
		{"scope on Elemental", scope, ratingWeights, elemental, 0},
		{"scope on Retribution", scope, ratingWeights, meleeAndSpell, 0},
		{"scope on a hunter", scope, ratingWeights, hunter, 3 * core.HitRatingPerHitPercent * 5},
		{"scope with no channels listed", scope, ratingWeights, nil, 3 * core.HitRatingPerHitPercent * 5},
		{"scope on a warrior with a ranged hit weight", scope, rangedHitWeights, warrior, 3 * 2},
		{"scope on Retribution with a ranged hit weight", scope, rangedHitWeights, meleeAndSpell, 3 * 2},
		{"melee and ranged hit on a warrior", physicalHit, ratingWeights, warrior, core.HitRatingPerHitPercent * 5},
		{"melee and ranged haste on Elemental", physicalHaste, ratingWeights, elemental, 0},
		{"melee and ranged haste on Enhancement", physicalHaste, ratingWeights, meleeAndSpell, core.HasteRatingPerHastePercent * 2},
		{"melee and ranged haste on a hunter", physicalHaste, ratingWeights, hunter, core.HasteRatingPerHastePercent * 2},
	} {
		coeffs := map[string]float64{}
		applyPseudoStats(coeffs, test.pseudoStats, test.weights, test.epChannels)
		if got := coeffsEP(coeffs, test.weights); math.Abs(got-test.want) > 1e-9 {
			t.Errorf("%s: EP %v, want %v", test.name, got, test.want)
		}
	}
}
