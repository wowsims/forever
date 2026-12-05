---
name: wowsims-db-pipeline
description: 'Use when WoWSims Forever work runs or repairs the generators behind committed game files data: make db, make go-to-ts, gen_spelldata, gen_db, db2tool; regenerating the store or the database; adding or removing an override in tools/database/overrides or overrides.go, the numbered .sql among them; a local wowsims.db behind master; merging master into a branch that conflicts in spell_store_inputs.json, spells_auto_gen.go, db.json, db.bin or item_first_seen.json; the Check Hotfixes and Update Items workflows; the proc audit; a table wowsims.db does not carry. Use it too when a generator stops on hotfixes or a stale override, -check names a file, a regeneration deletes items master has, db.bin stays behind db.json, unsupported_procs.txt moves, or a value seems missing from the sim. Reading a row is wowsims-spell-store; item and consumable effects are wowsims-consumables-items; proc wiring is wowsims-procs; proto field rules are wowsims-core-mechanics; tests and .results are wowsims-testing; the spell skills map is wowsims-spells.'
---

# wowsims-db-pipeline

Every committed file derived from the game files has a generator, and the generator writes it: the spell store and
class ladders (`gen_spelldata`), the item, enchant and consumable database with its registrations (`gen_db`), and the
TS copies of Go tables (`gen_db -gen=go-to-ts`). The rule this skill exists for: never write generated output by hand,
and never regenerate from a database that is behind what master committed. Where the local database cannot match
master, splice your own change into master's files and prove the splice. Text here follows `wowsims-conventions`; the
pages below hold the detail, and this skill carries the traps and commands they lack.

## Where things live

