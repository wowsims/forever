# Procs

The game files' proc chance column is not always a chance. So the generator bakes what the tooltip says
about it into the row as a `ProcChanceSource`. The four shapes:

|                     |                                                                                                                                                                                                                                                                                                         |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ProcChanceColumn`  | the tooltip renders `$h%`, so `SpellAuraOptions.ProcChance` is the roll                                                                                                                                                                                                                                 |
| `ProcChanceEffectN` | the tooltip renders `$mN%`: the value of the effect at position `ProcChanceEffect` is the roll                                                                                                                                                                                                          |
| `ProcChanceAlways`  | the column reads 100 or 101 and the trigger clause states no chance at all, so the aura fires whenever its own condition is met                                                                                                                                                                         |
| `ProcChancePPM`     | the spell names a `SpellProcsPerMinute` rate, which becomes `RPPM`; or the game files state no chance anywhere, or a 100/101 column sits beside a trigger clause saying the effect only sometimes happens ("Chance to strike your ranged target"), so the rate has to come from an override into `RPPM` |

Code that reads `ProcChance` directly has the bug `ProcChanceSource` exists to prevent. In the game
files, 100 and 101 are the "fires on its own condition" sentinel at least as often as they are a certainty.

```go
trigger := spelldata.ProcTrigger(&shaman.Character, spellData.ElementalDevastation.Rank(shaman.Talents.ElementalDevastation),
	core.ActivateAura(critAura))
