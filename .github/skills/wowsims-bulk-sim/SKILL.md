---
name: wowsims-bulk-sim
description: 'Use for any WoWSims Forever bulk sim ("Batch" tab) work, whether it runs natively, on the server or in the browser: candidate generation from BulkSettings and the enchant presets, Builds mode (bundles of gear set, talents, rotation and settings, run over ticked encounters), the ranking of the candidates (its rule in Go, the session one wasm worker holds, culling, the ceiling and settling the shown rows), content-derived seeds, paired errors and tie groups in the results, progress, abort, combination counts, and the item database a bulk request carries to the workers. Also use it when a change to the sim request or its SimDatabase could reach a batch run. The gear optimizer (EP, stat caps, HiGHS) is `wowsims-reforge-optimizer`; React and store work outside the bulk feature is `wowsims-ui`.'
argument-hint: 'Describe the bulk sim flow, ranking or result behaviour, or validation task.'
---

# WoWSims Forever bulk sim

The bulk sim ranks gear sets built from the worn gear plus the items and enchants the user selects. One Go
implementation (`sim/core/bulk`) generates the candidates and decides their ranking, a rule on the shared
rounds engine (`wowsims-core-mechanics` §Target ± runs). Natively Go runs the ranking whole. In the browser the page
schedules its blocks on the workers and one worker holds the ranking's session. So Go makes every decision on both
paths and TypeScript adds no floats.

## Where things live

- Protos: `proto/api.proto` (`BulkSimRequest`, `BulkSettings`, `BulkGearCandidate`, `BulkSimResult`,
  `BulkGearResult`, `BulkRankingStepMetrics`, `BulkCombinationCountRequest`, `BulkCandidatesRequest`). `BulkRankingStep`
  sends Narrow, then Sort, then Complete. Error ends a failed run. The session's messages are
  `BulkRankingOpenRequest`, `BulkRankingDecideRequest`, `BulkRankingBlock` and `BulkRankingCloseRequest` with their
  results.
- Candidate generator, in `sim/core/bulk`:
    - `generator.go` holds the selected items, grouped slot pairs and combination table.
    - `weapons.go` holds the main-hand/off-hand combos and the imbue adjustment.
    - `enchants.go` holds the enchant variants and `slots.go` the bulk slots.
    - `item_keys.go` and `item_rules.go` hold the dedupe and equip rules.
    - `candidates.go` holds the `BulkCombinationCount`, `BulkCandidates` and `EnsureBulkSimCandidatesGenerated` entry
      points.
- The ranking, in `sim/core/bulk`:
    - `ranking.go` holds the rule and its `BulkRanking*` constants.
    - `ranking_session.go` holds the session a wasm worker holds.
    - `metric.go` holds the values the ranking reads for its metric and the metric's direction.
    - `bulk_sim.go` holds `BulkSimAsync`, `runBulkRanking` on `core.RunLanes`, a lane's request and the result.
    - `statistics.go` builds a row's metrics from its values.
    - `progress.go` and `estimate.go` hold the progress and the estimate.
- Server: `sim/web/bulk.go` generates the candidates when the request carries none, then hands over to
  `bulk.BulkSimAsync`. `sim/web/main.go` wires `/bulkSimAsync`, `/bulkCombinationCount` and `/bulkCandidates`.
  `sim/wasm/main.go` exports `bulkSimAsync` (the ranking whole in one worker, on candidates the page sends),
  `bulkCombinationCount`, `bulkCandidates` and the session's `bulkRankingOpen`, `bulkRankingDecide` and
  `bulkRankingClose`.
