# Item and enchant data traps

What the game files' item, enchant, suffix and set rows say, and where they mislead.

- **An enchant effect id can carry several rows of different type** (1897 is both 2H Lesser Impact and Superior
  Striking). `core.GetEnchantByEffectID` answers the first, so a fit or slot rule uses `core.FittingEnchantRow` or
  `core.GetEnchantRowsByEffectID` (`sim/core/database.go`), and the request database ships every row.
- **An enchant's `item_id` is not always its recipe.** It is the lowest item carrying the spell: a recipe (16252) or a
  level 1 scroll that casts it (273623, whose recipe is 274398). `dbc.Enchant.RecipeItemIds` names the recipes.
- **An enchant takes the sources of its own item and its recipes,** and items and recipes no vendor sells take
  QuestieDB's NPC drops; `wowsims-db-pipeline` `## Regenerating` has the rules. A source list can run past a hundred
  vendors, and no sim code reads it.
- **An enchant's name can point at a dead slot.** Read the description of the `E_ENCHANT_ITEM` spell that grants it
  instead, treat the grant effect's base points as a display magnitude, never a proc chance, and count defense as 1
  rating per skill point. The table is `SpellItemEnchantment` in `tools/database/wowsims.db`.
- **An Item row with no ItemSparse row is an item the game build does not ship**, so it needs no sim work. A later
  build can add the row: Ironfoe and Felstriker ship as of game build 1.60.1.70888. Resolve names through
  `ItemSparse.Display_lang` and ignore `Monster -` rows.
- **Random enchantments are bonus lists**: `ItemXBonusTree` to `ItemBonusTreeNode` context 0 to `ItemBonus` types 2,
  5 and 23 (`tools/database/tables.go`). They are keyed by bonus list id, since one name can carry different
  allocations, and each stat is rounded to nearest from allocation × points / 10000 (`sim/core/database.go`,
  `ui/sim/proto/equipped_item.ts`).
- **An `S03 - …` ItemSetSpell row still ships when it sits in Forever's own threshold layout of the set.** Compare
  the layout with the set's Season of Discovery copy in the game files, not the name.
- **A creature group a tooltip names needs a `CreatureFamily`.** The families are the sim's own groups
  (`proto/common.proto`); the game files' CreatureFamily table holds pet families. The gear chips and filters read
  `UIItem.creature_families`, which `ItemEffectTypes` (`tools/database/dbc/item_effect_types.go`) fills from the tooltip
  through `tooltipTargetNames` after a lead in `tooltipTargetLead`. A name neither knows gives no chip, and
  `overrides.VersusBonuses` cannot name it: add the enum value at the next free number, the name, the family in
  `ui/features/encounter-planner/components/PlannerAddStats/utils/configs.ts`, its mob type in `creatureFamilyMobTypes`
  (`sim/core/versus.go`), which `gen_db -gen=go-to-ts` copies for the UI, and its label in
  `ui/i18n/entity_mapping.ts` and the locale. A group with no value counts its nearest family and its override says so (Golems and Titan-forged count as
  Earth Elementals). After `make db`, the item's `mobTypes`, `creatureFamilies` and `areaTypes` in
  `assets/database/db.json` name what its tooltip names.
- **An ItemSet row's `RequiredSkill` gates the set's bonuses.** Blood Tiger Harness 442 and Primal Batskin 441 state
  Leatherworking (165) at 300, Bloodvine Garb 421 states Tailoring and The Darksoul 444 Blacksmithing. `gen_db` reads
  the column with the set's spells and registers such a set through `shared.NewParsedProfessionItemSet`, which sets
  `RequiredProfession`; a hand-written `core.ItemSet` for one of them sets it too.
