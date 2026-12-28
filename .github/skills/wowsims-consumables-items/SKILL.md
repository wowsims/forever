---
name: wowsims-consumables-items
description: 'Use when WoWSims Forever work touches the item, enchant or consumable database or the effects registered for it: a db.json or db.bin entry; a potion, flask, elixir, food, scroll, imbue or explosive (routing, what ships, potion classes, exclusive groups, mob type and zone stats); a hand-written item, set, trinket or enchant effect and the folder it goes in; random suffixes, caster weapon stats or swap-set imbues. Use it too when an item works in tests but not on the dev server or in the browser, core.GetItemByID answers nil, the sim panics with "Cannot add multiple effects for one item", a regeneration ships consumables nobody chose, a potion sits in the wrong picker, or an enchant id answers the wrong row. Running gen_db, overrides and a database behind master are wowsims-db-pipeline; item procs are wowsims-procs; reading a row is wowsims-spell-store; a buff from a row is wowsims-abilities-auras; tests are wowsims-testing; the bulk sim request is wowsims-bulk-sim; the spell skills map is wowsims-spells.'
---

# wowsims-consumables-items

An item, enchant or consumable reaches the sim in two halves: an entry in the database `gen_db` writes, and an
effect registered for its id. The generator writes both wherever a builder in `sim/common/shared` can run the rows. A
hand-written effect covers the rest. The rule this skill exists for: what the sim reads must be in the database it
loads, and outside a `with_db` build that is only what the request carries. Rulings are in `references/rulings.md`.
Text here follows `wowsims-conventions`. `docs/consumables.md` holds the consumable pipeline in detail.

## Where things live

| Path                                                  | What it is                                                                                                                   |
| ----------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `assets/database/db.json`, `assets/database/db.bin`   | one `proto.UIDatabase` written twice by `gen_db`; nothing derives one from the other                                         |
| `assets/database/leftover_db.json`, `leftover_db.bin` | the items and enchants the simmable filters leave out                                                                        |
| `assets/database/loader.go`                           | embeds `db.bin` and `leftover_db.bin`; only a `with_db` build loads them into the sim's tables (`sim/core/database_load.go`) |
| `ui/sim/proto/database.ts`                            | the UI fetches `db.json` (`READ_JSON`) and the leftovers when a gear set needs them                                          |
| `tools/database/gen_db/main.go`                       | `gen_db`, and the order of the steps below                                                                                   |
| `tools/database/gen_consumables.go`                   | consumable routing and what ships; groups, unparsed stats and potion classes sit beside it                                   |
| `tools/database/gen_effects.go`                       | item, enchant and set effect generation and the missing-effects list                                                         |
| `tools/database/overrides.go`                         | item, enchant and consumable overrides, allow and deny lists, `ItemSetClasses`                                               |
| `sim/core/consumes.go`, `sim/core/item_effects.go`    | the consumable registry and the item and enchant registries                                                                  |
| `sim/common/forever/`                                 | generated registrations (`*_auto_gen.go`) and hand-written shared effects (`items_*.go`, `enchants.go`, `consumables_*.go`)  |
| `sim/<class>/item_<kind>.go`                          | hand-written effects only one class can use                                                                                  |
| `ui/sim/constants/missing_effects_auto_gen.ts`        | items, enchants and set bonuses no code registers an effect for                                                              |
| `ui/features/settings/model/consumables_auto_gen.ts`  | one named export per shipped consumable, which presets name consumables through                                              |

| You are…                                                                               | Open                                                                                                                                                  |
| -------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| adding, removing or correcting a consumable, or one that ships unasked                 | `docs/consumables.md` §How a consumable gets into db.json, §Adding a consumable the rows do not support, §Removing a consumable, §Correcting a number |
| deciding which consumables stack                                                       | `docs/consumables.md` §Exclusive groups                                                                                                               |
| a consumable in the wrong picker or the wrong order                                    | `docs/consumables.md` §What the settings offer, then "Conditions are data" below                                                                      |
| writing a consumable's effect by hand                                                  | `docs/consumables.md` §Writing an effect by hand: the Natural flasks                                                                                  |
| registering an item, enchant or set proc                                               | `docs/spell_data/procs.md` §Item and enchant procs, then `wowsims-procs`                                                                              |
| running `gen_db`, adding an override, or working from a database behind master         | `wowsims-db-pipeline` `## Regenerating`, `## Overrides`, `## A database behind master`                                                                |
| deciding elixir, scroll or holiday stacking, an item's folder, a caster weapon's stats | `references/rulings.md`                                                                                                                               |
| reading an item, enchant, suffix or set row from the game files                        | `references/item-data.md`                                                                                                                             |
| testing an item or consumable effect                                                   | `wowsims-testing` `## What a test asserts`                                                                                                            |

