# State: one Zustand store per page

**Source of truth:** `ui/sim/state/sim_store.ts` for the shape, `ui/sim/state/subscriptions.ts` for the read side,
`ui/sim/state/batch.ts` for gating, `ui/sim/hooks/` for the React reads. `ui/sim/state/README.md` is the long-form
companion. Print the slice list from the code:

```
sed -n '/^export interface SimState {/,/^}/p' ui/sim/state/sim_store.ts
```

There is one store per page, `Sim.store`, built by `createSimStore()` and wrapped in `subscribeWithSelector`. It needs
no browser (see the `no-restricted-globals` ban in `layers.md`), which is what lets `ui/sim/sim.test.ts` build a `Sim`
against an in-memory `Env`.

## Contents

- Slices and who owns them
- The write path
- The read path
- Reading the store from React
- Bindings: `useInput`, hide/restore, kept selections, text fields, lists
- The dominant defect: reading state you did not subscribe to
- State vs events
- Writes that need a specific shape
- Adding a field
- Player lifetime

## Slices and who owns them

| Slice                   | Owner facade                       | Contents                                                                                                                |
| ----------------------- | ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `ui`                    | `Sim`                              | show\* flags, language, `wasmConcurrency`: presentation                                                                 |
| `sim`                   | `Sim`                              | iterations, precision settings, phase, faction, `fixedRngSeed`, filters, `lastUsedRngSeed(+version)`, `metadataVersion` |
| `encounter`             | `Encounter`                        | duration, execute proportions, `targets` (replace-on-write)                                                             |
| `raid`                  | `Raid` / `Party`                   | buffs, debuffs, tanks, targetDummies, numActiveParties, `partyBuffs[5]`, `composition[5][5]`                            |
| `players[storeKey]`     | `Player` / `ItemSwapSettings`      | the values, as `PlayerSlice`, plus a per-field version counter `v` keyed by `PLAYER_FIELDS`                             |
| `reforge[storeKey]`     | `ReforgeSettings`                  | gear-optimizer settings (`REFORGE_FIELDS`) and counters                                                                 |
| `statWeights[storeKey]` | `StatWeightActionSettings`         | excluded stats, EP precision settings and a counter                                                                     |
| `statSweep[storeKey]`   | `StatSweepSettings`                | the stat sweep's stats, range, step, plotted metric and precision settings, and a counter                               |
| `bulk[storeKey]`        | `ui/sim/settings/bulk_settings.ts` | the batch's items, picker groups, limits, run flags and results, plus `v: { settings, items }`                          |
| `runs`                  | `SimRuns` (`ui/sim/sim_runs.ts`)   | `{ isRunning, isAborting }` per `SimRunKind`: one user-visible operation, not one worker request                        |

`runs` is keyed by `SimRunKind` and written only through `patchRun`. A bulk sim issues many worker requests under one
progress bar and one stop button (see `wowsims-bulk-sim`), which is why the unit is the operation.

Some state stays on the classes on purpose:

- The Party↔Player object graph. The store's `composition` is the notification source.
- `aplRotation`, which the `rotation` counter tracks.
- Caches and server-derived metadata objects.

## The write path

A facade setter is `setX(value)`: it guards equality, then writes once through one of the writers in `sim_store.ts`:

- `patchSlice(store, 'sim', patch)` for the unkeyed slices
- `patchKeyed(store, 'players', key, patch, bumps)` for the per-entity slices, with `seedKeyed` / `deleteKeyed` for
  lifetime
- `patchRun(store, kind, patch)` for `runs`

One logical change is one `setState`: the value and its counter bump go in the same write, so a subscriber sees it once.
A value that must notify even when the new value compares equal bumps a version counter. These are `epWeights`,
`epRatios`, `currentStats`, `rotation`, `itemSwap`, `lastUsedRngSeed` and the reforge and stat-weight counters. Bump the
counter rather than content-hashing a value to force a notification. Lint enforces that features do not import the
writers. They go through a facade.

## The read path

Subscribe through the helpers in `ui/sim/state/subscriptions.ts`, which come in two kinds:

- field level: `subscribePlayerField(player, 'gear')`, `subscribeSimField`, `subscribeUiField`,
  `subscribeEncounterField`, `subscribeRaidField`, `subscribeBulkField`, `subscribeRunState(sim, kind)`, …
- aggregate level: `subscribePlayerChange`, `subscribeEncounterChange`, `subscribeSimChange`, `subscribeStatsInputs`, …

