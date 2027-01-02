# Persistence and serialization

**Source of truth:** `ui/sim/state/persistence.ts` (load order and autosave), `ui/sim/state/serialization.ts` (the
`IndividualSimSettings` envelope), `ui/sim/state/sim_links.ts` (URL-hash import), `ui/sim/state/stat_filter_sharing.ts`
(stat filters stay with the viewer), `ui/features/settings/model/settings_split.ts` (the first-load split of saved
settings). The load order is written as a comment at the top of `persistence.ts`. When this file and the code disagree,
the code is right:

```
sed -n '1,10p' ui/sim/state/persistence.ts
```

All five are browser-free: storage and `location` arrive through the injected `Env` (`sim.env`), never through globals.

## The load order is a contract

`loadIndividualSettings(host, opts)` runs the sequence inside `sim.applyLoadedSettings(() => batch(...))`, which holds
back the character-stat recomputation until the load ends and then runs it once:

1. `host.applyDefaults()`
2. saved settings from `env.storage`, read with `fromJsonStringLenient` (`ui/sim/proto/lenient_json.ts`). A plain
   `ignoreUnknownFields` read leaves a oneof holding an enum name the protos do not list with an undefined value, and
   the next `toBinary` throws. Parse failures are warned and swallowed, so a corrupt blob cannot brick the page.
3. `player.setName('Player')`
4. the URL-hash link, held back. The `Sim` constructor decodes it with `tryParseUrlLocation(env.location)` into
   `sim.linkedSettings`. `withViewerStatFilters` puts the viewer's stat filters into its envelope, and its player name
   becomes `'Player'`. The load applies the link's categories on trial over the saved settings, keeps the ones that
   change something, then restores the loaded state. A partial link (rotation only, say) is measured against the saved
   settings for its own categories only.
5. If the link changes nothing, `env.location.setHash('')`. Otherwise the load offers the changed categories through
   `opts.linkImport` (`ui/sim/state/link_import_prompt.ts`), and `LinkImportDialog` asks the user. The answer applies
   the ticked categories, or nothing on cancel. Then it clears the hash and the offer. An offer is answered once.
   In the browser, an empty hash leaves no bare `#` in the address and keeps the query string.
   `SimHostObject` runs `repairTargetInputs` after `applyDefaults` and after every `fromProto` that loads the encounter,
   and `loadEncounter` (`ui/features/encounter/model/encounter_list.ts`) after each picked or saved encounter. It gives
   every target and plan add its preset target's inputs, and none with no preset target. The encounter pickers and the
   Saved Encounters panel compare each entry repaired the same way (`repairedEncounter`).
   `SimHostObject` runs `applyTargetDummies` (`ui/features/encounter/model/target_dummies.ts`) after every `fromProto` that loads the
   External settings. The link trial and an External import then keep only a dummy count the spec may use.
6. `opts.autosaveSubscribe(schedulePersist)`, last, so initialization does not re-store what it just loaded
7. `opts.statWeightSettings.load()`, then `opts.statSweepSettings.load()`

Then one explicit `persist()` outside the batch, because the autosave subscription only sees changes made after it
existed.

Autosave is debounced by `AUTOSAVE_DEBOUNCE_MS`, because serializing and storing the whole envelope on every keystroke
was a visible cost per APL edit. `env.onPageHide` flushes a pending write. `persistTimer` is declared before the load
batch on purpose. The batch's flush can already schedule a persist. A later declaration is a TDZ error that only
fires on a page with saved settings.

## Storage keys

The caller builds the key and hands it in. The state layer never derives one. `SimHostObject.getStorageKey(postfix)`
(`ui/app/individual_sim_ui.tsx`) builds keys over `specStorageKey` (`ui/sim/state/storage_keys.ts`), which prefixes the
spec's key. The suffixes live in `ui/sim/state/storage_keys.ts` (the saved-data slots and
`STAT_WEIGHT_SETTINGS_STORAGE_KEY`) and in `persistence.ts` (`SETTINGS_STORAGE_SUFFIX` for the settings envelope).

The Settings tab shows one group at a time, under a summary card for each (`ui/features/settings/components/SettingsCards/`,
their views from `useSettingsCards`), or below `md` under a bar of plain tabs (`SettingsTabs/` beside it). The
Character, Consumables and Buffs & Debuffs groups save into three lists, one key each. `savedGroupStorageKey`
(`ui/features/settings/model/settings_groups.ts`) picks the key for a group:

- `SAVED_CHARACTER_STORAGE_KEY`: the Character list.
- `SAVED_CONSUMABLES_STORAGE_KEY`: the Consumables list.
- `SAVED_BUFFS_STORAGE_KEY`: the Buffs & Debuffs list.

