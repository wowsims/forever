package database

import (
	"testing"

	"github.com/wowsims/forever/tools/database/dbc"
	"github.com/wowsims/forever/tools/database/overrides"
)

func withLimitQuantities(t *testing.T, table map[int]int) {
	shipped := overrides.LimitCategoryQuantities
	t.Cleanup(func() { overrides.LimitCategoryQuantities = shipped })
	overrides.LimitCategoryQuantities = table
}

func TestLimitQuantityOverrideRaisesItsCategoryOnly(t *testing.T) {
	withLimitQuantities(t, map[int]int{7: 3})
	items := []dbc.Item{{LimitCategory: 7, LimitQuantity: 1}, {LimitCategory: 8, LimitQuantity: 1}, {}}
	if err := applyLimitQuantityOverrides(items); err != nil {
		t.Fatal(err)
	}
	if items[0].LimitQuantity != 3 || items[1].LimitQuantity != 1 || items[2].LimitQuantity != 0 {
		t.Errorf("limit quantities = %d, %d, %d, want 3, 1, 0", items[0].LimitQuantity, items[1].LimitQuantity, items[2].LimitQuantity)
	}
}

func TestLimitQuantityOverrideIsStaleOnceTheGameFilesMeetIt(t *testing.T) {
	withLimitQuantities(t, map[int]int{7: 3})
	if err := applyLimitQuantityOverrides([]dbc.Item{{LimitCategory: 7, LimitQuantity: 3}}); err == nil {
		t.Error("an override the game files' Quantity meets passed")
	}
}

func TestLimitQuantityOverrideIsStaleWhenNoItemCarriesItsCategory(t *testing.T) {
	withLimitQuantities(t, map[int]int{7: 3})
	if err := applyLimitQuantityOverrides([]dbc.Item{{LimitCategory: 8, LimitQuantity: 1}}); err == nil {
		t.Error("an override no item carries passed")
	}
}
