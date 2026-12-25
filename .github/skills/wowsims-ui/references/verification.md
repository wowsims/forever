# Verification: what to run, and what each gate catches

**Source of truth:** the `scripts` block in `package.json` and `.github/workflows/run_tests.yml`. Print the current
commands instead of quoting them from memory:

```
node -e "console.log(require('./package.json').scripts)"
RTK_DISABLED=1 /usr/bin/grep -n "name:\|run:" .github/workflows/run_tests.yml
```

## Before you call a UI change done

Run `make gates` from the repo root after `npm ci` and before every commit. It runs the ones below that the change can
reach, vitest on the test files that import a changed file, and the Go gates when they apply (`wowsims-testing`
`## The gates`). The owner relies on the local gates, so a PR check is not a substitute. On their own they are:

```
npm run type-check       # tsc --noEmit over the whole repo, tools/ and .storybook/ included
npm run lint:js          # oxlint --max-warnings 0 on ui/ and .storybook/
npm run lint:css         # stylelint over ui/**/*.css
npm run fmt              # oxfmt . --check, the whole repo including markdown
npm run test:unit        # vitest under happy-dom, ui/**/*.test.ts(x), every story included
npm run test:locales     # ajv, assets/locales/** against schemas/**
npm run storybook:build  # storybook build into storybook-static/
```

`lint:js` runs with `--max-warnings 0`, so a warning fails it like an error. On a clean run oxlint prints nothing. An
empty output with exit 0 is a pass.

| Gate              | Catches                                                                                                             | Does not catch                                                            |
| ----------------- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `type-check`      | broken specifiers, alias mismatches, spec-config shape drift                                                        | a legal import that breaks the layer direction                            |
| `lint:js`         | layer violations, browser globals in `ui/sim` and feature models, hook-rule breaks, import order                    | any rule not listed in `.oxlintrc.json` (`categories.correctness` is off) |
| `test:unit`       | component and helper behaviour, the store hooks' gating, a story that fails to mount, and the tree-wide gates below | code without a test beside it, and warnings (see below)                   |
| `test:locales`    | a locale key with no property in its `additionalProperties: false` schema                                           | a key the schema allows that no locale file defines                       |
| `fmt`             | formatting across the repo; `.oxfmtrc.json` `ignorePatterns` and `.gitignore` are the exceptions                    | anything those two hide                                                   |
| `storybook:build` | a broken `.storybook/` config, an MDX page that does not compile, a story module the browser bundle cannot resolve  | a story that builds and renders wrong: open it in `npm run storybook:dev` |

Zero `no-restricted-imports` errors is the bar: `lint:js` is the only thing enforcing the layer rules.

## Reading the result

**Never pipe the gate.** `npm run test:unit | tail` exits with `tail`'s status. So a red suite looks green to the shell
and to any chain that greps the summary. Run the gate bare, or check the "Test Files" line for `failed` before you
commit.

**A single failure under load may be a flake.** The full suite has occasionally failed one interaction test under load
that passes alone, such as `ui/features/bulk/components/BulkSettings/BulkSettings.test.tsx` or
`ui/features/gear/components/FiltersMenu/FiltersMenu.test.tsx`. Rerun that file alone, then the whole suite once. Call
the change red only if it fails again.

**A tooltip that never opens in a test may be the debounce.** react-tooltip opens on the leading edge of a 50 ms
debounce. Every `focusin` and `mouseover` on the page feeds that debounce. So a test that focuses or hovers two anchors
in the same tick drops the second and finds no `role="tooltip"`. Wait past the window between the two. Real key presses
are always further apart.

## The tree-wide gates

The `ui/*.test.ts` files at the root of `ui/` are not component tests. They scan the tree from disk under
`// @vitest-environment node`. They are the only enforcement of what they check. `ui/STYLING.md` §7 describes the class
gates (`ui/canonical_classes.test.ts`, `ui/no_class_hooks.test.ts`) and the raw-control gate
(`ui/no_raw_controls.test.ts`). `ui/no_testid_wrappers.test.ts` rejects a `div`, `span` or `section` whose only
attributes are `data-testid` and `key`. To clear a hit, find the element in a test by role, label or text. Or move the
test id onto the element that carries the identity. List them with `ls ui/*.test.ts`.

`ui/testing/storybook/stories.test.tsx` mounts every `*.stories.tsx` under happy-dom with `.storybook/preview.tsx`
applied. A story opts out with `parameters: { smoke: false, smokeReason: '…' }`, and an opt-out without a reason fails.
List the opt-outs with `/usr/bin/grep -rn "smoke: false" ui --include=*.stories.tsx`.

