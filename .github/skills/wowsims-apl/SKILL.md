---
name: wowsims-apl
description: 'Use when a WoWSims Forever rotation (APL) misbehaves or changes: a preset line that never fires or fires every time it is ready, a cast skipped with no error, "does not know spell" or "No aura found" validations, a new or changed APL value or action in sim/core/apl_values_*.go or apl_actions_*.go and getting it into the rotation editor''s kind picker, a preset under ui/specs/<class>/<spec>/apls/ or its option groups, what a value reads at a hardcast end (Spell Is Casting, reaction time, stacks), Strict Multidot, Multiple CD Usages, Spell Expected DPET, a major cooldown waiting on the GCD, or hand-writing .apl.json with the JSON schema. Use it before trusting a class suite''s numbers after a preset edit. The order of a cast''s effects and procs is wowsims-core-mechanics; the rotation editor''s components and store are wowsims-ui; proving cast counts at runtime is wowsims-testing; judging a preset change is wowsims-review; reading a spell row is wowsims-spell-store; the map is wowsims-spells.'
---

# wowsims-apl

The rotation is an APL: a prepull list, a priority list and groups of actions with conditions. `sim/core/apl*.go`
parses it from `proto/apl.proto`. You edit it in the UI or as a preset file. This skill exists for one rule. A preset
reference the sim does not resolve fails silently in the class suites. So trust a preset edit only after you dump its
validations (§What fails silently). The rulings the code follows are in `references/rulings.md`. Text here follows
`wowsims-conventions`.

## Where things live

| Path                                     | What it is                                                                          |
| ---------------------------------------- | ----------------------------------------------------------------------------------- |
| `sim/core/apl.go`                        | parsing, the validations per line, `getStats`, the cast-end pass                    |
| `sim/core/apl_action.go`                 | the action switch, condition resolution and pruning                                 |
| `sim/core/apl_value.go`                  | the value switch, `APLValue` and `DefaultAPLValueImpl`                              |
| `sim/core/apl_helpers.go`                | `GetAPLSpell`, `GetAPLAura`, `GetAPLDot`: id lookups and their warnings             |
| `sim/core/apl_values_spell.go`           | spell values; `apl_values_aura.go`, `apl_values_dot.go` and the rest by topic       |
| `sim/core/apl_actions_casting.go`        | Cast Spell, Multidot, Strict Multidot, Autocast Other Cooldowns, range warning      |
| `sim/core/apl_action_group_reference.go` | Group Reference; `apl_actions_sequences.go`, `apl_actions_misc.go` likewise         |
| `sim/warlock/apl_values.go`              | class values and actions; `sim/druid/apl_values.go`, `sim/shaman/apl_values.go`     |
| `ui/features/apl/model/value_kinds.ts`   | the kind picker's value entries; `action_kinds.ts`, `action_id_sets.ts`             |
| `ui/specs/`                              | presets, in `apls/` or `builds/` per spec (§Presets)                                |
| `sim/core/test_utils.go`                 | `GetAplRotation` and `GetTestBuildFromJSON`, which load a preset into a class suite |

| You are…                                                         | Open                                                    |
| ---------------------------------------------------------------- | ------------------------------------------------------- |
| writing a line that reads the running cast                       | `docs/rotation.md` §Which lines need `Spell Is Casting` |
| deciding what the pick at the cast end reads, or `Is Hit Capped` | `references/rulings.md`                                 |
| hand-editing an `.apl.json` with completion                      | `tools/APL.md`                                          |
| changing the rotation editor's components or store               | `wowsims-ui`                                            |

## Values and actions

A value or action reaches the rotation and the kind picker in five places, all in one change:

1. A message and a oneof field in `proto/apl.proto`. Field numbers follow `wowsims-core-mechanics` §Protos.
2. A case in `newAPLValueWithContext` (`apl_value.go`) or `newAPLActionImpl` (`apl_action.go`). A class-only one goes in
   the class's `NewAPLValue` or `NewAPLAction`, which runs before core's switch.
