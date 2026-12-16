package database

import (
	"database/sql"
	"fmt"

	"github.com/wowsims/forever/tools/database/dbc"
)

// The tables the game computes an item's vendor price from.
type itemPriceTables struct {
	quality map[int32]float32    // ImportPriceQuality, by quality + 1.
	base    map[int32][2]float32 // ItemPriceBase, by item level: armor, weapon.
	armor   map[int32][4]float32 // ImportPriceArmor, by inventory type: cloth, leather, mail, plate.
	shield  float32              // ImportPriceShield, row 2.
	weapon  map[int32]float32    // ImportPriceWeapon, by weapon type + 1.
	class   map[int32]float32    // ItemClass.PriceModifier, by class.
}

// The ItemSparse and Item fields an item's vendor price reads.
type itemPriceFields struct {
	quality, itemLevel, inventoryType int32
	class, subclass                   int32
	sellPrice, vendorStack            int32
	variance, random                  float32
	flags1                            int64
}

// Fails when a table is missing or empty, so a database without them cannot write the raw prices back.
func loadItemPriceTables(db *sql.DB) (*itemPriceTables, error) {
	t := &itemPriceTables{
		quality: map[int32]float32{},
		base:    map[int32][2]float32{},
		armor:   map[int32][4]float32{},
		weapon:  map[int32]float32{},
		class:   map[int32]float32{},
	}
	shields := map[int32]float32{}
	reads := []struct {
		table, query string
		scan         func(*sql.Rows) error
	}{
		{"ImportPriceQuality", `SELECT ID, Data FROM ImportPriceQuality`, func(rows *sql.Rows) error {
			var id int32
			var v float32
			err := rows.Scan(&id, &v)
			t.quality[id] = v
			return err
		}},
		{"ItemPriceBase", `SELECT ItemLevel, Armor, Weapon FROM ItemPriceBase`, func(rows *sql.Rows) error {
			var level int32
			var v [2]float32
			err := rows.Scan(&level, &v[0], &v[1])
			t.base[level] = v
			return err
		}},
		{"ImportPriceArmor", `SELECT ID, ClothModifier, LeatherModifier, ChainModifier, PlateModifier FROM ImportPriceArmor`, func(rows *sql.Rows) error {
			var id int32
			var v [4]float32
			err := rows.Scan(&id, &v[0], &v[1], &v[2], &v[3])
			t.armor[id] = v
			return err
		}},
		{"ImportPriceShield", `SELECT ID, Data FROM ImportPriceShield`, func(rows *sql.Rows) error {
			var id int32
			var v float32
			err := rows.Scan(&id, &v)
			shields[id] = v
			return err
		}},
		{"ImportPriceWeapon", `SELECT ID, Data FROM ImportPriceWeapon`, func(rows *sql.Rows) error {
			var id int32
			var v float32
			err := rows.Scan(&id, &v)
			t.weapon[id] = v
			return err
		}},
		{"ItemClass", `SELECT ClassID, PriceModifier FROM ItemClass`, func(rows *sql.Rows) error {
			var id int32
			var v float32
			err := rows.Scan(&id, &v)
			t.class[id] = v
			return err
		}},
	}
	for _, read := range reads {
		n, err := LoadRows(db, read.query, func(rows *sql.Rows) (struct{}, error) { return struct{}{}, read.scan(rows) })
		if err != nil {
			return nil, fmt.Errorf("loading %s for the vendor prices: %w", read.table, err)
		}
		if len(n) == 0 {
			return nil, fmt.Errorf("loading %s for the vendor prices: the table is empty", read.table)
		}
	}
	shield, ok := shields[2]
	if !ok {
		return nil, fmt.Errorf("loading ImportPriceShield for the vendor prices: row 2 is missing")
	}
	t.shield = shield
	return t, nil
}

// Stops a run before it writes anything when the database predates the price tables, which only a fresh `make db`
// extracts.
func RequireItemPriceTables(helper *DBHelper) error {
	if _, err := loadItemPriceTables(helper.db); err != nil {
		return fmt.Errorf("%w: run `make db` to extract the price tables", err)
	}
	return nil
}