## The two test pools

`vitest.config.mts` runs the test files as two projects. `vm` runs them in the `vmThreads` pool, which imports
happy-dom once per worker. `tailwind-node` runs the two class gates in the `forks` pool, which imports it once per
file. A file in either gets its own window, globals and modules. `npx vitest list --filesOnly --project tailwind-node`
prints the files of one project.

In the `vm` project a file's global scope is happy-dom's window. In the forks pool it is Node's, with happy-dom's
properties copied onto it. Three failures come from that difference:

- **`X is not defined` for a Node global.** The window has only what happy-dom implements. `vitest.setup.ts` adds
  `CompressionStream` and `DecompressionStream` from `node:stream/web`. Add another missing global there.
- **A stub that happy-dom calls.** `vi.stubGlobal` on a window method replaces the method happy-dom itself calls. A
  click on an `<a href>` reaches a stubbed `open` as `(href, '_self', '')`. Leave happy-dom's own calls out of what
  the test asserts, as `SpellTooltipHost.test.tsx` does.
- **`"registerHooks" is not available when running in Vitest`.** The file imports a package that calls
  `module.registerHooks`, as `@tailwindcss/node` does. Add the file to `TAILWIND_NODE_TESTS` in `vitest.config.mts`.

The `vm` workers share one process. Each keeps the world of every file it ran until it reaches `vmMemoryLimit`, and
Vitest then starts a new worker. `vitest.config.mts` sets the limit and, as `maxWorkers`, their count: two outside CI,
which hold under 2 GB together. Six at Vitest's default limit held 8 GB, and beside another checkout's run they took
single tests past the 5 s timeout. `--maxWorkers` on the command line overrides the count.

## What CI runs

`.github/workflows/run_tests.yml` has three jobs, `build-ui`, `test-ui` and `test`:

- **`build-ui`**: `make skills-check`, `npm ci` and `test:locales`, then `fmt`, `lint:js`, `lint:css` and
  `make ui/generated/proto/api.ts go-to-ts`. Next comes a `go build` of `wowsimcli` exported as `WOWSIMCLI` for the SIML
  imports (`running-locally.md`). Then come `type-check`, the SIML extension's `npm run check` and `npm test` in
  `tools/vscode-apl`, and `storybook:build`. It then runs `make dist/forever/.dirstamp`, with `BUILD_COMMIT` set to the
  pull request's head. The page's release names that commit rather than the merge commit. Called with `site-artifact`,
  the job uploads `dist/forever` as the `site` artifact that `deploy.yml` deploys and `release.yml` embeds. `icons` and
  `wasm-opt` add the decoded icons and a `lib.wasm` optimized by `wasm-opt`. A pull request from this repository then
  gets its build deployed as a Cloudflare Pages preview at a hashed `*.wowsims-forever.pages.dev` address. One comment
  on the pull request links it. Fork pull requests skip it. `preview_cleanup.yml` deletes the deployments when the pull
  request closes.
- **`test-ui`**: `test:unit`, sharded, each shard after `make ui/generated/proto/api.ts go-to-ts` and the same
  `wowsimcli` build for the SIML imports.
- **`test`**: the Go side, sharded. Its steps are `wowsims-testing` `## The gates`.

The cheap UI gates run first, so a formatting slip reports in about a minute. `deploy.yml` and `release.yml` reuse the
workflow through `workflow_call` with `needs: tests`, so every gate also blocks a deploy and a release.

`make dist/forever/.dirstamp` runs `tsc --noEmit`, `node vite.build-workers.mts` and `npx vite build` through
`dist/forever/bundle/.dirstamp`, and also builds `dist/forever/lib.wasm.gz`, `ui/generated/proto/api.ts` and the asset
copies. Build the site through make rather than by calling `vite build` alone.

## Warnings are invisible unless you ask for them

vitest intercepts console output, so React and Base UI warnings do not reach stdout. So `npm run test:unit` can be green
while the suite emits hundreds of them. Count them:

```
RTK_DISABLED=1 npx vitest run --disableConsoleIntercept 2>&1 | /usr/bin/grep -c "not wrapped in act"
```

Keep three counts at zero:

- `not wrapped in act` is a state update outside an act window. It is usually a promise resolving after the test body
  or a bare store notify between acts.
- `overlapping act` is what a careless fix for the first produces.
- `Base UI:` covers warnings such as the `nativeButton` contract.

