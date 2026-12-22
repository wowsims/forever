---
name: wowsims-reforge-optimizer
description: 'Use for any work on the WoWSims Forever gear optimizer, called the "reforge optimizer" in code although nothing is reforged: it picks one static enchant per slot to maximise EP within the stat caps. Covers EP weights and how percent pseudo-stats and weapon damage are valued, stat caps, undershoot caps and soft-cap breakpoints, which slots and enchants become candidates (proc enchants, frozen slots, Enchanting, "Use enchant presets"), the LP model and the HiGHS solve on the server and in the browser worker, the optimizer result cache, and /reforgeOptimizeAsync. The batch sim and its enchant presets are `wowsims-bulk-sim`; panel layout and store wiring outside the optimizer model are `wowsims-ui`.'
argument-hint: 'Describe the optimizer bug, cap or EP behaviour, or solver task.'
---

# WoWSims Forever gear optimizer

The optimizer chooses one static enchant per listed slot to maximise EP within the stat caps, by solving a
binary LP with HiGHS. The UI decides which slots and enchants are on offer. Go builds the model, solves it and
returns the gear. It is a single-gear solve: the batch sim never runs it.

## Where things live

- `sim/core/reforge_optimizer/`:
    - `optimizer.go`: `OptimizeAsync`, optimizer state, baseline build.
    - `enchants.go`: candidates, per-slot binaries, tie-break, pseudo-stat and weapon damage valuation.
    - `model.go`: the split between objective coefficients (EP) and cap coefficients (stat dependency graph).
    - `solver.go`: the solve and the cap-refinement loop (`solveModel`, `checkCaps`, `mipRelGap`).
    - `caps.go`: soft caps as gap-to-cap breakpoints, `checkWeights`.
    - `reforge_stats.go`: unit stat math, `resolveStatDelta`, rating/percent conversions.
    - `lp.go`: deterministic CPLEX LP text (`modelToLPFormat`, `appendLPTerm`).
    - `gear.go`: frozen slots, applying the picked enchants. `logging.go`: debug-only request dumps.
    - `highswasm.go` (native) and `highs_js.go` (browser): the HiGHS bridges.
- Endpoint: `/reforgeOptimizeAsync` in `sim/web/main.go`. That file also calls `WarmUp()` at start, so the first
  solve does not pay the module compile. The WASM sim exports `reforgeOptimize` and `reforgeOptimizeAsync`.
- UI model: `ui/features/reforge/model/reforge_optimizer.ts` (`createReforgeOptimizer`, the solve, the cache),
  `enchant_options.ts` (slot classification, candidate lists) and `utils.ts` (soft-cap and breakpoint helpers).
  The panel is `ui/features/reforge/components/ReforgePanel/`. Settings: `ui/sim/settings/reforge_settings.ts`
  (`ReforgeSettings` proto). The request is built by `Sim.reforgeOptimize` in `ui/sim/sim.ts` and
  `ui/sim/state/reforge_request.ts`. Spec hooks (`getEPDefaults`, `updateSoftCaps`, ...) are described in
  `ui/README.md`.

## Candidates: the UI side

`classifyEnchantSlots` and `buildEnchantOptions` turn each equipped, unfrozen enchantable slot into either a
skipped slot or a `BulkEnchantSlotOptions` entry in `ReforgeOptimizeRequest.enchant_options`. The panel's skipped
list and the solve share one classification, rebuilt when the gear, Enchanting, the frozen slots or the presets
change.

- By default a slot lists the enchants that the player can use on that item and that are static. Class and
  Enchanting gate the use, and `enchantAppliesToItem` checks the fit (the same rule as
  `core.EnchantAppliesToItem`). A static enchant has `proc_kind` None and gives stats, pseudo-stats or weapon damage.
  A listed enchant is also worth EP > 0 on the pre-cap weights.
- If a slot's item can take a proc enchant the sim implements, the slot is left to the batch sim. The panel lists it
  in the skipped section with a link to the batch sim. A combat proc does this for every spec and a survival proc
  for tanks. Every melee weapon takes Crusader, so a melee weapon's slot is always skipped. A proc in
  `MISSING_ENCHANT_EFFECTS` (`ui/sim/constants/missing_effects_auto_gen.ts`) is not implemented, so it blocks
  nothing.
- "Use enchant presets" (`ReforgeSettings.use_enchant_presets`) is off by default, and only the UI reads it. It draws
  the candidates from the batch sim's checked presets instead (`enchantPresetPool`, see `wowsims-bulk-sim`).
    - If a slot's item takes enchants but none the presets list, the slot is skipped as unlisted.
    - If the presets list a proc the sim implements, combat or survival, the slot is skipped for every spec.
    - Otherwise the candidates are exactly the listed static enchants, with no EP filter.
    - With the option on and no preset checked, Optimize Enchants is disabled.