`subscribeAll([...])` folds several selector sources into one tuple selector, so a write or batch that touches all of
them notifies once. List the current set with `/usr/bin/grep -n "^export function" ui/sim/state/subscriptions.ts`.

Every helper is batch-gated through `subscribeGated` (`ui/sim/state/batch.ts`): inside `batch(() => …)` a subscriber
is deferred and fires once at the end with the final state. An error thrown inside `batch()` is logged, not propagated,
and pending listeners still flush.

Aggregates leave out server-derived state on purpose: `PLAYER_CHANGE_FIELDS` drops `currentStats`, and `simSettingsKey`
drops the rng seed and metadata counters. Including them makes the stat recomputation re-trigger itself, a loop that
looks like a perf bug.

## Reading the store from React

Picking the wrong read is the most common defect here (see "The dominant defect" below). In order of preference:

**A plain selector.** `usePlayerStore('gear')`, `useSimStore('phase')`, `useUiStore('showEPValues')`,
`useEncounterStore('targets')` in `ui/sim/hooks/`. `PlayerSlice` holds the real values as stable references and
`patchKeyed` replaces one only on a real
change, so Zustand's identity check is the whole subscription. `usePlayerStore` is typed on `keyof PlayerSlice`, not
on `PlayerField`. `PlayerField` is the version-counter list (`PLAYER_FIELDS`). It carries `rotation`, `itemSwap` and
`epRefStat` (no value in the slice) and omits the values those stand for. Use the slice for a value and the counter for
a notification. There is one player per page, read from `usePlayer()`.

**Store fields named as data.** `StoreField` (`ui/sim/hooks/useStoreField.ts`) is a bare player field or a scoped one
(`sim:` `ui:` `encounter:` `raid:` `reforge:` `bulk:` `statWeights:`). `useStoreField(field | [fields])` resolves it
against the host from context and folds an array into one `subscribeAll`, memoised on the names. Pass the result to
`useStoreSubscribe(useStoreField([...]), read)` when a component reads a facade method. `ConsumesPicker` does this
with `CONSUMABLE_ORDER_FIELDS`. A component that reads several of them in its render body, such as a picker's `showWhen`,
calls `useRedrawOn([...])` (`ui/sim/hooks/useRedrawOn.ts`), which renders it again on every notification of those fields.
Prefer a named field to a hand-built `subscribeAll([...])` in a render body: that builds a new source each render, and
`useStoreSubscribe` re-subscribes whenever the source identity changes. A named field is also greppable and cannot
capture the wrong object.

**The encounter plan** is the store field `encounter:plan` (`ui/sim/raid/encounter.ts`: `getPlan`, `setPlan`,
`hasPlan`), saved in the encounter proto only when it holds an event. The plan points at targets by index, so
`setTargets` runs `remapPlanTargets`, which follows each old target object to its new position and sends a removed
target's events to -1, where `validatePlan` flags them (an Environment Pulse or Area hit, `isEnvironmentArea` in
`lanes.ts`, ignores its target index, so its -1 goes unflagged, while every other ability is flagged). `removeEvent`
does the same for the waves an amp or an enemy move names. The planner dialog is `ui/features/encounter-planner/components/EncounterPlanner/` over the model in
`ui/features/encounter-planner/model/` (`lanes.ts`, `time.ts`, `validate.ts`), which has no DOM and no React. Where an
ability's bar sits sets its source, so the panel has no Source picker: an Environment Pulse or Area hit sits in the
Events section's Abilities lane, which offers only those two kinds, and every other ability, a Boss Pulse or Area hit
included, sits on its target's row, where a switch to an area kind makes it that target's cast (`withAbilityKind`).

**The encounter name** (`encounter:name`) and the mark `encounter:myEncounter` tie the encounter to My encounters, the
encounters the player built in the planner, in a per-spec `useSavedData` slot keyed by name
(`ui/features/encounter/hooks/useMyEncounters.ts`). `loadEncounter` (`ui/features/encounter/model/encounter_list.ts`)
marks an entry of My encounters and clears the mark for anything else, and storing an entry from the planner sets it. The
Saved Encounters panel saves an encounter without it, so a preset or a saved encounter never loads marked. The mark is
in the encounter proto, so the autosave keeps it through a reload, and `withoutMyEncounter`
(`ui/sim/state/my_encounter_sharing.ts`) drops it from every export and import, so an imported encounter under an entry's
name reads as imported, and its Save adds a new entry under a free name.

