//go:build with_db

package sim

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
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
	return mageWith("preraid", "arcane", "050205223101311531-5500003-003")
}

func mageWith(gear, apl, talents string) *proto.Player {
	return presetPlayer(proto.Class_ClassMage, proto.Race_RaceGnome, "mage/dps", gear, apl, talents,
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
// pull stands its yards to the side of the place he gets to from the start, so a typed 5 is in his melee reach there. The
// weaving hunter opens with Volley on five or more targets, which reaches none that stand 30 yd off.
func TestPresetsPlaceTheEnemiesWhereTheirRunInEnds(t *testing.T) {
	stands := regexp.MustCompile(`\[(-?[\d.]+)\] \[(Target 2| \(#1\))\] Stands at \((-?[\d.]+), (-?[\d.]+)\)`)
	for name, tc := range map[string]struct {
		player *proto.Player
		gets   float64 // The player's yards from the boss once his run-in is over.
	}{
		"Fury warrior":         {furyWarrior(), 4.5},
		"cat":                  {catDruid(), 5},
		"bear":                 {bearDruid(), 4},
		"Retribution paladin":  {retributionPaladin(), 5},
		"weaving hunter":       {hunterWith("default"), 4.99},
		"clean weaving hunter": {hunterWith("clean_weave"), 4.99},
		"turret hunter":        {hunterWith("turret"), 12},
		"mage":                 {arcaneMage(), 28},
		"mage with a Blink in": {mageWith("preraidFrost", "frost", "203205-5-053500011121331251"), 8},
	} {
		for _, typed := range []float64{5, 30} {
			encounter := core.MakeSingleTargetEncounter(0)
			for range 5 {
				side := core.FreshDefaultTargetConfig()
				side.StandsAt = typed
				encounter.Targets = append(encounter.Targets, side)
			}
			logs := debugLogs(t, tc.player, encounter)
			got := map[string]bool{}
			for _, stand := range stands.FindAllStringSubmatch(logs, -1) {
				got[fmt.Sprintf("%s (%s, %s)", strings.TrimSpace(stand[2]), stand[3], stand[4])] = true
			}
			enemy, player := fmt.Sprintf("Target 2 (%.2f, %.2f)", tc.gets, typed), fmt.Sprintf("(#1) (%.2f, 0.00)", tc.gets)
			if !got[enemy] || !got[player] || strings.Count(fmt.Sprint(slices.Collect(maps.Keys(got))), "Target 2") != 1 {
				t.Errorf("%s, enemies at %v yd: they and the player stand at %v, want %s and %s", name, typed, slices.Sorted(maps.Keys(got)), enemy, player)
			}
			if typed == 30 && strings.Contains(logs, "[Target 3] {SpellID: 1279715}") {
				t.Errorf("%s: Volley hits an enemy 30 yd off", name)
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

// The boss walks 10 yd off. A Holy paladin, who swings in melee too, heals on from where he stands, and a Retribution paladin
// follows.
func TestAHolyPaladinStaysWhereHeStandsWhenTheBossWalksOff(t *testing.T) {
	holy := core.WithSpec(&proto.Player{
		Class: proto.Class_ClassPaladin, Race: proto.Race_RaceHuman, DistanceFromTarget: 4, ReactionTimeMs: 100,
		Equipment: core.GetGearSet("../ui/specs/paladin/holy/gear_sets", "default").GearSet,
		Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL}, Buffs: &proto.IndividualBuffs{},
	}, &proto.Player_HolyPaladin{HolyPaladin: &proto.HolyPaladin{Options: &proto.HolyPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}})
	retribution := retributionPaladin()
	retribution.DistanceFromTarget = 4
	for _, tc := range []struct {
		name    string
		player  *proto.Player
		follows bool
	}{{"Holy", holy, false}, {"Retribution", retribution, true}} {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{{At: &proto.PlanTime{At: 0.3}, Yards: 14}}}
		if got := strings.Contains(debugLogs(t, tc.player, encounter), "(#1)] Walking from"); got != tc.follows {
			t.Errorf("%s: walks %t, want %t", tc.name, got, tc.follows)
		}
	}
}

// The boss walks out of a priest's 40 yd. The heals the priest's rotation casts with him targeted, which land on the priest, go on.
func TestAHealerHealsOnWhenTheBossWalksOutOfRange(t *testing.T) {
	flashHeal := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: core.ActionID{SpellID: 10917}.ToProto()}}}
	priest := core.WithSpec(&proto.Player{
		Class: proto.Class_ClassPriest, Race: proto.Race_RaceHuman, DistanceFromTarget: 28, ReactionTimeMs: 100,
		Equipment: core.GetGearSet("../ui/specs/priest/healer/gear_sets", "preraid").GearSet,
		Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: flashHeal}}}, Buffs: &proto.IndividualBuffs{},
	}, &proto.Player_HealerPriest{HealerPriest: &proto.HealerPriest{Options: &proto.HealerPriest_Options{ClassOptions: &proto.PriestOptions{}}}})
	encounter := core.MakeSingleTargetEncounter(0)
	stands := strings.Count(debugLogs(t, priest, encounter), "Completed cast {SpellID: 10917")
	encounter.Plan = &proto.EncounterPlan{EnemyMoves: []*proto.PlanEnemyMove{{At: &proto.PlanTime{At: 0.01}, Yards: 60}}}
	if walks := strings.Count(debugLogs(t, priest, encounter), "Completed cast {SpellID: 10917"); stands == 0 || walks != stands {
		t.Errorf("%d heals with the boss at 28 yd and %d with him at 60, want as many", stands, walks)
	}
}