trigger.Name = "Elemental Devastation - Trigger"
shaman.MakeProcTriggerAura(trigger)
```

`core.ActivateAura(aura)`, `core.CastAtTarget(spell)`, `core.CastOnSelf(spell)` and `core.CastAtAttacker(spell)` are the
one-line handlers (`sim/core/aura_helpers.go`). They bind the aura or spell when the trigger is built, so register it
first. If a field is set after that, keep a closure, as Bloodthrill does (`sim/warrior/talents_arms.go`).

`spelldata.ProcTrigger(character, row, handler, opts...)` fills the listener the row describes. It sets:

- the name and action id
- the `Callback`, `ProcMask`, `Outcome` and `RequireDamageDealt` the decoder reads out of `ProcTypeMask`
- the ICD, `CanProcFromProcs` and `ClassSpellsOnly`, from the attributes
- the class mask the proc effect names
- the rate the source above points at

A spell that is a weapon proc aura also excludes the hits of spells flagged Suppress Weapon Procs.

A melee spell that fires on every main-hand hit needs damage dealt, as other melee procs do. Iceblade Hacker, Warblade
of Caer Darrow and Dreadfrost Saber miss a landed special that deals no damage, such as Sunder Armor or Execute's
cast attack. Iceblade Hacker and Dreadfrost Saber are counted (EV-0195, EV-0272), and the owner ruled Warblade of Caer
Darrow the same (2026-12-09).

The trigger carries the class flags of the spell that procs as `ProcSpellClassFlags`. Those flags are
what a `SPELLMOD_CHANCE_OF_SUCCESS` names. Its class mask reaches the proc auras and the poison spells
themselves, not the spells that feed them. Improved Poisons 14113 names Instant Poison 8680, so
the temporary enchant's trigger built from 8680 rolls 20% plus 10 points. A trigger built by
`spelldata.ProcTrigger` draws once per hit. With a manager, it rolls the manager's chance for the
hit's proc mask, and a mask the manager does not hear fails without a draw. Without one, it rolls the
chance it states, and a stated 1 draws nothing. The unit's active `SpellMod_ProcChance_Flat` and
`SpellMod_ProcChance_Pct` mods apply to whichever chance that is: the flat points first, then the
percentage on the sum. The mods reach only a trigger that states `ProcSpellClassFlags`, never a spell,
and `spelldata.ProcTrigger` fills those flags from the row. A trigger built by hand reaches no talent
unless it sets them itself, as Judgement of Light does from its row. When a class ports its poisons or
another talented proc, build it with `spelldata.ProcTrigger`. If you also add the talent's chance by hand, it
counts twice.

The mods counted are the caster's wherever the trigger sits. `spelldata.ProcTrigger` sets `Caster`
to the character it is built for. A trigger on the target names its caster. The paladin's
Judgement of Light passes the paladin, and Improved Judgement of Light 23564 raises the heal's
50%. A pet's trigger counts its owner's mods with its own, so a hunter talent parsed onto the hunter
reaches the pet. Frenzy 19621 names the proc of Tamed Pet Passive 20784, a row the store does not
hold. So the pet's trigger sets `ProcSpellClassFlags` from the talent's effect mask. Every proc chance
row attaches.

A `SPELLMOD_PROC_COOLDOWN` names its procs the same way and parses to `SpellMod_ProcCooldown_Pct`,
which scales the ICD a proc starts. Moonkin Form 24858 takes Omen of Clarity 16864's
10 s to 5 s while the form is up. The length is read each time a proc starts the cooldown, so one
already running keeps its length.

|                        |                                                                                                                                                                                                                                          |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `PPM(n)`               | a rate the game files do not carry. It clears the chance and binds a manager to the trigger's proc mask, so an option that narrows the mask has to come first                                                                            |
| `Chance(f)`            | a rate the caller states outright, manager included                                                                                                                                                                                      |
| `ChanceFrom(e)`        | the chance an effect states, for a `$mN` the generator could not resolve                                                                                                                                                                 |
| `WeaponProc()`         | the listener of a chance-on-hit effect or combat enchant: every landed weapon hit, the weapon deciding which                                                                                                                             |
| `ZeroDamageLandings()` | a landed hit that deals no damage rolls the proc, for an item whose logs show it on a mask the decoder makes need damage. A melee or ranged hit that deals no damage as part of another cast, Execute's cast attack, still rolls nothing |
| `SpentByAnyResult()`   | for `AttachChargeSpender`: the first cast result uses the charge, a miss, dodge or parry included                                                                                                                                        |
| `ItemProcChance(s)`    | an item or enchant proc rolls the column where it contradicts the effect's chance (Uther's Light 8397)                                                                                                                                   |

A trigger's procs per minute on weapon hits, from the row or from `PPM(n)`, roll through `NewLegacyPPMManager`. Under
Seal of the Crusader or Juju Flurry, each faster white swing has that much less of the chance, 1/1.4 under the seal.
Specials keep the full chance, and so do chance-on-hit weapon procs and weapon enchants on every hit (EV-0062). Holy
Strike is the one special measured. Omen of Clarity rolls its own rate and takes the same cut.

If a trigger ends with neither a chance nor a manager, it panics and names the spell. A spell with
no stated rate never means a listener that fires on every qualifying hit. A procs-per-minute rate with
no proc mask to measure it on panics for the same reason. On a weapon proc, the weapon decides which
hits count.

## The decoder and the tooltip hints

`core.DecodeProcTypeMask(row.ProcFlags, row.ProcHint)` turns the game files' two proc words into a
`Callback`, a `ProcMask`, an `Outcome` and `RequireDamageDealt`. It names the bits it does not model
in `Unsupported`. `RequireDamageDealt` defaults to **true**, and a listener that fires on a dodge, a
parry, a miss or a block needs it false. Where the tooltip named that outcome, the row carries
`ProcHintOutcomeTaken` or `ProcHintBlocked` and the decoder has already cleared the flag. If a spell's
wording yielded no hint, as with the Battlegear of Wrath consume 23547, clear the flag by hand. Which
outcome it is stays the caller's, except the block, since no `ProcTypeMask` has a bit for any of them.

The melee swing bit (`PROC_FLAG_DEAL_MELEE_SWING`, 0x4) also sets `HearsCountedSwings`, which
`spelldata.ProcTrigger` copies onto the trigger. For a trigger with the field, a hit flagged
`SpellFlagCountsAsSwing` (a Windfury Totem hit) counts in two ways:

- The hit reaches a listener whose mask would not hear it as a main-hand auto attack.
- A procs-per-minute manager prices the hit on the main hand's speed (EV-0136).

`WeaponProc()` clears `HearsCountedSwings`, since a weapon proc hears the Windfury hit by its own rule. If your spell
hears swings but not the Windfury hit, clear the field by hand, as Unsealed Wrath does
(`sim/paladin/talents_retribution.go`). A `core.ProcTrigger` typed by hand hears the Windfury hit only if it sets the
field, as Reckoning's swing trigger does.

The mask states which hits reach the listener. It cannot state the condition around them, so the
generator reads that off the tooltip into `core.ProcHint`:

|                        |                                                                                                                                                         |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ProcHintCastTrigger`  | the tooltip names the cast itself, which turns a mask of the spell bits alone into `OnCastComplete` with no outcome                                     |
| `ProcHintCrit`         | the tooltip names a critical strike, which sets `Outcome = OutcomeCrit` and keeps the listener on the hit rather than the cast                          |
| `ProcHintHeals`        | the trigger clause names healing or an unrestricted spell, which is the evidence that a helpful-spell bit carries a real trigger rather than a leftover |
| `ProcHintPureHeal`     | the trigger is healing only, so the damage callbacks come off; a mask naming no harmful spell keeps its melee and ranged hits                           |
| `ProcHintBlocked`      | the clause names the wearer blocking ("every time you block"), which clears `RequireDamageDealt` and sets `Outcome = OutcomeBlock`                      |
| `ProcHintNamedAbility` | the clause names one ability ("your Shock spells"), which no proc mask can state                                                                        |
| `ProcHintOutcomeTaken` | the clause names a resist, a dodge or a parry taken, an outcome the mask has no bit for, which clears `RequireDamageDealt`                              |

