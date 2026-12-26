//go:build with_db

package sim

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

// A preset's player that many yards from the boss.
func presetPlayer(class proto.Class, race proto.Race, folder, gear, apl, talents string, spec any, yards float64) *proto.Player {
	return core.WithSpec(&proto.Player{
		Class: class, Race: race, TalentsString: talents, DistanceFromTarget: yards, ReactionTimeMs: 100,
		Equipment: core.GetGearSet("../ui/specs/"+folder+"/gear_sets", gear).GearSet,
		Rotation:  core.GetAplRotation("../ui/specs/"+folder+"/apls", apl).Rotation,
		Buffs:     &proto.IndividualBuffs{},
	}, spec)
}

func furyWarrior() *proto.Player {
	return presetPlayer(proto.Class_ClassWarrior, proto.Race_RaceOrc, "warrior/dps", "p1_fury", "fury", "30303213102-050530035122100231",
		&proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{
			UseBattleShout: true, DefaultStance: proto.WarriorStance_WarriorStanceBerserker,
		}}}}, 25)
}

func bearDruid() *proto.Player {
	return presetPlayer(proto.Class_ClassDruid, proto.Race_RaceTauren, "druid/feralbear", "bear", "adaptive", "-50230332123110125511-055",
		&proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{Options: &proto.FeralBearDruid_Options{}}}, 25)
}

func catDruid() *proto.Player {
	return presetPlayer(proto.Class_ClassDruid, proto.Race_RaceTauren, "druid/feralcat", "cat", "adaptive", "050021-53200032123012125001-055",
		&proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{Options: &proto.FeralCatDruid_Options{}}}, 25)
}

func retributionPaladin() *proto.Player {
	return presetPlayer(proto.Class_ClassPaladin, proto.Race_RaceHuman, "paladin/retribution", "default", "default", "050250002-501-05233011201301351",
		&proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{Options: &proto.RetributionPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}}, 25)
}

func hunterWith(apl string) *proto.Player {
	return presetPlayer(proto.Class_ClassHunter, proto.Race_RaceOrc, "hunter/dps", "prebis_weave", apl, "-3053552511523051-5",
		&proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{ClassOptions: &proto.HunterOptions{Ammo: proto.HunterOptions_ThoriumHeadedArrow}}}}, 12)
}

func arcaneMage() *proto.Player {
	return presetPlayer(proto.Class_ClassMage, proto.Race_RaceGnome, "mage/dps", "preraid", "arcane", "050205223101311531-5500003-003",
		&proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{ClassOptions: &proto.MageOptions{}}}}, 28)
}

func debugLogs(t *testing.T, player *proto.Player, encounter *proto.Encounter) string {
	t.Helper()
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, Debug: true},
	})
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}
	return result.Logs
}

// Each preset runs, charges or steps in from its own start, the hunters with stops for Auto Shot. An enemy there from the
// pull then stands its yards to the side of the place the player fights from.
func TestPresetsPlaceTheEnemiesWhereTheirRunInEnds(t *testing.T) {
	placed := regexp.MustCompile(`\[(-?[\d.]+)\] \[Target 2\] Stands at \((-?[\d.]+), (-?[\d.]+)\)`)
	for name, tc := range map[string]struct {
		player     *proto.Player
		stands     float64 // The player's yards from the boss as the enemy is placed.
		by         float64 // Seconds after the pull.
		fightsFrom float64 // Another place the player fights from.
	}{
		"Fury warrior":         {furyWarrior(), 4.5, 1, 4.5},
		"cat":                  {catDruid(), 5, 3, 5},
		"bear":                 {bearDruid(), 4, 2, 4},
		"Retribution paladin":  {retributionPaladin(), 5, 4, 5},
		"weaving hunter":       {hunterWith("default"), 4.99, 7, 13.19},
		"clean weaving hunter": {hunterWith("clean_weave"), 4.99, 7, 13.19},
		"turret hunter":        {hunterWith("turret"), 12, 7, 12},
		"mage":                 {arcaneMage(), 28, 0, 28},
	} {
		for _, typed := range []float64{5, 30} {
			encounter := core.MakeSingleTargetEncounter(0)
			side := core.FreshDefaultTargetConfig()
			side.StandsAt = typed
			encounter.Targets = append(encounter.Targets, side)
			stands := placed.FindAllStringSubmatch(debugLogs(t, tc.player, encounter), -1)
			if len(stands) == 0 {
				t.Fatalf("%s: the enemy never stands", name)
			}
			last := stands[len(stands)-1]
			var at, x, y float64
			for i, value := range []*float64{&at, &x, &y} {
				*value, _ = strconv.ParseFloat(last[i+1], 64)
			}
			if math.Abs(x-tc.stands) > 0.01 || y != typed || at > tc.by {
				t.Errorf("%s, an enemy at %v yd: %s, want it at (%v, %v) by %v s", name, typed, last[0], tc.stands, typed, tc.by)
			}
			if from := math.Hypot(x-tc.fightsFrom, y); typed == 30 && math.Abs(from-typed) > 1.2 {
				t.Errorf("%s: an enemy at 30 yd is %s from %v yd off the boss", name, fmt.Sprintf("%.1f yd", from), tc.fightsFrom)
			}
		}
	}
}

// A guardian summoned at the enemy comes in beside it, wherever the boss has walked to. The hunter summons the hawks from his
// shooting spot.
func TestAHawkComesInAtTheBossThatHasWalkedOff(t *testing.T) {
	hunter := hunterWith("turret")
	hunter.TalentsString = "5320001505101251-3050552"
	for _, variable := range hunter.Rotation.ValueVariables {
		if variable.Name == "Use Summon Hawk" {
			variable.Value = &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: "true"}}}
		}
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{{At: &proto.PlanTime{At: 0.05}, Yards: 30, Seconds: 1}}}
	stands := regexp.MustCompile(`Hawk \d\S*\] Stands at \((-?[\d.]+), 0.00\)`).FindAllStringSubmatch(debugLogs(t, hunter, encounter), -1)
	if len(stands) == 0 {
		t.Fatal("no hawk was summoned")
	}
	// The boss ends 30 yd from the shooting spot at 12.
	if at := stands[len(stands)-1][1]; at != "-13.00" {
		t.Errorf("the last hawk comes in at %s, want -13.00, 5 yd from the boss", at)
	}
}