- `proc_kind` comes from gen_db (`tools/database/dbc/enchant.go`, overrides in `enchantProcKindOverrides`). Go
  (`sim/core/reforge_optimizer/enchants.go`) applies the same static-or-proc rule as `enchant_options.ts`, so the two
  change together, and a spec with empty EP weights gets almost no picks.

## Candidates and baseline: the Go side

- `newReforgeOptimizer` clones the request and merges `player.database` into the core database before it
  resolves anything. Go drops only candidates that are not static, do not fit the item, or sit in a frozen slot.
  The slot's input enchant does not matter, so a listed slot wearing a proc is optimised from its options.
- The baseline is the input gear with each candidate slot's enchant cleared when that enchant is a static row
  fitting the item. Any other enchant (Minor Speed, a proc, one with no fitting row) stays, so a slot with no pick
  keeps it. A slot with no pick whose input enchant was static ends empty. One `ComputeStatsAndDeps` on the
  baseline gives the base stats and the stat dependency manager.
- If there are no candidates, the optimizer returns the input gear unchanged, with score 0 and 0 passes. It builds
  no environment. The UI skips the request entirely in that case.
- The item database trap: the server and WASM builds carry no `with_db` tag, so they know only the items and
  enchants the request ships. A candidate enchant or a slot's item the request did not ship is dropped silently,
  although a `go test -tags with_db` passes. `Sim.reforgeOptimize` builds the database from the gear and every
  candidate enchant id (`makeBulkGearDatabase`). It then calls `addPartyBuffItems`, because it replaces the
  player's database rather than merging into it. If you rebuild a request database, keep that call.

## The model and the solve

- One binary per (slot, candidate) and a per-slot row `<= 1`, so a slot may end with no pick when every candidate
  breaks a ceiling.
- Objective and caps live in separate coefficient spaces (`model.go`). The objective is EP. Stats count through
  `applyReforgeStat`. The objective values percent pseudo-stats as `Stats.computeEP` (`ui/sim/proto/stats.ts`) does. It
  uses the percent's own weight, or else rating under the root rating's weight. The part a rating's three hit, crit or
  haste channels share counts once. A rating's fallbacks count once, as the largest. A channel percent falls back to its
  rating in only two cases. The spec shows the channel among its display stats, or the spec shows none of that rating's
  channels (`RatingChannels.ChannelHasEPFallback`). The UI sends those channels as `ReforgeOptimizeRequest.ep_channels`
  (`epChannelsOf`, `Player.getEpChannels`), so melee and ranged haste are worth nothing to a spec that shows spell haste
  alone. Flat weapon damage counts as the hand's DPS at the weapon's speed, and as the same damage on the hand's average
  hit. A Feral druid's main hand counts it at the form's speed, 1 in Cat Form and 2.5 in Bear Form. The paw swings at
  that speed whatever the weapon. Go reads it from the baseline's `PseudoStatMainHandWeaponSpeed`, the UI from the spec's
  `formSwingSpeed`. The cap coefficients push the raw stat delta through the baseline's stat dependency manager
  (`resolveStatDelta`), so Agility counts toward Crit% and Dodge%.
- A rating stat's EP is stored per rating point, and the model, presets and `Stats.computeEP` read it in that unit. The
  UI shows and takes it per 1%, through `UnitStat.storedEpToShown` and `shownEpToStored` (`ui/sim/proto/stats.ts`).
  Defense rating buys skill and has no percent, so its EP stays per point. A percent pseudo-stat's EP is stored and
  shown per percentage point.
- Weapon skill is weighed per melee hand, per skill point. `PseudoStatMainHandWeaponSkill` and
  `PseudoStatOffHandWeaponSkill` raise the skill of whatever weapon that hand holds. Stat weights run those
  pseudo-stats two points above the character's current skill, gear included, and above the baseline only. So the
  weight is the average per point over the next two. One point changes too few attack rolls to measure cheaply. Most
  items grant one or two points, so a wider step would average over breakpoints past what an item reaches. A hand
  with no weapon in the gear or the enabled item swap (empty, a shield or a held-in-off-hand item) gets no run. The
  EP dialog adds a hand's row when three things hold (`withWeaponSkillEpPseudoStats`). The spec shows melee weapon
  skill and weighs that hand's weapon DPS, and the hand holds a weapon. Applying a result keeps the weight of a row
  it did not measure. The rows start unchecked (excluded in `StatWeightActionSettings`), because in Target ± mode
  they cost more than any other row. Item EP in the gear picker (`Player.computeItemEP`) gives an item's weapon skill
  to each hand whose weapon uses that skill, at that hand's weight. In a weapon slot the item itself is that hand's
  weapon. The optimizer leaves weapon skill out, as no enchant grants it.
