package overrides

// Vendors QuestieDB lacks, as item id to the ids of the NPCs that sell it. Each NPC's name, zone and side come from its
// QuestieDB row as for QuestieDB's own vendors. gen_db -gen=sources refuses an entry whose item or NPC QuestieDB has no
// row for, and one QuestieDB already lists, so an entry goes once QuestieDB holds it.
var VendorLinks = map[int32][]int32{
	274424: {256629}, // Formula: Enchant Gloves - Lotus Claw: Dala Fairmaw
}
