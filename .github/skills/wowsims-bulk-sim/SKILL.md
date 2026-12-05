---
name: wowsims-bulk-sim
description: 'Use for any WoWSims Forever bulk sim ("Batch" tab) work, whether it runs natively, on the server or in the browser: candidate generation from BulkSettings and the enchant presets, Builds mode (bundles of gear set, talents, rotation and settings, run over ticked encounters), Drops mode (one new item per candidate, by source: `single_change`), the ranking of the candidates (its rule in Go, the session one wasm worker holds, culling, the ceiling and settling the shown rows), content-derived seeds, paired errors and tie groups in the results, progress, abort, combination counts, and the item database a bulk request carries to the workers. Also use it when a change to the sim request or its SimDatabase could reach a batch run. The gear optimizer (EP, stat caps, HiGHS) is `wowsims-reforge-optimizer`; React and store work outside the bulk feature is `wowsims-ui`.'
argument-hint: 'Describe the bulk sim flow, ranking or result behaviour, or validation task.'
---

# WoWSims Forever bulk sim

The bulk sim ranks gear sets built from the worn gear plus the items and enchants the user selects. One Go
implementation (`sim/core/bulk`) generates the candidates and decides their ranking, a rule on the shared
rounds engine (`wowsims-core-mechanics` §Target ± runs). Natively Go runs the ranking whole; in the browser the page
schedules its blocks on the workers and one worker holds the ranking's session, so Go makes every decision on both
paths and TypeScript adds no floats.

## Where things live

- Protos: `proto/api.proto` (`BulkSimRequest`, `BulkSettings`, `BulkGearCandidate`, `BulkSimResult`,
  `BulkGearResult`, `BulkRankingStepMetrics`, `BulkCombinationCountRequest`, `BulkCandidatesRequest`). `BulkRankingStep`
  sends Narrow, then Sort, then Complete; Error ends a failed run. The session's messages are `BulkRankingOpenRequest`, `BulkRankingDecideRequest`, `BulkRankingBlock`
  and `BulkRankingCloseRequest` with their results.
- Candidate generator, `sim/core/bulk`: `generator.go` (selected items, grouped slot pairs, combination table),
  `weapons.go` (main-hand/off-hand combos, imbue adjustment), `enchants.go` (enchant variants), `slots.go` (bulk
  slots), `item_keys.go` and `item_rules.go` (dedupe, equip rules), `single_change.go` (`single_change` sets),
  `candidates.go` (the `BulkCombinationCount`, `BulkCandidates` and `EnsureBulkSimCandidatesGenerated` entry
  points).
