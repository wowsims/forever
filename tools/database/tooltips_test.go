package database

import (
	"maps"
	"slices"
	"testing"

	assetsdb "github.com/wowsims/forever/assets/database"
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
