---
name: wowsims-spec-implementation
description: 'Use when picking up a WoWSims Forever "[Spec] Implement ..." tracking issue, porting a class or spec onto the spell data store and resolvers, or producing the talent and ability checklist for a spec that has no issue yet: deciding which game files content is actually live in Forever, working the checklist family by family, writing its SIML rotations and gear sets, keeping a long-running class branch merged with master, and proving the work with tests that can actually see it. Use it whenever the task names a class or spec to implement or port, even without the word "issue". Single spell, proc or consumable fixes outside a port are wowsims-spells.'
argument-hint: 'Name the spec and the issue number to work from.'
---

# Implementing a spec for Forever

Text written here follows `wowsims-conventions`. Read the router `wowsims-spells`, then the leaf each step
names. This skill is the part specific to a whole class: what belongs on the checklist, how to work it, and
how to know it is done.

## Where the checklist comes from

The checklists are datamined, not hand-written. The extract lives outside this repository (it is
tooling the sim never reads), so ask for its location rather than guessing a path. It writes one JSON per
class with `abilities`, `families`, `talents` and a `meta` block naming the game build and trait tree.

A family is an ability and all its ranks, keyed by its lowest rank's spell id. The checklist has one
box per family: Heroic Strike has nine ranks and one box.

## Deciding what is actually live

The Forever build carries Season of Discovery content that is not live. It is the biggest source of
wrong checklist entries. The spells are correctly extracted from the game files and simply not part of
the game being simulated. Compare the class against the SoD build by spell id (in both, SoD only,
Forever only). Drop the SoD-only ones. Check entries with no name and no description first. On the
warrior every one of them was SoD-only, together with a whole Runes tree of
`S03 - Tuning and Overrides Passive` entries.

`gen_spelldata` already leaves out the rune abilities an `Engrave <slot> - <rune>` spell grants and
nothing else teaches. The `// Not generated:` comment at the head of a class's
`spell_data_auto_gen.go` names them (`docs/spell_data/regenerating.md`). The issue's extract does not
filter them, so the comparison is still yours.

An ability is SoD-only when two things hold. An `Engrave` spell reaches it (effect 54, enchant, aura 332 or trigger). No
trainer row reaches it, directly or through a chain. Id range and skill line prove nothing. `AcquireMethod 0` alone is
not a trainer row. A live ability has a real learn level or a trait entry. Wowhead Forever's sources and stats on SoD-
and Classic-range items are inherited, not observed in Forever. So a page proves nothing. A new Forever id,
`envChange.status == "new"` or a Forever-range effect spell shows an item is live. Tooltip stats the game files do not
state stay unconfirmed.

## Traps in the checklist

- **A new low rank shifts every rank above it.** Forever's Slam gains a rank 1 (1240193). So every older
  Slam id sits one rank lower while keeping its id. Match on spell id, never on rank number.
- **Descriptions carry in-game colour codes.** Strip `|CFFFFFFFF` and `|R` and collapse whitespace, or
  the issue body renders as noise.
- **Name and id answer different questions.** A talent missing from another build's ids may exist there
  under another id. Before calling something new, check the other build's data. Do not infer it
  from what the sim registers.
- **An id is absent only when every table says so.** Check it against ItemSparse, Item, SpellName and
  SpellItemEnchantment together. Look for a rename. Known cases:
    - Curse of Agony and Curse of Doom are Bane of Agony and Bane of Doom.
    - Faerie Fire (Feral) folded into Faerie Fire.
    - Mangle is one Bear-only spell.
- **Counts in an issue body go stale.** Treat them as a starting point. Say what was filtered and
  why, so a re-run with different numbers is explainable.

## Working the checklist

Start from `sim/<class>/spell_data_auto_gen.go`. Take every number the game files state from it
instead of a literal. A literal that survives carries its reason on the line. Whether the class reads
rows by hand or through the resolvers decides the idiom (`wowsims-spell-store`
`## Hand reads and resolvers`). To move a class onto the resolvers, follow `docs/spell_data/porting.md`.
Its key steps are dumping the rows before touching a call site and isolating every .results move by
reverting one change. For a talent naming a weapon, and for the one hit, crit and haste rating, read
`wowsims-abilities-auras` `## A talent's modifiers`. It includes the weapon-bound talents of the classes
still to port. For a stub's form, and for when content is removed instead, read the silent no-op bullet of
`wowsims-review` step 2.

If the sim and the game files disagree, decide rather than assume
(`wowsims-spells` `## When a sim number disagrees with the game files`). Record the decision at the
call site. A preset rotation follows `wowsims-apl` `## Timing`. Judge its cast counts as
`## Presets` there says before you take its DPS.

## Rotations, gear sets and builds

A spec's presets are files under `ui/specs/<class>/<spec>/`. The hunter, the Balance druid and the Retribution and
Protection paladins write them in SIML, which `sim/siml/SPEC.md` describes. So do the Shadow priest and the
Elemental and Enhancement shamans. The Feral druids write their rotations and gear sets in SIML too. The other specs keep JSON until
their developers move them. `core.GetAplRotation` and `core.GetGearSet` read an `.apl.siml` or `.gear.siml` when one
is there and the JSON otherwise. To move a spec, print each JSON file with
`go run --tags=with_db ./cmd/wowsimcli siml print -kind apl|gear|siml -spec <field>`. Check it with `siml verify`.
Write the spec's `defaults.siml` as the hunter's is written. If a build turns item swap on, pass its swap set as the
`itemSwap` option of `PresetUtils.makePresetBuildFromSiml`. If it loads a swap set with item swap off, add the set and
`enableItemSwap: false` to the built preset's `settings.playerOptions`, since the helper drops `enableItemSwap`
(`HolyShockSettings` in `ui/specs/paladin/retribution/presets.ts`).
`enable_item_swap` is a `gear:` entry. A build that uses its gear set's file cannot write `gear:` again.

