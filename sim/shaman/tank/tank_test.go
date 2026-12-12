package tank

import (
	"testing"

	"github.com/wowsims/forever/sim/common" // imported to get item effects included.
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

func init() {
	RegisterTankShaman()
	common.RegisterAllEffects()
}

func TestTank(t *testing.T) {
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{
		{
			Class:       proto.Class_ClassShaman,
			Race:        proto.Race_RaceOrc,
			OtherRaces:  []proto.Race{proto.Race_RaceTauren},
			SpecOptions: core.SpecOptionsCombo{Label: "Rockbiter", SpecOptions: defaults.Settings.GetPlayer().GetSpec()},
			GearSet:     core.GearSetCombo{Label: "default", GearSet: defaults.Equipment()},
			Talents:     DefaultTalents,
			Consumables: defaults.Settings.GetPlayer().GetConsumables(),
			Profession1: proto.Profession_Engineering,
			Profession2: proto.Profession_Leatherworking,
			Rotation:    core.RotationCombo{Label: "default", Rotation: defaults.Rotation()},

			StartingDistance: 5,
			IndividualBuffs:  core.FullTankIndividualBuffs,

			IsTank:          true,
			InFrontOfTarget: true,

			ItemFilter: core.ItemFilter{
				ArmorType: proto.ArmorType_ArmorTypeMail,
				WeaponTypes: []proto.WeaponType{
					proto.WeaponType_WeaponTypeAxe,
					proto.WeaponType_WeaponTypeMace,
					proto.WeaponType_WeaponTypeShield,
				},
				HandTypes: []proto.HandType{
					proto.HandType_HandTypeMainHand,
					proto.HandType_HandTypeOffHand,
					proto.HandType_HandTypeOneHand,
				},
				RangedWeaponTypes: []proto.RangedWeaponType{
					proto.RangedWeaponType_RangedWeaponTypeTotem,
				},
			},
		},
	}))
}

// The page's defaults, whose gear, talents, consumables, options and rotation the suite sims.
var defaults = readDefaults()

var DefaultTalents = defaults.Settings.GetPlayer().GetTalentsString()

func readDefaults() *siml.File {
	f, err := siml.ReadFile("../../../ui/specs/shaman/tank/defaults.siml")
	if err != nil {
		panic(err)
	}
	return f
}
