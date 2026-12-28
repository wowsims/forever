# Building an ability

`spelldata.SpellConfig(unit, row, opts...)` fills the `core.SpellConfig` fields the row states, and
leaves everything else to the caller:

```go
var pummelRank = spellData.Pummel.ByID(6554)

config := spelldata.SpellConfig(&warrior.Unit, pummelRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) { /* ... */ }
warrior.RegisterSpell(config)
```

The row fills the `ActionID`, `Rank` (from "Rank 4", which is what flips `HasRanks` in the APL UI), `SpellSchool`,
`DefenseType`, `ClassFlags`, `MissileSpeed`, `MissileMinDuration` and `MinRange`/`MaxRange`. After the options, an
area centred on the caster or a cone from it gives a cast its radius as `MaxRange`. A proc (`Proc()`) gets none. See
`SpellConfig`.

A spell with Fixed Travel Time states its flight time in seconds as its Speed. So it gets no `MissileSpeed` and that
time as its `MissileMinDuration`, or its own MinDuration where that is longer. Dragonfire Potion's 1252554 lands 1 s
after use at any distance.

The row fills the cast: the cast time, its own cooldown and the category one it shares. It fills the GCD where the
spell sits in the global cooldown category. It fills the cost out of the first bar it states, with rage divided off
the 0-1000 bar. It fills the refund that the Discount Power On Miss attribute states.

`CastRequirement` gets the forms, caster auras, weapon, shield and out-of-combat state the game files require (see
below). That is why Pummel needs no Berserker Stance condition and Shield Bash needs no shield check.

`Flags` gets what the attributes and targets say:

- `SpellFlagPassiveSpell`, `SpellFlagChanneled` and `SpellFlagHelpful`.
- `SpellFlagSuppressWeaponProcs`, `SpellFlagSuppressCasterProcs` and `SpellFlagSuppressTargetProcs`, where an effect of
  the spell does more than a dummy, a script or a cast of another spell.
- `SpellFlagBinary` where the spell's effects make it resist all or nothing (`Spell.IsBinary`). So a class file sets no
  binary flag the game files decide.
- A physical spell with periodic damage gets `SpellFlagTenthResistance` where its ticks meet a tenth of the target's
  armor (`TicksMeetATenthOfArmor`, EV-0194). It gets `SpellFlagApplyArmorReduction` where they meet all of it. Where
  its ticks ignore armor (`TicksIgnoreArmor`), it gets neither.
- A bleed in no class family whose attributes name a tenth gets neither, except Hameya's Slayer's Rend and Bloodmail.
- `SpellFlagCooldownOnEvent` where the spell has Cooldown On Event (EV-0346). Core then starts the cooldowns when the
  buff ends and refuses a cast before that. Name the buff in `RelatedSelfBuff`, or let `SelfBuff(aura)` do it. A
  registration without one panics.

A bleed spell also sets the damage and threat multipliers to 1.

The row does not fill `ApplyEffects`, `ProcMask`, the multipliers on any other row, `ClassSpellMask`,
`ExtraCastCondition`, `Dot` or `RelatedSelfBuff`. For a cast with one plain effect, the `SelfBuff` option and the shared
effects below the option table fill `ApplyEffects`. The row does not fill the threat numbers the game files do not carry
either. Nor does it fill `MaxTargets`, which has no `SpellConfig` field at all. To cap an area effect, read
`row.MaxTargets` yourself. The same goes for `RequiredAreas`, the area group a spell only works in. `row.AreaType()`
names the kind of terrain it stands for (Forest and Grassland, Mountainous, ...). To gate a cast on it, call
`sim.Encounter.InArea(row.AreaType())`. A group that is a single zone reads as `AreaTypeUnknown`. A config needs a unit
for the cooldown timers. Build it where the sim has a character, not at package init.

