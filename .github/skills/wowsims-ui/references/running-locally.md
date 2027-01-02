# Running the sim locally

**Source of truth:** `vite.config.mts`, `vite.build-workers.mts`, `tools/vite/spec_pages.mts`, `tools/vite/siml.mts`,
`tools/vite/build_info.mts`, the `devserver` / `rundevserver` / `devmode` / `host` targets in the makefile,
`ui/worker/local_worker.ts`, and for Storybook `.storybook/main.ts` and the `storybook:*` scripts in `package.json`. Read
a target before copying a command from here:

```
/usr/bin/grep -n "^devserver:\|^rundevserver:\|^devmode:\|^host:" -A8 makefile
```

## The normal path

`npm start` is `cross-env WATCH=1 make devmode`. It builds the Go dev server, runs `vite serve --host` and the worker
build beside it, and reloads the Go binary through `air`. Use it unless you need one of the setups below.

It holds about 1.4 GB, and up to 3.4 GB after edits to files that most others import. Most of that is the type checker,
which shows its errors over the page. `TYPECHECK=0 npm start` starts none and holds about 0.75 GB. Use it when several dev
servers run at once. `make gates` finds the same errors. The first start in a checkout holds 0.5 GB more, while vite
bundles the dependencies.

Each checkout that runs a dev server at the same time needs its own port for the Go host: `SIM_PORT=3334 npm start`. The
default is 3333. A second host on a taken port cannot listen, and its page then sims on the first one's Go code with no
error on the page (`ui/worker/local_worker.ts`).

## `.siml` imports need Go

`tools/vite/siml.mts` reads every `.siml` import (the presets under `ui/specs`) with the Go reader. The first one
starts `wowsimcli siml serve -names sim/siml/names.json`, one per vite or vitest process. The server answers each file
over stdin and stdout until the process ends. The plugin runs the binary `$WOWSIMCLI` names, else `bin/wowsimcli` when
that file exists, else `go run ./cmd/wowsimcli` from the repository root. So the dev server, `vitest`, Storybook and
`vite build` all need Go on the PATH. `make` builds `bin/wowsimcli` with `--tags=with_db`, so every siml command runs
on it too. It rebuilds it when `sim/siml/names.json`, the database or a Go file under `sim`, `cmd/wowsimcli` or
`tools/spelldata` changes. It skips it when `$WOWSIMCLI` is set (`make bin/wowsimcli` on its own). The plugin does not
check its age, so after a Go change outside `make`, rebuild it or delete it. The binary stays out of `dist`, which the
pull request preview uploads whole to Cloudflare Pages, and Pages refuses a file over 25 MiB. `go run` costs about
0.3 s once the build cache holds the package, and a few seconds before. CI builds the binary once and exports
`WOWSIMCLI`:

```
go build -o /tmp/wowsimcli ./cmd/wowsimcli && export WOWSIMCLI=/tmp/wowsimcli
```

The plugin needs no `with_db` tag: the server reads the name table from `sim/siml/names.json`, again when it changes. A
change to the Go reader itself takes effect on the next vite start, once the binary it runs is rebuilt. To apply it
sooner, stop the running `wowsimcli siml serve` child. The next `.siml` read starts one from the rebuilt binary. Until
then a preset written in a form the old reader lacks fails to import, and its spec page does not load.

New locale keys reach a running dev server only when vite restarts. `vite-plugin-i18next-loader` bundles
`assets/locales` once, so a key added since shows as its own name on the page. Touching `vite.config.mts` restarts
vite in place. `vitest` and the site build read the files each run.

## Two things a plain vite dev server cannot do

**Run sims on its own.** Under `vite serve`, `/forever/sim_worker.js` is mapped to `ui/worker/local_worker.ts`, which
sends every sim request to a Go host at `http://localhost:3333`, or the port in `SIM_PORT`. Without one, sims fail.

**Render spec pages without the worker bundles.** `ui/sim/workers/worker_pool.ts` loads the worker from
`/forever/sim_worker.js`, which the dev server serves out of `dist/forever/`. With no bundle there, `waitForInit()`
never resolves, `loadSettings` never runs and the page looks structurally fine but has no settings, with no console
error. Build the workers first:

```
node vite.build-workers.mts     # dist/forever/{local,net,sim}_worker.js and highs.wasm
```

A fresh worktree also needs the generated files (`verification.md`, last section).

`tools/vite/spec_pages.mts` serves every spec URL from `ui/index_template.html`, and redirects the bare
`/forever/<class>/<spec>` to the trailing-slash form as the production host does. Only an unknown spec URL falls through
to the landing page, so getting the landing page means there is no `ui/specs/<class>/<spec>/spec.ts(x)` for that URL.

## The release a page shows

