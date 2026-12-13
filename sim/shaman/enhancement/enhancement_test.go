package enhancement

import (
	"testing"

	"github.com/wowsims/forever/sim/common" // imported to get item effects included.
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

func init() {
	RegisterEnhancementShaman()
	common.RegisterAllEffects()
}

func TestEnhancement(t *testing.T) {
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{
		{
			Class:       proto.Class_ClassShaman,
			Race:        proto.Race_RaceOrc,
			OtherRaces:  []proto.Race{proto.Race_RaceTroll},
			SpecOptions: core.SpecOptionsCombo{Label: "Windfury", SpecOptions: imbueOptions(proto.ShamanImbue_WindfuryWeapon)},
			OtherSpecOptions: []core.SpecOptionsCombo{
				{Label: "Flametongue", SpecOptions: imbueOptions(proto.ShamanImbue_FlametongueWeapon)},
				{Label: "Frostbrand", SpecOptions: imbueOptions(proto.ShamanImbue_FrostbrandWeapon)},
				{Label: "Rockbiter", SpecOptions: imbueOptions(proto.ShamanImbue_RockbiterWeapon)},
			},
			GearSet:     core.GearSetCombo{Label: "default", GearSet: defaults.Equipment()},
			Talents:     DefaultTalents,
			Consumables: defaults.Settings.GetPlayer().GetConsumables(),
			Profession1: proto.Profession_Engineering,
			Profession2: proto.Profession_Leatherworking,
			Rotation:    defaultRotation,
			OtherRotations: []core.RotationCombo{
				core.RotationWithSpellIds("testing_book_ranks", defaultRotation, map[int32]int32{10442: 25361}),
			},
			ItemFilter: core.ItemFilter{
				WeaponTypes: []proto.WeaponType{
					proto.WeaponType_WeaponTypeAxe,
					proto.WeaponType_WeaponTypeMace,
				},
				HandTypes: []proto.HandType{proto.HandType_HandTypeTwoHand},
				ArmorType: proto.ArmorType_ArmorTypeMail,
				RangedWeaponTypes: []proto.RangedWeaponType{
					proto.RangedWeaponType_RangedWeaponTypeTotem,
				},
			},
		},
	}))
}

func imbueOptions(imbue proto.ShamanImbue) *proto.Player_EnhancementShaman {
	return &proto.Player_EnhancementShaman{
		EnhancementShaman: &proto.EnhancementShaman{
			Options: &proto.EnhancementShaman_Options{
				ClassOptions: &proto.ShamanOptions{
					ImbueMh: imbue,
				},
			},
		},
	}
}

// The page's defaults, whose gear, talents, consumables and rotation the suite sims.
var defaults = readDefaults()

var DefaultTalents = defaults.Settings.GetPlayer().GetTalentsString()

var defaultRotation = core.RotationCombo{Label: "default", Rotation: defaults.Rotation()}

func readDefaults() *siml.File {
	f, err := siml.ReadFile("../../../ui/specs/shaman/enhancement/defaults.siml")
	if err != nil {
		panic(err)
	}
	return f
}
