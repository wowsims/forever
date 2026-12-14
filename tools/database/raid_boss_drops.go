package database

import (
	"fmt"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
)

// Adds overrides.RaidBossDrops to the AtlasLoot drops, so they take a raid's difficulty and stand in for QuestieDB's
// drops as AtlasLoot's do.
func AddRaidBossDrops(atlas *WowDatabase) error {
	for _, boss := range overrides.RaidBossDrops {
		for _, id := range boss.Items {
			if slices.ContainsFunc(atlas.Items[id].GetSources(), func(source *proto.UIItemSource) bool { return source.GetDrop() != nil }) {
				return fmt.Errorf("overrides.RaidBossDrops: AtlasLoot lists a drop for item %d, so its entry under %s goes", id, boss.Name)
			}
		}
	}
	for _, boss := range overrides.RaidBossDrops {
		drop := &proto.DropSource{NpcId: boss.Npc, ZoneId: boss.Zone}
		if boss.Npc == 0 {
			drop.OtherName = boss.Name
		} else {
			atlas.MergeNpc(&proto.UINPC{Id: boss.Npc, Name: boss.Name, ZoneId: boss.Zone})
		}
		for _, id := range boss.Items {
			item := atlas.Items[id]
			if item == nil {
				item = &proto.UIItem{Id: id}
				atlas.Items[id] = item
			}
			item.Sources = append(item.Sources, &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: drop}})
		}
	}
	return nil
}