// The weapon type each weapon slot reads ImportPriceWeapon with.
var priceWeaponTypes = map[int32]int32{
	dbc.INVTYPE_WEAPONMAINHAND: 0,
	dbc.INVTYPE_WEAPONOFFHAND:  1,
	dbc.INVTYPE_WEAPON:         2,
	dbc.INVTYPE_2HWEAPON:       3,
	dbc.INVTYPE_RANGED:         4,
	dbc.INVTYPE_RANGEDRIGHT:    4,
	dbc.INVTYPE_RELIC:          4,
}

// The price an item sells to a vendor for, as the game computes it (EV-0309). An item with OVERRIDE_GOLD_COST or a
// slot outside the armor, shield and weapon slots (a shirt, a tabard, a bag, ammo, a thrown weapon or no slot) sells
// for its SellPrice. The
// buy price is the item level's base price times the slot's, the quality's and the item's own two factors. The sell
// price is the buy price times the item class's PriceModifier, split over the stack a vendor sells. Each step
// multiplies in single precision and truncates, as the game does.
func (t *itemPriceTables) sellPrice(item itemPriceFields) int32 {
	if dbc.ItemStaticFlags1(uint32(item.flags1)).Has(dbc.OVERRIDE_GOLD_COST) {
		return item.sellPrice
	}
	qualityFactor, okQuality := t.quality[item.quality+1]
	base, okBase := t.base[item.itemLevel]
	if !okQuality || !okBase {
		return 0
	}
	inventoryType := item.inventoryType
	baseFactor := base[0]
	switch inventoryType {
	case dbc.INVTYPE_WEAPON, dbc.INVTYPE_2HWEAPON, dbc.INVTYPE_WEAPONMAINHAND, dbc.INVTYPE_WEAPONOFFHAND,
		dbc.INVTYPE_RANGED, dbc.INVTYPE_THROWN, dbc.INVTYPE_RANGEDRIGHT:
		baseFactor = base[1]
	case dbc.INVTYPE_ROBE:
		inventoryType = dbc.INVTYPE_CHEST
	}

	var typeFactor float32
	switch inventoryType {
	case dbc.INVTYPE_HEAD, dbc.INVTYPE_NECK, dbc.INVTYPE_SHOULDERS, dbc.INVTYPE_CHEST, dbc.INVTYPE_WAIST, dbc.INVTYPE_LEGS,
		dbc.INVTYPE_FEET, dbc.INVTYPE_WRISTS, dbc.INVTYPE_HANDS, dbc.INVTYPE_FINGER, dbc.INVTYPE_TRINKET, dbc.INVTYPE_CLOAK,
		dbc.INVTYPE_HOLDABLE:
		armor, ok := t.armor[inventoryType]
		if !ok {
			return 0
		}
		switch item.subclass {
		case dbc.ITEM_SUBCLASS_ARMOR_MISC, dbc.ITEM_SUBCLASS_ARMOR_CLOTH:
			typeFactor = armor[0]
		case dbc.ITEM_SUBCLASS_ARMOR_LEATHER:
			typeFactor = armor[1]
		case dbc.ITEM_SUBCLASS_ARMOR_MAIL:
			typeFactor = armor[2]
		case dbc.ITEM_SUBCLASS_ARMOR_PLATE:
			typeFactor = armor[3]
		default:
			typeFactor = 1
		}
	case dbc.INVTYPE_SHIELD:
		typeFactor = t.shield
	default:
		weaponType, ok := priceWeaponTypes[inventoryType]
		if !ok {
			return item.sellPrice
		}
		if typeFactor, ok = t.weapon[weaponType+1]; !ok {
			return 0
		}
	}

	buyPrice := uint32(item.variance * typeFactor * baseFactor * qualityFactor * item.random)
	classFactor, ok := t.class[item.class]
	if !ok {
		return 0
	}
	return int32(float32(buyPrice) * classFactor / float32(max(item.vendorStack, 1)))
}
