# Auras and dots

`spelldata.AuraConfig(row, opts...)` answers a `core.Aura` with the spell's name as the label, its
`ActionID`, its duration and its stacks. The game files' -1 for a permanent aura becomes
`core.NeverExpires`. The stacks are `CumulativeAura` where the spell states one and `ProcCharges`
otherwise, since the sim keeps stacks and charges in one field. A spell that states no duration at all
resolves to 0, and core refuses to activate an aura with that duration. Such an aura needs
`Permanent()` or a duration the caller supplies.

`Label(name)` renames the aura, and two auras of the same spell on one unit need it.
`RankLabel(rank, owner)` labels it by `rank.RankedLabel(owner)` ("Holy Fire Rank 8 - Priest (#1)"). A
caster registers every rank, and ranks that share one label share one aura, so one cast would tick
every rank's dot. The owner's label keeps two casters' debuffs on one target apart. If you build a label by
hand, such as a proc trigger's `Name`, use `rank.RankedLabel(owner)` directly. `Permanent()` makes
the aura last the iteration, whatever the game files say.

`spelldata.RegisterBuff(character, row, opts...)` registers that aura on the character and parses the spell's effects
onto it. Its options are `ParseEffects`'. From `sim/warrior/shield_block.go`:

```go
aura := spelldata.RegisterBuff(&warrior.Character, shieldBlockRank)
```

If the aura needs a `Label` or another `AuraConfig` option, call `RegisterAura(spelldata.AuraConfig(...))` and
`ParseEffects` yourself. If the buff starts with all its charges, chain `aura.FillStacksOnGain()`.

`spelldata.DotConfig(row, effect, opts...)` answers a `core.DotConfig` with:

- the aura `AuraConfig` answers
- `TickLength` from the effect's period
- `NumberOfTicks` from the spell's duration over that period
- `BonusCoefficient` from the effect's spell power share
- an `OnTick` that deals one `Roll` of the effect at the caster's level, on the stats and multipliers in force
  at the tick

Where the effect states a `Variance`, every tick rolls on its own (Caustic Smog Potion's 1252543 ticks 31 to
35). An effect that states none deals its `Average`, and its ticks draw no random number. `OnSnapshot` is
nil. Where the effect states no period or the spell no duration, `DotConfig` panics. So a permanent aura's -1
never resolves into an absurd number of ticks. For a heal or a value the game files do not state, replace
`OnTick`.

A ranked spell's dot also carries its name as `RankGroup` and its rank as `Rank`. A caster
keeps one rank of a periodic on a unit. HoTs, self HoTs included, follow the same rule. A rank at or
above the one up ends it at once and starts fresh. So a cast of the same rank is a plain refresh. While a
higher rank from the same caster is up, a lower rank does not land. The higher rank keeps
ticking on its own schedule and expires on time.

- A spell whose only effect that does something is the periodic sets `NotUnderHigherRank` in its
  `CastRequirement`. Shadow Word: Pain, Renew, Corruption, Rend, Rip and Rupture are such spells. The dummy
  effects of Rip and Rupture do nothing by themselves. The lower rank is refused at the cast check with "a
  more powerful spell is active", so `CanCast` answers false. The cast uses no cost, global
  cooldown, cast time or cooldown. The check reads the dot the cast applies, `Spell.Dot(target)`,
  which follows RelatedDotSpell, else the caster's self periodic. A rank registered with `Proc()` has
  no cast requirement: it casts, and `Dot.Apply` skips its periodic.
- A spell with any other effect casts as usual and every other effect lands. `Dot.Apply` skips only the
  periodic. Direct damage or a heal (Holy Fire), an energize (Garrote's combo point) and a second aura
  (Insect Swarm, Entangling Roots) all count. A dummy or script effect does not. If a caller
  touches the dot after `Apply`, to set stacks or read its expiry, check `dot.IsActive()` first.

A ground effect (`IsAOE`, Flamestrike, Consecration) is one per caster. Its dot keeps no rank, so a
cast of any rank, lower included, ends the one down and starts its own. No rank is refused at the
cast.

The dot's aura is labelled with the ranked name, "Shadow Word: Pain Rank 2", unless an option labels
it. So each rank has an aura of its own. Core panics where two ranks of a group share one. Two casters
never affect each other's ranks, and channels keep no group, since a new channel already ends the one
running. A dot built by hand joins a group only when its `core.DotConfig` sets `RankGroup` and `Rank`.
Its spell is refused at the cast only when its `core.CastRequirement` sets `NotUnderHigherRank`.
Core compares the dots' `Rank`, never the spell's.

`row.TickOutcome(dot)` picks the tick's outcome from the row. A tick never misses. The dot's hit is
rolled once, by the cast or proc that applies it, and the dot goes on only where that roll lands. The
tick can crit where the game files mark Periodic Can Crit. It crits on the spell crit where the dot spell's
defense type is magic and on the physical crit otherwise. It takes its partial resist unless the spell is
binary. A dot's `OnTick` therefore never names an outcome itself. A dot whose application deals no
direct damage still rolls the hit at application (`CalcOutcome` on the hit table, then `Apply` where it
landed).
