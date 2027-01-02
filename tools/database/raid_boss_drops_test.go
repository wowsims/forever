package database

import (
	"maps"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/dbc"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

// A boss with an NPC adds its row and names it on each drop, and a group names the encounter. An item AtlasLoot already
// drops stops the run.
func TestAddRaidBossDrops(t *testing.T) {
	loot := []overrides.BossLoot{
		{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1, 2}},
		{Name: "Council", Zone: 3, Items: []int32{2}},
	}

	atlas := NewWowDatabase()
	atlas.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 5}}}}}
	if err := AddRaidBossDrops(atlas, loot); err != nil {
		t.Fatal(err)
	}
	if npc := atlas.Npcs[7]; npc.GetName() != "Boss" || npc.GetZoneId() != 3 {
		t.Errorf("npc row %v", npc)
	}
	boss := &proto.DropSource{NpcId: 7, ZoneId: 3}
	council := &proto.DropSource{ZoneId: 3, OtherName: "Council"}
	if sources := atlas.Items[1].Sources; len(sources) != 1 || !googleProto.Equal(sources[0].GetDrop(), boss) {
		t.Errorf("item 1 sources %v", sources)
	}
	if sources := atlas.Items[2].Sources; len(sources) != 3 || !googleProto.Equal(sources[1].GetDrop(), boss) || !googleProto.Equal(sources[2].GetDrop(), council) {
		t.Errorf("item 2 sources %v", sources)
	}

	atlas = NewWowDatabase()
	atlas.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 9, ZoneId: 3}}}}}
	if err := AddRaidBossDrops(atlas, loot); err == nil {
		t.Error("an item AtlasLoot drops: no error")
	}
}

// Makes zone the only one in DropZonesNotInForever for the test.
func closeZone(t *testing.T, zone int32) {
	t.Helper()
	zones := DropZonesNotInForever
	t.Cleanup(func() { DropZonesNotInForever = zones })
	DropZonesNotInForever = map[int32]bool{zone: true}
}

// A drop in an instance Forever does not open neither stops the run nor stays on an item or enchant, and other sources stay.
func TestDropsNotInForever(t *testing.T) {
	closeZone(t, 4)
	closed := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 9, ZoneId: 4}}}

	atlas := NewWowDatabase()
	atlas.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{closed}}
	if err := AddRaidBossDrops(atlas, []overrides.BossLoot{{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1}}}); err != nil {
		t.Fatalf("a drop in an instance Forever does not open stopped the run: %v", err)
	}
	quest := &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 5}}}
	enchant := &proto.UIEnchant{EffectId: 1, Sources: []*proto.UIItemSource{closed, quest}}
	atlas.Enchants[EnchantToDBKey(enchant)] = enchant

	RemoveDropsNotInForever(atlas)
	if sources := atlas.Items[1].Sources; len(sources) != 1 || sources[0].GetDrop().GetNpcId() != 7 {
		t.Errorf("item sources = %v, want only the boss drop", sources)
	}
	if sources := enchant.Sources; len(sources) != 1 || sources[0] != quest {
		t.Errorf("enchant sources = %v, want only the quest", sources)
	}
}

// A listed tier token gives way to its pieces, and a token no boss lists stops the run.
func TestResolveRaidBossDrops(t *testing.T) {
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1, 50}}}

	loot, err := ResolveRaidBossDrops(map[int32][]int32{50: {51, 52}})
	if err != nil {
		t.Fatal(err)
	}
	if len(loot) != 1 || loot[0].Npc != 7 || !slices.Equal(loot[0].Items, []int32{1, 51, 52}) {
		t.Errorf("loot = %v, want boss 7 with items [1 51 52]", loot)
	}
	if !slices.Equal(overrides.RaidBossDrops[0].Items, []int32{1, 50}) {
		t.Errorf("the override's items became %v", overrides.RaidBossDrops[0].Items)
	}

	if _, err := ResolveRaidBossDrops(map[int32][]int32{50: {51}, 60: {61}}); err == nil {
		t.Error("token 60 no boss lists: no error")
	}
}

// A token buys the pieces of its sets in its slot whose classes it covers. Each case adds one fault that stops the run.
func TestTierTokenPieces(t *testing.T) {
	tokens := overrides.TierTokens
	t.Cleanup(func() { overrides.TierTokens = tokens })
	const warrior, paladin, priest, mage = 1 << 0, 1 << 1, 1 << 4, 1 << 7
	chests := map[int32]proto.ItemType{10: proto.ItemType_ItemTypeChest, 11: proto.ItemType_ItemTypeChest}
	classes := map[int32]int32{10: paladin | priest, 11: mage}
	pieces := []tierSetPiece{
		{id: 101, allowableClass: paladin, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900},
		{id: 102, allowableClass: priest, inventoryType: dbc.INVTYPE_ROBE, itemSet: 902},
		{id: 103, allowableClass: mage, inventoryType: dbc.INVTYPE_ROBE, itemSet: 900},
	}

	overrides.TierTokens = chests
	bought, err := tierTokenPieces(classes, pieces)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bought[10], []int32{101, 102}) || !slices.Equal(bought[11], []int32{103}) || len(bought) != 2 {
		t.Errorf("pieces = %v, want 10: [101 102], 11: [103]", bought)
	}

	for _, c := range []struct {
		name    string
		tokens  map[int32]proto.ItemType // added to chests
		classes map[int32]int32          // added to classes
		pieces  []tierSetPiece           // added to pieces
	}{
		{name: "a token buying two pieces of one set",
			pieces: []tierSetPiece{{id: 104, allowableClass: paladin, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900}}},
		{name: "a piece no token buys",
			pieces: []tierSetPiece{{id: 106, allowableClass: paladin, inventoryType: dbc.INVTYPE_LEGS, itemSet: 900}}},
		{name: "a piece two tokens buy, token 12 buying warrior piece 107 too",
			tokens:  map[int32]proto.ItemType{12: proto.ItemType_ItemTypeChest},
			classes: map[int32]int32{12: paladin | warrior},
			pieces:  []tierSetPiece{{id: 107, allowableClass: warrior, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900}}},
		{name: "a token that buys no piece",
			tokens:  map[int32]proto.ItemType{13: proto.ItemType_ItemTypeHead},
			classes: map[int32]int32{13: paladin}},
		{name: "a token the game files lack, alone in its slot with the classless piece 108",
			tokens: map[int32]proto.ItemType{14: proto.ItemType_ItemTypeFeet},
			pieces: []tierSetPiece{{id: 108, inventoryType: dbc.INVTYPE_FEET, itemSet: 900}}},
	} {
		overrides.TierTokens = maps.Clone(chests)
		maps.Copy(overrides.TierTokens, c.tokens)
		caseClasses := maps.Clone(classes)
		maps.Copy(caseClasses, c.classes)
		if _, err := tierTokenPieces(caseClasses, append(slices.Clone(pieces), c.pieces...)); err == nil {
			t.Errorf("%s: no error", c.name)
		}
	}
}
