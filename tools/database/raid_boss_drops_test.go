package database

import (
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

// A boss with an NPC adds its row and names it on each drop, and a group names the encounter, each at the raid's
// difficulty. An item AtlasLoot already drops stops the run.
func TestAddRaidBossDrops(t *testing.T) {
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{
		{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1, 2}},
		{Name: "Council", Zone: 3, Items: []int32{2}},
	}

	atlas := NewWowDatabase()
	atlas.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 5}}}}}
	if err := AddRaidBossDrops(atlas, map[int32]bool{3: true}); err != nil {
		t.Fatal(err)
	}
	if npc := atlas.Npcs[7]; npc.GetName() != "Boss" || npc.GetZoneId() != 3 {
		t.Errorf("npc row %v", npc)
	}
	raid := ParseDungeonDifficulty(true)
	boss := &proto.DropSource{NpcId: 7, ZoneId: 3, Difficulty: raid}
	council := &proto.DropSource{ZoneId: 3, OtherName: "Council", Difficulty: raid}
	if sources := atlas.Items[1].Sources; len(sources) != 1 || !googleProto.Equal(sources[0].GetDrop(), boss) {
		t.Errorf("item 1 sources %v", sources)
	}
	if sources := atlas.Items[2].Sources; len(sources) != 3 || !googleProto.Equal(sources[1].GetDrop(), boss) || !googleProto.Equal(sources[2].GetDrop(), council) {
		t.Errorf("item 2 sources %v", sources)
	}

	atlas = NewWowDatabase()
	atlas.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 9, ZoneId: 3}}}}}
	if err := AddRaidBossDrops(atlas, map[int32]bool{3: true}); err == nil {
		t.Error("an item AtlasLoot drops: no error")
	}
}

// A drop in an instance Forever does not open neither stops the run nor stays once the phases are set; every other
// source stays.
func TestDropsNotInForever(t *testing.T) {
	table := overrides.RaidBossDrops
	t.Cleanup(func() { overrides.RaidBossDrops = table })
	overrides.RaidBossDrops = []overrides.BossLoot{{Npc: 7, Name: "Boss", Zone: 3, Items: []int32{1}}}
	var closed int32
	for zone := range DropZonesNotInForever {
		closed = zone
	}

	atlas := NewWowDatabase()
	atlas.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 9, ZoneId: closed}}}}}
	if err := AddRaidBossDrops(atlas, map[int32]bool{3: true}); err != nil {
		t.Fatalf("a drop in an instance Forever does not open stopped the run: %v", err)
	}
	quest := &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 5}}}
	enchant := &proto.UIEnchant{EffectId: 1, Sources: []*proto.UIItemSource{atlas.Items[1].Sources[0], quest}}
	atlas.Enchants[EnchantToDBKey(enchant)] = enchant

	RemoveDropsNotInForever(atlas)
	if sources := atlas.Items[1].Sources; len(sources) != 1 || sources[0].GetDrop().GetNpcId() != 7 {
		t.Errorf("item sources = %v, want only the boss drop", sources)
	}
	if sources := enchant.Sources; len(sources) != 1 || sources[0] != quest {
		t.Errorf("enchant sources = %v, want only the quest", sources)
	}
}
