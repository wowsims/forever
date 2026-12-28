---
name: wowsims-testing
description: 'Use when WoWSims Forever Go work has to be proven: running the gates run_tests.yml runs before a commit, the with_db tag, a class suite''s .results file, make update-tests, writing a test for an item, enchant, buff, proc rate or class rule and choosing its file, a snapshot test, or printing a value at runtime before claiming it. Use it too when a spec package panics with "No DB data for enchant", a package passes with none of its tests compiled, a .results file moves with no cause or disappears after update-tests, TestRegisteredEffects or a tools/database test turns red after a merge, a test skips instead of failing, a suite cannot see the spell a change touched, a test asserts a number the game files state, or a piped gate looks green. UI gates and component tests are wowsims-ui; regenerating generated files is wowsims-db-pipeline; the APL validation dump is wowsims-apl; judging a diff is wowsims-review; the port sequence is wowsims-spec-implementation; the spell skills map is wowsims-spells.'
---

# wowsims-testing

A sim change is proven by a run that could have failed on it. The rule this skill exists for: before reading a pass as
evidence, check that the suite exercises the change, that the tests compiled at all, and that no `.results` file moved
for a reason you did not intend. Text here follows `wowsims-conventions`.

## Where things live

| Path                                                    | What it is                                                                               |
| ------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `.github/workflows/run_tests.yml`                       | the CI gates: `build-ui`, `test-ui` (vitest, sharded) and `test` (Go, sharded)           |
| `tools/gates.sh`                                        | `make gates`: the gates before a commit, cut to what the branch changes                  |
| `makefile`                                              | `gates`, `test`, `update-tests`, `spelldata-check`, `skills-check`                       |
| `sim/core/database_load.go`                             | the `with_db` file: loads `db.bin` into the sim's item, enchant and consumable tables    |
| `sim/core/test_suite.go`                                | runs a class suite, compares it against `<Suite>.results`, writes `<Suite>.results.tmp`  |
| `sim/core/test_generators.go`, `sim/core/test_utils.go` | the suite's test matrix (`AllItems` among it) and the helpers a throwaway test builds on |
| `sim/core/spelldata/spelldata_test.go`                  | `withRows`: a test's own copy of the store rows                                          |
| `sim/common/shared/spell_data_heal_proc_test.go`        | `editRow`: one row edited for the length of a test                                       |
| `sim/common/shared/spell_data_aura_test.go`             | the shared item, enchant and aura harness (`auraTesterAt`)                               |

| You are…                                                         | Open                                                                      |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------- |
| running the UI gates, or reading vitest output                   | `.github/skills/wowsims-ui/references/verification.md`                    |
| red after a merge, a pull or on a fresh checkout                 | `references/stale-inputs.md`                                              |
| listing what a spell parse skipped (`SPELLDATA_REPORT=1`)        | `wowsims-abilities-auras`                                                 |
| dumping a preset's validations                                   | `wowsims-apl` §What fails silently                                        |
| conflicting on `db.bin`, or `go test ./sim/core/` will not build | `.github/skills/wowsims-db-pipeline/references/behind-master.md` §Merging |
| regenerating the store or the database before a test             | `wowsims-db-pipeline` `## Regenerating`                                   |
| a row that moves on its own, comparing runs, a preview           | `references/traps.md`                                                     |

## The gates

When the gates run and where their results go is `AGENTS.md` (Pull requests). Judging the diff
before a commit is `wowsims-review`.

**`make gates` runs them before a commit** (`tools/gates.sh`), Go and UI. Run nothing beside it: it takes the gates one
at a time, waits for the run of another checkout on the machine, and holds under 2 GB.

- It runs what the branch changes against `origin/master`: the Go test packages that depend on a changed package or
  read a changed file, the vitest files that import one, and nothing of a side the change cannot reach. A file its rules
  do not place runs everything, so a new kind of input gets its line in the `case` of `tools/gates.sh`.
- A pass is cached. `go test` reruns a package only when its code or a file it opened changed, and the UI gates run again
  only when a file they read changed.
- The suites run with `-short`. Every row is still compared with `.results`. The rerun of each row as three blocks, which
  proves that no state is left between iterations, covers the Average test and one Settings row in eleven
  (`comparesResults` in `sim/core/test_suite.go`). CI reruns every row. After a change to a `Reset`, an `OnReset` or
  anything else that lives through an iteration, run the class's suite once without `-short`.
- `make gates FULL=1` runs every gate with no cut and no sample. CI alone checks the SIML extension
  (`tools/vscode-apl`) and the tree-sitter grammar, and builds the site with its wasm.

Print CI's steps instead of quoting them from memory. The print gives the shard counts. The list after it says what
each Go step of CI catches.