|                  |                                                                                                                                                                       |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Melee(mask)`    | the proc mask, `SpellFlagMeleeMetrics` and `SpellFlagAPL`, a damage multiplier of 1, a threat multiplier of 1 (0 on a spell that makes no threat), and `IgnoreHaste`  |
| `Magic(mask)`    | the proc mask, `SpellFlagAPL`, the multipliers, and `BonusCoefficient` from the damage effect's spell power share, or the heal's where the spell damages nothing      |
| `Proc()`         | `SpellFlagPassiveSpell` and `SpellFlagNoOnCastComplete`, clears `SpellFlagAPL`, and empties the cast (cast time, GCD, cooldowns), every cost and the cast requirement |
| `Flags(f)`       | ors in flags the game files do not state                                                                                                                              |
| `SelfBuff(aura)` | for a cast that only puts the aura on its caster: `ApplyEffects` activates it, and `RelatedSelfBuff` names it                                                         |
| `Tag(n)`         | splits one spell id into several actions                                                                                                                              |

The row is filled first and the options run on top in the order given, so an option sees what the row
put there.

If the cast does one of these and nothing else, take the shared `ApplyEffects` instead of a closure:

- A buff on its caster: the `SelfBuff(aura)` option.
- One roll of the damage effect on the magic hit table: `spelldata.DealDamage(row)`.
- The same for a missile, rolled at the cast and dealt when it lands: `spelldata.DealDamageAfterTravel(row)`.
- The same on every enemy in the area, one roll each: `spelldata.DealAreaDamage(row)`.
- The spell's own hot on its caster: `core.ApplySelfHot`.
- An aura on a config built without `SelfBuff`: `aura.ActivateOnCast`.

Inside a closure, `spell.CalcAndApplyDot(sim, target, outcome)` rolls the hit and puts the dot on where it lands.
`spelldata.ExpectedHit(row)` and `spelldata.ExpectedTick(row, effect)` fill `ExpectedInitialDamage` and
`ExpectedTickDamage`. They and the three damage functions are in `sim/core/spelldata/hits.go`.

## Where a spell can be cast

`core.CastRequirement` is what the game files require of:

- the caster's form, auras and equipment
- the target's creature type
- the ranks of the periodic the cast applies

Core refuses any cast that breaks it, and `CanCast` and `CanQueue` answer false for it. The reasons it gives are:

- "wrong form"
- "missing caster aura"
- "excluded caster aura"
- "missing equipped item"
- "in combat"
- "wrong target creature type"
- "a more powerful spell is active"

It reads seven sources in the game files:

- `SpellShapeshift`'s mask and exclude mask (`StanceMask`, `StanceExclude`).
- `SpellAuraRestrictions` (`CasterAura`, `ExcludeCasterAura`). Tiger's Fury states its Cat Form requirement there, not
  in a mask.
- The not-shapeshifted and castable-in-caster-form attribute bits.
- `SpellShapeshiftForm`'s stance flag (`dbcenums.ShapeshiftForm.IsStance`, generated into
  `sim/core/dbcenums/forms_auto_gen.go`).
- `SpellEquippedItems` with the `ATTR_EX_3_REQ_MAIN_HAND` and `ATTR_EX_3_REQ_OFF_HAND` hand bits.
- The not-in-combat attribute bit (`ATTR_NOT_IN_COMBAT`, Charge's).
- `SpellTargetRestrictions`' `TargetCreatureType`.

For the caster's form `f`:

- An excluded form refuses.
- A form in the mask allows.
- In a shapeshift that is not a stance (Cat, Bear), a spell with a mask or the not-shapeshifted bit is refused.
- With no form or in a stance (the warrior's, Moonkin, Tree), a spell with a mask is refused unless it is castable in
  caster form.

A required caster aura must then be active on the caster, matched by `ActionID.SpellID`.

The equipment is read as the spell is cast, so it follows item swaps. A weapon row (item class 2) is
`CastRequirement.Weapon`, a `core.EquipRequirement`. Each hand that a hand bit names must hold a weapon its subclass
and inventory-type masks match. Spearing Strike 1310222 needs a melee weapon in the main hand and Mutilate a dagger in
both. A row with no hand bit is met by any weapon slot (Aimed Shot's bow, gun or crossbow in the ranged slot). An armor
row (item class 4) naming the shield subclass is `CastRequirement.Shield`. A shield in the off hand meets it. A shield
is the only armor a castable spell asks for. A unit that is not a player meets neither, and a player with no weapon
meets no weapon requirement. A spell with the not-in-combat bit is refused from the start of the encounter on, so
Charge is a prepull action.

`TargetCreatureType` is a mask of creature types, bit `1 << (type - 1)`. `spelldata.MobTypes` turns it into
`proto.MobType`s. `CastRequirement.TargetMobTypes` holds them as bits `1 << proto.MobType`. The mask limits the cast
only when the spell's first effect targets `TARGET_UNIT_TARGET_ENEMY`, the enemy the spell is cast on. Chastise's 64
allows a Humanoid and Exorcism's 36 an Undead or a Demon. Elsewhere the mask names some other unit and the cast is not
limited:

- Bestial Wrath's Beast is the pet it lands on.
- Holy Wrath's Undead and Demon are the enemies its area hits, which the spell's effects pick themselves.

A target of unknown mob type is in no mask and is refused. A weapon swing checks no target. An item's or consumable's
area damage built in `sim/common/shared` (`calcMultiTargetDamage`) deals nothing to the enemies of its area outside the
mask. Stratholme Holy Water's 17291 burns only the Undead. An item's or enchant's damage proc rolls nothing on a
target outside its damage spell's mask, as Demonslaying's Smite Demon 13907 does on anything but a Demon.

`CastRequirement.NotUnderHigherRank` is set on a ranked spell whose only effect that does something is the periodic.
The periodic is an effect with a tick period, and a dummy or script effect does not count. While a higher rank of the
dot it applies is up from the same caster, the cast is refused. The dot is `Spell.Dot(target)`, which follows
RelatedDotSpell, else the caster's self periodic. [Auras and dots](auras-and-dots.md) sets this out. `Proc()` empties
the cast requirement, so a rank registered with it casts and only its `Dot.Apply` skips.

The class does nothing beyond reporting its form in `Unit.ShapeshiftForm` (the warrior's `setStance`, the druid's
`setForm`). A unit that sets `Unit.AutoUnshift` (the druid, to `ClearForm`) can cast a spell that its form refuses but
no form allows. It leaves the form first, once, after every other check has passed. That holds in a stance-type form
too: Healing Touch in Moonkin Form and Wrath in Tree of Life leave the form.

- If a class reads the store by hand, take `row.CastRequirement()`.
- If a hand-built spell has no row, state it by hand as a `core.CastRequirement` literal. A Battle
  Stance spell writes `Forms: dbcenums.FORM_BATTLE_STANCE.Mask()`, with `ExcludedForms`, `CasterForm` and the attribute
  bits beside it.
- A talent that swaps a spell on the action bar (`A_OVERRIDE_ACTIONBAR_SPELLS`) swaps its row too:
  Vanguard's Charge takes `chargeRank.OverriddenBy(spellData.Vanguard.Highest()).CastRequirement()`,
  which allows Defensive Stance.
- A form spell (subtext "Shapeshift") is a single-rank ladder like a warrior stance, so
  `spellData.CatForm` exists.

## Filing it in the APL picker

The APL cast-spell and aura pickers file an entry under its category (`Cooldowns`, `Consumables`,
`Talents`, ...), else under `Spell` or the top level. To file it in a submenu of its own, set `MenuGroup`
on the `core.SpellConfig` or `core.Aura` to a lowercase_underscore key. Add the label under
`rotation_tab.apl.submenus.<key>` in the locale and its schema. The group wins over the category and is
listed first. Nothing sets a group by default. A spell and its aura are filed apart. Set the group on
each, and on every rank of a ranked spell. The warrior's stances (`sim/warrior/stances.go`) are filed
under `Stances` this way.

A group can nest: keys joined by dots form a path, so `spell.cat.stealth` files a spell under
`Spell » Cat » Stealth`. The class orders its groups by full path in `Unit.MenuGroupOrder`, which the sim
sends in the unit's metadata. A group not listed there follows the listed ones. The druid files and
orders its feral spells and auras in `sim/druid/menu_groups.go`, and an aura with `HideFromAPL` set stays
out of the pickers altogether.

## The three shapes a registration takes

1. **The row, plus what the game files do not state.** `sim/warrior/pummel.go` and `sim/warrior/slam.go`: the
   resolver, then the cast condition and `ApplyEffects`.
2. **The row, then an override of one of its fields.** Because the game files state no threat coefficient,
   `sim/warrior/hamstring.go` pins the threat multiplier as a named constant with its measurement. Write the override
   after the call, on its own line, with the reason beside it.
3. **A hand-written `core.SpellConfig` reading the row's values.** The Sweeping Strikes hit spell in
   `sim/warrior/talents_arms.go` is a spell the sim registers and the store does not carry. So it is built by hand
   out of the parent's numbers.

## When not to take a default

- **A dot the game files keep on an `A_PERIODIC_DUMMY` stays hand-written.** `PeriodicEffect()` does not
  answer a dummy. Deep Wounds' dummy states a spell power coefficient of 1 that `DotConfig` would
  put on a weapon-damage tick. Its spell config still resolves. Only the dot is written by hand
  (`sim/warrior/talents_arms.go`).
- **A sub-spell whose casts the sim reports does not take `Proc()`.** The option marks the spell
  passive and empties its cast, cooldown and cost. The metrics aggregator counts no cast for a
  passive spell. The cases:
    - Blood Craze's heal takes `Proc()` on its own row, `BloodCrazeTriggered` (`sim/warrior/talents_fury.go`).
    - Whirlwind's off-hand strike takes the option on the Whirlwind row itself, with `Melee(ProcMaskMeleeOHSpecial)`,
      `Proc()` and `Tag(2)`. That lets a spell with a cast time and a cooldown of its own lend its row to a sub-spell
      that has neither. Only `ApplyEffects` is written by hand (`sim/warrior/whirlwind.go`).
    - Deep Wounds (`sim/warrior/talents_arms.go`) and Retaliation's counterattack (`sim/warrior/retaliation.go`) instead
      name the flags they need by hand. The bleed takes `SpellFlagNoOnCastComplete` with `SpellFlagIgnoreResists` and
      `SpellFlagProc`, and the counterattack takes `SpellFlagMeleeMetrics`.
- **A sim-only copy of a spell carries the parent's `ClassFlags`.** Sweeping Strikes' hit spell and its
  normalized-attack copy (`sim/warrior/talents_arms.go`) have no row of their own. Without the
  parent's family mask, the talents that name Sweeping Strikes would not reach them.
