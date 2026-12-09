//go:build with_db

package protection

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// Prints the EP of each Pre-BiS build on the UI's defaults: 0.6 x the threat weights (Strength = 1) plus 1.15 x the
// TMI weights (Stamina = 1), the spec's epRatios.
func TestPreBiSEp(t *testing.T) {
	if os.Getenv("EP_SWEEP") == "" {
		t.Skip("set EP_SWEEP=1 (and EP_SWEEP_ITERATIONS) to compute the Pre-BiS EP")
	}
	iterations := int32(50000)
	if n, err := strconv.Atoi(os.Getenv("EP_SWEEP_ITERATIONS")); err == nil && n > 0 {
		iterations = int32(n)
	}
	// The spec's epStats.
	weigh := []proto.Stat{
		proto.Stat_StatStamina,
		proto.Stat_StatHP5,
		proto.Stat_StatStrength,
		proto.Stat_StatAgility,
		proto.Stat_StatAttackPower,
		proto.Stat_StatHitRating,
		proto.Stat_StatHasteRating,
		proto.Stat_StatCritRating,
		proto.Stat_StatArmorPenetration,
		proto.Stat_StatExpertiseRating,
		proto.Stat_StatDefenseRating,
		proto.Stat_StatBlockRating,
		proto.Stat_StatBlockValue,
		proto.Stat_StatDodgeRating,
		proto.Stat_StatParryRating,
		proto.Stat_StatArmor,
		proto.Stat_StatBonusArmor,
		proto.Stat_StatArmorNoMods,
	}
	builds := []struct{ name, gear, talents string }{
		{"Pre-BiS - Offensive", "prebis_offensive", OffensiveProtectionTalents},
		{"Pre-BiS - Balanced", "prebis_balanced", DefaultProtectionTalents},
	}
	for _, build := range builds {
		result := core.StatWeights(preBiSEpRequest(build.gear, build.talents, weigh, iterations))
		if result.Error != nil {
			t.Fatal(result.Error.Message)
		}
		fmt.Printf("%s\n%-18s %9s %8s\n", build.name, "stat", "ep", "90% ±")
		row := func(name string, stat stats.UnitStat) {
			tps, tmi := core.EpValueOf(result, proto.EpMetric_EpMetricTps, stat), core.EpValueOf(result, proto.EpMetric_EpMetricTmi, stat)
			fmt.Printf("%-18s %9.4f %8.4f\n", name, 0.6*tps.Ep+1.15*tmi.Ep, math.Hypot(0.6*tps.EpCi, 1.15*tmi.EpCi))
		}
		for _, s := range weigh {
			row(stats.Stat(s).StatName(), stats.UnitStatFromStat(stats.Stat(s)))
		}
		row("MainHandDps", stats.UnitStatFromPseudoStat(proto.PseudoStat_PseudoStatMainHandDps))
	}
}

func preBiSEpRequest(gear, talents string, weigh []proto.Stat, iterations int32) *proto.StatWeightsRequest {
	target := core.FreshDefaultTargetConfig()
	target.Id = 31146
	target.Name = "Raid Target"
	target.Stats[stats.BlockValue] = 54
	target.Stats[stats.Health] = 1428900
	return &proto.StatWeightsRequest{
		Player: &proto.Player{
			Name: "Prot", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			TalentsString:   talents,
			ReactionTimeMs:  250,
			InFrontOfTarget: true,
			Profession1:     proto.Profession_Engineering,
			Profession2:     proto.Profession_Blacksmithing,
			Equipment:       core.GetGearSet("../../../ui/specs/warrior/protection/gear_sets", gear).GearSet,
			Consumables:     DefaultConsumables,
			Buffs:           &proto.IndividualBuffs{GreaterBlessingOfKings: true, GreaterBlessingOfMight: 1},
			HealingModel: &proto.HealingModel{
				Hps: 760, CadenceSeconds: 0.3, CadenceVariation: 0.64, AbsorbFrac: 0.015, BurstWindow: 6, InspirationUptime: 0.25,
			},
			Spec: &proto.Player_ProtectionWarrior{ProtectionWarrior: &proto.ProtectionWarrior{
				Options: &proto.ProtectionWarrior_Options{ClassOptions: &proto.WarriorOptions{
					QueueDelay: 250, UseBattleShout: true, DefaultStance: proto.WarriorStance_WarriorStanceDefensive, StanceSnapshot: true,
				}},
			}},
			Rotation: core.GetAplRotation("../../../ui/specs/warrior/protection/apls", "default").Rotation,
		},
		RaidBuffs: &proto.RaidBuffs{
			PowerWordFortitude: true, MarkOfTheWild: true, StrengthOfEarthTotem: 1, WindfuryTotem: true, GraceOfAirTotem: 1,
			LeaderOfThePack: true, ShadowProtection: true,
		},
		PartyBuffs: &proto.PartyBuffs{},
		Debuffs: &proto.Debuffs{
			CurseOfRecklessness: true, FaerieFire: true, ExposeArmor: true, InsectSwarm: true, CurseOfWeakness: true, Vindication: true,
		},
		Encounter: &proto.Encounter{
			Duration: 180, DurationVariation: 5, ExecuteProportion_20: 0.2, ExecuteProportion_35: 0.35,
			Targets: []*proto.Target{target},
		},
		SimOptions: &proto.SimOptions{RandomSeed: 101, Iterations: iterations},
		Tanks:      []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}},
		Plan: &proto.EpPlan{
			Stats:       weigh,
			PseudoStats: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps},
			Metrics: []*proto.EpPlanMetric{
				{Metric: proto.EpMetric_EpMetricTps, Reference: proto.Stat_StatStrength},
				{Metric: proto.EpMetric_EpMetricTmi, Reference: proto.Stat_StatStamina},
			},
		},
	}
}
