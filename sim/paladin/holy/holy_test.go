package holy

import (
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

func init() {
	RegisterHolyPaladin()
	common.RegisterAllEffects()
}

// Pins the final character stats for the gear preset, and the healing of the Holy preset rotation on a
// raid-healing encounter. The stats test's empty APL rotation and fake prepull (no SkipRotation) make it
// exercise a full environment reset, the path the UI's stats request takes.
func TestHolyPaladin(t *testing.T) {
	var generators []core.TestGenerator
	for _, gearSet := range []string{"default"} {
		player := core.WithSpec(
			&proto.Player{
				Class:         proto.Class_ClassPaladin,
				Race:          proto.Race_RaceUndead,
				Equipment:     core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", gearSet).GearSet,
				Consumables:   FullConsumes,
				Buffs:         core.FullIndividualBuffs,
				TalentsString: StandardTalents,
				Profession1:   proto.Profession_Enchanting,
				Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
			},
			PlayerOptions,
		)
		generators = append(generators, &core.SingleCharacterStatsTestGenerator{
			Name: gearSet,
			Request: &proto.ComputeStatsRequest{
				Raid: core.SinglePlayerRaidProto(player, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs),
			},
		})
	}
	generators = append(generators, &core.SingleDpsTestGenerator{
		Name:    "Holy-RaidHealing10",
		Request: raidHealingRequest("holy_testing", StandardTalents),
	})
	core.RunTestSuite(t, t.Name(), generators)
}

// A preset build's rotation, options, consumables and buffs on its encounter, in the default gear,
// with the Raid healing assignment of a 10-player group: nine target dummies, four in the paladin's
// party and five in a second one.
func raidHealingRequest(buildFile string, talents string) *proto.RaidSimRequest {
	build := core.GetTestBuildFromJSON(proto.Class_ClassPaladin, "../../../ui/specs/paladin/holy/builds", buildFile,
		core.ItemFilter{}, nil, nil)
	player := core.WithSpec(
		&proto.Player{
			Class:                 proto.Class_ClassPaladin,
			Race:                  build.Race,
			Equipment:             core.GetGearSet("../../../ui/specs/paladin/holy/gear_sets", "default").GearSet,
			Consumables:           build.Consumables,
			Buffs:                 build.IndividualBuffs,
			TalentsString:         talents,
			Profession1:           build.Profession1,
			Profession2:           build.Profession2,
			Rotation:              build.Rotation.Rotation,
			HealingModel:          build.HealingModel,
			DistanceFromTarget:    build.StartingDistance,
			ReactionTimeMs:        build.ReactionTimeMs,
			ReactionTimeMaxMs:     build.ReactionTimeMaxMs,
			ChannelClipDelayMs:    build.ChannelClipDelayMs,
			ChannelClipDelayMaxMs: build.ChannelClipDelayMaxMs,
		},
		build.SpecOptions.SpecOptions,
	)
	raid := core.SinglePlayerRaidProto(player, build.PartyBuffs, build.RaidBuffs, build.Debuffs)
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = 9
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  build.Encounter.Encounter,
		SimOptions: core.DefaultSimTestOptions,
	}
}

// The Holy preset rotation casts each of its spells on the raid-healing encounter, and the Light's Vigil
// party heal lands.
func TestHolyPresetCastsEachOfItsSpells(t *testing.T) {
	request := raidHealingRequest("holy_testing", StandardTalents)
	request.SimOptions = &proto.SimOptions{Iterations: 20, RandomSeed: 1}
	result := core.RunRaidSim(request)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}

	casts := map[int32]int32{}
	healing := map[int32]float64{}
	for _, action := range result.RaidMetrics.Parties[0].Players[0].Actions {
		id := action.Id.GetSpellId()
		for _, target := range action.Targets {
			casts[id] += target.Casts
			healing[id] += target.Healing
		}
	}
	for _, spell := range []struct {
		name string
		id   int32
	}{
		{"Oath of Light", 1328548},
		{"Light's Vigil", 1311595},
		{"Holy Shock", 25903},
		{"Divine Favor", 20216},
		{"Holy Light", 10329},
		{"Flash of Light", 19943},
	} {
		if casts[spell.id] == 0 {
			t.Errorf("the preset never cast %s (%d)", spell.name, spell.id)
		}
	}
	if healing[1311596] == 0 {
		t.Error("Light's Vigil's party heal (1311596) healed nothing")
	}
}

// 35/16: Illumination, Divine Favor, Oath of Light, Holy Shock, Boundless Light, Holy Power and
// Light's Vigil, with Divine Intellect, Precision, Sacred Duty, Toughness and Anticipation behind them.
var StandardTalents = "55320015022101251-503020005001"

var FullConsumes = &proto.ConsumesSpec{
	FlaskId:        13512,  // Flask of Supreme Power
	FoodId:         250066, // Soaring Pamplona
	OffensivePotId: 250949, // Major Mender's Potion
}

var PlayerOptions = &proto.Player_HolyPaladin{
	HolyPaladin: &proto.HolyPaladin{
		Options: &proto.HolyPaladin_Options{
			ClassOptions: &proto.PaladinOptions{},
		},
	},
}
