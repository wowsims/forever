package database

import (
	"testing"

	"github.com/wowsims/forever/tools/database/dbc"
)

func TestItemSellPrice(t *testing.T) {
	tables := &itemPriceTables{
		quality: map[int32]float32{4: 1.5},
		base:    map[int32][2]float32{60: {1000, 3000}},
		armor: map[int32][4]float32{
			dbc.INVTYPE_CHEST:  {0.5, 0.6, 0.7, 0.8},
			dbc.INVTYPE_WRISTS: {0.25, 0.3, 0.35, 0.4},
		},
		shield: 1.5,
		weapon: map[int32]float32{1: 1, 3: 0.5},
		class:  map[int32]float32{dbc.ITEM_CLASS_WEAPON: 0.2, dbc.ITEM_CLASS_ARMOR: 0.2},
	}
	rare := func(inventoryType, class, subclass int32) itemPriceFields {
		return itemPriceFields{quality: 3, itemLevel: 60, inventoryType: inventoryType, class: class, subclass: subclass,
			sellPrice: 7, variance: 1, random: 1}
	}
	armor := func(inventoryType, subclass int32) itemPriceFields {
		return rare(inventoryType, dbc.ITEM_CLASS_ARMOR, subclass)
	}
	weapon := func(inventoryType int32) itemPriceFields { return rare(inventoryType, dbc.ITEM_CLASS_WEAPON, 0) }
	withFields := func(item itemPriceFields, edit func(*itemPriceFields)) itemPriceFields {
		edit(&item)
		return item
	}

	for _, test := range []struct {
		name string
		item itemPriceFields
		want int32
	}{
		{"cloth wrists read the armor base and the slot's cloth factor", armor(dbc.INVTYPE_WRISTS, dbc.ITEM_SUBCLASS_ARMOR_CLOTH), 75},
		{"a robe reads the chest's factors", armor(dbc.INVTYPE_ROBE, dbc.ITEM_SUBCLASS_ARMOR_LEATHER), 180},
		{"a main hand weapon reads the weapon base and weapon type 0", weapon(dbc.INVTYPE_WEAPONMAINHAND), 900},
		{"a one-hand weapon reads weapon type 2", weapon(dbc.INVTYPE_WEAPON), 450},
		{"a shield reads the shield factor", armor(dbc.INVTYPE_SHIELD, dbc.ITEM_SUBCLASS_ARMOR_SHIELD), 450},
		{"the item's own factors and its vendor stack apply, truncated at each step",
			withFields(armor(dbc.INVTYPE_WRISTS, dbc.ITEM_SUBCLASS_ARMOR_CLOTH), func(i *itemPriceFields) { i.random, i.vendorStack = 0.999, 4 }), 18},
		{"OVERRIDE_GOLD_COST keeps the item's own sell price",
			withFields(weapon(dbc.INVTYPE_WEAPONMAINHAND), func(i *itemPriceFields) { i.flags1 = int64(dbc.OVERRIDE_GOLD_COST) }), 7},
		{"a slot the tables do not cover keeps the item's own sell price", rare(dbc.INVTYPE_BAG, 1, 0), 7},
	} {
		if got := tables.sellPrice(test.item); got != test.want {
			t.Errorf("%s: %d, want %d", test.name, got, test.want)
		}
	}
}
