//go:build with_db

package feralbear

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// Prints component EP and the preset score for the Bear test encounter. DPS and threat use Strength, and
// survival uses Armor. Stat weights split the iteration count above and below the baseline.
func TestDefaultEp(t *testing.T) {
	if os.Getenv("EP_SWEEP") == "" {
		t.Skip("set EP_SWEEP=1 (and EP_SWEEP_ITERATIONS) to compute default EP")
	}
	iterations := int32(12500)
	if n, err := strconv.Atoi(os.Getenv("EP_SWEEP_ITERATIONS")); err == nil && n > 0 {
		iterations = int32(n)
	}
	base := bearRequest(selectedAdaptiveBearAPL(), iterations)
	// The UI default assumes a raid bleed for Rend and Tear.
	base.Raid.Parties[0].Players[0].GetFeralBearDruid().Options.AssumeBleedActive = true
	// IsTest caps the sim at 3 workers. Labeled RNG is turned on inside stat weights.
	base.SimOptions.IsTest = false
	// The spec's epStats.
	weigh := []proto.Stat{
		proto.Stat_StatStamina,
		proto.Stat_StatHP5,
		proto.Stat_StatAgility,
		proto.Stat_StatStrength,
		proto.Stat_StatAttackPower,
		proto.Stat_StatFeralAttackPower,
		proto.Stat_StatArmor,
		proto.Stat_StatBonusArmor,
		proto.Stat_StatArmorNoMods,
		proto.Stat_StatDodgeRating,
		proto.Stat_StatDefenseRating,
		proto.Stat_StatHitRating,
		proto.Stat_StatCritRating,
		proto.Stat_StatHasteRating,
		proto.Stat_StatExpertiseRating,
		proto.Stat_StatPhysicalDamage,
		proto.Stat_StatArmorPenetration,
	}
	result := core.StatWeights(&proto.StatWeightsRequest{
		Player:     base.Raid.Parties[0].Players[0],
		RaidBuffs:  base.Raid.Buffs,
		PartyBuffs: base.Raid.Parties[0].Buffs,
		Debuffs:    base.Raid.Debuffs,
		Encounter:  base.Encounter,
		SimOptions: base.SimOptions,
		Tanks:      base.Raid.Tanks,
		Plan: &proto.EpPlan{
			Stats:       weigh,
			PseudoStats: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps},
			Metrics: []*proto.EpPlanMetric{
				{Metric: proto.EpMetric_EpMetricDps, Reference: proto.Stat_StatStrength},
				{Metric: proto.EpMetric_EpMetricTps, Reference: proto.Stat_StatStrength},
				{Metric: proto.EpMetric_EpMetricDtps, Reference: proto.Stat_StatArmor},
				{Metric: proto.EpMetric_EpMetricTmi, Reference: proto.Stat_StatArmor},
				{Metric: proto.EpMetric_EpMetricDeath, Reference: proto.Stat_StatArmor},
			},
		},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	fmt.Printf("%-22s %10s %9s %9s | %10s %9s %9s | %10s %9s %9s | %12s %9s | %13s\n",
		"stat", "dps/pt", "dps ep", "90% ±", "tps/pt", "tps ep", "90% ±", "tmi/pt", "surv ep", "90% ±", "death/pt", "death ep", "Bear score/pt")
	row := func(name string, stat stats.UnitStat) {
		dps, tps := core.EpValueOf(result, proto.EpMetric_EpMetricDps, stat), core.EpValueOf(result, proto.EpMetric_EpMetricTps, stat)
		tmi, death := core.EpValueOf(result, proto.EpMetric_EpMetricTmi, stat), core.EpValueOf(result, proto.EpMetric_EpMetricDeath, stat)
		dtps := core.EpValueOf(result, proto.EpMetric_EpMetricDtps, stat)
		fmt.Printf("%-22s %10.4f %9.4f %9.4f | %10.4f %9.4f %9.4f | %10.5f %9.4f %9.4f | %12.3e %9.4f | %13.6f\n",
			name, dps.Weight, dps.Ep, dps.EpCi, tps.Weight, tps.Ep, tps.EpCi, tmi.Weight, tmi.Ep, tmi.EpCi, death.Weight, death.Ep,
			dps.Weight-0.030384808158588433*dtps.Weight-25.454022400236774*tmi.Weight)
	}
	for _, s := range weigh {
		row(stats.Stat(s).StatName(), stats.UnitStatFromStat(stats.Stat(s)))
	}
	row("MainHandDps", stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMainHandDps))
}
