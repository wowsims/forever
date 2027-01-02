package overrides

import "github.com/wowsims/forever/sim/core/proto"

// Loot of one raid boss. A group fight or the raid's trash, as Multiple NPCs, has no NPC and shows its name.
type BossLoot struct {
	Npc   int32
	Name  string
	Zone  int32
	Items []int32
}

const (
	barrowDeeps = 16871
	hyjalSummit = 16597
	onyxiasLair = 2159
)

// The raid loot QuestieDB and AllTheThings do not give, or give wrongly. An item goes once they give it. A TierTokens
// token stays whatever they give, since only this table hands its drop to the set pieces it buys.
//
// gen_db -gen=db refuses an item AtlasLoot already lists a drop for outside database.DropZonesNotInForever. An encounter
// preset can use the boss's zone before the loot is recorded.
var RaidBossDrops = []BossLoot{
	{
		Npc:  259913,
		Name: "Umbrinoth",
		Zone: barrowDeeps,
		Items: []int32{
			278655, // Felclaw Gauntlets
			278917, // Drape of the Black March
			278948, // Destructive Bindings
			278956, // Doomseer Breastplate
			278972, // Hood of Fractured Halls
			278990, // Left Tusk of Umbrinoth
			280573, // Right Tusk of Umbrinoth
		},
	},
	{
		Npc:  259905,
		Name: "Ravus",
		Zone: barrowDeeps,
		Items: []int32{
			279034, // Corrupted Gloves of the Warden
			279035, // Corrupted Gloves of the Sentinel
			279036, // Corrupted Gloves of the Harbinger
		},
	},
	{
		Npc:  259912,
		Name: "Sonya Darkhallow",
		Zone: barrowDeeps,
		Items: []int32{
			279037, // Corrupted Leggings of the Warden
			279038, // Corrupted Leggings of the Sentinel
			279039, // Corrupted Leggings of the Harbinger
		},
	},
	{
		Npc:  250074,
		Name: "Tracker Stillwind",
		Zone: hyjalSummit,
		Items: []int32{
			279040, // Corrupted Boots of the Warden
			279041, // Corrupted Boots of the Sentinel
			279042, // Corrupted Boots of the Harbinger
		},
	},
	{
		Npc:  250076,
		Name: "Ancient of Decay",
		Zone: hyjalSummit,
		Items: []int32{
			272403, // Valiant's Waistguard. QuestieDB's vendor keeps AllTheThings' drop out.
		},
	},
	{
		Npc:  250077,
		Name: "Kathris",
		Zone: hyjalSummit,
		Items: []int32{
			279028, // Corrupted Pauldrons of the Warden
			279029, // Corrupted Pauldrons of the Sentinel
			279030, // Corrupted Pauldrons of the Harbinger
		},
	},
	{
		Npc:  250079,
		Name: "Valdrus Blackthorne",
		Zone: hyjalSummit,
		Items: []int32{
			279024, // Corrupted Chestguard of the Warden
			279025, // Corrupted Chestguard of the Sentinel
			279026, // Corrupted Chestguard of the Harbinger
		},
	},
	{
		Npc:  10184,
		Name: "Onyxia",
		Zone: onyxiasLair,
		Items: []int32{
			279031, // Corrupted Helm of the Warden
			279032, // Corrupted Helm of the Sentinel
			279033, // Corrupted Helm of the Harbinger
		},
	},
}

// The tier tokens, by the slot of the piece each buys. A vendor trades a token for its slot's piece of each
// TierTokenSets set its AllowableClass covers. No link from a token to its pieces in game files. ItemExtendedCost names
// each token as a cost, but not the item it buys.
var TierTokens = map[int32]proto.ItemType{
	279024: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Warden
	279025: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Sentinel
	279026: proto.ItemType_ItemTypeChest,    // Corrupted Chestguard of the Harbinger
	279028: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Warden
	279029: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Sentinel
	279030: proto.ItemType_ItemTypeShoulder, // Corrupted Pauldrons of the Harbinger
	279031: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Warden
	279032: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Sentinel
	279033: proto.ItemType_ItemTypeHead,     // Corrupted Helm of the Harbinger
	279034: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Warden
	279035: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Sentinel
	279036: proto.ItemType_ItemTypeHands,    // Corrupted Gloves of the Harbinger
	279037: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Warden
	279038: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Sentinel
	279039: proto.ItemType_ItemTypeLegs,     // Corrupted Leggings of the Harbinger
	279040: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Warden
	279041: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Sentinel
	279042: proto.ItemType_ItemTypeFeet,     // Corrupted Boots of the Harbinger
}

// The sets whose listed pieces TierTokens buys. Their crafted pieces share the slots, and the sets do not list them.
var TierTokenSets = []int32{
	2098, // Manaflare Regalia
	2099, // Grimstitch Armor
	2100, // Demonheart Raiment
	2101, // Wildstalker Armor
	2102, // Battlegear of Glory
	2103, // Battleplate of Glory
	2104, // Vestments of Conviction
	2105, // Raiments of Conviction
	2106, // Justice Battlegear
	2107, // Justice Armor
	2108, // Justice Battleplate
	2109, // The Spiritcaller
	2110, // The Spiritcaller's Rage
	2111, // The Spiritcaller's Storm
	2112, // Grovekeeper Raiment
	2113, // Grovekeeper Rage
	2114, // Grovekeeper Eclipse
	2115, // Grovekeeper Ferocity
}
