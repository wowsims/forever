package database

import (
	"testing"

	"github.com/wowsims/forever/tools/database/dbc"
)

func TestLimitQuantityOverrideRaisesItsCategoryOnly(t *testing.T) {
	items := []dbc.Item{{LimitCategory: 708, LimitQuantity: 1}, {LimitCategory: 710, LimitQuantity: 1}, {}}
	if err := applyLimitQuantityOverrides(items); err != nil {
		t.Fatal(err)
	}
	if items[0].LimitQuantity != 2 || items[1].LimitQuantity != 1 || items[2].LimitQuantity != 0 {
		t.Errorf("limit quantities = %d, %d, %d, want 2, 1, 0", items[0].LimitQuantity, items[1].LimitQuantity, items[2].LimitQuantity)
	}
}

func TestLimitQuantityOverrideIsStaleOnceTheGameFilesMeetIt(t *testing.T) {
	if err := applyLimitQuantityOverrides([]dbc.Item{{LimitCategory: 708, LimitQuantity: 2}}); err == nil {
		t.Error("an override the game files' Quantity meets passed")
	}
}