The decode does not model the last two shapes. It reads past them. A trigger is still built for them,
and for the bits the decoder names as unsupported. Such a listener hears fewer hits than the game files
state, and that narrower listener is deliberate.

A mask of the harmful-spell bit alone (0x10000, or 0x11000 with the damage-class-none bit) decodes to the landing:
`CallbackOnSpellHitDealt`, `ProcMaskSpellDamage` and `OutcomeLanded`. Libram of Divinity and Searing Dagger proc at
the landing and almost never off a miss or a resist (EV-0094, EV-0328). The rules that follow:

- A missed or resisted spell rolls nothing.
- A debuff that lands for no damage rolls, unless the tooltip names damaging spells (`ProcHintDamage`). Libram of
  Divinity rolls on a Judgement that lands as a debuff alone (EV-0094). The roll is Judgement 20271's own, one under
  every seal counted, and the seal's judgement gives none. Searing Dagger, whose tooltip names no damage, almost never
  does (EV-0328). Spire of Hakkar and Prism of Duality roll nothing on one unless its spell deals damage over time
  (`damagingSpells`, EV-0321, EV-0297).
- An area spell rolls once for each enemy it lands on, unless the trigger's ICD stops the rest (EV-0297). Searing
  Dagger sears once for an area cast, yet twice for two casts landing within its 10 ms ICD, so no ICD explains its
  once per cast (EV-0328).
- `ProcHintCastTrigger` keeps such a mask on the cast.
- Missile Barrage is the measured exception: the talent rolls at the cast, a bolt that misses included, so it stays on
  the cast (EV-0330). Stormcaller's Garb's 3-piece and Netherwind Regalia's 8-piece stay on the cast with no data.

Two bits name a death:

- `PROC_FLAG_KILL` (word 0, 0x2) decodes to `CallbackOnKill`: the owner's side landed the killing blow, which the kill
  roll in `Target.Die` decides.
- `PROC_FLAG_2_TARGET_DIES` (word 1, 0x1) decodes to `CallbackOnTargetDies`: an enemy died, with no roll.

In game the two are separate
events, so a spell carrying both fires twice on a credited kill unless its ICD stops the second. The one
such spell in the game files is Lunar Idol 419288, on an item Forever does not ship. `PROC_FLAG_DEATH`, the wearer
dying, stays unsupported.

`PROC_FLAG_2_CAST_SUCCESSFUL` (word 1, 0x4) decodes to `CallbackOnCastComplete` with no outcome and no
damage requirement: the cast itself is the trigger, whatever it lands on. Rotmender's Raiment's 1321560
is that shape.

