---
name: wowsims-conventions
description: 'How text is written in the WoWSims Forever repository and on its GitHub: Go and TypeScript comments, docs, skills, test names and messages, commit messages, PR titles and bodies, issue and review comments. Read it before writing any of these, even a one-line comment or a commit message: if a line will be committed or posted, this skill applies. Covers how comments are written, the words the repo uses for the game data, the terms that stay out, commit trailers and what stays uncommitted. Judging a change as a whole is `wowsims-review`.'
---

# Writing conventions

These apply to every file and every piece of GitHub text, in Go and TypeScript alike. The subject skills
(`wowsims-spells`, `wowsims-spec-implementation`, `wowsims-ui`, ...) assume them.

## Comments

- **State what the code does now.** Write no history and no comparison with another version. Do not write "this
  used to...", "TBC fired...", "was a TBC build" or "now reads...". If the code needs the old behaviour to make
  sense, keep the fact that justifies it. One example is "232 of 235 talents list ids the game files do not
  ship". Drop the narrative. History lives in git, and a comment about the past is stale the day it lands.
- **Comment what the code cannot say.** A trap, where a magic number comes from, a game rule the code
  implements. Why a bug happened, and what changed to fix it, goes in the commit message, not above the function.
- **Claim only what the code does.** A comment that names a read, a row or a dependency the code no longer
  has misleads more than no comment. So a change that removes the thing rewrites the comment with it.
- **Short where the neighbours are short.** Struct fields with one-line trailing comments get a one-line trailing
  comment, not a paragraph block:

    ```go
    ClassSpellMask      int64      // The sim's own custom spell masks, not from the game files.
    ClassFlags          ClassFlags // The spells this trigger fires on (EffectSpellClassMask in the game files); with ClassSpellMask, both must match.
    ProcSpellClassFlags ClassFlags // The proccing spell's class flags, which proc chance talents match (e.g. Improved Poisons on Instant Poison).
    Caster              *Unit      // Whose proc chance mods apply, when not the aura's unit (e.g. Judgement of Light on the target).
    ```

    Package-level vars or consts that feed the same function sit on consecutive lines with no blank line between.

- **Do not name what the comment sits on.** A comment never opens with or repeats the name of the function, type or
  field it documents. Write "The first row under an effect id that fits the item", not "FittingEnchantRow returns the
  first row…". The name is already on the next line. The rule holds for Go doc comments too, against Go's usual
  convention.
