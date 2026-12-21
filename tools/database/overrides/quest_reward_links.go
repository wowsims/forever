package overrides

// Reward links QuestieDB and AllTheThings lack, as item id to the ids of the quests that reward it. Each quest's name, zone, side and
// classes come from its QuestieDB row as for QuestieDB's own links. UnlistedQuests
// gives the name of a quest QuestieDB has no row for, or a row with no name.
// gen_db -gen=sources refuses an entry whose item QuestieDB has no row for, one whose quest is in neither, and one
// QuestieDB already links. gen_db -gen=db refuses an entry AllTheThings gives an item that has no other source. So an
// entry goes once either holds it.
//
// Left out until checked in game, since only one side's quest is listed while the other side has a quest of the same
// name: 18807 Helm of Latent Power (Horde 7668, and Skyfury Gauntlets lists both sides) and 259890 Deep-Sea Waders
// (Horde 91610, and the Alliance 89228 more likely rewards 259891 Berdun's Trusty Rifle). Also left out: 13811, 13812
// and 19065, whose listed quests (5530, 5532, 7741) are marked not implemented, and 191481, whose listing is an
// achievement (15637), not a quest.
var QuestRewardLinks = map[int32][]int32{
	20133:  {8258, 97169},  // Skyfury Gauntlets
	270100: {614, 8551},    // Freebooter's Armband
	270109: {618, 8554},    // Smotts' Pinky Ring
	270110: {618, 8554},    // First Mate's Armguards
	270119: {7201},         // Dark Iron Signet
	270126: {4132},         // Conqueror's Pendant
	277559: {97271},        // Shen'dralar Relic
	280696: {79442, 96016}, // Elementalist's Guard
	287076: {8282},         // Noggle's Razorblade
}

// Names for quests QuestRewardLinks names that QuestieDB has no row for, or a row with no name, as quest id to name.
// A nameless row still gives the quest's side and zone. gen_db -gen=sources refuses a quest QuestieDB names, so an
// entry goes once QuestieDB holds the name.
var UnlistedQuests = map[int32]string{}
