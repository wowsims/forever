package retribution

import (
	"testing"

	"github.com/wowsims/forever/sim/common" // imported to get item effects included.
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

func init() {
	RegisterRetributionPaladin()
	common.RegisterAllEffects()
}

func TestRetribution(t *testing.T) {
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{retributionSuite(), shockadinSuite()}))
}

func BenchmarkRetribution(b *testing.B) {
	unsealed := retributionSuite()
	shock := shockadinSuite()

	b.Run("Unsealed Wrath", func(b *testing.B) { core.CharacterBenchmark(b, unsealed) })
	b.Run("Holy Shock", func(b *testing.B) { core.CharacterBenchmark(b, shock) })
}

func shockadinSuite() core.CharacterSuiteConfig {
	build := buildPlayer("holy_shock")
	return core.CharacterSuiteConfig{
		Class:            proto.Class_ClassPaladin,
		Race:             proto.Race_RaceUndead,
		OtherRaces:       []proto.Race{proto.Race_RaceHuman},
		SpecOptions:      core.SpecOptionsCombo{Label: "HolyShock", SpecOptions: DefaultSpecOptions},
		StartingDistance: 25,
		Consumables:      build.GetConsumables(),
		Profession1:      proto.Profession_Engineering,
		Profession2:      proto.Profession_Blacksmithing,
		GearSet:          core.GetGearSet("../../../ui/specs/paladin/retribution/gear_sets", "holy_shock"),
		ItemSwapSet:      core.GetItemSwapGearSet("../../../ui/specs/paladin/retribution/gear_sets", "holy_shock_item_swap"),
		Talents:          build.GetTalentsString(),
		Rotation:         core.GetAplRotation("../../../ui/specs/paladin/retribution/apls", "holy_shock"),
		ItemFilter: core.ItemFilter{
			WeaponTypes: []proto.WeaponType{
				proto.WeaponType_WeaponTypeAxe,
				proto.WeaponType_WeaponTypeMace,
				proto.WeaponType_WeaponTypeOffHand,
				proto.WeaponType_WeaponTypePolearm,
				proto.WeaponType_WeaponTypeShield,
				proto.WeaponType_WeaponTypeSword,
			},
			ArmorType: proto.ArmorType_ArmorTypePlate,
			HandTypes: []proto.HandType{
				proto.HandType_HandTypeMainHand,
				proto.HandType_HandTypeOneHand,
				proto.HandType_HandTypeTwoHand,
			},
			RangedWeaponTypes: []proto.RangedWeaponType{
				proto.RangedWeaponType_RangedWeaponTypeLibram,
			},
		},
	}
}

func retributionSuite() core.CharacterSuiteConfig {
	return core.CharacterSuiteConfig{
		Class:            proto.Class_ClassPaladin,
		Race:             proto.Race_RaceUndead,
		OtherRaces:       []proto.Race{proto.Race_RaceHuman},
		SpecOptions:      core.SpecOptionsCombo{Label: "Default", SpecOptions: DefaultSpecOptions},
		StartingDistance: 25,
		Consumables:      buildPlayer("unsealed_wrath").GetConsumables(),
		Profession1:      proto.Profession_Engineering,
		Profession2:      proto.Profession_Blacksmithing,
		GearSet:          core.GetGearSet("../../../ui/specs/paladin/retribution/gear_sets", "default"),
		Talents:          UnsealedWrathTalents,
		Rotation:         core.GetAplRotation("../../../ui/specs/paladin/retribution/apls", "default"),
		OtherRotations: []core.RotationCombo{
			core.GetAplRotation("../../../ui/specs/paladin/retribution/apls", "uw_sor_sof"),
		},
		ItemFilter: core.ItemFilter{
			WeaponTypes: []proto.WeaponType{
				proto.WeaponType_WeaponTypePolearm,
				proto.WeaponType_WeaponTypeSword,
				proto.WeaponType_WeaponTypeAxe,
				proto.WeaponType_WeaponTypeMace,
			},
			ArmorType: proto.ArmorType_ArmorTypePlate,
			HandTypes: []proto.HandType{proto.HandType_HandTypeTwoHand},
			RangedWeaponTypes: []proto.RangedWeaponType{
				proto.RangedWeaponType_RangedWeaponTypeLibram,
			},
		},
	}
}

var DefaultSpecOptions = &proto.Player_RetributionPaladin{
	RetributionPaladin: &proto.RetributionPaladin{
		Options: &proto.RetributionPaladin_Options{
			ClassOptions: &proto.PaladinOptions{},
		},
	},
}

var UnsealedWrathTalents = "050250002-501-05233011201301351"

// The player a preset build states.
func buildPlayer(build string) *proto.Player {
	f, err := siml.ReadFile("../../../ui/specs/paladin/retribution/builds/" + build + ".siml")
	if err != nil {
		panic(err)
	}
	return f.Settings.GetPlayer()
}