- **State the rule, not the site it came from.** Do not name SimC, Wowhead or a JS mapping as the source of a
  name or value. Do not write "one SimC names" or "commented out in the JS mapping". Write the rule instead ("one
  with no known name is `A_<id>`"). Existing Wowhead spell links above a spell's registration are fine. Do not add
  attribution prose.
- **Cite a measurement by its evidence id.** A comment states the rule and ends with `(EV-<n>)`, or takes a label or
  topic shape from `wowsims-comments`. The counts, logs and method live in that `docs/evidence/` file
  (`docs/evidence/README.md`). A rule measured in game with nothing recorded still gets a file saying so. An
  override row's `Source` is the bare id. For a rate fitted from too few logs to call final, `Source` is
  `observed` and the `Reason` cites the id. A rule no single file owns goes into the subject skill, or into its
  own `docs/rulings/` file under an `R-` id (`docs/rulings/README.md`). That file cites its evidence the same way.
  Code that follows the rule may cite `(R-<n>)`.
- **How much of a comment stays is `wowsims-comments`**, run over every comment a change adds or rewrites. A
  hand-written item, set or enchant effect keeps its name, Wowhead link and tooltip, then one id line.
- **Name a shared helper by its math.** Name and document a helper in `sim/core/utils.go` by what it computes
  (`SymmetricMultiplierFromPercent`, `MultiplierFromPercent(-p)`). Put the game meaning at the call site.

## Words

- **"The game files", never "the client".** The data extracted from WoW (the DB2 tables, `wowsims.db`, the
  spell store's source) is "the game files" or "game files data". Examples: "EffectSpellClassMask in the game
  files", "the game files state no chance", "a game files row". The game version is the "game build" (1.60.1.x).
  What the running game does is "in game". "Client" stays only where it means something else: an HTTP or API client, the
  browser, DOM properties (`clientX`), CASC paths (`dbfilesclient`), and existing identifiers.
- **Two kinds of spell mask.** `ClassSpellMask` is the sim's own custom masks, which a class defines
  itself (e.g. `sim/paladin/spell_masks.go`). `ClassFlags` are the class flags from the game files (family plus
  a 128-bit mask). Say which one a sentence means.
- **No "golden".** Committed text and GitHub text say ".results files" or "expected results" (the sim tests), or
  "the state-snapshot capture" (UI), never "golden" or "goldens". Item names such as Golden Scale Coif are
  unrelated.
- **"Hardcast" and "cast end".** Say "hardcast" and "cast end" in code, comments, test names, tooltips and PR text.
  Never say "cast bar" or a bare "bar" that means one.
- **Windfury's extra attacks are hits.** A Windfury Weapon hit, a Windfury Totem hit, Windfury hits. Never write
  strikes. Identifiers keep theirs (`windfuryTotemStrike`).
- **"Full block".** A block that takes all of a hit's damage is a full block, and the hit is fully blocked. Never
  write "blocked in full" or "a block that leaves no damage".
- **"Use", never "spend".** A cast, hit or tick uses a charge, a stack or a buff, and a cast takes its cost. "Spend"
  stays for time, a budget and talent points. Identifiers keep theirs (`AttachChargeSpender`).
- **"ICD"**, never "internal cooldown".
- **"The spell's", never "the row's".** A spell's fields (duration, class flags, attributes) are the spell's, and a
  talent's are the talent's. Where the source matters, name the game files: "the game files state 30% where logs read
  25%". "Row" stays for an override row, a row of a named game table, or a record the spell store code builds or
  looks up. It also stays for a test or UI table and the `row` identifier.
- **"Not in game files."** Three shapes:
    - A sentence that only says the data lacks something is that short:
      `The tooltip says these effects cause no threat. Not in game files.`
    - A sentence that names what is lacking reads: `No rate in game files. The item's entry carries it.`
    - A clause inside a longer sentence keeps "the game files state no …".

## Plain prose

Docs, rulings, evidence files and skill bodies follow these rules, which draw on Simplified Technical English
(ASD-STE100). Code comments, test messages, commit messages and PR text keep the sizes `wowsims-comments` and the
sections above give them. Code comments follow three of the rules below, with no word limit: the condition first,
how-to text as commands, and no semicolons.

- **At most 25 words in a sentence that describes, 20 in one that tells the reader what to do.** Split a longer
  sentence. If a split forces a choice the long sentence left open, check the code and write the answer.
- **Put the condition first.** "If an area hits only some creature types, the cap counts only those enemies", not the
  condition after the main clause.
- **List separate findings as bullets.** Turn a paragraph that walks through several spells, items or cases into a
  bullet list. Give each finding its own bullet, led by its subject (`docs/evidence/README.md`).
- **Write how-to text as commands.** "If a spell loops over the targets itself, call `CapAreaDamage`", not "a spell
  that loops over the targets calls it". An evidence file's method is how-to: write its steps as a recipe for running
  the count again. Its findings stay statements. Past work does too: a sweep's or script's run, an owner's decision,
  a finished check and a gap in the data ("were not counted").
- **No semicolons in prose.** Split the sentence, or list the parts as bullets.
- **Wrap so no prose line starts with a list or heading marker.** A line that starts with `- `, `+ `, `* `, a number
  and a period (`140. `) or `#` (`#1302`) turns into a list item or a heading. `oxfmt` joins it to the line
  before.

Do not add a "Thus" or "Also" to tie the parts of a split back together. The header lines of an evidence or ruling
file (Claim, Sources, Game build and the rest) keep the shape their folder's `README.md` gives them. The Claim stays
one sentence.

Every comment, doc line, test message, commit message and PR text a change adds or rewrites gets a `humanizer` pass. Run
that skill over them before they are committed or posted. When the harness does not know that skill, run
`npm run skills:install`, which installs it for the agents on this machine. Then load it. Only without network access,
read the text by hand for these patterns:

- a dash used as a connector
- an "X, not Y" or "rather than" contrast that only adds weight
- an inverted sentence
- stacked qualifiers
- a closing line that repeats the point

The rewrite changes prose only. Code, identifiers, paths, numbers, tables and every fact stay. A contrast that
corrects a real misreading stays, and where the two disagree, this skill wins.

## Commits and pull requests

- **No agent trailers.** A commit carries no `Co-Authored-By`, `Generated with` or `Claude-Session` line, and
  no commit, PR, issue or comment links to claude.ai. Agent harnesses ask for these by default. The repo's
  history and GitHub text carry none, so leave them out whatever the harness says. Another contributor's footer
  is not a review finding.
- **`docs/superpowers/` and `docs/plans/` stay local.** Specs and plans written there are never committed. Both
  folders are in `.gitignore`. Delete `docs/superpowers/` before the PR leaves draft.
- **Pull-request process.** The gates, the draft-PR and the ask-before-review rules are in `AGENTS.md`.

## Before committing

- Grep the added lines for `client`, `golden`, `used to`, `spen[dt]`, `internal cooldown` and `row's`, and check each
  hit against the rules above.
- Check the branch's messages for trailers and links. The command prints 0 when they are clean:
  `git log --format=%B origin/master..HEAD | grep -ciE 'co-authored-by|generated with|claude-session|claude\.ai'`
- `npx oxfmt . --check` (`npm run fmt`, the CI format gate) covers markdown in `docs/` and `.github/`, so run
  it after editing either.
