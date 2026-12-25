---
name: wowsims-spells
description: 'The map of the WoWSims Forever spell data skills. Use it when work touches game files data or the generators that write it and the owning skill is not yet clear: a spell, talent, aura, dot or proc built from its row, a consumable or item effect, an override, a regeneration, a rotation, a test, or deciding whether a sim number or the game files are wrong. Use it even when the task only says "fix this potion", "this talent is off" or "regenerate the DB", then load the skill it names.'
argument-hint: 'Describe the spell, talent, proc, consumable, item effect or generator task.'
---

# WoWSims Forever game files data

Text written here follows `wowsims-conventions`. This skill is the map: find the task under "Which skill" and load
that skill. The detail lives in `docs/spell_data/` (start at its README), `docs/consumables.md` and
`tools/spelldata/README.md`, which the subject skills route to.

## Where things live

| Path                | What it is                                                          |
| ------------------- | ------------------------------------------------------------------- |
| `sim/common/shared` | The builders that run consumables and item effects from their rows. |

## Which skill

| Task                                                                                            | Skill                                                             |
| ----------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| reading a rank, effect or value off the store, `go run ./tools/spelldata`, hand reads           | `wowsims-spell-store`                                             |
| a number looks wrong at rank N, or a value equals another rank's                                | `wowsims-spell-store` (its traps), then `wowsims-abilities-auras` |
| building an ability, aura, dot, talent, raid buff or debuff from its row                        | `wowsims-abilities-auras`                                         |
| a proc trigger, proc chance, ICD, charged buff, item or enchant proc, a measured rate           | `wowsims-procs`                                                   |
| a consumable, an item, set or enchant effect, a `db.json` entry, an item the request must carry | `wowsims-consumables-items`                                       |
| regenerating the store or the database, overrides, a database behind master, hotfixes           | `wowsims-db-pipeline`                                             |
| what core does around a cast: order, costs, scaling, targets, hooks, auras, hit tables, protos  | `wowsims-core-mechanics`                                          |
| a rotation, an APL value or action, a preset                                                    | `wowsims-apl`                                                     |
| the gates, `.results` files, where a test goes, printing a value at runtime                     | `wowsims-testing`                                                 |
| judging a diff, your own before a commit or someone else's pull request                         | `wowsims-review`                                                  |
| porting a whole class or working a `[Spec]` issue                                               | `wowsims-spec-implementation`                                     |
| naming a spell, aura, item or enchant in a `.siml` file, the SIML name table, `make siml-names` | `wowsims-siml`                                                    |

## Names in SIML files

When you run `make siml-names` (or `make siml`), registering a spell adds its name to the SIML name table,
`sim/siml/names.json`. Builds read the committed table and never regenerate it. So commit the table with the spell. The
rotations under `ui/specs` name spells and auras by this table. The generator writes the table from what the sim
registers. Each spell id and tag gets a name from its game name (Hunter's Mark is `hunters_mark`) and lists the specs
that register it. `TestTableKeepsItsEntries` in `sim/siml/gen` logs the names the table lacks. It fails only when a
committed entry comes back changed. `go test --tags=with_db ./sim/...` runs it. Deploy and release build from the
committed table. So a spell left out of it has no name on the site. It prints as a raw ref until the table is
regenerated and committed.

The table is append-only.

- A name keeps its spell id, tag and rank whatever the sim registers later. A regeneration changes only its spec lists
  (`registeredBy`, `icdOnlyBy`, `talentOnlyBy`) and its `uncastable` bit.
- A spell registered under another id or tag therefore gets a new name. The name has a qualifier because the old entry
  keeps the plain one (`sim/siml/SPEC.md` §7.4 lists them).
- The old name stays pinned. The generator reports it
  (`stale: warrior.spell.eye_for_an_eye is pinned to spell 9799; the sim registers spell 25997`). A rotation that still
  writes it fails the repository check, `siml fmt -check ui/specs`.
- A class spell whose plain name a shared entry already holds (a gear proc named after a class spell) gets a qualified
  name too. The class's files keep meaning the shared spell by the plain one. The generator reports it on a
  `qualified:` line. To give the class the plain name, run the generator with the `-repin` that line names, on the
  committed table. If `make siml-names` has written the new entry, run `git checkout sim/siml/names.json` first.
- `go run --tags=with_db ./sim/siml/cmd/simlnames -w -repin <class>.<namespace>.<name>` is the only way a name changes
  meaning. It names the entry again from what the sim registers now. It prints the old and new meaning and lists the
  `ui/specs` files that use the name. It adds a `<name>: was …, now …` line to the repin record,
  `sim/siml/gen/repinned.txt`. The record is committed with the table. Without `-w` it prints the table instead of
  writing it.
- The plain name of a spell goes to the one the builds register castable (`core.SpellFlagAPL`, what the site's rotation
  editor offers). A cast of a spell no build lets a rotation cast is a `not-castable` warning in the parser.
- On a pull request CI runs `go run ./sim/siml/cmd/simlnames -base HEAD^1`. It fails on any name of the base branch's
  table that means something else now. The exception is a name whose line the pull request adds to the record.
- If a spell is registered no more and `HEAD`'s table lacks its name, the generator drops the name it added on its next
  run. So work in progress leaves no name behind once it is undone.
- If a merge of master conflicts on the table, take master's (`git checkout --theirs sim/siml/names.json`) and run
  `make siml-names`. It adds the branch's names and writes every spec list again. If the branch repinned a name, run
  that `-repin` again. Master's table holds the old pin.

In a `.siml` file, the SIML language server shows a spell's row on a hover over its name. The server is
`wowsimcli siml lsp`, which `tools/vscode-apl` starts. `tools/spelldata -lsp` does the same in Go.

## When a sim number disagrees with the game files

The game files are a second opinion on every number the sim already had. Decide rather than assume, and when a
disagreement stays, say so at the call site.

- The sim is likely wrong when its value equals a different rank's or a sibling spell's, or breaks the
  die-sides ladder of the other ranks.
- The sim is likely right when the offset is uniform across unrelated abilities. That usually means the
  sim models something the game files' base excludes (a ranged-weapon component in every hunter cast
  time), not a run of slips. A coefficient read from another spell is not a disagreement either: a tick's
  coefficient belongs to the spell its description names.
- Where the game files and the tooltip disagree, the tooltip can win (Flurry's haste ladder against its buff's
  flat 30). The comment names the wording it came from. An in-game measurement beats both the game files and
  the tooltip. A rank whose value jumps against its sibling ranks may be a tooltip bug. So ask the owner before
  changing the sim to the game files.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The "You changed →
Update" table and the path check are in `references/maintenance.md`.

Write a ruling or trap down in the same change. Use a comment at the code when one file owns the rule, and its subject
skill otherwise.
