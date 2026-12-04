---
name: wowsims-bulk-sim
description: 'Use for any WoWSims Forever bulk sim ("Batch" tab) work, whether it runs natively, on the server or in the browser: candidate generation from BulkSettings and the enchant presets, Builds mode (bundles of gear set, talents, rotation and settings, run over ticked encounters), the ranking of the candidates (its rule in Go, the session one wasm worker holds, culling, the ceiling and settling the shown rows), content-derived seeds, paired errors and tie groups in the results, progress, abort, combination counts, and the item database a bulk request carries to the workers. Also use it when a change to the sim request or its SimDatabase could reach a batch run. The gear optimizer (EP, stat caps, HiGHS) is `wowsims-reforge-optimizer`; React and store work outside the bulk feature is `wowsims-ui`.'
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
  slots), `item_keys.go` and `item_rules.go` (dedupe, equip rules), `candidates.go` (the `BulkCombinationCount`,
  `BulkCandidates` and `EnsureBulkSimCandidatesGenerated` entry points).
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
  `results/tie_chains.ts`, `gear/settings.ts`; components under `ui/features/bulk/components/`; the tab is
  `ui/app/tabs/BulkTabBody.tsx`. `ui/sim/settings/bulk_settings.ts` stores the settings, the enchant presets, the
  mode and the Builds picks.
- Builds mode, `ui/features/bulk/model/builds/`: `builds.ts` (the planner: `bulkGearSetSetups`, `bulkBundlePlans`,
  `bulkBuildPlan`, `bulkPlanRuns`, `bulkBuildsCount`), `bundles.ts` (the bundle list, its rows and storage),
  `encounters.ts`, `settings_entries.ts`, `gear_sets.ts`, `enchant_picks.ts`, `gear_setups.ts`, `talents.ts`,
  `rotations.ts`, `saved_refs.ts`; its results in `ui/features/bulk/model/results/` (`results.ts`, `results_csv.ts`,
  `compare.ts`). The plan, its `sameAs` and the count are built once per change in `ui/features/bulk/context/BulkBuildsContext.tsx`: `BulkBuildsProvider` wraps the Setup
  pane in `BulkTabBody.tsx`, and `useBulkBuildsPlan` (null outside Builds) hands them to the Builds column and the run
  card.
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
- Game rules the generator encodes: no reforging, gems or sockets (an `ItemSpec` is id, random suffix and
  enchant); no Titan's Grip, so a two-hander never shares the hands with an off-hand; the Ranged slot iterates like
  any non-weapon slot.
- A ring enchant needs Enchanting. For a player without it, `slotSpec` strips both ring slots' enchants, the
  baseline's and a selected ring's own, so no two candidates differ only by a ring enchant.
- The combination table resolves each choice's item once per physical slot, and a candidate's item specs share
  one backing array; keep per-candidate allocations out of that loop.

## Enchant presets