The three encounter pickers share `useEncounterChoice` (`ui/features/encounter/hooks/useEncounterChoice.ts`). They are
the sidebar's `SimEncounterPicker` and the `ConnectedEncounterChoice` of the Settings tab and the planner's header.
Each lists the spec's presets, My encounters and the saved encounters under their headings. The database's preset
encounters are not in them. `encounterPick` decides which entry the live encounter is:

- A marked encounter is the entry of its name. It reads "(edited)" once it differs from what the planner stored.
- Any other encounter is the first preset or saved encounter it sims the same as (`isLoadedEncounter`).
- A named encounter with no match shows its name, with "(imported)" when an entry has that name.

The planner's draft takes up the plan of an encounter picked there. A picked entry of My encounters is the one Save
updates, in a planner started from the + too. A preset or a saved encounter is no entry, so Save adds it as a new one
when it has a name or a plan, as it does any encounter. A fight with a plan (`hasPlan()` in `ui/sim/raid/encounter.ts`: an event
in any lane) has its execute proportions in the planner's header only, and the Encounter panel shows them for a
simple fight.

`StoreField` has two aggregates, `'player:*'` and `'encounter:*'`, which re-render a component on every write to the
slice. Use one only when nothing narrower works, and keep their number from growing:

```
/usr/bin/grep -rn "player:\*\|encounter:\*" --include=*.ts --include=*.tsx ui/ | /usr/bin/grep -v "useStoreField.ts\|\.test\."
```

**`useStoreSubscribe(source, read)`** (`ui/sim/hooks/useStoreSubscribe.ts`) for any other source: an APL row, a facade
with its own `.subscribe`, an `Emitter`. `useSyncExternalStore` loops on a fresh object from `getSnapshot`, and most
model getters return one. So the hook caches the snapshot and re-reads only on a notification or a new source. A `read`
may touch only live model state. A prop or component state it captures is answered one notification late, for good. A
value keyed by a prop belongs in the render body or in a plain selector. The before-init form is
`useReadyStoreSubscribe(source, read, ready)` (`ui/sim/hooks/useReadyStoreSubscribe.ts`). It folds `ready` into the
subscription's identity. `getSnapshot` runs on the first render. Without `ready` in the identity, it would cache a
`null` forever.

**Context reads, not subscriptions.** `useSpecConfig()`, `useSpecPresets()`, `useSimHost()`, `usePlayer()`, `useSim()`
and the nullable `useOptionalSimHost()` (`ui/sim/context/SimHostContext.tsx`). The spec declaration is built once and
never replaced, so these re-render nothing. A reactive value read through one is right on mount and stale afterwards.

Composite hooks already exist: `useTalents()` (`ui/features/talents/hooks/useTalents.ts`) and
`useAplRotation(select)` (`ui/sim/hooks/useAplRotation.ts`), which keys on the `rotation` counter because the rotation
has no value in the store.

Outside React, cache a derived value with `memoLast()` (`ui/sim/utils/misc.ts`), a one-entry memo that recomputes when
one of its dependencies changes identity. Use it instead of a hand-written "recompute when these change" cache. The
consumables order and the stat-filter model use it.

## Bindings: `useInput`, hide/restore, kept selections, text fields, lists

`ui/features/inputs/` is the one place a kit picker meets the store. An `InputConfig` (`ui/features/inputs/input.ts`)
goes to a `Connected*` adapter (`ui/features/inputs/components/`), which calls `useInput`
(`ui/features/inputs/hooks/useInput.ts`) and hands the kit picker plain `value` / `onChange`. A config names its source
with `storeField` (preferred, resolved by `useStoreField`) or `storeSubscribe`. The `StoreBinding` type requires one,
and `storeSubscribe` wins when both are set. Omit both for an input its parent re-syncs (the nested APL pickers) or a
UI-local toggle. `useInput` then notifies itself after `setValue`.

`useInput` returns `{ value, setValue, hidden, disabled, revision }`. `revision` increments on every notification,
including ones that leave the value unchanged, so it is not a change counter. Its reader is `useHideZeroRestore`
(`ui/features/inputs/hooks/useHideZeroRestore.ts`). The hook uses it to tell a real notification from construction and
a StrictMode replay. It does so before it zeroes a hidden input or restores a shown one. The stored value comes back
only onto a source that still reads as zeroed, so a value set while hidden (a loaded build) is kept.
`useIconField` and `useIconEnumField` (same folder) call it, for the rows of
`ui/features/settings/components/OptionRows/`. The enum hook also passes `onSettled` to reset a value whose option its
`showWhen` hides. A user pick calls `clearStored()` first.

