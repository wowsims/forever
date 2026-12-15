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
	armor := map[string]map[int32]float64{}
	for _, class := range data.CreatureArmorByClass {
		if len(class.Levels) != len(core.CreatureStatsByLevel) {
			t.Errorf("CREATURE_ARMOR_BY_CLASS[%s] has %d levels, core.CreatureStatsByLevel has %d", class.ClassName, len(class.Levels), len(core.CreatureStatsByLevel))
		}
		armor[class.ClassName] = map[int32]float64{}
		for _, entry := range class.Levels {
			armor[class.ClassName][entry.Level] = entry.Armor
		}
	}
	warrior, paladin := armor[proto.Class_ClassWarrior.String()], armor[proto.Class_ClassPaladin.String()]
	paladinMod := core.ExpectedStatMods[core.UnitClassExpectedStatMods[proto.Class_ClassPaladin]].CreatureArmorMod
	for level, stats := range core.CreatureStatsByLevel {
		if warrior[level] != stats.Armor {
			t.Errorf("CREATURE_ARMOR_BY_CLASS[ClassWarrior][%d] = %v, want ExpectedStat's %v", level, warrior[level], stats.Armor)
		}
		if want := math.Floor(stats.Armor * paladinMod); paladin[level] != want {
			t.Errorf("CREATURE_ARMOR_BY_CLASS[ClassPaladin][%d] = %v, want ExpectedStat's %v times %v rounded down", level, paladin[level], stats.Armor, paladinMod)
		}
	}
	if core.CreatureArmor(60, proto.Class_ClassUnknown) != warrior[60] {
		t.Errorf("a target of no class has %v armor at 60, want the warrior's %v", core.CreatureArmor(60, proto.Class_ClassUnknown), warrior[60])
	}
}
