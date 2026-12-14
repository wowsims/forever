package database

import (
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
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
	if err := AddRaidBossDrops(atlas); err != nil {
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
	if err := AddRaidBossDrops(atlas); err == nil {
		t.Error("an item AtlasLoot drops: no error")
	}
}
