package database

import (
	"os"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools"
)

// 9161 Forest, 9165 Mountainous, 9203 Volcanic, 9324 Cavernous; 9071 is a single zone.
func TestApplyZoneAreas(t *testing.T) {
	zones := map[int32]*proto.UIZone{
		2677: {Id: 2677, Name: "Blackwing Lair"},
		3456: {Id: 3456, Name: "Naxxramas"},
	}
	areas := []areaTableRow{
		{ID: 2677, Name: "Blackwing Lair"},
		{ID: 3456, Name: "Naxxramas"},
		{ID: 16394, Name: "Naxxramas"},
		{ID: 44, Name: "Redridge Mountains"},
		{ID: 1000, Name: "Redridge Mountains", ParentID: 44},
		{ID: 1001, Name: "Lakeshire", ParentID: 44},
		{ID: 40, Name: "Westfall"},
	}
	members := []areaGroupMember{
		{9324, 2677}, {9203, 2677},
		{9202, 16394}, {9324, 3456},
		{9161, 1000}, {9165, 44}, {9161, 1001},
		{9071, 40},
		{9161, 99999},
	}

	applyZoneAreas(zones, members, areas)

	if got := zones[2677].AreaTypes; !slices.Equal(got, []proto.AreaType{proto.AreaType_AreaTypeCavernous, proto.AreaType_AreaTypeVolcanic}) {
		t.Errorf("Blackwing Lair reads %v, want Cavernous and Volcanic in enum order", got)
	}
	if got := zones[3456].AreaTypes; !slices.Equal(got, []proto.AreaType{proto.AreaType_AreaTypeHaunted, proto.AreaType_AreaTypeCavernous}) {
		t.Errorf("Naxxramas reads %v, want the second top-level row's Haunted folded into the zone the item sources know", got)
	}
	if _, dup := zones[16394]; dup {
		t.Error("the second top-level Naxxramas row became a zone of its own")
	}
	if got := zones[44]; got == nil || got.Name != "Redridge Mountains" ||
		!slices.Equal(got.AreaTypes, []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous}) {
		t.Errorf("Redridge reads %v, want one top-level zone that is Forest and Mountainous", got)
	}
	if _, dup := zones[1000]; dup {
		t.Error("the sub-area row named like its zone became a zone of its own")
	}
	if got := zones[1001]; got == nil || !slices.Equal(got.AreaTypes, []proto.AreaType{proto.AreaType_AreaTypeForestGrassland}) {
		t.Errorf("Lakeshire reads %v, want its own Forest zone since no top-level row shares its name", got)
	}
	if _, present := zones[40]; present {
		t.Error("a single-zone group made Westfall a zone")
	}
	if _, present := zones[99999]; present {
		t.Error("an area the game files do not name became a zone")
	}
}

// The committed zones carry the game files' instance types and parents. Onyxia's Lair (2159) sits on Kalimdor and is a
// raid only through the Map that names it.
func TestCommittedZoneInstanceTypesAndParents(t *testing.T) {
	DatabasePath = "wowsims.db"
	if _, err := os.Stat(DatabasePath); err != nil {
		t.Skipf("no game files database at %s", DatabasePath)
	}
	helper, err := NewDBHelper()
	if err != nil {
		t.Fatal(err)
	}
	defer helper.Close()
	types, err := LoadAreaInstanceTypes(helper)
	if err != nil {
		t.Fatal(err)
	}
	if got := proto.InstanceType(types[2159]); got != proto.InstanceType_InstanceTypeRaid {
		t.Errorf("Onyxia's Lair reads %v, want a raid", got)
	}
	committed := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	for id, zone := range committed.Zones {
		if want := proto.InstanceType(types[id]); zone.InstanceType != want {
			t.Errorf("zone %d (%s) reads %v, want %v", id, zone.Name, zone.InstanceType, want)
		}
	}
	parented := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	if err := LoadZoneParents(parented, helper); err != nil {
		t.Fatal(err)
	}
	for id, zone := range committed.Zones {
		if want := parented.Zones[id].ParentZoneId; zone.ParentZoneId != want {
			t.Errorf("zone %d (%s) lies in %d, want %d", id, zone.Name, zone.ParentZoneId, want)
		}
	}
}