## The pipeline

`gen_db -gen=db` writes the database and the registrations in one pass, after the numbered `.sql` overrides. Running
it is `wowsims-db-pipeline` `## Regenerating`. For items, enchants and consumables the steps run in this order:

1. items and enchants from the game files
2. every consumable routed and shipped (`RouteConsumable`, `ShipsConsumable`), then `ConsumableOverrides` merged
3. `AddUnparsedStats`, then `AddPotionClasses`, which reads the lists the first one adds
4. `ItemOverrides`, `ApplyItemSetClasses`, `ApplyQuestClasses`, then `EnchantOverrides`. `ApplyItemSetClasses`
   replaces the allowlist of every item in a listed set. `ApplyQuestClasses` gives a bind-on-pickup class quest reward
   its quests' classes.
5. the global filters (`KeepEnchant`, `KeepConsumable`), the consumable icons, then the leftovers split off
6. the generators: item effects, enchant effects, consumable registrations, the consumables TS file, the set
   bonuses, the missing-effects file, the random property points.

`db.json` and `db.bin` are written at the very end, so a run that stops partway leaves the old database beside new
registrations.

- **A new parse row ships consumables.** `Effect.ParsedAura()` turns true for every misc value of a newly parsed
  aura. Routing reads that as supported, so the next regeneration can add imbues and stat auras nobody chose.
  A set bonus goes live the same way. Diff the generated consumables and `item_sets_auto_gen.go`, and check each new
  one against the game files.

## Conditions are data

What an on-use grants only against some creature types, or only in some zones, is a list on the consumable:
`mob_type_stats` and `zone_stats` in `proto/db.proto`. How each is filled and read is `docs/consumables.md` §Stats
db.json lists outside the parse and §What the settings offer, which holds the EP order.

- **A conditional stat never goes into the consumable's own `unit_stats`.** The sim reads the rows, never the lists, so a list that is wrong
  moves the settings and no sim number.
- **A terrain area type is an area group `areaTypeByGroup` maps** (`sim/core/spelldata/area.go`, each entry citing a
  tooltip). Day, night, water and the seasons have no group: only overrides, tooltips and hand-written code name them. A
  spell whose `RequiredAreas` group it lacks counts as a single zone: the item aura builders refuse it and the gear
  names no area. "Doubled in X areas" or "doubled at Night" with no companion row is an `overrides.AreaBonuses` row
  (`docs/spell_data/overrides.md`). An item the sim models by hand also takes the areas its spells' tooltips name after
  "in", and the four seasons where one says "with the Season" (`tooltipAreas`). A set piece takes the areas of its set
  bonuses' `AreaBonuses` rows and those the tooltips of its hand-written bonuses name. So a hand-written area effect
  needs no list for its chip, and an effect the sim does not model gets none.

## Hand-written effects

A consumable's hand-written effect, and when it replaces the generated one, is `docs/consumables.md` §How the effect
is registered. Items and enchants work differently:

- **An item or enchant takes one effect.** `core.NewItemEffect` and `core.NewEnchantEffect` panic on a second
  registration for one id. The generator skips an id that already has a hand-written effect (`implementedByHand` and
  `core.HasEnchantEffect` in `tools/database/gen_effects.go`). That works because hand-written effects register in
  `init()` and the generated ones from `common.RegisterAllEffects`. A new hand-written effect therefore lands with the
  regenerated `sim/common/forever/` files in one change. Until the generator runs, the sim panics on the duplicate.
  The first `gen_db` run still panics, since its binary was compiled from the old generated file. `sim.RegisterAll`
  runs after `GenerateItemEffects` rewrites the files and before `db.json` is written. A second run completes.