An entry in any of them is a `SavedSettings` that holds only its group's fields. In `settings_groups.ts`, `groupOf`
cuts a group's part out of a whole `SavedSettings` and `mergeSettings` lays parts over the live one. Two fields break the
one-group rule:

- The swap set's four imbues are fields of `ConsumesSpec`, but the item swap picks them. A Character entry holds them in a
  `consumables` of their own, which is unset while all four are 0. A Consumables entry holds them as 0, and loading one
  keeps the live four.
- The healing model belongs to no group: a tank's travels with the saved encounter (`SavedEncounter.healing_model`).

A few keys skip the spec prefix, so every sim shares them: `SHARED_SAVED_ENCOUNTER_STORAGE_KEY` (saved encounters),
and in `ui/sim/sim.ts` the app-wide preferences `WASM_CONCURRENCY_STORAGE_KEY` and `SHOW_POWER_TOOLS_STORAGE_KEY`.
`Sim` reads those two in its constructor and writes them in their setters. They stay out of the settings envelope, so
a spec's Restore Defaults leaves them alone. Build a new key with `getStorageKey`, unless every spec must share it. A
shared key says so in a comment, since the shared form is easy to copy by accident.

## The envelope

`individualSimSettingsToProto(ctx, exportCategories?)` and `applyIndividualSimSettings(...)` in `serialization.ts`
build and apply `IndividualSimSettings`. `SimHostObject.toProto` / `fromProto` wrap them. The envelope covers more than
the store: `IndividualSimSerializationContext` also carries the gear-optimizer settings and the EP reference-stat
selections.

A load of the UISettings category sets all three EP reference stats from the envelope. Each has a `has_*_ref_stat`
flag, because Strength is the enum's zero. A stat whose flag is set loads as written. Without the flag a zero reads
as unset (`envelopeRefStat` in `serialization.ts`). An unset one loads the spec's default from `defaultRefStats`
(`ui/features/settings/model/apply_defaults.ts`), or none. `applyIndividualDefaults` sets all three from the same
defaults. So the restore after a link trial, and its fallback to the saved settings, need no snapshot of them.

Category filtering is shared with link import through `SimSettingCategories`. `LINK_DEFAULT_CATEGORIES`
(`sim_links.ts`) is every category except `UISettings` and `Batch`, so show-flags and language do not travel in a link.
`Batch` is the batch tab's selection and the enchant presets, which only the JSON and SIML exports write and their
imports load. The envelope functions never touch it (`wowsims-bulk-sim` §The selection in a JSON or SIML file).

**Stat filters belong to the viewer.** `DatabaseFilters.stat_filters` never travels. The link, JSON and SIML exporters
strip it with `withoutStatFilters` whatever the categories: `ui/features/import-export/exporters/link.ts`, and
`exportedSettings` in `ui/features/import-export/exporters/json.ts` for both file exports. The file importers' `loadImportedSettings`
(`ui/features/import-export/importers/load_imported_settings.ts`) and the link import write the viewer's filters into
the envelope with `withViewerStatFilters` before `fromProto`.
Both helpers change the envelope they are given and return it. An envelope without filters needs nothing, since the
defaults it loads keep the viewer's. The autosaved envelope keeps them. There are five per-panel filters (EP,
character stats, buffs, debuffs, consumables). An unset one means the spec default. A pick a filter hides stays
offered, dimmed with a kept badge. Restore defaults keeps the filters.

## The first-load split of saved settings

`splitSavedSettingsOnce` (`ui/features/settings/model/settings_split.ts`) fills the three settings lists and the Builds
bundles from the data stored before them. It runs once per spec. `SimHostObject` calls it on the line before `initBulk`,
so the bundles load converted in the same page load.

- **Marker:** `SAVED_SETTINGS_SPLIT_STORAGE_KEY`. While it is stored, the step does nothing, so a deleted entry stays
  deleted. The step writes it last.
- **Saved settings:** the step reads the whole-settings list under `SAVED_SETTINGS_STORAGE_KEY` and writes each entry's
  parts under its name into the three lists. A name a list already holds keeps its entry. The healing model belongs to
  no group and is left out.
- **Bundles:** `convertStoredBulkBundles` (`ui/sim/settings/bulk_settings.ts`) reads the `v1` bundles key and writes the
  `v2` one. A bundle's whole-settings pick goes to each group that holds the name. If none does, it goes to Character, so
  the bundle shows a missing part.
- **Old keys:** both stay as stored, and nothing else reads them. A tab still open on an older build keeps working.
- **Refused write:** if storage refuses a write, the step ends without the marker and the next load runs it again. That
  run adds back an entry deleted from a new list in between, and writes the `v2` bundles from the `v1` ones again, over
  any changes made in between.

List every place that names the keys:

```
/usr/bin/grep -rnE "SAVED_SETTINGS_(SPLIT_)?STORAGE_KEY|getSavedSettingsStorageKey|BULK_BUILD_BUNDLES_STORAGE_KEY" ui --include=*.ts --include=*.tsx | /usr/bin/grep -v "\.test\."
```

## Older saved entries

A saved panel marks an entry active when its codec's JSON equals the live value's, so an entry stored in an older form
never matches. A codec's `migrate` brings the stored JSON up to the current form before `fromJson` reads it, and
`useSavedData` writes the result back where it changed. A migration rewrites only the part the older form gets
wrong and leaves the rest as stored, the fields the codec skips included. An entry the codec rejects stays as stored.

A settings list compares an entry as loading it would leave the group (`isActiveSettings`): a message the entry leaves
unset counts as empty, because loading it clears that message.

The gear, EP weights and settings codecs migrate the `UnitStats` they hold through `currentUnitStatsJson`
(`ui/sim/proto/stats.ts`): the current proto version and every stat and pseudo stat. A pseudo stat appended at the end
raises no version, so the migration checks the stats' form and ignores the version. Restamping the version is safe while
`Stat` and `PseudoStat` only grow at the end. Stats a newer build wrote stay as stored, whether they carry a higher
version or more stats or pseudo stats. This build would cut what it does not know. A stale tab and a fresh one would
then rewrite each other on every storage event. The talents, rotation and encounter entries hold no `UnitStats`.

## Moving saved entries between browsers

`ui/features/saved-data-transfer/` exports and imports a saved panel's own entries, behind a cog in the panel's header
that shows with power tools on. The gear, talents, rotation, encounter and the three settings group panels have it. EP
weights, enchant presets and Builds bundles do not.

The text is `wowsims-saved:v1:` followed by the base64 of zlib-wrapped deflate (`CompressionStream('deflate')`) of the
JSON `{ type, spec, entries }`:

- `type` is `gear`, `talents`, `rotation`, `character`, `consumables`, `buffs` or `encounter`. A group panel also
  accepts a text of the older `settings` type and keeps only its own group's fields from each entry.
- `spec` is the `Spec` enum name.
- `entries` is `Record<name, toJson(data)>`, the record `useSavedData` stores.

A downloaded file holds the same text. `model/transfer_text.ts` encodes and decodes it. A format change raises the
version, and the import refuses a version it does not know.

Both dialogs run on the shells in `ui/features/import-export/components`. `Exporter` takes a picker as its children.
`Importer` takes a `preview`, the step any importer can add between the text and the import. Every refusal is an
`ImportProblems` under the text.

Names and contents come from other people, so the import treats them as untrusted:

- A name is trimmed, and an empty or `__proto__`-style one counts as unreadable. One over `MAX_NAME_LENGTH` is cut to
  the cap. It then follows the same rules as any other name, since the panel's save input takes a name of any length.
- The text, the inflated JSON and the entry count are capped.
- An entry has to pass the panel's codec and, for gear, encounters and talents, the check in
  `model/saved_data_types.ts`:
    - Gear with more items than their slots hold throws in `lookupEquipmentSpec`, which the Builds tab calls while it
      renders.
    - An encounter needs a target, since the encounter picker reads the first one.
    - A talents string has to fit the class's config (`talentsStringFits`). The sim panics on a fourth tree, and the
      string goes into the Batch CSV as it stands.
- A saved name never goes into a string that `LocaleHtml` reads. A `FieldLabel` tooltip given as a string goes through
  `LocaleHtml`, so a tooltip quoting a saved name is passed as an element (`BulkCheckList`, `BulkBundleList`).
- A saved name in a CSV goes through `csvText` (`ui/sim/utils/csv.ts`), so a spreadsheet reads it as text. The guard is
  per column because a talents string can open with a dash.

An entry whose contents a saved entry holds, under any name, is unticked and labelled already saved, so importing a file
twice saves nothing new. Ticking it saves it under a free name. These names save under the next free number, so an
import never overwrites anything:

- a name in use
- a preset's name
- the name of a stored entry the codec rejects

Gear and encounters import on any spec. Talents, rotations and settings are refused from another spec, the last because
they hold spec options. Several entries go in through `saveMany`: one write, and one answer on whether storage took it.

## What is gated

No suite pins the serialized shape. The persistence, import-export and shared-build tests go through
`serialization.ts` via the `makeIndividualSim` fixture (`ui/testing/sim/individual_sim.ts`). They check what a
round trip keeps, not the envelope as a whole. A change that alters the envelope can pass every gate, so serialize a
default page before and after the change and diff the two.

Two `Sim` round-trip quirks matter for that diff:

- `Sim.toProto` collapses all-selected filter arrays to `[]` and `Sim.fromProto` re-expands them, so the form is a fixed
  point only from the second pass. Canonicalize once before comparing.
- `Sim.fromProto` mutates its argument's filters in place. Serialize before round-tripping.
