---
name: wowsims-db-pipeline
description: 'Use when WoWSims Forever work runs or repairs the generators behind committed game files data: make db, make go-to-ts, gen_spelldata, gen_db, db2tool; regenerating the store or the database; adding or removing an override in tools/database/overrides or overrides.go, the numbered .sql among them; a local wowsims.db behind master; merging master into a branch that conflicts in spell_store_inputs.json, spells_auto_gen.go, db.json, db.bin or item_first_seen.json; the Check Hotfixes and Update Items workflows; the proc audit; a table wowsims.db does not carry. Use it too when a generator stops on hotfixes or a stale override, -check names a file, a regeneration deletes items master has, db.bin stays behind db.json, unsupported_procs.txt moves, or a value seems missing from the sim. Reading a row is wowsims-spell-store; item and consumable effects are wowsims-consumables-items; proc wiring is wowsims-procs; proto field rules are wowsims-core-mechanics; tests and .results are wowsims-testing; the spell skills map is wowsims-spells.'
---

# wowsims-db-pipeline

Every committed file derived from the game files has a generator, and the generator writes it: the spell store and
class ladders (`gen_spelldata`), the item, enchant and consumable database with its registrations (`gen_db`), and the
TS copies of Go tables (`gen_db -gen=go-to-ts`). The rule this skill exists for: never write generated output by hand,
and never regenerate from a database that is behind what master committed. Where the local database cannot match
master, splice your own change into master's files and prove the splice. Text here follows `wowsims-conventions`. The
pages below hold the detail, and this skill carries the traps and commands they lack.

## Where things live

| Path                                                                        | What it is                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tools/database/wowsims.db`                                                 | the game files database, gitignored, written by `tools/db2tool/` from `generator-settings.json`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `tools/database/generator-settings.json`                                    | the tables `db2tool` extracts; `ptr-generator-settings.json` lists the same tables minus `ItemXItemEffect`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `tools/database/gen_spelldata/`                                             | the store, form and class ladder generator, a separate binary from `gen_db`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `tools/database/gen_db/main.go`                                             | `gen_db`: the hotfix check, the numbered `.sql`, the item database, registrations, talent files                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `tools/database/overrides/`                                                 | spell, weapon and enchant rate overrides, hand triggers, extra spells, quest reward links, vendor links, enchant trainers, raid boss drops, and the numbered `.sql`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `tools/database/overrides.go`                                               | item, enchant and consumable overrides, allow and deny lists, `ItemSetClasses`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `assets/db_inputs/spell_store_inputs.json`                                  | the rows the store was built from, with each group's `Builds` and `Hotfixes`; gzipped despite the name (`zcat`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `assets/db_inputs/questie_db.json`                                          | quest, vendor and NPC drop sources and the trainers of each spell `overrides.EnchantTrainers` lists, written by `gen_db -gen=sources` from the baked Forever data of the QuestieDB release pinned in `source_versions.json` and from `wowsims.db`; `-gen=db` adds them after an item's drop, craft and reputation sources, before its PvP source, its drops only with no AtlasLoot drop                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `assets/db_inputs/questie_quests.json`                                      | the zone, the asked-for items and the class bits of every quest in `questie_db.json` or `allthethings_db.json`, written beside them by `gen_db -gen=sources`; `-gen=db` reads them for the phases, the quest class allowlists and each quest source's zone, whose AreaTable row it adds to `zones`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `assets/db_inputs/allthethings_db.json`                                     | quest, vendor, drop and world drop sources and the side of the rank gear, written by `gen_db -gen=sources` from the Forever Lua files of the AllTheThings commit pinned in `source_versions.json`; `-gen=db` gives the sources to the items no other source reaches in Forever, a raid's group fights their name, and the side to the rank gear's PvP source                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `assets/db_inputs/source_versions.json`                                     | the QuestieDB release and the AllTheThings commit the files above come from; `gen_db -gen=sources -latest` moves both, never edit it to a version without rerunning                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `assets/database/db.json`, `assets/database/db.bin`                         | one `proto.UIDatabase` written twice by `gen_db`; the sim embeds the binary, the UI fetches JSON                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `assets/database/item_first_seen.json`                                      | when `gen_db -gen=db` first saw each item id and each enchant's effect and spell, in unix seconds, one entry per line: the items by `id`, then the enchants by `effect` and `spell` (enchants that differ only in their item share a line); the UI marks items first seen in the last 7 days. `gen_db` keeps every line, one no longer in `db.json` too, and stamps each new one with the run's time; never edit it by hand                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `assets/database/tooltips.json`, `tooltips_extra.json`                      | the site's tooltips, written by `gen_db -gen=db` and alone by `-gen=tooltips` (`tools/database/tooltips.go`, `tooltip_header.go`, `tools/tooltip/`): spell headers and texts with what the player changes (stats, talents, done multipliers, form) left as expressions `ui/sim/proto/tooltips.ts` evaluates, item and set parts (a set's pieces as its `ItemSet` row lists them, each other set item under the piece in its slot as `v`, in `w` the stats an item's Equip spells add to it in the item database and in `m` those they add to its mob type stats, both of which the tooltip leaves to the spells' texts), enchant names, and a craft's profession and skill rank (`k`, `craftSkills`), with each item's sell price (`s`) computed from the price tables in `tools/database/item_prices.go` (EV-0309), which `gen_db -gen=db` refuses to run without. The first file holds the spells the store holds, every talent in the trees, the items of the first database (the one the site always holds; it loads the others when gear needs them), the consumables, enchants and spells either database names and the pieces its sets list, the second every other spell and item, loaded for an id the first lacks; `TestItemSpellTextsCompile`, which `update_db.yml` and `update_items.yml` run and which skips without the DBC inputs, fails on a database spell with no text. Without `tools/db2tool/listfile.csv` the icons are left out and nothing says so |
| `.github/workflows/check_hotfixes.yml`, `update_items.yml`, `update_db.yml` | the hourly hotfix check, the items-only regeneration it dispatches, the full one run by hand                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |

| You are…                                                                       | Open                                                               |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| running a generator, `-check` or `-unchecked`, or reading what guards them     | `docs/spell_data/regenerating.md`                                  |
| about to delete a generated file, or one is already gone                       | `docs/spell_data/pitfalls.md`                                      |
| taking a class, the racials or the items onto a build, or stamping `BuildInfo` | `docs/spell_data/partial-updates.md`, its §Commands for every flag |
| adding a number the game files do not state                                    | `docs/spell_data/overrides.md`, then "Overrides" below             |
| adding, removing or correcting a consumable                                    | `docs/consumables.md`, then `wowsims-consumables-items`            |
| extracting a table, or a `db2tool` flag                                        | `tools/db2tool/README.md`                                          |
| running the class suites or checking `.results`                                | `wowsims-testing` `## The gates`                                   |

