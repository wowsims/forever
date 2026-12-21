package overrides

// Vendors QuestieDB and AllTheThings lack, as item id to the ids of the NPCs that sell it. Each NPC's name, zone and side come from its
// QuestieDB row as for QuestieDB's own vendors. gen_db -gen=sources refuses an entry whose item or NPC QuestieDB has no
// row for, and one QuestieDB already lists. gen_db -gen=db refuses an entry AllTheThings gives an item that has no
// other source. So an entry goes once either holds it.
var VendorLinks = map[int32][]int32{}