3. The constructor in the topic file. It resolves ids through `rot.GetAPLSpell` or `rot.GetAPLAura`, which warn on a
   miss, and returns nil when they find nothing. A value's struct starts with its type marker (`APLBoolValue`,
   `APLIntValue`, `APLFloatValue`, `APLDurationValue`), which gives it `Type()`. After the marker, embed
   `DefaultAPLValueImpl`. A value in `sim/core` that reads one spell, aura, dot or sequence embeds `spellValue`,
   `auraValue`, `dotValue` or `sequenceValue` in its place. Never embed both, since each base already holds
   `DefaultAPLValueImpl`. The value implements the getter for its `Type()`. The other getters panic. Core's switch sets
   `Uuid`. A class `NewAPLValue` returns before it, so a class value passes `config.Uuid` along itself
   (`sim/shaman/apl_values.go`).
4. The entry in `valueKinds` or `actionKinds`: label, submenu, `includeIf` (prepull, spec) and fields. The mapped type
   fails `npm run type-check` without one. Only boolean, number and string fields put their label in the row
   (`INLINE_KINDS` in `ui/features/apl/components/FieldGroup/utils.ts`). A labelled enum or picker stacks its label
   above the input and breaks the row. So a value's enum field goes unlabelled and lets its options name it.
5. The label and tooltip keys in `assets/locales/en/translation.json`, which `ui/i18n/locale_keys.test.ts` checks.

- **Nothing forces step 2.** The switch's `default` returns nil with no warning, so a oneof without a case is dropped
  like an unresolved value.
- **A field reads its value through `coerceTo`** (`apl_values_operators.go`). It leaves out a computed value it cannot
  read as the field's type, such as yes/no as a duration or text as a number. It logs a "Cannot read" warning. Move,
  Move Duration, Wait, Wait Until and a prepull Do At then drop the line with a warning of their own.
- **An action with a value field implements `GetAPLValues` and `ReplaceAPLValues`.** Through the first, the sim
  finalizes its values and scans them for placeholders. The second is how a Group Reference fills them
  (`apl_action_group_reference.go`). Without them a placeholder there reads zero. Multiple CD Usages' offset and Energy
  Time To Target's energy are not inner values (`GetInnerValues`), so a placeholder there is neither found nor filled.
- **A group's variables override value variables only in the conditions of its own actions**, not in their values
  or inside a sequence (`reResolveVariableRefs`).
- **`Spell Is Known`, `Aura Is Known` and `Talent Is Known` fold to a constant at parse.** A constant false condition
  prunes the line, a constant true one is no condition (`newAPLAction`).
- **The kind picker lists the spells flagged `SpellFlagAPL`** and every aura with an ActionID that does not set
  `HideFromAPL` (`metadata` in `sim/core/unit.go`). In a hand-written row, name only a spell the picker lists, with
  the tag the picker gives. `GetAPLSpell` falls back to the unflagged spell with that id and tag, and the sim casts it.
  Heroic Strike, Cleave, Maul and Raptor Strike register two spells of one id, told apart by tag. One is the swing's
  own attack and the other is the press the rotation casts. A row naming the attack fires it on the spot, off the
  swing and the GCD. One example is `spellId: 20569` with no tag, where the press is tag 1. Such a row gives +57 % Fury
  DPS on three targets. SIML refuses such a name as "a spell no build lets a rotation cast".