## Regenerating

`make update` checks every outside source and takes what is new, with no WoW install: the game build, raidbots' newest
hotfixes, the QuestieDB release and the AllTheThings commit. It then runs the steps below and the SIML name table. The
Update DB workflow does the same and opens a pull request. `make update CLASSES=none SHARED=0`
takes the items and the base stats, and `make sources` the item sources alone.

A full regeneration runs in this order, each step reading what the one before wrote (`update_db.yml`):

1. `make db`: `db2tool` extracts `wowsims.db`, then `gen_spelldata`, then `gen_db -gen=db`. With `SOURCES=1`,
   `make sources` runs after the extraction, since it reads `wowsims.db`. A source that fails does not stop `make db`,
   and `make check-sources` then ends in an error.
2. `make basestats`, which reads `wowsims.db` into `sim/core/base_stats_auto_gen.go`.
3. `gen_spelldata` once more, then `make proto`, since `gen_db` rewrites the talent enums in `proto/`.
4. `go run ./tools/database/gen_db -gen=go-to-ts` last, since the TS constants come from the regenerated Go.

```
go run ./tools/database/gen_spelldata                        # the store, the forms, every class file
go run tools/database/gen_db/*.go -outDir=./assets -gen=db   # db.json, db.bin, item_first_seen.json, registrations, talent files
go run ./tools/database/gen_spelldata -classes=none -shared=false && \
  go run tools/database/gen_db/*.go -outDir=./assets -gen=db -classes=none   # the items alone, no re-extraction
go run ./tools/database/gen_db -outDir=assets -gen=sources           # the item sources, from the pinned versions
go run ./tools/database/gen_db -outDir=assets -gen=sources -latest   # from the newest, which it pins
go test ./sim/core/spelldata/ ./tools/database/ -count=1     # no database needed
```

