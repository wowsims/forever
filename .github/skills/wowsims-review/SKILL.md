---
name: wowsims-review
description: 'Use when reviewing any WoWSims Forever change, in sim/, ui/, tools/ or docs: your own branch before a commit or a pull request, or someone else''s pull request. Use it whenever a diff, branch or PR is to be checked or audited, even when the request does not say "review". A fixed pass: test-only production code, stale comments, tests that pin data, unworn item reads and orphans on every change; for spell, talent, aura, dot and proc code, every number and hand-built config against its game files row and tooltip. Each finding is verified and comes with a drop-in fix. Also covers the SIML name table and rotations such a change moves, and a change to the SIML grammar. How text is written is `wowsims-conventions`.'
argument-hint: 'Name the branch, the pull request number or the files to review.'
---

# Reviewing a change

The pass is the same on your own branch before a commit and on someone else's pull request. The author of a
change reads it the way they meant it. So hand a self-review to a fresh agent with the diff and this skill. Then
the author verifies each finding that comes back the way step 7 says, and fixes it.

Every change gets steps 1, 2, 5, 7 and 8. Some changes get more checks:

- Spell, talent, aura, dot and proc code under `sim/` also gets steps 3 and 4, with the overrides and class ladders
  it reads.
- A change that moves the SIML name table, a rotation or gear set under `ui/specs`, or the SIML language gets
  step 6.
- A UI change also runs the gates in `.github/skills/wowsims-ui/references/verification.md`.

Generator internals are `wowsims-db-pipeline`'s subject.

`references/defects.md` is the catalog for the spell steps. It lists each defect class, with a case a review of a
port found and the fix that reads the row. `references/rulings.md` holds the review's own rulings on orphans and
kept helpers.

## 1. Inventory

```
git diff origin/master...HEAD --stat                 # what the change touches
git diff origin/master...HEAD -- <path>              # read every hunk, not the stat
gh pr diff <number> -R wowsims/forever               # someone else's PR; -R, since gh may default to an upstream remote
```

List every spell id, ladder and talent the diff registers or changes. List every number literal it adds, and every
export, prop or parameter it adds. Read the PR body and the commit messages as claims to check, not as a summary.
One example: "the generator refuses the placeholders once the game files state them" was written above five Go
constants that no generator reads.

## 2. Every change

- **Production code that only a test or story uses** (the rule is in `AGENTS.md`). For each new export, prop,
  parameter, branch or `index.ts` re-export, find a caller outside tests and stories. If there is none, change the
  test instead (a fixture in `ui/testing/` or the test file, a stub at the module boundary). A builder in
  `sim/core/test_utils.go` that the tests of several packages share is a settled exception (`wowsims-testing` §What a
  test asserts).
- **A comment that claims what the code no longer does.** Check each comment that names a read, a row, a file or a
  dependency against the code after the diff. A comment the change made untrue is a finding.
- **An item the request does not carry.** Check that a read of an item the player may not wear has the request
  carry it (`wowsims-consumables-items` `## The request database`). Check that it fails loudly when the item is
  missing, as `driveDarkspear` in `sim/core/buffs/drivers.go` panics.
- **Orphans the change made.** A function with no caller, a mask naming a spell nothing registers or an empty
  body the change left behind is an orphan. Remove it in the same change.
- **A live talent never becomes a silent no-op.** An unported talent or ability keeps its stub. The stub is the
  implementation commented out in place under `panic("To be implemented")`, with a `// TODO:` naming what is missing. A
  deletion or a silent return is a finding. If `tools/database/wowsims.db` shows no data for some content, Forever does
  not have it. Remove that content and do not stub it. An aura registered with no effect, or a cooldown that does
  nothing, is a finding. One exception is a set bonus that `shared.InertSetBonus` registers. Its spell does not parse,
  and its effect is one the sim does not model, such as a heal on Cleanse.
- **A measurement written inline.** Read each comment, override `Reason` or `Source`, and ruling the change adds. One
  that carries log counts, rates, report codes or "checked in game" is a finding. The numbers move to a `docs/evidence/`
  file and the text cites its `EV-` id (`wowsims-conventions` `## Comments`). A cross-file rule written into a skill's
  `references/rulings.md` instead of its own `docs/rulings/` file is a finding too. `make skills-check` checks the
  ids and files, not where a rule was written.
- **One copy of each rule.** Three channels differing only in their tick effect share one builder. A value
  built each iteration that never changes is built at registration.
- **Text.** Read every comment, doc line, test message, commit message and PR text the change adds or rewrites
  against `wowsims-conventions`, its plain-prose pass included.
- **A comment that says more than it may.** Hold each comment the change adds or rewrites to `wowsims-comments`. A
  sentence the code below or a cited `EV-` or `R-` file already states is a finding, and so is one over its size.

## 3. Each spell against its row