- Request building:
    - `Sim.runBulkSim`, `getBulkCombinationCount` and `getBulkCandidates` in `ui/sim/sim.ts`.
    - `ui/sim/bulk/gear_database.ts` (the request's SimDatabase).
    - `ui/sim/bulk/utils.ts` (`dedupeGearSets`, `bulkRankingStepName`).
- Browser runner: `ui/sim/wasm/bulk_sim/index.ts` (`runConcurrentBulkSim`, Batch on `runLanes` with the session)
  and `estimate.ts` (the run card's estimate).
- Feature:
    - `ui/features/bulk/model/run/run.ts` (`runBulkBatch`, cancel, combination refresh), `run/core_sim.ts`,
      `results/tie_chains.ts` and `gear/settings.ts`.
    - Components are under `ui/features/bulk/components/`. The tab is `ui/app/tabs/BulkTabBody.tsx`.
    - `ui/sim/settings/bulk_settings.ts` stores the settings, the enchant presets, the mode and the Builds picks.
- Builds mode, `ui/features/bulk/model/builds/`: `builds.ts` (the planner: `bulkGearSetSetups`, `bulkBundlePlans`,
  `bulkBuildPlan`, `bulkPlanRuns`, `bulkBuildsCount`), `bundles.ts` (the bundle list, its rows and storage),
  `encounters.ts`, `settings_entries.ts`, `gear_sets.ts`, `enchant_picks.ts`, `gear_setups.ts`, `talents.ts`,
  `rotations.ts`, `saved_refs.ts`. Its results are in `ui/features/bulk/model/results/` (`results.ts`,
  `results_csv.ts`, `compare.ts`). The plan, its `sameAs` and the count are built once per change in
  `ui/features/bulk/context/BulkBuildsContext.tsx`. `BulkBuildsProvider` wraps the Setup pane in `BulkTabBody.tsx`.
  `useBulkBuildsPlan` (null outside Builds) hands them to the Builds column and the run card.
- Enchant presets: `ui/features/enchant-presets/` (model, `EnchantPresets` tiles and dialog).
- Generated, never hand-edited: `ui/sim/bulk/constants_auto_gen.ts` (slot maps) and
  `ui/sim/wasm/bulk_sim/constants_auto_gen.ts` (the ranking's minimum compare iterations and shown iterations, the
  result floor, the default top results). `make go-to-ts` writes them through
  `tools/database/gen_bulksim_constants.ts.go` from the exported consts in `sim/core/bulk`.
  The block size and the z values come from `ui/sim/wasm/rounds_constants_auto_gen.ts`
  (`tools/database/gen_rounds_constants_ts.go`, from `sim/core/rounds`).

## Native and browser paths

`Sim.runBulkSim` reads `isWasm()` for who generates the candidates. It reads `shouldUseWasmConcurrency()` for who runs
the ranking. The single sim, stat weights and the stat sweep use the same gate.

- **Native or server:** the request goes out with no candidates. Go builds them in process and runs the ranking whole.
  `EnsureBulkSimCandidatesGenerated` leaves out the combination equal to the worn gear, as the browser's dedupe does.
  `gearIdentity` compares item, random suffix and enchant per slot, rings and trinkets in either order, as
  `getGearIdentityKey` does. Nothing is emitted while the candidates are built, which can take minutes. So
  `sim/web/bulk.go` registers the abort signal before generating.
- **Browser (WASM workers):** the page asks the workers for the candidates (`getBulkCandidates`). It dedupes them
  against the baseline (`dedupeGearSets`, keyed by `getGearIdentityKey`).
    - With worker concurrency, the page runs the ranking on `runLanes` (`ui/sim/wasm/bulk_sim`). It sends one
      `raidSimAsync` per block of a lane. Per round it sends one `bulkRankingDecide` to the session on worker 0 with
      each block's values alone.
    - With one worker, or the concurrency setting below 2, the request goes whole to the worker's `bulkSimAsync`. That
      runs `bulk.BulkSimAsync` and generates no candidates.
- **Explicit candidates (Builds):** `BulkSimOverrides.candidates` skip generation on both paths
  (`EnsureBulkSimCandidatesGenerated` returns early, the browser skips `getBulkCandidates`). They are deduped against
  the baseline and go out with no `BulkSettings`. Go generates candidates only for a request with bulk settings and no
  candidates. So with the Gear-mode settings, Go would generate Gear-mode combinations for a request whose candidates
  all repeat the baseline.
- **The baseline:** `BulkSimOverrides.baselineGear` stands in for the live gear wherever `runBulkSim` reads the
  baseline: `player.equipment`, the seed hash, the `dedupeGearSets` check and the request database. Gear mode leaves
  it unset and sims the live gear. So does a Builds batch's reference request, which goes out only while the Current
  bundle is ticked.

Both paths decide by the same rule, so a change to the ranking is a change to `ranking.go` alone. A constant the
browser reads (the estimate's, the results' z) goes through `make go-to-ts` and is never copied by hand.

Both paths build each candidate's request, the baseline's included, from the base request: the candidate's
equipment, imbues adjusted to its weapons, `saveAllValues` on. A Settings entry's main-hand and off-hand stones
therefore go out as saved. `applyBulkSettings` fits only the swap stones, to the entry's swap weapons.

## The request database

Only `with_db` builds load every item (`sim/core/database_load.go`). The server binary (`go build ./sim/web`) and
the WASM build do not use the tag. So they know only the items in the request's `SimDatabase`. `go test -tags with_db`
sees every item. A green Go test therefore does not prove the request carries what it needs. The generator fails with
"selected bulk item … is missing from the database" for an item the request did not ship. Core code that reads an item
the player does not wear gets nil.

- In Gear mode the bulk database holds the baseline gear, `BulkSettings.items` (a selected spec's own enchant and
  suffix included) and the enchant pool. `makeBulkItemDatabaseFromSpecs` builds it on both paths. It is never built
  from the generated candidates. An id a generated candidate can carry reaches the workers only through
  `BulkSettings`.
- A Builds request builds it from its baseline (`baselineGear`, or the live gear when unset) and its explicit
  candidates (`makeBulkGearDatabase`). A settings entry adds its swap gear and the items its party buffs read
  (`applyBulkSettings` in `ui/sim/sim.ts`).
- It is merged into the player's database (`Database.mergeSimDatabases`), never assigned over it. The player's
  database already holds the items party buffs read (`addPartyBuffItems` in `ui/sim/proto/buff_items.ts`, e.g. the
  party Darkspear's item). Replacing it drops them silently. Any code path that rebuilds `player.database` either
  merges into it or calls `addPartyBuffItems` afterwards, as `runSim` with `options.gear` does.

## Candidates

- The baseline is `base_request.raid.parties[0].players[0].equipment`. `BulkGearCandidate.index` is a candidate's
  stable identity through the ranking.
- `rawCombinations` is the mixed-radix index space of the combination table. `combinations` is the runnable count
  the UI shows. There is no set-bonus filter, so the two are equal for `BulkCombinationCount`. The count carries no
  iterations: the UI estimates the run card's iterations itself with the picked top results.
- Slot eligibility goes through `core.EligibleSlotsForItem` (shared with item swap), spec lookup through
  `core.PlayerProtoToSpecSafe`, request validation through `newGeneratorFromRequest`.
- Hand swap (`initSelectedItems`): with no weapon selected, the worn weapons stay in the hands they are worn in.
  Once any weapon is selected, a dual-wielder's worn weapons join the hand-weapon pool and every allowed
  main-hand/off-hand order is a candidate.
- Game rules the generator encodes:
    - No reforging, gems or sockets (an `ItemSpec` is id, random suffix and enchant).
    - No Titan's Grip, so a two-hander never shares the hands with an off-hand.
    - The Ranged slot iterates like any non-weapon slot.
- A ring enchant needs Enchanting. For a player without it, `slotSpec` strips both ring slots' enchants, the
  baseline's and a selected ring's own. So no two candidates differ only by a ring enchant.
- The combination table resolves each choice's item once per physical slot. A candidate's item specs share one backing
  array. Keep per-candidate allocations out of that loop.

## Enchant presets

The bulk sim crosses enchants through its checked enchant presets. `enchantPresetPool` turns them into
`BulkSettings.enchants` on every Gear-mode request. Finger 1 stands for both rings, and Main Hand enchants go to both
hands. The pool is derived, never stored, and sorted so preset order does not change the seed.

The presets live in the bulk slice (`enchantPresets`, storage key `bulk-enchant-presets.v1`). Checking a preset, or
saving or deleting a checked one, bumps the slice's `settings` counter so the combination count refreshes. Builds
checks the same presets on its own (`bulk-build-enchant-presets.v1`) and pools them per slot on every bundle's gear
set in `gear_setups.ts`. That pick holds preset names, so renaming a preset carries its pick over and deleting one
drops it.

The preset dialog lists an enchant only when its phase is at most the picked one. The phase is the sim's, which the
gear picker uses too, so it starts at phase 1. A ticked enchant of a later phase stays listed, unless a row of the
picked phase shares its effect id. That row ticks with it.

The gear optimizer's "Use enchant presets" option reads the same presets. That is the only thing `BulkSettings`
and `ReforgeSettings` share. Keep the two apart in request shaping and serialization. The fit rule
(`core.EnchantAppliesToItem`, `core.FittingEnchantRow`) is shared with the optimizer too.

## The ranking

- Lanes: lane 0 is the baseline and lane i the request's i-th candidate with gear. Each lane runs blocks of
  `BulkRankingBlockIterations` (100, the runners' `rounds.BlockIterations`). Block k runs at seed `RandomSeed + k·100`,
  so block k of any two lanes pairs. A lane keeps its per-iteration values of the ranking metric. Comparisons are paired differences over
  the iterations both lanes ran, far tighter than a row's own stdev. A lane's blocks read neither
  `SimOptions.iterations` nor the base request's precision, as each block runs its own count. The ranking's finish
  reads them (`bulkRankingFinish`, below).
- Shown rows: `top_results` (`BulkSimDefaultTopResults`, 5, without one), every candidate with `all_results`, never
  more than the candidates. Live candidates rank by mean, equal means by lane. The cutoff is the last shown row, and
  the ranking culls against it for every N.
- Each round the ranking culls the candidates outside the shown rows against the cutoff:
    - From the first look at `BulkRankingMinCompareIterations` (100), a candidate leaves when its paired gap to the
      cutoff is past h(C) = m(C) + `BulkRankingLookGuard` (0.9) paired standard errors. Here
      m(C) = 1.35 · √2 · sqrt(max(1, log10(max(C, 10)))) rounded to six decimals, and C is the starting candidate
      count.
    - From `BulkRankingResultFloorIterations` (1,000), the cutoff's rank is no longer noise. From there, a candidate
      that sims the same as the cutoff in every iteration leaves (a duplicate drop).
    - From the same floor, a candidate that cannot beat the cutoff by more than the tie margin leaves (a tie drop). Let
      d be its paired difference to the cutoff and se its paired standard error. It leaves when se > 0 and h(C) · se − d
      ≤ the tie margin of the lower of the two means.
    - The tie margin is the request's Target ±, or `rounds.DefaultTargetErrorPct` (the UI's default target) with a
      count. It is the smallest difference the ranking tells apart in both steps.
    - Then the ceiling L(n) = max(shown + max(shown, 5), ceil(C · 100 / n)) drops the lowest means. It is a cost bound,
      not a test.
- Once no candidate outside the shown rows is live (the sort step), the shown rows and the baseline run on together.
  They stop at the first round from 1,000 iterations where two things hold. Every adjacent pair of shown rows is
  settled, and the baseline and every shown row meet the single sim's precision rule. They also stop at the cap. All
  leave in that round. Every shown row therefore ends at the same count and ranks by mean over the same iterations, the
  order the rule settled.
- The precision rule is the request's own setting, as Simulate sends it (`makeRaidSimRequest` with `precision`).
    - With Target ± each one's 95 % ± of the ranking metric is at most the target (`rounds.ErrorPct`).
    - With a fixed count each runs at least that count in whole blocks.
    - A precision whose target is 0 or below, or not a number, is an error (`validateBulkSimFinish`). So is a request
      with no precision and no count.
    - The ranking reads its own metric (below) whatever metric the precision names.
    - The ranking's cap holds over the count and the Target ±. The setting's Max and the cap a precision request carries
      in its iterations go unread.
    - A request with no candidate runs its baseline alone to the same rule.
- The ranking metric is `BulkSimRequest.metric`, a `PrecisionMetric`, DPS when unset.
    - DPS and HPS are the raid's. TPS, DTPS and TMI are the first player's (`bulkRankingValues`).
    - DTPS and TMI rank lower values first. `rank` orders by it, and `lead` turns a paired difference so that a positive
      mean is the first lane's lead. Cull and its forecast read `lead`. Settling a pair and the tie groups read the size
      of a difference, so they need no direction.
    - The Target ±, the tie margin and every row's metrics are the ranking metric's. `BulkSimResult.metric` names it. The
      result's `dps_metrics` and the step metrics' `*_avg_dps` fields keep their names and hold its values.
    - A metric the sim does not report for the player is 0 in every iteration. Every lane then sims the same, and the run
      ends at the result floor.
    - In the browser the page reads the same values per block (`bulkRankingValues` in `ui/sim/bulk/metric.ts`).
    - The run card's "Rank by" field picks it for both modes (`BulkSlice.metric`, stored per spec under
      `bulk-metric.v1`). It lists every metric for every spec. Each request carries it in `BulkSimOverrides.metric`.
    - `BulkResults.metric` carries it to the results. The rows, the encounter list and the Compare dialog name it. A
      delta's colour and a Compare cell's tint count a fall as the gain for DTPS and TMI. Builds ranks its merged rows
      by it (`rankEncounterResults`).
- A pair is settled in either of two cases:
    - Its order is clear, past `BulkRankingSettleZ` (3.0) paired standard errors or with no spread.
    - Its difference is measured to the tie margin: 3.0 paired standard errors are within the tie margin of the lower
      row's mean, whatever the gap.
- A pair so measured whose order is not clear has a gap of at most 3.0 paired standard errors, so at most the tie
  margin. A pair whose gap sits near half the margin settles as early as one with no gap. Each settles at
  (3.0 · its paired stdev / the margin)² iterations.
- While only the shown rows and the baseline run, the progress total is the worst case that is known. It takes every
  one of them to:
    - the count at which every unsettled pair's difference is projected to be measured to the tie margin, from its
      paired spread,
    - the cap, for a pair with no margin (a lower mean of 0 or below),
    - the single sim's projection (`rounds.ProjectedIterations`), for the one that needs longest (`finishAt`).

    The runner holds the fraction shown, so the bar can hold until the count catches up.

- In the narrow step the total is the estimate's guess until the result floor. The guess is the ceiling's field, then
  the shown rows and the baseline to `BulkRankingTopResultIterations`.
    - From the floor the total reads the values (`leaveAt`). Each candidate still live outside the shown rows runs to
      the count at which cull is expected to drop it. The count follows from its paired difference d to the cutoff.
    - That count is (h(C) · d's stdev / (d̄ + the tie margin of the lower mean))² in whole blocks. With no lower mean
      above 0 it is the same over d̄ alone. It is sooner where the ceiling leaves the candidate's rank no room.
    - Near the cutoff d̄ is about its own standard error early on. So the forecast moves between rounds for the first
      few thousand iterations. It names the end once the values settle.
    - The shown rows and the baseline run to `finishAt` over the shown rows' adjacent pairs, and not before the last of
      those candidates leaves. Both counts lie between the next round and the cap.
    - These pairs are computed for the forecast and the order's counts alone. No decision reads them. `pairs` stays
      empty while a candidate outside the shown rows runs.
- The cap per lane is `BulkRankingMaxIterations` (40,000). It is lowered in whole blocks. The lowering keeps the
  K = min(C, shown + max(shown, 5)) + 1 lanes that can reach the cap within `BulkRankingMaxValues` (16,000,000)
  values. The cap never goes under 1,000.
- Stated error:
    - A threshold drop drops a candidate against a rival that is no better at most α(C) = 2 · (1 − Φ(m(C))) of the time
      over the whole ranking. An adjacent shown pair is settled in the wrong order at most 5 % of the time. The walk
      tests in `ranking_test.go` (200,000 seeded Gaussian walks, one look per block) hold both.
    - A tie makes no order claim. It says the pair's difference is measured to the width of the Target ±. So an adjacent
      pair settled as a tie differs by at most about twice the Target ±. That is the gap seen plus 3.0 paired standard
      errors, each within the margin. A row and its tie group's first row further up are not measured to the margin. At
      the cap no pair need be measured to the margin.
    - A tie drop makes the like claim outside the shown rows. Given h(C) paired standard errors in its favour, the
      candidate beats the cutoff by no more than the tie margin. So it may leave while ahead of the cutoff by less than
      that.
    - A ceiling drop can drop a true contender among near-ties.
- The estimate is `estimateBulkSimIterations(C, shown)` in `estimate.go` and `estimate.ts`. Both use the same integer
  formula: 100 · Σ over k = 0..9 of (min(C, L(100·k)) + 1) + (shown + 1) · 9,000, with L(0) = C. Both sides pin 438,100
  for 1,000 candidates showing 5, 610,000 for 60 showing all and 93,600 for 100 showing 5. It gates Simulate, weights a
  batch's steps and is the progress bar's first total. Its 9,000 per shown row (`BulkRankingTopResultIterations` less
  the result floor) is a typical stop, not a bound. Shown rows end where every pair's order is clear or its difference
  is measured to the tie margin, and their ± meets the target. They run to the cap when a pair's paired spread is too
  wide to measure to the margin by then.
- The result holds:
    - the baseline and the shown rows by mean,
    - each row's metrics from its values (the minimum's and the maximum's seed is the run's seed plus the iteration
      index, the first maximum and the last minimum),
    - the paired errors over the iterations both rows ran,
    - `step_metrics` with a Narrow entry when candidates outside the shown rows ran and a Sort entry when the shown rows
      ran alone,
    - in the Sort entry, the Target ± the rows met in `target_error_pct` (0 with a count),
    - in the Sort entry, the widest ± among the rows and the baseline in `observed_error_pct`.
- The results UI reads each row's own `dpsMetrics.aggregatorData.n` for its ± and the unpaired fallback
  (`rowIterations` in `tie_chains.ts`).
- The session (browser):
    - `bulkRankingOpen` runs on worker 0, which a resize never removes, with the request at a non-zero seed.
    - One `bulkRankingDecide` goes per round, with block `round` of every live lane as values alone, 8 bytes a value.
    - The round that ends the ranking carries the `BulkSimResult` and closes the session.
    - `bulkRankingClose` runs in a `finally` on end, error and Stop.
    - Each of these ends the run with a plain error:
        - a round the session cannot decide,
        - a block's error,
        - a session the worker does not hold (it restarted).
    - A wasm sim yields to the event loop at each progress report. So the decision waits behind worker 0's block only
      until the next report, at most about 100 ms.
    - With `runLanes`' `decideWorker`, worker 0 waits for every pending decision before it takes its next block. Every
      other worker goes on with blocks of the lanes live meanwhile.
    - Lanes are built per block (`laneRequest`, natively `RunLanesOptions.LaneRequest`), so no request is held per
      candidate. A presimming tank's candidate keeps only the healing models its presim resolved to.
    - `take` cuts a finished block to its values when the runner files it under its round.
- Builds mode and multi-encounter runs plan in TypeScript and send plain requests, each one ranking.
- `all_results` ranks every candidate, generated ones too. The sim resolves it to its candidate count, so native Gear
  runs need no count from the UI.
- Both modes send the batch's top results (`BulkSimOverrides.topResults`) through `Sim.runBulkSim`:
    - An override of N goes out as `top_results` N.
    - An override of 0 (All) sets `all_results`.
    - With no override the request carries `top_results` 0 and no `all_results`. The sim defaults that to
      `BulkSimDefaultTopResults` (5).
- Top results: with power tools on, the run card holds a "Top results" number field and an All checkbox
  (`BulkTopResultsField`). They hold one value per mode (`gearTopResults`, `buildsTopResults` on the slice, stored per
  spec under `bulk-top-results.v1` as `BulkTopResults`, 0 for All). Gear defaults to 5 and Builds to All. With power
  tools off Gear ranks 5 whatever is stored, and Builds is not reachable (`bulkTopResults` in `top_results.ts`). A cap
  at or above a request's candidates shows every one. There is no narrow step. Every row and the baseline run together
  until every adjacent pair is settled or the cap. A lower cap culls to the top N. The control holds 1 up to the
  combinations limit (`BulkTopResultsFieldView`). That limit keeps it inside the request's int32. A
  `bulk-top-results.v1` blob that does not parse loads as nothing stored.
- Each top result ships `paired_error_to_baseline` (0 where the pair has no spread) and `tie_group`, counted from 1 in
  rank order. Rows are grouped top down. A row joins the current group while its paired difference to the group's first
  row is not past 3.0 paired standard errors. Otherwise it leads the next group. The test is `pastSettleZ`, the one that
  settles a pair's order. Two rows with the same values tie. So a gap between 1.96 and 3.0 paired standard errors shows
  as tied too. Each row gets one paired pass, so two neighbours across a group's edge can still tie with each other. The
  per-iteration values stay in Go. A row's metrics are built from them and never carry them.
- `rounds.Z95` (`sim/core/rounds/rule.go`) is the single significance threshold, the 95 % z the Target ± check
  uses. `zTest` and `stDevToConf95` in `ui/sim/utils/math.ts` read the generated `ROUND_Z95`.

## Seed and results display

- `runBulkSim` hashes three things into `simOptions.randomSeed`:
    - the baseline gear as sent (`baselineGear` when given, else the live gear),
    - `BulkSettings`,
    - when one is passed, the explicit candidate list (each serialized and hashed, the digests combined).

    The same setup reproduces bit-identical results. Any change draws a fresh sample.

- The encounter, settings and build overrides stay out of the hash. But a settings entry without Enchanting strips the
  ring enchants from the baseline and the candidates, which are hashed. So the seed moves with it. A fixed RNG seed
  takes precedence, and `lastUsedRngSeed` records the seed actually used.
- `buildTieChains` boxes each row with the rows below it that tie with it. A row joins a box only by its test against
  the box's first row.
    - Two rows that carry a tie group tie when the groups match, so a row the UI drops does not split a group.
    - The baseline row takes the Z95 test on the other row's `pairedErrorToBaseline`. It joins a box whose first row
      shares its tie group with the first row below the baseline that carries one.
    - Any other pair, rows of another request in Builds, takes an unpaired `zTest`.
    - A row that heads a box can split a tie group. The baseline above a group's first row, tied with it but not with
      the second, boxes with the first alone.
    - Each row's ± is `stDevToConf95`, the unpaired error of its own mean, a different quantity from the grouping test.
- A result row draws only the slots whose item differs from the current gear, in slot order, each with its slot's name
  under it.
    - A slot whose pair's two items only changed places (rings, trinkets) counts as unchanged, as in the Compare dialog
      (`itemSlotUnchanged`).
    - The weapons compare hand by hand, since a weapon's hand changes its damage, so a hand swap draws both.
    - A slot holding the same item with another enchant renders `GearChangeIcon`.
    - A new item renders plainly.
    - A slot the set empties renders an empty cell.
- Starting a run clears its mode's results and returns to the Setup pane. A finished run opens Results. Switching
  modes leaves Setup or Results open as it is (`BulkTabBody`).
- The batch has two modes:
    - Gear crosses the picked items and the enchant presets under the current encounter, settings, talents and
      rotation.
    - Builds has two columns (`BulkBuildsColumns`), Builds and Encounters, the first the wider. It runs every ticked
      bundle on every ticked encounter.
- Picking a mode is a power tool (`showPowerTools` in the UI slice).
    - With power tools on, the top navigation's batch tab still reads "Batch". It opens a menu of the two modes on
      mouseover, on a tap on a touch screen, or on Enter, Space or ArrowDown. The menu is `BulkModeMenu`, the kit `Menu`
      with `openOnHover` that Import and Export use. It goes around the tab through `TabNavTab.renderTab`.
    - Clicking the tab opens the batch tab in the current mode. It does not toggle the menu, which would keep it open
      after the pointer leaves. Picking a mode sets it and opens the batch tab.
    - With power tools off the tab is a plain "Batch" and the batch runs in Gear mode.
    - The mode is `BulkSlice.mode`, stored per spec under `bulk-mode.v1` (default Gear). It outlives power tools being
      turned off.
- `bulkRunsBuilds` (`ui/features/bulk/model/mode.ts`, power tools on and mode Builds) is the one gate. `runBulkBatch`
  reads it. The Setup pane reads it through `useBulkMode` and in Builds shows `BulkBuildsColumns` in place of the item
  picker. Outside Builds the Builds picks stay stored and count again on the way back.
- Each mode keeps its own last results and started flag (`gearResults`/`buildsResults`, `gearStarted`/`buildsStarted`
  on the slice). A run writes only the mode it started in. The Results pane, the encounter list, the CSV export and
  Compare read the shown mode's through `useBulkResults` (`bulkModeResults`). A mode that never ran shows the hint to
  run one. Compare encounters stays tied to power tools and two or more finished encounters.
- The Batch tab waits for the sim (`useSimReady`) before it reads the database, and Simulate stays disabled until then.
- **Builds column** (`BuildBundles`): a bundle is one gear set, one talents, one rotation and one Settings tab entry.
  It is the unit that runs.
    - The Current bundle (the live gear, talents, rotation and settings) heads the list, ticked by default. Unticked, it
      is stored as `current_unchecked`.
    - The user's bundles follow in stored order, which a drag of a row changes (`moveBulkBundle`, through the kit
      `Tree`'s sortable, so by mouse only). Each is labelled by the name the user gave it (`BulkBuildBundle.name`).
      Without a name, the label comes from its parts (`bulkBundleList`: "<gear set> · <talents> · <rotation> ·
      <settings>", a Current part as "Current gear", "Current talents" and so on).
    - A named row's label tooltip lists the four parts, after the "Same as …" reason on a disabled row. It opens on the
      label's hover, and on the box's focus only when the row is disabled. The reason and the parts describe the box and
      the row's buttons for keyboard and screen reader users either way.
    - Each row has a pencil that reopens the dialog on its picks and name. Saving replaces the row and keeps its checked
      state. Each row also has an × behind a confirm. The Current bundle has neither and cannot be named.
    - New bundle opens `BulkBundleDialog` with an optional Name, whose placeholder is the label the picks give. Four
      pickers sit under it: Gear set, Talents, Rotation and Settings. Each offers Current, then the spec's presets, then
      the user's saved entries (`bundleOptions`). The name is saved trimmed.
    - Save is off while all four picks are Current. It is also off while the name matches another bundle's label, the
      Current bundle's included, whatever its case (`takenBundleLabels`, `bundleNameTaken`). A stored ref no option
      holds starts its picker at Current.
    - A part may sit in any number of bundles.
    - A gear set preset is listed only when the player can load it (`enableWhen`). It brings no bonus stats, and its
      `onLoad` never runs. A grouped one shows and runs as "<name> (<group>)", and its stored ref carries the group.
    - Deleting a bundle moves focus to New bundle.
    - A disabled "Same as …" row, here and in the Encounters column, keeps its box in the tab order (the kit
      `BooleanPicker`'s `focusableWhenDisabled`). The row shows its reason on the box's focus as on the label's hover
      (`labelTooltipPlace`). The reason sits right of the label in the Encounters column. In the bundle list it sits
      below the row, clear of the row's pencil and ×.
- Bundle duplicates go by content (`flaggedBundles` in `bundles.ts`). The content is:
    - gear identity,
    - bonus stats,
    - talents string,
    - the rotation as picked (`rotationKey` in `rotations.ts`, so the current rotation and a saved one holding the same
      list stay apart),
    - the settings as `applyBulkSettings` sends them (`settingsContentKey`). An item swap that is off reads as none. An
      entry without spec options reads with the live ones through `withLiveSpecOptions`.
      The current settings are read by `useCurrentSettings` (`readSavedSettings` at run start).
- A bundle with the content of the Current bundle (while that is ticked) or of an earlier checked one is disabled. It
  is shown unchecked, "Same as <bundle>". It keeps its stored `checked`, and it does not run or count. With the
  Current bundle unticked, a copy of it runs.
- `bulkBuildPlan` gives `sameAs`, each bundle that does not run by stored index with the earlier running bundle it
  sims the same as. A twin of a twin resolves to the running one, and the Current bundle is -1. The Builds column shows
  each such bundle disabled and unchecked, "Same as <bundle>", with its pencil and ×, like a content duplicate.
    - A twin sims like an earlier running bundle once its rotations resolve. That needs the same talents and the same
      settings by `settingsContentKey`. It also needs, per gear setup, the same gear identity, bonus stats and resolved
      rotation. The current settings count as the live ones from `BulkBuildReference.settings`, and an entry without
      spec options counts with the live ones. Such twins come from an Auto and a Simple pick that generate the same
      list, or from a settings entry that holds the live settings.
    - A ticked Current bundle is always the earlier one. An unticked one is not in the plans, so a twin of it runs.
    - A merged bundle adds no setup to its group. An earlier bundle of the group already sends every one of its setups
      (`sentGearSetupKey` in `gear_setups.ts`). An example is gear that differs only by ring enchants under settings
      without Enchanting. The merged bundle names the bundle that sends its first setup.
    - Neither a twin nor a merged bundle runs or counts.
- A bundle with a part no entry holds stays stored and listed in place. It does not run and is not in the duplicate
  check. A saved part, or a preset no longer in the presets, reads "Missing" with a Fix link. A gear preset its
  `enableWhen` hides reads "Not available right now" and recovers by itself. The dialog keeps the missing pick, blocks
  Save on it, and can repair every bundle missing the same ref (`repairBulkBundles`). Broken rows stay hidden until the
  sim is ready.
- Enchant presets sit under the bundles and apply to every bundle.
    - Each slot keeps the gear set's own enchant (or none) or takes any fitting enchant a checked preset holds for it.
      The pick works as Gear mode's enchant pool does (Finger 1 for both rings, Main Hand for both hands). Every
      combination across the slots is a setup, the set with its own enchants first (`bulkGearSetups`).
    - With no enchant preset checked, each gear set is one setup.
    - An enchant preset with no enchants is not listed, and with none listed the column offers New preset. Saving the
      first preset removes New preset, so the dialog hands focus to the enchant picks list (`finalFocus`), whose first
      box is the new preset.
    - `bulkGearSetSetups(player, enchantPicks)` builds each gear set's setups the first time a plan asks for them. It
      hands them to every later bundle of that plan and to the next plan. It keeps setups only from the last plan, so a
      gear set the next plan does not hold drops its setups.
- **Encounters column** (`EncounterList`): a ticked list. The current encounter comes first, then the spec's preset
  encounters and the user's saved ones in the Saved Encounters panel's order. One with no encounter or no target is
  left out.
    - The current encounter is checked by its empty ref in the stored refs, seeded on fresh storage, and runs unnamed.
    - While the current encounter is ticked, an entry that sims like it is disabled and shown unchecked, "Same as
      Current encounter". `bulkEncounterList` compares the encounters without their proto version or target names.
      The entry keeps its stored state, and it does not run or count. With the current encounter unticked it runs under
      its own name.
    - A later entry with the content of an earlier checked one is disabled the same way, "Same as <encounter>".
    - A tick rebuilds the stored refs from every pickable ref (`checkedRefsAfter`), so their order follows the list.
- The plan (`builds.ts`):
    - `bulkBundleRuns` gives the Current bundle first while it is ticked, then every checked bundle the list shows that
      duplicates none, in list order. An unticked Current bundle does not run, and nothing sims the live setup.
    - `bulkBundlePlans(bundles, setupsOf)` gives each bundle its gear set's setups.
    - `bulkBuildPlan` leaves the twins out. It groups the bundles with the same talents, rotation and Settings picks by
      ref (`buildKey`), in the order of each group's first bundle.
    - A group runs under that bundle's talents, rotation and settings. So a gear setup only ever sims with its own
      bundle's, and setups never collapse across groups.
    - Within a group, setups equal by gear identity and bonus stats run as the first. The group splits into one request
      per bonus stats and resolved rotation its setups give (`BulkSimOverrides.build`: talents string, rotation, bonus
      stats).
    - Resolved rotations compare by what the sim reads (`simmedRotationKey`), so an Auto and a Simple pick that generate
      the same list are one request.
    - Ring enchants are stripped per group by its settings' professions (Enchanting in the settings entry, the live
      professions for the current settings). Each setup keeps the gear it holds as `ownGear` (`gearSetupsSentWith`).
    - The order is encounter outer, group inner, and each encounter's group is one step. The requests do not depend on
      the encounter.
- A ticked Current bundle's group is group 0, and its first request is the reference request.
    - The reference request is the split with the live bonus stats and the rotation the live gear resolves to, or an
      empty one. It is sent without `baselineGear`, so its baseline is the live gear as equipped, the reference row
      every bundle ranks against.
    - Its candidates leave out a setup that wears the live gear, which the baseline stands for.
    - The live gear goes to the Current bundle's group by its index (-1), never by group number. With the Current bundle
      unticked there is no reference request.
    - Every other request sims its first setup as its baseline (`baselineGear`, `BulkBuildRequest.baselineSetup`) and
      the rest as its candidates. So no request sims gear outside its own bundles.
- Simple and Auto rotations resolve through `Player.getResolvedAplRotationForBuild` once per rotation pick, talents and
  items without enchants (`generatorGearKey` in `builds.ts`). This happens at run start and for the shared plan.
  Leaving the enchants out of that key is safe because no spec's rotation generator reads an enchant. The generators
  read the talents and the main hand's hand type. A generator that reads an enchant needs the enchants in
  `generatorGearKey`. Encounters do not enter the resolve, and a custom APL goes out as it is.
- `BulkSimOverrides.encounter` replaces the whole encounter on the request copy only.
- `BulkSimOverrides.build` sets the talents, rotation and bonus stats. A Simple rotation also sends its own
  `hpPercentForDefensives` (as `player.cooldowns`), and an Auto or APL one keeps the live threshold.
- `BulkSimOverrides.settings` is the Settings tab entry a request runs under. The current settings send none.
    - `applyBulkSettings` writes the fields `applySavedSettings` loads, with its defaults. The fields are raid, party
      and player buffs, debuffs, consumables, race, professions, item swap, reaction time, channel clip delay, facing,
      distance and healing model.
    - It also writes the entry's spec options (`SavedSettings.spec`, the arms of `Player.spec`) when the entry has them
      for the live spec (`isSameSpecArm`).
    - These entries keep the live spec options:
        - an entry saved without them,
        - an entry holding another spec's,
        - a spec settings preset that sets none,
        - an item swap preset (it never carries them).
    - `withLiveSpecOptions` (`ui/sim/proto/spec_functions.ts`) keys such an entry with the live options. The Saved
      Settings panel marks it active with them too.
    - A field `applySavedSettings` gains is added to `applyBulkSettings` too.
- The run card (`CombinationsCount`) shows the gear setups the running bundles hold, "N bundles × M encounters" with
  "K runs", and the total iterations. It gets the plan's count through `useBulkBuildsPlan`.
    - N counts the Current bundle while it is ticked and leaves out every bundle in `sameAs` (`bulkRunningPlans`). K
      counts the requests after splits.
    - With the Current bundle unticked and no other bundle ticked, the card counts 0 bundles, shows the Builds hint and
      keeps Simulate off.
    - With runs but only one build in total, the card shows "Tick a second build to compare." and Simulate stays off.
    - The iterations limit applies per request. Simulate needs no request over the combinations limit. With power tools
      on it also needs no request whose estimated iterations pass the iterations limit (`canRunBatch`,
      `canRunBuildsBatch` in `selectors.ts`).
    - Without power tools Gear gates on the combinations limit alone. Past the iterations limit the card warns, without
      the Top results hint, and the batch still runs. Builds needs power tools, so it always gates.
    - The card estimates every request with the batch's top results (`bulkBuildsCount`, and in Gear mode
      `bulkGearIterations` from the combination count).
    - A request that shows every candidate costs 10,000 per candidate and the baseline in the estimate. With All, from
      100 candidates a request passes the browser's 1,000,000 limit, the card warns, and Simulate is off. With power
      tools on, the warning ends with a hint to lower Top results.
    - A stored negative top results loads as its mode's default.
    - A column with nothing ticked leaves no run. The card names each such column ("Tick at least one row under
      Builds", "… under Encounters").
- `rankEncounterResults` (`results.ts`) merges an encounter's requests into one list.
    - The list holds the batch's top results across all of them (every row with All). It adds the current gear's
      reference row, under the Current bundle's talents, rotation and settings, when a request is the reference request
      (`BulkFinishedRequest.reference`). Compare gives every ranked set a row.
    - Only rows from the reference request keep the backend's paired errors. The others fall back to the unpaired test,
      and the tie test uses the fewest iterations of any request.
    - Any other request's baseline is a row of its own setup (`BulkFinishedRequest.setups.baseline`, at that request's
      reference DPS).
    - With the Current bundle unticked there is no reference request. The top results are setup rows alone, and every
      row is unpaired. The best row is the reference (`originalGearResults`, with `BulkResults.referenceIsCurrent`
      false).
    - The best row shows no delta but keeps its items and Equip. Only the current gear's row reads "Current gear" over
      its DPS and hides both. Every other row shows its loss against the reference with the usual delta and significance
      colours.
    - Every delta's percentage is of the reference's DPS. This holds in the rows, the encounter list, the CSV's
      `diff_pct` and Compare (`formatDeltaText` in `ui/sim/utils/format.ts`, shared with the results sidebar). 1000 →
      800 and 1000 → 1200 both read 20%.
    - Rows list their item changes against the gear worn when the batch ran (`BulkResults.currentGear`), whichever row
      is the reference.
    - A Builds row is only one a setup stands for, and any other is dropped. Each carries its request's talents,
      rotation and settings. A setup that wears the current gear under other talents, rotation or settings reads "No
      gear changes".
    - A row carries the setup's own gear (`BulkGearSetup.ownGear` when the request sent it without ring enchants). So
      one setup keys alike under every encounter, and Compare gives it one row.
    - A row's key (`bulkResultKey`) is its gear identity, bonus stats, talents string, rotation as picked and settings
      as sent.
    - `results` holds one entry per finished encounter, the current one first. It is kept only when all its requests
      finished.
- A Builds row shows four pills, gear, talents, rotation and settings. Each pill shows its part's name behind a kind
  icon (the kind as screen reader text). A Current part reads "Current gear", "Current talents" and so on.
    - A row from a named bundle shows one pill with the name in their place. Its tooltip lists the four parts
      (`BulkSetupLines`), and a hidden copy of them is its description (`bulkSetupText`).
    - `bulkBuildPlan` carries the name on copies of the bundle's gear setups (`BulkGearSetup.bundle`), so a setup two
      bundles send carries the first sender's.
    - "N enchants differ" follows the gear pill when the setup changes any of the set's own enchants. The slots and
      enchants are listed on hover (`changedEnchantLabels`, `BulkEnchantsDiffer`, as in Compare).
    - Hovering or focusing the talent pill opens a tooltip (`BulkTalentsGrid`). It shows every talent that holds a
      point, as its icon and rank under its tree's name and points. The talent's name is screen reader text.
    - The talent pill and the enchant count each carry a hidden copy of their tooltip as their description
      (`bulkTalentsText` for the talents). They carry it because a screen reader does not reach the tooltip.
    - Equip (`equipBulkResult`) applies, in one `batch`, the gear, talents, rotation and bonus stats of the row's gear
      setup, and the row's settings. A row under the current settings leaves the live settings alone.
    - A row with no gear setup, every Gear-mode row and the Builds reference row, applies the gear only and leaves the
      talents alone.
    - The CSV (`results_csv.ts`) has the columns `encounter`, `duration`, `variation`, `rank`, `current_gear`, `dps`,
      `dps_margin_95`, `diff`, `diff_pct`, `talents`, `talents_string`, `gear_set`, `changed_enchants` ("Slot: Enchant"
      per changed enchant, joined by "; "), `rotation`, `settings`, `bundle` (the bundle's name, empty without one) and
      `metric` (what the batch ranked by, as "dps" or "dtps", whose values the `dps` columns hold), then four per slot. `diff` and `diff_pct` are against the reference row, and `current_gear` marks a row that wears
      the gear worn when the batch ran.
- Stored per spec:
    - `bulk-build-bundles.v1` (`BulkBuildBundles`: the bundles in list order with their checked state and name, and
      `current_unchecked`),
    - `bulk-encounters.v1` (`BulkEncounterSelection`: the checked encounter refs in list order),
    - `bulk-build-enchant-presets.v1` (the enchant presets checked in Builds, apart from Gear mode's pick in
      `bulk-enchant-presets.v1`),
    - `bulk-mode.v1`.

    None of the Builds picks bumps the slice's `settings` counter.

- With two or more finished encounters and power tools on, the encounter list offers Compare encounters. It is a table
  (`compareMatrix` in `ui/features/bulk/model/results/compare.ts`) with the current gear's row, then every set's. It
  has a column per encounter by fight length.
    - Each cell is the set's gain over the current gear (in % of the current gear's DPS). It is tinted on a diverging
      scale (`gainTint`, five steps either way, each a fifth of the table's largest gain or loss). The encounter's best
      is outlined, and a dashed gap marks where the encounter did not rank the set. The tooltip gives the rank, DPS,
      fight-to-fight spread and gain.
    - With the Current bundle unticked there is no current gear's row. Each column measures against its own best set. So
      that cell reads 0.00%, outlined, and every other a loss. The caption says so (`compare.table_caption_best`), and
      the legend runs from "Loss" to "No change".
    - A set keeps one "S<N>" number across all encounters, by `bulkResultKey`.
    - Under its number a Builds set names every part of its bundle. These are the gear set with the enchants it changes,
      the talents, the rotation and the settings. For a named bundle it shows the bundle's name with the parts in its
      tooltip.
    - A Gear-mode set lists the items it changes (`changedItemLabels`). Rings or trinkets that only change places count
      as unchanged, and the weapons compare hand by hand, as in the result rows
      (`ui/features/bulk/model/gear/swappable_slots.ts`).
- The Setup/Results tab strip spans the batch tab, and each pane has its own columns.
    - Setup holds the settings sidebar, which in Builds is the run card alone.
    - Results holds the ranking and the encounter list (`BulkEncounterResults`, a vertical, neutral-tone
      `ToggleGroup`). The list shows for one finished encounter too. Picking a row shows that encounter's ranking.
    - Each row gives the encounter's best DPS and its gain over the current gear. With the Current bundle unticked it
      gives the best DPS alone, under its own caption (`results.encounters_caption_best`).
    - The list holds the CSV export, and Compare encounters from two encounters on.
- Simulate Batch in Builds needs more than one build in total (`BulkBuildsCount.builds > 1`, each request's baseline
  and candidates). Gear mode likewise needs more than one combination. One build over two encounters still runs. With
  the Current bundle unticked, one bundle of one setup over one encounter is one build and stays off.
- Progress comes from the runner on both paths, at most one report every 100 ms, counted as `wowsims-core-mechanics`
  §Target ± runs says for many lanes. The fraction shown never falls.
    - Its `ranking_step` is Narrow, then Sort. The dialog titles them "Ranking gear sets: N → T" and "Sorting top T". N
      is the lanes left and T the request's shown rows (`bulkRankingStepTitle` in `core_sim.ts`).
    - In the narrow step the title reads "Sorting top T" from the first report that carried order counts (`total_pairs`
      above 0) on. Candidates outside the shown rows still run, and the counts may fall back to 0. The title also reads
      "Sorting top T" in a report with no more candidates left than the shown rows, as at the cap.
    - With a Target ±, both ranking steps carry the widest ± among the baseline and the current shown rows, and its
      target. These are `precision_error` and `precision_target`, both 0 with a count. With power tools a one-step
      batch's dialog reads it, "±0.31% → 0.20%", in place of the iterations (`simProgress`). Before the first decision
      it reads the target alone.
    - Once the baseline and every shown row meet the Target ± (`meetsPrecision`), the run goes on until the order is
      settled. The line then reads "Order: 15 of 20 pairs settled" (`sidebar.precision.running_order`).
    - Go makes that switch. It sends `settled_pairs` and `total_pairs` (in `ProgressMetrics` natively, in
      `BulkRankingDecideResult` from the session) only while the target is met, from the result floor. It sends 0 and 0
      otherwise and with a count. The dialog shows the order line whenever the total is above 0.
    - The total is the shown rows' adjacent pairs plus one for each candidate still live outside them, a comparison
      against the cutoff. The settled count is the adjacent pairs settled at the last decision (`countPairs`). So it can
      fall between rounds, and it reads all of them only as the run ends.
    - The dialog's bar reads the whole batch. It adds the finished steps and the running step's held fraction, over the
      steps, in thousandths with a percent readout floored. So it shows 100 % only at the end.
    - A batch of more than one step lists its steps in the progress dialog as a table (`BulkProgressSteps`: Encounter,
      Settings, Talents, Rotation, status). It has one row per encounter and bundle group, named from the group's first
      bundle. Gear mode is one step and shows none.
    - Each row carries its own progress line (`ProgressTrackerBar variant="line"` over the row separator), named by its
      encounter and talents ("Run progress: <encounter>, <talents>"). The line shows each request's completed iterations
      over its total, held so it never falls (`requestIterationsProgress`). Each request is weighted by
      `estimateBulkSimIterations` of its candidates (`steps.progress` in `run.ts`).
    - `steps.groups` holds each step's group. `batchSecondsRemaining` predicts a step from its group's latest finished
      step, scaled by their weights. So the time left shows once every group has finished a step, after the first
      encounter.
    - A one-step run, every Gear run included, has no finished step to predict from. So it shows the run's own time left
      under its bar.
    - Both time lefts read `ProgressMetrics.projected_iterations`, the rule's total before the runner lowers it to hold
      the fraction shown. So they rise with the projection where the bar holds: the one-step run's in `simProgress`, the
      running step's through `steps.projectedProgress`.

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

Reproducibility: run the same `BulkSimRequest` twice through `BulkSimAsync` with the same seed. The results must
be bit-identical. For a request-database change, run a batch against the dev server, which has no `with_db`, not
only the Go tests.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
