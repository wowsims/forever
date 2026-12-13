# The store

`sim/core/spelldata/spells_auto_gen.go` holds every spell the sim can reach: the ones the class files
name, the ones items, enchants and set bonuses cast, and everything those reach in turn through a
trigger effect, an actionbar override or a tooltip reference. `TestGeneratedStoreShape`
(`sim/core/spelldata/snapshot_test.go`) checks that its row and effect counts sit within the bounds of
a whole store, and `TestStoreRegeneratesFromTheCommittedInputs` (`tools/database`) checks that the
committed store is the one the committed inputs produce.

Every field is the game files' column in the game files' units. A percentage is the integer 16, rage is on a
0-1000 bar, and times are milliseconds. The accessors do the conversion, so a row always matches what the
DBC says. `sim/core` must not import the package: the store imports core, and the import back would be
a cycle. That is why the raid buffs live in `sim/core/buffs` (see [Buffs and debuffs](buffs-and-debuffs.md)).

## Finding a row

```go
frostbolt := spelldata.Find(116)      // Nil where the store does not carry the id
frostbolt = spelldata.MustFind(116)   // panics there instead
```

Every accessor answers on `Nil`, and `Nil` chains. So `spelldata.Find(0).EffectN(1).Average()` is 0
rather than a crash, and a caller can ask about a spell this build does not have. For a package-level
variable, use `MustFind`. A regeneration that drops an id then fails at startup and names the
id, instead of registering a spell with no numbers. `All()` and `ByName(name)`
exist for tests and debugging. A sim names its spells by id.

To read an id in hand-written code without grepping the table, run `go run ./tools/spelldata 11574`. It prints the row's
header and one line per effect, each worded and then followed by the game files' own columns. The header names the
school, the times and the cost, the stances by name, and the weapon or slot the row requires. It names the range, the
target cap, the stacks and charges, and the ICD. It names the attributes `attributes.go` exposes, the proc's rate and
flags, the spells the tooltip references and the row's labels. The title line names the ladder through which a class
file reaches the id (`warrior spellData.Rend.Highest()`), scanned out of `sim/*/spell_data_auto_gen.go`. For a class the
generator has not put on ladders yet, it says nothing. The scan also works the other way. `-family warrior/Execute`
prints a ladder's ranks with the call that reaches each, then its highest rank in full.
`-expr 'spellData.Execute.Rank(3)' -package warrior` prints the row that one ladder call names. `-expr` also reads a
pick followed by the store's own accessors. `-expr 'spellData.Execute.Highest().EffectN(1).Average()'` answers the
value, the doc comment that accessor carries and the row, with the effect it read marked `(read)`.

The worded line states each number in the unit the sim uses it in, written as the accessor that reads
it:

- A plain amount is `Average()` and a range is `Min`/`Max`.
- A percentage is `Percent()`.
- Rage is `Tenths()`.
- A time is `TimeValue()`.
- A share of spell or attack power is `Coeff()`/`APCoeff()`.

A dummy line states the row's number and says nothing about its meaning. It is the one shape that always
needs the tooltip. When the printer has no wording for an effect's type or aura, the line says
`unrecognised shape`. The literal beneath it is the whole answer.

Given a name instead of an id, the tool lists every row carrying it and then the highest rank. `-json` gives the same
answer for a tool to read.
`-config 'spelldata.SpellConfig(&warrior.Unit, executeRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))' -package warrior`
prints the config the resolver builds for that call. Each field shows the step that filled it (the row or the option),
and the row pick is substituted through the package's declarations.

The same reading is available as an editor hover. `go run ./tools/spelldata -lsp` is a language server
on stdio. A hover answers as follows:

- An id shows the row, with the header and the effects as tables. Any of the forms Go, JSON and TS state it in
  works (`MustFind(11574)`, `SpellID: 11574`, `"spellId": 11574`, `fromSpellId(23563)`).
- In Go, a `spellData.<Family>` token shows the ladder.
- In Go, a name bound to a ladder chain shows the rank or the value it reads. The hover substitutes through the
  names it stands on, read from the open buffers first.
- In Go, each accessor on a declaration line answers for itself.
- In Go, the cursor on `spelldata.SpellConfig` shows the resolved config.

Each hover logs how it was resolved as a `window/logMessage`. For scripts and tests,
`-hover sim/warrior/execute.go 12:40` prints the markdown that a hover at that line and column shows. The server
compiles the store in, so a hover matches the checkout it was started in.

`.vscode/extensions/wowsims-spelldata` is its VS Code client, a workspace extension VS Code offers to
install when the repository is opened. It is built, not edited. The source is
`tools/vscode-spelldata`. To rebuild it, run `make vscode-spelldata`, which bundles it with
`vscode-languageclient` and writes the manifest. `npm run check` in `tools/vscode-spelldata` fails where
the committed output is not a fresh build.
`tools/zed-spelldata` is the Zed extension (`zed: install dev extension`), and
`tools/spelldata/README.md` has the method table and the Neovim and Helix snippets.

## Reaching an effect