`tools/vite/build_info.mts` reads the release when vite loads its config. The release holds:

- the commit (`BUILD_COMMIT`, else `git rev-parse HEAD`, else `GITHUB_SHA`)
- the UTC build date
- the game build stamped on each part of `assets/db_inputs/spell_store_inputs.json`
- each spec page's last presets and engine changes, over the paths listed above `specReleases`

A shallow clone has no changes to read, so the build workflows check out the full history.

`vite.config.mts` defines the lot as `import.meta.env.VITE_BUILD_INFO`. The landing page shows the game build, the build
date and the commit beside its title. A spec page shows the game build and the date under the sidebar's stats. Its info
button opens the sim build with the commit and the spec's presets and engine changes. The makefile's bundle target
depends on the checkout's `HEAD` and `index`, so a commit or checkout rebuilds it. vitest and Storybook define no
`VITE_BUILD_INFO`. The stories and tests fill `BUILD_INFO` from `ui/testing/build_info.ts`.

## Error reports

`ui/tracking/sentry_init.ts` starts Sentry in a site CI built, which sets `VITE_SENTRY_ENVIRONMENT`. A local site build
and `go run` send nothing. To send reports from them, set `VITE_SENTRY_DSN` for the page and `SENTRY_DSN` for the Go
server. A copy of the built site on another host than ours sends nothing either, and a page load sends at most 100 log
lines. A `make release` binary reports as the newest tag. The page inside a released binary asks the server's
`/version` for its DSN first, so `DO_NOT_TRACK=1` turns both off.

The report of a crashed sim has the setup attached. A page attaches `setup.json`, the setup on the page when the report
was made. **Import > JSON** loads it. A binary attaches `request.json`, the request that crashed. For a Batch run it is
the base request, without the candidates. Both files hold `Name 1`, `Name 2` and so on for the names in the encounter
and for the boss abilities the rotation names. If the file is a `RaidSimRequest`, `wowsimcli sim --infile` runs it.

## Metrics

Sentry charts these under **Explore > Metrics**:

| Metric                | Attributes                    | What it is                                                                  |
| --------------------- | ----------------------------- | --------------------------------------------------------------------------- |
| `database.download`   | `file`, `cached`              | how long a file under `assets/database/` took; `cached`: the browser had it |
| `database.ready`      |                               | page load start to a database the sim can use                               |
| `sim.duration`        | `kind`, `outcome`             | a finished run of the page: Simulate, Batch, stat weights or stat sweep     |
| `sim.speed`           |                               | iterations per second of a Simulate run                                     |
| `sim.crash`           |                               | a sim worker that crashed                                                   |
| `sim.rerun`           | `request`                     | a request a second worker answered after a crash                            |
| `server.sim.duration` | `endpoint`, `spec`, `outcome` | a finished run of the downloaded sim's server, for its page or for a script |
| `server.sim.speed`    | `endpoint`, `spec`            | iterations per second of a complete `/raidSim` or `/raidSimAsync`           |

The page's metrics, and its spans and logs, carry `page` (`warrior/dps`) and `runtime` (`web` or `native`).
One page load in twenty and one server metric in twenty is sent, so a count shows a twentieth of the runs. `sim.crash`
and `sim.rerun` are always sent. `ui/tracking/metrics.ts` and `sim/errorreport/run.go` send them.

## Running real sims

The Go host serves `dist/forever` from disk and answers the worker's sim requests natively, so stats, Simulate,
reference swap and timeline tooltips all work. The short form:

```
make dist/forever/.dirstamp       # wasm, workers, the vite bundle, protos, the SIML name table and the asset copy
make devserver                    # go build -o wowsimforever ./sim/web
tail -f /dev/null | ./wowsimforever --usefs=true --launch=false --host=":<port>"
```

Then open `http://localhost:<port>/forever/<class>/<spec>/`. `make rundevserver` runs the server on `:3333` for you.
Start the server with stdin held open (`tail -f /dev/null |`, run in the background). With stdin closed it answers once
and then waits on its command prompt. Pick a free port, since other sessions may run their own server, and stop yours by
its PID. `pkill -f` or `pkill -x wowsimforever` would also kill other sessions' servers and their stdin holders.

The Go host serves the production bundle. So a spec's `devOnly` gear sets are hidden and a fresh profile sims with no
gear, as on the live site. A hunter reads 1.73 DPS and 0 EP, and other specs read plausible but gearless numbers. The
vite dev server and pull request previews keep the gear. For real numbers on the Go host, load a build as §Screenshots
says.