Prefix `RTK_DISABLED=1` on anything whose output you count: `rtk` compresses dev commands too, and a one-line summary
greps as zero. If a flag might be silently dropped, pass a bogus variant first (`--disableConsoleInterceptXYZ` fails
with `Unknown option`). So a clean run proves the real flag was accepted.

Do not attribute a warning from its position in the output. Workers share stdout, so a warning from one file often
lands next to a stack frame from another, and `--no-file-parallelism` does not fix it. Bisect instead: a directory,
then a file, then `-t 'test name'`, reading the count each time.

```
for f in ui/features/settings/model/*.test.ts*; do
  printf '%-48s ' "$f"
  RTK_DISABLED=1 npx vitest run "$f" --disableConsoleIntercept 2>&1 | /usr/bin/grep -c 'not wrapped in act'
done
```

## Locales

`npm run test:locales` runs `test-locales.mjs`, which compiles each `schemas/<name>.schema.json` and validates every
`assets/locales/**/<name>.json` against it. Only `assets/locales/en/` ships. A locale file with no schema of the same
name is never validated. A schema with no locale file validates nothing. Compare `ls schemas` with
`ls assets/locales/en`.

Every schema sets `additionalProperties: false`, so a new locale key needs a matching property in
`schemas/<name>.schema.json`, or CI fails in its first step.

## What no gate covers

Rendering, layout and interaction. A change that only moves DOM or CSS can pass every command above, and a story that
mounts proves only that it mounts. For such a change, build the page, serve it against the Go host and take screenshots
(`running-locally.md`). Compare against a build of the parent commit rather than a remembered element count. Say in
the PR what you ran or clicked, with the screenshots.

For a kit or stylesheet change, also diff the production CSS against the parent commit's, as `ui/STYLING.md` §7
describes. A new selector with no source change behind it is a class leaking in from a story, fixture or docs page.

happy-dom applies the `inert` attribute to focus only. A click inside an inert subtree still reaches its handlers in a
unit test. So such a test asserts `inert` and the refused focus. A real browser checks that clicks are blocked.
`AplEntryView` (`ui/features/apl/components/AplEntryView/`) is the case that hit it.

The wasm worker. The pool's unit tests stub `Worker`, and a stub that answers with `outputData` on the request channel
answers the way the HTTP worker does. The wasm worker's `raidSimAsync`, `statWeightsAsync` and `statSweepAsync` answer
`undefined` there and send their result as progress. A panic no handler recovers exits its Go runtime in the middle of
a call. If a change touches how `ui/worker/` or `ui/sim/workers/` reads an answer, give the stub the wasm worker's
shape in a test. Run the change on a `lib.wasm` built from the tree: a raid sim and stat weights on a spec page. State
in the PR what came back.

## A fresh checkout needs generated files first

`type-check` and every build need files that Go tooling generates and a fresh checkout lacks:

- `ui/generated/proto/*` (`make ui/generated/proto/api.ts`)
- the untracked `*_auto_gen.ts` files among the ones `make go-to-ts` writes
  (`go run ./tools/database/gen_db -gen=go-to-ts`)

Copying them from a built checkout also works. Every build, `vitest` run and Storybook build also needs Go itself, for
the `.siml` imports (`running-locally.md`). The makefile's `AUTO_GEN_FILES_TS` must list exactly what that generator
writes. A stale entry makes every dependent `make` rerun `gen_db`. Compare the generator's outputs with the makefile
and with what git tracks:

```
/usr/bin/grep -n '^AUTO_GEN_FILES_TS ' makefile
/usr/bin/grep -rn 'auto_gen.ts"' tools/database/*.go
/usr/bin/git ls-files 'ui/**/*_auto_gen.ts'
```

The tracked ones that `go-to-ts` does not write come from the full database generation. It needs the game files
database that CI does not have. So they are committed. Never hand-edit any of them, and never run two `gen_db`
processes at once.

`bin/wowsimcli` goes stale without a word. The SIML plugin runs it whenever the file exists and never checks its age.
So after a change to Go or `sim/siml/names.json`, vitest fails on `.siml` imports with wrong-type and unknown-field
errors. These errors point at no real fault. Run `make bin/wowsimcli` before vitest (`running-locally.md`).

vitest's module cache (`node_modules/.vitest-cache`) keeps a `.siml` import as the `wowsimcli` that first read it wrote
it. When a merge changes what the CLI writes for a file that did not change, a fresh `wowsimcli` alone still fails. A
new `Stat` that lengthens every stats list is one such change. The failure shows in
`ui/app/apply_build_files.test.ts` with a list one entry short. Delete `node_modules/.vitest-cache` and rerun.