- **A set takes one registration, written by hand or generated.** `GenerateSetBonuses` writes
  `sim/common/forever/item_sets_auto_gen.go` for every set with items in the database that no hand-written set
  covers. A bonus whose rows all pass `shared.SetBonusUnsupported` registers through `shared.NewParsedItemSet`. For a
  set its ItemSet row gates on a profession, it registers through `shared.NewParsedProfessionItemSet`. The other
  bonuses stay in the file as TODO comments naming what keeps them out. A row the parse states whole passes. A proc
  trigger passes too when its listener and rate are ones an item's proc would take. Its spell must also deal damage at
  once, fill the wearer's bar or put auras on the wearer alone. `shared.ParsedSetBonus` builds that proc on the set
  bonus aura. A proc row of a class family whose effect names none of the family's spells stays out. That is because the
  spells its tooltip names are not in the row. The generated sets register from `common.RegisterAllEffects`,
  after the hand-written ones. So the generator reads `core.ItemSets()` as the hand-written list, and both
  constructors skip an id a hand-written set already holds. A set written by hand leaves the generated file on the
  next run, so it carries every bonus of the set, the generated ones included.
- **A set bonus the sim will never model still registers.** If its spell parses whole, register it with
  `shared.ParsedSetBonus`, even when its class flags reach only spells the sim does not cast. If the parse cannot state
  it and the sim does not model its effect, register `shared.InertSetBonus`. Its aura has no effect, and the bonus
  leaves the gear tab's missing list. A bonus the sim could model stays unregistered, so the gear tab keeps listing it.
- **A set's `Slots` come from the lists in `sim/common/shared/item_sets.go`** where one fits: `EightPieceSlots`,
  `SixPieceSlots`, `FivePieceSlots`, `CloakRingWeaponSlots` and `TierThreeSlots`.
- **The gear tab's set bonus notices are kept by hand.** `PARTLY_IMPLEMENTED_SET_BONUSES` and `UNTESTED_SET_BONUSES`
  in `ui/features/gear/item_notices.tsx` key a notice by set id and piece count. Its English text sits under
  `gear_tab.item_notices` in `assets/locales/en/translation.json`, and its key in `schemas/translation.schema.json`.
  Nothing checks a notice against the sim. If a change completes a bonus, or settles the in-game question a notice
  names, remove the notice from all three files.
- **An item that summons a creature registers its pets with `core.NewItemPet`.** `AddPet` panics once the environment
  is set, and the item effects run after that. So `NewAgent` builds the pets with their owner. It builds them once for
  an item worn or carried in the item swap set by a class that can use it (`sim/core/item_effects.go`). The item's
  effect finds the pets in `PetAgents`.
- **A summoned guardian is generated from its row and measured by hand.**
    - The generator writes `sim/common/forever/item_guardians_auto_gen.go` from the game files on every db run. It
      writes a `shared.NewGuardianOnUse` call for each use item whose spell, or a spell it triggers, summons a creature,
      with the summon's row. The row gives the creature, the count and the duration. The item's effect entry gives the
      cooldown.
    - A use whose spell is dummies only summons by script. The generator takes the one spell its tooltip names where
      that spell summons, as Gnomish Battle Chicken's 23133 names 13166. The stat effect generators skip that use as
      they skip an `E_SUMMON`.
    - The summon's base points are its count. The base points are the creature's health instead where its
      SummonProperties id, the second misc value, is in `spelldata.HealthSummonProperties`. The Battle Chicken's 6866
      with 800 is one. The summon states the id, and the game files carry no SummonProperties table to read it from.
    - What the game files do not state goes in the creature's entry in `forever.GuardianCreatures`
      (`sim/common/forever/item_guardians.go`), keyed by the creature id the `E_SUMMON` names. The entry holds:
        - its health, armor and swing as shares of the creature numbers for its level (`core.CreatureStatsByLevel`). The
          level is the owner's, or its own `Level` when the logs show it fixed, as the Emerald Dragon Whelp's 57
        - a flat swing `Damage` where the logs read the same hit at every level
        - its own glancing blows (`GuardianGlance`) where the logs read them apart from the attack table
        - the spells it casts, each on its own timer, measured in logs: the first a uniform draw from `FirstMin` to
          `FirstMax` after the summon
    - A creature's spells reach the store through `overrides.ExtraSpells`. `shared.GuardianBuff` casts one on the
      creature, and on its owner too where the spell targets the master.
    - A damage spell is a `Config` written beside its creature at the creature's level. Acid Spit is in
      `sim/common/forever/items_dragons_call.go`, and Flame Buffet with its debuff is in
      `sim/common/forever/items_arcanite_dragonling.go`.
    - A use whose creature has no entry registers nothing. The generator lists the item as missing its effect until the
      next db run after the entry lands.
    - A summon on a proc or a set bonus is wired by hand with `shared.RegisterItemGuardian`, `shared.Guardians` and
      `shared.SummonGuardians`. The examples are Dragon's Call's whelp in `sim/common/forever/items_weapons.go`, its
      creature in `sim/common/forever/items_dragons_call.go`, and the Violet Sorcerer's Vestments elemental in
      `sim/common/forever/items_sets.go`.
    - A summon that is no guardian (a companion, a sign, an area effect) goes in `overrides.NotGuardianSummons` with its
      reason. A totem stays out by its summon slot.
    - Where the creature comes up, beside its owner to walk in or on the enemy, follows the summon spell (R-0055).