The restore reads the source through `getValue`. So it cannot bring back a pick on a picker whose `getValue` turns a
stored zero into a default. The zeroed source reads as that default, and the pick put aside is dropped. Give such an
icon-enum config `keepWhenHidden: true` (`ui/features/inputs/icon_enum_picker_config.ts`). The picker then leaves its
value alone while hidden. The exception is the `onSettled` reset of a value whose option is hidden. So whatever reads
the field has to ignore it then. The Retribution paladin's `seal` and `uwTwist` pickers do this
(`ui/specs/paladin/retribution/inputs.ts`).

**Values that change with the model.** An icon-enum config's `values` may be an array or `(obj) => Array`.
`iconEnumValues` (`ui/features/inputs/icon_input_values.ts`) resolves it on every render. The consumables follow their
EP order (`orderedByEp`, `consumableOrderOf`) this way: the component that draws their fields subscribes to
`CONSUMABLE_ORDER_FIELDS`, and each field reads the order as it renders.

**Choice options that change.** A Base UI select writes the option it mounted with back when its list gets shorter
than the picked position. `ChoiceField` drops that write, so a field whose options depend on the model needs no `key`.

**Kept selections.** The icon and icon-enum configs and the groups of `ui/features/settings/model/stat_options.ts`
implement `KeptInput.keptBy(obj, value)` (`ui/features/inputs/input.ts`). It is true when a filter hides a selection
that stays offered because it is selected.
The filter is the stat filter, a consumable's minimum level, or the food picker hiding a food when it offers an upgrade
to it. The row turns that into the kit's single `keptTooltip` prop through `keptTooltipOf`. Present means kept.
`IconSwatch` (`ui/ui-kit/IconSwatch/IconSwatch.tsx`) owns the dimmed swatch, the corner badge with the tooltip, and
the `data-kept` attribute on the swatch box. `valuePicked` and `inputPicked` (`ui/features/inputs/icon_input_values.ts`)
answer whether a value or an input holds a pick. The rows derive the kept tooltip, the active input and `showWhen` in
the render body, not inside a `useStoreSubscribe` read. The stat filter hands in a new config when its stats change. A
read cached in the snapshot would answer from the old config.

**Overwritten selections.** The icon and icon-enum configs may implement `OverwrittenInput.overwritten(obj, value)`
(`ui/features/inputs/input.ts`). It returns `{ tooltip, partly }` while another selection overwrites this one or the
encounter takes none of it. `partly` is true while the selection still adds something. It returns undefined otherwise.
The rows pass their pick's `overwrittenOf` into the kit's `overwrittenTooltip` and `overwrittenPartly` props.

The open list of a `ChoiceRow` with `detail` also shows the tooltip as text. It follows each option that has no detail of
its own, such as a stun explosive. The list of a `CategoryRow`, a stat's elixirs and scrolls, has a line under each
option that names what it would lose. That line comes from `besideOtherPicks`, not from the option's `overwrittenOf`: a
pick in the field clears the field's other picks, so those do not count.

`IconSwatch` shows a corner badge of its own with the tooltip. Unless the selection is overwritten only partly, it also
dims the swatch the way it dims a kept one. The swatch box then carries a `data-overwritten` attribute. The selection
stays a pick the player can clear. The consumables picker sets it on:

- the elixir and scroll picks (`overwrittenTooltips` in `ui/features/settings/model/consumables.ts`)
- the miscellaneous toggles that count with the elixirs (`overwrittenTooltips` in
  `ui/features/settings/model/consumables.ts`)
- the explosive inputs for a stun explosive against a stun-immune target (`stunImmuneOf`, which reads the encounter's
  targets)

The rows read it in the render body, like the kept tooltip, so they follow every notification of the fields the
input subscribes to.

**Text fields.** `TextField` (`ui/ui-kit/TextField/TextField.tsx`) and its presets hold an uncommitted edit in
`useDraft` (`ui/ui-kit/hooks/useDraft.ts`). The draft is keyed on the formatted display string. So a same-value write
or a `revision` bump keeps a mid-edit draft. Every connected text field uses the default `commit="blur"`. With it the
fields commit through `useCommitChange` (`ui/ui-kit/hooks/useCommitChange.ts`) on the native `change` event (blur after
an edit, or Enter). So typing writes nothing to the store until the edit is committed. `SearchField` commits per
keystroke or when typing pauses, and `ChoiceField` (`ui/ui-kit/ChoiceField/ChoiceField.tsx`) on selection.

