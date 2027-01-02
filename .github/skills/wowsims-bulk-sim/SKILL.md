---
name: wowsims-bulk-sim
description: 'Use for any WoWSims Forever bulk sim ("Batch" tab) work, whether it runs natively, on the server or in the browser: candidate generation from BulkSettings and the enchant presets, Builds mode (bundles of gear set, talents, rotation and settings, run over ticked encounters), Drops mode (one new item per candidate, by source: `single_change`), the ranking of the candidates (its rule in Go, the session one wasm worker holds, culling, the ceiling and settling the shown rows), content-derived seeds, paired errors and tie groups in the results, progress, abort, combination counts, and the item database a bulk request carries to the workers. Also use it when a change to the sim request or its SimDatabase could reach a batch run. The gear optimizer (EP, stat caps, HiGHS) is `wowsims-reforge-optimizer`; React and store work outside the bulk feature is `wowsims-ui`.'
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
  `BulkGearResult`, `BulkMetricResult`, `BulkRankingStepMetrics`, `BulkCombinationCountRequest`,
  `BulkCandidatesRequest`). `BulkRankingStep` sends Narrow, then Sort, then Complete. Error ends a failed run. The
  session's messages are `BulkRankingOpenRequest`, `BulkRankingDecideRequest`, `BulkRankingBlock` and
  `BulkRankingCloseRequest` with their results.
- Candidate generator, in `sim/core/bulk`:
    - `generator.go` holds the selected items, grouped slot pairs and combination table.
    - `weapons.go` holds the main-hand/off-hand combos and the imbue adjustment.
    - `enchants.go` holds the enchant variants and `slots.go` the bulk slots.
    - `item_keys.go` and `item_rules.go` hold the dedupe and equip rules.
    - `single_change.go` holds the `single_change` sets.
    - `candidates.go` holds the `BulkCombinationCount`, `BulkCandidates` and `EnsureBulkSimCandidatesGenerated` entry
      points.
- The ranking, in `sim/core/bulk`:
    - `ranking.go` holds the rule and its `BulkRanking*` constants.
    - `score.go` holds the Score: its values, `deathSlack`, `cullError` and `laneErrorPct`. Its shares are in
      `sim/core/rounds/score.go`.
    - `ranking_session.go` holds the session a wasm worker holds.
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
      `run/metric.ts` (the ranking metric), `results/tie_chains.ts`, `results/row_metrics.ts` and `gear/settings.ts`.
    - Components are under `ui/features/bulk/components/`. The tab is `ui/app/tabs/BulkTabBody.tsx`.
    - `ui/sim/settings/bulk_settings.ts` stores the settings, the enchant presets, the mode and the Builds picks.
- Builds mode, `ui/features/bulk/model/builds/`: `builds.ts` (the planner: `bulkGearSetSetups`, `bulkBundlePlans`,
  `bulkBuildPlan`, `bulkPlanRuns`, `bulkBuildsCount`), `bundles.ts` (the bundle list, its rows and storage),
  `encounters.ts`, `settings_entries.ts`, `gear_sets.ts`, `enchant_picks.ts`, `gear_setups.ts`, `talents.ts`,
  `rotations.ts`, `saved_refs.ts`. Its results are in `ui/features/bulk/model/results/` (`results.ts`,
  `results_csv.ts`, `compare.ts`). The plan, its `sameAs` and the count are built once per change in
  `ui/features/bulk/context/BulkBuildsContext.tsx`. `BulkBuildsProvider` wraps the Setup pane in `BulkTabBody.tsx`.
  `useBulkBuildsPlan` (null outside Builds) hands them to the Builds column and the run card.
- Drops mode, in `ui/features/bulk/model/drops/`:
    - `sources.ts` holds the source leaf keys, labels and tree.
    - `items.ts` holds the item list and its selection, and `filters.ts` the items dialog's search and filters.
    - `settings.ts` holds the setters and `dropsRequestSettings`, and `request.ts` the run's request (`dropsRequest`).
    - `results.ts` groups the rows by item and by source (`dropsRunGroups`). For the Items view by slot, it groups
      them by slot group (`dropsItemsView`).
    - `combined.ts` holds the Combined gain sets.
    - `rail.ts` holds the items dialog's rail groups and the entries the arrow keys reach (`dropsRailKeys`).
    - `cache.ts` reads, merges and writes the run's cache. The store and its key are in `ui/sim/cache/drops_cache.ts`.
- Drops components, under `ui/features/bulk/components/`:
    - `DropsSetup` holds the `DropsSources` card, `DropsSourcesDialog`, the `DropsItemsCard` summary and
      `DropsItemsDialog`.
    - `DropsRunCount` sits in the run card.
    - `DropsResults` holds `DropsSummary`, `DropsSourceCard`, `DropsItemLabel` and `DropsSlotSection`.
    - `DropsRailRow` is a row of the items dialog's rail, with a box that selects its items the filters pass.
    - `DropsSourceList` shows an item's first source, and every source behind a `+N` popover.
    - `DropsItemIcon` shows an item's framed icon with its item level.
