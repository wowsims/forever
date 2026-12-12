---
name: wowsims-abilities-auras
description: 'Use when WoWSims Forever Go code builds an ability, aura, dot, talent, passive, raid buff or debuff from its spell row: calling spelldata.SpellConfig, AuraConfig, DotConfig, ParseStatic or ParseEffects, choosing Melee, Magic, Proc, Tag, RankLabel, FromCaster or ShowAsSchoolHit, wiring what SPELLDATA_REPORT=1 says the parse skipped, porting a talent or a weapon-bound hit or crit talent, or registering a buff manifest row. Use it too when a stance or weapon check sits in ExtraCastCondition, a sub-second GCD clamps back to one second, a talent reads the wrong effect, a per-point literal disagrees with the ladder, two ranks or two casters share one aura, a debuff category keeps only one debuff, or the row and the tooltip disagree on one spell. Reading a rank or effect off the store is wowsims-spell-store; a proc or trigger is wowsims-procs; consumables and item effects are wowsims-consumables-items; hit tables, costs and cast order are wowsims-core-mechanics; the map of every spell skill is wowsims-spells.'
---

# wowsims-abilities-auras

The resolvers build an ability, an aura, a dot or a talent's modifiers from the row, and the caller adds only what the
game files do not state: `ApplyEffects`, the proc mask, a condition the game files lack. The rule this skill exists
for: never restate the game files in code. A stance check, a duration or a per-rank literal typed beside a resolver
agrees with the game files until the data moves, and then it is wrong with nothing to say so. The rulings the code
follows are in `references/rulings.md`. Text here follows `wowsims-conventions`. The pages below hold the detail.

## Where things live

| Path                                          | What it is                                                                        |
| --------------------------------------------- | --------------------------------------------------------------------------------- |
| `sim/core/spelldata/resolve_spell.go`         | `SpellConfig` and its `SpellOpt`s                                                 |
| `sim/core/spelldata/resolve_aura.go`          | `AuraConfig`, `DotConfig` and their `AuraOpt`s, `PeriodicDamageTick`              |
| `sim/core/spelldata/parse_effects.go`         | `ParseStatic`, `ParseEffects`, `DryRun`, their `ParseOpt`s and the skipped report |
| `sim/core/spelldata/parse_effects_table.go`   | which aura and misc value becomes which sim kind                                  |
| `sim/core/spelldata/weapon_scope.go`          | `WeaponScope`, the rule a weapon-bound hit, crit or damage aura follows           |
| `sim/core/shapeshift.go`                      | `CastRequirement`, which core checks on every cast                                |
| `sim/core/dbcenums/spellmods.go`              | the `SPELLMOD_*` names                                                            |
| `sim/core/buffs/`                             | the generated buff and debuff constructors, `newDebuff`, `newCasterDebuff`        |
| `tools/database/buffmanifest/`                | one row per buff and debuff proto field                                           |
| `ui/sim/talents/trees/`                       | the talent trees, which give a talent's row and points                            |
| `tools/database/overrides/spell_overrides.go` | numbers the game files do not state, such as an attack power share                |

| You are…                                                                                | Open                                     |
| --------------------------------------------------------------------------------------- | ---------------------------------------- |
| registering an ability, picking its options, or asking where it may be cast             | `docs/spell_data/building-an-ability.md` |
| building an aura or a dot, a rank group, a tick's outcome                               | `docs/spell_data/auras-and-dots.md`      |
| parsing a talent, passive or buff, `FromCaster`, `ShowAsSchoolHit`, the skipped report  | `docs/spell_data/talents-and-auras.md`   |
| wiring a hit, crit or damage talent bound to a weapon                                   | `docs/spell_data/weapon-requirements.md` |
| adding a raid buff or debuff, a manifest row, a driver, totems on pets                  | `docs/spell_data/buffs-and-debuffs.md`   |
| chasing a value that is off: class flags, a parsed row doubling a hand line, `SPCoef` 1 | `docs/spell_data/pitfalls.md`            |
| deciding which number wins for one spell: a form rule, a tooltip bug                    | `references/rulings.md`                  |
| reviewing a spell built beside its row: hand literals, scaling, targets, requirements   | `references/traps.md`                    |

## An ability

The options, the fields the row fills and the three shapes a registration takes are in `building-an-ability.md`.

- **`CastRequirement` is never restated in `ExtraCastCondition`.** `SpellConfig` fills the form, stance, caster aura,
  weapon, shield, creature type and out-of-combat state, and core refuses the cast. `ExtraCastCondition` holds only
  what the game files do not forbid. A refusal the game files do not state is a defect too. An aura that lifts a
  requirement sets `CastRequirement.CasterForm` on gain and clears it on expiry. Cases:
  `.github/skills/wowsims-review/references/defects.md` §What the row forbids.
- **A cast check changes no state and draws no random number.** This holds for `ExtraCastCondition` and all that
  `canStart` (`sim/core/spell.go`) reaches, `castRequirementFailure` included. `CanQueue` reads the GCD and cooldown
  before these checks. A rotation pass can also pass over a cast waiting on those timers without running them. So a
  check that writes or rolls runs on some passes and not on others, and the results change. Only the cost check
  writes, and it runs last.
- **A sub-second GCD is named twice.** `Cast.GCDTime` floors a GCD at `core.GCDMin`, one second, unless the cast sets
  `GCDMin`. So a spell with a shorter GCD sets both `GCD` and `GCDMin`.