**Lists.** `useListItems` (`ui/features/inputs/hooks/useListItems.ts`) binds an array field. `create`, `append`,
`remove`, `copy`, `move` and each row's `itemConfig` write one fresh array through `config.setValue`. They never mutate
the array they read. Rows find their item by key (`ui/features/inputs/list_ids.ts`), so a row keeps its item through a
reorder and through a source that returns clones. The caller renders the array on the kit `Tree` (`ui/ui-kit/Tree/`)
and wires `move` to `sortable.onMove`.

## The dominant defect: reading state you did not subscribe to

A component subscribes to the fields it obviously uses, then calls a facade method that reads a field it did not name.
The render is right on mount and silently stale afterwards, with no error, warning or failing test.

The shape to look for is a component calling `player.hasProfession(...)` while subscribing only to `gear`. The method
decides whether a profession-only enchant is offered. A call inside a `useMemo(…, [player, item])` with no profession
subscription in the file has the same shape. Toggling the profession leaves the list stale until some other
re-render. The fix is to subscribe to what the method reads, here `profession1` and `profession2`. Naming fields at the
subscription site (`storeField`, `useStoreField`) puts the read set in one greppable place. That is the practical
reason for the preference order above.

No lint finds these: the dependency is only visible by following the call into `ui/sim/player/player.ts`. When you add
a facade call to a component, audit what that method reads.

`react-hooks/exhaustive-deps` gets the inverse case backwards. The `itemsToDisplay` memo in
`ui/features/gear/components/SelectorModal/ItemList.tsx` lists `filters` although its body never names it, because
`player.filterItemData` reads `sim.getFilters()` inside. The comment beside it says so. Treat a dependency the lint
calls unnecessary like a missing one: read the callee before deleting it.

## State vs events

- A value in the store changed: a store subscription. Class-side values (`aplRotation`, item swap, rng seed, reforge
  and stat-weight settings) are tracked by version counters. Bump the counter on every write that should notify.
- Something happened (a sim result, a crash, a reference set, progress): an `Emitter<T>` from
  `ui/sim/state/events.ts`. `on` returns an unsubscribe function and `emit` fires synchronously, with no batching or
  dedup. Keep these out of the store. The store would turn an event into a value that a late subscriber reads as
  current.

`Emitter.on` is an arrow property, so `storeSubscribe: () => this.changeEmitter.on` is valid.

## Writes that need a specific shape

**Rotation.** `player.modifyAplRotation(r => …)` mutates and then bumps the `rotation` counter, as
`player.touchRotation()` does. The APL pickers hold
references into the rotation tree, so they mutate in place and call `touchRotation()` themselves. A missed
`touchRotation()` leaves every reader stale, with no error.

**Targets.** `encounter.modifyTarget(i, draft => …)` hands the callback a clone and writes a new targets array. Mutate
only the draft: re-reading state inside the callback returns the old object and the edit disappears.

## Adding a field

1. Add it to its slice with a default in `sim_store.ts`. A player field also goes into `PLAYER_FIELDS` (the counters
   derive from that list), a reforge field into `REFORGE_FIELDS`.
2. Let the facade getter read the store. Give the setter an equality guard and write through `patchSlice` /
   `patchKeyed`. If the field must notify on an equal value, pass it in `bumps`.
3. In React, read it through a plain selector or a `StoreField`. In a non-React consumer, call the matching
   `subscribe*` helper and keep the unsubscribe.
4. `npm run test:unit` covers the hooks' gating (`ui/sim/hooks/*.test.tsx`). No suite asserts one notification per
   facade write, so count a new field's notifications yourself.

## Player lifetime

`Player.dispose()` unsubscribes its store reactions and drops its `players` / `reforge` / `statWeights` / `statSweep` /
`bulk` slices on the next tick. `Party.setPlayer` disposes a displaced player on the next microtask if it still has no
party. Moves and swaps re-place the instance within the same task and are never disposed. Removals
(`setPlayer(…, null)`) never dispose. `Party.fromProto` spec changes and import temporaries call `dispose()` explicitly.
