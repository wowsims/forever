package overrides

import "slices"

// The NPCs that teach each enchanting spell, by the id of the spell that puts the enchant on, whether or not a recipe
// teaches it too. A spell a character knows on learning Enchanting takes the trainers of the profession's first rank,
// listed by that rank's id. The game files hold no trainers. gen_db -gen=sources reads each NPC's name, zone and side
// from its QuestieDB row and stops on an NPC with none. -gen=db stops on a spell that neither puts on an enchant nor
// teaches one that does, and on trainers questie_db.json does not hold yet.
var EnchantTrainers = map[int32][]int32{
	7411:  journeymanTrainers, // Enchanting, whose first rank teaches Bracer - Inferior Stamina and Bracer - Minor Deflect
	7420:  journeymanTrainers, // Enchant Chest - Inferior Stamina
	7426:  journeymanTrainers, // Enchant Chest - Minor Absorption
	7454:  journeymanTrainers, // Enchant Cloak - Minor Resistance
	7457:  journeymanTrainers, // Enchant Bracer - Minor Stamina
	7748:  journeymanTrainers, // Enchant Chest - Lesser Stamina
	7771:  journeymanTrainers, // Enchant Cloak - Minor Protection
	7745:  expertTrainers,     // Enchant 2H Weapon - Minor Impact
	7779:  expertTrainers,     // Enchant Bracer - Minor Agility
	7788:  expertTrainers,     // Enchant Weapon - Minor Striking
	7857:  expertTrainers,     // Enchant Chest - Stamina
	7861:  expertTrainers,     // Enchant Cloak - Lesser Fire Resistance
	7863:  expertTrainers,     // Enchant Boots - Minor Stamina
	13378: expertTrainers,     // Enchant Shield - Minor Stamina
	13421: expertTrainers,     // Enchant Cloak - Lesser Protection
	13485: expertTrainers,     // Enchant Shield - Lesser Spirit
	13501: expertTrainers,     // Enchant Bracer - Lesser Stamina
	13503: expertTrainers,     // Enchant Weapon - Lesser Striking
	13529: expertTrainers,     // Enchant 2H Weapon - Lesser Impact
	13538: expertTrainers,     // Enchant Chest - Lesser Absorption
	13607: expertTrainers,     // Enchant Chest - Intellect
	13622: expertTrainers,     // Enchant Bracer - Lesser Intellect
	13626: expertTrainers,     // Enchant Chest - Minor Stats
	13631: artisanTrainers,    // Enchant Shield - Lesser Stamina
	13635: artisanTrainers,    // Enchant Cloak - Defense
	13637: artisanTrainers,    // Enchant Boots - Lesser Agility
	13640: artisanTrainers,    // Enchant Chest - Greater Stamina
	13642: artisanTrainers,    // Enchant Bracer - Spirit
	13644: artisanTrainers,    // Enchant Boots - Lesser Stamina
	13648: artisanTrainers,    // Enchant Bracer - Stamina
	13657: artisanTrainers,    // Enchant Cloak - Fire Resistance
	13659: artisanTrainers,    // Enchant Shield - Spirit
	13661: artisanTrainers,    // Enchant Bracer - Strength
	13663: artisanTrainers,    // Enchant Chest - Greater Intellect
	13693: artisanTrainers,    // Enchant Weapon - Striking
	13695: artisanTrainers,    // Enchant 2H Weapon - Impact
	13700: artisanTrainers,    // Enchant Chest - Lesser Stats
	13746: artisanTrainers,    // Enchant Cloak - Greater Defense
	13794: artisanTrainers,    // Enchant Cloak - Resistance
	13815: artisanTrainers,    // Enchant Gloves - Agility
	13822: artisanTrainers,    // Enchant Bracer - Intellect
	13836: artisanTrainers,    // Enchant Boots - Stamina
	13858: artisanTrainers,    // Enchant Chest - Superior Stamina
	13887: artisanTrainers,    // Enchant Gloves - Strength
	13890: artisanTrainers,    // Enchant Boots - Minor Speed
	13905: masterTrainers,     // Enchant Shield - Greater Spirit
	13917: masterTrainers,     // Enchant Chest - Superior Intellect
	13935: masterTrainers,     // Enchant Boots - Agility
	13937: masterTrainers,     // Enchant 2H Weapon - Greater Impact
	13939: masterTrainers,     // Enchant Bracer - Greater Strength
	13941: masterTrainers,     // Enchant Chest - Stats
	13943: masterTrainers,     // Enchant Weapon - Greater Striking
	13948: masterTrainers,     // Enchant Gloves - Minor Haste
}

// The master enchanter.
var masterTrainers = []int32{
	11073, // Annora
}

// The artisan tier: the master enchanter, the artisan enchanters, Melanie Sable and Vanessa Sellers.
var artisanTrainers = slices.Concat(masterTrainers, []int32{
	11074,  // Hgarth
	11072,  // Kitta Firewind
	259287, // Melanie Sable
	251978, // Vanessa Sellers
})

// The expert tier: the artisan tier and the expert enchanters.
var expertTrainers = slices.Concat(artisanTrainers, []int32{
	5157, // Gimble Thistlefuzz
	3345, // Godan
	4616, // Lavinia Crowe
	1317, // Lucan Cordell
	4213, // Taladan
	3011, // Teg Dawnstrider
	7949, // Xylinnia Starshine
})

// The journeyman tier: the expert tier, the journeyman enchanters, Eaysaa Brightgust and Nasalanna Windsinger.
var journeymanTrainers = slices.Concat(expertTrainers, []int32{
	3606,   // Alanna Raveneye
	11068,  // Betty Quin
	257004, // Eaysaa Brightgust
	11066,  // Jhag
	11070,  // Lalina Summermoon
	11067,  // Malcomb Wynn
	11071,  // Mot Dawnstrider
	257020, // Nasalanna Windsinger
	266881, // Pa'zula
	11065,  // Thonys Pillarstone
	5695,   // Vance Undergloom
})