- **Change a GCD at runtime only with `SpellMod_GlobalCooldown_Flat` or `SpellMod_GlobalCooldown_Pct`.** Both go
  through `updateGCD` (`sim/core/spell_mod.go`), which counts the change in `gcdChanges` (`sim/core/unit.go`). The
  rotation builds its lists of the lines it reads during the GCD again only when that count moves. If code writes
  `DefaultCast.GCD` directly, the rotation can pass over a line whose spell has lost its GCD. A new writer in core
  calls `updateGCD`.
- **An expected damage calculator draws no random number and leaves no state changed** (`ExpectedDamageCalculator` in
  `sim/core/spell.go`). Spell Expected DPET reads it, and a rotation pass may leave that value unread. Inside the
  calculator its own spell rolls no variance or resist, but another spell's `CalcDamage` does. So Penance, which
  calculates its bolt, sets `ExpectedDamageWrites`, and a pass always reads it. If a calculator sets a field, it puts
  the old value back, as Bane of Agony does with its dot's snapshot (`sim/warlock/agony.go`).
- **`Magic()` already sets the row's `DirectVariance`.** Code registered through it passes `Average()` or
  `DirectAmount` to the damage call. It never passes `Roll(sim)`, or the damage spreads twice (PR #267).
- **A bolt a cast triggers is cast as its own spell.** On Penance, hit and crit talents name the bolt's
  class flags. The cost talent names the cast's.
- **Shadowform (form 28) is a stance in the game files** (`stanceForms` bit 27), and its tooltip bars only healing
  spells.
- Which spell's Always Hit bit a cast reads is the first ruling under §Rolls and outcomes in `references/rulings.md`.

## An aura or dot

Labels, rank groups, the default tick and its outcome are in `auras-and-dots.md`. A dot kept on an `A_PERIODIC_DUMMY`
is in `building-an-ability.md` §When not to take a default.

- **An unranked per-target debuff takes `spelldata.Label(name + " - " + priest.Label)`.** Without the caster in its
  label, two players of the class panic on registration.
- **`FromCaster` slots are numbered across the class.** Shadow Weaving holds slot 0 of 2 and the Discipline `AttachDDBC`
  slot 1 (`sim/priest/talents_shadow.go`, `sim/priest/talents_discipline.go`). So a new per-caster debuff raises the
  total in every call. An item has no slot to take, since any class can wear it. Blackhand's Breadth's crit for its
  wearer alone goes through `AddCritChanceVersus` while its mark is up (`sim/common/forever/items_trinkets.go`).

## A talent's modifiers

What the parse attaches, what it skips and its options are in `talents-and-auras.md`. A weapon-bound talent's rule
per aura is in `weapon-requirements.md`.

- **Pick a talent's effect by what the call site does, never by which number fits.** A talent can state the same
  1/2/3 ladder on two effects (a stat bonus and a crit reduction). The mod's `Kind` decides which one is read.
- **Read the ladder. Never multiply rank 1.** Migrating a per-point literal buys provenance, rarely accuracy. Most
  percent talents scale linearly, and the few that do not are why the rows are worth reading.
- **The `SPELLMOD_*` names are read off the talents that use them**, because the game files ship no list. A value no
  talent names means the data changed, not that a name is missing.
- **Talent rows and points come from `ui/sim/talents/trees/*.json`**, never the `Talent` table in
  `tools/database/wowsims.db`, which holds a different tree layout.
- **"By up to" damage taken is coefficient-scaled.** `A_MOD_DAMAGE_TAKEN` on a magic mask worded "by up to" is spell
  damage against the target, scaled by each spell's coefficient (`SchoolBonusSpellDamage`). But `ParseEffects` files
  it as flat `BonusSpellDamageTaken`. Build such a set bonus or debuff by hand (PR #283).

What a class still wires by hand is what the parse skipped. To print it, run the class's tests:

```
SPELLDATA_REPORT=1 go test --tags=with_db -v -count=1 ./sim/<class>/ | grep '^spelldata: unparsed' | sort -u
```

## Buffs and debuffs

The manifest, the kinds, the apply order and the drivers are in `buffs-and-debuffs.md`.

- **`NewExclusiveEffect` sets `category.SingleAura` on every call**, so every registrant of a debuff category passes
  false. Otherwise the last one turns the category back to one aura. A class or pet copy of a debuff uses the generated
  `buffs.NewSpellData*Aura` or `newCasterDebuff`, with the tag set before `RegisterAura` (PR #159).
- **Issue #36 is the checklist of every buff and debuff.** If a change touches `tools/database/buffmanifest/`,
  `sim/core/buffs/`, a class cast behind a listed buff or the game files, re-audit the issue. A box is ticked once
  the raid-input aura works with no stub or TODO left. A class cast's own TODO (threat) does not hold it open.

## When the sim and the game files disagree

The decision rule is in `wowsims-spells`, `## When a sim number disagrees with the game files`. Apply it one spell at a
time and leave the outcome at the call site. Flurry is the case. Talent 12319's tooltip names its own ladder as the
haste ("$m1% for your next $12966n swings"). So the sim reads that ladder over buff 12966's flat 30. The
comment in `sim/warrior/talents_fury.go` quotes the wording.

## Keeping this skill true

If this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
