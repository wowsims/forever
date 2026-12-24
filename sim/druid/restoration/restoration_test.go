package restoration

import (
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

func init() {
	RegisterRestorationDruid()
	common.RegisterAllEffects()
}

// Pins the final character stats for the gear preset, and the healing of the Restoration preset rotation
// on a raid-healing encounter. The stats test's empty APL rotation and fake prepull (no SkipRotation) make
// it exercise a full environment reset, the path the UI's stats request takes.
func TestRestorationDruid(t *testing.T) {
	var generators []core.TestGenerator
	for _, gearSet := range []string{"preraid"} {
		player := core.WithSpec(
			&proto.Player{
				Class:         proto.Class_ClassDruid,
				Race:          proto.Race_RaceTauren,
				Equipment:     core.GetGearSet("../../../ui/specs/druid/restoration/gear_sets", gearSet).GearSet,
				Consumables:   FullConsumes,
				Buffs:         core.FullIndividualBuffs,
				TalentsString: StandardTalents,
				Profession1:   proto.Profession_Tailoring,
				Profession2:   proto.Profession_Enchanting,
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
		Name:    "Restoration-RaidHealing10",
		Request: raidHealingRequest("resto_testing", StandardTalents),
	})
	core.RunTestSuite(t, t.Name(), generators)
}

// A preset build's rotation, options, consumables and buffs on its encounter, in the pre-raid gear, with
// the Raid healing assignment of a 10-player group: nine target dummies, four in the druid's party and
// five in a second one.
func raidHealingRequest(buildFile string, talents string) *proto.RaidSimRequest {
	build := core.GetTestBuildFromJSON(proto.Class_ClassDruid, "../../../ui/specs/druid/restoration/builds", buildFile,
		core.ItemFilter{}, nil, nil)
	player := core.WithSpec(
		&proto.Player{
			Class:                 proto.Class_ClassDruid,
			Race:                  build.Race,
			Equipment:             core.GetGearSet("../../../ui/specs/druid/restoration/gear_sets", "preraid").GearSet,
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

// The Restoration preset names consumables the sim has, its rotation casts each of its heals on the
// raid-healing encounter, Bloom heals, and Omen of Clarity procs from the heals.
func TestRestorationPresetCastsEachOfItsSpells(t *testing.T) {
	request := raidHealingRequest("resto_testing", StandardTalents)
	request.SimOptions = &proto.SimOptions{Iterations: 20, RandomSeed: 1}
	consumables := request.Raid.Parties[0].Players[0].Consumables
	for _, id := range append([]int32{consumables.FoodId, consumables.ResourcePotId, consumables.ConjuredId, consumables.MhImbueId},
		consumables.ElixirIds...) {
		if !core.HasConsumableEffect(id) {
			t.Errorf("the preset names consumable %d, which the sim has no effect for", id)
		}
	}

	result := core.RunRaidSim(request)
	if result.Error != nil {
		t.Fatal(result.Error.Message)
	}

	player := result.RaidMetrics.Parties[0].Players[0]
	casts := map[int32]int32{}
	healing := map[int32]float64{}
	for _, action := range player.Actions {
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
		{"Rejuvenation", 9841},
		{"Regrowth", 9858},
		{"Healing Touch", 9889},
		{"Wild Growth", 1238215},
		{"Swiftmend", 18562},
	} {
		if casts[spell.id] == 0 {
			t.Errorf("the preset never cast %s (%d)", spell.name, spell.id)
		}
	}
	if healing[1328622] == 0 {
		t.Error("Bloom (1328622) healed nothing")
	}
	clearcasting := false
	for _, aura := range player.Auras {
		if aura.Id.GetSpellId() == 16870 && aura.ProcsAvg > 0 {
			clearcasting = true
		}
	}
	if !clearcasting {
		t.Error("Omen of Clarity never procced Clearcasting from the heals")
	}
}

// EV-0274's Restoration list: Gift of Nature 5/5, Improved Rejuvenation 3/3, Improved Regrowth 5/5,
// Swiftmend, Nature's Swiftness, Bloom, Wild Growth, Living Spirit 3/3, Heart of the Wild 5/5,
// Reflection 3/3, Naturalist 5/5, Genesis 5/5, Nature's Majesty 2/2, Nature's Splendor, Starlight Wrath
// 4/5 and Moonglow 3/3.
var StandardTalents = "45302001--0553005103113051"

var FullConsumes = &proto.ConsumesSpec{
	FoodId:        250066, // Soaring Pamplona
	ResourcePotId: 13444,  // Major Mana Potion
}

var PlayerOptions = &proto.Player_RestorationDruid{
	RestorationDruid: &proto.RestorationDruid{
		Options: &proto.RestorationDruid_Options{
			ClassOptions: &proto.DruidOptions{},
		},
	},
}
