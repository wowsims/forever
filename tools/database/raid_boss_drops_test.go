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
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{
		{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1, 2}},
		{Name: "Council", Zone: 3, Items: []int32{2}},
	}

	atlas := NewWowDatabase()
	atlas.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 5}}}}}
	if err := AddRaidBossDrops(atlas, nil); err != nil {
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
	if err := AddRaidBossDrops(atlas, nil); err == nil {
		t.Error("an item AtlasLoot drops: no error")
	}
}

// A drop in an instance Forever does not open neither stops the run nor stays on an item or enchant, and other sources stay.
func TestDropsNotInForever(t *testing.T) {
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1}}}
	zones := DropZonesNotInForever
	t.Cleanup(func() { DropZonesNotInForever = zones })
	DropZonesNotInForever = map[int32]bool{4: true}
	closed := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 9, ZoneId: 4}}}

	atlas := NewWowDatabase()
	atlas.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{closed}}
	if err := AddRaidBossDrops(atlas, nil); err != nil {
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

// A listed tier token drops as its pieces, and a token no boss lists stops the run.
func TestAddRaidBossDropsTierTokens(t *testing.T) {
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1, 50}}}

	atlas := NewWowDatabase()
	if err := AddRaidBossDrops(atlas, map[int32][]int32{50: {51, 52}}); err != nil {
		t.Fatal(err)
	}
	if atlas.Items[50] != nil {
		t.Errorf("token 50 took a drop: %v", atlas.Items[50])
	}
	for _, id := range []int32{1, 51, 52} {
		if sources := atlas.Items[id].GetSources(); len(sources) != 1 || sources[0].GetDrop().GetNpcId() != 7 {
			t.Errorf("item %d sources %v, want the boss drop", id, sources)
		}
	}

	if err := AddRaidBossDrops(NewWowDatabase(), map[int32][]int32{50: {51}, 60: {61}}); err == nil {
		t.Error("token 60 no boss lists: no error")
	}
}

// A token buys the pieces of its sets in its slot whose classes it covers. A piece no token or two tokens buy, a token
// buying two pieces of one set or none, and a token the game files lack stop the run.
func TestTierTokenPieces(t *testing.T) {
	tokens, sets := overrides.TierTokens, overrides.TierTokenSets
	t.Cleanup(func() { overrides.TierTokens, overrides.TierTokenSets = tokens, sets })
	chests := map[int32]proto.ItemType{10: proto.ItemType_ItemTypeChest, 11: proto.ItemType_ItemTypeChest}
	overrides.TierTokens = maps.Clone(chests)
	overrides.TierTokenSets = []int32{900, 902}
	const warrior, paladin, priest, mage = 1 << 0, 1 << 1, 1 << 4, 1 << 7
	rows := []tierTokenItem{
		{id: 10, allowableClass: paladin | priest},
		{id: 11, allowableClass: mage},
		{id: 101, allowableClass: paladin, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900},
		{id: 102, allowableClass: priest, inventoryType: dbc.INVTYPE_ROBE, itemSet: 902},
		{id: 103, allowableClass: mage, inventoryType: dbc.INVTYPE_ROBE, itemSet: 900},
		{id: 105, allowableClass: paladin, inventoryType: dbc.INVTYPE_CHEST, itemSet: 901},
	}
	pieces, err := tierTokenPieces(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pieces[10], []int32{101, 102}) || !slices.Equal(pieces[11], []int32{103}) || len(pieces) != 2 {
		t.Errorf("pieces = %v, want 10: [101 102], 11: [103]", pieces)
	}

	twin := append(slices.Clone(rows), tierTokenItem{id: 104, allowableClass: paladin, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900})
	if _, err := tierTokenPieces(twin); err == nil {
		t.Error("a token buying two pieces of one set: no error")
	}

	legs := append(slices.Clone(rows), tierTokenItem{id: 106, allowableClass: paladin, inventoryType: dbc.INVTYPE_LEGS, itemSet: 900})
	if _, err := tierTokenPieces(legs); err == nil {
		t.Error("a piece no token buys: no error")
	}

	// Token 12 has warrior piece 107 to itself, so piece 101 is the only fault.
	overrides.TierTokens[12] = proto.ItemType_ItemTypeChest
	shared := append(slices.Clone(rows),
		tierTokenItem{id: 12, allowableClass: paladin | warrior},
		tierTokenItem{id: 107, allowableClass: warrior, inventoryType: dbc.INVTYPE_CHEST, itemSet: 900})
	if _, err := tierTokenPieces(shared); err == nil {
		t.Error("a piece two tokens buy: no error")
	}

	overrides.TierTokens = maps.Clone(chests)
	overrides.TierTokens[13] = proto.ItemType_ItemTypeHead
	if _, err := tierTokenPieces(append(slices.Clone(rows), tierTokenItem{id: 13, allowableClass: paladin})); err == nil {
		t.Error("a token that buys no piece: no error")
	}

	// Token 14, alone in its slot and with no row, would take the classless piece 108 as its own.
	overrides.TierTokens = maps.Clone(chests)
	overrides.TierTokens[14] = proto.ItemType_ItemTypeFeet
	if _, err := tierTokenPieces(append(slices.Clone(rows), tierTokenItem{id: 108, inventoryType: dbc.INVTYPE_FEET, itemSet: 900})); err == nil {
		t.Error("a token the game files lack: no error")
	}
}
