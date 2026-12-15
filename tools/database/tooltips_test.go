package database

import (
	"maps"
	"slices"
	"testing"

	assetsdb "github.com/wowsims/forever/assets/database"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/dbc"
	"github.com/wowsims/forever/tools/tooltip"
)

// Every spell the item database names keeps its game files text on the site: its description and its buff text
// compile. Reads the DBC inputs gen_db writes, so it skips where they are absent, as in CI. The update workflows
// run it apart from the other generator tests, so a failure still opens their pull request, which names the spells.
func TestItemSpellTextsCompile(t *testing.T) {
	withDBCInputs(t)
	instance := dbc.GetDBC()

	named := itemDatabaseSpells(instance, assetsdb.Load())
	if len(named) == 0 {
		t.Fatal("the item database names no spell, so this proves nothing")
	}
	_, failed := spellTooltips(instance, tooltip.DBCTooltipDataProvider{DBC: instance}, &tooltipHeaders{tables: &spellTables{}}, named, nil, nil, nil)
	for _, f := range failed {
		t.Errorf("no tooltip text for %s", f)
	}
	if len(failed) > 0 {
		t.Log("each form named above needs reading in tools/tooltip before the next gen_db -gen=tooltips")
	}
	t.Logf("%d spells the item database names, %d of whose texts do not compile", len(named), len(failed))
}

// An item tooltip's folded stats are what the item database adds to the item's own stats for its equip spells, so the
// site leaves out the stat lines the game writes only in the spells' text. Reads the DBC inputs, so it skips without them.
func TestItemTooltipFoldedStatsMatchTheItemDatabase(t *testing.T) {
	withDBCInputs(t)
	instance := dbc.GetDBC()

	folding := 0
	for _, id := range slices.Sorted(maps.Keys(instance.Items)) {
		parsed := &proto.UIItem{Id: int32(id), ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
		dbc.MergeItemEffectsForAllStates(parsed)
		got := foldedEquipStats(instance, int32(id))
		if !maps.Equal(got, parsed.ScalingOptions[0].Stats) {
			t.Errorf("item %d: the tooltip folds %v, the item database adds %v", id, got, parsed.ScalingOptions[0].Stats)
		}
		if len(got) > 0 {
			folding++
		}
	}
	if folding == 0 {
		t.Fatal("no item folds an equip spell's stats, so this proves nothing")
	}
}

// An item tooltip's folded mob type stats are what the item database adds to the item's mob type stats for its equip
// spells, so the site writes an against-creature line only for the item's own. Reads the DBC inputs, so it skips without them.
func TestItemTooltipFoldedMobTypeStatsMatchTheItemDatabase(t *testing.T) {
	withDBCInputs(t)
	instance := dbc.GetDBC()

	folding := 0
	for _, id := range slices.Sorted(maps.Keys(instance.Items)) {
		parsed := &proto.UIItem{Id: int32(id), ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Stats: map[int32]float64{}}}}
		dbc.MergeItemEffectsForAllStates(parsed)
		added := map[int32]map[int32]float64{}
		for _, entry := range parsed.ScalingOptions[0].MobTypeStats {
			added[int32(entry.MobTypes[0])] = entry.Stats
		}
		got := foldedEquipMobTypeStats(instance, int32(id))
		if !maps.EqualFunc(got, added, maps.Equal) {
			t.Errorf("item %d: the tooltip folds %v, the item database adds %v", id, got, added)
		}
		if len(got) > 0 {
			folding++
		}
	}
	if folding == 0 {
		t.Fatal("no item folds an equip spell's mob type stats, so this proves nothing")
	}
}

// A set lists only the pieces of its ItemSet row that the game files hold. An item of the set the row leaves out, such as
// a Tier 0.5 piece with other stats, is a variant of the piece in its slot.
func TestSetTooltipListsTheGamesPieces(t *testing.T) {
	const set, listedChest, listedHelm, missing, robe, helm = 1679, 1, 2, 3, 11, 12
	instance := &dbc.DBC{Items: map[int]dbc.Item{
		robe: {Id: robe, ItemSetId: set, ItemSetName: "The Five Thunders"},
		helm: {Id: helm, ItemSetId: set, ItemSetName: "The Five Thunders"},
	}}
	every := map[int32]itemTooltip{
		listedChest: {InventoryType: int32(dbc.INVTYPE_CHEST)},
		listedHelm:  {InventoryType: int32(dbc.INVTYPE_HEAD)},
		robe:        {InventoryType: int32(dbc.INVTYPE_ROBE)},
		helm:        {InventoryType: int32(dbc.INVTYPE_HEAD)},
	}

	_, sets := itemTooltips(instance, []int32{robe, helm}, every, map[int32][]int32{set: {listedHelm, missing, listedChest}})

	if got, want := sets[set].Pieces, []int32{listedHelm, listedChest}; !slices.Equal(got, want) {
		t.Errorf("pieces %v, want %v", got, want)
	}
	if got, want := sets[set].Variants, map[int32]int32{robe: listedChest, helm: listedHelm}; !maps.Equal(got, want) {
		t.Errorf("variants %v, want %v", got, want)
	}
}

func TestSetTooltipRefusesAVariantItCannotCount(t *testing.T) {
	const set, listedRing, ring, cloak = 1, 1, 11, 12
	for name, variant := range map[string]int32{"in a two-item slot": ring, "with no listed piece in its slot": cloak} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic, want one")
				}
			}()
			instance := &dbc.DBC{Items: map[int]dbc.Item{int(variant): {Id: int(variant), ItemSetId: set}}}
			every := map[int32]itemTooltip{
				listedRing: {InventoryType: int32(dbc.INVTYPE_FINGER)},
				ring:       {InventoryType: int32(dbc.INVTYPE_FINGER)},
				cloak:      {InventoryType: int32(dbc.INVTYPE_CLOAK)},
			}
			itemTooltips(instance, []int32{variant}, every, map[int32][]int32{set: {listedRing}})
		})
	}
}
