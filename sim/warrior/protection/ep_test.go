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

// Prints the EP of each Pre-BiS and BiS build on the UI's defaults: 0.6 x the threat weights (Strength = 1) plus 1.15 x the
// TMI weights (Stamina = 1), the spec's epRatios.
func TestPreBiSEp(t *testing.T) {
	if os.Getenv("EP_SWEEP") == "" {
		t.Skip("set EP_SWEEP=1 (and EP_SWEEP_ITERATIONS) to compute the Pre-BiS and BiS EP")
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
	builds := []struct {
		name, gear, talents string
		consumables         *proto.ConsumesSpec
	}{
		{"Pre-BiS - Offensive", "prebis_offensive", OffensiveProtectionTalents, DefaultConsumables},
		{"Pre-BiS - Balanced", "prebis_balanced", DefaultProtectionTalents, DefaultConsumables},
		{"BiS - Offensive", "bis_offensive", OffensiveProtectionTalents, BiSConsumables},
		{"BiS - Balanced", "bis_balanced", DefaultProtectionTalents, BiSConsumables},
	}
	for _, build := range builds {
		result := core.StatWeights(preBiSEpRequest(build.gear, build.talents, build.consumables, weigh, iterations))
		if result.Error != nil {
			t.Fatal(result.Error.Message)
		}
		tpsRef := result.Tps.Weights.Stats[proto.Stat_StatStrength]
		tmiRef := result.Tmi.Weights.Stats[proto.Stat_StatStamina]
		// HP5, hit and expertise are weighed above the baseline only, on half the iterations.
		ep := func(n, tps, tpsSd, tmi, tmiSd float64) (float64, float64) {
			root := math.Sqrt(n)
			a, b := 0.6*tps/tpsRef, 1.15*tmi/tmiRef
			sa, sb := 0.6*tpsSd/math.Abs(tpsRef)/root, 1.15*tmiSd/math.Abs(tmiRef)/root
			return a + b, math.Sqrt(sa*sa + sb*sb)
		}
		fmt.Printf("%s\n%-18s %9s %8s\n", build.name, "stat", "ep", "± se")
		for _, s := range weigh {
			v, se := ep(result.SampleCounts.Stats[s], result.Tps.Weights.Stats[s], result.Tps.WeightsStdev.Stats[s], result.Tmi.Weights.Stats[s], result.Tmi.WeightsStdev.Stats[s])
			fmt.Printf("%-18s %9.4f %8.4f\n", stats.Stat(s).StatName(), v, se)
		}
		i := int(proto.PseudoStat_PseudoStatMainHandDps)
		v, se := ep(result.SampleCounts.PseudoStats[i], result.Tps.Weights.PseudoStats[i], result.Tps.WeightsStdev.PseudoStats[i], result.Tmi.Weights.PseudoStats[i], result.Tmi.WeightsStdev.PseudoStats[i])
		fmt.Printf("%-18s %9.4f %8.4f\n", "MainHandDps", v, se)
	}
}

func preBiSEpRequest(gear, talents string, consumables *proto.ConsumesSpec, weigh []proto.Stat, iterations int32) *proto.StatWeightsRequest {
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
			Consumables:     consumables,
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
		SimOptions:         &proto.SimOptions{RandomSeed: 101, Iterations: iterations},
		Tanks:              []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}},
		StatsToWeigh:       weigh,
		PseudoStatsToWeigh: []proto.PseudoStat{proto.PseudoStat_PseudoStatMainHandDps},
		EpReferenceStat:    proto.Stat_StatStrength,
	}
}