Without `dist/forever/assets` the page half-renders with JSON parse errors from the database fetch. That is a missing
asset copy, not a broken database. `make` does the copy and a plain `vite build` does not. Do not `rm -rf dist`:
`vite build` restores only the bundles, and the database and assets come from other tooling. If you need an isolated
build, for example the parent commit's for a comparison, copy `dist` to a scratch directory. Serve that on its own
port.

## Screenshots

A change to rendering, layout or interaction gets screenshots of the real sim, because no gate shows the page. Drive it
with headless `playwright-core`. It is not a dependency of this repo, so use a local install whose browser build is in
`~/.cache/ms-playwright` (a `chromium_headless_shell-*` matching that install's version). What works:

- Route `**/*wowhead.com/**` through one `page.route` handler that aborts every request except those to
  `nether.wowhead.com`, so a Wowhead link or redirect cannot take the page away. Names, icons and hover tooltips come
  from `assets/database/tooltips.json`, and from `tooltips_extra.json` for an id the first lacks
  (`ui/sim/proto/tooltips.ts`). Only a spell or item neither file holds takes its name and icon from that Wowhead API,
  and its row stays blank when the API is blocked.
- Load with `waitUntil: 'load'` and then wait about 8 seconds. The page never reaches `networkidle`.
- A fresh profile opens the onboarding tour, whose shield takes every click. Set the localStorage key
  `__forever_onboarding` to `skipped` in `page.addInitScript` before the page loads.
- Icon pickers open on hover, and their trigger is a Wowhead link, so a click navigates away. Hover, never click.
- If the change touches a tooltip's or a list's layout, check it in Firefox too. Firefox gives a `repeat(auto-fit, …)`
  grid with only a `max-height` one row, so its items run out of the box to the right.
- Screenshot the element (`locator.screenshot()`) rather than the page, and find it by its `data-testid`
  (`ui/STYLING.md` §5).
- Headless Chromium may draw overlay scrollbars, so a layout that depends on scrollbar width can differ from a desktop
  browser.
- For the phone layout (`ui/STYLING.md` §8), use a context with `isMobile: true` and `hasTouch: true` at a phone
  viewport such as 390×844. The sim root is the scroller, so scroll `[data-testid=sim-ui]` rather than taking a
  full-page shot. Compare `innerWidth` with the viewport width. A larger `innerWidth` means something widened the page.
- To swipe, send `Input.dispatchTouchEvent` over a CDP session (`touchStart`, a dozen `touchMove`s 16 ms apart,
  `touchEnd`). It scrolls natively. `Input.synthesizeScrollGesture` scrolls nothing in this headless Chromium. Drive the
  whole run by touch, `locator.tap()` included. A mouse `click()` leaves a virtual cursor. The browser moves hover back
  to it after every layout change, which sends `mouseout`s a phone never would.
- To load a realistic build, edit the page's `…__currentSettings__` localStorage key, or paste an
  `IndividualSimSettings` JSON into Import → JSON, and reload. `wowsimcli siml parse -json` prints a spec's
  `defaults.siml` as that message, with its gear even when the gear set is `devOnly`. The message holds no display
  settings, so a page seeded from it shows only TPS and APM in the sidebar.
- A spec's preset builds are chips under `[data-testid=saved-data-presets]`. Every tab renders its own copy and only
  the open tab's is visible, so pick with `filter({ visible: true })`.
- Healer specs are gear planning only and run no sim. To show a healing metric, use Shadow Priest with Discipline
  talents. The mage registers only its highest ranks. To show rank grouping, use Shadow Priest Smite.

Compare against a build of the parent commit on a second port rather than a remembered element count.

There is no perf harness in this tree. For APL-edit timings, drive the page the same way and record the protocol in the
PR.

## Storybook

```
npm run storybook:dev      # http://localhost:6006
npm run storybook:build    # storybook-static/ (gitignored)
```

Both need the generated TS files like every other build (the story fixtures import `@generated/proto/*`).
They do not need the Go host, the worker bundles or `dist/`, since stories render against stub hosts.

`.storybook/main.ts` collects `ui/**/*.mdx` and `ui/**/*.stories.tsx` and points the vite builder at
`.storybook/vite.config.ts`. The builder would load `vite.config.mts` by default, which carries the site build's
plugins. The Storybook config takes only `UI_ALIASES` from it, plus React, Tailwind, the i18next loader and the SIML
plugin (`simlPlugin`, which `vitest.config.mts` registers too). `staticDirs` serves `assets/` under `/forever/assets`,
where fonts and spec backgrounds are root-absolute. `.storybook/preview.tsx` imports `.storybook/storybook.css` (the
Storybook stylesheet entry, see `ui/STYLING.md`), the i18n config and `ui/shared/page_boot.ts`. It stubs `gtag` and
adds the spec toolbar and the `withSimUi` frame. `.storybook/preview-head.html` loads the site footer's stylesheet.