- **A checkout keeps its own `wowsims.db`.** `gen_db` runs every numbered `.sql` in `tools/database/overrides/`
  against the database it opens. It runs them in numeric order before it reads a row, so a database shared with another
  checkout changes under it.
- **`make db` re-extracts.** A new extraction can take hotfixes the committed rows do not hold. For the items alone from
  the database you have, run the two generators above.
- **`gen_db -gen=db` tunes the preset targets.** It writes `sim/core/expected_stat_mods_auto_gen.go` from the
  `ExpectedStatMod`, `ContentTuningXExpected` and `MapDifficulty` rows. Its binary was built with the old table, so it
  retunes the presets from the rows it read before it writes `db.json`. Run `gen_db -gen=go-to-ts` after it, so the
  UI's default target and Onyxia take the new mods.
- **Edit the Go table, never its TS copy.** `make go-to-ts` writes the files in `AUTO_GEN_FILES_TS` from Go
  constants. The EP pseudo-stat list and `getRootStat` stay hand-kept in TS. On a fresh checkout `make go-to-ts`
  takes its outputs as up to date, so call `gen_db -gen=go-to-ts` directly.
- **A new parse row moves generated output**: `wowsims-consumables-items` `## The pipeline`. Grep the hand-written
  code for the same effect before shipping the row.
- **The proc audit list is a gitignored baseline its own test writes.** After new spell rows arrive, rewrite
  `tools/database/unsupported_procs.txt` with `UPDATE_UNSUPPORTED_PROCS=1` on
  `TestEveryReachableProcIsSupportedOrListed`. Do not read its diff as a regression. `UPDATE_UNSUPPORTED_CONSUMABLES`
  does the same for the consumables.
- **Rewrite `unsupported_consumables.txt` only after `gen_db -gen=db` has run on the current `wowsims.db`.**
  `TestEveryConsumableIsRoutedOrListed` reads the gitignored `assets/db_inputs/dbc` dumps that run writes. A list
  written against stale dumps records the old build, and it moves again after the next regeneration. The proc audit
  reads the committed store inputs. `TestRegisteredEffects` reads the committed `db.bin` and the generated
  registrations.
- **`gen_db` sets every item source. The UI infers none.** The gear picker shows and filters the sources in the
  database. It never derives one from an item's name or random suffixes. So put a new rule (the PvP name list in
  `InferPvpSource`) into the generator. An item with no source shows none. It is not a world drop.
- **An enchant's sources are its own item's and its recipes', then its trainers.** `LoadAndWriteRawEnchants` collects
  the recipes for each enchant row into `recipe_item_ids`. These are the shipped items whose `ItemEffect` on the
  enchant's spell has `TriggerType` 6, Season of Discovery items left out. Joining through the effect id alone crosses
  slots. Effect 66 is a bracer, a boots and a shield enchant, and only the boots has a recipe. A spell that
  `SkillLineAbility` marks with `AcquireMethod` 1 comes with its profession, as Disenchant and Enchant Bracer - Inferior
  Stamina do. Its enchant takes the trainers of the profession's first rank, the spell whose `E_SKILL` effect names the
  skill at rank 1 (`LoadLearnedSpells`). For Enchanting that is spell 7411.
- **The game files hold no trainers.** `overrides.EnchantTrainers` lists the NPCs that teach each spell, one a recipe
  teaches included (trainers and formula 6376 both teach Boots - Minor Stamina). Read them off the "Taught by" tab of
  the spell's Wowhead Forever page. `-gen=sources` gives each NPC its name, zone and side from its QuestieDB row, as for
  a vendor, and stops on an NPC with no row. `-gen=db` stops on a spell that neither puts on an enchant nor is the first
  rank such a spell comes with, so remove the entry of a spell that leaves. It also stops when `questie_db.json` does
  not hold an entry's trainers as listed. So after changing an entry, run `-gen=sources` before `-gen=db`. Each tier's
  NPCs teach the tiers below it too, so a tier's list starts from the one above.