The bulk sim crosses enchants through its checked enchant presets. `enchantPresetPool` turns them into
`BulkSettings.enchants` on every Gear-mode request (Finger 1 stands for both rings; Main Hand enchants go to both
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
  same iterations, the order the rule settled. The precision rule is the request's own setting, as Simulate sends it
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
  `target_error_pct` (0 with a count) and the widest ± among them and the baseline in `observed_error_pct`. The results UI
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
- Builds mode and multi-encounter runs plan in TypeScript and send plain requests, each one ranking.
- `all_results` ranks every candidate, generated ones too, and the sim resolves it to its candidate count, so native
  Gear runs need no count from the UI. Both modes send the batch's top results (`BulkSimOverrides.topResults`) through
  `Sim.runBulkSim`: an override of N goes out as `top_results` N, an override of 0 (All) sets `all_results`, and with
  no override the request carries `top_results` 0 and no `all_results`, which the sim defaults to
  `BulkSimDefaultTopResults` (5).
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
- `rounds.Z95` (`sim/core/rounds/rule.go`) is the single significance threshold, the 95 % z the Target ± check
  uses; `zTest` and `stDevToConf95` in `ui/sim/utils/math.ts` read the generated `ROUND_Z95`.

## Seed and results display

- `runBulkSim` hashes the baseline gear as sent (`baselineGear` when given, else the live gear), `BulkSettings` and,
  when one is passed, the explicit candidate list (each serialized and hashed, the digests combined) into
  `simOptions.randomSeed`: the same setup reproduces bit-identical results, any change draws a fresh sample. The
  encounter, settings and build overrides stay out of the hash, but a settings entry without Enchanting strips the
  ring enchants from the baseline and the candidates, which are hashed, so the seed moves with it. A fixed RNG seed
  takes precedence, and `lastUsedRngSeed` records the seed actually used.
- `buildTieChains` boxes each row with the rows below it that tie with it, and a row joins a box only by its test
  against the box's first row. Two rows that carry a tie group tie when the groups match, so a row the UI drops does
  not split a group. The baseline row takes the Z95 test on the other row's `pairedErrorToBaseline`, and joins a box
  whose first row shares its tie group with the first row below the baseline that carries one. Any other pair, rows of
  another request in Builds, takes an unpaired `zTest`. A row that heads a box can split a tie group: the baseline
  above a group's first row, tied with it but not with the second, boxes with the first alone. Each row's ± is `stDevToConf95`, the unpaired error of its own
  mean, a different quantity from the grouping test.
- A result row draws only the slots whose item differs from the current gear, in slot order, each with its slot's
  name under it. A slot whose pair's two items only changed places (rings, trinkets) counts as unchanged, as in the
  Compare dialog (`itemSlotUnchanged`). The weapons compare hand by hand, since a weapon's hand changes its damage, so
  a hand swap draws both. A slot holding the same item with another enchant
  renders `GearChangeIcon`; a new item renders plainly; a slot the set empties renders an empty cell. Starting a run clears its mode's results and returns to the
  Setup pane; a finished run opens Results. Switching modes leaves Setup or Results open as it is (`BulkTabBody`).
- The batch has two modes. Gear crosses the picked items and the enchant presets under the current encounter,
  settings, talents and rotation. Builds has two columns (`BulkBuildsColumns`), Builds and Encounters, the first the
  wider, and runs every ticked bundle on every ticked encounter. Picking one is a power tool (`showPowerTools` in the
  UI slice): with power tools on, the top navigation's batch tab still reads "Batch" and opens a menu of the two modes
  on mouseover, on a tap on a touch screen, or on Enter, Space or ArrowDown (`BulkModeMenu`, the kit `Menu` with
  `openOnHover` that Import and Export use, around the tab through `TabNavTab.renderTab`). Clicking the tab opens the
  batch tab in the current mode and does not toggle the menu, which would keep it open after the pointer leaves;
  picking a mode sets it and opens the batch tab. With power tools off the tab is a plain "Batch" and the batch runs
  in Gear mode. The mode is `BulkSlice.mode`, stored per spec under `bulk-mode.v1` (default Gear), and outlives power
  tools being turned off.
- `bulkRunsBuilds` (`ui/features/bulk/model/mode.ts`, power tools on and mode Builds) is the one gate, read by
  `runBulkBatch` and, through `useBulkMode`, by the Setup pane, which in Builds shows `BulkBuildsColumns` in place of
  the item picker. Outside Builds the Builds picks stay stored and count again on the way back. Each mode keeps its
  own last results and started flag (`gearResults`/`buildsResults`, `gearStarted`/`buildsStarted` on the slice): a run
  writes only the mode it started in, and the Results pane, the encounter list, the CSV export and Compare read the
  shown mode's through `useBulkResults` (`bulkModeResults`). A mode that never ran shows the hint to run one. Compare
  encounters stays tied to power tools and two or more finished encounters.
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
  encounters, My encounters (the encounter planner's list, read from the same per-spec key as the encounter dropdown) under the
  dropdown's label, and the user's saved ones in the Saved Encounters panel's order; one with no encounter or no target
  is left out. An entry of My encounters is checked by a ref with `my_encounter` set, so it stays apart from a saved
  encounter of its name, and a deleted one has no pickable ref and drops out as a deleted saved one does. Two of one
  name with different content both run, and read alike in the results. The current encounter is checked by its empty
  ref in the stored refs, seeded on fresh storage, and runs unnamed. While the current encounter is ticked, an entry that sims like it (`bulkEncounterList` compares the
  encounters without their proto version, name, My encounters mark, zone, target names or an empty encounter plan) is disabled
  and shown unchecked, "Same as Current encounter", keeps its stored state, and does not run or count; with the current
  encounter unticked it runs under its own name. A later entry with the content of an earlier checked one is disabled the same way, "Same as <encounter>".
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
  Equip (`equipBulkResult`) applies, in one `batch`, the gear, talents, rotation and bonus stats of the row's gear
  setup, and the row's settings; a row under the current settings leaves the live settings alone. A row with no gear
  setup, every Gear-mode row and the Builds reference row, applies the gear only and leaves the talents alone. The
  CSV (`results_csv.ts`) has the columns `encounter`, `duration`, `variation`, `rank`, `current_gear`, `dps`,
  `dps_margin_95`, `diff`, `diff_pct`, `talents`, `talents_string`, `gear_set`, `changed_enchants` ("Slot: Enchant"
  per changed enchant, joined by "; "), `rotation`, `settings` and `bundle` (the bundle's name, empty without one),
  then four per slot. `diff` and `diff_pct` are
  against the reference row, and `current_gear` marks a row that wears the gear worn when the batch ran.
- Stored per spec: `bulk-build-bundles.v1` (`BulkBuildBundles`: the bundles in list order with their checked state and
  name, and `current_unchecked`), `bulk-encounters.v1` (`BulkEncounterSelection`: the checked encounter refs in list order),
  `bulk-build-enchant-presets.v1` (the enchant presets checked in Builds, apart from Gear mode's pick in
  `bulk-enchant-presets.v1`) and `bulk-mode.v1`. None of the Builds picks bumps the slice's `settings` counter.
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
  counts may fall back to 0, and in a report with no more candidates left than the shown rows, as at the cap. With a Target ±, both ranking
  steps carry the widest ± among the baseline and the current shown rows and its target (`precision_error`,
  `precision_target`; both 0 with a count), and with power tools a one-step batch's dialog reads it, "±0.31% → 0.20%",
  in place of the iterations (`simProgress`), the target alone before the first decision. Once the baseline and every
  shown row meet the Target ± (`meetsPrecision`), the run goes on until the order is settled, and the line reads
  "Order: 15 of 20 pairs settled" (`sidebar.precision.running_order`). Go makes that switch: it sends `settled_pairs`
  and `total_pairs` (in `ProgressMetrics` natively, in `BulkRankingDecideResult` from the session) only while the
  target is met, from the result floor, and 0 and 0 otherwise and with a count; the dialog shows the order line
  whenever the total is above 0. The total is the shown rows' adjacent pairs plus one for each candidate still live
  outside them, a comparison against the cutoff, and the settled count is the adjacent pairs settled at the last
  decision (`countPairs`), so it can fall between rounds and reads all of them only as the run ends. The dialog's bar reads the whole batch: the finished steps plus the running step's held fraction,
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
  ui/sim/sim.test.ts ui/app/tabs/BulkTabBody.test.tsx ui/app/tabs/BulkTabBody.builds.test.tsx \
  ui/app/SimTabsSection.test.tsx
npm run type-check
```

Reproducibility: run the same `BulkSimRequest` twice through `BulkSimAsync` with the same seed; the results must
be bit-identical. For a request-database change, run a batch against the dev server, which has no `with_db`, not
only the Go tests.

A ruling, trap or workflow fact learned while using this skill is written down in the same change that uses it, where
`AGENTS.md` says: a comment at the code when one file owns the rule, this skill otherwise. A memory file is a pointer
to this skill, not a second copy.