```go
damage := frostbolt.EffectN(2)                                 // the second effect the row carries
slow := frostbolt.Effect(dbcenums.A_MOD_DECREASE_SPEED, 0)     // the one effect with this aura and misc value
```

`EffectN` counts from **1, by position**. That is not the game files' `EffectIndex`, which has gaps.
Some of the store's rows state an index that is not the position it sits at. The row keeps the game files'
own number in `Effect.Index`. A position the row does not have answers `NilEffect`.

`Effect(aura, misc)` names an effect by what it does rather than by where it sits. It panics when no
effect matches and when two do. Silently reading the first of several is the bug it exists to prevent.
To read one of several, use `EffectN`. `FindEffect(type, aura, misc)` is the same question without the
panic, answering `NilEffect` instead.

The role readers each answer the first effect of their kind, or `NilEffect`:

- `DamageEffect()` (school damage or any of the weapon-damage effects)
- `HealEffect()`
- `EnergizeEffect()`
- `PeriodicEffect()` (the aura application whose aura ticks)

## Reading a value

|                         |                                                                       |
| ----------------------- | --------------------------------------------------------------------- |
| `BaseValue()`           | the game files' own number, unconverted                               |
| `Percent()`             | over 100, because the game files state a percentage as the integer 16 |
| `Tenths()`              | over 10, because rage sits on a 0-1000 bar                            |
| `TimeValue()`           | the number read as milliseconds, which is what a duration modifier is |
| `Period()`              | `EffectAuraPeriod`, the tick interval                                 |
| `Coeff()` / `APCoeff()` | the spell power and attack power shares of the effect                 |
| `Average()`             | the amount at the sim's character level                               |
| `Min()` / `Max()`       | the ends of the roll                                                  |
| `Mean()`                | what a cast averages before power                                     |
| `Roll(sim)`             | the amount for one cast, to hand `CalcDamage` or `CalcHealing`        |
| `RollPerTarget`         | `Roll` as an area hit's calculator, one roll a target                 |
| `BonusVariance()`       | the variance `core.SpellConfig.BonusVariance` takes from the effect   |

Each also comes in an `At` form taking a level (`AverageAt(level)`, `RollAt(sim, level)`). The `At` form
serves a test pinning an in-game tooltip at a lower level and `ParseEffects`' level option.

`AverageAt(level)` folds the amount from the base points plus `EffectRealPointsPerLevel` for each level
between the spell's `BaseLevel` and the caster's. It stops at `MaxLevel` where the spell states one.
`BaseLevel` equals `SpellLevel` on most ranks. Where it does not (Vindication's debuff states 0 and
1), the in-game amount counts from `BaseLevel`. The arithmetic is float32 on purpose. The game files'
per-level gain is a float32 widened into the database, and folding it in float64 moves six rows off
the tooltip.