- **QuestieDB's NPC drops reach items and recipes no vendor sells.** Its drop lists hold an item's vendors (Grunnda
  Wolfheart is both on 19083). So `questieReader` drops the list of a sold item before counting it. An NPC with no
  zone is never listed but counts toward the five. So 287005, dropped by 15 Drowned City NPCs of which one has a zone,
  reads `Multiple NPCs` and not as that one NPC's drop. An item with an AtlasLoot drop keeps it and skips QuestieDB's,
  which list every mob where AtlasLoot names the boss or the trash. One to five NPCs are listed, each with its zone.
  More than five take one source. If they share a zone, it is `Multiple NPCs` in that zone. Otherwise it is
  `World Drop` with no zone or NPC, since the lists run to 629 mobs. Only QuestieDB's or AllTheThings' list makes either. An item with
  no drop data has no drop source. `PruneZonelessSources` removes a drop in a zone with no `AreaTable` row after that
  decision. So two items (16673, 16713) read World Drop on a row it then prunes. `PruneZonelessSources` also sets a
  drop's difficulty from its zone, which stays unknown in the open world.
- **An NPC's drops take the instance the game files place it in.** `gen_db -gen=sources` reads `wowsims.db` (`Map`,
  `AreaTable`, `DungeonEncounter`, `MapDifficulty`). It moves a QuestieDB NPC into a dungeon or raid zone before its
  drop lists collapse. So the NPC counts in that instance's list, and `PruneZonelessSources` gives its drops the
  instance's difficulty. The rule and the guard that keeps open-world NPCs out are the comments in
  `tools/database/npc_placement.go`. No NPC or instance is placed by hand. A map with no zone to move to never takes an
  NPC. Deadmines has `AreaTableID` 0 and no top-level area named as the map. A Questie zone with no `AreaTable` row
  moves whole when every NPC placed out of it lands in one zone (`questieReader`). So Verek in 1585 follows the
  Blackrock Depths bosses to 1584 with no encounter or quest of his own. After a build adds an instance, run
  `-gen=sources` before `-gen=db`.
- **AtlasLoot repeats the game files' crafting spells.** `AtlasLootSourcesBeside` removes them on both the item and the
  enchant path, since `MergeItem` concatenates lists.
- **A drop source moves the picker.** A drop outranks a quest, a rep source and a vendor in `ItemSource`'s kind order.
  So an item that gains one leads with it and shows the rest behind `+N`. A `pvp` source shows only on an item with
  nothing else. The filter reads it either way. The World Drop toggle governs a drop of unknown difficulty, a world drop
  or an open-world NPC's, and Dungeon and Raid the rest. It is the bool `hide_world_drops`, since a saved partial
  `sources` list would read a new `SourceFilterOption` as off. `questie_db.json` holds every item QuestieDB lists, most
  of them never shipped, and `-gen=db` picks the ones it has.
- **AllTheThings fills only the items no other source reaches in Forever.** `allTheThingsSourcesBeside` leaves an item
  or an enchant's formula with any source as it is, unless its only sources are drops in `DropZonesNotInForever`.
  `FillAllTheThingsSources` leaves an item with a PvP name as it is. Of those, `InferPvpSource` takes only the side of
  the rank gear ("Premier" items) from AllTheThings. `PhaseSources` takes AllTheThings' sources by the same rule.
- **In a raid, a group fight outranks one of its bosses.** QuestieDB gives the loot of such a fight to one boss.
  `allthethings_db.json` lists the fight's drop once for each boss, with the fight's name. `CreditGroupFights` names the
  fight in place of a QuestieDB drop when that is the item's only one and its NPC is one of the bosses. Outside raids
  QuestieDB's drop stays. An AtlasLoot or `RaidBossDrops` drop still stands in for both.
- **An item's source in AllTheThings comes from the entries around it.** `parseAllTheThings`
  (`tools/database/allthethings.go`) reads them. An item under an NPC is a drop, or a sale if the header is `VENDORS`
  or the item has a `cost`. An item in another item is skipped unless a quest gives the outer one. `attUnobtainable`
  reads an entry's timeline, and one that no player can get in Forever gives its items no source. A `CREATED_` mark
  there often stays on an item the game already has. So it takes away AllTheThings' source alone, and a source another
  input lists stays, a hand-kept table's included. A `createHeader` header that names creatures is a fight of
  several bosses, so its items drop from the fight under the header's name. A quest NPC with the item to find below it
  goes in `attNotDroppers`. NPC names, zones and sides come from the QuestieDB rows, and what a row lacks from
  AllTheThings. Season of Discovery quests go in `QuestsNotInForever`
  (`tools/database/overrides/quests_not_in_forever.go`).
