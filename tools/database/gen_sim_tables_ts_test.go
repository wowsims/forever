package database

import (
	"math"
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

func TestSimTablesTSData(t *testing.T) {
	data := simTablesTSData()

	itemTypes := map[string]bool{}
	for _, entry := range data.ItemTypeToSlots {
		itemTypes[entry.ItemTypeName] = true
	}
	for itemType := range core.ItemTypeToSlotsMap {
		if !itemTypes[proto.ItemType_name[int32(itemType)]] {
			t.Errorf("ITEM_TYPE_TO_SLOTS is missing %s", proto.ItemType_name[int32(itemType)])
		}
	}

	familyMobTypes := map[string]string{}
	for _, entry := range data.CreatureFamilyMobTypes {
		familyMobTypes[entry.CreatureFamilyName] = entry.MobTypeName
	}
	for family, mobType := range map[proto.CreatureFamily]proto.MobType{
		proto.CreatureFamily_CreatureFamilyWolf:    proto.MobType_MobTypeBeast,
		proto.CreatureFamily_CreatureFamilyAquatic: proto.MobType_MobTypeUnknown,
	} {
		if got := familyMobTypes[family.String()]; got != mobType.String() {
			t.Errorf("CREATURE_FAMILY_MOB_TYPES gives %s %q, want %s", family, got, mobType)
		}
	}
	for _, entry := range data.CreatureArmorByClass {
		if len(entry.Levels) != len(core.CreatureStatsByLevel) {
			t.Errorf("CREATURE_ARMOR_BY_CLASS[%s] has %d levels, core.CreatureStatsByLevel has %d", entry.ClassName, len(entry.Levels), len(core.CreatureStatsByLevel))
		}
		mod := core.ExpectedStatMods[core.UnitClassExpectedStatMods[proto.Class(proto.Class_value[entry.ClassName])]].CreatureArmorMod
		for _, level := range entry.Levels {
			if want := math.Floor(core.CreatureStatsByLevel[level.Level].Armor * mod); level.Armor != want {
				t.Errorf("CREATURE_ARMOR_BY_CLASS[%s][%d] = %v, want ExpectedStat's armor times %v rounded down, %v", entry.ClassName, level.Level, level.Armor, mod, want)
			}
		}
	}
	if got, want := core.CreatureArmor(60, proto.Class_ClassUnknown), core.CreatureArmor(60, proto.Class_ClassWarrior); got != want {
		t.Errorf("a target of no class has %v armor at 60, want the warrior's %v", got, want)
	}
}
