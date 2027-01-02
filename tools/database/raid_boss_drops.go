package database

import (
	"database/sql"
	"fmt"
	"maps"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/dbc"
	"github.com/wowsims/forever/tools/database/overrides"
)

// Instances the game files hold but Forever does not open. Their drops keep the items they alone give Unknown, and
// leave the database after that. Forever's own raids drop some of their items, whose drops there come from AllTheThings.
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

// overrides.RaidBossDrops with each token of tokenPieces replaced by its pieces. A token no boss lists stops the run.
func ResolveRaidBossDrops(tokenPieces map[int32][]int32) ([]overrides.BossLoot, error) {
	listed := map[int32]bool{}
	loot := make([]overrides.BossLoot, len(overrides.RaidBossDrops))
	for i, boss := range overrides.RaidBossDrops {
		loot[i] = boss
		loot[i].Items = nil
		for _, id := range boss.Items {
			listed[id] = true
			if pieces, ok := tokenPieces[id]; ok {
				loot[i].Items = append(loot[i].Items, pieces...)
			} else {
				loot[i].Items = append(loot[i].Items, id)
			}
		}
	}
	for _, token := range slices.Sorted(maps.Keys(tokenPieces)) {
		if !listed[token] {
			return nil, fmt.Errorf("overrides.RaidBossDrops lists no drop for tier token %d", token)
		}
	}
	return loot, nil
}

// Adds the raid loot to the AtlasLoot drops, so it takes a raid's difficulty and stands in for QuestieDB's drops as
// AtlasLoot's do. An item AtlasLoot already lists a drop for outside DropZonesNotInForever stops the run.
func AddRaidBossDrops(atlas *WowDatabase, loot []overrides.BossLoot) error {
	for _, boss := range loot {
		for _, id := range boss.Items {
			if slices.ContainsFunc(atlas.Items[id].GetSources(), func(source *proto.UIItemSource) bool {
				return source.GetDrop() != nil && !dropNotInForever(source)
			}) {
				return fmt.Errorf("overrides.RaidBossDrops: AtlasLoot lists a drop for item %d, remove it from %s in zone %d", id, boss.Name, boss.Zone)
			}
		}
	}
	for _, boss := range loot {
		drop := &proto.DropSource{NpcId: boss.Npc, ZoneId: boss.Zone}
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

// An ItemSparse row of a piece an overrides.TierTokenSets set lists.
type tierSetPiece struct {
	id, allowableClass, inventoryType, itemSet int32
}

// The set pieces each token of overrides.TierTokens buys, from the game files' rows of the tokens and the sets. A set's
// crafted pieces carry its id in ItemSparse, but its list leaves them out.
func LoadTierTokenPieces(dbHelper *DBHelper) (map[int32][]int32, error) {
	tokens, err := LoadRows(dbHelper.db, fmt.Sprintf(`SELECT ID, AllowableClass FROM ItemSparse WHERE ID IN (%s)`,
		joinIDs(slices.Sorted(maps.Keys(overrides.TierTokens)))),
		func(rows *sql.Rows) ([2]int32, error) {
			var token [2]int32
			return token, rows.Scan(&token[0], &token[1])
		})
	if err != nil {
		return nil, fmt.Errorf("loading the tier tokens: %w", err)
	}
	classes := make(map[int32]int32, len(tokens))
	for _, token := range tokens {
		classes[token[0]] = token[1]
	}
	pieces, err := LoadRows(dbHelper.db, fmt.Sprintf(`
		SELECT s.ID, s.AllowableClass, s.InventoryType, ItemSet.ID
		FROM ItemSet, json_each(ItemSet.ItemID) piece
		JOIN ItemSparse s ON s.ID = piece.value
		WHERE ItemSet.ID IN (%s)`, joinIDs(overrides.TierTokenSets)),
		func(rows *sql.Rows) (tierSetPiece, error) {
			var piece tierSetPiece
			return piece, rows.Scan(&piece.id, &piece.allowableClass, &piece.inventoryType, &piece.itemSet)
		})
	if err != nil {
		return nil, fmt.Errorf("loading the tier sets: %w", err)
	}
	return tierTokenPieces(classes, pieces)
}

// A token buys each set piece in its slot whose classes its own cover, given each token's AllowableClass. Every token
// must buy a piece, every piece must have exactly one token, and no token buys two pieces of one set.
func tierTokenPieces(classes map[int32]int32, setPieces []tierSetPiece) (map[int32][]int32, error) {
	tokenIDs := slices.Sorted(maps.Keys(overrides.TierTokens))
	for _, id := range tokenIDs {
		if _, ok := classes[id]; !ok {
			return nil, fmt.Errorf("overrides.TierTokens: the game files hold no item %d", id)
		}
	}
	pieces := map[int32][]int32{}
	type tokenSet struct{ token, set int32 }
	bought := map[tokenSet]int32{}
	for _, piece := range setPieces {
		var buyers []int32
		for _, id := range tokenIDs {
			if dbc.MapInventoryTypeToItemType[int(piece.inventoryType)] == overrides.TierTokens[id] && piece.allowableClass&^classes[id] == 0 {
				buyers = append(buyers, id)
			}
		}
		if len(buyers) != 1 {
			return nil, fmt.Errorf("overrides.TierTokens: set %d piece %d is bought by tokens %v, want one", piece.itemSet, piece.id, buyers)
		}
		if other, ok := bought[tokenSet{buyers[0], piece.itemSet}]; ok {
			return nil, fmt.Errorf("overrides.TierTokens: token %d buys pieces %d and %d of set %d", buyers[0], other, piece.id, piece.itemSet)
		}
		bought[tokenSet{buyers[0], piece.itemSet}] = piece.id
		pieces[buyers[0]] = append(pieces[buyers[0]], piece.id)
	}
	for _, id := range tokenIDs {
		if len(pieces[id]) == 0 {
			return nil, fmt.Errorf("overrides.TierTokens: token %d buys no piece of overrides.TierTokenSets", id)
		}
		slices.Sort(pieces[id])
	}
	return pieces, nil
}