- **A major cooldown a Cast Spell names leaves Autocast Other Cooldowns** (`removeFromMajorCooldowns`, `apl.go`),
  pruned lines included. Every other major cooldown, racials included, fires only through Autocast Other Cooldowns,
  whose Information validation lists them. A rotation without Autocast Other Cooldowns never casts them. One with
  `DisableAutocast` set (Innervate, a non-tank's defensive cooldown) goes only at a cooldown timing and is listed only
  when it has one. A hidden row is never built, so it names nothing (`apl.go`). If a rotation's only Recklessness row
  is a hidden `cast recklessness if false`, Autocast Other Cooldowns casts Recklessness as soon as it can. To keep a
  cooldown out of Autocast Other Cooldowns, name it in a visible row. A visible `cast recklessness if false` is pruned
  and still names it. Even when every reference to a group is hidden, the group's own rows are built and name their
  spells.
- **With the combat log on, a `Casting` line of a rotation cast ends with ` APL: <path>`.** The path joins segments with
  a spaced `>`. Every number is a 1-based config position that counts hidden rows. The segments are `prepull N`,
  `priority N`, `group G.N` and `step N`. In `group G.N`, G is the group's index in the rotation's groups and N is the
  action's index in it. `step N` is a step inside a Sequence or Strict Sequence. `assignEntryPaths`
  (`sim/core/apl_entry_path.go`) builds the paths, `aplEntrySuffix` (`sim/core/spell_queueing.go`) writes them and
  `parseAplEntryPath` (`ui/sim/proto/combat_log/apl_entry_path.ts`) reads them. Auto and Simple rotations, pets and
  targets log none. A queued spell and a next-swing attack carry the entry path of the press that queued them.

## Presets

- **One file serves the UI and the suite, in one of two layouts.** In the first, `<spec>/apls/<name>.apl.json`
  (`.apl.siml` for the specs on SIML) is imported by the spec's `presets.ts` and loaded by `core.GetAplRotation`
  (`sim/warrior/dps/dps_test.go`). In the second, `<spec>/builds/<name>.build.json` holds the rotation in
  `player.rotation`. It is passed to `makePresetAPLRotation` and loaded by `core.GetTestBuildFromJSON`
  (`sim/warlock/warlock_test.go`). Priest, elemental shaman and warlock use builds only, enhancement shaman both.
- **An option is a hidden group.** The priority list holds a Group Reference with `hide: true`, and the spec's
  `simpleRotation` finds it by group name and sets `hide` (`ui/specs/warrior/dps/spec.ts`). A group renamed in the JSON
  alone breaks its toggle without an error.
- **A suite runs a group's other state only through a copy that flips its `hide`**, as
  `armsWithoutStanceDanceRotation` does in `sim/warrior/dps/dps_test.go`. A state no suite runs never reaches the
  `.results`.
- **A line is written against the pick at the cast end** (`docs/rotation.md`). After an edit, dump the validations
  (below) and judge the preset's cast counts from a debug log, not from the line as written.
- **A rotation the owner hands over goes in as exported.** A review that finds a branch dead reports it and leaves it
  in, even when dropping it leaves the `.results` unchanged. The preset changes only when the owner agrees.

## What fails silently

The class suites run a rotation whatever its validations say. Each of these runs a different rotation from the one the
preset names:

- **An unknown spell.** A Cast Spell, Multidot or value on a spell the unit lacks logs "does not know spell".
  The line or value is dropped (`GetAPLSpell`). A `spellIsKnown` guard prunes the line, and the warning stays.
- **An aura under another ActionID.** An `auraIsActive` or `auraNumStacks` naming a spell id core registers under
  another ActionID logs "No aura found". The value is dropped. An `auraIsKnown` on such an id folds to false and
  the line never runs. An And drops that branch with a warning. No warning shows when a constant false branch decides
  it, such as an `auraIsKnown` guard on the same aura (`newValueAnd` in `sim/core/apl_values_operators.go`). An Or or a
  Not drops it silently, so an Or reads it as false. If a condition has nothing left, it reads true and the line runs
  every time it is ready. The line logs "Condition could not be resolved and will be treated as always true"
  (`sim/core/apl_action.go`).
- **A misspelled preset name in a suite.** `GetAplRotation` logs "no apl json file" and the suite runs no rotation
  (`GetTestBuildFromJSON` stops the run instead).
- **A prepull cast that fails before the pull.** The cast is dropped. The prepull line that ran last warns "failed to
  cast" with the reason, such as a GCD still running past the spell queue window. A hardcast that ends at 0 or
  later, and an action at 0, warn nowhere. Only `ComputeStats` runs the prepull to find it (`fakePrepull` in
  `sim/core/environment.go`). A suite builds its sim without that pass, so the warning shows in the dump below and
  never in a suite run.

**Dump the validations** before trusting a preset. Write a throwaway `_test.go` in the class package that does these
steps:

- Build the suite's player with `core.SinglePlayerRaidProto` and the rotation from the suite's loader
  (`core.GetAplRotation`, or the `Rotation` of `core.GetTestBuildFromJSON`'s config).
- Call `core.ComputeStats`.
- Print every `Validations` entry of `RotationStats`: `PrepullActions`, `PriorityList`, `Groups[i].Actions` and
  `UuidValidations`.

`bearAPLWarnings` in `sim/druid/feralbear/rotation_test.go` does the same. Run the test as `wowsims-testing` §The gates
says, then delete it.

**Count the presets before a check starts to warn.** A change to which checks warn reaches every shipped rotation, and
only the feral suites pin their validations. Add a throwaway line in the warning's path that appends the test binary
and the dropped value to a file. Run the `with_db` suites once over `./sim/...`. The file then lists every preset the
warning would reach. A warning on an Or that drops a branch reached the rogue and Protection warrior presets that way.
The branches were for another race's racial or an untaken talent.

## Timing

- **The pick at a hardcast end reads the running cast as landed.** `docs/rotation.md` §What the pick sees says what it
  sees and misses. The order the landing runs in is `wowsims-core-mechanics` §Cast order. `not(Spell Is Casting X)` on a
  line decides it after X lands. `docs/rotation.md` §Which lines need `Spell Is Casting` says when to use it.
- **A major cooldown's Cast Spell is ready only at a GCD-ready look** unless it is reactive or inside a sequence
  (`APLActionCastSpell.IsReady`). So an off-GCD cooldown can wait a GCD after its window opens. The first warrior major
  cooldown chance comes about 4.5 s into the fight (PR #653). A look in the last 400 ms of the GCD queues the next
  spell. That spell goes off 1 ns after the GCD ends. So the rotation always looks at the GCD's end when its next look
  would come later. Two cases give a later next look. One is a Move line, whose looks come every reaction time. The
  other is an event's look within a reaction time of the end (`DoNextAction` in `sim/core/apl.go`). That look reads the
  priority list as at any free GCD. The major cooldowns that are ready go. A spell it casts on the GCD, most often the
  queued one, drops the queued spell (`Spell.Cast`). If a rotation has a Move line or a unit moves, it keeps looking
  every reaction time after an instant it casts there (`looksThroughGCD`). It looks the same way after a queued one. A
  step a Sequence or Strict Sequence queues sets the next look past the step (`APLActionSequence.Execute`,
  `APLActionStrictSequence.GetNextAction`). So a major cooldown ready at that GCD's end waits for the next one.
- **A Strict Sequence starts only with the GCD within 400 ms and its first step ready**
  (`APLActionStrictSequence.IsReady` in `sim/core/apl_actions_sequences.go`, `MaxSpellQueueWindow`), then holds the
  rotation until its cast goes or its queued cast fires. If the next step is not ready once the hardcast has ended and
  the GCD is within 400 ms, the sequence ends. The pick then goes on down the list. A spender above it that is ready
  first keeps it from starting.
- **A Strict Sequence waits for a spell the pick queued after a hardcast from its own line or a line above it**
  (`belowQueuedPick`), even one queued for a cooldown that ends after the cast end. A Strict Sequence on a higher line
  starts in the cast-end pass when its first step is a major cooldown. Its later steps, on the GCD or off it, take the
  queued spell's place (`APLActionStrictSequence.GetNextAction`). An example is Presence of Mind with Arcane Wrath,
  which goes at a Pyroblast's cast end ahead of an Arcane Blast picked lower down (`docs/rotation.md`).
- **A channel's `until` clip is held when the next action would start the same channel again**, unless the channel line
  says `recast` (`shouldInterruptChannel` in `sim/core/apl.go`). The guard reads the rotation with the channel ended and
  its aura down, and it walks into group references. So a line gated on `not target.aura(x).is_active` or sitting in a
  group counts as that recast. A sequence's current step counts as that recast too. So do the next step of the strict
  sequence the channel runs in and a multidot of the spell. A `Spell Is Channeling` check on a cast line is always false
  when the line is read. The rotation reads no cast line while a channel runs, and the guard reads the channel as ended.
- **`Aura Is Inactive` with reaction time is the refresh check** for an aura the rotation keeps up:
  `not(Aura Is Active)` with reaction time reads a fresh landing as inactive and recasts (`APLValueAuraIsInactive`).
- **`Aura Num Stacks` with reaction time returns the previous stacks for a full reaction time after any change**, the
  player's own use included, so a stack-gated line can re-cast right after its own cast. Add an `Aura Is Active`
  check without reaction time (`APLValueAuraNumStacks`).
- **A prepull Do At is read once, when the rotation is built** (`newAPLRotation` in `sim/core/apl.go`). It is read at
  the start distance and before any prepull buff. So a `Spell Travel Time` there is the travel from the start distance,
  even when an earlier prepull action moves the character. The hardcast itself rounds to the millisecond
  (`sim/core/cast.go`) and `Spell Cast Time` does not. So a Do At built from it can be up to half a millisecond off the
  cast end. A cast that comes that early is queued for the cast end (`QueueSpell` in `sim/core/spell_queueing.go`). So
  an action timed at a cast end still goes after the cast lands. If a Do At reads the encounter (`Current Time`, a
  unit's health), it has no sim to read then. The line is left out with a warning that names the panic (`prepullTime`).
- **The earliest prepull line the rotation keeps starts the prepull, even when it casts nothing**
  (`PrepullStartTime` in `sim/core/environment.go`), and mana regen counts from that start (`sim/core/mana.go`). A
  cast of a spell the character does not know drops its own line. But a group reference line stays when every cast in
  the group drops. Give such a line an `if spell(x).is_known`. A prepull hardcast whose GCD outlasts its cast, as Read
  Leyline's does, blocks the next prepull cast with no validation warning. So time that cast after the GCD
  (`spell(x).gcd_hasted_duration`).
- **A rotation with a Move line looks every reaction time through the GCD**, not once at its end
  (`hasMove` in `sim/core/apl.go`). Change Target costs nothing and has no GCD. So every Change Target line whose
  condition holds fires again on each look. A multi-target APL cycled targets 20 to 40 times a second (PR #734). Gate a
  Change Target on what the new target needs, such as a DoT the current target already has and some target lacks.
  A Change Target to the current target is not ready (`APLActionChangeTarget.IsReady`).
- **The current target is always an enemy.** Change Target to a friend warns and drops its line, and with no unit set it
  means the current target (`newActionChangeTarget`). A heal or buff names its friend on its own cast line.
  Only a spell with a healing proc mask, or with `SpellFlagHelpful` and no spell damage mask, is cast on a friend. Any
  other spell uses the current target there and warns (`CastTarget` in `sim/core/apl_actions_casting.go`).
- **`GCD Is Ready` is true from 400 ms before the GCD ends** (`MaxSpellQueueWindow`, `APLValueGCDIsReady`), so a
  line gated on it fires on every look in that window. `GCD Time To Ready` ≤ `0ms` holds only at the GCD's end.
- **`Is Execute Phase` takes a target**, the current target when none is set (`sim/core/apl_values_encounter.go`). An
  enemy has no health bar, so `Current Health` and `Current Health %` on one warn and do not resolve. Fights are
  time-based: a fight lasts its rolled duration, and every target of a plain encounter crosses 35% and 20% at the
  encounter's execute proportions. A plan's boss and adds each cross them at their own times. The 25% phase between
  them has no APL threshold. Item code reads it.
- **Multidot and Strict Multidot count active targets**: a disabled or dead target is skipped, so `max_dots` dots the
  first targets still up (`sim/core/apl_actions_casting.go`).

## Encounter values

The values that read an encounter plan are in `sim/core/apl_values_targets.go`, `apl_values_plan.go` and
`apl_values_encounter.go`: `Target Is Active`, `Time Until Target Active` and `Time Until Target Dies` (each takes an enemy target and warns on
a unit that is not one), `Num Active Adds`, `Time Until Next Move`, `Next Move Duration`, `Amp Is Active` and
`Time Until Amp` (by damage amp type), and four values by a boss ability's exact event name: `Boss Ability Is Active`
(only a window kind: Thrash, Swing Timing, Pulse), `Time Until Boss Ability`, `Boss Ability Cast Time Remaining` (the
hardcast of a Spell Hit or a Boss Pulse or Area Hit. A name with none of them whose cast time is above 0 reads a
constant 0 with a warning) and `Boss Ability Is Known`, which does not warn when false. The other three warn on an
unknown name and are left out. Each takes an optional unit: empty reads the abilities of the name on every unit, a
set unit only those whose target it is (a fixed target picked when the rotation is built, a current, previous or next
target resolved at each read), and an Environment Pulse or Area Hit, which comes from no target, never matches a set
unit, while a Boss one matches its target. With no unit or a fixed target,
`Is Known` folds to a constant like `Spell Is Known`. With a current, previous or next target it reads at each
evaluation, and folds to false when no target has an ability of the name. An ability construction skipped (its
construct note says why) is never active, never next, never casts and is not known, though its name draws no
unknown-name warning. Without a plan the times are never, and `Next Move Duration` is 0.

## Traps

- **An external buff copy registers as tag -1** (`actionID` in `sim/core/buffs/meta.go`). The raid's Battle Shout is
  11551 tag -1 at state 1 and 25289 tag -1 at states 2 and 3. The player's own copy of each rank is tag 0. Berserking
  is 20554 untagged (`sim/core/racials.go`).
- **A talent gate reads `Talent Is Known`**, which holds for the rank or higher (`sim/core/apl_values_talent.go`). An
  `auraIsKnown` on a talent id finds an aura only where the class registers a `core.MakePermanent` marker aura tagged
  with the points.
- **Recklessness needs Berserker Stance** (ShapeshiftMask bit 18): Arms casts it only with the Stance Dance group on.
  The dps suite never un-hides the Recklessness group, so the `.results` never show it (PR #653).
- **A stance swap and its ability go as one Strict Sequence.** The Fury and Arms presets put the Battle Stance swap
  and Overpower or Rend in one Strict Sequence directly above the plain cast.
    - The sequence checks the stance cooldown with `Spell Time To Ready <= 0s`. A Cast Spell queues a spell whose own
      cooldown ends within 400 ms (`Spell.CanQueue` in `sim/core/spell_queueing.go`). So `Spell Is Ready` would let a
      queued swap fire without its condition.
    - The sequence checks the ability's cooldown the same way, and the rage. For Overpower it checks that the proc
      outlasts the GCD (`Aura Remaining Time` above `GCD Time To Ready`).
    - Swapping at the GCD drops the rage gained since a mid-GCD swap would have fired, about half a percent of DPS.
    - Checking the spenders above Rend costs more DPS than the swaps it saves, and Fury keeps Overpower Weaving above
      Execute, Bloodthirst and Whirlwind (PR #732).
    - On one target in the execute phase, Fury casts Overpower and Spearing Strike only while rage is below Execute's
      cost (`Execute: Goes First`). `Overpower: Can Cast` reads the check, so `Battle Stance: Wanted` turns false too
      and the warrior swaps back. It casts no Reckless Swings there, which would take a GCD from Execute.
    - Fury's swaps for Overpower, Rend and Spearing Strike stop at 35 rage, the rage Heroic Strike starts at. Tactical
      Mastery keeps 25 through the swap, and rage above 35 does more in Berserker Stance.
    - Fury never swaps to refresh a running Rend. Outside the execute phase it casts Rend again in Battle Stance at
      5 ticks or less (`Rend: Can Cast`). `Battle Stance: Wanted` holds the stance for that cast while rage is 10 or
      more.
    - The cap sits on the swap only (`Battle Stance: Swap Ready`), since in Battle Stance the casts lose nothing.
    - Arms' Stance Dance stays in Battle Stance like the plain Arms rotation. It swaps to Berserker Stance only for
      Recklessness and, on two or more targets, for Whirlwind. On two or three targets the Whirlwind swap goes ahead
      of Slam and Mortal Strike at 15 to 40 rage. At any other rage it waits until no line above it is ready. On four
      or more targets it goes at any rage.
    - Arms swaps back for Rend, and for Overpower at 30 rage or less. Once Whirlwind is on cooldown and no line above
      the swap is ready, it swaps back at any rage. On one target any Whirlwind dance loses DPS, so it plays the plain
      rotation there.
    - A dance based in Berserker Stance loses Overpower and Mortal Strike to the rage every swap drops. Spearing
      Strike costs no rage and gives 15.
    - `Delay Check` reads Whirlwind's cooldown only on two or more targets. On one, Whirlwind never goes, its cooldown
      never runs, and a check that waits on it never lets Hamstring go or Battle Shout refresh.
    - Fury and Arms have Battle Shout directly above Execute, with `Delay Check`. Below Hamstring it comes late or not
      at all on one target, since Hamstring takes nearly every free GCD. Below Execute it never goes in the execute
      phase. In Fury's execute phase `Delay Check` still holds it back in most fights.
    - The sim recasts a warrior's own running shout only in its last 3 s (`ShoutExpirationThreshold`). In the last 30 s
      of an Arms fight on one target the recast costs more than it gives, and Fury keeps the same rule.
- **`Selected Potion` reads every potion slot unless its Slot is set** (`sim/core/apl_values_consumables.go`). If a
  line treats one slot's potion differently, it reads that slot. The Fury and Arms presets read each placeholder's own
  slot (`Resource Potion: Rage`, `Offensive Potion: Rage`). So a rage potion picked as the offensive potion follows the
  Resource Potion line's rage check. An offensive potion beside a rage potion in another slot still aligns with the
  cooldowns.
- **A warrior explosive the Engineering group does not list goes through Autocast Other Cooldowns.** An explosive is
  a major cooldown, and every warrior preset runs Autocast Other Cooldowns. Autocast throws it just
  after a GCD starts (`getFirstReadyMCD` in `sim/core/major_cooldown.go`). A Cast Spell line throws it at a GCD-ready
  look (§Timing). So the line's hardcast holds back the next ability.
- **Cast All Stat Buff Cooldowns casts only a major cooldown whose `BuffAura` raises one of its stats**
  (`GetMatchingStatBuffSpells` in `sim/core/major_cooldown.go`). An on-use that marks the target, such as Blackhand's
  Breadth (13965), registers no buff. So in a rotation without Autocast Other Cooldowns it fires only from a Cast Spell
  line naming its item id. `Multiple CD Usages` cannot time it either. A target spell with no `RelatedSelfBuff` logs
  "does not have a related self buff", and the value is dropped.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that re-derive
each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