A damage or heal amount keeps its fraction. That covers a direct hit or heal, a weapon strike's flat
damage, a leech, a periodic damage, heal or leech tick, and a damage shield. In game the amount dealt is the
exact value, power and multipliers included. It is rounded up with a chance equal to its fraction and down
otherwise, so it averages the exact value (EV-0095). Every other amount (a stat, a resource gain, an absorb,
a threat, a dummy's value) is the whole number the tooltip shows, floored.

`EffectVariance` is the full width of the roll, and what it spreads depends on the effect.

- A spell-school hit (`E_SCHOOL_DAMAGE` on a spell that is not physical) and a heal of any school roll
  their base and the spell power or healing power they add apart, each within `Variance/2` of itself
  (EV-0267). The call site hands `CalcDamage` or `CalcHealing` one `Roll`, the rolled base. The spell takes
  `BonusVariance()` into `core.SpellConfig.BonusVariance`, by which core rolls the power it adds. A spell that
  adds its power by hand multiplies it by `spell.BonusRoll(sim)`. Only Acid Spit, whose base is a share of its
  creature's damage rather than base points, rolls its whole amount, power included, in one roll
  (`core.SpellConfig.WholeHitVariance`). So does Instant Poison, whose split between base and attack power share
  is not measured.
- A physical hit rolls its base points alone. Attack power is added on top, unspread. Revenge rank 1's 22 ± 1.69 lands
  on 20 to 24 in game, the two ends rarer than the three between (EV-0045, EV-0106).
- Any other effect (an energize, an absorb, an aura's amount) rolls its base points by
  `|BasePoints| * Variance/2` either side.

Every roll spreads the base points evenly by `|BasePoints| * Variance/2` either side, rounds to the nearest
whole number and then adds the per-level gain. So an end inside the spread comes up only for its share of it
(EV-0045, EV-0267). Judgement of Fury's 125 ± 5.47 lands on 120 to 130, the two ends at 0.97 of a share, and adds
6.06, so it averages 131.06. `Mean()` answers that centre, the base points plus the gain. Arcane Explosion rank 6's
242 ± 9.57 lands on 232 to 252, the ends at 0.07 of a share.

`Min` and `Max` are the game's tooltip range. It rounds the base-point ends to a whole number, a base end on a half
rounding to the even one. The per-level gain is then added to both ends in float32, for the same reason. `Min` is
rounded down and `Max` rounded up. An effect that does not roll answers its floored amount at both. `Roll` rolls the
base points where the spell states a spread and answers the average where it does not.

## Attributes, edges and class flags

`Spell.Attr` is the game files' 17 attribute words. `HasAttr(word, bit)` reads one, and a word past the
end answers unset instead of panicking. `sim/core/spelldata/attributes.go` names the ones the sim acts
on. They are `IsPassive`, `IsChanneled`, `RefundsOnMiss` with `MissRefund()` (the 0.8 a
`RageCostOptions.Refund` takes), `PeriodicCanCrit`, `CanProcFromProcs`, `ClassSpellsOnly`,
`CannotCrit`, `AlwaysHits`, `NoActiveDefense`, `IsAProc`, `SuppressesWeaponProcs`, `SuppressesCasterProcs`,
`SuppressesTargetProcs` and `IsWeaponProcAura`. `IsBleed` reads
`SpellCategories.Mechanic` instead.

|                     |                                                                                                        |
| ------------------- | ------------------------------------------------------------------------------------------------------ |
| `effect.Trigger()`  | the spell `EffectTriggerSpell` names                                                                   |
| `spell.Triggered()` | every spell its effects fire, deduped, in effect order                                                 |
| `spell.Drivers()`   | the spells whose effects fire this one, and the ones whose actionbar override replaces a spell with it |
| `spell.Refs()`      | the spells the tooltip names (`$12880d`, `$12966n`), in the order it names them                        |

An id the store does not carry is left out of those lists rather than answered as `Nil`. Lightning
Shield rank 1 shows why the two kinds of edge are separate. Its aura effect triggers 26545, the
dispatcher every rank shares. The rank's own damage spell 26364 is reachable only as a tooltip
reference.

`Spell.ClassFlags` is `SpellClassSet` with `SpellClassMask_0..3`: the family a spell files under and
its bit in it. `Effect.ClassFlags` is the same for `EffectSpellClassMask`, which is the set of spells a
modifier effect reaches. `spell.AffectedBy(effect)` asks whether this spell is in that set.
`core.SpellConfig.ClassFlags` carries the spell's own flags, and those put a registered spell inside the
talents that name it.

Class flags name the spells a modifier reaches, not one ability each. Mortal Strike and Bloodthirst
share word 0 `0x02000000`. Retaliation's strike 20240 shares word 0 `0x80000000` with Whirlwind.
If a handler or listener asks whether a spell is one ability, use `spellData.X.Contains(spell)`. It
matches the spell id against every rank, so `spellData.Execute.Contains(spell)` hears all five.

## A class file is ladders

Every class file is a generated `spellData` global with a `spelldata.Ladder` per family and no numbers
of its own (`sim/warrior/spell_data_auto_gen.go`):

```go
var spellData = generatedSpellData{
	AngerManagement: spelldata.Ranked(12296),
	Anticipation:    spelldata.Talent(12297, 5),
	BattleShout:     spelldata.Ranked(6673, 5242, 6192, 11549, 11550, 11551, 25289),
}
```

`Ranked` is one spell per rank, lowest first. `Talent` is a trait-tree talent, which the game files state
as one spell whose per-rank numbers live in a curve. Each rank is that spell with the curve's value on
the effects the curve covers. An effect the curve has no row for keeps the spell's own base value. Both
`MustFind` every id, so a family that loses a spell fails at startup rather than registering nothing.

The curve's value keeps the sign the game files state, also where the spell's base points and the tooltip
state the opposite. Iron Will 12962's first mechanic duration mod (effect 0: base points -15, curve 3/6/9/12/15)
lengthens that mechanic's duration by 15% at 5/5. The tooltip says the talent reduces Stun and
Fear. Its second effect has no curve row and keeps its -15.

|                                          |                                                                                         |
| ---------------------------------------- | --------------------------------------------------------------------------------------- |
| `Rank(n)`                                | the spell at rank n. Rank 0 is untaken and answers `Nil`, so no `if rank > 0` guard     |
| `Highest()`                              | the ladder's last entry, which is not always its top rank                               |
| `ByID(id)`                               | the rank with this spell id; panics on one the ladder does not carry                    |
| `Len()`, `Each(fn)`                      | how many ranks, and each of them with its number                                        |
| `Contains(spell)`                        | whether a registered spell's id is one of the ladder's ranks                            |
| `Trained()`                              | the ladder without the ranks `book_ranks.go` lists as taught by a class book            |
| `BookRank()`                             | the one rank a class book teaches; panics on a ladder with none or several              |
| `ValueAt(rank)`                          | the rank's only effect in the game files' units; panics unless the rank has exactly one |
| `FractionAt`, `MultiplierAt`, `TenthsAt` | the same over 100, as `1 +` that, and over 10                                           |
| `EffectAt(n)`, `Effect(aura, misc)`      | one named effect across the ranks, carrying the same four readers                       |

`MultiplierAt` takes its sign from the data: a talent the game files state as -2/-4/-6 gives 0.94 at rank
3 and nobody writes the minus.
