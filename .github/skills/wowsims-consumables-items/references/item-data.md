# Item and enchant data traps

What the game files' item, enchant, suffix and set rows say, and where they mislead.

- **An enchant effect id can carry several rows of different type** (1897 is both 2H Lesser Impact and Superior
  Striking). `core.GetEnchantByEffectID` answers the first. So for a fit or slot rule, use `core.FittingEnchantRow` or
  `core.GetEnchantRowsByEffectID` (`sim/core/database.go`). The request database ships one row per slot rule (type,
  enchant type and extra types), since rows can share their spell and have no item (2564).
- **An enchant's `item_id` is the item that puts it on, and is 0 for an enchant a spell puts on.** It is the lowest
  item that applies the spell, such as an armor kit, a scope or an Arcanum. A recipe never names its enchant. Its
  enchant has `item_id` 0, `recipe_item_ids` lists the recipes, and the UI shows the first of its `apply_spell_ids`.
  If a shipped recipe teaches the spell, no item names the enchant. So a scroll with no `ItemSparse` row cannot stand
  in for the recipe (273603 beside 274398). The level 1 "Enchant …" scrolls never count. The game files ship one for
  nearly every enchanting spell (`NO_REAGENT_COST` in `Flags_0`), and no player can get one. A Season of Discovery item
  counts only when no scroll carries the spell.
- **An enchant takes the sources of its own item and its recipes, then its trainers.** Items and recipes no vendor sells
  take QuestieDB's NPC drops. `wowsims-db-pipeline` `## Regenerating` has the rules and the trainer table. A source list
  can run past a hundred vendors, and no sim code reads it.
- **An enchant's name can point at a dead slot.** Read the description of the `E_ENCHANT_ITEM` spell that grants it
  instead. Treat the grant effect's base points as a display magnitude, never a proc chance. Count defense as 1
  rating per skill point. The table is `SpellItemEnchantment` in `tools/database/wowsims.db`.
- **An Item row with no ItemSparse row is an item the game build does not ship**, so it needs no sim work. A later
  build can add the row: Ironfoe and Felstriker ship as of game build 1.60.1.70888. Resolve names through
  `ItemSparse.Display_lang` and ignore `Monster -` rows.
- **Random enchantments are bonus lists**: `ItemXBonusTree` to `ItemBonusTreeNode` context 0 to `ItemBonus` types 2,
  5 and 23 (`tools/database/tables.go`). They are keyed by bonus list id, since one name can carry different
  allocations. Each stat is rounded to nearest from allocation × points / 10000 (`sim/core/database.go`,
  `ui/sim/proto/equipped_item.ts`).
- **An `S03 - …` ItemSetSpell row still ships when it sits in Forever's own threshold layout of the set.** Compare
  the layout with the set's Season of Discovery copy in the game files, not the name.
- **A creature group a tooltip names needs a `CreatureFamily`.** The families are the sim's own groups
  (`proto/common.proto`). The game files' CreatureFamily table holds pet families. The gear chips and filters read
  `UIItem.creature_families`. `ItemEffectTypes` (`tools/database/dbc/item_effect_types.go`) fills it from the
  tooltip through `tooltipTargetNames` after a lead in `tooltipTargetLead`. A name neither knows gives no chip, and
  `overrides.VersusBonuses` cannot name it. Add these:
    - the enum value at the next free number, and the name
    - the family in `ui/features/encounter/components/TargetsPicker/utils/configs.ts`
    - its mob type in `creatureFamilyMobTypes` (`sim/core/versus.go`), which `gen_db -gen=go-to-ts` copies for the UI
    - its label in `ui/i18n/entity_mapping.ts` and the locale

    A group with no value counts its nearest family, and its override says so (Golems and Titan-forged count as
    Earth Elementals). After `make db`, the item's `mobTypes`, `creatureFamilies` and `areaTypes` in
    `assets/database/db.json` name what its tooltip names.

- **An ItemSet row's `RequiredSkill` gates the set's bonuses.** These rows state it:
    - Blood Tiger Harness 442 and Primal Batskin 441 state Leatherworking (165) at 300.
    - Bloodvine Garb 421 states Tailoring.
    - The Darksoul 444 states Blacksmithing.

    `gen_db` reads the column with the set's spells and registers such a set through
    `shared.NewParsedProfessionItemSet`, which sets `RequiredProfession`. A hand-written `core.ItemSet` for one of
    them sets it too.
