package database

import (
	"fmt"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
)

// Instances the game files hold but Forever does not open. Their drops keep the items they alone give Unknown, and
// leave the database after that. Forever's own raids drop some of their items, which overrides.RaidBossDrops lists.
var DropZonesNotInForever = map[int32]bool{
	2717: true, // Molten Core.
}

func dropNotInForever(source *proto.UIItemSource) bool {
	return DropZonesNotInForever[source.GetDrop().GetZoneId()]
}

// Removes the drops in DropZonesNotInForever from every item and enchant, once the phases are set.
func RemoveDropsNotInForever(db *WowDatabase) {
	for _, item := range db.Items {
		item.Sources = slices.DeleteFunc(item.Sources, dropNotInForever)
	}
	for _, enchant := range db.Enchants {
		enchant.Sources = slices.DeleteFunc(enchant.Sources, dropNotInForever)
	}
}

// Adds overrides.RaidBossDrops to the pruned AtlasLoot drops at the raid's difficulty, so they stand in for QuestieDB's
// drops as AtlasLoot's do. An item AtlasLoot still lists a drop for, outside DropZonesNotInForever, stops the run.
func AddRaidBossDrops(atlas *WowDatabase, raidZones map[int32]bool) error {
	for _, boss := range overrides.RaidBossDrops {
		for _, id := range boss.Items {
			if slices.ContainsFunc(atlas.Items[id].GetSources(), func(source *proto.UIItemSource) bool {
				return source.GetDrop() != nil && !dropNotInForever(source)
			}) {
				return fmt.Errorf("overrides.RaidBossDrops: AtlasLoot lists a drop for item %d, remove it from %s in zone %d", id, boss.Name, boss.Zone)
			}
		}
	}
	for _, boss := range overrides.RaidBossDrops {
		drop := &proto.DropSource{NpcId: boss.Npc, ZoneId: boss.Zone, Difficulty: ParseDungeonDifficulty(raidZones[boss.Zone])}
		if boss.Npc == 0 {
			drop.OtherName = boss.Name
		} else {
			atlas.MergeNpc(&proto.UINPC{Id: boss.Npc, Name: boss.Name, ZoneId: boss.Zone})
		}
		for _, id := range boss.Items {
			atlas.MergeItem(&proto.UIItem{Id: id, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: drop}}}})
		}
	}
	return nil
}
