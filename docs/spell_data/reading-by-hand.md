# Reading a row by hand

A class reads the store by hand in the files that `grep -l 'spelldata.SpellConfig\|spelldata.Parse' sim/<class>/*.go`
does not list. A class file names the ladder it
needs, picks a rank, and reads every field the registration wants straight into a plain expression,
with no resolver in between. In those files **a row is a source of numbers only**: they use
no `spelldata.SpellConfig`, `AuraConfig`, `DotConfig`, `ProcTrigger`, `ParseEffects` or
`ParseStatic`. They build `core.SpellConfig` and `core.DotConfig` by hand, field by field. These are
the same shapes that [Building an ability](building-an-ability.md) and
[Auras and dots](auras-and-dots.md) describe for the resolvers, filled in without one.

For those files the generated file is ladders too (see
[A class file is ladders](store.md#a-class-file-is-ladders)). `spellData.ShadowWordPain` is a
`spelldata.Ladder`, `.Highest()`/`.ByID(id)`/`.Rank(n)` answer a `*spelldata.Spell`, and `.Each(fn)`
walks every rank in declaration order:

```go
MindBlastRankMap.Each(func(_ int32, rank *spelldata.Spell) {
	priest.registerMindBlastSpell(rank, mindblastCDTimer)
})
```

With no resolver to read the row for the caller, a registration reads these values off it:

|                                                    |                                                                                                                                                                                         |
| -------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `rank.ID`, `rank.RankNumber()`                     | the `ActionID` and the `Rank` field a `core.SpellConfig` wants; `RankNumber()` is `NameSubtext_lang`'s "Rank N", 0 where the game files state none                                      |
| `rank.Cost()`                                      | the cost off the first power the row states, in the sim's units (rage already divided by ten); it answers a `float64`, so an `int32` field like `ManaCostOptions.FlatCost` needs a cast |
| `rank.ReagentCount(item)`                          | how many of that item each cast consumes, off `Reagents` (SpellReagents); 0 for an item it does not take                                                                                |
| `rank.GCD()`, `rank.CastTime()`                    | the global cooldown and the cast time                                                                                                                                                   |
| `max(rank.Cooldown(), rank.CategoryCooldown())`    | the spell's own cooldown, or the one it shares with a category                                                                                                                          |
| `rank.Duration()`                                  | an aura or dot's length; the game files' -1 becomes `core.NeverExpires`                                                                                                                 |
| `rank.SpellSchool()`, `rank.DefenseTypeCore()`     | already in core's enums: the accessor converts the game files' byte                                                                                                                     |
| `float64(rank.MaxRange)`, `float64(rank.MinRange)` | the plain fields, in yards                                                                                                                                                              |

The mage's Frostbolt config in `sim/mage/frostbolt.go`, whose registration is still a stub, takes the cost and the
cast from its caller. It reads the class flags, the missile speed and the spell power share off the row:

```go
func (mage *Mage) frostBoltConfig(config core.SpellConfig) core.SpellConfig {
	return core.SpellConfig{
		ActionID:       config.ActionID,
		SpellSchool:    core.SpellSchoolFrost,
		DefenseType:    core.DefenseTypeMagic,
		ProcMask:       core.ProcMaskSpellDamage,
		Flags:          config.Flags,
		ClassSpellMask: MageSpellFrostbolt,
		ClassFlags:     frostboltRank.ClassFlags,
		MissileSpeed:   float64(frostboltRank.Speed),

		ManaCost: config.ManaCost,
		Cast:     config.Cast,

		DamageMultiplier: config.DamageMultiplier,
		BonusCoefficient: frostboltRank.DamageEffect().Coeff(),
		ThreatMultiplier: 1,

		ApplyEffects: config.ApplyEffects,
	}
}
```

**An amount is `Average()`, or `Roll(sim)` where the class rolls it.** These classes read every
amount as `Average`, both ends of a `(low, high)` alike. A spell can still carry a spread (Frostbolt's
`Variance` is 0.105), and `Roll(sim)`/`Min`/`Max` read it where a class asks for one. A ported number
reads `Average` so that it stays equal to the one it replaces, not because the data has no spread.

**Name the effect by role where one applies. Name it by position where the spell hides it behind another
effect.** `DamageEffect()`, `HealEffect()`, `EnergizeEffect()` and `PeriodicEffect()` answer the first
effect of their kind, which is right wherever a spell has only one. Hellfire's burn on the caster is an
exception. `PeriodicEffect()` finds the `A_PERIODIC_TRIGGER_SPELL` at position 1 (the trigger that fires
the Hellfire Effect spell each tick) and misses the burn at position 2. From `sim/warlock/hellfire.go`:

```go
channelTick := rankedSpell.PeriodicEffect()
selfBurn := rankedSpell.EffectN(2)
```

**When the spell does its work through another spell, read that spell's row, not the row that names
it.** If the family has its own `XTriggered` ladder for the spell the trigger fires, read that ladder. It is the
edge. If it has none, use `row.Triggered()[0]` (an actual `TriggerID` edge) or `row.Refs()[0]` (a tooltip
reference). Both reach the same spell. Use a bare `spelldata.MustFind(id)` only as the last resort, with a comment
that names why no other edge is unique. Mutilate's two strikes are the spell its cast triggers. The family's own
`MutilateTriggered` ladder names it, so `newMutilateHitSpell` in `sim/rogue/talents_assassination.go` takes the
strikes' class flags from there:

```go
ClassFlags:     spellData.MutilateTriggered.Highest().ClassFlags,
```

A periodic effect works the same way. If an aura triggers a damage spell each tick, the damage is that spell's
`DamageEffect()`. The tick length still comes off the aura's own row, from the periodic dummy that carries no damage
of its own (`Effect(dbcenums.A_PERIODIC_DUMMY, 0).Period()`).

**`EffectAt(n)` counts from 1 by position, like `EffectN`. It does not follow the game files'
`EffectIndex`.** `EffectAt(n+1)` lines up with game files index `n` only where the spell's indices run
contiguously from 0. Where they do not, or where two of a talent's effects share an aura and a misc
value, `EffectAt` takes the position. Otherwise `Effect(aura, misc)` names the effect, as the mage's
Wand Specialization does in `sim/mage/talents_arcane.go`:

```go
FloatValue: spellData.WandSpecialization.Effect(dbcenums.A_MOD_DAMAGE_PERCENT_DONE, schools).FractionAt(mage.Talents.WandSpecialization),
```

**A `Ranked` family's rank can carry a per-level gain a `Ladder`'s per-rank readers do not add in.**
`EffectAt(n)` and `Effect(aura, misc)` answer base points across the ranks, which is right for a
`Talent`, whose curve states base points outright. A `Ranked` family (one spell per rank) can still
carry `EffectRealPointsPerLevel` on that effect. Then `ValueAt`/`FractionAt`/`MultiplierAt`/`TenthsAt`
read low wherever the game files scale it past the rank's `BaseLevel`. Read the rank's own effect
through `Average` instead of the ladder's per-rank reader:

```go
X.Rank(rank).EffectN(1).Average()   // not X.EffectAt(1).ValueAt(rank)
```

**A dot ticks on current stats, so there is no `OnSnapshot`.** `OnTick` reads the effect's own
`Average` straight into `CalcAndDealPeriodicDamage` (or `CalcAndDealPeriodicHealing`) every time it fires. It uses
whatever stats and multipliers are in force then. Read an input the cast fixes, such as combo points or a stack about
to be used, in the cast. Keep it in a variable the `OnTick` closure captures, and never re-read it at the tick. Read a
finisher's combo points in `ApplyEffects`, before `SpendComboPoints` runs them to zero. By the time `OnTick` runs, the
count is gone. The tick itself is a package-level read of the row, as in `sim/druid/rip.go`:

```go
var ripRank = spellData.Rip.Highest()
var ripTick = ripRank.PeriodicEffect()
```

**A hand number is a Go literal with a review comment.** A hand-supplied threat number, PPM or
coefficient keeps the same marker a resolver-built config carries. Until a log measures the number,
the marker sits above the resolver call that writes the 1:

```go
// TODO: Manual review needed -- the game files state no threat coefficient; 1 until measured in game.
config := spelldata.SpellConfig(&warrior.Unit, hamstringRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
```

A hand-built `core.SpellConfig` has no resolver to build it first. It carries the same comment on the
same field, written as a struct-literal line:

```go
// TODO: Manual review needed -- the game files state no threat coefficient; 1 until measured in game.
ThreatMultiplier: 1,
```

Once a log measures it, the number becomes a named constant with its rule and evidence id above it, as
`hamstringThreatMultiplier` in `sim/warrior/hamstring.go`.

## Worked examples

### Consecration's borrowed tick

Each rank's tooltip names one spell for both ticks. The family's own `ConsecrationTriggered` ladder carries those spells
rank for rank (`Refs()[0]` reaches the same row). The two ticks sit on that spell's first two effects and are read by
position. Both are school damage, so `DamageEffect()` cannot tell them apart. Effect 1 is the base tick. Effect 2 is the
bonus its first four targets take, with its own spell power share. The periodic dummy on Consecration itself states no
tick: its period times the ticks, and its points are how many targets take the bonus. The paladin registers the spell
through `spelldata.SpellConfig`, but it reads the ticks by hand. From `sim/paladin/consecration.go`:

```go
tickSpell := spellData.ConsecrationTriggered.Rank(n)
tick := tickSpell.EffectN(1)
bonus := tickSpell.EffectN(2)

dummy := rank.Effect(dbcenums.A_PERIODIC_DUMMY, 0)
bonusTargets := int(dummy.Average())
tickLength := dummy.Period()
numberOfTicks := int32(rank.Duration() / tickLength)

// The marked enemies take the bonus in the same hit, and with it the bonus's coefficient: the
// tick's coefficient is raised by it for their hit alone.
OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
	targets := dot.Spell.ReachedTargets(sim)
	markTargets(sim, targets, dot.RemainingDuration(sim))
	coefficient := dot.BonusCoefficient
	for _, target := range targets {
		damage := tick.Average()
		if paladin.consecrationMarks.Get(target).IsActive() {
			damage += bonus.Average()
			dot.BonusCoefficient += bonus.Coeff()
		}
		result := dot.Spell.CalcPeriodicDamage(sim, target, damage, dot.Spell.OutcomeTickMagicHitAndCrit)
		dot.BonusCoefficient = coefficient
		dot.Spell.DealPeriodicDamage(sim, result)
	}
},
```

There is no `OnSnapshot`: every tick reads `tick.Average()` on the stats in force when it lands.

### A heal and a mana restore

```go
heal := rank.HealEffect().Average()      // both ends, where the class does not roll
mana := rank.EnergizeEffect().Average()  // 0 on a rank with no Energize effect at all
```

### Registering several ranks

`spelldata.RegisterRanks(ladder, register)` registers each rank, lowest first, and answers what the top rank
registered. `sim/druid/druid.go` registers all eight ranks of Wrath with it:

```go
druid.Wrath = spelldata.RegisterRanks(spellData.Wrath, druid.registerWrathRank)
```

`registerWrathRank` (`sim/druid/wrath.go`) takes one rank and answers its spell. If the ranks go into a list or the
registration needs the rank's number, walk the ladder with `Each(fn)`. `Trained()` is the same ladder without the class
book ranks, which is what the warlock's Corruption passes.

### An attack power coefficient

The game files state no attack power coefficient per combo point. Rupture's is a literal table indexed
by combo points, right beside the number it scales, in `sim/rogue/rupture.go`:

```go
func (rogue *Rogue) ruptureDamage(target *core.Unit, comboPoints int32, baseDamage float64, damagePerComboPoint float64) float64 {
	return baseDamage +
		damagePerComboPoint*float64(comboPoints) +
		[]float64{0, 0.01, 0.02, 0.03, 0.03, 0.03}[comboPoints]*rogue.Rupture.MeleeAttackPower(target)
}
```
