package database

import (
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/dbc"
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

// Adds overrides.RaidBossDrops to the AtlasLoot drops, so they take a raid's difficulty and stand in for QuestieDB's
// drops as AtlasLoot's do. A token of tokenPieces drops as its pieces, and each of its tokens must be listed. An item
// AtlasLoot already lists a drop for outside DropZonesNotInForever stops the run.
func AddRaidBossDrops(atlas *WowDatabase, tokenPieces map[int32][]int32) error {
	listed := map[int32]bool{}
	items := func(boss overrides.BossLoot) []int32 {
		var ids []int32
		for _, id := range boss.Items {
			listed[id] = true
			if pieces, ok := tokenPieces[id]; ok {
				ids = append(ids, pieces...)
			} else {
				ids = append(ids, id)
			}
		}
		return ids
	}
	for _, boss := range overrides.RaidBossDrops {
		for _, id := range items(boss) {
			if slices.ContainsFunc(atlas.Items[id].GetSources(), func(source *proto.UIItemSource) bool {
				return source.GetDrop() != nil && !dropNotInForever(source)
			}) {
				return fmt.Errorf("overrides.RaidBossDrops: AtlasLoot lists a drop for item %d, remove it from %s in zone %d", id, boss.Name, boss.Zone)
			}
		}
	}
	for _, token := range slices.Sorted(maps.Keys(tokenPieces)) {
		if !listed[token] {
			return fmt.Errorf("overrides.RaidBossDrops lists no drop for tier token %d", token)
		}
	}
	for _, boss := range overrides.RaidBossDrops {
		drop := &proto.DropSource{NpcId: boss.Npc, ZoneId: boss.Zone}
		if boss.Npc == 0 {
			drop.OtherName = boss.Name
		} else {
			atlas.MergeNpc(&proto.UINPC{Id: boss.Npc, Name: boss.Name, ZoneId: boss.Zone})
		}
		for _, id := range items(boss) {
			atlas.MergeItem(&proto.UIItem{Id: id, Sources: []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: drop}}}})
		}
	}
	return nil
}

// An ItemSparse row of a tier token or of a piece of overrides.TierTokenSets.
type tierTokenItem struct {
	id, allowableClass, inventoryType, itemSet int32
	crafted                                    bool
}

// The set pieces each token of overrides.TierTokens buys, from the game files' rows of the tokens and the sets.
func LoadTierTokenPieces(dbHelper *DBHelper) (map[int32][]int32, error) {
	list := func(ids []int32) string {
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = fmt.Sprint(id)
		}
		return strings.Join(parts, ", ")
	}
	rows, err := LoadRows(dbHelper.db, fmt.Sprintf(`
		SELECT s.ID, s.AllowableClass, s.InventoryType, s.ItemSet, COALESCE(d.Description_lang, '') = 'Crafted'
		FROM ItemSparse s
		LEFT JOIN ItemNameDescription d ON d.ID = s.ItemNameDescriptionID
		WHERE s.ID IN (%s) OR s.ItemSet IN (%s)`,
		list(slices.Sorted(maps.Keys(overrides.TierTokens))), list(overrides.TierTokenSets)),
		func(rows *sql.Rows) (tierTokenItem, error) {
			var item tierTokenItem
			return item, rows.Scan(&item.id, &item.allowableClass, &item.inventoryType, &item.itemSet, &item.crafted)
		})
	if err != nil {
		return nil, fmt.Errorf("loading the tier tokens and their sets: %w", err)
	}
	return tierTokenPieces(rows)
}

// A token buys each uncrafted piece of overrides.TierTokenSets in its slot whose classes its own cover. Every token
// must buy a piece, every such piece must have exactly one token, and no token buys two pieces of one set.
func tierTokenPieces(rows []tierTokenItem) (map[int32][]int32, error) {
	tokens := map[int32]tierTokenItem{}
	for _, row := range rows {
		if _, ok := overrides.TierTokens[row.id]; ok {
			tokens[row.id] = row
		}
	}
	tokenIDs := slices.Sorted(maps.Keys(overrides.TierTokens))
	for _, id := range tokenIDs {
		if _, ok := tokens[id]; !ok {
			return nil, fmt.Errorf("overrides.TierTokens: the game files hold no item %d", id)
		}
	}
	pieces := map[int32][]int32{}
	type tokenSet struct{ token, set int32 }
	bought := map[tokenSet]int32{}
	for _, row := range rows {
		if row.crafted || !slices.Contains(overrides.TierTokenSets, row.itemSet) {
			continue
		}
		var buyers []int32
		for _, id := range tokenIDs {
			token := tokens[id]
			if dbc.MapInventoryTypeToItemType[int(row.inventoryType)] == overrides.TierTokens[id] && row.allowableClass&^token.allowableClass == 0 {
				buyers = append(buyers, id)
			}
		}
		if len(buyers) != 1 {
			return nil, fmt.Errorf("overrides.TierTokens: set %d piece %d is bought by tokens %v, want one", row.itemSet, row.id, buyers)
		}
		if other, ok := bought[tokenSet{buyers[0], row.itemSet}]; ok {
			return nil, fmt.Errorf("overrides.TierTokens: token %d buys pieces %d and %d of set %d", buyers[0], other, row.id, row.itemSet)
		}
		bought[tokenSet{buyers[0], row.itemSet}] = row.id
		pieces[buyers[0]] = append(pieces[buyers[0]], row.id)
	}
	for _, id := range tokenIDs {
		if len(pieces[id]) == 0 {
			return nil, fmt.Errorf("overrides.TierTokens: token %d buys no piece of overrides.TierTokenSets", id)
		}
		slices.Sort(pieces[id])
	}
	return pieces, nil
}