```
grep -n 'name:\|run:\|shard:' .github/workflows/run_tests.yml
node -e "console.log(require('./package.json').scripts)"
grep -n -A3 '^test:\|^update-tests' makefile
```

- **`make sim/core/proto/api.pb.go binary_dist/dist.go`**: the compiled protos and the dist stub. Nothing under `sim/`
  builds without them.
- **`go test ./tools/database/... ./tools/gen_buffs_proto/... ./tools/tooltip/...`**, untagged, on one shard: the buff
  manifest, the proto emitter, the buff generator and the tooltip compiler. Tests that need `wowsims.db` or the DBC inputs
  skip there. Run them locally.
- **`go test --tags=with_db` over `./sim/...`**, `GOARCH=amd64`: every class suite against its `.results`, the shared
  and core tests, and `TestProtoVersioning`. That test shells out to `npx buf` and so needs `npm ci`.
- **`make skills-check`** in `build-ui`: every path, route and skill name the skills under `.github/skills/` mention.
  The format gate on markdown is `wowsims-conventions` `## Before committing`.

`make gates` adds `go vet`, the tests of `cmd/`, `tools/spelldata/`, `tools/db2tool/` and `tools/lsplaunch/`, and, when a change touches spell data and
`wowsims.db` is there, `make spelldata-check`. A generator change regenerates and
diffs (`wowsims-db-pipeline`). To run one test, for a throwaway print or a single suite, add `-v`. In package-list
mode `go test` drops a passing package's output, `SPELLDATA_REPORT` lines included:

```
go test --tags=with_db ./sim/<class>/... -run <Test> -count=1 -v
```