```
go run ./tools/spelldata <id>                     # header, effects, the ladder call that reaches it
go run ./tools/spelldata -config 'spelldata.SpellConfig(&<class>.Unit, <rank>, ...)' -package <class>   # what the resolver builds
sqlite3 tools/database/wowsims.db "select Description_lang, AuraDescription_lang from Spell where ID=<id>"   # the tooltip
sqlite3 tools/database/wowsims.db "select Attributes from SpellMisc where SpellID=<id>"   # every attribute word
SPELLDATA_REPORT=1 go test --tags=with_db ./sim/<class>/ -run <Test> -count=1 -v   # the effects the parse skipped; -v, or a passing run prints nothing
```

`go run ./tools/spelldata` prints only the attributes `sim/core/spelldata/attributes.go` reads. The
`SpellMisc` query shows the rest, such as "not usable in combat" (word 0, `0x10000000`). The Wowhead Forever
tooltip shows the values scaled to level, which the `$s1`-style tooltip text does not. Before judging a number the
game files do not decide, read the subject skill's `references/` folder (`rulings.md`, or the traps file where there
is none). `wowsims-spells` names the subject skills.

Then make three comparisons for each spell:

1. **Every literal against the game files.** A number the game files state is a finding. The fix reads the
   accessor. If the game files do not state a number, use an override in
   `tools/database/overrides/spell_overrides.go` where one of its kinds fits. An attack power coefficient is
   `APCoefDirect` or `APCoefPeriodic`. An override makes the generator refuse the value once the game files catch
   up. Where no kind fits, use a literal with its reason and a `// TODO:` on the line.
2. **Every hand-built piece against the resolver.** Compare a hand-written `core.SpellConfig`, aura, dot, `OnTick`
   or proc trigger with what the resolver builds from the row. The resolver is whichever of `SpellConfig`,
   `AuraConfig`, `DotConfig`, `ParseEffects` or `ProcTrigger` builds that piece. Where they agree, the hand code
   goes. Where they differ, the tooltip decides which is right, and the decision is written at the call site.
3. **Every effect index against the tooltip.** The tooltip's `$s2` and `$m2` name effect 2. Code that reads
   another effect because its number happens to match is a finding even when nothing moves today.

## 4. Rules the rows cannot show

The first eight have a section in `references/defects.md`.

- **Core's order.** Check whether an `OnCastComplete` handler sees the cast that procced it, proven at runtime.
  The mechanic is in `wowsims-core-mechanics` `## Cast order`.
- **What a cast uses, and when.** Check combo points, energy and the miss refund one by one. Check that a
  one-charge buff goes with the cast it modifies. See `wowsims-core-mechanics` `## What a cast uses`.
- **What scales.** Check a tick against stacks and combo points, `PointsPerResource` and a flat weapon bonus.
  See `wowsims-core-mechanics` `## What scales`.
- **How many targets.** Check that an area effect hits every enemy. Check that an "up to" count is the total.
  See `wowsims-core-mechanics` `## How many targets`.
- **What the row forbids.** Check that `ExtraCastCondition` restates no form, stance, weapon, shield or combat
  requirement. See `wowsims-core-mechanics` `## What the row forbids`.
- **Hooks.** Check that each hook is attached once, at registration, on every path that needs it.
  See `wowsims-core-mechanics` `## Hooks`.
- **Whose state.** Check that a multi-target effect reads each hit target. Check that a tag counts only this
  caster's auras. Check that a missing map key is not 0. See `wowsims-core-mechanics` `## Whose state`.
- **What the gear tab states.** A hand-written item, enchant or set proc whose code now rolls something the game
  files do not state needs a row in `tools/database/overrides/gear_proc_rates.go`. Check that it has one, and that no
  row there is stale. See `wowsims-procs` `## Measuring a rate`.
- **Versus effects.** Check these four points. See `wowsims-core-mechanics` `## What scales`.
    - A hand-coded versus effect registers through `RegisterVersus`, `RegisterVersusProc` or `shared.RegisterVersus`.
    - An area factor registers through `RegisterArea` or `RegisterAreaAmount`.
    - A tooltip "times as much" or "times as likely" has its `VersusBonuses` row.
    - A hand formula's spell power takes or leaves the versus spell damage as the logs say.
- **What a preset line sees.** Check that a line reading something the running cast's landing changes
  carries `not(Spell Is Casting(X))` (`wowsims-apl` `## Timing`). Check that its cast counts were judged as
  `wowsims-apl` `## Presets` says.

## 5. Tests

- **Logic, not data.** Check each test the change adds or edits against `wowsims-testing` `## What a test asserts`.
- **The class suites run** with no `t.Skip`, and a Forever talent string and gear set.
- **The suite can see the change.** Check its `.results` or a runtime print carries the spell the change touches.
  See `wowsims-testing` `## .results discipline`.
- **The cast counts are possible.** Check them against the fight length and each spell's cooldown.
  See `wowsims-testing` `## .results discipline`.
- **Each moved .results file has its own cause.** Check that each move was isolated.
  See `wowsims-testing` `## .results discipline`.

## 6. SIML

`sim/siml/SPEC.md` is the language. A spell change usually moves two kinds of SIML file.