| Path                                                                        | What it is                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| --------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tools/database/wowsims.db`                                                 | the game files database, gitignored, written by `tools/db2tool/` from `generator-settings.json`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `tools/database/generator-settings.json`                                    | the tables `db2tool` extracts; `ptr-generator-settings.json` lists the same tables minus `ItemXItemEffect`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `tools/database/gen_spelldata/`                                             | the store, form and class ladder generator, a separate binary from `gen_db`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `tools/database/gen_db/main.go`                                             | `gen_db`: the hotfix check, the numbered `.sql`, the item database, registrations, talent files                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `tools/database/overrides/`                                                 | spell, weapon and enchant rate overrides, hand triggers, extra spells, quest reward links, and the numbered `.sql`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `tools/database/overrides.go`                                               | item, enchant and consumable overrides, allow and deny lists, `ItemSetClasses`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `assets/db_inputs/spell_store_inputs.json`                                  | the rows the store was built from, with each group's `Builds` and `Hotfixes`; gzipped despite the name (`zcat`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `assets/db_inputs/questie_db.json`                                          | quest, vendor and NPC drop sources, written by `gen_db -gen=questie` from the baked Forever data of the QuestieDB release pinned in `tools/database/questie.go` and from `wowsims.db`; `-gen=db` adds them after an item's drop, craft and reputation sources, before its PvP source, its drops only with no AtlasLoot drop                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `assets/db_inputs/questie_quests.json`                                      | the zone, the asked-for items and the class bits of every quest in `questie_db.json`, written beside it by `gen_db -gen=questie`; `-gen=db` reads them for the phases, the quest class allowlists and each quest source's zone, whose AreaTable row it adds to `zones`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `assets/database/db.json`, `assets/database/db.bin`                         | one `proto.UIDatabase` written twice by `gen_db`; the sim embeds the binary, the UI fetches JSON                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `assets/database/item_first_seen.json`                                      | when `gen_db -gen=db` first saw each item id, in unix seconds, one entry per line sorted by id; the UI marks items first seen in the last 7 days. `gen_db` keeps every line, an item no longer in `db.json` too, and stamps each new id with the run's time; never edit it by hand                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `assets/database/tooltips.json`, `tooltips_extra.json`                      | the site's tooltips, written by `gen_db -gen=db` and alone by `-gen=tooltips` (`tools/database/tooltips.go`, `tooltip_header.go`, `tools/tooltip/`): spell headers and texts with what the player changes (stats, talents, done multipliers, form) left as expressions `ui/sim/proto/tooltips.ts` evaluates, item and set parts, enchant names, and a craft's profession and skill rank (`k`, `craftSkills`). The first file holds the spells the store holds, every talent in the trees and what the item database names, the second every other spell and item, loaded for an id the first lacks; `TestItemSpellTextsCompile`, which `update_db.yml` and `update_items.yml` run and which skips without the DBC inputs, fails on a database spell with no text |
| `.github/workflows/check_hotfixes.yml`, `update_items.yml`, `update_db.yml` | the hourly hotfix check, the items-only regeneration it dispatches, the full one run by hand                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |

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

A full regeneration runs in this order, each step reading what the one before wrote (`update_db.yml`):

1. `make db`: `db2tool` extracts `wowsims.db`, then `gen_spelldata`, then `gen_db -gen=db`;
2. `make basestats`, which reads `wowsims.db` into `sim/core/base_stats_auto_gen.go`;
3. `gen_spelldata` once more, then `make proto`, since `gen_db` rewrites the talent enums in `proto/`;
4. `go run ./tools/database/gen_db -gen=go-to-ts` last, since the TS constants come from the regenerated Go.

```
go run ./tools/database/gen_spelldata                        # the store, the forms, every class file
go run tools/database/gen_db/*.go -outDir=./assets -gen=db   # db.json, db.bin, item_first_seen.json, registrations, talent files
go run ./tools/database/gen_spelldata -classes=none -shared=false && \
  go run tools/database/gen_db/*.go -outDir=./assets -gen=db -classes=none   # the items alone, no re-extraction
go test ./sim/core/spelldata/ ./tools/database/ -count=1     # no database needed
```

- **A checkout keeps its own `wowsims.db`.** `gen_db` runs every numbered `.sql` in `tools/database/overrides/`
  against the database it opens, in numeric order, before it reads a row, so a database shared with another checkout
  changes under it.
- **`make db` re-extracts.** For the items alone from the database you have, run the two generators above; a new
  extraction can take hotfixes the committed rows do not hold.
- **Edit the Go table, never its TS copy.** `make go-to-ts` writes the files in `AUTO_GEN_FILES_TS` from Go
  constants; the EP pseudo-stat list and `getRootStat` stay hand-kept in TS. On a fresh checkout `make go-to-ts`
  takes its outputs as up to date, so call `gen_db -gen=go-to-ts` directly.
- **A new parse row moves generated output**: `wowsims-consumables-items` `## The pipeline`. Grep the hand-written
  code for the same effect before shipping the row.
- **The proc audit list is a gitignored baseline its own test writes.** After new spell rows arrive, rewrite
  `tools/database/unsupported_procs.txt` with `UPDATE_UNSUPPORTED_PROCS=1` on `TestEveryReachableProcIsSupportedOrListed`
  instead of reading its diff as a regression; `UPDATE_UNSUPPORTED_CONSUMABLES` does the same for the consumables.
- **`gen_db` sets every item source; the UI infers none.** The gear picker shows and filters the sources in the
  database and never derives one from an item's name or random suffixes, so a new rule (the PvP name list in
  `InferPvpSource`) goes into the generator. An item with no source shows none; it is not a world drop.
- **An enchant's sources are its own item's and its recipes'.** `LoadAndWriteRawEnchants` collects the recipes for each
  enchant row: the shipped items whose `ItemEffect` on the row's spell has `TriggerType` 6, Season of Discovery items
  left out. Joining through the effect id alone crosses slots, since effect 66 is a bracer, a boots and a shield enchant
  and only the boots has a recipe. The game files hold no trainers, so an enchant a trainer teaches has no source.
- **QuestieDB's NPC drops reach items and recipes no vendor sells.** Its drop lists hold an item's vendors (Grunnda
  Wolfheart is both on 19083), so `parseQuestieData` drops the list of a sold item before counting it. An NPC with no
  zone is never listed but counts toward the five, so 287005, dropped by 15 Drowned City NPCs of which one has a zone,
  reads `Multiple NPCs` and not as that one NPC's drop. An item with an AtlasLoot drop keeps it and skips QuestieDB's, which list every mob where
  AtlasLoot names the boss or the trash. One to five NPCs are listed, each with its zone. More than five take one source:
  `Multiple NPCs` in their zone when they share one, else `World Drop` with no zone or NPC, since the lists run to 629
  mobs. Only QuestieDB's list makes either: an item with no drop data has no drop source. `PruneQuestieSources` removes a
  drop in a zone with no `AreaTable` row after that decision, so two items (16673, 16713) read World Drop on a row it then
  prunes, and sets a drop's difficulty from its zone, which stays unknown in the open world.
- **An NPC's drops take the instance the game files place it in.** `gen_db -gen=questie` reads `wowsims.db` (`Map`,
  `AreaTable`, `DungeonEncounter`, `MapDifficulty`) and moves a QuestieDB NPC into a dungeon or raid zone before its
  drop lists collapse, so it counts in that instance's list and `PruneQuestieSources` gives its drops the instance's
  difficulty. The rule and the guard that keeps open-world NPCs out are the comments in
  `tools/database/npc_placement.go`; no NPC or instance is placed by hand. A map with no zone to move to never takes
  an NPC: Deadmines has `AreaTableID` 0 and no top-level area named as the map. A Questie zone with no `AreaTable` row
  moves whole when every NPC placed out of it lands in one zone (`parseQuestieData`), so Verek in 1585 follows the
  Blackrock Depths bosses to 1584 with no encounter or quest of his own. A build that adds an instance needs a
  `-gen=questie` run before `-gen=db`.
- **AtlasLoot repeats the game files' crafting spells.** `AtlasLootSourcesBeside` removes them on both the item and the
  enchant path, since `MergeItem` concatenates lists.
- **A drop source moves the picker.** A drop outranks a quest, a rep source and a vendor in `ItemSource`'s kind order,
  so an item that gains one leads with it and shows the rest behind `+N`. A `pvp` source shows only on an item with
  nothing else; the filter reads it either way. The World Drop toggle governs a drop of unknown difficulty, a world drop
  or an open-world NPC's, and Dungeon and Raid the rest. It is the bool `hide_world_drops`, since a saved partial
  `sources` list would read a new `SourceFilterOption` as off. `questie_db.json` holds every item QuestieDB lists, most of
  them never shipped, and `-gen=db` picks the ones it has.
- **Quests and vendors carry a side.** `parseQuestieData` reads a quest's `requiredRaces`, which holds the game's race
  bits, and a vendor's `friendlyToFaction`; both sides, none or no data is `Unknown`. `ItemSource` leaves the other side's
  out of the cell and `+N`, unless they are all an item has. The source filter, `factionFilter` and search read every
  source.
- **A class quest's reward takes the quest's classes.** The game files open many class quest rewards to every class
  (the Sunken Temple and Silithus class quests). `parseQuestieData` reads a quest's `requiredClasses`, and
  `ApplyQuestClasses` gives a bind-on-pickup item with no allowlist of its own the classes of its quests, when every
  source it has is a quest that names classes; a craft or a drop beside the quest keeps it open, and so do quests that
  together allow every class.
- **Reward links QuestieDB lacks are a hand-kept table.** QuestieDB has many Forever quests without the items they
  reward (quest 7862 rewards 270225). `QuestRewardLinks` (`tools/database/overrides/quest_reward_links.go`) maps an item
  to those quests, one line per item with its name, and `parseQuestieData` adds them to the reward quests of the item's
  row, so each quest's name, side, zone and classes come from its QuestieDB row as for QuestieDB's own links.
  `-gen=questie` stops on an entry whose item or quest QuestieDB has no row for, and on a link QuestieDB already has,
  so an entry goes once a QuestieDB release holds it. Season of Discovery items stay out: the quests listed for them
  are Season of Discovery's and not observed in Forever. A new entry needs a `-gen=questie` run before `-gen=db`.

## Overrides

`docs/spell_data/overrides.md` holds each field, the rule that makes it stale, and the hand triggers and extra
spells. The generator refuses an override once the game files state the value; remove the row then, never the check.

- **Read the overrides before quoting a value or claiming the sim lacks one.** `wowsims.db` holds only the game
  files' values; the store also carries the hand-kept ones, each marked `// override:` in `spells_auto_gen.go`.
- **The table follows whose number it is.** A rate that belongs to one weapon goes in `WeaponProcs`, keyed by item and
  spell, since two weapons can share a trigger spell; an enchant's in `EnchantProcs`; a rate every carrier of the
  spell shares (Omen of Clarity, Seal of Light) in `Spells` with `Field: PPM`. Hand-written gear whose code rolls
  something the game files do not state goes in `GearProcRates` (`gear_proc_rates.go`), which only the gear tab's rate
  reads. Proc wiring is `wowsims-procs`.
- **Rows are keyed struct literals, one field per line.** `Source` and `Reason` name where the value comes from, and a
  `// TODO:` on the value line marks a row still to measure in game.
- **A rate override's `Source` sets the gear tab's status for that rate** (`ProcRateStatus` in `proto/ui.proto`); a
  rate with no override is the game files' chance. `gen_db` stamps each rate on the items, enchants and set bonuses in
  `db.json` after the effects step, so a new override row moves the gear tab's line on the next run; the sim never
  reads it. The `Source` values and which rates reach the gear tab are `wowsims-procs` `## Measuring a rate`.

## A database behind master

The generators refuse a database older in hotfixes than the committed inputs (`RequireCommittedHotfixes`,
`docs/spell_data/partial-updates.md`). Match master's database first, from
the cache the Update Items pull request names; when it cannot match, splice your own change into master's files and
prove the splice. Both, and merge conflicts in the store, `db.json`, `db.bin` and `item_first_seen.json`, are in `references/behind-master.md`.
Proto field numbers on a merge are `wowsims-core-mechanics` `## Protos`.

## Hotfixes

The end of `docs/spell_data/partial-updates.md` §Commands describes the hotfix flow, and `tools/db2tool/README.md`
§Usage the carry rules. A single-item hotfix is the items-only run Update Items performs,
`make db CLASSES=none SHARED=0 DB2TOOL_FLAGS="--cdn --dbcache <DBCache.bin> --carry-hotfixes"`, with raidbots'
`forever` file. Only live `forever` files apply; a `classic_beta` file is never carried, so a row only the beta
held stays out. A new `forever` file can be for an older build than the CDN serves and
`--carry-hotfixes` carries it onto the extracted build, so that is the normal case, not a reason to wait. Update
Items moves the items alone: a hotfix to a class, racial or shared row (Aspect of the Hawk, Trueshot Aura) reaches
the store only through a run that takes that group, `make db` with the same flags. A checkout gets
its `tools/database/wowsims.db` from `make db`, reading a WoW install (`WOW_DIR` or the settings' `BaseDir`), or from
the same run with `DB2TOOL_FLAGS="--cdn"` and no install; the modes are `tools/db2tool/README.md` §Usage. Before
dispatching Build and Deploy by hand, read its state: `gh api repos/wowsims/forever/actions/workflows/deploy.yml --jq .state`.

A `DBCache.bin` row carries no date. A row the game serves on demand has a synthetic `PushID` (0x01000000 and up,
equal to its `UniqueID`) that is not ordered by time, so neither it nor a real push number dates a row on its own;
the one date a cache gives is the `created` time of the file on raidbots, whose
`https://www.raidbots.com/api/dbcache/verified` lists the newest 100 files across every version and does not page
back. The first stamps in `item_first_seen.json` are such sightings (#913).

A hotfix file need not hold every record up to its highest push, and two files at one push can differ, so a group's
`Hotfixes` stamp does not prove it took them all. The classes stamped 113904 lacked Wild Growth's coefficient from
push 113718 until a regeneration from a later file brought it in (#954). A hotfix the patch notes announce that no
row shows stays out of the store until a file carries it.

Every raidbots file up to push 114024 skips push 113722 (Stormstrike, Maelstrom Weapon, the imbue texts), which a
logged-in game's own `_forever_/Cache/ADB/enUS/DBCache.bin` holds. When an announced change is in no raidbots file,
read the local game's cache after a login, and regenerate from both: `--dbcache` repeats and combines the files.
`DB2TOOL_FLAGS` given on the `make` line replaces the makefile's `--basedir "$(WOW_DIR)"`, so a local-install run
names the install itself:

```
make db CLASSES=shaman SHARED=0 DB2TOOL_FLAGS="--basedir '<WoW install>' --dbcache <game DBCache.bin> --dbcache <raidbots DBCache.bin>"
```

One push can reach two files under different `UniqueID`s with different rows: raidbots held push 114344 with the
Balance rows from before the rework, the game's cache with the rework. Records of one push apply in file order, so
the last `--dbcache` wins; name the game's cache last, and check a renamed spell's `SpellName` row in the extracted
`wowsims.db` before trusting the run.

The game writes that file when it exits, so quit the game before reading it; while it runs, the new records sit in a
locked `DBCache.bin<pid>.tmp` beside it. A hotfix can also arrive under a push number below the committed stamp, as
113722 did under 114015, so compare the records of the two files as well as their highest push. A named file of an
older build than the install's is left out with no warning unless the run has `--carry-hotfixes`. With no `--dbcache`,
a local `make db` reads every `DBCache.bin` under the install and every `.bin` in `tools/db2tool/caches`.

The game's cache can reach a push past raidbots' newest, and the generators then refuse the Update Items runs
(`RequireCommittedHotfixes`) until raidbots publishes a file at that push. That check compares the stamp with
`BuildInfo.HotfixPush`, the highest push in the database. Once raidbots passes the stamp with a file that still skips
records the game's cache gave, the next Update Items run writes the items without them. The run merges itself when
the suites pass, and they fail only where a reverted row moves a `.results` line, so compare that run's item rows
with master's when it opens.

## Tables the generator does not ship

`wowsims.db` holds only the tables in `generator-settings.json`'s `Tables`; a name added there is extracted on every
run. Never re-extract into the working `wowsims.db` to read another table. A table missing from the build aborts the
run, and one the install lacks (`not found in local CASC indices`) comes from `db2tool --cdn --dbcache <DBCache.bin>`.
Reading another table once, what the tables hold and how a script reads them: `references/game-files-tables.md`.

## Traps

- `core.MinEffectItemLevel = 40` in `sim/core/item_effects.go` drops chance-on-hit items below item level 40 (Bloodpike),
  and the class suites' AllItems tests skip every item below it, hand-written effects included.
- `gen_db -gen=atlasloot` reads only the MoP fork's MoP files, so it writes 665 items over the 11,322 classic,
  TBC and Wrath items `atlasloot_db.json` holds, which a scrape of the classic AtlasLoot repository wrote. That
  repository is unchanged since May 2024; do not run the generator over the file until it reads those files
  again. A wrong value in its classic entries is fixed by hand, with the same edit in `db.json` and `db.bin`
  encoded from that `db.json`.
- An item's phase follows its sources (`InferPhases` in `tools/database/item_phases.go`), so a scrape or a
  regeneration that adds or removes a source can move phases in `db.json` with no phase rule changed. The phase reads
  every source the inputs give an item, the ones the picker hides included. A raid opens when its row in `raids` there
  is set open; the row holds its `Map` id and the factions whose reputation it gives.
- A test that assumes one build across every spell data group breaks once a partial update mixes the builds.
- `make buffs-proto` needs the compiled protos; on a fresh checkout run `make sim/core/proto/api.pb.go` first.
- A hotfix that turns an effect into an `A_DUMMY` with its value kept usually moves it into a server script, and
  `ParseEffects` then drops it without a word. When `.results` move after a regeneration, check the changed rows
  for one before taking the change as live; Missile Barrage's tick length is applied by hand for this reason.
- When a regeneration drops spells from the store, `make db`'s `gen_db` step panics with `spell N is not in the
  store`: it compiles the item registrations committed before the run, writes the new ones, then registers the old
  ones. Run `go run tools/database/gen_db/*.go -outDir=./assets -gen=db` again; the second run compiles the new files.
- A talent tree that gains or loses a talent needs the class's `TalentTreeSizes` changed by hand (`sim/warrior/warrior.go`
  holds the warrior's). Nothing checks it against the tree file. With the old sizes the talents string fills the wrong
  fields, and `gen_db`'s rotation agent panics on a talent given more points than its ladder holds. `gen_db` then skips
  the spec with only a `[rotation] spec skipped` line, and `db.json` loses that class's rotation spell icons. After a
  tree change, check that `gen_db` prints no such line.

## Keeping this skill true

The code is right where this skill and the code disagree; fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

A ruling, trap or workflow fact learned while using this skill is written down in the same change that uses it, where
`AGENTS.md` says: a comment at the code when one file owns the rule, this skill otherwise. A memory file is a pointer
to this skill, not a second copy.