- Components the modes share, under `ui/features/bulk/components/`:
    - `TotalIterations` is the run card's iterations row and `BulkCountRow` its count rows. Gear, Builds and Drops
      share them.
    - `BulkRowMetrics` lists the metrics under a Gear or Drops row's value: `BulkOtherMetrics`, or `BulkScoreMetrics` on
      a run that ranked on a Score. That one gives each metric a line of its own, which ends in the points it adds or
      takes away (`ScorePoints`). The cell is filled green or red, to the scale of the row's largest, and grey where the
      metric's change may be chance. No metric has a colour of its own, as a colour that changes place from row to row is
      hard to follow.
    - Every average reads "±margin · σ spread" (`ResultMetricError`), here and in the results sidebar. The ± is the 95%
      margin of the average, the σ the standard deviation of the single fights. Each has a tooltip that says so. A Score
      and the chance of death have no σ. The σ shows with power tools alone, which the containers decide.
    - `BulkDpsCell` shows the ranked metric's value, margin and difference of a Gear, Builds or Drops result row,
      with the metric's label as its unit.
    - `BulkOtherMetrics` lists a Gear or Drops row's other metrics under it (§Seed and results display).
    - `BulkNobodyDiedNote` stands over a run in which nobody died and the chance of death had to show survival. That is a
      run ranked on it, or on a Score that counts it and neither DTPS nor TMI.
    - A Drops result row is Gear's (`BulkResultRowView`). `BulkResultSlots` draws the slot cells of both.
    - `BulkRankingList` is the ranking of every mode. It draws Gear's and Builds' in `BulkResults`, and Drops' Items
      view by gain.
    - The list holds one measured `VirtualList` entry per place in the ranking, a row or a `BulkResultTieGroup`. Each
      entry is measured, since a tie group, a note or a wrapped name changes its height.
    - The list draws the gap and the rule between entries, because a row alone in its entry has no sibling to draw
      them against. The rows inside a tie group draw their own.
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
equipment, imbues adjusted to its weapons, `saveAllValues` on. A Consumables entry's main-hand and off-hand stones
therefore go out as saved. `applyBulkSettings` fits only the swap stones, to the swap weapons of the Character pick.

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
  database already holds the items party buffs and debuffs read (`addRaidBuffItems` in `ui/sim/proto/buff_items.ts`, e.g. the
  party Darkspear's item). Replacing it drops them silently. Any code path that rebuilds `player.database` either
  merges into it or calls `addRaidBuffItems` and `extendPlayerProtoWithMissingEffects` afterwards, as
  `getCharacterStatsForGear` does.

## Candidates

- The baseline is `base_request.raid.parties[0].players[0].equipment`. `BulkGearCandidate.index` is a candidate's
  stable identity through the ranking.
- `rawCombinations` is the mixed-radix index space of the combination table. `combinations` is the runnable count
  the UI shows. It counts the sets of that space that wear no more items of a limit category than the category
  allows (`combinationTable.withinLimits`). `buildCandidates` skips every other set.
- `combinationsCount` counts these sets digit by digit over the per-category counts (`withinLimitsCount`). It never
  walks the space. While no option carries a limit category, it equals the raw count. So a Combinations run holds at
  most two Artisan's Tier pieces. The count carries no iterations: the UI estimates the run card's iterations itself
  with the picked top results.
- Slot eligibility goes through `core.EligibleSlotsForItem` (shared with item swap), spec lookup through
  `core.PlayerProtoToSpecSafe`, request validation through `newGeneratorFromRequest`.
- Hand swap (`initSelectedItems`): with no weapon selected, the worn weapons stay in the hands they are worn in.
  Once any weapon is selected, a dual-wielder's worn weapons join the hand-weapon pool and every allowed
  main-hand/off-hand order is a candidate.
- `BulkSettings.single_change` (`single_change.go`) swaps in one new item per candidate and leaves the rest of the
  worn gear alone.
    - A new item is a selected (id, random suffix) worn in no slot. A copy of a worn item yields nothing.
    - Each candidate is built straight from the selection, not through the combination table.
    - A ring or trinket goes into either slot.
    - A placement is dropped when the item staying in the paired slot (other ring, other trinket, other hand) is the
      same Unique-Equipped item, or shares a limit category that allows one (`excludesEachOther`).
    - A set is dropped when it wears more items of the new item's limit category than the category allows
      (`exceedsLimitQuantity`). The count covers every slot. So a third Artisan's Tier piece on two worn makes no
      candidate, and that item has no row and no place on its card.
    - `SimItem.limit_quantity` carries the quantity. A category that states none allows one.
    - Enchant presets apply to new items only. If no pool entry fits, the new item takes the slot's worn enchant when
      that enchant fits, else none. Into an empty slot it keeps its own.
    - Worn items join no pool and are never re-enchanted.
    - A two-hander goes in the main hand and empties the off hand.
    - Under a worn two-hander only a new two-hander makes a candidate. A one-hander, a main-hand-only or an
      off-hand-only item would leave the other hand empty, so it makes none in either hand (`otherHandPartners`).
      Only `single_change` calls `otherHandPartners`, so Gear mode's combinations are untouched.
    - For a dual wielder, the one-hander worn in the new item's hand may also move to the other hand. It keeps its own
      enchant.
    - The freeze fields, the weapon-type filters among them, have no effect.
    - A set equal to the baseline or an earlier set is dropped. The count equals the candidate list.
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
`BulkSettings.enchants` on every Gear and Drops request. Finger 1 stands for both rings, and Main Hand enchants go to
both hands. The pool is derived, never stored, and sorted so preset order does not change the seed.

The presets live in the bulk slice (`enchantPresets`, storage key `bulk-enchant-presets.v1`). Checking a preset, saving
or deleting a checked one, or an import that changes the checked presets bumps the slice's `settings` counter so the
combination count refreshes. Builds checks the same presets on its own (`bulk-build-enchant-presets.v1`) and pools them
per slot on every bundle's gear set in `gear_setups.ts`. That pick holds preset names, so renaming a preset carries its
pick over and deleting one drops it.

The preset dialog lists an enchant only when its phase is at most the picked one. The phase is the sim's, which the
gear picker uses too, so it starts at phase 1. A ticked enchant of a later phase stays listed, unless a row of the
picked phase shares its effect id. That row ticks with it.

The gear optimizer's "Use enchant presets" option reads the same presets. That is the only thing `BulkSettings`
and `ReforgeSettings` share. Keep the two apart in request shaping and serialization. The fit rule
(`core.EnchantAppliesToItem`, `core.FittingEnchantRow`) is shared with the optimizer too.

## The selection in a JSON or SIML file

The Batch category (`SimSettingCategories.Batch`) of the JSON and SIML exports writes `IndividualSimSettings.batch`, a
`BulkSelection` (`proto/ui.proto`). Its box reads "Upgrades", and it is unticked by default.

The header's Import and Export menus (`SimImportExport`) show on both sides. On the Upgrades side the JSON and SIML
exports open with the usual boxes and Batch ticked (`initialCategories`). On the Single side Batch stays unticked.

- It holds the selection of the mode the tab shows (`bulkRunMode`):
    - In Drops, the selected sources and the deselected item ids.
    - In Combinations, the picked items.
    - In Builds, no selection.
- In every mode it holds all the enchant presets in stored order, each with its `checked` flag.
- An empty part is not written, because it would clear the importer's selection. Drops with no source selected is
  empty, whatever items it has deselected.
- An export with Batch selected always carries the field. With nothing selected and no enchant presets the field is
  empty (`"batch": {}`, or an empty `batch:` section), so the file loads nothing on import.
- No run settings and no display state go in.
- An import applies each part the file holds and leaves an absent part as it is.
    - Drops replaces the sources and the deselected items.
    - Combinations clears the picks, then adds the items. One toast counts the items the character cannot wear.
    - The enchant presets merge into the local ones, with one store write or none. `mergeEnchantPresets` never
      overwrites a local preset. Same name and content takes the file's `checked` flag, and a clash goes under
      "Name (2)". Afterwards exactly the file's checked presets are checked.
- A file that holds only the batch loads nothing else, because a category list that names only the batch loads no
  other category (`loadImportedSettings`).
- In SIML the field is the `batch:` section, category `b`. Its parts are ordinary entries (`sim/siml/SPEC.md` §5.1 and
  §5.4).
- In SIML, items and enchants print by name (`refs` in `sim/siml/forms.json`), and an id the name table lacks prints as
  raw JSON. `wowsimcli sim --infile` never reads the section.
- Links and the autosave never carry the batch:
    - The state layer never writes it.
    - The link dialog does not offer the category.
    - A link that names it (`b`) loads nothing for it.
- A gear planner page has no batch tab. Its export dialogs do not offer Batch, and its SIML import refuses a file that
  holds only the batch.
- The code:
    - `ui/features/bulk/model/selection.ts` reads and applies the selection.
    - `exportedSettings` in `ui/features/import-export/exporters/json.ts` writes the block for both exports.

## The ranking

- Lanes: lane 0 is the baseline and lane i the request's i-th candidate with gear. Each lane runs blocks of
  `BulkRankingBlockIterations` (100, the runners' `rounds.BlockIterations`). Block k runs at seed `RandomSeed + k·100`,
  so block k of any two lanes pairs. A lane keeps its per-iteration values of the ranked metric. Comparisons are paired
  differences over the iterations both lanes ran, far tighter than a row's own stdev. A lane's blocks read neither
  `SimOptions.iterations` nor the base request's precision, as each block runs its own count. The ranking's finish
  reads them (`bulkRankingFinish`, below).
- The ranked metric is the request's `ranking_metric` (`BulkSimRequest` field 10, a `PrecisionMetric`, 0 for DPS).
    - `bulkRanking.Extract` reads every metric (`rounds.RankedMetrics`): the raid's DPS, and the first player's HPS, TPS,
      DTPS, TMI and chance of death. `Decide` ranks on the request's one.
    - DTPS, TMI and the chance of death rank the lowest mean first (`lowerFirst`). The threshold drop, the tie drop and
      the forecast (`leaveAt`) read d through `lead`, which negates a paired difference for those.
    - The chance of death is in percent, 100 for an iteration the player died in and 0 for any other
      (`UnitMetrics.died`). So its differences are percentage points. A Target ± of 0.1% asks it for ±1 point
      (`rounds.DeathTargetPoints`), as ±0.1 point would take close to a million iterations.
    - A tie margin takes the numerically lower of the two means whatever the order (`tieMargin`). On the chance of death
      it is in percentage points and on a Score in percent of 1,000, whatever the means.
    - `TestBulkSimRanksByTheRequestsMetric` (`sim/core/bulk/bulk_sim_test.go`) runs an HPS ranking and reads the first
      player's healing in every row.
- With `PrecisionMetricScore` the run ranks on a Score, a tank's metrics as one number (`score.go`). The request's
  `score_weights` say how much DPS, TPS, DTPS, TMI and the chance of death each count, as a share of their sum
  (`rounds.ScoreShares`).
    - The baseline scores 1,000 (`rounds.ScoreBaseline`). A metric that changes by 1% against the baseline's mean moves
      the Score by 10 points times its share, down for a rise in DTPS. TMI and the chance of death are
      in percent themselves, so one percentage point of them counts as 1% (`rounds.ScoreInPoints`), down for a rise. The
      highest Score ranks first.
    - The baseline's means move every round, so `rescore` writes every live lane's Scores again. A lane keeps its
      weighted metrics' values for that. They count towards `BulkRankingMaxValues`, which lowers the cap of a run that
      shows many rows.
    - With `rank_to_baseline` the last round scores every kept lane again. So each row's Score is 1,000 plus the
      changes its own `other_metrics` show, whatever count it ended at.
    - The noise of the deaths counts as a tenth of itself, as ±0.1% of them alone would end at the cap every time. So a
      lane's ± and its tie margins may be wider than the Target ± by its `deathSlack`: 10 times where deaths are all there
      is, and not at all where nobody dies. The row carries the ± it was asked for in `score_target_error_pct`.
    - Two close rows settle as a tie at about 2.3 times the iterations their own ± needs, as a pair is measured at 3.0
      paired standard errors. On a fight that kills often they may end at the cap.
    - The cull counts one death more than the lanes have seen (`cullError`). At the first looks a rare death may not have
      come yet, and a rival would then drop a candidate that beats it.
    - Its tie margin and its ± are in percent of 1,000. With a Target ±, a row's ± is the wider of two: its own Score's,
      and its paired difference to the baseline's (`laneErrorPct`). On a tank the second is about √2 times the first,
      because two gear sets share little noise.
    - If a weighted metric's baseline mean is 0 or less, it has no percent change. The run then ends with an error that
      names it. TMI and the chance of death need none, so they may be 0.
    - All six metrics go out as `other_metrics`. The page sends a block as for a DPS ranking, and the session makes the
      Scores.
- On any ranked metric but the Score, the other five never decide anything. Each lane folds them as they come
  (`foldOthers`): one sum of the values and one of the differences to the baseline's block of the same round. Their
  values are not kept, so the cap and `BulkRankingMaxValues` count the ranked metric alone. Each row and the baseline
  carry them as `other_metrics`, at the ± the row's iterations give.
- Shown rows: `top_results` (`BulkSimDefaultTopResults`, 5, without one), every candidate with `all_results`, never
  more than the candidates. Live candidates rank by mean, best first by `lowerFirst`, and equal means by lane. The cutoff is the last shown row, and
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
      ≤ the tie margin.
    - The tie margin is the request's Target ±, or `rounds.DefaultTargetErrorPct` (the UI's default target) with a
      count. A Score's deaths and the chance of death widen it (`slack`). It is the smallest difference the ranking tells
      apart in both steps.
    - Then the ceiling L(n) = max(shown + max(shown, 5), ceil(C · 100 / n)) drops the last in rank order. It is a cost
      bound, not a test.
- Once no candidate outside the shown rows is live (the sort step), the shown rows and the baseline run on together.
  They stop at the first round from 1,000 iterations where two things hold. Every adjacent pair of shown rows is
  settled, and the baseline and every shown row meet the single sim's precision rule. They also stop at the cap. All
  leave in that round. Every shown row therefore ends at the same count and ranks by mean over the same iterations, the
  order the rule settled. `rank_to_baseline` (below) is the exception. There each row ends at its own count.
- The precision rule is the request's own setting, as Simulate sends it (`makeRaidSimRequest` with `precision`).
    - Gear and Builds requests take Simulate's precision (`Sim.getRunPrecision`).
    - A request with `BulkSimOverrides.targetErrorPct` runs Target ± at that target, whatever Simulate's mode and target.
      It carries Simulate's Max, which the ranking leaves unread like any Max. Only Drops sends one (below).
    - With Target ± each one's 95 % ± of its ranked metric is at most the target (`laneErrorPct`). On a Score and on the
      chance of death that ± is divided by the lane's `slack`. Progress and `observed_error_pct` carry it divided.
    - With a fixed count each runs at least that count in whole blocks.
    - A precision whose target is 0 or below, or not a number, is an error (`validateBulkSimFinish`). So is a request
      with no precision and no count.
    - The ranking reads its ranked metric whatever metric the precision names.
    - The ranking's cap holds over the count and the Target ±. The setting's Max and the cap a precision request carries
      in its iterations go unread.
    - A request with no candidate runs its baseline alone to the same rule.
- A pair is settled in either of two cases:
    - Its order is clear, past `BulkRankingSettleZ` (3.0) paired standard errors or with no spread.
    - Its difference is measured to the tie margin: 3.0 paired standard errors are within the tie margin of the lower
      of the two means, whatever the gap.
- A pair so measured whose order is not clear has a gap of at most 3.0 paired standard errors, so at most the tie
  margin. A pair whose gap sits near half the margin settles as early as one with no gap. Each settles at
  (3.0 · its paired stdev / the margin)² iterations.
- While only the shown rows and the baseline run, the progress total is the worst case that is known. It takes every
  one of them to:
    - the count at which every unsettled pair's difference is projected to be measured to the tie margin, from its
      paired spread,
    - the cap, for a pair with no margin (a lower mean of 0 or below),
    - the single sim's projection (`rounds.IterationsToTarget`), for the one that needs longest (`finishAt`).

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
      tests in `ranking_test.go` (200,000 seeded Gaussian walks, one look per block) hold both. Deaths are not Gaussian:
      on a Score with rare deaths a near-tie can leave more often than α(C), `cullError` or not.
    - A tie makes no order claim. It says the pair's difference is measured to the tie margin. So an adjacent
      pair settled as a tie differs by at most about twice that. That is the gap seen plus 3.0 paired standard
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
    - each row's other metrics,
    - `step_metrics` with a Narrow entry when candidates outside the shown rows ran and a Sort entry when the shown rows
      ran alone,
    - in the Sort entry, the Target ± the rows met in `target_error_pct` (0 with a count),
    - in the Sort entry, the widest ± among the rows and the baseline in `observed_error_pct`. With
      `rank_to_baseline` it holds the baseline's ± alone.
- The results UI reads each row's own `dpsMetrics.aggregatorData.n` for its ± and the unpaired fallback
  (`rowIterations` in `tie_chains.ts`).
- The session (browser):
    - `bulkRankingOpen` runs on worker 0, which a resize never removes, with the request at a non-zero seed.
    - One `bulkRankingDecide` goes per round, with block `round` of every live lane as values alone, 8 bytes a value. The
      ranked metric goes as doubles and the other five as one `bytes` field of little-endian doubles, which the page encodes
      in less time than the ranked one.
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
- `rank_to_baseline` (`BulkSimRequest` field 9, Drops and its Combined gain) ranks every candidate against the
  baseline alone (`decideToBaseline`).
    - `bulkSimTopResults` shows every candidate of such a request. So round one leaves no candidate outside the shown
      rows, and there is no narrow step.
    - From the result floor a candidate leaves once its pair with the baseline settles as a pair of shown rows does
      (`settlePair`). Its order is then past `BulkRankingSettleZ` paired standard errors, or its difference is measured
      to the tie margin.
    - A candidate that leaves keeps its values. So each row ends at its own count and carries its own ±.
    - The baseline runs on until no candidate is live and it meets the request's finish.
    - Every lane leaves at the cap.
    - The order's counts are the candidates whose pair settled, of every candidate. So one that leaves at the cap
      unsettled stays out of the settled count.
    - Its estimate is `estimateRankToBaselineIterations` (C · 1,000 + 10,000, both sides).
    - Its projection is `baselineLeaveAt`. That is the count at which `BulkRankingSettleZ` · the paired stdev / √n
      falls to the larger of |d̄| and the tie margin. For a pair with no spread it is the result floor.
- Builds mode and multi-encounter runs plan in TypeScript and send plain requests, each one ranking.
- `all_results` ranks every candidate, generated ones too. The sim resolves it to its candidate count, so native Gear
  runs need no count from the UI.
- Gear and Builds send the batch's top results (`BulkSimOverrides.topResults`) through `Sim.runBulkSim`. Drops and its
  Combined gain request send `rankToBaseline` and no top results, which shows every candidate.
    - An override of N goes out as `top_results` N.
    - An override of 0 (All) sets `all_results`.
    - With no override the request carries `top_results` 0 and no `all_results`. Without `rank_to_baseline` the sim
      defaults that to `BulkSimDefaultTopResults` (5).
- Every mode sends its ranking metric as `BulkSimOverrides.rankingMetric`, and a Score's weights as `scoreWeights`
  (`rankingOverrides`). The request `Sim.makeBulkSimRequest` builds carries them as `ranking_metric` and
  `score_weights`. Without a metric it carries DPS.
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
- `BulkGearResult.paired_diff_to_baseline` is the mean per-iteration difference in the ranked metric (the row minus
  the baseline).
  It covers the iterations `paired_error_to_baseline` pairs. So a Drops row keeps its gain to the baseline when it is
  cached and shown beside rows of another run (`hasPairedDiffToBaseline`, `baselineSignificance` in `tie_chains.ts`).
- A paired difference of 0 with a paired error above 0 is a real one: a tank can die as often in two gear sets. So the
  row reads as level with the baseline, whatever the averages over their own counts say.
- `rounds.Z95` (`sim/core/rounds/rule.go`) is the significance threshold, the 95 % z the Target ± check
  uses. `zTest` and `stDevToConf95` in `ui/sim/utils/math.ts` read the generated `ROUND_Z95`. The single sim's labels
  against the reference, and a Score's lines there and in Upgrades, take colour past 3 standard errors alone
  (`PROVEN_Z`), because a rerun draws a new seed and 95% would colour 1 in 20 of its metrics by luck.

## Seed and results display

- `runBulkSim` hashes three things into `simOptions.randomSeed`:
    - the baseline gear as sent (`baselineGear` when given, else the live gear),
    - `BulkSettings`,
    - when one is passed, the explicit candidate list (each serialized and hashed, the digests combined).

    The same setup reproduces bit-identical results. Any change draws a fresh sample.

- The encounter, healing model, settings and build overrides stay out of the hash. But a settings entry without
  Enchanting strips the ring enchants from the baseline and the candidates, which are hashed. So the seed moves with it.
  A fixed RNG seed takes precedence, and `lastUsedRngSeed` records the seed actually used.
- Under `single_change` (Drops) the hash takes `BulkSettings` without its `items`, and no candidate list. So selecting
  another item reseeds no other item. A cached item's rows, a new item's and a baseline simmed alone share one seed.
- `Sim.makeBulkSimRequest` builds the request `runBulkSim` sends, seed included, without the generated candidates and
  the bulk gear database.
- `buildTieChains` boxes each row with the rows below it that tie with it. A row joins a box only by its test against
  the box's first row.
    - Two rows that carry a tie group tie when the groups match, so a row the UI drops does not split a group.
    - The baseline row takes the Z95 test on the other row's `pairedErrorToBaseline`. The test reads the row's
      `pairedDiffToBaseline`, or the gap between the means where it has none.
    - The baseline ties with a row that sims as it does (`simsAsBaseline`: a paired error of 0, at another count than
      the baseline's). A row that never paired, as a Builds row of another request, is not one.
    - The baseline joins a box whose first row shares its tie group with the first row below the baseline that carries
      one.
    - Any other pair, rows of another request in Builds, takes an unpaired `zTest`.
    - A row that heads a box can split a tie group. The baseline above a group's first row, tied with it but not with
      the second, boxes with the first alone.
    - Each row's ± is `stDevToConf95`, the unpaired error of its own mean, a different quantity from the grouping test.
      Drops shows a paired row's ± from its paired error (below), and a Score's row does in every mode
      (`bulkRowMetrics`).
- A Gear or Drops row lists the metrics the run did not rank on under its value, a line each (`BulkOtherMetrics`).
    - `otherMetricsOf` picks them: the metrics "Rank by" offers but the run's, and DPS only while the damage metrics are
      shown. TMI goes with the chance of death, as no run ranks on it. So a display setting changes the lines of finished
      results without a rerun. A Score lists its five whatever shows, so its points add up. Builds rows list none (`useOtherMetrics`).
    - `otherRowMetrics` (`row_metrics.ts`) reads each through `bulkRowMetrics` with the metric's own paired difference and
      error, so its colour and its ± follow the ranked value's rules. A metric the current gear reads 0 in has no line,
      except the chance of death.
    - The run does not wait for their ±, and the ± of TMI and of the chance of death stays wide.
- A result row draws only the slots whose item differs from the current gear, in slot order, each with its slot's name
  under it.
    - A slot whose pair's two items only changed places (rings, trinkets) counts as unchanged, as in the Compare dialog
      (`itemSlotUnchanged`).
    - The weapons compare hand by hand, since a weapon's hand changes its damage, so a hand swap draws both.
    - A slot holding the same item with another enchant renders `GearChangeIcon`.
    - A new item renders plainly.
    - A slot the set empties renders an empty cell.
- Starting a run clears its mode's results and returns to the Setup pane. A finished run opens Results. Switching
  modes leaves Setup or Results open as it is (`BulkTabBody`). The Results tab is disabled while the shown mode has no
  result, and its tooltip is the "run a simulation" text (`TabNavTab.disabledReason`). A mode with no result shows
  Setup.
- The run panel shows the worn gear under the run card (`BulkGearStrip`) in Combinations and Drops: one icon per gear
  slot, in slot order. Builds runs gear sets of its own and does not show it.
    - An icon opens the Gear tab's selector on its slot and equips what it picks. The strip has its own selector state
      and modal id. The Combinations picker in `BulkTabBody` edits the batch's picks and has no slot rail.
    - A row holds six icons, and nine once the strip is 20rem wide. The rows stop growing at 26rem, which keeps the
      icons small in the phone dock's sheet on a tablet.
    - In Combinations the icon of a frozen ring, trinket or weapon slot carries a lock. Drops sends no frozen slots, so
      its strip shows none.
    - A button beside the strip's title (`BulkGearSetMenu`) names the set that matches the worn gear, enchants
      included. It names a preset as Builds does and a saved set by its name. If no set matches, the button reads
      "Custom".
    - Its menu lists the spec's gear presets, then the user's saved sets. A pick loads onto the character through
      `useSavedPanel` and `loadGearSet`. A preset clears the bonus stats and runs its `onLoad`. A saved set brings its
      own bonus stats.
    - If the spec has no preset and the user has no saved set, the button is not shown. Saving and deleting stay on
      the Gear tab.
- A Combinations slot group (`BulkItemPickerGroup`) lists the slot's picks and ends with the Add items row, which opens
  the item list on that slot. The worn entries stay in `pickerGroups` for the duplicate rules (`picker_groups.ts`) and
  are not drawn: the strip shows the worn gear.
    - Every surface that groups by slot, the picker, the Drops tiles, rail and Slot boxes, asks `getBulkItemSlot` for
      an item's group and `compareBulkSlots` for the order, with the player's `getBulkPlayerHands`.
    - A dual wielder's hands are one Weapons group, after Ranged. A spec that cannot dual wield keeps Main Hand and
      Off Hand apart.
    - Protection Warrior alone (`splitsOffHand`) keeps an Off Hand group beside Weapons for the items only the off hand
      holds: shields, held in off-hand items and off-hand-only weapons. Everything the main hand holds stays in
      Weapons, a one-hander worn in the off hand too. Its groups read Weapons, Off Hand, Ranged.
    - The split is display only. The request carries the same flat `items` list, and the generator pairs a pooled
      one-hander with a shield on its own.
    - For a split player, the Weapons Add items row lists the main hand alone. The Off Hand group's item list, from
      its Add items row or from one of its rows, holds only the items the main hand cannot hold
      (`bulkGroupListsItem`, through the selector's `GearData.listsItem`), so no pick there lands in Weapons.
- The batch has three modes:
    - Gear crosses the picked items and the enchant presets under the current encounter, settings, talents and
      rotation. It is labelled Combinations, so it does not read as the Gear tab.
    - Drops sims each selected item from the selected sources on its own (below).
    - Builds has two columns (`BulkBuildsColumns`), Builds and Encounters, laid out as the Drops setup's two are: equal
      halves from `md` up, with no frame. It runs every ticked bundle on every ticked encounter. The encounters under a
      heading read across, in as many columns as the Encounters column's width holds (`BulkCheckList`'s `columns`).
- Upgrades on the side switch (`SimSideSwitch`) opens the batch tab. On that side `BulkModeTabs` takes the place of the
  single sim's tabs.
    - It holds one tab per mode, then Settings, which opens the single sim's Settings pane.
    - Drops and Gear are always shown, Drops first. Builds comes last and only with power tools on (`bulkMenuModes`,
      `showPowerTools` in the UI slice).
    - Picking a mode sets it and bumps `settings` so the count refreshes. From Settings it also opens the batch tab.
    - The mode is `BulkSlice.mode`, stored per spec under `bulk-mode.v1` (default Drops). The stored mode outlives power
      tools being turned off.
    - `bulkRunMode` is the mode a batch runs in. With power tools off a stored Builds runs as Gear, and a stored Drops
      stays Drops.
- Gear and Drops hold the single sim's encounter picker (`SimEncounterPicker`) in the run card. A pick loads the
  encounter into the sim (`loadEncounter`), so the Settings tab and the Single card show it too, and a tank takes the
  healing model the preset or saved encounter holds. The batch stores no encounter of its own.
    - The run sends the loaded encounter as `BulkSimOverrides.encounter` with no healing model. Its results and its
      step row name it as the picker does (`loadedEncounterSetup` in `run.ts`): the first preset or saved encounter it
      equals, else Custom.
    - The Single card's picker stays mounted beside it, so the run card's takes the id `bulk-run-encounter`.
    - Builds shows no picker (`BulkSettings` passes none while the Builds plan exists). Its Encounters column picks
      what it runs.
    - Drops recounts on an encounter change (`subscribeSimChange` in `initBulk`), since its count leaves out the
      selected items the cache holds for the encounter.
- Every mode's run card holds the "Rank by" picker (`BulkSettings/RankingMetricField.tsx`) when more than one metric
  is offered. With DPS alone there is no picker, and the run ranks on DPS.
    - `offeredRankingMetrics` (`ui/features/bulk/model/run/metric.ts`) reads the flags `healing`, `threat`,
      `healingSpec` and `tankSpec`, and the `mode`. DPS is always offered, and TPS while the threat metrics are shown.
    - DTPS and the chance of death (`cod`) are offered to a tank spec while the threat metrics are shown. TMI
      is not, and a stored TMI ranks as DPS. HPS is offered to a healing spec while the healing metrics are shown.
    - `shownRankingMetric` gives the stored metric while it is offered, else DPS. The stored metric stays stored.
      `rankingOverrides(host, mode)` is what a run ranks on, and `useRankingMetric` the hook the picker reads.
    - Each mode stores its own metric, in the slice field `BULK_MODE_FIELDS[mode].metric` (`gearMetric`,
      `dropsMetric`, `buildsMetric`). `setRankingMetric(player, mode, metric)` writes it.
    - The Score is offered to a tank spec while the threat metrics are shown, in Gear and Drops. Builds offers none: each
      of its requests has its own baseline, so their Scores do not compare.
    - Under the picker, `ScoreMixField` holds the Score mix, which Gear, Drops and the single sim share. It is one slider
      from Survival to Damage, which weighs the chance of death against DPS alone (`BulkSlice.scoreSlider`). With power
      tools the player can pick Custom, a number for each of the five metrics (`scoreWeights`, picked in `scoreCustom`).
      `activeScoreWeights` gives the ones that count: without power tools always the slider's. The single sim has its own
      switch, `BulkSlice.singleScore`.
    - The sidebar calls the chance of death "Chance of Death", and narrow places "CoD" (`resultMetricShortLabel`). No text
      gives it a third name.
    - No text calls the numbers weights, because players read that as EP weights. The names are "Score" and "Score mix".
    - `BulkResults.scoreWeights` holds the weights a run ranked with. A Gear row compares with its own
      `scoreTargetErrorPct`, which its deaths widen. With power tools a Score above it says so (`scoreAboveTarget`), and a
      metric looser than it has an amber ±. Drops compares none, as its clear rows stop early.
    - Gear and Builds store theirs per spec under `bulk-ranking-metrics.v1` as `BulkRankingMetrics` (`proto/ui.proto`).
      Their change does not bump `settings`, since a metric moves neither the count nor `BulkSettings`.
    - Drops keeps its metric in its settings blob (`bulk-drops.v1`, below).
    - `metricLabel` names the metric in the results. What each metric reads is under The ranking above.
- **Drops** answers which drop from the selected sources beats the worn gear.
    - The Setup pane (`DropsSetup`) holds the Sources card (`DropsSources`) and the Items card. Above both, a warning
      (`drops-missing-items-note`) says an item with no known source is not listed. Closing it stores
      `__forever_notice-drops-missing-items.v1`, one key for every spec, and it stays closed.
    - The run card holds `DropsRunCount`, the encounter picker and the Rank by picker, with no Top results field.
    - With power tools on, a cog beside the run button opens the Target ± field (`DropsTargetField`,
      `BulkSettingsView.runPrecision`). The cog is the shared `PrecisionCog` (`ui/features/components/PrecisionCog/`),
      which Simulate's cog in `ui/features/results/components/SimulateAction.tsx` is too. The cog moves with the button
      into the dock's bar and is off during a run.
    - While the run button is off and the card shows no other reason, a line under it says what the run still needs
      (`BulkSettingsView.hint`). Drops says to select a source, or that no selected item is left once a source is
      selected.
      Gear says to add an item while its count is under 2. A pending count, a run, a count error and a Builds card show
      none. With nothing to run, the iterations row shows a dash (`TotalIterations.empty`) and the estimate stays as it is.
    - Gear's Enchant presets group (`EnchantPresets`) is the one settings group under the run card. Its ticks are
      Gear's.
- The Drops leaf keys:
    - `drop:<zoneId>:<npcId>` and `drop:<zoneId>:other:<name>`. The world drop is `drop:0:other:World Drop`.
    - `quest:<zoneId>`, `crafted:<Profession>` (the numeric enum), `rep:<repFactionId>` and `soldBy:<zoneId>`.
    - A quest or vendor zone with no `zones` row folds into `quest:other` or `soldBy:0`.
    - Rank gear, a PvP source with `PvpSource.rank_gear`, is `pvp:rank`. Its `faction` is the side that can buy it.
    - Any other PvP source and a source with nothing to key on have no key.
- The Sources tree (`dropsSourceTree`):
    - Its categories are Raids, Dungeons and World drops, then Quest rewards, Crafted, Reputation, Vendors and PvP
      (`CATEGORIES` in `sources.ts`). The drop categories are `drop_raid`, `drop_dungeon` and `drop_world`, by the
      drop's `DropSource.difficulty`: 2, 1, and 0 or unset.
    - The three drop categories share the `drop:` leaf keys, so the difficulty is not in a key. The tree reads it from
      the source. A stored selection keeps its key whichever category shows it.
    - Each drop category lists zones, each with its bosses and then its other drops. After the zones come the drops
      with no zone (World Drop).
    - The tree holds only sources with a listed item. A raid that `raids` in `tools/database/item_phases.go` opens
      shows only once its items carry drop sources. Hyjal Summit (map 2981) and The Barrow Deeps (map 3052) are
      listed there as open phase 1 raids, and their bosses and loot come from the hand-kept `RaidBossDrops` table
      (`tools/database/overrides/raid_boss_drops.go`), which `gen_db` writes into the items' drop sources. A boss or
      item added there shows in Drops after a regeneration, with no change under `ui/`.
- The Sources card (`DropsSources`) selects nodes of the tree. A selection stores the node's leaf keys
  (`dropsSelectionAfter`).
    - Its header holds the item total, a Browse all button and a Clear link. The total is the Items card's count of
      listed non-worn items, and it is hidden at 0.
    - Quick picks add leaves to the selection (`dropsQuickPicks`). A pick shows only when the tree has a leaf for it.
    - The picks sit under the search, under a "Quick picks" label, in a row that wraps from the left. Each is a small
      `field` button with a plus icon after its text.
    - The raid picks come first, one per zone of Raids, in tree order. Each has the id `drop:<zoneId>`, the zone's
      name from the tree and the zone's leaves. A raid drop with no zone gets no pick.
    - Then come Endgame dungeons, All dungeons, My professions, Reputation and World drops.
        - Endgame dungeons selects every zone of Dungeons whose level is `DROPS_ENDGAME_LEVEL` (55) or more
          (`DropsSetupData.dungeonLevels`). The dungeon's level is the one below.
        - All dungeons selects every zone of Dungeons.
        - My professions selects the Crafted sources of the player's professions.
        - Reputation selects every faction, and World drops every leaf of World drops.
    - The search (`dropsSourceSearch`) finds the zones and sources whose name holds the query in any case, from two
      letters on. It lists the hits by category, at most `DROPS_SEARCH_GROUP_LIMIT` (8) for each, with the matched
      text in bold.
    - A press on a hit selects or deselects its node and keeps the query and the list open.
    - Chips read back the selection (`dropsSourceChips`). Removing a chip deselects every leaf under its node.
        - A fully selected category is one chip.
        - Under a partly selected category, each zone with a selected leaf is one chip. A partly selected zone's chip
          shows its selected sources of all, as in "Scholomance 7/10", and counts the items of the selected sources.
        - In a category whose children are leaves, such as Crafted or Reputation, each selected leaf is one chip.
        - A press on a chip's name opens `DropsSourcesDialog` on its category's tab. A zone's or leaf's tile is
          scrolled into view and focused, and a zone's tile has its sources folded out. When the chip is gone at the
          close, focus goes to the search.
        - A zone's chip lists the zone's sources in a tooltip, the deselected ones faded. Screen readers get the same
          list as the chip's description, split into selected and not selected.
- Browse all opens `DropsSourcesDialog`, with a tab per category and a tile per zone or source.
    - Each tab counts its zones or sources with a selected leaf. Only the open tab mounts its tiles.
    - A row above the open tab's tiles counts its selected sources and their items, the worn ones left out as in the
      Sources header. A tile's own item count includes them. Its "Select all" checkbox is unchecked,
      mixed or checked with the tab's selection. A press selects every source of the tab, or deselects them all when all
      are selected.
    - A tile's box selects or deselects the whole node. A zone's tile counts its items and its sources, and a partly
      selected one says how many of each are selected. Every label says "sources", never "bosses": a zone also holds
      drops no boss owns.
    - A zone's tile folds out a toggle button per source. A selected source is a `field` button with a check and a
      deselected one an `outline-field` button with a plus.
- Drops lists what a level-60 character still wears (`dropsLevelItems`, `DROPS_MIN_LEVEL` 45).
    - A dungeon's level (`dropsDungeonLevels`) is the highest `Player.requiredLevelOf` of every database item it drops,
      whatever the class or phase. A dungeon below 45 leaves the tree.
    - Raid drops stay. Any other source stays only on an item that needs level 45.
    - The Sources tree and the item list hold the items the cutoff, the phase, the player's side and the class let
      through (`dropsPhaseItems`, `dropsFactionItems`, `dropsUsableItems`).
    - If one of its sources is a drop and the database holds one of its suffixes, a random-suffix item is listed. It
      keeps all its sources.
    - Such an item is listed once, with the suffix its options rate highest on the player's EP weights
      (`Player.getBestRandomSuffix`, the gear picker's pick). It is sent with that suffix (`dropsItemSpec`).
    - The gear picker's filters (`sim.getFilters()`) never reach Drops.
    - `dropsSetupFor` keeps the cutoff until the database or its item count changes. It keeps the items, their source
      keys and the tree until one of those changes, or the phase, the side or the class. It picks each suffix on every
      read, so the pick follows the EP weights. `useDropsSetupRead` rebuilds the Setup pane when they change.
    - A worn item is listed but never sent. As in `single_change`, an item is worn when its id and suffix are, under any
      enchant (`dropsItemKey`). If the worn copy has another suffix than the pick, the item is new and is sent.
    - The items dialog, the result rows and the source cards name a random-suffix item with its suffix, as the gear tab
      does, and its icon's tooltip shows that suffix. The dialog's search reads the suffix's name, and its stats filter
      the suffix's stats.
- The Items column is a summary card (`DropsItemsCard`). It shows:
    - how many non-worn items are selected, of how many are listed,
    - how many of them the dialog's filters hide (`dropsHiddenIds`) and how many of those are selected, with a Show
      them link,
    - a tile per slot with its selected count. The tile's tooltip adds the slot's hidden count. The tiles and the
      dialog's By slot rail take the Combinations groups and order (`dropsItemsBySlot`), which `DropsItemList.hands`
      carries.
- Every count on the card holds the items the filters hide. A worn item is in none of them.
- Show them opens the dialog on All with the search cleared and the hidden sheet open.
- The card's Clear link deselects every listed item, and the worn ones stay as they are. Screen readers hear it as
  "Clear items", which tells it from the Sources card's Clear.
- The card's Choose items button opens `DropsItemsDialog`, laid out like the gear picker.
    - A press on a slot's tile opens it By slot on that slot's entry (`dropsSlotRailKey`) and clears the dialog's
      search. Choose items opens it on the entry it closed with, the search kept.
    - Each opening scrolls the rail to its open entry.
    - On top sit a search field, a Filters button and the By slot / By source switch.
    - A rail holds All and then one entry per slot or source, each with its selected and listed non-worn counts.
    - The open entry's items sit in a `VirtualList`. A row of it holds one item per `COLUMN_MIN_WIDTH` (480) pixels
      of the list's width, three at most, so the items read across. A press, the hover and the box are each item's
      own.
    - The dialog is full size, as the stat sweep's is. The rail and the list fill its height.
    - By source, the rail lists each Sources tree node that holds sources (`dropsItemsBySourceParent`: a dungeon over
      its bosses, a category over its zones). A press on a node expands it to its sources. The sources are what a
      press opens.
    - From `md` up, every rail row, by slot or by source, has a box (`DropsRailRow`). The box selects or deselects
      every non-worn item under it that the filters pass, and its state reads only those items.
    - The rail is built from the items the search leaves. So its counts and boxes follow the search, and a group the
      search empties leaves the rail. The filters take nothing out of the rail. An entry's counts hold the items the
      filters hide, so the rail reads the same numbers as the card. Its box leaves them out, and is off when the
      filters hide every item under it.
    - The list holds the open entry's items that pass the filters. A bar pinned under the list, "Hidden by filters
      (N)", counts the hidden ones. The bar shows only while the open entry has hidden items.
        - The filters hide no worn item (`dropsHiddenIds`). It has no box and sits in no count, so it stays in the list.
        - Clear selected deselects the hidden items and is off when none is selected. It sits at the bar's end, before
          the chevron. Below `md` the selected count sits under the label.
        - A press anywhere on the bar but Clear selected opens or closes the hidden sheet. The label is the button the
          keyboard and screen readers use. The bar has the hover colour, and the label has none of its own.
        - The sheet covers the lower three fifths of the list and has its own `VirtualList` of the hidden items. The
          list above it is dimmed by a backdrop and inert. A press on the backdrop closes the sheet.
        - Bar and sheet are a Base UI `Collapsible`: the label is its trigger and the backdrop with the sheet its
          panel. The panel fades and the sheet slides on `data-starting-style` and `data-ending-style`, so the sheet
          leaves the DOM only after it has closed.
        - An open sheet stays open as the rail opens another entry and across Choose items openings, and the entry
          the rail opens changes its items. Opening an entry, a search or a filters edit that leaves the entry no
          hidden item closes it. A slot tile opens the dialog with the sheet closed.
        - An entry whose items are all hidden shows "The filters hide every item here." in place of the list. "No item
          matches the search." shows only when the search leaves the entry nothing.
    - Below `md` (`useMediumLayout`) the rail is one row of chips that scrolls sideways above the list. By source it has
      one chip per parent. A chip opens all of its items and a second row of its sources under the first.
    - The chips have no boxes. So below `md`, Select all and Clear selection above the list select or deselect the
      open entry's non-worn items that the filters pass. Only the hidden bar's Clear selected reaches the hidden ones.
      Each item row's sources sit under its name, at the same row height.
    - All lists each item once. A source's rows leave out that source.
    - Arrow up and down move the open entry (`railStep`, shared with the gear picker's slot rail) over the entries a
      press could open (`dropsRailKeys`). From an open entry whose row is hidden, they step on from its place in the
      rail. A row is hidden under a collapsed parent, or when it was opened in the row of sources below `md`.
    - The Filters button opens the gear picker's `FiltersMenuView` with only the rows a list of every slot can use.
      These are item level, stats, bonuses, armor, weapon and ranged.
    - The menu works over Drops' own `DatabaseFilters` (`dropsDefaultFilters`, the class's defaults until set).
      `Player.passesItemFilters` holds the checks both lists run. Drops runs them for each item's first slot.
    - Search and filters only change what the dialog shows. A selected item the search hides, or the filters put in
      the hidden sheet, stays selected and is sent. Neither reaches `BulkSettings`, the seed or the count.
- One blob stores the Drops settings per spec, a `BulkDropsSettings` (`proto/ui.proto`) under `bulk-drops.v1`
  (`loadStoredBulkDropsSettings`, `storeBulkDropsSettings`). Each setter stores the whole message. Its fields are:
    - `sources` (the selected leaf keys, sorted),
    - `excluded` (item ids deselected under them, sorted),
    - `view` (`sources` or `items`),
    - `order` (the Sources view's order, `BULK_DROPS_ORDERS`),
    - `item_order` (the Items view's order, `BULK_DROPS_ITEM_ORDERS`: `slot` until set, or `gain`),
    - `hide_downgrades` (the Items view's Hide downgrades box, off until set),
    - `filters` (the dialog's filters),
    - `combined_gain` (the Combined gain box in `DropsRunCount`, off until set),
    - `target` (the Target ± in percent, `BulkSlice.dropsTarget`). It is stored as 0 at
      `ROUND_DEFAULT_TARGET_ERROR_PCT`, and 0 or below loads as that default.
    - `metric` (the metric the run ranks on, `BulkSlice.dropsMetric`).

    A blob that does not parse loads as nothing stored. An empty or unknown view or order loads as its default.

    The sources, the excluded ids, the target and the metric bump `settings` so the count refreshes. The target and the
    metric move the cache key. While Drops ranks on the Score, a change of the Score mix does both too (`setScoreMix`).
    The view, both orders, the filters, the Hide downgrades box and the Combined gain box do not bump it.

- The Drops request (`dropsRequestSettings`) is `BulkSettings` with `single_change` on, the selected items as `items`
  (a random-suffix item with its picked suffix) and Gear's enchant pool (`enchantPresetPool`).
    - It sends `rankToBaseline`. So the ranking shows every candidate and returns each once in `top_results`.
    - It always runs in Target ± mode, at its own target (`dropsTargetErrorPct`, sent as `BulkSimOverrides.targetErrorPct`).
      With power tools on that is the stored target, and without them `ROUND_DEFAULT_TARGET_ERROR_PCT` (0.1).
    - Simulate's mode, count and Target ± never reach a Drops run's request. The progress line's "→ N%" shows the
      target the request carries.
    - It ranks on the Drops metric (`rankingOverrides(host, 'drops')`, sent as `BulkSimOverrides.rankingMetric`).
    - The combination count request (`Sim.getBulkCombinationCount`) carries Simulate's precision, which a count does not
      read. The count's cache read builds the run's request with the Drops target and metric (`dropsRequest` in
      `ui/features/bulk/model/drops/request.ts`).
    - The run ranks every returned row (`rankEncounterResults` with 0 top results).
- The Drops run card and the dock bar count candidates, not combinations. They count every candidate of the selected
  items, the current gear left out.
    - `combinations` counts the ones the cache does not hold, and `BulkSlice.dropsCached` the candidate rows it holds.
    - The card shows their sum (`bulkDropsCandidates`). The iterations read the sum too, so the estimate stays the
      same after a run fills the cache.
    - An all-worn selection counts 0 and Simulate stays off. One uncached candidate is enough to run. While the cache
      holds a row, none is needed (`canRunDropsBatch`, `canRunBatch` with a minimum of 1, or 0).
    - `useCanRunDrops` holds Simulate off until the sim is ready.
    - In Drops the count reruns on every sim change (`subscribeSimChange`), as any input of the request but the Max
      moves the cache key.
    - Its iterations are the rank to the baseline's estimate (`bulkDropsIterations`,
      `estimateRankToBaselineIterations`).
    - The row for the iterations, `TotalIterations`, is shared with the Gear and Builds cards and carries the limit
      warning.
    - Under a worn two-hander a help icon on Items selected says the selected one-handers and off-hand items are
      skipped, since they make no candidate (`dropsTwoHanderSkipped`). The count places each selected item in every slot
      `getEligibleItemSlots` and `canEquipItem` allow, as `single_change` does. The generator itself says nothing.
- Drops results: `dropsResults` is the mode's own, like Gear's and Builds'. With none, the pane renders nothing.
    - A run also stores `dropsRunSources` (the selected leaf keys) and `dropsRunFaction` (`player.getFaction()`) as it
      started.
    - The source cards group by those, never by the tree or the race as they are now. The grouping is `dropsRunGroups`,
      the one card pipeline `DropsResults` and `dropsCombinedSets` share.
    - `dropsItemLookup` resolves items one id at a time (`dropsLevelItemById`, else `getItemById`) through the faction
      filter but not the phase filter. So a run keeps its cards after a phase switch. An item keeps only the sources
      the level cutoff keeps, so a card names no source the Sources tree hides.
- `DropsResults` shows `DropsSummary`, then the Sources view or the Items view.
    - The Sources view holds one `DropsSourceCard` per selected leaf the rows reach. Best gain comes first, and cards
      with no upgrade come last. Each icon but a worn one carries a [+] that equips the item's best row. The [+]
      always shows and widens to an "Equip" bar under the pointer or the keyboard focus.
    - The Items view holds Gear's result rows with no header and no rank, in the `BulkRankingList` all modes share.
    - An Items row shows the new item's name, with a BoE pill (`DropsBoePill`) when its `UIItem.bind_type` is on
      equip. The Items dialog's rows show the pill after the name too.
    - The row shows its enchant under the name, as the gear tab draws one. Its slot and sources sit in a
      `DropsItemLabel` beside its slot.
    - The Items view lists the current gear's row and, per item, every row that is a proven upgrade. A ring upgrading
      in both slots lists both. An item with no proven upgrade lists its best row.
    - A card click filters the Items view by the card's source. The click switches the stored view to Items. The
      filter is not stored.
- The Items view's Hide downgrades box leaves out the clear downgrades (`dropsDowngrades`), and its label counts them.
    - An item is one when its listed row is a proven loss in the run's metric. A proven gain in another listed metric
      keeps it. So a tank keeps an item that costs DPS and lowers DTPS. On a Score the loss alone
      decides.
    - An item within its error stays. The current gear's row always stays, and a slot group with no row left has no box.
    - The CSV holds every row whatever the box says.
- The Items view's Order by is Gain or Slot.
    - Gain puts every row by gain (`byGain`), with the current gear's at its rank.
    - Slot (`dropsItemsView` with `bySlot`) puts the current gear's row on top as the reference. Then comes one
      `DropsSlotSection` box per slot group a shown row's new item sits in, two per row from `xl`.
    - The boxes take the dialog's groups, labels and order (`getBulkItemSlot`, `compareBulkSlots`). So a dual
      wielder's hands are Weapons, after Ranged, and Protection Warrior's read Weapons, Off Hand, Ranged.
    - Each box counts its items with a proven upgrade, an item once however many of its rows upgrade.
    - Rows go by `byGain` within a group. Tie groups are chained per group and drawn inside its box
      (`BulkResultTieGroup`'s `boxed`).
    - The sections render whole, outside the virtual list, as a run holds a few hundred rows at most.
- Every % and every delta uses `baselineGap` (`row_metrics.ts`), never `row.avg - current.avg`. `baselineGap` is:
    - the paired difference (`paired_diff_to_baseline`) on a row with a paired error and a paired difference,
    - 0 on a row that sims as the current gear (`simsAsBaseline`),
    - the gap between the averages on any other row.

    A cached row pairs with the baseline of the run that stored it. A row ends at its own count while the baseline runs
    on. So its average can sit below the current gear's while its paired difference is an upgrade.

- A paired row, and one that sims as the current gear, shows the current gear's value plus its `baselineGap`,
  ± `ROUND_Z95` × its paired error (`pairedMargin95`). The current gear's row and any other row show their own mean
  and ± (`bulkRowMetrics` with `drops`).
- A row's gain is `metricLead` of its `baselineGap`, so a fall in DTPS or in the chance of death is a gain. The items, an item's rows and
  the Items view's rows go by gain, largest first (`byGain`). The CSV keeps that order under either Order by. The CSV's
  `diff` and `diff_pct` take `baselineGap` too, and its value and margin are the row's as `bulkRowMetrics` gives them.
- An upgrade is a row with a gain above 0 that `isTiedWithBaseline` tells apart from the current gear
  (`isDropsUpgrade`). An item's best row is its proven upgrade with the largest gain, else its row with the largest
  gain.
- The summary's Best drop tile is `DropsSummary.bestDrop`, the single upgrade with the largest gain.
- The summary's Farm first tile is `DropsSummary.farmFirst`, the Recommended order's first card whatever order the
  view shows. It reads "N of M drops" as the card counts them. It is null when no card holds an upgrade. The tile then
  shows a dash beside a best drop.
- A card's footer reads "N of M are upgrades". M counts the card's strip, the source's worn items too. A worn item the
  run simmed with another suffix is in the strip once, as the new item.
- `lookupEquipmentSpec` packs a result's items into the first free slot each fits. A ring or trinket simmed in the
  second slot beside an empty first one then shows the first slot's gear, so `dropsResultItems` keeps one row of two
  that show the same gear (`distinctGear`). The run still sims both candidates.
- The Drops cache (`ui/sim/cache/drops_cache.ts`) is its own IndexedDB database, `__forever_drops-cache`, apart from
  the reforge cache's. A rerun sims only the selected items no earlier run under the same request simmed.
    - An item's candidates hold no other item (`single_change` places one new item against the worn gear). So the
      cache is per item.
    - The key (`dropsCacheKey`) is the request `Sim.makeBulkSimRequest` builds, seed included, with its request ids,
      the player's database, the rotation's APL uuids and `BulkSettings.items` cleared. The sim reads a uuid only to
      tie a validation message to its value. The rotation editor gives a uuid to a value that has none, with no change
      notice. So a uuid in the key would move the key when the editor opens. `CURRENT_API_VERSION` and
      `BUILD_INFO.commit` follow, then the item's key, `:<item id>:<suffix id>` (`dropsItemKey`, suffix 0 on an item
      without one). The EP weights that pick the suffix are not in the request, so an item sent with another suffix is
      simmed again.
    - The key hashes `simOptions.precision`, its Max cleared, with the rest of the request. So an item simmed at another
      Target ± is simmed again.
    - The key hashes the player as sent, its healing model included. So a tank's item simmed with another healing
      model is simmed again.
    - A local dev flow names the commit it started on, which a Go edit does not move. The dev flows are `vite serve`
      in `make devmode`, and `vite build -m development --watch` beside the air-rebuilt Go server in
      `make rundevserver`.
    - So the cache holds only in a production build (`import.meta.env.PROD` and mode `production`) that names its
      commit (`dropsCacheOn`). A production build from a dirty tree still names its HEAD.
    - Each entry holds the item's rows. A row holds the slots it changes on the baseline as sent, avg, stdev, its own
      `n` and `sumSq`, the paired error and difference to the baseline, and its other metrics. An item that made no
      candidate holds an empty list.
    - `runBulkBatch` reads every selected item in one transaction (`dropsCacheHits`) and sends the rest
      (`dropsUncachedRequest`). With every selected item held, it sends an empty candidate list that sims the
      baseline alone and sends no bulk settings. It puts the held rows after the sim's (`withDropsCachedRows`).
    - A held row has no `tieGroup`, since one would group it with rows of the run that stored it. So it ties with the
      baseline by its paired error, and with any other row by the unpaired test at its own `n`.
    - Only a finished Drops request is stored (`storeDropsRows`). A cancelled or failed one is never stored, and the
      Combined gain request is never stored.
    - Entries unused for 14 days go. Past 50 000 entries the least recently used go (`deleteOldest` in
      `ui/sim/cache/idb_lru.ts`, which the reforge cache prunes with too).
    - A failing database reads as nothing held and stores nothing.
- Combined gain (`dropsCombinedGain`, opt-in): once the Drops request finishes, `runBulkBatch` runs one more step
  with one request (`BulkModeRun.lastStep`, `runCombined` in `dropsModeRun`).
  It holds a set for every card with more than one upgrade (`dropsCombinedSets` in `model/drops/combined.ts`, which
  groups the cards as `DropsResults` does).
    - A set is the card's upgrades worn together. Each upgrade, largest gain first, takes its best upgrade row that
      passes three checks:
        - No earlier pick took the row's changed slots (by item id and random suffix, against the current gear).
        - Nothing left in the set is a copy of one of the row's Unique-Equipped items.
        - No limit category then holds more items than its `limitQuantity`, or one when it states none. The gear tab
          keeps the same count when it equips. So a set can hold two Artisan's Tier pieces and leaves out a third.
    - The row brings every slot it changed, so the generator's hand rules carry over. A ring may take the other ring
      slot.
    - A card where fewer than two fit gets no set.
    - The request sends the sets as `candidates` with `rankToBaseline` and `BulkSettings.create()`, on the Drops
      request's encounter, target and metric. They are deduped by gear key (two cards can share a set), so every set is
      a row.
    - The request's seed is its own. So each gain is the row's `baselineGap` against that request's own baseline.
    - `dropsCombined` stores by card key the gain, its margin, the baseline's mean of the ranked metric and the
      included and left-out ids. The margin is `ROUND_Z95` × `pairedErrorToBaseline`, 0 on an unpaired row.
    - The card shows the gain and its ± as a % of that baseline, and the run's current value plus the gain. An info
      tooltip names the set and any upgrade left out.
    - A gain counts as proven (`isProvenCombined`) only when its `metricLead` clears its margin, the rule a single
      upgrade passes at `ROUND_Z95`. An unproven or unpaired gain stays grey, and its tooltip says so.
    - The request reports through the same progress bar under its own title. Its step is a group of its own, so the
      time left never predicts it from the Drops request.
    - It runs after the encounter push. So a cancel or error in it keeps the Drops results and restores the gear.
    - Every run clears `dropsCombined`.
- The Sources view's Order by menu (`dropsOrderedGroups`) applies at the view only. The run's summary
  (`DropsRun.summary` from `dropsRunGroups`) takes Farm first from the Recommended order whatever the menu shows.
    - Recommended puts best gain first and cards with no upgrade last. A run of cards whose best upgrade rows
      `buildTieChains` brackets together goes by gain per drop (`gainPerDrop`), then best gain.
        - A drop card's gain per drop is the sum of its upgrade gains over the source's loot table
          (`DropsSourceGroup.lootTable`). The table is every item the database lists for the source, usable or not.
          The database holds no drop chance and no count of items per kill, so each item of a table counts the same.
          Once the page loads the leftover items (`loadLeftoversIfNecessary`, when the worn gear holds an item
          `db.json` lacks), the table counts theirs too.
        - A quest, crafted, reputation or vendor card hands out the item the player picks, so it counts its best
          upgrade whole.
    - Biggest upgrade is `dropsSourceGroups`' order.
    - Most upgrades goes by count, then share.
    - Zone goes by the label's detail, Recommended within a zone.
    - Combined gain is offered only while `dropsCombined` is set. It puts proven sets first, then goes by the combined
      gain. The cards without one follow by best gain.
    - A stored Combined gain order reads as Recommended on a run without it, and stays stored.
    - Only Recommended numbers the cards. `DropsSourceCard` dims on a null `best`.
- Equip from a Drops row or card icon equips in place and stays on the Upgrades side (`equipAndToast`). A Gear or
  Builds row's equip opens the gear tab (`equipAndAnnounce`).
    - The Drops toast carries Run again. That button holds the run button's gate (`canRunDropsBatch`,
      `bulkRunLimits`, Drops mode, sim ready). So it stays off until the equip's recount clears `combinationsPending`.
    - The button closes the toast and calls `runBulkBatch`, which takes the gear it starts on as the baseline.
- Drops results read as out of date (`dropsStale`) for one of these kinds, checked in this order:
    - `gear`: the worn gear is no longer `BulkResults.currentGear`.
    - `selection`: the selected items, each with its random suffix, are no longer the run's (`BulkSlice.dropsRunSelected`,
      which `runBulkBatch` sets with the run's sources). So a change of the EP weights that picks another suffix counts.
    - `metric`: a run now would rank on another metric than the run's `BulkResults.metric`.
    - `setup`: any other input of the request differs, such as the encounter, the talents, the rotation, a buff or a
      consumable. `dropsRequestKey` (`model/drops/request.ts`) keys the request with `dropsCacheKey`, whatever the
      cache's state. `dropsModeRun` keeps the run's key (`BulkSlice.dropsRunKey`). The Drops count
      (`calculateBulkCombinations`) writes the key of the request as it stands (`dropsCurrentKey`) before its first
      await. A key that could not be built is null and raises no notice. The Combined gain toggle is not in the
      request.

    A notice with Run again then takes the place of the "Next upgrades only" one, the summary dims, and every row's
    gain loses its colour. It is derived, so wearing the run's gear again, restoring the selection, picking the run's
    metric or undoing the change clears it.

    - Its title, "These results are outdated", is the same for every kind. A gear change reads "You changed your gear
      after this run." It names no item, so it covers any change to the worn gear.
    - A selection, metric or setup change reads "Your configuration changed since this run." A selection change adds
      the selected counts when they differ.
    - A row whose gear is worn reads "Equipped" in place of Equip (`BulkResultRowView.equipped`).

- Drops rows show their value whatever the hide-damage display setting says, since every Drops output ranks on the
  run's metric. A Gear or Builds row shows its value while damage is shown or while the run's metric is not DPS.
- In a Drops CSV the `rank` column skips the current gear's row. Gear and Builds rank it like any other row.
- Drops has no Compare button and no encounter list, since a Drops run has one encounter. Its CSV export sits at the
  end of the view switch.
- `bulkRunMode` (`ui/features/bulk/model/mode.ts`, from power tools and the stored mode) is the one gate.
  `runBulkBatch` reads it.
    - `useBulkMode` derives `builds` and `drops` from it (`bulkRunsBuilds`, `bulkRunsDrops`) for the Setup pane. In
      Builds the pane shows `BulkBuildsColumns` in place of the item picker, and in Drops `DropsSetup`.
    - Outside Builds the Builds picks stay stored and count again on the way back.
- Each mode keeps its own last results (`gearResults`/`dropsResults`/`buildsResults` on the slice, by mode in
  `BULK_MODE_FIELDS`). A run writes only the mode it started in. The Results pane, the encounter list, the CSV export
  and Compare read the shown mode's through `useBulkResults` (`bulkModeResults`). A mode with no result has its Results
  tab disabled, with the hint to run a simulation as the tooltip. Compare encounters stays tied to power tools and two
  or more finished encounters.
- The Batch tab waits for the sim (`useSimReady`) before it reads the database, and Simulate stays disabled until then.
- **Builds column** (`BuildBundles`): a bundle is one gear set, one talents and one rotation. It also holds one
  Character, one Consumables and one Buffs & Debuffs entry. It is the unit that runs.
    - The Current bundle (the live gear, talents, rotation and settings) heads the list, ticked by default. Unticked, it
      is stored as `current_unchecked`.
    - The user's bundles follow in stored order, which a drag of a row changes (`moveBulkBundle`, through the kit
      `Tree`'s sortable, so by mouse only). Each is labelled by the name the user gave it (`BulkBuildBundle.name`).
      Without a name, the label comes from its parts (`bulkBundleList`: "<gear set> · <talents> · <rotation> ·
      <settings>", a Current part as "Current gear", "Current talents" and so on).
    - The settings part is one label for the three settings picks (`settingsPartsLabel`). With all three Current it
      reads "Current settings". If the three picks share a name, it is that name. Otherwise it lists the three, joined
      with " / ", a Current one as "Current settings". Result rows, the CSV, Compare and the progress table show it as
      the bundle's settings.
    - A named row's label tooltip lists its parts, one per line, after the "Same as …" reason on a disabled row. These
      are the gear set, talents, rotation, Character, Consumables and Buffs & Debuffs, in place of the one settings
      label (`BulkSetupLines` with the three settings kinds). It opens on the label's hover, and on the box's focus only
      when the row is disabled. The reason and the parts describe the box and the row's buttons for keyboard and screen
      reader users either way.
    - Each row has a pencil that reopens the dialog on its picks and name. Saving replaces the row and keeps its checked
      state. Each row also has an × behind a confirm. The Current bundle has neither and cannot be named.
    - New bundle opens `BulkBundleDialog` with an optional Name, whose placeholder is the label the picks give. Six
      pickers sit under it: Gear set, Talents, Rotation, Character, Consumables and Buffs & Debuffs. Each offers
      Current, then the spec's presets, then the user's saved entries (`bundleOptions`). A settings picker lists the
      presets and saved entries of its own Settings card, and its Current option reads "Current settings". The name is
      saved trimmed.
    - Save is off while all six picks are Current. It is also off while the name matches another bundle's label, the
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
    - the settings as `applyBulkSettings` sends them (`settingsContentKey`). These are the live settings with each
      picked group laid over them (`mergeSettings`). An item swap that is off reads as none. A Character entry without
      spec options reads with the live ones through `withLiveSpecOptions`. The current settings are read by
      `useCurrentSettings` (`readSavedSettings` at run start). Until they are known, each picked part is compared by its
      own content, so a Current part matches only another Current one.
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
      list, or from settings picks that hold the live settings.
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
  left out (`usePickableEncounters`, which the single sim's encounter picker lists from too).
    - The current encounter is checked by its empty ref in the stored refs, seeded on fresh storage, and runs unnamed.
    - While the current encounter is ticked, an entry that sims like it is disabled and shown unchecked, "Same as
      Current encounter". `bulkEncounterList` compares the encounters without their proto version or target names.
      The entry keeps its stored state, and it does not run or count. With the current encounter unticked it runs under
      its own name.
    - A later entry with the content of an earlier checked one is disabled the same way, "Same as <encounter>".
    - For a tank the healing model of a preset or saved encounter is part of what it sims. Two entries are the same
      only when they sim with the same model. The current encounter and an entry without a model sim with the live one.
      An entry whose model equals the live one (`liveHealing`) counts as an entry without one. So a tank's saved copy of
      the live encounter is "Same as Current encounter" until either model changes.
    - `bulkEncounterEntries` keeps an encounter's healing model on its entry for a tank alone, as loading the encounter
      gives it to a tank alone. `pickableBulkEncounters` and `useBulkEncounters` read through it, so for any other spec the
      rows compare and run by the encounter alone.
    - A tick rebuilds the stored refs from every pickable ref (`checkedRefsAfter`), so their order follows the list.
- The plan (`builds.ts`):
    - `bulkBundleRuns` gives the Current bundle first while it is ticked, then every checked bundle the list shows that
      duplicates none, in list order. An unticked Current bundle does not run, and nothing sims the live setup.
    - `bulkBundlePlans(bundles, setupsOf)` gives each bundle its gear set's setups.
    - `bulkBuildPlan` leaves the twins out. It groups the bundles with the same talents, rotation and three settings
      picks by ref (`buildKey`), in the order of each group's first bundle.
    - A group runs under that bundle's talents, rotation and settings. So a gear setup only ever sims with its own
      bundle's, and setups never collapse across groups.
    - Within a group, setups equal by gear identity and bonus stats run as the first. The group splits into one request
      per bonus stats and resolved rotation its setups give (`BulkSimOverrides.build`: talents string, rotation, bonus
      stats).
    - Resolved rotations compare by what the sim reads (`simmedRotationKey`), so an Auto and a Simple pick that generate
      the same list are one request.
    - Ring enchants are stripped per group by its settings' professions (Enchanting in the bundle's settings, the live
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
- `BulkSimOverrides.healingModel` is the healing model of a tank's preset or saved encounter, which Builds sends beside
  that encounter (`bulkEncounterRuns`). `prepareBulkSimRequest` writes it on the request's player after
  `applyBulkSettings`, filled for the encounter's first target as an entry's is (`getHealingModelFor`). So the entry's
  model wins over the live one, which a bundle's settings keep. The current encounter and an entry without a model send
  none and keep those, as Gear and Drops do: their picker has already put the encounter's model on the player.
- `BulkSimOverrides.build` sets the talents, rotation and bonus stats. A Simple rotation also sends its own
  `hpPercentForDefensives` (as `player.cooldowns`), and an Auto or APL one keeps the live threshold.
- `BulkSimOverrides.settings` is the settings a request runs under: the live ones with the bundle's picked groups laid
  over them. The current settings send none.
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
    - With runs but only one build in total, the card shows "Select a second build to compare." and Simulate stays off.
    - The iterations limit applies per request. Simulate needs no request over the combinations limit. With power tools
      on it also needs no request whose estimated iterations pass the iterations limit (`canRunBatch`,
      `canRunBuildsBatch` in `selectors.ts`).
    - Without power tools Gear gates on the combinations limit alone. Past the iterations limit the card warns, without
      the Top results hint, and the batch still runs. Builds needs power tools, so it always gates.
    - The card estimates every request with the batch's top results (`bulkBuildsCount`, and in Gear mode
      `bulkGearIterations` from the combination count).
    - A request that shows every candidate costs 10,000 per candidate and the baseline in the estimate. With All, from
      1,000 candidates a request passes the browser's 10,000,000 limit, the card warns, and Simulate is off. With power
      tools on, the warning ends with a hint to lower Top results.
    - A stored negative top results loads as its mode's default.
    - A column with nothing ticked leaves no run. The card names each such column ("Select at least one row
      under Builds", "… under Encounters").
- `rankEncounterResults` (`results.ts`) merges an encounter's requests into one list.
    - It takes the metric the requests ranked on, records it as `BulkResults.metric` and sorts best first by
      `metricLead` (`ui/sim/settings/display_metrics.ts`, with `lowerIsBetter` and `gainPct`). `byGain` is in
      `row_metrics.ts`.
    - The list holds the batch's top results across all of them (every row with All). It adds the current gear's
      reference row, under the Current bundle's talents, rotation and settings, when a request is the reference request
      (`BulkFinishedRequest.reference`). Compare gives every ranked set a row.
    - Only rows from the reference request keep the backend's paired errors. The others fall back to the unpaired test,
      and the tie test uses the fewest iterations of any request.
    - Any other request's baseline is a row of its own setup (`BulkFinishedRequest.setups.baseline`, at that request's
      reference value).
    - With the Current bundle unticked there is no reference request. The top results are setup rows alone, and every
      row is unpaired. The best row is the reference (`originalGearResults`, with `BulkResults.referenceIsCurrent`
      false).
    - The best row shows no delta but keeps its items and Equip. Only the current gear's row reads "Current gear" over
      its value and hides both. Every other row shows its loss against the reference with the usual delta and
      significance colours. For DTPS and the chance of death a rise takes the loss colour (`lowerIsBetter`).
    - A row's delta and each line under it read "-0.81 (2.39%)" (`formatBulkDelta`), as the sidebar's change to the
      reference does, whatever the metric. Tight places, such as the Drops cards, show the percent alone (`gainPct`). The
      Score counts TMI and the chance of death in percentage points (`scoredChange`).
    - Every delta's percentage is of the reference's value. This holds in the rows, the encounter list, the CSV's
      `diff_pct` and Compare (`formatDeltaText` in `ui/sim/utils/format.ts`, shared with the results sidebar). 1000 →
      800 and 1000 → 1200 both read 20%. Over a reference of 0 a row and a Compare cell show the plain difference with
      no percentage, the cell tints neutral (`MatrixCell.gainPct` is null) and `diff_pct` is empty. A Drops card reads
      0% there, and the chance of death its points (`dropsCardView`).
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
    - Equip (`equipAndAnnounce` in Gear and Builds) runs `equipBulkResult`, then opens the gear tab and shows a toast.
      It applies, in one `batch`, the gear, talents, rotation and bonus stats of the row's gear setup, and the row's
      settings. A row under the current settings leaves the live settings alone.
    - A row with no gear setup, every Gear-mode row and the Builds reference row, applies the gear only and leaves the
      talents alone.
    - The CSV (`bulkResultsCsv(entries, { drops, otherMetrics })` in `results_csv.ts`) has the columns `encounter`, `duration`,
      `variation`, `rank`, `current_gear`, `<metric>`, `<metric>_margin_95`, `diff`, `diff_pct`, then `<other>`,
      `<other>_margin_95`, `<other>_diff` and `<other>_diff_pct` per metric the rows list, `talents`,
      `talents_string`, `gear_set`, `changed_enchants` ("Slot: Enchant" per changed enchant, joined by "; "),
      `rotation`, `settings` and `bundle` (the bundle's name, empty without one), then four per slot.
    - `<metric>` is the key `metricKeyOf` gives the run's metric (`BulkResults.metric` of the first entry), such as
      `dps` or `dtps`. `diff` and `diff_pct` are against the reference row, and `current_gear` marks a row that wears
      the gear worn when the batch ran.
- Stored per spec:
    - `bulk-build-bundles.v2` (`BulkBuildBundles`: the bundles in list order with their checked state and name, and
      `current_unchecked`),
    - `bulk-encounters.v1` (`BulkEncounterSelection`: the checked encounter refs in list order),
    - `bulk-build-enchant-presets.v1` (the enchant presets checked in Builds, apart from Gear mode's pick in
      `bulk-enchant-presets.v1`),
    - `bulk-mode.v1`,
    - `bulk-ranking-metrics.v1` (`BulkRankingMetrics`: Gear's and Builds' ranking metrics, the Score mix with its slider,
      custom numbers and Custom switch, and the single sim's Score switch).

    None of the Builds picks bumps the slice's `settings` counter. Drops' blob, `bulk-drops.v1`, is under Drops above.

- With two or more finished encounters and power tools on, the encounter list offers Compare encounters. It is a table
  (`compareMatrix` in `ui/features/bulk/model/results/compare.ts`) with the current gear's row, then every set's. It
  has a column per encounter by fight length.
    - Each cell is the set's difference in the ranked metric from the current gear, in % of the current gear's value.
      It is tinted on a diverging scale (`gainTint`, five steps either way, each a fifth of the column's largest gain
      or loss). The tint goes through `metricLead`, so a fall in DTPS or in the chance of death tints
      as a gain.
    - The encounter's best is outlined, the minimum for a metric that ranks the lowest first and the maximum otherwise. A dashed gap marks where
      the encounter did not rank the set. The tooltip gives the rank, the value with the metric's label, the
      fight-to-fight spread and the gain.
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
    - Each row gives the encounter's best value of the ranked metric and its difference from the current gear. With
      the Current bundle unticked it gives the best value alone, under its own caption
      (`results.encounters_caption_best`). Both captions name the metric (`{{metric}}`, from `metricLabel`).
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
    - A `rankToBaseline` request (Drops) reads "Comparing N drops to your gear" throughout. N is the items it sends
      (`BulkSettings.items`, the selected items the cache does not hold), which a ring or a one-hander makes two
      candidates of. On a request with no items, N is its candidates.
    - With a Target ±, both ranking steps carry the widest ± among the baseline and the current shown rows, and its
      target. These are `precision_error` and `precision_target`, both 0 with a count. With `rankToBaseline` the ± is
      the baseline's alone. With power tools a one-step batch's dialog reads it, "±0.31% → 0.20%", in place of the
      iterations (`simProgress`). Before the first decision it reads the target alone.
    - Once the baseline and every shown row meet the Target ± (`meetsPrecision`), the run goes on until the order is
      settled. The line then reads "Order: 15 of 20 pairs settled" (`sidebar.precision.running_order`).
    - Go makes that switch. It sends `settled_pairs` and `total_pairs` (in `ProgressMetrics` natively, in
      `BulkRankingDecideResult` from the session) only while the target is met, from the result floor. It sends 0 and 0
      otherwise and with a count. The dialog shows the order line whenever the total is above 0.
    - The total is the shown rows' adjacent pairs plus one for each candidate still live outside them, a comparison
      against the cutoff. The settled count is the adjacent pairs settled at the last decision (`countPairs`). So it can
      fall between rounds, and it reads all of them only as the run ends.
    - With `rankToBaseline` the total is every candidate. The settled count is the candidates whose pair with the
      baseline settled.
    - The dialog's bar reads the whole batch. It adds the finished steps and the running step's held fraction, over the
      steps, in thousandths with a percent readout floored. So it shows 100 % only at the end.
    - Outside Drops, a batch of more than one step lists its steps in the progress dialog as a table
      (`BulkProgressSteps`: Encounter, Settings, Talents, Rotation, status). It has one row per encounter and bundle
      group, named from the group's first bundle. Gear mode is one step and shows none.
    - The dialog is titled by the mode the run started in (`bulk_tab.progress.titles`). A Drops run with Combined gain
      on lists its two steps under the bar (`DropsProgressSteps`), in place of the step table. The second is marked once
      `steps.running` reaches the Combined gain step, which `runBatchStep` sets as that step's request starts.
    - Each row carries its own progress line (`ProgressTrackerBar variant="line"` over the row separator), named by its
      encounter and talents ("Run progress: <encounter>, <talents>"). The line shows each request's completed iterations
      over its total, held so it never falls (`requestIterationsProgress`). Each request is weighted by
      `estimateBulkSimIterations` of its candidates, or by `estimateRankToBaselineIterations` with `rankToBaseline`
      (`requestEstimates` and `steps.progress` in `run.ts`).
    - `steps.groups` holds each step's group. `batchSecondsRemaining` predicts a step from its group's latest finished
      step, scaled by their weights. So the time left shows once every group has finished a step, after the first
      encounter.
    - A one-step run, every Gear run included, has no finished step to predict from. So it shows the run's own time left
      under its bar. A Drops run shows its own time left too, with or without its Combined gain step.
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
  ui/sim/sim.test.ts ui/sim/cache/drops_cache.test.ts ui/app/tabs/BulkTabBody.test.tsx ui/app/tabs/BulkTabBody.builds.test.tsx \
  ui/app/SimTabsSection.test.tsx
npm run type-check
```

Reproducibility: run the same `BulkSimRequest` twice through `BulkSimAsync` with the same seed. The results must
be bit-identical. For a request-database change, run a batch against the dev server, which has no `with_db`, not
only the Go tests.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