A death listener gets a nil spell and a result whose `Target` is the dying enemy. So every condition and
handler a death can reach checks the spell before reading it. `Die` runs the listeners before it disables
the target, but a handler without `TriggerImmediately` runs one `SpellBatchWindow` later, when the dead
target's auras have expired. When a spell asks for an aura on the dying target ("an enemy afflicted by your
Vampiric Embrace dies"), it checks the aura in `ExtraCondition`. That condition runs inside `Die`. A death can cast a
proc's damage or debuff. If the current target is up and is not the one dying, the cast goes to it. Otherwise it goes
to the next target still up. If none is left, it casts nothing (`procDamageTarget`). A rated trigger hears no
death. In game a death rolls the spell's plain chance, which a rated spell leaves at 0. So
`spelldata.ProcTrigger` drops the death callbacks wherever it ends with a procs-per-minute manager, the
spell's or the caller's. A rated spell that hears deaths alone is refused by `ItemProcUnsupportedWithRate`.

A class mask naming **another class's** family is dropped. An item every class can wear states the
filter of the one class it was written for. On anyone else that mask matches nothing, so obeying it
would silence the listener instead of narrowing it. The empty mask, and a family the game files state
for no class, carry no evidence and are left alone.

## The shapes, as the warrior reads them

- **Enrage** (`sim/warrior/talents_fury.go`) is the column: its tooltip renders `$h%`, so the 30 in
  the column is a real roll on damage taken. Only the trigger's name is the caller's, because the
  driver and the buff share one.
- **Shield Specialization** (`sim/warrior/talents_protection.go`) is the effect ladder: the column
  reads 100 and the roll is effect 2. Its tooltip names the block, which the row carries as
  `ProcHintBlocked`.
- **Flurry** (`sim/warrior/talents_fury.go`) is the no-roll shape: the talent states "always" and the
  crit is the condition. The buff spell supplies the duration and the three charges through
  `AuraConfig`. The haste comes off the talent's ladder. The mask stays the caller's, because the
  talent's reaches ranged and spell hits while the tooltip says melee. Where the game files and the tooltip
  disagree on a number, the decision is written at the call site. Here the two disagree on 12966's flat 30 against
  the ladder's 25 at five points.
- **Lightning Shield** 324 is the same no-roll shape on a spell nothing ports yet. It has 100 in the column,
  three charges and a 3.5 second ICD. Its damage spell is reachable only as a tooltip
  reference, while its effect triggers the dispatcher every rank shares.

## Item and enchant procs

An item, enchant or set proc is registered from two spell ids and a shape:

```go
shared.NewSpellDataDamageProc(shared.SpellDataProc{TriggerSpellID: 7711, BuffSpellID: 7712},
	[]shared.ItemVariant{
		{ItemID: 17111, ItemName: "Blazefury Medallion"},
	})
```

`NewSpellDataProc` is the same for a proc whose buff is an aura. `NewSpellDataHealProc`,
`NewSpellDataAbsorbProc`, `NewSpellDataDebuffProc` and `NewSpellDataExtraAttackProc` are the heal,
absorb, debuff and extra-attack shapes. The trigger spell supplies what the
listener hears, how often it fires and its ICD. The buff spell supplies how long the buff
lasts and how it stacks. Only the stats come from the item's effect entry, where the sim's item level
scaling lives. `IsWeaponProc` states the one shape the game files do not describe. The game
casts a chance-on-hit effect off the weapon's hit without consulting a proc mask. There the 100/101
sentinel is never a rate.

These abilities reach equip procs and no chance-on-hit effect or combat enchant:

- An ability that requires a shield (Shield Slam, Shield Bash).
- An ability with magic DefenseType (Thunder Clap).
- An ability with no DefenseType (Sweeping Strikes' copied hit 12723).

Auto attacks are exempt, so a wand's shots still cast chance-on-hit effects and combat enchants.

The damage shape also takes a spell that deals its damage through `E_HEALTH_LEECH`. The hit rolls the
table of the spell's defense type and takes armor or resistance like any other. The wearer gains the
effect's `Amplitude` share of the damage dealt as health. Maw of Min'loth's Fatal Bite 1295065 drains
the attacker for 40 Physical on the melee table.

Where the trigger spell states no ICD, the damage shape (`applySpellDataDamageProc`) gives its listener the
`RecoveryTime` of the spell it casts as the ICD. The spell cannot be cast again while it runs, so no hit that lands
inside that time casts it. Toofbreaker 286430's Toofbreak 1320269 states 100 ms. So Toofbreak brings no second strike.
It rolls on no Windfury Totem hit or ability that lands with the swing that cast it (EV-0145). A spell that deals its
damage as an `A_PROC_TRIGGER_DAMAGE` aura casts nothing and takes none: the shield spikes state 5 s and answer every
block.

A weapon's debuff or aura proc can have a spell on the melee or ranged hit table. The proc then casts that spell as a
strike that deals no damage (`attachDebuffStrike`). The debuff goes on only where the strike's own roll lands,
and the strike is heard as a weapon's strike is (R-0040). Mutilator 12469's Lacerations 10370 and
Puncture Armor 17315 are the cases. A spell on the magic table or on none goes on with the proc. The
wearer's and the pets' auras of an aura proc go up whatever the strike rolls.

If a damage spell also states an `E_ENERGIZE` on its caster, every proc puts that gain into the wearer's mana, rage
or energy (`withProcEnergize`). This happens whether the damage lands or not, because the gain's target is the
caster. Engulfing Shadows 27860 deals 112 Shadow and restores 104 mana.

If a damage spell also states an `E_SCHOOL_DAMAGE` on its caster, every proc deals that damage to the wearer too
(`withCasterDamage`). Thorncursed Grips 274159's Thorncurse 1293333 deals 2 Nature to the target and 2 to the wearer
(EV-0322).

If a rate is priced on something neither the item's entry nor the trigger spell states, set it in `SpellDataProc.Rate`.
That field replaces the rate those give and may reshape the listener. Blade of Eternal Darkness 17780 is the case
(`castTimePPM` in `sim/common/forever/items_weapons.go`). Each landed harmful spell rolls 21978's procs per minute, and
that includes a spell that deals no damage. The roll uses the cast time of the cast that launched the spell, at least
1.5 s. The time is read where the cast deals the hit's result, so a missile keeps it after the next cast starts. An area
channel's cast makes a landing on each enemy (`spelldata.RegisterAreaCastLanding`, which sets
`SpellFlagAreaCastLanding`). That landing is priced on 1 s, as Moonshadow Stave's rolls on Hurricane read (EV-0115). A
manager on the main hand's speed would price every hit on the 1.5 s dagger. Lord Sakrasis' Scepter 5028, whose spell
hears no swing, takes the same pricing. If a proc hears weapon hits and spell hits, it takes
`NewLegacyPPMManagerWithCastTimeSpells`, as Highborne Research Tablet 260205 and Scented Runewood Brooch 269741 do. That
manager prices weapon hits on their weapons. It prices spell hits on the cast time of the cast that dealt them, at least
1.5 s, for a caster who never swings too.

A set bonus proc whose spell hears melee swings and spell casts at procs per minute gets a listener for each
(`attachSetBonusProc` in `sim/common/shared/item_sets.go`). The swings roll the rate on their weapon's
speed, and a Windfury Totem hit rolls nothing (EV-0144). A cast rolls it once on the time it took, at least 1.5 s
(`shared.SpellCastPPMTrigger`). A spell's hit or a heal's landing rolls nothing. The casts that roll are those of a
damaging or healing spell. Every other cast whose spell costs mana and is no melee or ranged ability rolls too: a seal,
a totem, the paladin's Judgement. Any other cast rolls nothing, such as one that costs nothing or only rage or
energy. Lightforge Armor's Crusader's Wrath 450625 and The Elements' The Furious Storm 450626 are the
cases. Wildheart Raiment's 450608 is written by hand (`wildheartEnergize`), since each of its listeners
restores a different bar (EV-0144). `shared.RollCastTimePPM`
is the price both this listener and `castTimePPM` roll.