- `apls/<name>.apl.siml` holds a rotation. It opens with `siml 1` and `spec <field>`, the spec's field in the `spec`
  oneof of `Player` in `proto/api.proto`: `hunter`, `dps_warrior`, `enhancement_shaman`.
- `gear_sets/<name>.gear.siml` holds one slot row per item: `main_hand arcanite_reaper + weapon_crusader`.
- `builds/<name>.siml` holds a whole setup, or a preset build the
  site offers, which states only what it changes over `defaults.siml`. A `use` line takes a gear set or a rotation
  from its own file, by a path from the build's folder: `use "../gear_sets/p1.gear.siml"`.
- Rotations that share variables, defs or a group `use` one file that holds them, as the hunter's weave rotations use
  `apls/weave_common.apl.siml` (SPEC.md §9). Each rotation reads the shared file's defs and
  variables. It adds its own and can set a shared variable's value with `use … with`. A used file's prepull rows and
  groups join the rotation's too.
  `weave_common` brings the `"Weave"` group to both weave rotations. `apls/walk_in.apl.siml` brings the walk in
  to the turret and weave rotations. A rotation and a file it uses cannot
  both hold `prepull:` (`section-conflict`). So the pull sits in `apls/pull.apl.siml`. The turret rotation
  opens with Sniper Shot and writes its own.
- `defaults.siml` holds the setup the spec's page starts with, a whole setup in the same form.
  `spec.ts` reads it through `PresetUtils.specDefaultsFromSettings`. `wowsimcli siml sim` sims a rotation on it,
  with the preset build that uses the rotation loaded over it. `wowsimcli sim --infile` loads a preset build over it
  the same way. The file states what the page sets on top of the setup:
    - the race
    - `reaction_time 150ms 350ms`
    - `channel_clip_delay 100ms 250ms`, for a spec that channels
    - the rotation type (`apl: type auto` when the spec has no default rotation)
    - `in_front_of_target` and `tanks player1`, for a tank
    - `target_dummies 9`, for a healer

Every spell, aura, item and enchant is written by its name in the name table, `sim/siml/names.json`:
`cast mortal_strike`, `target.aura(sunder_armor).num_stacks`, `cast item.goblin_sapper_charge`. A spell or aura has
a name once the sim registers it. So register the spells first, then run `make siml-names` and commit
the table with them. A `qualified:` line in its report needs a repin. `wowsims-spells`, "Names in SIML files", has
how the table, repins and the repin record work. The site's Rotation tab writes a rotation with
**Export SIML**. `make vscode-apl` builds the editor extension, which completes the names the file's spec registers
(`tools/vscode-apl/README.md`). A name the table does not hold fails, with the names close to it:

```
$ go run --tags=with_db ./cmd/wowsimcli siml parse x.apl.siml
x.apl.siml:5:8 unknown-name no spell is named mortal_strik; did you mean mortal_strike?
x.apl.siml does not load
```

`presets.ts` imports each file through `tools/vite/siml.mts` as the JSON of its message: an `APLRotation`, an
`EquipmentSpec`, or an `IndividualSimSettings` for a build.

```ts
import DefaultApl from './apls/default.apl.siml';
import TestingBuildJson from './builds/testing.siml';
import PreBiSGearJson from './gear_sets/prebis.gear.siml';

export const ROTATION_PRESET_DEFAULT = PresetUtils.makePresetAPLRotation('Default', DefaultApl);
export const PreBiSGear = PresetUtils.makePresetGear('Pre-BiS', PreBiSGearJson);
export const TestingBuild = PresetUtils.makePresetBuildFromJSON('Testing', Spec.SpecEnhancementShaman, TestingBuildJson);
```

The Go suite reads the same files, for example `core.GetAplRotation("../../../ui/specs/warrior/dps/apls", "arms")`
and `core.GetGearSet("../../../ui/specs/warrior/dps/gear_sets", "p1_arms")`.

## Keeping the branch merged

A port lives on one branch while master moves under it. For store and database conflicts, read
`wowsims-db-pipeline` `## A database behind master`. For proto field numbers on a merge, read
`wowsims-core-mechanics` `## Protos`.

## Verifying

```
go test --tags=with_db ./sim/<class>/... -count=1
git status --porcelain -- '*.results'      # empty unless a number was meant to move
make spelldata-check                       # the generated files match the database (needs wowsims.db)
go run --tags=with_db ./cmd/wowsimcli siml fmt -check ui/specs/<class>   # each file reads and is in canonical form; -w writes it
```

`siml fmt -check` fails on a `.siml` file under `ui/specs` when the file:

- does not read cleanly
- is not in canonical form
- sits outside its class folder
- names a spell or aura its spec does not register

`go test --tags=with_db ./cmd/wowsimcli/...` runs it over every file under `ui/specs`. `./sim/...` includes
`sim/siml/gen`. Its `TestTableKeepsItsEntries` fails when a committed entry of the name table comes back changed,
and it logs the names it lacks. `make siml-names` adds them.

To know whether a suite can see the change, read `wowsims-testing` `## .results discipline`. The rest of proving
the work (the gates, `make update-tests`, where a test goes) is in that skill too. If the suite cannot see a
change, dump each constructed row against the literal it replaced, field by field. That check
finds the bugs.

**Run the `wowsims-review` pass over your own diff before committing**, ideally from a fresh agent. The pass covers:

- every number and hand-built config, against the game files and the tooltip
- the rules the game files cannot show
- every finding, verified before it is fixed

The PR body carries its "checked, not findings" and "hand numbers that stay" lists.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The "You changed → Update"
table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