- A weapon's EP counts three pseudo-stats per hand: DPS, average hit (DPS times speed) and speed. Speed is in seconds
  for a melee hand and in attacks per second for the ranged hand. Stat weights run them only for a spec that lists all
  three, and the average hit and speed rows share the DPS row's include toggle (`exclusionPseudoStat`).
- The DPS gained from a change in speed is curved, so a step near the weapon's own speed misjudges weapons far from it.
  The speed row runs the weapon at the far end of its kind's speeds (`weaponSpeedRange`) at the same DPS. Its two sides
  add bonus DPS below and above. `solveWeaponSpeedWeights` turns that row and the DPS row into the three weights.
- The speed row's runs share no rolls with the baseline, so its ± narrows slowly. In Target ± mode the target applies
  per 0.1 seconds for a melee hand and per 0.01 attacks per second for the ranged hand (`statWeightPointsPerUnit`),
  the steps weapon speeds come in. Held per whole second or attack per second, a hunter's ranged row needs about 260
  million iterations.
- `enchantTieBreak` keeps the input enchant on an EP tie and fills a slot whose candidates are all worth 0. It counts
  twice for the slot's input enchant, and not at all where the input enchant stays in the baseline. The solve passes
  an explicit `mipRelGap` far below HiGHS's default, which would otherwise swamp the tie-break.
- The score is the objective over the baseline without the tie-break, not the gain over the input gear.
- `checkCaps` sums the selected variables' cap coefficients. No sim runs between passes. Each pass works like this:
    - An exceeded hard cap gets a row. The row is a ceiling `<=` when `UndershootCaps` names the stat. Otherwise it
      is `>=` at the cap, with the stat's weight zeroed.
    - A ceiling the baseline already exceeds allows none of that stat.
    - If no hard cap fired, soft caps are consumed from the front, one per pass. A passed breakpoint adds a `>=` row
      and swaps in its post-cap EP. Threshold caps drop after one pass.
- The loop re-solves until nothing fires and reports `PassesDone`.
- The cap coefficients must match what the character sheet would show. `TestCapSpaceDeltaMatchesTheSheet` in
  `sheet_delta_test.go` checks them against `core.ComputeStats`. A change to stat conversions or cap math belongs
  there first.
- On a HiGHS error, infeasible caps or a timeout without a solution, return an error. Do not fall back to a
  different solve. Verbose logging stays behind `ReforgeOptimizeRequest.debug`.

## HiGHS

- The LP text is byte-exact and stable: variables are `x0…xn` in insertion order and every term goes through
  `appendLPTerm`. HiGHS breaks ties between equal-objective solutions by that text, so a layout change can change
  results.
- Native (`highswasm.go`, `//go:build !(js && wasm)`): `ui/worker/highs.wasm`, embedded by
  `ui/worker/highs_wasm_embed.go`, runs in pooled wazero runtimes. `WOWSIMS_HIGHS_WASM_RUNTIME_CONCURRENCY`
  overrides the pool size. Keep the file name: a `_wasm.go` suffix would make it a GOARCH=wasm-only file.
- Browser (`highs_js.go`): `ui/worker/sim_worker.ts` loads the npm `highs` package and exposes
  `globalThis.__wowsimsSolveHiGHSLP(lp, timeoutSeconds, mipRelGap)`, which the Go WASM calls.
- Both must run the same HiGHS build: `vite.build-workers.mts` and `highs_version_test.go` fail when the committed
  `highs.wasm` differs from the installed package. After changing the pinned `highs` version, run
  `make update-highs` and commit the result.

## The result cache

The UI caches optimized gear in IndexedDB for 14 days (`ui/sim/cache/reforge_cache.ts`, `ReforgeGearCache`). The
key has two parts. One is the gear key (`getReforgeCacheGearKey`), which is the gear identity plus the frozen slots.
The other is a config hash (`getReforgeConfigHash`) over three parts:

- The solve-relevant player proto (`cacheRelevantPlayerProto`).
- The raid buffs, party buffs and debuffs.
- The optimizer config (`makeReforgeConfigRequestFields`, trimmed by `cacheRelevantReforgeRequest`).

If a new field changes a solve's output, it must reach one of these three, or stale gear is served silently. If a
field does not change the output, it must stay out, or unrelated changes invalidate every user's cache.

## Validation

```bash
go test -tags with_db -count=1 ./sim/core/reforge_optimizer ./sim/web
go test -tags with_db -count=1 -run TestEnchantProcKind ./tools/database
npx vitest run ui/features/reforge ui/features/enchant-presets
npm run type-check
```

The optimizer's Go tests use the class-free `sim/core/testagent` (registered as a protection warrior in
`sheet_delta_test.go`, with that spec's gear sets from `ui/specs`). The tests that build gear need the `with_db`
tag. If a change touches what the request carries, run the optimizer against the dev server as well.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