- **Each item source updates on its own.** If QuestieDB or AllTheThings fails, `gen_db -gen=sources` keeps its file
  and its pin, updates the other and exits with an error. Its `sources:` lines say which. A `make update` or an Update
  DB run finishes everything else before it fails. A QuestieDB release that holds a hand-kept link fails until you
  remove that entry. Either also fails when it gives sources to under 90% of the items its file holds, since a change
  in how it is written would drop items without an error. AtlasLoot is not part of the run.
- **Quests and vendors carry a side.** `questieReader` reads a quest's `requiredRaces`, which holds the game's race
  bits, and a vendor's `friendlyToFaction`. Both sides, none or no data is `Unknown`. `ItemSource` leaves the other
  side's out of the cell and `+N`, unless they are all an item has. The source filter, `factionFilter` and search read
  every source.
- **A class quest's reward takes the quest's classes.** The game files open many class quest rewards to every class,
  such as those of the Sunken Temple and Silithus class quests. `questieReader` reads a quest's `requiredClasses`.
  `ApplyQuestClasses` gives a bind-on-pickup item with no allowlist of its own the classes of its quests. It does so
  only when every source the item has is a quest that names classes. A craft or a drop beside the quest keeps it open,
  and so do quests that together allow every class.
- **Reward links QuestieDB and AllTheThings lack are a hand-kept table.** QuestieDB has many Forever quests without
  the items they reward. AllTheThings lists most of those, and `QuestRewardLinks`
  (`tools/database/overrides/quest_reward_links.go`) maps an item to the quests neither links, one line per item with
  its name. `questieReader` adds them to the reward quests of the item's row. So each quest's name, side, zone and
  classes come from its QuestieDB row as for QuestieDB's own links. `UnlistedQuests` in the same file names a quest
  QuestieDB has no row for, or a row with no name. `-gen=sources` stops on an entry whose item QuestieDB has no row
  for, or whose quest is in neither. It also stops on a link QuestieDB already has, and on an `UnlistedQuests` quest
  QuestieDB names. `CheckLinksAllTheThingsHolds` stops `-gen=db` on an entry AllTheThings gives an item with no other
  source. So an entry goes once either source holds it. A reward quest whose row has no name and no entry stops it
  too. Season of Discovery items stay out: the quests listed for them are Season of Discovery's and not observed in
  Forever. After adding an entry, run `-gen=sources` before `-gen=db`.
- **Vendors QuestieDB and AllTheThings lack are a hand-kept table.** `VendorLinks`
  (`tools/database/overrides/vendor_links.go`) maps an item to the NPCs that sell it, one line per item with its name.
  `questieReader` adds them to the vendors of the item's row, so each takes its name, zone and side from its QuestieDB
  row. `-gen=sources` stops on an entry whose item or NPC QuestieDB has no row for, and on a vendor QuestieDB already
  lists. `CheckLinksAllTheThingsHolds` stops `-gen=db` on one AllTheThings gives an item with no other source. After
  adding an entry, run `-gen=sources` before `-gen=db`.
- **The original rank gear has no vendor.** QuestieDB lists the Grand Marshal's, High Warlord's and other original
  honor items under the PvP quartermasters. In Forever they sell the "Premier" versions and none of the originals, which nobody wears (EV-0332).
  `RemoveOriginalRankGearVendors` (`tools/database/item_source_utils.go`) takes those vendors off.
- **Raid loot QuestieDB and AllTheThings lack or get wrong is a hand-kept table.** The game files hold no loot tables
  (`JournalEncounterItem` is empty), so raid loot comes from QuestieDB and AllTheThings. `RaidBossDrops`
  (`tools/database/overrides/raid_boss_drops.go`) holds only what `db.json` would lack or get wrong without it:
    - an item neither lists
    - an item whose drop another source keeps out, such as Valiant's Waistguard, which has a QuestieDB vendor
    - the tier tokens, which stay whatever they give
- **A `RaidBossDrops` item goes once `db.json` has its drop without the entry.** No check stops on such an item. To find
  one, take it out, run `-gen=db` and compare its sources in `db.json`. An entry has the boss's NPC, name, zone and
  items, one line per item with its name. A group fight has no NPC and shows its name, and a raid's trash shows
  `Multiple NPCs`. `AddRaidBossDrops` adds the entries to the AtlasLoot drops before `pruneAtlasLootDrops`, so they take
  the raid's difficulty and stand in for QuestieDB's drops. An enchant's formula can be listed too. If `-gen=db` stops
  on an item AtlasLoot already lists a drop for, remove that item's entry.
