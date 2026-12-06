# R-0027: A hand-written item effect lives in the folder of the classes that can use it

- Skill: wowsims-consumables-items
- Code: `tools/database/overrides.go`, `ApplyItemSetClasses`; `tools/database/questie.go`, `ApplyQuestClasses`
- Pull request: #316, #539
- Evidence: not needed: a repo process rule

Where a hand-written item effect lives depends on the classes that can use it:

- Put an effect only one class can use in `sim/<class>/item_<kind>.go` (sets, librams, idols, totems, trinkets,
  weapons).
- Put class-agnostic items in `sim/common/forever/items_*.go`.
- If the game files open a set to every class, share it in `sim/common/forever/items_sets.go` with
  `agent.GetCharacter()`. Put the dungeon sets there too.
- Naxxramas tier 3 armor is class-locked through `ItemSetClasses`. Code it in the class folders.
