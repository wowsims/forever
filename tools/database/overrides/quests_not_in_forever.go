package overrides

// Season of Discovery quests AllTheThings lists in its Forever files, each with the item it rewards. None is observed in
// Forever, so gen_db -gen=sources leaves them out.
var QuestsNotInForever = map[int32]string{
	81924: "Wisdom of the Guardians", // Seed of Renewal.
	82084: "A Lesson in Literacy",    // Personal Spellbook.
	82135: "The Price of Hope",       // Whisper.
	84124: "Legacy of Valor",         // Old Guard Retaliator.
	84332: "A Thane's Gratitude",     // Hammer of the Fallen Thane.
}