- **A tier token in `TierTokens` drops as the set pieces it buys.** The game files do not link a token to its pieces.
  `LoadTierTokenPieces` matches each piece a `TierTokenSets` set lists to a token by slot and class. The sets leave
  their crafted pieces out of their lists. The match stops on a token the game files lack, on a token that buys no piece
  or two pieces of one set, and on a piece that no token, or two tokens, buy. `ResolveRaidBossDrops` stops on a token no
  boss lists.
- **A raid that phase 1 opens goes in `raids`** (`tools/database/item_phases.go`), by its map. Otherwise the raid's
  drops the first import held read Unknown, and so does every craft or quest that needs one of its drops.
- **An item's limit quantity is its category's `ItemLimitCategory.Quantity`.** The sim cannot tell whether a player has
  unlocked a category's condition, so the generator adds no `ItemLimitCategoryCondition`. `LimitCategoryQuantities`
  (`tools/database/overrides/limit_quantities.go`) raises a category the owner takes as unlocked, Artisan's Tier so
  far. If `-gen=db` stops on a row the game files' Quantity reaches, or on one no item carries, remove the row.
- **An instance Forever does not open loses its drops after the phases.** `DropZonesNotInForever`
  (`tools/database/raid_boss_drops.go`) lists them, Molten Core so far. Their AtlasLoot and QuestieDB drops reach
  `InferPhases`, so an item or craft only they give stays Unknown. `RemoveDropsNotInForever` then takes them off every
  item and enchant, and their NPCs leave with them. Forever's own raids drop some of their items (the Eskhandar set),
  and AllTheThings gives those drops. A drop in such an instance does not stop `-gen=db` on an item `RaidBossDrops`
  lists.

## Overrides

`docs/spell_data/overrides.md` holds each field, the rule that makes it stale, and the hand triggers and extra
spells. The generator refuses an override once the game files state the value. Remove the row then, never the check.

- **Read the overrides before quoting a value or claiming the sim lacks one.** `wowsims.db` holds only the game
  files' values. The store also carries the hand-kept ones, each marked `// override:` in `spells_auto_gen.go`.
- **The table follows whose number it is.** A rate that belongs to one weapon goes in `WeaponProcs`. `WeaponProcs` rows
  are keyed by item and spell, since two weapons can share a trigger spell. An enchant's rate goes in `EnchantProcs`. A
  rate every carrier of the spell shares (Omen of Clarity, Seal of Light) goes in `Spells` with `Field: PPM`.
  Hand-written gear whose code rolls something the game files do not state goes in `GearProcRates`
  (`gear_proc_rates.go`), which only the gear tab's and the tooltips' rate reads. Proc wiring is `wowsims-procs`.
- **Rows are keyed struct literals, one field per line.** `Source` and `Reason` name where the value comes from. A
  `// TODO:` on the value line marks a row still to measure in game.
- **A rate override's `Source` sets the gear tab's status for that rate** (`ProcRateStatus` in `proto/ui.proto`). A
  rate with no override is the game files' chance. `gen_db` stamps each rate on the items, enchants and set bonuses in
  `db.json` after the effects step. So a new override row moves the gear tab's line on the next run. The sim never
  reads it. The `Source` values and which rates reach the gear tab are `wowsims-procs` `## Measuring a rate`.

## A database behind master

The generators refuse a database older in hotfixes than the committed inputs (`RequireCommittedHotfixes`,
`docs/spell_data/partial-updates.md`). First match master's database, from the cache the Update Items pull request
names. If it cannot match, splice your own change into master's files and prove the splice.
`references/behind-master.md` covers both, and merge conflicts in the store, `db.json`, `db.bin` and
`item_first_seen.json`. Proto field numbers on a merge are `wowsims-core-mechanics` `## Protos`.

## Hotfixes