Put what a generated damage proc does beyond the spell the generator builds from its row into `shared.DamageProcExtras`.
Key it by item id and register it from `init` in `sim/common/forever`. Examples are a delayed second hit, an execute
bonus, a shield on the wearer and a stun cast beside the strike. Sul'thraze the Lasher 9372, Pendulum of Doom 9425,
Flame Wrath 11809, Gahz'rilla Fang 9467 and The Chief's Enforcer 9477 each have such extras. The item stays generated,
so the generator keeps listing its other effects no code simulates. A hand-written registration on the id would hide
them, since it turns every generated effect of the item off. A stun that is an effect of the damage spell itself needs
no extra. The generated spell stuns each enemy its hit lands on. A stun-immune enemy refuses the stun. It takes the
damage unless the spell's mechanic is stun (EV-0088, EV-0279). The variant's `ItemName` is the listener's name. In a test
run each roll label draws its own random stream. So renaming the `ItemName` moves the item's `AllItems` rows even where
nothing else changed.

Put what a generated proc changes on its listener into `shared.ProcTriggerExtras` under the item id the same way.
Felstriker 12590 sets `TriggerImmediately` there. So its buff covers the Windfury Totem hit of the hit that procs it
(EV-0225). It covers the other hits queued after the procing hit in that instant too. `shared.ProcBuffDurationExtras`
lengthens such a buff by item id. Felstriker's lasts one spell batch window past its 3 s, an owner ruling (EV-0225).

An effect entry carries flat stats only. So a buff the game files state as a percentage of a stat
(`A_MOD_PERCENT_STAT`, misc the stat index, -1 all five) has none. The generator routes such a buff as auras.
`NewSpellDataAuraProc` parses the buff spell. The buff spell's multiplier works through a dynamic stat dependency
and reports what it adds and removes to the temporary stats listeners. Insight 8216's 1299796 doubles
Spirit for 10 s. The aura proc registers the wearer's buff with the item swap, so an enchant's buff
drops with its weapon or shield. Where the buff moves stats, it also registers with the stat-proc APL
values. The game files have no item proc of this shape. `ParseStatic` reads the same aura as a multiplier applied
once, which reports nothing.

An enchant's procs are read one per slot of its `SpellItemEnchantment` row. A slot counts when it casts a combat spell
(Effect 1) or hangs an equip aura off a hit (Effect 3). At most one of them registers. Where the game
files state a combat spell's chance, it sits on the enchantment in `EffectPointsMin` (Fiery Blaze's
15), not on the spell. The store writes it onto the spell's row as its `ProcChance` column, noted
beside the row. Every
enchantment casting one spell states the same chance for it. The generator stops on one that does
not. The chance is rolled on the hits of the enchanted weapon only
(`shared.statedWeaponProcChance`). An equip aura's own description is empty, so the store reads
the description of the spell granting the enchant in its place.

From that description the store takes what no proc mask can state:

- the named ability, outcome-taken, attack-dodged and attack-parried hints
- whether its 100 is a sentinel ("often", "sometimes", "a chance to"), which makes it `ProcChancePPM`

The grant's cast, crit and heal wording is left alone, because the aura's own mask says which hits feed it.
A combat spell and an aura applying the same spell (Crusader) register once, as the combat spell.

`spelldata.ItemProcUnsupportedWithRate(trigger, isWeaponProc, itemPPM)` is the one place that decides
whether the rows say enough. `itemPPM` is the rate a weapon's item effect states, 0 where it states
none. The generator calls it when it writes the item files, the audit calls it and a test pins it. A
proc the generator emits is therefore one the sim can build, and a proc it comments out carries the
reason in the comment. `tools/database/unsupported_procs.txt` is the audit's census of every proc an
item, enchant or set can reach and what the rows refuse. `sim/common/forever/registered_effects.txt`
lists the item and enchant effects that do register. Neither is tracked. Each is a local baseline its
test writes on the first run and then compares against, naming every line that moved.