**The name table, `sim/siml/names.json`.** A regeneration only adds names. Any other change to a name is a repin,
which adds a line to `sim/siml/gen/repinned.txt`. The pull request has to say it intends each one. How the table
and repins work is in `wowsims-spells`, "Names in SIML files". Check it with:

```
go run ./sim/siml/cmd/simlnames -base "$(git merge-base origin/master HEAD)"   # passes unless a name changed without its record line
git diff "$(git merge-base origin/master HEAD)" -- sim/siml/gen/repinned.txt   # the repins the change makes; read each one
```

**Rotations and gear sets, `ui/specs/**/*.siml`.** Their diff reads as SIML rows (`cast mortal_strike if …`,
`main_hand arcanite_reaper + weapon_crusader`). Read each changed row for what it does. Check that each name means
the thing intended. The table gives its id (`grep -n '"mortal_strike"' sim/siml/names.json`, one line per class and
namespace). For a spell, `go run ./tools/spelldata <id>` gives its row. The repository check,
`go run --tags=with_db ./cmd/wowsimcli siml fmt -check ui/specs`, fails on a spell or aura the file's spec does not
register. It also fails on an enchant that does not fit its slot.

**A change to the protos.** SIML writes every APL kind and setup field from the protos (`SPEC.md` §8). So a new
action, value or field needs no SIML edit, and a change that edits `sim/siml` only to add one is a finding. A proto
change does need two things:

- The `wowsims-siml` skill written again (`make siml`). `TestLLMTextIsCurrent` fails without it.
- The `.siml` files under `ui/specs` that use a kind or field the change takes out or renames, moved to the new form.
  The repository check names them.

A new value kind that reads a spell or an aura is named `<head>_<prop>`, with one `ActionID` field and at most one
`UnitReference`. So it takes the accessor form (`proto/apl.proto` says so at the top). A new value kind that breaks
this rule is a finding.

**The language.** A change to the grammar, the typing or the printer states the rule in `SPEC.md`. It also adds a
corpus case under `sim/siml/testdata/` (`parse/`, `print/`, `format/` or `errors/`), which
`sim/siml/conformance_test.go` runs. A change with no case is a finding. So is a change that gives existing text
another meaning without a new `siml` major version (`SPEC.md` §14). A grammar change also updates the editor's
partial parser, `sim/siml/lang_context.go`. It reads a statement up to the cursor for completion.
`go test --tags=with_db ./sim/siml/...` runs its cases (`lang_db_test.go`).

```
go test ./sim/siml/...                     # the corpus; no database needed
go test --tags=with_db ./sim/siml/...      # also the test that the table keeps its entries
go test --tags=with_db ./cmd/wowsimcli/... # also the repository check of ui/specs
```

## 7. Verify every finding

A finding is reported only with evidence of at least one of these kinds, named in the finding:

- the row or tooltip line (`go run ./tools/spelldata <id>`, the `Spell` or `SpellMisc` query)
- the code path, as `file:line`
- the numbers in a .results file
- a value printed at runtime from a throwaway test.

Drop a finding with no evidence. Drop one the evidence contradicts too. List the contradicted one under "checked,
not findings" instead. A finding about when something happens (an order, a consumption, a refund) needs the
runtime print. Reading the call order is how a withdrawn finding got posted. Before you post a suggested fix, apply
it in a worktree and make it pass `go vet --tags=with_db ./sim/<class>/` (or the UI gates). Print the number it
claims at runtime too ("Checked: `maxEnergy=110` at rank 2"). Check findings and their fixes on the PR head merged
with origin/master. Compare `.results.tmp` at the merge with and without the fixes. This matters because a master
database update can change a row with no textual conflict.

## 8. Report

One entry per finding, most severe first: a wrong number, then missing behaviour, then hand code the store
already states, then hygiene.

- `file:line`, and the defect in one bold sentence.
- The failure: concrete input and wrong output, with the numbers ("a 5-point Rupture ticks for 35 instead of
  58.65 before attack power").
- The fix, as code: a fenced block that drops in (the whole function or the changed block), not a
  description of one. For a spell, it reads the row through the store's accessors and resolvers.
- What was checked, and how.

Put every identifier, expression, path and tooltip formula in backticks. A bare `weapon*1.55+80, weapon*3.5`
renders as italics and loses both asterisks. When you post a comment from the shell, take its body from a file
(`gh api ... -F body=@file`). Backticks inside a quoted argument are command substitution. Read the
posted comment back as HTML (`-H "Accept: application/vnd.github.html+json" --jq .body_html`). Check that the
fences closed and no `<em>` stands where an asterisk was meant.

After the findings, add two lists: **checked, not findings** (what was examined and holds), and **hand numbers
that stay**, each with its reason. On a self-review, fix the findings, rerun the gates, and put both lists in
the PR body.

The review ends with the `humanizer` skill. Before anything is posted or pushed, run it over the review text and
the comments to post. Run it over any PR body, commit message or code comment the review added or rewrote too.
When the harness does not know the skill, run `npm run skills:install` first. It installs the skill for the agents
on this machine. The rewrite changes prose only. Findings, numbers, code and paths stay.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The "You changed →
Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