The end of `docs/spell_data/partial-updates.md` §Commands describes the hotfix flow, and `tools/db2tool/README.md`
§Usage the carry rules. A single-item hotfix is the items-only run Update Items performs,
`make db CLASSES=none SHARED=0 DB2TOOL_FLAGS="--cdn --dbcache <DBCache.bin> --carry-hotfixes"`, with raidbots' `forever`
file. Only live `forever` files apply. A `classic_beta` file is never carried, so a row only the beta held stays out. A
new `forever` file can be for an older build than the CDN serves. `--carry-hotfixes` carries it onto the extracted
build. So that is the normal case, not a reason to wait. Update Items moves the items alone. A hotfix to a class, racial
or shared row reaches the store only through a run that takes that group. Aspect of the Hawk and Trueshot Aura are such
rows. That run is `make db` with the same flags. A checkout gets its `tools/database/wowsims.db` from `make db`, reading
a WoW install (`WOW_DIR` or the settings' `BaseDir`). Or it gets it from the same run with `DB2TOOL_FLAGS="--cdn"` and
no install. The modes are `tools/db2tool/README.md` §Usage. Before dispatching Build and Deploy by hand, read its state:
`gh api repos/wowsims/forever/actions/workflows/deploy.yml --jq .state`.

A `DBCache.bin` row carries no date. A row the game serves on demand has a synthetic `PushID` (0x01000000 and up,
equal to its `UniqueID`) that is not ordered by time. So neither it nor a real push number dates a row on its own.
The one date a cache gives is the `created` time of the file on raidbots. Raidbots'
`https://www.raidbots.com/api/dbcache/verified` lists the newest 100 files across every version and does not page
back. The first stamps in `item_first_seen.json` are such sightings (#913).

A hotfix file need not hold every record up to its highest push, and two files at one push can differ. So a group's
`Hotfixes` stamp does not prove it took them all. The classes stamped 113904 lacked Wild Growth's coefficient from push
113718 until a regeneration from a later file brought it in (#954). A hotfix the patch notes announce that no
row shows stays out of the store until a file carries it.

Every raidbots file up to push 114024 skips push 113722 (Stormstrike, Maelstrom Weapon, the imbue texts), which a
logged-in game's own `_forever_/Cache/ADB/enUS/DBCache.bin` holds. When an announced change is in no raidbots file,
read the local game's cache after a login. Regenerate from both: `--dbcache` repeats and combines the files.
`DB2TOOL_FLAGS` given on the `make` line replaces the makefile's `--basedir "$(WOW_DIR)"`, so a local-install run
names the install itself:

```
make db CLASSES=shaman SHARED=0 DB2TOOL_FLAGS="--basedir '<WoW install>' --dbcache <raidbots DBCache.bin> --dbcache <game DBCache.bin>"
```

One push can reach two files under different `UniqueID`s with different rows. Raidbots held push 114344 with the
Balance rows from before the rework. The game's cache held it with the rework. Records of one push apply in file
order, so the last `--dbcache` wins. Name the game's cache last. Check a renamed spell's `SpellName` row in the
extracted `wowsims.db` before trusting the run.

A raidbots file can hold one row twice, once under a server push and once under a synthetic id, with different
data. Whichever of the two comes later in the file holds the newer row. The 71427 file put push 114977, the raid
item level raise, after stale synthetic copies of 378 of its 438 `ItemSparse` rows. The 71346 file put the synthetic
copies after the pushes. If a server push record of the same row and region follows a synthetic record, `ApplyHotfixes`
drops the synthetic one. That holds in the same file and in a later `--dbcache` file of the same build. If two files
hold the same record, region and data included, the record takes the later file's position. Server pushes among
themselves still apply in push order.

A raidbots file holds each push once for every region it covers, under the record's `RegionID`. Three 71542 files
hold two, 91 and 93. A game install's own cache holds one. A region's copy marks a row it does not carry with status 3
and no data. So the copies of one push can disagree on a row:

- On 71427, both regions held 14 raid items of push 114977 as not valid.
- On 71542, each of them was valid only in the region that had fetched it on demand on 71427.
- Deepburn Mantle 278946 was valid under region 91 and not valid under region 93.

So `ApplyHotfixes` settles a row for each region on its own. The region with the highest server push for the row
decides. If regions hold the same push, a valid record outranks one that is not valid. If both are valid, the later
record decides.

The game writes that file when it exits, so quit the game before reading it. While it runs, the new records sit in a
locked `DBCache.bin<pid>.tmp` beside it. A hotfix can also arrive under a push number below the committed stamp, as
113722 did under 114015. So compare the records of the two files as well as their highest push. A named file of an
older build than the install's is left out with no warning unless the run has `--carry-hotfixes`. With no `--dbcache`,
a local `make db` reads every `DBCache.bin` under the install and every `.bin` in `tools/db2tool/caches`.

The game's cache can reach a push past raidbots' newest. The generators then refuse the Update Items runs
(`RequireCommittedHotfixes`) until raidbots publishes a file at that push. That check compares the stamp with
`BuildInfo.HotfixPush`, the highest push in the database. Raidbots can pass the stamp with a file that still skips
records the game's cache gave. Then the next Update Items run writes the items without them. The run merges itself when
the suites pass. They fail only where a reverted row moves a `.results` line. So when the run opens, compare its item
rows with master's.

## Tables the generator does not ship

`wowsims.db` holds only the tables in `generator-settings.json`'s `Tables`. A name added there is extracted on every
run. Never re-extract into the working `wowsims.db` to read another table. A table missing from the build aborts the
run. A table the install lacks (`not found in local CASC indices`) comes from `db2tool --cdn --dbcache <DBCache.bin>`.
Reading another table once, what the tables hold and how a script reads them: `references/game-files-tables.md`.

## Traps

- `db2tool` keeps the `.dbd` files it downloads in `tools/db2tool/DBDCache/` and does not fetch them again, so a
  new game build stops it with `build N not found in the .dbd definition` after WoWDBDefs has added the build.
  Delete the folder, or point `--dbddir` at an empty one, and the run downloads the current definitions.
- `core.MinEffectItemLevel = 40` in `sim/core/item_effects.go` drops chance-on-hit items below item level 40
  (Bloodpike). The class suites' AllItems tests skip every item below it, hand-written effects included.
- `gen_db -gen=atlasloot` reads only the MoP fork's MoP files. So it writes 665 items over the 11,322 classic,
  TBC and Wrath items `atlasloot_db.json` holds. A scrape of the classic AtlasLoot repository wrote those. That
  repository is unchanged since May 2024. Do not run the generator over the file until it reads those files
  again. Fix a wrong value in its classic entries by hand. Make the same edit in `db.json`, and encode `db.bin` from
  that `db.json`.
- An item's phase follows its sources (`InferPhases` in `tools/database/item_phases.go`). So a scrape or a
  regeneration that adds or removes a source can move phases in `db.json` with no phase rule changed. The phase reads
  every source the inputs give an item, the ones the picker hides included. A raid opens when its row in `raids` there
  is set open. The row holds its `Map` id and the factions whose reputation it gives. An item `db.json` first shipped after the
  first import is phase 1, whatever its sources and item level, unless `unknownItems` lists it. So is such an enchant,
  unless `unknownItems` lists its item or `unknownEnchantSpells` its spell. It has an `item_first_seen.json` stamp later
  than the earliest one, or no stamp yet. Every item and enchant of the first import shares the earliest stamp. A game
  build or hotfix that adds one stamps it. A list or filter change that lets an older one into `db.json` stamps it too.
  If its raid or event is not open, list the item in `unknownItems`, or the enchant's spell in `unknownEnchantSpells`.
  Only `db.json`'s items and enchants take a stamp, so the rule reads them alone and leaves `leftover_db.json` as
  inferred.
- A test that assumes one build across every spell data group breaks once a partial update mixes the builds.
- `make buffs-proto` needs the compiled protos. On a fresh checkout run `make sim/core/proto/api.pb.go` first.
- A hotfix that turns an effect into an `A_DUMMY` with its value kept usually moves it into a server script.
  `ParseEffects` then drops it without a word. When `.results` move after a regeneration, check the changed rows
  for one before taking the change as live. Missile Barrage's tick length is applied by hand for this reason.
- When a regeneration drops spells from the store, `make db`'s `gen_db` step panics with `spell N is not in the store`.
  It compiles the item registrations committed before the run, writes the new ones, then registers the old ones. Run
  `go run tools/database/gen_db/*.go -outDir=./assets -gen=db` again. The second run compiles the new files.
- When a talent tree gains or loses a talent, change the class's `TalentTreeSizes` by hand. `sim/warrior/warrior.go`
  holds the warrior's. Nothing checks it against the tree file. With the old sizes the talents string fills the wrong
  fields. `gen_db`'s rotation agent panics on a talent given more points than its ladder holds. `gen_db` then skips
  the spec with only a `[rotation] spec skipped` line, and `db.json` loses that class's rotation spell icons. After a
  tree change, check that `gen_db` prints no such line.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