- **`with_db` decides what compiles.** Without the tag `sim/core/database_load.go` is left out and the item, enchant
  and consumable tables start empty. The class suites panic with "No DB data for enchant" (`FindAllEnchants` in
  `sim/core/test_generators.go`). That panic is the missing tag, not a data gap. Every test file that opens with
  `//go:build with_db` (`sim/common/forever/`, the feral suites' mechanics tests, `sim/common/registered_effects_test.go`)
  drops out too. So `go test ./sim/common/forever/` without the tag passes having compiled none of them.
- **Read the summary line, not the exit code.** A gate piped through `tail` or `grep` exits with the last command's
  status, so a red run looks green. Run it bare, or check for `FAIL` or vitest's "Test Files" line before committing.

## .results discipline

Each class suite records its numbers in `<Suite>.results` beside it, under `sim/<class>/` or `sim/<class>/<spec>/`, and
every run writes `<Suite>.results.tmp`, which git ignores. Its presence means nothing.

- **A file that cannot move proves nothing.** Before reading a pass as evidence, check the suite can see the change:
  `grep -rn <id> sim/<class> --include='*.results'`. Only the `*Coverage.results` files key cast counts by spell id.
  The other suites key by test name and `AllItems` by item id. So for most classes the grep finds nothing. The
  proof is a cast count or a value printed at runtime (§Proving a claim at runtime). Cast counts must be possible.
  Cases: `.github/skills/wowsims-review/references/defects.md` §What the row forbids.
- **`make update-tests` deletes every `.results` before copying each `.results.tmp` over it**. So a suite that did not
  run loses its file, and the next run fails every one of its tests as unexpected. Run the tests, `cmp` each
  `.results.tmp` against its `.results`, and copy only the ones that moved on purpose. A `.results.tmp` is as old as
  its suite's last run, and `make gates` runs only the suites a change reaches. Afterwards
  `git status --porcelain -- '*.results'` is empty unless a number was meant to move.
- **If a merge conflicts in a `.results` file, take either side and let the suite write it again.** Never resolve
  its hunks by hand. Take master's side with `git checkout --theirs`, run the suite, and copy each `.results.tmp` that
  moved. Then run the suite once without the branch's change. It writes master's file unchanged when the change is the
  only cause.
- **One isolated cause per move**, found by reverting one change at a time. Rows that move on their own are in
  `references/traps.md`.
- **`.results` carry no OOM metric**: `TestDPS` records DPS, TPS, DTPS, HPS and TMI (`proto/test.proto`). Compare an OOM
  change with a throwaway test on the merge base and on the branch.

## What a test asserts

- **Tests add no production code**: the rule is in `AGENTS.md`, and `wowsims-review` step 2 checks for it. The
  settled UI exceptions are in `.github/skills/wowsims-ui/references/conventions.md`.
- **Builders that the tests of several packages share live in `sim/core/test_utils.go`.** They are the exception to the
  rule above. A helper that one package needs stays in that package's `_test.go`.
    - `NewTestSim` gives a reset sim on seed 1.
    - `StepFor` steps it on by a duration and fails the test if the encounter ends first.
    - `StepTo` steps it to a time. If it returns false, the encounter ended first, so fail the test.
    - `EmptyItemSpecs` gives gear for a test to fill in.
- **`DynamicProcManager.Chance` stays exported for the shared tests, which read an exact proc chance through it.**
  `sim/core/procs.go:35`, PR #187.
- **Logic, not data.** Outside `sim/<class>/` a test asserts what an effect does (what it modifies, when it fires, what
  it uses, how it scales). So a game build that changes an amount leaves it green. Expected values come from the raw
  row, `spelldata.MustFind(id).EffectN(i)`, not from the generated accessor the production path reads or a literal. A
  test over the real tables checks only data-independent invariants, never counts or specific ids.
- **A test has to be able to catch a bug.** No test pins what the compiler already checks, the
  standard library, or a one-line getter or wrapper. No test pins a constant or literal the code also holds, or the
  calls a mock received. No two tests assert one behaviour. A slow integration test runs only the legs no cheaper test
  covers. UI tests have their form
  of it in `.github/skills/wowsims-ui/references/testing.md`.
- **Pin the precondition on a row copy** (`withRows`, `editRow`), never `t.Skip`. A needed amount that reads 0 fails
  the test. Names and messages quote no game-file numbers. One exception: a generator test whose example item the
  live game files do not hold yet skips that example by name (`skipWithoutItem` in `tools/database`). So it runs again
  once the live hotfix cache brings the item back.
- **Where a new test goes.**
    - A new class test outside the spec suites goes into `sim/<class>/<class>_test.go`, one test per fixed bug or class
      rule.
    - A change adds no ability-specific test file under `sim/<class>/` or a spec folder. It proves an ability timing
      change with an uncommitted run stated in the pull request.
    - A new test of cast requirement, form, equipment, buff or proc mechanics goes in the generic core or
      `sim/common/shared` tests.
    - Item, enchant and generic aura behaviour goes in `sim/common/shared/spell_data_aura_test.go`. Class items go
      together in `sim/common/forever/class_items_test.go`. Buffs and debuffs go in
      `sim/core/buffs/meta_constructors_test.go` (shapes) and `sim/core/buffs/meta_test.go` (values).
    - A versus effect is proven against a target with and without its `MobType` or `CreatureFamily`. The test reads the
      factor off `spelldata.MustFind(id).VersusBonus()`
      (`TestProcSpellsDealTheirVersusFactor` in `sim/common/forever/items_weapons_test.go`).
    - The combat log tag's form is tested in `sim/core/attack_table_helpers_test.go`. The stats sheet's per-source
      shares are tested in `sim/core/character_sheet_test.go`.
    - A target of a family and no mob type counts as the family's mob type only when `NewTarget` builds it from a
      `proto.Target`. So a test that sets `CreatureFamily` on a built unit sets its `MobType` too.
    - UI component tests are `wowsims-ui`.
- **A test that steps the sim to a time calls `core.StepTo`.** No regen task keeps the clock moving. With an
  empty rotation the queue runs dry and `sim.Step()` returns finished without advancing. A `for sim.CurrentTime < end`
  loop then spins forever or stops far past `end`. `core.StepTo` queues a no-op wake at `end` and stops
  there. Step an execute phase the same way: to the crossing time, not
  until `IsExecutePhase35()` turns true (`stepToExecute35` in `sim/warlock/warlock_test.go`).
- **A snapshot test writes its list when missing** and rewrites it under an `UPDATE_*` variable. Its path joins the
  snapshot block in `.gitignore`. The suites' `.results` stay tracked.

## Proving a claim at runtime

Print a value, a count, an order or a consumption before you claim it. That covers which handler sees which cast and
when a charge goes. Reading the call order is not enough. The orders themselves are
`wowsims-core-mechanics` `## Cast order`. Write a throwaway `_test.go` in the package under test. Build the sim with
the helpers in `sim/core/test_utils.go` or the shared harness. Log the value with `t.Logf`. Run it as §The gates shows.
Delete the file before committing. Name the printed value in the claim ("`maxEnergy=110` at rank 2").

- **A weapon's `AllItems` row wears it** (`equipTestItem` in `sim/core/test_generators.go`). So a proc rate or a
  weapon effect moves that row in every suite whose filter admits the weapon. A rate change comes with those
  `.results`. Prove the rate itself in `sim/common/shared` by building the listener and reading the chance or
  counting casts (`TestWeaponProcRateComesFromTheItemEffect` in `sim/common/shared/spell_data_weapon_rate_test.go`).

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill. A memory file is a pointer to
this skill, not a second copy.