- The ranking, `sim/core/bulk`: `ranking.go` (the rule and its `BulkRanking*` constants), `ranking_session.go` (the
  session a wasm worker holds), `bulk_sim.go` (`BulkSimAsync`, `runBulkRanking` on `core.RunLanes`, a lane's request,
  the result), `statistics.go` (a row's metrics from its values), `progress.go`, `estimate.go`.
- Server: `sim/web/bulk.go` generates the candidates when the request carries none, then hands over to
  `bulk.BulkSimAsync`; `sim/web/main.go` wires `/bulkSimAsync`, `/bulkCombinationCount` and `/bulkCandidates`.
  `sim/wasm/main.go` exports `bulkSimAsync` (the ranking whole in one worker, on candidates the page sends),
  `bulkCombinationCount`, `bulkCandidates` and the session's `bulkRankingOpen`, `bulkRankingDecide` and `bulkRankingClose`.
- Request building: `Sim.runBulkSim`, `getBulkCombinationCount` and `getBulkCandidates` in `ui/sim/sim.ts`;
  `ui/sim/bulk/gear_database.ts` (the request's SimDatabase); `ui/sim/bulk/utils.ts` (`dedupeGearSets`,
  `bulkRankingStepName`).
- Browser runner: `ui/sim/wasm/bulk_sim/index.ts` (`runConcurrentBulkSim`, Batch on `runLanes` with the session)
  and `estimate.ts` (the run card's estimate).
- Feature: `ui/features/bulk/model/run/run.ts` (`runBulkBatch`, cancel, combination refresh), `run/core_sim.ts`,
  `batch_encounter.ts`, `results/tie_chains.ts`, `gear/settings.ts`; components under `ui/features/bulk/components/`; the tab is
  `ui/app/tabs/BulkTabBody.tsx`. `ui/sim/settings/bulk_settings.ts` stores the settings, the enchant presets, the
  mode and the Builds picks.
- Builds mode, `ui/features/bulk/model/builds/`: `builds.ts` (the planner: `bulkGearSetSetups`, `bulkBundlePlans`,
  `bulkBuildPlan`, `bulkPlanRuns`, `bulkBuildsCount`), `bundles.ts` (the bundle list, its rows and storage),
  `encounters.ts`, `settings_entries.ts`, `gear_sets.ts`, `enchant_picks.ts`, `gear_setups.ts`, `talents.ts`,
  `rotations.ts`, `saved_refs.ts`; its results in `ui/features/bulk/model/results/` (`results.ts`, `results_csv.ts`,
  `compare.ts`). The plan, its `sameAs` and the count are built once per change in `ui/features/bulk/context/BulkBuildsContext.tsx`: `BulkBuildsProvider` wraps the Setup
  pane in `BulkTabBody.tsx`, and `useBulkBuildsPlan` (null outside Builds) hands them to the Builds column and the run
  card.
- Drops mode, `ui/features/bulk/model/drops/`: `sources.ts` (the source leaf keys, labels and tree), `items.ts` (the
  pickable list), `filters.ts` (the items dialog's search and filters), `settings.ts` (the setters and
  `dropsRequestSettings`), `results.ts` (`dropsGap`, rows grouped by
  item, by source and, for the Items view by slot, by slot group), `combined.ts` (the Combined gain sets), `rail.ts` (the items dialog's rail groups and the entries
  the arrow keys reach, `dropsRailKeys`), `cache.ts` (the run's cache read, merge and write; the
  store and its key are `ui/sim/cache/drops_cache.ts`). Components under `ui/features/bulk/components/`: `DropsSetup` (`DropsSources` tree,
  `DropsItemsCard` summary, `DropsItemsDialog`), `DropsRunCount`, `DropsResults` (`DropsSummary`, `DropsBossCard`,
  `DropsItemLabel`, `DropsSlotSection`), and the parts they share: `DropsTickRow` (a row with a tick box: the Sources tree's parent rows,
  whose leaf rows keep a `BooleanPicker`, and the items dialog's rail), `DropsSourceList` (an item's first source, and
  every source behind a `+N` popover) and `DropsItemIcon` (an item's
  framed icon with its item level). `TotalIterations` is the run card's iterations row and `BulkCountRow` its count
  rows, shared by Gear, Builds and Drops, and
  `BulkDpsCell` the DPS, margin and difference of a Gear, Builds or Drops result row. A Drops result row is Gear's
  (`BulkResultRowView`), and `BulkResultSlots` draws the slot cells of both. `BulkRankingList` is the ranking of every
  mode, Gear's and Builds' in `BulkResults` and Drops' Items view by gain: one measured `VirtualList` entry per ranking, a row
  or a `BulkResultTieGroup`, since a tie group, a note or a wrapped name changes its height. The list draws the gap and
  the rule between entries, as a row alone in its entry has no sibling to draw them against, and the rows inside a tie
  group draw their own.
- Enchant presets: `ui/features/enchant-presets/` (model, `EnchantPresets` tiles and dialog).
- Generated, never hand-edited: `ui/sim/bulk/constants_auto_gen.ts` (slot maps) and
  `ui/sim/wasm/bulk_sim/constants_auto_gen.ts` (the ranking's minimum compare iterations and shown iterations, the result floor, the default
  top results), written by
  `make go-to-ts` through `tools/database/gen_bulksim_constants.ts.go` from the exported consts in `sim/core/bulk`.
  The block size and the z values come from `ui/sim/wasm/rounds_constants_auto_gen.ts`
  (`tools/database/gen_rounds_constants_ts.go`, from `sim/core/rounds`).

## Native and browser paths

`Sim.runBulkSim` reads `isWasm()` for who generates the candidates and `shouldUseWasmConcurrency()`, the gate the
single sim, stat weights and the stat sweep use, for who runs the ranking:

- **Native or server:** the request goes out with no candidates; Go builds them in process and runs the ranking whole.
  `EnsureBulkSimCandidatesGenerated` leaves out the combination equal to the worn gear, as the browser's dedupe does:
  `gearIdentity` compares item, random suffix and enchant per slot, rings and trinkets in either order, as
  `getGearIdentityKey` does. Nothing is emitted while the candidates are built, which can take minutes, so `sim/web/bulk.go` registers the
  abort signal before generating.
- **Browser (WASM workers):** the page asks the workers for the candidates (`getBulkCandidates`), dedupes them
  against the baseline (`dedupeGearSets`, keyed by `getGearIdentityKey`). With worker concurrency it runs the ranking on
  `runLanes` (`ui/sim/wasm/bulk_sim`): one `raidSimAsync` per block of a lane, and per round one `bulkRankingDecide` to the
  session on worker 0 with each block's values alone. With one worker, or the concurrency setting below 2, the request
  goes whole to the worker's `bulkSimAsync`, which runs `bulk.BulkSimAsync` and generates no candidates.
- **Explicit candidates (Builds):** `BulkSimOverrides.candidates` skip generation on both paths
  (`EnsureBulkSimCandidatesGenerated` returns early, the browser skips `getBulkCandidates`). They are deduped against
  the baseline and go out with no `BulkSettings`. Go generates candidates only for a request with bulk settings and no
  candidates, so with the Gear-mode settings a request whose candidates all repeat the baseline would have Go generate
  Gear-mode combinations.
- **The baseline:** `BulkSimOverrides.baselineGear` stands in for the live gear wherever `runBulkSim` reads the
  baseline: `player.equipment`, the seed hash, the `dedupeGearSets` check and the request database. Gear mode and a
  Builds batch's reference request, sent only while the Current bundle is ticked, leave it unset and sim the live gear.

Both paths decide by the same rule, so a change to the ranking is a change to `ranking.go` alone. A constant the browser reads
(the estimate's, the results' z) goes through `make go-to-ts` rather than being copied by hand.

Both paths build each candidate's request, the baseline's included, from the base request: the candidate's
equipment, imbues adjusted to its weapons, `saveAllValues` on. A Settings entry's main-hand and off-hand stones
therefore go out as saved; `applyBulkSettings` fits only the swap stones, to the entry's swap weapons.

## The request database

Only `with_db` builds load every item (`sim/core/database_load.go`). The server binary (`go build ./sim/web`) and
the WASM build do not use the tag, so they know only the items in the request's `SimDatabase`, while
`go test -tags with_db` sees every item. A green Go test therefore does not prove the request carries what it
needs: the generator fails with "selected bulk item … is missing from the database" for an item the request did
not ship, and core code reading an item the player does not wear gets nil.

- In Gear mode the bulk database is built from the baseline gear, `BulkSettings.items` (a selected spec's own
  enchant and suffix included) and the enchant pool (`makeBulkItemDatabaseFromSpecs`), on both paths, never from the
  generated candidates. An id a generated candidate can carry reaches the workers only through `BulkSettings`.
- A Builds request builds it from its baseline (`baselineGear`, or the live gear when unset) and its explicit
  candidates (`makeBulkGearDatabase`). A settings entry adds its swap gear and the items its party buffs read
  (`applyBulkSettings` in `ui/sim/sim.ts`).
- It is merged into the player's database (`Database.mergeSimDatabases`), never assigned over it. The player's
  database already holds the items party buffs read (`addPartyBuffItems` in `ui/sim/proto/buff_items.ts`, e.g. the
  party Darkspear's item); replacing it drops them silently. Any code path that rebuilds `player.database` either
  merges into it or calls `addPartyBuffItems` afterwards, as `runSim` with `options.gear` does.

## Candidates

- The baseline is `base_request.raid.parties[0].players[0].equipment`; `BulkGearCandidate.index` is a candidate's
  stable identity through the ranking.
- `rawCombinations` is the mixed-radix index space of the combination table; `combinations` is the runnable count
  the UI shows. There is no set-bonus filter, so the two are equal for `BulkCombinationCount`. The count carries no
  iterations: the UI estimates the run card's iterations itself with the picked top results.
- Slot eligibility goes through `core.EligibleSlotsForItem` (shared with item swap), spec lookup through
  `core.PlayerProtoToSpecSafe`, request validation through `newGeneratorFromRequest`.
- Hand swap (`initSelectedItems`): with no weapon selected, the worn weapons stay in the hands they are worn in.
  Once any weapon is selected, a dual-wielder's worn weapons join the hand-weapon pool and every allowed
  main-hand/off-hand order is a candidate.
- `BulkSettings.single_change` (`single_change.go`) swaps in one new item per candidate and leaves the rest of the
  worn gear alone. A new item is a selected (id, random suffix) worn in no slot; a copy of a worn item yields
  nothing. Each candidate is built straight from the selection, not through the combination table. A ring or
  trinket goes into either slot. A placement is dropped when the item staying in the paired slot (other ring,
  other trinket, other hand) is the same Unique-Equipped item or shares its limit category (`excludesEachOther`).
  Enchant presets apply to new items only; with no pool entry that fits, the new item takes the slot's worn
  enchant when it fits, else none; into an empty slot it keeps its own. Worn items join no pool and are never
  re-enchanted. A two-hander goes in the main hand and empties the off hand. Under a worn two-hander only a new
  two-hander makes a candidate: a one-hander, a main-hand-only or an off-hand-only item would leave the other hand
  empty, so it makes none in either hand (`otherHandPartners`, which only `single_change` calls, so
  Gear mode's combinations are untouched). For a dual wielder, the one-hander worn in the new item's hand may also
  move to the other hand, keeping its own enchant. The freeze fields, the weapon-type filters among them, have no effect. A set equal to the
  baseline or an earlier set is dropped, and the count equals the candidate list.
- Game rules the generator encodes: no reforging, gems or sockets (an `ItemSpec` is id, random suffix and
  enchant); no Titan's Grip, so a two-hander never shares the hands with an off-hand; the Ranged slot iterates like
  any non-weapon slot.
- A ring enchant needs Enchanting. For a player without it, `slotSpec` strips both ring slots' enchants, the
  baseline's and a selected ring's own, so no two candidates differ only by a ring enchant.
- The combination table resolves each choice's item once per physical slot, and a candidate's item specs share
  one backing array; keep per-candidate allocations out of that loop.

## Enchant presets

The bulk sim crosses enchants through its checked enchant presets. `enchantPresetPool` turns them into
`BulkSettings.enchants` on every Gear and Drops request (Finger 1 stands for both rings; Main Hand enchants go to both
hands); the pool is derived, never stored, and sorted so preset order does not change the seed. The presets live in
the bulk slice (`enchantPresets`, storage key `bulk-enchant-presets.v1`); checking a preset, or saving or deleting a
checked one, bumps the slice's `settings` counter so the combination count refreshes. Builds checks the same presets
on its own (`bulk-build-enchant-presets.v1`) and pools them per slot on every bundle's gear set in `gear_setups.ts`.
That pick holds preset names, so renaming a preset carries its pick over and deleting one drops it.

The gear optimizer's "Use enchant presets" option reads the same presets. That is the only thing `BulkSettings`
and `ReforgeSettings` share; keep the two apart in request shaping and serialization. The fit rule
(`core.EnchantAppliesToItem`, `core.FittingEnchantRow`) is shared with the optimizer too.

## The ranking

- Lanes: lane 0 is the baseline and lane i the request's i-th candidate with gear. Each lane runs blocks of
  `BulkRankingBlockIterations` (100, the runners' `rounds.BlockIterations`), block k at seed `RandomSeed + k·100`, so block k of any two lanes pairs, and keeps
  its per-iteration raid DPS. Comparisons are paired differences over the iterations both lanes ran, far tighter than
  a row's own stdev. A lane's blocks read neither `SimOptions.iterations` nor the base request's precision, as each
  block runs its own count; the ranking's finish reads them (`bulkRankingFinish`, below).
- Shown rows: `top_results` (`BulkSimDefaultTopResults`, 5, without one), every candidate with `all_results`, never
  more than the candidates. Live candidates rank by mean, equal means by lane; the cutoff is the last shown row, and
  the ranking culls against it for every N.
- Each round, from the first look at `BulkRankingMinCompareIterations` (100), a candidate outside the shown rows whose paired
  gap to the cutoff is past h(C) = m(C) + `BulkRankingLookGuard` (0.9) paired standard errors leaves, with
  m(C) = 1.35 · √2 · sqrt(max(1, log10(max(C, 10)))) rounded to six decimals and C the starting candidate count. From
  `BulkRankingResultFloorIterations` (1,000), where the cutoff's rank is no longer noise, one that sims the same as the
  cutoff in every iteration leaves (a duplicate drop), and so does one that cannot beat the cutoff by more than the tie
  margin (a tie drop): with d its paired difference to the cutoff and se its paired standard error, it leaves when
  se > 0 and h(C) · se − d ≤ the tie margin of the lower of the two means. The tie margin is the request's Target ±, or
  `rounds.DefaultTargetErrorPct` (the UI's default target) with a count, and is the smallest difference the ranking
  tells apart in both steps. Then the ceiling L(n) = max(shown + max(shown, 5), ceil(C · 100 / n)) drops the lowest
  means: a cost bound, not a test.
- Once no candidate outside the shown rows is live (the sort step), the shown rows and the baseline run on together
  until the first round from 1,000 iterations where every adjacent pair of shown rows is settled and the baseline and
  every shown row meet the single sim's precision rule,
  or the cap, and all leave in that round. Every shown row therefore ends at the same count and ranks by mean over the
  same iterations, the order the rule settled; `rank_to_baseline` (below) is the exception, where each row ends at its
  own count. The precision rule is the request's own setting, as Simulate sends it
  (`makeRaidSimRequest` with `precision`): with Target ± each one's 95 % ± of its DPS is at most the target
  (`rounds.ErrorPct`), and with a fixed count each runs at least that count in whole blocks. A precision whose target
  is 0 or below, or not a number, and a request with neither are errors (`validateBulkSimFinish`). The ranking reads raid DPS
  whatever metric the precision names. The ranking's cap holds over the count and the Target ±; the setting's Max and the
  cap a precision request carries in its iterations go unread. A request with no candidate runs its baseline alone to
  the same rule.
- A pair is settled when its order is clear, past `BulkRankingSettleZ` (3.0) paired standard errors or with no spread,
  or when its difference is measured to the tie margin: 3.0 paired standard errors are within the tie margin of the
  lower row's mean, whatever the gap. A pair so measured whose order is not clear has a gap of at most 3.0 paired
  standard errors, so at most the tie margin. A pair whose gap sits near half the margin settles as early as one with
  no gap, at (3.0 · its paired stdev / the margin)² iterations.
- While only the shown rows and the baseline run, the progress total is the worst case that is known: every one of
  them to the count at which every unsettled pair's difference is projected to be measured to the tie margin, from its
  paired spread, to the cap for a pair with no margin (a lower mean of 0 or below), and the single sim's projection
  (`rounds.ProjectedIterations`) for the one that needs longest (`finishAt`). The runner holds the fraction shown, so
  the bar can hold until the count catches up.
- In the narrow step the total is the estimate's guess until the result floor: the ceiling's field, then the shown
  rows and the baseline to `BulkRankingTopResultIterations`. From the floor it reads the values (`leaveAt`): each
  candidate still live outside the shown rows runs to the count at which cull is expected to drop it, as its paired
  difference d to the cutoff stands, (h(C) · d's stdev / (d̄ + the tie margin of the lower mean))² in whole blocks,
  or with no lower mean above 0 the same over d̄ alone, or sooner where the ceiling leaves its rank no room. Near the
  cutoff d̄ is about its own standard error early on, so the forecast moves between rounds for the first few thousand
  iterations and names the end once the values settle. The shown rows and the baseline run to `finishAt` over the shown rows' adjacent pairs, and not before the last of those
  candidates leaves. Both counts lie between the next round and the cap. These pairs are computed for the forecast and
  the order's counts alone: no decision reads them, and `pairs` stays empty while a candidate outside the shown rows
  runs.
- The cap per lane is `BulkRankingMaxIterations` (40,000), lowered in whole blocks so the
  K = min(C, shown + max(shown, 5)) + 1 lanes that can reach it hold at most `BulkRankingMaxValues` (16,000,000) values, and never under 1,000.
- Stated error: a threshold drop drops a candidate against a rival that is no better at most α(C) = 2 · (1 − Φ(m(C)))
  of the time over the whole ranking, and an adjacent shown pair is settled in the wrong order at most 5 % of the time.
  The walk tests in `ranking_test.go` (200,000 seeded Gaussian walks, one look per block) hold both. A tie makes no
  order claim: it says the pair's difference is measured to the width of the Target ±, so an adjacent pair settled as a
  tie differs by at most about twice the Target ± (the gap seen plus 3.0 paired standard errors, each within the
  margin). A row and its tie group's first row further up are not measured to the margin, and at the cap no pair need be. A
  tie drop makes the like claim outside the shown rows: given h(C) paired standard errors in its favour, the candidate
  beats the cutoff by no more than the tie margin, so it may leave while ahead of the cutoff by less than that. A ceiling drop
  can drop a true contender among near-ties.
- The estimate, `estimateBulkSimIterations(C, shown)` in `estimate.go` and `estimate.ts` with the same integer formula:
  100 · Σ over k = 0..9 of (min(C, L(100·k)) + 1) + (shown + 1) · 9,000, with L(0) = C. Both sides pin 438,100 for
  1,000 candidates showing 5, 610,000 for 60 showing all and 93,600 for 100 showing 5. It gates Simulate, weights a
  batch's steps and is the progress bar's first total. Its 9,000 per shown row (`BulkRankingTopResultIterations` less the
  result floor) is a typical stop, not a bound: shown rows end where every pair's order is clear or its difference is
  measured to the tie margin and their ± meets the target, and run to the cap when a pair's paired spread is too wide
  to measure to the margin by then.
- The result: the baseline and the shown rows by mean, each row's metrics from its values (the minimum's and the
  maximum's seed is the run's seed plus the iteration index, the first maximum and the last minimum), the paired
  errors over the iterations both rows ran, `step_metrics` with a Narrow entry when candidates outside the shown rows
  ran and a Sort entry when the shown rows ran alone, the Sort entry with the Target ± the rows met in
  `target_error_pct` (0 with a count) and the widest ± among them and the baseline in `observed_error_pct`, the
  baseline's alone with `rank_to_baseline`. The results UI
  reads each row's own `dpsMetrics.aggregatorData.n` for its ± and the unpaired fallback (`rowIterations` in
  `tie_chains.ts`).
- The session (browser): `bulkRankingOpen` on worker 0, which a resize never removes, with the request at a non-zero
  seed; one `bulkRankingDecide` per round with block `round` of every live lane as values alone, 8 bytes a value; the round
  that ends the ranking carries the `BulkSimResult` and closes the session; `bulkRankingClose` in a `finally` on end, error
  and Stop. A round the session cannot decide, a block's error or a session the worker does not hold (it restarted) ends
  the run with a plain error. The decision waits behind worker 0's block only until that sim's next progress report, at
  most about 100 ms, because a wasm sim yields to the event loop there; with `runLanes`' `decideWorker`
  worker 0 waits for every pending decision before it takes its next block, and every other worker goes on with blocks of
  the lanes live meanwhile. Lanes are built per block (`laneRequest`, natively `RunLanesOptions.LaneRequest`), so no request is held
  per candidate: a presimming tank's candidate keeps only the healing models its presim resolved to. `take` cuts a
  finished block to its values when the runner files it under its round.
- `rank_to_baseline` (Drops and its Combined gain) ranks every candidate against the baseline alone
  (`decideToBaseline`): `bulkSimTopResults` shows every candidate of such a request, so round one leaves no candidate
  outside the shown rows and there is no narrow step. From the result floor a candidate leaves once its pair with the
  baseline settles as a pair of shown rows does (`settlePair`: its order past `BulkRankingSettleZ` paired standard
  errors, or its difference measured to the tie margin), and keeps its values, so each row ends at its own count and
  carries its own ±; the baseline runs on until no candidate is live and it meets the request's finish. Every lane
  leaves at the cap. The order's counts are the candidates whose pair settled, of every candidate, so one that leaves
  at the cap unsettled stays out of the settled count. Its estimate is `estimateRankToBaselineIterations`
  (C · 1,000 + 10,000, both sides) and its projection `baselineLeaveAt`: the count at which `BulkRankingSettleZ` · the
  paired stdev / √n falls to the larger of |d̄| and the tie margin, the result floor for a pair with no spread.
- Builds mode and multi-encounter runs plan in TypeScript and send plain requests, each one ranking.
- `all_results` ranks every candidate, generated ones too, and the sim resolves it to its candidate count, so native
  Gear runs need no count from the UI. Gear and Builds send the batch's top results (`BulkSimOverrides.topResults`)
  through `Sim.runBulkSim`, and Drops and its Combined gain request send `rankToBaseline` and none, which shows every
  candidate: an override of N goes out as `top_results` N, an override of 0 (All) sets `all_results`, and with no
  override the request carries `top_results` 0 and no `all_results`, which the sim defaults to
  `BulkSimDefaultTopResults` (5) without `rank_to_baseline`.
- Top results: with power tools on, the run card holds a "Top results" number field and an All
  checkbox (`BulkTopResultsField`), one value per mode (`gearTopResults`, `buildsTopResults` on the slice, stored per
  spec under `bulk-top-results.v1` as `BulkTopResults`, 0 for All). Gear defaults to 5 and Builds to All. With power
  tools off Gear ranks 5 whatever is stored, and Builds is not reachable (`bulkTopResults` in `top_results.ts`). A cap
  at or above a request's candidates shows every one: there is no narrow step, and every row and the baseline run
  together until every adjacent pair is settled or the cap. A lower cap culls to the top N. The control
  holds 1 up to the combinations limit (`BulkTopResultsFieldView`), which keeps it inside the request's int32, and a
  `bulk-top-results.v1` blob that does not parse loads as nothing stored.
- Each top result ships `paired_error_to_baseline` (0 where the pair has no spread) and `tie_group`, counted from 1 in rank order: walking the rows top down, a row joins the current group
  while its paired difference to the group's first row is not past 3.0 paired standard errors, and leads the next
  group otherwise (`pastSettleZ`, the test that settles a pair's order; two rows with the same values tie), so a gap
  between 1.96 and 3.0 paired standard errors shows as tied too. One paired pass per row, so two neighbours across a
  group's edge can still tie with each other. The per-iteration values stay in Go: a row's metrics are built from them and never
  carry them.
- `BulkGearResult.paired_dps_diff_to_baseline` is the mean per-iteration DPS difference (the row minus the baseline)
  over the iterations `paired_error_to_baseline` pairs, so a Drops row keeps its gain to the baseline when it is
  cached and shown beside rows of another run (`hasPairedDiffToBaseline`, `baselineSignificance` in `tie_chains.ts`).
  A decoded response holds 0 for a difference the backend never set, so a row with a paired error and a difference of
  0 reads the averages.
- `rounds.Z95` (`sim/core/rounds/rule.go`) is the single significance threshold, the 95 % z the Target ± check
  uses; `zTest` and `stDevToConf95` in `ui/sim/utils/math.ts` read the generated `ROUND_Z95`.

## Seed and results display

- `runBulkSim` hashes the baseline gear as sent (`baselineGear` when given, else the live gear), `BulkSettings` and,
  when one is passed, the explicit candidate list (each serialized and hashed, the digests combined) into
  `simOptions.randomSeed`: the same setup reproduces bit-identical results, any change draws a fresh sample. The
  encounter, settings and build overrides stay out of the hash, but a settings entry without Enchanting strips the
  ring enchants from the baseline and the candidates, which are hashed, so the seed moves with it. Under
  `single_change` (Drops) the hash takes `BulkSettings` without its `items` and no candidate list, so adding a pick
  reseeds no other pick, and a cached pick's rows, a new pick's and a baseline simmed alone share one seed. A fixed RNG
  seed takes precedence, and `lastUsedRngSeed` records the seed actually used. `Sim.makeBulkSimRequest` builds the
  request `runBulkSim` sends, seed included, without the generated candidates and the bulk gear database.
- `buildTieChains` boxes each row with the rows below it that tie with it, and a row joins a box only by its test
  against the box's first row. Two rows that carry a tie group tie when the groups match, so a row the UI drops does
  not split a group. The baseline row takes the Z95 test on the other row's `pairedErrorToBaseline`, over its
  `pairedDpsDiffToBaseline` or, where it has none, the gap between the means; it ties with a row that sims as it does
  (`simsAsBaseline`: a paired error of 0, at another count than the baseline's; a row that never paired, as a Builds
  row of another request, is not one), and joins a box
  whose first row shares its tie group with the first row below the baseline that carries one. Any other pair, rows of
  another request in Builds, takes an unpaired `zTest`. A row that heads a box can split a tie group: the baseline
  above a group's first row, tied with it but not with the second, boxes with the first alone. Each row's ± is `stDevToConf95`, the unpaired error of its own
  mean, a different quantity from the grouping test; Drops shows a paired row's ± from its paired error (below).
- A result row draws only the slots whose item differs from the current gear, in slot order, each with its slot's
  name under it. A slot whose pair's two items only changed places (rings, trinkets) counts as unchanged, as in the
  Compare dialog (`itemSlotUnchanged`). The weapons compare hand by hand, since a weapon's hand changes its damage, so
  a hand swap draws both. A slot holding the same item with another enchant
  renders `GearChangeIcon`; a new item renders plainly; a slot the set empties renders an empty cell. Starting a run clears its mode's results and returns to the
  Setup pane; a finished run opens Results. Switching modes leaves Setup or Results open as it is (`BulkTabBody`).
- The batch has three modes. Gear (labelled Combinations, so it doesn't read as the Gear tab) crosses the picked items
  and the enchant presets under the current encounter, settings, talents and rotation. Drops sims each picked item from
  the ticked sources on its own (below). Builds has two columns (`BulkBuildsColumns`), Builds and Encounters, the first
  the wider, and runs every ticked bundle on every ticked encounter. Upgrades on the side switch (`SimSideSwitch`) opens
  the batch tab, and on that side `BulkModeTabs` takes the place of the single sim's tabs: one tab per mode, its
  description in a tooltip (`TabNavTab.renderTab`), then Settings, which opens the single sim's Settings pane. Gear and
  Drops are always shown, Builds only with power tools on (`bulkMenuModes`, `showPowerTools` in the UI slice). Picking a
  mode sets it, bumps `settings` so the count refreshes, and from Settings opens the batch tab. The mode is
  `BulkSlice.mode`, stored per spec under `bulk-mode.v1` (default Gear). `bulkRunMode` is the mode a batch runs in:
  a stored Builds runs as Gear with power tools off, and a stored Drops stays. The stored mode outlives power tools
  being turned off.
- Gear and Drops hold the Batch encounter block (`BatchEncounter`, `BulkSlice.batchEncounter`) in the run card, one
  dropdown (`EncounterChoice`, as in the single sim's encounter picker) stored per spec under `bulk-batch-encounter.v1` as a `BulkEncounterRef`. The empty ref is "Current
  encounter", and the run uses the Encounter tab. A picked preset or saved encounter from `pickableBulkEncounters`
  runs as `BulkSimOverrides.encounter` and is named in the results. A ref whose encounter is gone reads as Current
  encounter and stays stored. Builds shows no block (`BulkSettings` passes none while the Builds plan exists) and its
  plan never reads the ref. The block never writes the Encounter tab. A pick bumps `settings`, since the Drops count
  leaves out the picks the cache holds for the encounter.
- **Drops** answers which drop from the ticked sources beats the worn gear. The Setup pane (`DropsSetup`) holds the
  Sources tree (`dropsSourceTree`) and the Items card; the run card holds `DropsRunCount` and the Batch encounter block,
  with no Top results field. Gear's Enchant presets group (`EnchantPresets`) is the one settings group under the run
  card, and its ticks are Gear's. The leaf keys are `drop:<zoneId>:<npcId>`, `drop:<zoneId>:other:<name>` (the world drop is
  `drop:0:other:World Drop`), `quest:<zoneId>`, `crafted:<Profession>` (the numeric enum), `rep:<repFactionId>` and
  `soldBy:<zoneId>`. A quest or vendor zone with no `zones` row folds into `quest:other` or `soldBy:0`; PvP and a source
  with nothing to key on have no key. The tree's categories are Dungeons, Raids and World drops (`drop_dungeon`,
  `drop_raid`, `drop_world`, by the drop's `DropSource.difficulty`: 1, 2, and 0 or unset), then Quest rewards, Crafted,
  Reputation and Vendors. The three drop categories share the `drop:` leaf keys, so the difficulty is not in a key: the
  tree reads it from the source, and a stored tick keeps its key whichever category shows it. Each drop category lists
  zones, each with its bosses and then its other drops, and after the zones the drops with no zone (World Drop). The Endgame
  dungeons quick pick ticks every zone of Dungeons whose level, as below, is `DROPS_ENDGAME_LEVEL` (55) or more
  (`DropsSetupData.dungeonLevels`). Drops lists what a level-60 character
  still wears (`dropsLevelItems`, `DROPS_MIN_LEVEL` 45): a dungeon's level (`dropsDungeonLevels`) is the highest `Player.requiredLevelOf` of
  every database item it drops, whatever the class or phase, and a dungeon below 45 leaves the tree. Raid drops stay,
  and any other source stays only on an item that needs level 45. The Sources tree and the item list hold the items that
  cutoff, the phase, the player's side and the class let through (`dropsPhaseItems`, `dropsFactionItems`,
  `dropsUsableItems`), random-suffix items left out, with no note of any of them. The gear picker's filters
  (`sim.getFilters()`) never reach Drops. `dropsSetupFor` keeps the cutoff until the database or its item count changes,
  and the items, their source keys and the tree until the phase, the side or the class changes too. A worn item is
  listed but never sent.
  The Items column is a summary card (`DropsItemsCard`): how many non-worn items are ticked of how many are listed, how
  many ticked ones the dialog's filters hide, and a tile per slot with its ticked count. Its Choose items button opens
  `DropsItemsDialog`, laid out like the gear picker: a search field, a Filters button and the By slot / By source switch
  on top, a rail of All and then one entry per slot or source with its ticked and listed non-worn counts, and the picked
  entry's rows in a `VirtualList`. The dialog is full size, as the stat sweep's is, and the rail and the list fill its
  height. By source, the rail lists each Sources tree node that holds sources (`dropsItemsBySourceParent`: a dungeon over
  its bosses, a category over its zones), and a press opens it to its sources, which are what a press picks. From `md`
  up every rail row, by slot or by source, has a box, as in the Sources tree, that ticks or unticks every shown,
  non-worn item under it. The rail is built from the items search and the filters leave, so its counts and boxes follow
  them and a group they empty leaves it. Below `md` (`useMediumLayout`) the rail is one row of chips that scrolls
  sideways above the list, by source one chip per parent, which picks all of its items and opens a second row of its
  sources under the first; the chips have no boxes, so Select all and Clear selection above the list tick or untick the
  shown, non-worn rows, and each item row's sources sit under its name, at the same row height. All lists each item
  once, and a source's rows leave out that source. Arrow up and down move the rail pick (`railStep`, shared with the
  gear picker's slot rail) over the entries a press could pick (`dropsRailKeys`), and from a pick whose row is hidden (a source under a
  closed parent, or one picked in the row of sources below `md`) they step on from its place in the rail. The Filters
  button opens the gear picker's `FiltersMenuView` with only the rows a list of every slot can use (item level, stats,
  bonuses, armor, weapon and ranged), over Drops' own `DatabaseFilters` (`dropsFiltersOf`, the class's defaults until
  set); `Player.passesItemFilters` holds the checks both lists run, here for each item's first slot. Search and filters
  only change what the dialog shows: a ticked item they hide stays ticked and is sent, and neither reaches
  `BulkSettings`, the seed or the count.
  Seven keys store the Drops picks per spec: `bulk-drops-sources.v1` (the ticked leaf keys, sorted),
  `bulk-drops-excluded.v1` (item ids unticked under them), `bulk-drops-view.v1` (`bosses` or `items`),
  `bulk-drops-order.v1` (the Bosses view's order, `BULK_DROPS_ORDERS`), `bulk-drops-item-order.v1` (the Items view's
  order, `BULK_DROPS_ITEM_ORDERS`: `gain` until set, or `slot`), `bulk-drops-filters.v1` (the dialog's filters)
  and `bulk-drops-combined-gain.v1` (`true` or `false`, the Combined gain tick in `DropsRunCount`, off until set). The
  sources and excluded ids bump `settings` so the count refreshes; the view, both orders, the filters and the tick do
  not.
- The Drops request (`dropsRequestSettings`) is `BulkSettings` with `single_change` on, the picked item ids as `items`
  and Gear's enchant pool (`enchantPresetPool`). It sends `rankToBaseline`, so the ranking shows every candidate and
  returns each once in `top_results`, and the run ranks every returned row (`rankEncounterResults` with 0).
  The run card and the dock bar count candidates, not combinations: every candidate of the picks, the current gear left
  out. `combinations` counts the ones the cache does not hold, and `BulkSlice.dropsCached` the candidate rows it holds;
  the card shows their sum (`bulkDropsCandidates`), and the iterations read `combinations` alone. An all-worn pick counts 0 and Simulate stays
  off, while one uncached candidate is enough to run, and none while the cache holds a row (`canRunDropsBatch`,
  `canRunBatch` with a minimum of 1, or 0; `useCanRunDrops` holds it off until the sim is ready).
  In Drops the count reruns on every sim change (`subscribeSimChange`), as any input of the request moves the cache
  key. Its iterations are the rank to the baseline's estimate (`bulkDropsIterations`,
  `estimateRankToBaselineIterations`). The row for the iterations, `TotalIterations`, is shared with the Gear and Builds
  cards and carries the limit warning. Under a worn two-hander one note counts the picked one-handers and off-hand
  items it skips, which make no candidate (`dropsTwoHanderSkipped`, which places each pick in every slot
  `getEligibleItemSlots` and `canEquipItem` allow, as `single_change` does); the generator itself says nothing.
- Drops results: `dropsStarted` and `dropsResults` are the mode's own, like Gear's and Builds'. A run also stores
  `dropsRunSources` (the ticked leaf keys) and `dropsRunFaction` (`player.getFaction()`) as it started. The boss cards
  group by those (`dropsRunGroups`, the one card pipeline `DropsResults` and `dropsCombinedSets` share), never by the tree or the race as they are now, and `dropsItemLookup` resolves items one id at a time
  (`getItemById`) through the faction filter but not the phase filter, so a run keeps its cards after a phase switch.
  `DropsResults` shows `DropsSummary`, then the Bosses view (one `DropsBossCard` per ticked leaf the rows reach, best
  gain first, cards with no upgrade last; each icon but a worn one carries a [+] that equips the item's best row) or the
  Items view (Gear's result rows with no header and no rank, the new item's name with a BoE pill (`DropsBoePill`, which the Items dialog's rows show after the name too) when its
  `UIItem.bind_type` is on equip, its enchant under it as the gear tab draws one, and its slot and sources in a
  `DropsItemLabel` beside its slot, in the `BulkRankingList` all modes share; the current gear's row and, per item, every
  row that is a proven upgrade (a ring upgrading in both slots lists both) or its best row when none is, filtered by the
  one source a card click picked; that click switches the
  stored view to Items, and the filter is not stored). Its Order by is Gain, every row by `dropsGap` with the current
  gear's at its rank, or Slot (`dropsSlotSections`): the current gear's row on top as the reference, then one
  `DropsSlotSection` box per slot group a shown row's new item sits in, two per row from `xl`, in `BulkSimItemSlot` order with the dialog's groups
  and labels (`getBulkItemSlotFromSlot`, so a dual wielder's hands are Weapons, after Ranged), each counting its items
  with a proven upgrade, an item once however many of its rows upgrade. Rows go by `dropsGap` within a group, and tie
  groups are chained per group and drawn inside its box (`BulkResultTieGroup`'s `boxed`). The sections render whole,
  outside the virtual list, as a run holds a few hundred rows at most. Every % and every delta uses `dropsGap`, the paired difference
  (`paired_dps_diff_to_baseline`) on a row with a paired error and a paired difference, 0 on a row that sims as the
  current gear (`simsAsBaseline`), and the gap between the averages only on any other row, never
  `row.avg - current.avg`: a cached row pairs with the baseline of the run that stored it, and a row ends at its own
  count while the baseline runs on, so its average can sit below the current gear's while its paired difference is an
  upgrade. A paired row, and one that sims as the current gear, shows the current gear's DPS plus its `dropsGap`,
  ± `ROUND_Z95` × its paired error; the current gear's row and any other row show their own mean and ±
  (`dropsRowDps`). The items, an item's rows and the Items view's rows go by `dropsGap`, largest first, and the CSV keeps that order under
  either Order by. The CSV's
  `diff` and `diff_pct` take it too, and the margin at the row's own iteration count. An upgrade is a row `dropsGap`
  puts above the current gear and `isTiedWithBaseline` tells apart from it. An item's best row is its proven upgrade
  with the largest gain, else its row with the largest gain. The summary's Best drop tile is `best`, the single upgrade with the largest gain; its
  Farm first tile is `DropsSummary.farmFirst`, the Recommended order's first card whatever order the view shows, with
  "N of M drops" as the card counts them. It is null when no card holds an upgrade, and the tile then shows a dash
  beside a best drop. M in "N / M" counts the card's strip, the source's worn items too.
- The Drops cache (`ui/sim/cache/drops_cache.ts`, its own IndexedDB database `__forever_drops-cache`, apart from the
  reforge cache's): a rerun sims only the picks no earlier run under the same request simmed. A pick's candidates hold
  no other pick (`single_change` places one new item against the worn gear), so the cache is per pick. The key
  (`dropsCacheKey`) is the request `Sim.makeBulkSimRequest` builds, with its request ids, the player's database and
  `BulkSettings.items` cleared, seed included, plus `CURRENT_API_VERSION` and `BUILD_INFO.commit`, then `:<item id>`.
  A local dev flow (`vite serve` in `make devmode`, `vite build -m development --watch` beside the air-rebuilt Go
  server in `make rundevserver`) names the commit it started on, which a Go edit does not move, so the cache holds only
  in a production build (`import.meta.env.PROD` and mode `production`) that names its commit (`dropsCacheOn`). A
  production build from a dirty tree still names its HEAD. Each entry holds the pick's rows: the slots each
  changes on the baseline as sent, avg, stdev, its own `n` and `sumSq`, and the paired error and difference to the
  baseline; a pick that made no candidate holds an empty list. `runBulkBatch` reads every pick in one
  transaction (`dropsCacheHits`), sends the rest (`dropsUncachedRequest`), with every pick held an empty candidate list
  that sims the baseline alone and sends no bulk settings, and puts the held rows after the sim's
  (`withDropsCachedRows`). A held row has no `tieGroup`, which groups it with rows of the run that stored it, so it
  ties with the baseline by its paired error and with any other row by the unpaired test at its own `n`. Only a finished Drops request is stored (`storeDropsRows`), never a cancelled or failed one and never
  the Combined gain request; entries unused for 14 days go, and past 50 000 the least recently used (`deleteOldest` in
  `ui/sim/cache/idb_lru.ts`, which the reforge cache prunes with too). A failing database
  reads as nothing held and stores nothing.
- Combined gain (`dropsCombinedGain`, opt-in): once the Drops request finishes, `runBulkBatch` sends one more request
  with a set for every card with more than one upgrade (`dropsCombinedSets` in `model/drops/combined.ts`, which groups
  the cards as `DropsResults` does). A set is the card's upgrades worn together: each upgrade, largest gain first, takes
  its best upgrade row whose changed slots (by item id, against the current gear) no earlier pick took and whose items
  nothing left in the set excludes by Unique-Equipped or limit category (`itemsExcludeEachOther`, the rule equipping
  in the gear tab follows); the row brings every slot it changed, so the
  generator's hand rules carry over, and a ring may take the other ring slot. A card where fewer than two fit gets no
  set. The request sends the sets as `candidates` with `rankToBaseline` and `BulkSettings.create()`,
  deduped by gear key (two cards can share a set), so every set is a row. Its seed is its own, so each gain is the
  row's `dropsGap` against that request's own baseline, stored with its margin (`ROUND_Z95` × `pairedErrorToBaseline`,
  0 on an unpaired row),
  the baseline's DPS and the included and left-out ids in `dropsCombined` by card key. The card shows the gain and its ±
  as a % of that baseline and the run's current DPS plus the gain, with an info tooltip that names the set and any upgrade left out. A gain counts as proven (`isProvenCombined`) only when it clears its margin, the rule a single upgrade passes at `ROUND_Z95`; an unproven or unpaired gain stays grey and its tooltip says so. It reports through the same
  progress bar under its own title (no step row: the dialog freezes its rows at mount), and runs after the encounter
  push, so a cancel or error in it keeps the Drops results and restores the gear; every run clears `dropsCombined`.
- The Bosses view's Order by menu (`dropsOrderedGroups`, at the view only: `dropsSummary` takes Farm first from the
  Recommended order whatever the menu shows). Recommended is best gain first and cards with no upgrade last, and a run of cards whose best upgrade
  rows `buildTieChains` brackets together goes by upgrade share (N / M), then best gain. Biggest upgrade is
  `dropsSourceGroups`' order; Most upgrades goes by count, then share; Zone by the label's detail, Recommended within
  a zone; Combined gain, offered only while `dropsCombined` is set, proven sets first, then by the combined gain, the cards without one after
  by best gain. A stored Combined gain order reads as Recommended on a run without it and stays stored. Only
  Recommended numbers the cards; `DropsBossCard` dims on a null `best`.
- Equip from a Drops row or card icon equips in place and stays on the Upgrades side (`equipAndToast`); a Gear or
  Builds row's equip opens the gear tab (`equipAndAnnounce`). The Drops toast carries Run Drops again. That button holds
  the run button's gate (`canRunDropsBatch`, `bulkRunLimits`, Drops mode, sim ready), so it stays off until the equip's
  recount clears `combinationsPending`; it closes the toast and calls `runBulkBatch`, which takes the gear it starts on
  as the baseline.
- Drops rows show their DPS
  whatever the hide-damage display setting says, since every Drops output is a DPS ranking. In the CSV the `rank` column
  skips the current gear's row; Gear and Builds rank it like any other row. Drops has no Compare
  button and no encounter list, a Drops run having one encounter; its CSV export sits at the end of the view switch.
- `bulkRunMode` (`ui/features/bulk/model/mode.ts`, from power tools and the stored mode) is the one gate. `runBulkBatch`
  reads it, and `useBulkMode` derives `builds` and `drops` from it (`bulkRunsBuilds`, `bulkRunsDrops`) for the Setup
  pane, which in Builds shows `BulkBuildsColumns` and in Drops `DropsSetup` in place of the item picker. Outside
  Builds the Builds picks stay stored and count again on the way back. Each mode keeps its own last results and
  started flag (`gearResults`/`dropsResults`/`buildsResults`, `gearStarted`/`dropsStarted`/`buildsStarted` on the
  slice, by mode in `BULK_MODE_FIELDS`): a run writes only the mode it started in, and the Results pane, the encounter list, the CSV export and
  Compare read the shown mode's through `useBulkResults` (`bulkModeResults`). A mode that never ran shows the hint to
  run one. Compare encounters stays tied to power tools and two or more finished encounters.
- The Batch tab waits for the sim (`useSimReady`) before it reads the database, and Simulate stays disabled until then.
- **Builds column** (`BuildBundles`): a bundle is one gear set, one talents, one rotation and one Settings tab entry,
  and is the unit that runs. The Current bundle (the live gear, talents, rotation and settings) heads the list, ticked
  by default; unticked, it is stored as `current_unchecked`. The user's bundles follow in stored order, each labelled
  by the name the user gave it (`BulkBuildBundle.name`) or, without one, from its parts (`bulkBundleList`: "<gear set> ·
  <talents> · <rotation> · <settings>", a Current part as "Current gear", "Current talents" and so on). A named row's
  label tooltip lists the four parts, after the "Same as …" reason on a disabled row. It opens on the label's hover, and
  on the box's focus only when the row is disabled; the reason and the parts describe the box and the row's buttons for
  keyboard and screen reader users either way. Each row has a pencil that
  reopens the dialog on its picks and name (saving replaces the row and keeps its checked state) and an × behind a
  confirm. The Current bundle has neither and cannot be named. New bundle opens `BulkBundleDialog` with an optional
  Name, whose placeholder is the label the picks give, over four pickers, Gear set, Talents, Rotation and Settings,
  each offering Current, then the spec's presets, then the user's saved entries (`bundleOptions`). The name is saved
  trimmed. Save is off while all four picks are Current, and while the name matches another bundle's label, the
  Current bundle's included, whatever its case (`takenBundleLabels`, `bundleNameTaken`); a stored ref no option holds
  starts its picker at Current. A part may sit in any number of bundles. A gear set preset is listed only when the
  player can load it (`enableWhen`), brings no bonus stats, and its `onLoad` never runs; a grouped one shows and runs
  as "<name> (<group>)", and its stored ref carries the group. Deleting a bundle moves focus to New bundle. A disabled
  "Same as …" row, here and in the Encounters column, keeps its box in the tab order (the kit `BooleanPicker`'s
  `focusableWhenDisabled`) and shows its reason on the box's focus as on the label's hover (`labelTooltipPlace`):
  right of the label in the Encounters column, below the row in the bundle list, clear of the row's pencil and ×.
- Bundle duplicates go by content (`flaggedBundles` in `bundles.ts`): gear identity, bonus stats, talents string, the
  rotation as picked (`rotationKey` in `rotations.ts`, so the current rotation and a saved one holding the same list
  stay apart) and the settings as `applyBulkSettings` sends them (`settingsContentKey`: an item swap that is off reads
  as none, and an entry without spec options reads with the live ones through `withLiveSpecOptions`), the current
  settings read by `useCurrentSettings` (`readSavedSettings` at run start). A bundle with the content of the Current
  bundle while that is ticked, or of an earlier checked one, is disabled and shown unchecked, "Same as <bundle>", keeps
  its stored `checked`, and does not run or count. With the Current bundle unticked, a copy of it runs.
- `bulkBuildPlan` gives `sameAs`, each bundle that does not run by stored index with the earlier running bundle it
  sims the same as (a twin of a twin resolves to the running one; -1 for the Current bundle), and the Builds column
  shows each disabled and unchecked, "Same as <bundle>", with its pencil and ×, like a content duplicate. A twin sims
  like an earlier running bundle once its rotations resolve (the same talents, the same settings by
  `settingsContentKey`, the current settings as the live ones from `BulkBuildReference.settings` and an entry without
  spec options with the live ones, and, per gear setup, the same gear identity, bonus stats and resolved rotation),
  such as an Auto and a Simple pick that generate the same list, or a settings entry that holds the live settings; a
  ticked Current bundle is always the earlier one, and an unticked one is not in the plans, so a twin of it runs. A
  merged bundle adds no setup to its group: an earlier bundle of the group already sends every one of its setups
  (`sentGearSetupKey` in `gear_setups.ts`), say gear that differs only by ring enchants under settings without
  Enchanting; it names the bundle that sends its first setup. Neither runs or counts.
- `pruneBulkBundles` runs from an effect in `BuildBundles` once the sim is ready, since no gear set is listed before
  then. It drops from storage every bundle with a saved part (`preset: false`) whose entry is gone, so a deleted or
  renamed entry does not bring the bundle back. A bundle whose preset part is not pickable stays stored, with no row,
  and does not run.
- Enchant presets sit under the bundles and apply to every bundle. Each slot keeps the gear set's own enchant (or
  none) or takes any fitting enchant a checked preset holds for it, as Gear mode's enchant pool does (Finger 1 for both
  rings, Main Hand for both hands), and every combination across the slots is a setup, the set with its own enchants
  first (`bulkGearSetups`). With no enchant preset checked, each gear set is one setup. An enchant preset with no
  enchants is not listed, and with none listed the column offers New preset. Saving the first preset removes New
  preset, so the dialog hands focus to the enchant picks list (`finalFocus`), whose first box is the new preset.
  `bulkGearSetSetups(player, enchantPicks)` builds each gear set's setups the first time a plan asks for them and hands
  them to every later bundle of that plan and to the next plan. It keeps setups only from the last plan, so a gear set
  the next plan does not hold drops its setups.
- **Encounters column** (`EncounterList`): a ticked list, the current encounter first, then the spec's preset
  encounters and the user's saved ones in the Saved Encounters panel's order; one with no encounter or no target is
  left out (`usePickableEncounters`, which the single sim's encounter picker lists from too). The current encounter is checked by its empty ref in the stored refs, seeded on fresh storage, and runs
  unnamed. While the current encounter is ticked, an entry that sims like it (`bulkEncounterList` compares the
  encounters without their proto version, zone or target names) is disabled and shown unchecked, "Same as Current
  encounter", keeps its stored state, and does not run or count; with the current encounter unticked it runs under its
  own name. A later entry with the content of an earlier checked one is disabled the same way, "Same as <encounter>".
  A tick rebuilds the stored refs from every pickable ref (`checkedRefsAfter`), so their order follows the list.
- The plan (`builds.ts`): `bulkBundleRuns` gives the Current bundle first while it is ticked, then every checked
  bundle the list shows that duplicates none, in list order. An unticked Current bundle does not run, and nothing sims
  the live setup. `bulkBundlePlans(bundles, setupsOf)` gives each bundle its gear set's setups. `bulkBuildPlan` leaves
  the twins out and groups the bundles with the same talents, rotation and Settings picks by ref (`buildKey`), in the
  order of each group's first bundle. A group runs under that bundle's talents, rotation and settings, so a gear setup
  only ever sims with its own bundle's, and setups never collapse across groups. Within a group, setups equal by gear
  identity and bonus stats run as the first, and the group splits into one request per bonus stats and resolved
  rotation its setups give (`BulkSimOverrides.build`: talents string, rotation, bonus stats). Resolved rotations
  compare by what the sim reads (`simmedRotationKey`), so an Auto and a Simple pick that generate the same list are
  one request. Ring enchants are stripped per group by its settings' professions (Enchanting in the settings entry,
  the live professions for the current settings), each setup keeping the gear it holds as `ownGear`
  (`gearSetupsSentWith`). Encounter outer, group inner, each encounter's group one step; the requests do not depend on
  the encounter.
- A ticked Current bundle's group is group 0, and its first request is the reference request: the split with the
  live bonus stats and the rotation the live gear resolves to, or an empty one, sent without `baselineGear`, so its
  baseline is the live gear as equipped, the reference row every bundle ranks against. Its candidates leave out a
  setup that wears the live gear, which the baseline stands for. The live gear goes to the Current bundle's group by
  its index (-1), never by group number: with the Current bundle unticked there is no reference request. Every other
  request sims its first setup as its baseline (`baselineGear`, `BulkBuildRequest.baselineSetup`) and the rest as its
  candidates, so no request sims gear outside its own bundles.
- Simple and Auto rotations resolve through `Player.getResolvedAplRotationForBuild` once per rotation pick, talents and
  items without enchants (`generatorGearKey` in `builds.ts`), at run start and for the shared plan. That holds because
  no spec's rotation generator reads an enchant: the generators read the talents and the main hand's hand type. A
  generator that reads an enchant needs the enchants in `generatorGearKey`. Encounters do not enter the resolve, and a
  custom APL goes out as it is.
- `BulkSimOverrides.encounter` replaces the whole encounter on the request copy only. `BulkSimOverrides.build` sets the
  talents, rotation and bonus stats; a Simple rotation also sends its own `hpPercentForDefensives` (as
  `player.cooldowns`), and an Auto or APL one keeps the live threshold. `BulkSimOverrides.settings` is
  the Settings tab entry a request runs under; the current settings send none. `applyBulkSettings` writes the fields
  `applySavedSettings` loads, with its defaults: raid, party and player buffs, debuffs, consumables, race,
  professions, item swap, reaction time, channel clip delay, facing, distance and healing model, and the entry's spec
  options (`SavedSettings.spec`, the arms of `Player.spec`) when it has them for the live spec (`isSameSpecArm`); an
  entry saved without them, one holding another spec's, a spec settings preset that sets none, or an item swap preset
  (it never carries them) keeps the live ones, and `withLiveSpecOptions` (`ui/sim/proto/spec_functions.ts`) keys it
  with them; the Saved Settings panel marks such an entry active with them too. A field `applySavedSettings` gains is
  added there too.
- The run card (`CombinationsCount`, given the plan's count through `useBulkBuildsPlan`) shows the gear setups the
  running bundles hold, "N bundles × M encounters" with "K runs", and the total iterations. N counts the Current
  bundle while it is ticked and leaves out every bundle in `sameAs` (`bulkRunningPlans`); K counts the requests after
  splits. With the Current bundle unticked and no other bundle ticked, the card counts 0 bundles, shows the Builds
  hint and keeps Simulate off. With runs but only one build in total, it shows "Tick a second build to compare." and
  Simulate stays off. The iterations limit applies per request. Simulate needs no request over the
  combinations limit, and with power tools on none whose estimated iterations pass the iterations limit either
  (`canRunBatch`, `canRunBuildsBatch` in `selectors.ts`). Without power tools Gear gates on the combinations limit
  alone: past the iterations limit the card warns, without the Top results hint, and the batch still runs. Builds
  needs power tools, so it always gates. The card estimates every request with the batch's top results
  (`bulkBuildsCount`, and in Gear mode `bulkGearIterations` from the combination count). A request that shows every
  candidate costs 10,000 per candidate and the baseline in the estimate: with All, from 100 candidates a request passes
  the browser's 1,000,000 limit, the card warns, and Simulate is off. With power tools on, the warning ends with a
  hint to lower Top results. A stored negative top results loads as its mode's default. A column with nothing ticked
  leaves no run, and the card names each such column ("Tick at least one row under Builds", "… under Encounters").
- `rankEncounterResults` (`results.ts`) merges an encounter's requests into one list: the batch's top results across
  all of them (every row with All), plus the current gear's reference row, under the Current bundle's talents,
  rotation and settings, when a request is the reference request (`BulkFinishedRequest.reference`). Compare gives
  every ranked set a row. Only rows from the reference request keep the backend's paired errors; the others fall back
  to the unpaired test, and the tie test uses the fewest iterations of any request. Any other request's baseline is a
  row of its own setup (`BulkFinishedRequest.setups.baseline`, at that request's reference DPS). With the Current
  bundle unticked there is no reference request: the top results are setup rows alone, every row is unpaired, and the
  best row is the reference (`originalGearResults`, with `BulkResults.referenceIsCurrent` false). The best row shows
  no delta but keeps its items and Equip; only the current gear's row reads "Current gear" over its DPS and hides
  both. Every other row shows its loss against the reference with the usual delta and significance colours. Every
  delta's percentage, in the rows, the encounter list, the CSV's `diff_pct` and Compare, is of the reference's DPS
  (`formatDeltaText` in `ui/sim/utils/format.ts`, shared with the results sidebar): 1000 → 800 and 1000 → 1200 both
  read 20%. Rows list their item changes against the gear worn when the batch ran (`BulkResults.currentGear`),
  whichever row is the reference. A Builds row is only one a setup stands for, any other is dropped, and each carries
  its request's talents, rotation and settings. A setup that wears the current gear under other talents, rotation or
  settings reads "No gear changes". A row carries the setup's own gear (`BulkGearSetup.ownGear` when the request sent
  it without ring enchants), so one setup keys alike under every encounter and Compare gives it one row. A row's key
  (`bulkResultKey`) is its gear identity, bonus stats, talents string, rotation as picked and settings as sent.
  `results` holds one entry per finished encounter, the current one first, kept only when all its requests finished.
- A Builds row shows four pills, gear, talents, rotation and settings, each its part's name behind a kind icon
  (the kind as screen reader text), a Current part as "Current gear", "Current talents" and so on. A row from a named
  bundle shows one pill with the name in their place, its tooltip listing the four parts (`BulkSetupLines`) and a
  hidden copy of them as its description (`bulkSetupText`). `bulkBuildPlan` carries the name on copies of the bundle's
  gear setups (`BulkGearSetup.bundle`), so a setup two bundles send carries the first sender's. "N enchants differ"
  follows the gear pill when the setup changes any of the set's own enchants (`changedEnchantLabels`, the slots and
  enchants listed on hover, `BulkEnchantsDiffer`, as in Compare). Hovering or focusing the talent pill opens a tooltip
  (`BulkTalentsGrid`) with every talent that holds a point, as its icon and rank under its tree's name and points, the
  talent's name as screen reader text. The talent pill and the enchant count each carry a hidden copy of their
  tooltip as their description (`bulkTalentsText` for the talents), since a screen reader does not reach the tooltip.
  Equip (`equipAndAnnounce` in Gear, Builds and Drops: `equipBulkResult`, then the gear tab and a toast) applies, in
  one `batch`, the gear, talents, rotation and bonus stats of the row's gear setup, and the row's settings; a row
  under the current settings leaves the live settings alone. A row with no gear
  setup, every Gear-mode row and the Builds reference row, applies the gear only and leaves the talents alone. The
  CSV (`results_csv.ts`) has the columns `encounter`, `duration`, `variation`, `rank`, `current_gear`, `dps`,
  `dps_margin_95`, `diff`, `diff_pct`, `talents`, `talents_string`, `gear_set`, `changed_enchants` ("Slot: Enchant"
  per changed enchant, joined by "; "), `rotation`, `settings` and `bundle` (the bundle's name, empty without one),
  then four per slot. `diff` and `diff_pct` are
  against the reference row, and `current_gear` marks a row that wears the gear worn when the batch ran.
- Stored per spec: `bulk-build-bundles.v1` (`BulkBuildBundles`: the bundles in list order with their checked state and
  name, and `current_unchecked`), `bulk-encounters.v1` (`BulkEncounterSelection`: the checked encounter refs in list order),
  `bulk-build-enchant-presets.v1` (the enchant presets checked in Builds, apart from Gear mode's pick in
  `bulk-enchant-presets.v1`), `bulk-mode.v1` and `bulk-batch-encounter.v1` (the Batch encounter ref). None of the
  Builds picks bumps the slice's `settings` counter. Drops' four keys are under Drops above.
- With two or more finished encounters and power tools on, the encounter list offers Compare encounters: a table
  (`compareMatrix` in `ui/features/bulk/model/results/compare.ts`) with the current gear's row, then every set's, and a column
  per encounter by fight length. Each cell is the set's gain over the current gear (in % of
  the current gear's DPS), tinted on a diverging scale (`gainTint`, five steps either way, each a fifth of the table's
  largest gain or loss), with the encounter's best outlined and a dashed gap where the encounter did not rank the set;
  its tooltip gives the rank, DPS, fight-to-fight spread and gain. With the Current bundle unticked there is no
  current gear's row: each column measures against its own best set, so that cell reads 0.00%, outlined, and every
  other a loss; the caption says so (`compare.table_caption_best`) and the legend runs from "Loss" to "No change". A
  set keeps one "S<N>" number across all encounters, by `bulkResultKey`. Under its number a Builds set names every
  part of its bundle, the gear set with the enchants it changes, the talents, the rotation and the settings, or a named
  bundle's name with the parts in its tooltip; a
  Gear-mode set lists the items it changes (`changedItemLabels`); rings or trinkets that only change places count as
  unchanged and the weapons compare hand by hand, as in the result rows (`ui/features/bulk/model/gear/swappable_slots.ts`).
- The Setup/Results tab strip spans the batch tab, and each pane has its own columns. Setup holds the settings
  sidebar, which in Builds is the run card alone. Results holds the ranking and the encounter list
  (`BulkEncounterResults`, a vertical, neutral-tone `ToggleGroup`), shown for one finished encounter too; picking a
  row shows that encounter's ranking. Each row gives the encounter's best DPS and its gain over the current gear;
  with the Current bundle unticked it gives the best DPS alone, under its own caption
  (`results.encounters_caption_best`). The list holds the CSV export, and Compare encounters from two encounters on.
- Simulate Batch in Builds needs more than one build in total (`BulkBuildsCount.builds > 1`, each request's baseline
  and candidates), as Gear mode needs more than one combination. One build over two encounters still runs; with the
  Current bundle unticked, one bundle of one setup over one encounter is one build and stays off.
- Progress comes from the runner on both paths, at most one report every 100 ms, counted as `wowsims-core-mechanics`
  §Target ± runs says for many lanes; the fraction shown never falls. Its `ranking_step` is Narrow, then Sort, and the dialog titles
  them "Ranking gear sets: N → T" and "Sorting top T" from the lanes left and the request's shown rows T
  (`bulkRankingStepTitle` in `core_sim.ts`); in the narrow step the title reads "Sorting top T" from the first report
  that carried order counts (`total_pairs` above 0) on, though candidates outside the shown rows still run and the
  counts may fall back to 0, and in a report with no more candidates left than the shown rows, as at the cap. A
  `rankToBaseline` request (Drops) reads "Comparing N drops to your gear" throughout, N the items it sends
  (`BulkSettings.items`, the picks the cache does not hold), which a ring or a one-hander makes two candidates of, and
  its candidates on a request with none. With a Target ±, both ranking
  steps carry the widest ± among the baseline and the current shown rows, the baseline's alone with `rankToBaseline`,
  and its target (`precision_error`,
  `precision_target`; both 0 with a count), and with power tools a one-step batch's dialog reads it, "±0.31% → 0.20%",
  in place of the iterations (`simProgress`), the target alone before the first decision. Once the baseline and every
  shown row meet the Target ± (`meetsPrecision`), the run goes on until the order is settled, and the line reads
  "Order: 15 of 20 pairs settled" (`sidebar.precision.running_order`). Go makes that switch: it sends `settled_pairs`
  and `total_pairs` (in `ProgressMetrics` natively, in `BulkRankingDecideResult` from the session) only while the
  target is met, from the result floor, and 0 and 0 otherwise and with a count; the dialog shows the order line
  whenever the total is above 0. The total is the shown rows' adjacent pairs plus one for each candidate still live
  outside them, a comparison against the cutoff, and the settled count is the adjacent pairs settled at the last
  decision (`countPairs`), so it can fall between rounds and reads all of them only as the run ends. With
  `rankToBaseline` the total is every candidate and the settled count the candidates whose pair with the baseline
  settled. The dialog's bar reads the whole batch: the finished steps plus the running step's held fraction,
  over the steps, in thousandths with a percent readout floored, so it shows 100 % only at the end. A batch of more than one step lists its steps
  in the progress dialog as a table (`BulkProgressSteps`: Encounter, Settings, Talents, Rotation, status), one row per
  encounter and bundle group, named from the group's first bundle; Gear mode is one step and shows none. Each row
  carries its own progress line (`ProgressTrackerBar variant="line"` over the row separator), named by its encounter
  and talents ("Run progress: <encounter>, <talents>"): each request's completed iterations over its total, held so
  it never falls (`requestIterationsProgress`), each request weighted by `estimateBulkSimIterations` of its candidates
  (`steps.progress` in `run.ts`). `steps.groups` holds each step's group, and `batchSecondsRemaining` predicts a step
  from its group's latest finished step, scaled by their weights, so the time left shows once every group has finished
  a step, after the first encounter. A one-step run, every Gear run included, has no finished step to predict from, so
  it shows the run's own time left under its bar. Both time lefts read `ProgressMetrics.projected_iterations`, the
  rule's total before the runner lowers it to hold the fraction shown, so they rise with the projection where the bar
  holds: the one-step run's in `simProgress`, the running step's through `steps.projectedProgress`.

## Validation

```bash
make proto      # after a proto change
make go-to-ts   # after changing an exported constant or slot map in sim/core/bulk
go test -tags with_db -count=1 ./sim/core/bulk ./sim/web
npx vitest run ui/features/bulk ui/sim/bulk ui/sim/wasm/bulk_sim ui/sim/wasm/round_runner.test.ts \
  ui/sim/proto/buff_items.test.ts ui/features/enchant-presets \
  ui/sim/sim.test.ts ui/sim/cache/drops_cache.test.ts ui/app/tabs/BulkTabBody.test.tsx ui/app/tabs/BulkTabBody.builds.test.tsx \
  ui/app/SimTabsSection.test.tsx
npm run type-check
```

Reproducibility: run the same `BulkSimRequest` twice through `BulkSimAsync` with the same seed; the results must
be bit-identical. For a request-database change, run a batch against the dev server, which has no `with_db`, not
only the Go tests.

A ruling, trap or workflow fact learned while using this skill is written down in the same change that uses it, where
`AGENTS.md` says: a comment at the code when one file owns the rule, this skill otherwise. A memory file is a pointer
to this skill, not a second copy.