- **The folder follows who can use the item**, as `references/rulings.md` states. A class test binary registers only
  its own package. So a shared set left in a class folder never reaches the other classes' AllItems suites.
  `TestGearSetsHoldOnlyTheirClassItems` in `sim/item_class_allowlist_test.go` fails a preset wearing another class's
  locked item.
- **The gear tab reads a hand-written proc's rate from its rows.** If code rolls something else, add a row in
  `tools/database/overrides/gear_proc_rates.go`. See `wowsims-procs` `## Measuring a rate`.
- **Three aura lists route the generated item auras** (`tools/database/gen_effects.go`). `itemAuraKinds` is shared
  by on-use and equip spells. So an aura type added there, a class-mask modifier say, flips every equip item that
  states it into the item aura shape. Put equip-only types in `equipAuraKinds` and on-use-only ones in
  `onUseAuraKinds`. Core takes one effect per item. The generated registrations compose theirs
  (`generatedItemEffects` in `sim/common/shared`), so an item's equip aura registers beside its proc. A
  hand-written effect on the id keeps every generated one off. An equip spell no builder runs, on an item whose
  other effects stay generated, goes into `shared.ItemEffectExtras` by item id and spell id: the composed effect
  applies it, and the generator counts that spell as implemented (Pendulum of Doom's swing speed).
- **Shapes the builders already cover.**
    - Damage shields attach through `buffs.AttachDamageShield`.
    - An on-use that lowers threat registers as `CooldownTypeUnknown` and is never used on its own.
    - `shared.AbsorbBreakDamage` lists the absorbs that deal damage when broken.
    - A flat block value on an equip spell (Glyph of Deflection) is a stat through `ParseStatEffect`.

## The request database

- **Only `with_db` builds load every item.** The dev server and the WASM know only the items in the request's
  `SimDatabase`. So `core.GetItemByID` answers nil there for an item nobody wears, while every test passes. Code that
  reads an unworn item (the party Darkspear's swing speed in `sim/core/buffs/drivers.go`) needs the UI to add it to
  the request: `PARTY_BUFF_ITEM_IDS` in `ui/sim/proto/buff_items.ts`. Check such code against a build without the
  tag. How consumables reach the request is `docs/consumables.md` §The browser path. The bulk sim's way is
  `wowsims-bulk-sim`.
- **A `with_db` build skips an effect for an id the database lacks** (`core.MissingItemEffects`). So an effect
  written for an item the game build does not ship registers nothing and fails nothing.

## Traps

- **An imbue check reads the main set and the swap set.** The swap set's imbues are their own `ConsumesSpec` fields.
  So a class effect keyed to an imbue checks the hand's temporary enchant on both (`carriesImbue` in
  `sim/rogue/poisons.go`, `ItemSwap.GetUnequippedItemBySlot`).
- **Zero means none on item scalars.** `ScalingItemProperties.unrounded_dps` is 0 for an item with no weapon table
  row and is read into `core.Item.UnroundedDPS` as it stands. The rule for every proto field is
  `wowsims-core-mechanics` `## Protos`.
- **An explosive with a cast costs a tank its avoidance, and one with a stun misses a raid boss.** Dodge,
  parry and block are zero for the whole hardcast (`HardcastAvoidanceAura`). A bomb or grenade with a stun misses a
  level 63 target in full, damage included (`missesImmune` in `sim/core/spell_result.go`). Dynamite and sapper charges
  state no stun and hit it.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