// A zone takes the areas of every zone above it, and a loop in the parents ends.
func TestInheritZoneAreas(t *testing.T) {
	db := NewWowDatabase()
	db.Zones = map[int32]*proto.UIZone{
		1: {Id: 1, Name: "Raid", AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous}},
		2: {Id: 2, Name: "Area in the raid", ParentZoneId: 1, AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeSnowy}},
		3: {Id: 3, Name: "Area in that area", ParentZoneId: 2},
		4: {Id: 4, Name: "Loop", ParentZoneId: 5, AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeDesert}},
		5: {Id: 5, Name: "Loop back", ParentZoneId: 4, AreaTypes: []proto.AreaType{proto.AreaType_AreaTypeSwamp}},
	}

	InheritZoneAreas(db)
	forestMountainSnow := []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous, proto.AreaType_AreaTypeSnowy}
	if got := db.Zones[1].AreaTypes; !slices.Equal(got, []proto.AreaType{proto.AreaType_AreaTypeForestGrassland, proto.AreaType_AreaTypeMountainous}) {
		t.Errorf("the raid reads %v, want only its own areas", got)
	}
	if got := db.Zones[2].AreaTypes; !slices.Equal(got, forestMountainSnow) {
		t.Errorf("the area in the raid reads %v, want its own and the raid's", got)
	}
	if got := db.Zones[3].AreaTypes; !slices.Equal(got, forestMountainSnow) {
		t.Errorf("the area two levels down reads %v, want both zones' above it", got)
	}
	if got := db.Zones[4].AreaTypes; !slices.Equal(got, []proto.AreaType{proto.AreaType_AreaTypeDesert, proto.AreaType_AreaTypeSwamp}) {
		t.Errorf("the zone in a loop reads %v, want its own and the other's", got)
	}
}

// The committed zones hold the areas of the zones they lie in already.
func TestCommittedZonesHoldTheirParentsAreas(t *testing.T) {
	committed := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	want := map[int32][]proto.AreaType{}
	for id, zone := range committed.Zones {
		want[id] = slices.Clone(zone.AreaTypes)
	}
	InheritZoneAreas(committed)
	for id, zone := range committed.Zones {
		if !slices.Equal(zone.AreaTypes, want[id]) {
			t.Errorf("zone %d (%s) reads %v, want %v", id, zone.Name, want[id], zone.AreaTypes)
		}
	}
}

// A consumable's zone stats take in the areas of the zones they name, and only those.
func TestExpandZoneStats(t *testing.T) {
	db := NewWowDatabase()
	db.Zones = map[int32]*proto.UIZone{
		1: {Id: 1, Name: "Raid"},
		2: {Id: 2, Name: "Area in the raid", ParentZoneId: 1},
		3: {Id: 3, Name: "Other zone"},
		4: {Id: 4, Name: "Area in the other zone", ParentZoneId: 3},
	}
	db.Consumables = map[int32]*proto.Consumable{9: {Id: 9, ZoneStats: []*proto.ZoneStats{{ZoneIds: []int32{1}}}}}

	ExpandZoneStats(db)
	if got := db.Consumables[9].ZoneStats[0].ZoneIds; !slices.Equal(got, []int32{1, 2}) {
		t.Errorf("zone stats name %v, want the raid and its area", got)
	}
}

// The committed zone stats hold the areas inside their zones already.
func TestCommittedZoneStatsHoldTheirAreas(t *testing.T) {
	committed := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	want := map[int32][][]int32{}
	for id, consumable := range committed.Consumables {
		for _, entry := range consumable.ZoneStats {
			want[id] = append(want[id], slices.Clone(entry.ZoneIds))
		}
	}
	ExpandZoneStats(committed)
	for id, consumable := range committed.Consumables {
		for i, entry := range consumable.ZoneStats {
			if !slices.Equal(entry.ZoneIds, want[id][i]) {
				t.Errorf("consumable %d lists zones %v, want %v", id, want[id][i], entry.ZoneIds)
			}
		}
	}
}
