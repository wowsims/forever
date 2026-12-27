---
name: wowsims-core-mechanics
description: "Use when WoWSims Forever Go code depends on what sim/core does around a spell that its row cannot show: the order of applyEffects, OnCastComplete and proc handlers (TriggerImmediately, SpellBatchWindow), costs, miss refunds, combo points and charges, how damage scales, how many targets an area hits, what CastRequirement refuses, registration hooks, whose auras a tag reads, the ActionID tag of a weapon hand's copy, aura lifetimes, exclusive categories, hit tables, resists, dot tick outcomes, pets, rage and threat, target death and the target lifecycle, per-target execute phases, encounter plans, and proto field rules. Use it too when asked whether the sim models something (a racial, crit damage, resists, rage, stat scaling), when a handler sees or misses the cast that procced it, a refund goes wrong, another caster's dot counts, a registration panics, or a new proto bool reads false in saved settings. Reading a row is wowsims-spell-store; building an ability or aura is wowsims-abilities-auras; proc triggers are wowsims-procs; the pick at a cast end is wowsims-apl; runtime proofs are wowsims-testing; the map is wowsims-spells."
---

# wowsims-core-mechanics

The game files say what a spell is. `sim/core` decides when its effects run, what the cast uses, which targets it
reaches and whose state it reads. So a spell that matches the game files can still be wrong here. The rule this
skill exists for: prove a claim about core's timing (an order, a use, a refund) at runtime, never by reading the
call order alone. The rulings the code follows are in `references/rulings.md`. Text here follows `wowsims-conventions`.

## Where things live

| Path                            | What it is                                                                   |
| ------------------------------- | ---------------------------------------------------------------------------- |
| `sim/core/cast.go`              | the cast: its checks, cost, GCD and cast time, then the effects              |
| `sim/core/spell.go`             | `RegisterSpell`, `CanCast`, `CanCompleteCast`, `applyEffects`, crit damage   |
| `sim/core/aura.go`              | aura registration and lifetime, tags, `NewAllyAuraArray`                     |
| `sim/core/aura_helpers.go`      | `core.ProcTrigger` and its deferral, `MakePermanent`                         |
| `sim/core/dot.go`               | `Dot.Apply`, ticks and refreshes                                             |
| `sim/core/spell_outcome.go`     | the outcome functions: hit, crit, block and the tick outcomes                |
| `sim/core/spell_result.go`      | `SpellChanceToMiss`, crit suppression, `DealCastResult`                      |
| `sim/core/spell_resistances.go` | partial resists and binary spells                                            |
| `sim/core/target.go`            | `NewAttackTable`: level difference, spell miss; `sim/core/attack.go` weapons |
| `sim/core/exclusive_effect.go`  | exclusive categories and effects                                             |
| `sim/core/energy.go`            | energy and combo points; `sim/core/rage.go` and `sim/core/mana.go` likewise  |
| `sim/core/pet.go`               | pets: enable and disable, stat inheritance, start distance                   |

| You are…                                                                     | Open                                                                        |
| ---------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| asking what the rotation sees at a hardcast end                              | `docs/rotation.md`, then `wowsims-apl`                                      |
| deciding a hit, roll, regen, OOM or pet rule the game files leave open       | `references/rulings.md`                                                     |
| chasing a trap: an item swap, weapon reach, `GainHealth`, pets, a proto bool | `references/traps.md`                                                       |
| looking for the review case behind a section below                           | `.github/skills/wowsims-review/references/defects.md`, the matching section |

## Cast order

- **`applyEffects` runs before `OnCastComplete`** (`cast.go`): `OnApplyEffects`, then the spell's `ApplyEffects`.
- **A proc handler runs inside `applyEffects` only with `TriggerImmediately`.** Without it, it is a pending action one
  `SpellBatchWindow` (10 ms) later (`aura_helpers.go`), after `OnCastComplete`. That is how `spelldata.ProcTrigger`
  builds one. A stepped test needs `sim.Step()` to see it fire.
- **`sim.RunAfterCurrentEvent` from a deferred handler runs after the other deferred handlers of that instant.**
  Same-time, same-priority pending actions run in queue order (`AddPendingAction`). Vengeance's stack uses it.
- **`CallbackOnCastComplete` carries no result**, so `Outcome` and `RequireDamageDealt` are never read and no manager
  rolls (`aura_helpers.go`). A proc off the cast's hit roll uses `CallbackOnCastResult` (`spell_result.go`). Prove an
  order at runtime: `wowsims-testing` `## Proving a claim at runtime`.
- **A cast restarts the melee swing timer only where its spell says so** (EV-0334): `KeepsCombatTimers` and
  `InstantResetsCombatTimers` in `sim/core/spelldata/attributes.go` set the two flags `cast.go` reads. The main hand
  waits a full swing, the off hand half of one. A hand-built `SpellConfig` restarts it on a hardcast and never on an
  instant, unless it sets the flags itself.
- **A walking unit starts no hardcast and no channel, and only instants go off** (`needsStandingStill` in
  `sim/core/spell.go`). The rotation goes on to its other lines and looks every reaction time, so the cast starts
  within one of the walk's end. A plan's move waits for a running hardcast and ends a running channel with no further
  tick (`registerMovementAction` in `sim/core/movement.go`). The rotation's Move and Move Duration wait for both. A
  channel whose `ChannelInterrupt` leaves out moving starts and goes on during a walk (`ChannelsWhileMoving` in
  `sim/core/spelldata/attributes.go`).

## What a cast uses

- **Core takes the cost at the cast, and a refund is the spell's own call.** `spell.IssueRefund(sim)` gives back the
  cost's `Refund` share. A mana cost refunds nothing (`mana.go`). `SpellConfig` sets the share from the row's
  `MissRefund()` (0.8 where the spell flags Discount Power On Miss). That is the default unless verified
  spell-specific behaviour differs.
- **Combo points are not part of the cost.** The spell uses them through `SpendComboPoints` (`energy.go`), each
  resource on its own. A failed Ferocious Bite gets 80% of its base cost back and keeps its points and its extra
  energy. The points sit on one unit. A gain on another unit drops them (booked as a loss on the gain's metrics), and a
  target swap alone keeps them. Finishers and Current Combo Points read the points on their cast or given target.
- **A one-charge buff is used by the cast it modifies.** The spender is `wowsims-procs`. A spell's own charges
  (`MaxCharges`) are used by `ConsumeCharge` and refuse the cast at zero.

## What scales

- **A flat weapon bonus is added before the weapon percent multiplies it** (`WeaponStrike` in `sim/core/spelldata/`).
- **`PointsPerResource` is the amount per combo point** (a parsed stat takes it at full points). A tick that should
  scale with stacks or combo points reads them.
- **A damage spell's low rank takes no level penalty on its spell power coefficient at level 60** (EV-0246). So a class
  registers a rank with the coefficient its spell states. Only the priest heals scale theirs down by the rank's
  MaxLevel (`downrankMultiplier` in `sim/priest/priest.go`, EV-0243).
- **Crit damage** is `(base × CritMultiplierPct × CritDamageMultiplier × table − 1) × (CritMultiplierAdditive + 1) + 1`
  (`spell.go`). The base is 1.5 for the magic DefenseType and 2.0 for melee and ranged. A spell with none panics on a
  crit, except on `OutcomeBaseSpellCrit`, which crits on a base of 2.0 (EV-0324), and on
  `OutcomeTickBaseSpellCrit`, a tick's outcome, which crits on 1.5 (EV-0326).
- **The versus tag on a damage line names the stats the hit's damage read against the mob type** (`versusLogTag` in
  `sim/core/attack_table_helpers.go`).
    - `MeleeAttackPower`, `RangedAttackPower` and `BonusDamage` mark each versus stat they read on the spell. Each
      result takes the marks made since the spell's last result. So a single-target spell or an item declares nothing,
      and a second hit in one cast names only its own reads.
    - Some area or cleave hits read attack power once, on the first target, in their base damage. Such a hit passes the
      stat and the damage a point of it adds (`core.StatRead`) to `CalcCleaveDamageReading` or
      `CalcAoeDamageReading`. Each target's
      hit then takes its own versus share of the stat. Its tag names the stat only when that share is not 0 (Whirlwind,
      Thunder Clap, Cleave, Multi-Shot, Ravager's Bladestorm). The weapon helpers' `PerAttackPower` forms
      (`sim/core/attack.go`) and a spell's `WeaponPercent` give the damage per point.
    - The other area and cleave iterations (`CalcAoeDamage`, `CalcCleaveDamage` and their deal and periodic forms) hand
      the marks read before them to every target's result.
    - The attack power a target grants its attackers (`BonusAttackPower`, and `BonusRangedAttackPower` from Hunter's
      Mark) still comes from the first target alone.
    - A formula that adds a versus stat by hand reads it through `spell.VersusStat` (Seal of Command), not the attack
      table.
    - A read outside the damage stays off the tag: threat's attack power share, an expected-damage value, and a read
      before the cast or tick.
    - An item's versus bonus is named by the item when its spell is parsed with `spelldata.ForItem`.
- **Spell power read by hand takes no spell damage against the target's creature type.** `BonusDamage`, which a spell's
  or dot's `BonusCoefficient` adds, takes it. `MeleeAttackPower(target)` and `RangedAttackPower(target)` take the
  attack power. `spell.SpellDamage(target)` leaves it out. If a formula multiplies `spell.SpellDamage(target)` itself,
  add `coefficient * spell.VersusStat(target, stats.SpellDamage)` where the logs show the spell takes it (Seal of
  Command). Leave it out where they show it does not (Holy Strike and Seal of Fury, EV-0143, EV-0189). A damage shield
  sets `SpellFlagIgnoreTargetSchoolBonus` (EV-0141). A totem's attack sets `SpellFlagNoDamageVersus`, which drops the
  aura 168 multiplier.
- **The versus tag names every versus effect and nothing else**, so a versus effect coded by hand goes through a
  tracked helper, never a bare check of `MobType` or `CreatureFamily`.
    - Stats, damage and crit damage against a mob type go through `AddMobTypeBonusStats`, `AttachMobTypeBonusStats`,
      `MultiplyDamageVersus` or `MultiplyCritDamageVersus` ("+81 AttackPower", "x1.05", "x1.5 crit").
    - Crit chance against one target goes through `AddCritChanceVersus` ("+10% crit chance").
    - A factor on base damage is `SpellConfig.VersusBonus` ("x2 base").
    - A spell cast by a proc that fires only, or more often, against some targets sets `VersusProc` ("x3 proc chance",
      "proc only").
    - The header names the target's family when an entry matched it by its family.
    - A versus factor on something other than damage, such as a stun's duration or a restore, gets no tag. A cast
      allowed only on some targets gets none either.
    - A `core.VersusTargets` (`Matches`, `AnyIn`) names which targets an effect covers. A spell's
      `TargetCreatureTypes()` and a mask's `spelldata.TargetCreatures` return one. `shared.OnlyAgainst` takes one for a
      proc that fires only on hits against them.
    - A target of a creature family and no mob type of its own counts as the family's mob type in every versus check.
      `NewTarget` reads `creatureFamilyMobTypes` in `sim/core/versus.go`. `gen_db -gen=go-to-ts` copies that map for the
      UI's `targetMobType` in `ui/sim/proto/target.ts`.
    - A source's factor goes through `character.RegisterVersus` or `shared.RegisterVersus` with its `VersusEffectKind`
      (`Damage`, `Restore`, `ProcChance`, `CritChance`, `Duration`). A proc against the targets alone goes through
      `RegisterVersusProc` (`ProcOnly`). Both list it on the stats sheet.
    - A buff's stats against mob types are listed through `Aura.RegisterVersusStats` as `VersusEffectKindStats` ("+35
      Spell Damage while active"). That covers stats attached with `AttachMobTypeBonusStats` or parsed onto an aura that
      expires. A permanent aura's, or one the build phase turns on, show in the sheet's own versus stats instead.
    - Each helper takes the `ActionID` the bonus is credited to. Use the item for an item's stats and spells. Use the
      spell for an enchant with no item, a set bonus, a talent or a racial. The stats sheet's Versus bonuses group shows
      one row per credited source.
    - An item's factor is listed only while the item is worn, and in its gear chip's tooltip. An enchant's or a set
      bonus's is listed only while the worn gear gives it. So one only the item swap set holds is left out
      (`registerSwapOnly`).
- **An area factor goes through `character.RegisterArea`** (`sim/core/area.go`) with a `core.AreaBonus` (the
  `AreaTargets` and the factor) and a `VersusEffectKind` (`Effect` for stats, regeneration or a heal). The areas are
  fixed for the run, so it returns the factor in the encounter and 1 outside its areas. It lists the factor on the
  stats sheet under its area in every encounter. A spell's `overrides.AreaBonuses` entry reads as
  `spelldata.Spell.AreaBonus()`. A rule on top of the factor stays at its site (Everlook Delivery Bot's halved counts
  rounded down, listed as `HitsNeeded`). A flat amount in the areas goes through `character.RegisterAreaAmount`. It
  lists the amount and returns whether the encounter is in them (Krol'dok Battlegear's `FlatHeal`). A check with
  nothing to list is `AreaTargets.In` or `Encounter.InArea`.
    - Day, night, water and the seasons are `AreaType` values too, so all of the above reads them. The encounter keeps
      them in fields of their own (`time_of_day`, `season`, `in_water`), since a new zone replaces `area_types`.
      `NewEncounter` adds them to the set `InArea` reads.
    - If an area casts another damage spell, list each area's damage with `character.RegisterAreaDamage` (Bulwark of
      Lost Seasons).
- **Periodic physical damage meets the armor its attributes name, most item bleeds aside** (EV-0194).
  `SpellConfig` reads the attributes.
    - A spell that sets Attributes[6] 0x200000 meets none (Garrote, Rip, the warrior's Rend).
    - A spell that sets only Attributes[0] 0x40000 meets a tenth of what armor penetration leaves
      (`SpellFlagTenthResistance`, the hunter's Lacerate).
    - A spell that sets neither meets the whole armor (`SpellFlagApplyArmorReduction`, Wound).
    - A bleed in no class family that sets only Attributes[0] 0x40000 ignores armor (Barman Shanker's and Gatorbite
      Axe's Rends, Devious Strike). The two `itemBleedsMeetingATenth` lists by id, Hameya's Slayer's Rend and Bloodmail,
      meet a tenth instead.
    - A periodic spell built by hand with no row ignores armor.
    - A periodic spell that pays out damage that already met armor (Death Mark, Lacerating Strikes) sets
      `SpellFlagIgnoreResists` (`sim/core/spell_resistances.go`).

## How many targets

- **An area effect reaches every enemy in it** (`Effect.HitsAnArea()`, `HitsACone()`, `HitsAroundTheCaster()` in
  `sim/core/spelldata/resolve_spell.go`). `MaxTargets` has no `SpellConfig` field: a caller that caps reads
  `s.MaxTargets`, and "up to $s3 targets" or `SPELLMOD_JUMP_TARGETS` is the total count.
- **An area limited to creature types skips the enemies outside them.** They take no roll (Holy Wrath, and Stratholme
  Holy Water's 17291 through `calcMultiTargetDamage` in `sim/common/shared/shared_utils.go`, EV-0231). They count
  toward neither a split, `MaxTargets` nor the AoE cap (R-0058). `spell.CalcDamageOnEach` rolls the damage on the
  enemies kept, and `core.AOECapMultiplierOf` gives the cap for their count.
- **An area with no `MaxTargets` takes the AoE cap** (R-0061, EV-0236). Past 20 enemies each takes 20 / enemies of
  the damage, spell power included, before its own crit and Spell Piercing rolls. `CalcAoeDamage` and the other
  `aoeIteration` helpers in `sim/core/spell_result.go` set it. If a spell loops over the targets itself, call
  `spell.CapAreaDamage(core.AOECapMultiplierOf(len(targets)))` before its hits and `spell.UncapAreaDamage()` after them.
  A caller of `spell.CalcDamageOnEach` does the same. A multiplier on the base damage argument would leave the power
  the coefficient adds uncapped.
- **An area hit reaches the enemies within its radius** (`sim/core/hit_area.go`). `spelldata.SpellConfig` fills
  `SpellConfig.Area` with a centre and a radius from the implicit targets of the damage effect, or of the first effect
  that has an area.
    - `HitAroundCaster` covers an area on the caster and a cone from it, `HitAroundTarget` an area on the cast's target and
      a chain. An enemy is in it if its spot is within the radius of the caster's or the target's.
    - An area around the target stays on the spot the target had at the cast, as Blizzard does when the boss walks off.
    - A spell or ranged chain jumps up to 12.5 yd from the enemy it struck last to the nearest one it has not struck
      (EV-0342). No jump distance in game files. `HitArea.Chain` marks it, and `resolve_spell.go` sets it from the spell's
      chain targets. A capped area lacks the mark: it takes every enemy from its one centre, in the encounter's order.
    - Cleave and the druid's Swipe set `core.CleaveArea`: after the main target in melee reach they take the enemies
      nearest to the caster, up to 8 yd from it (EV-0342).
    - Any other melee chain, as the pet's Swipe, reaches 5 yd from its caster and does not jump on. It takes the enemies
      in the encounter's order. In game the pet's Swipe takes those nearest to its target (EV-0342).
    - A melee area around the caster follows its radius too, as Whirlwind's 8 yd. A melee hit with no such area (Sweeping
      Strikes, Blade Flurry) reaches 5 yd from the caster, a pet's included.
    - Until the encounter spreads its enemies (`Encounter.spread`), all of them stand in one spot and every area reaches
      every one, from any distance.
    - `SPELLMOD_RADIUS` widens it, for a talent or set parsed with `ParseStatic` or `ParseEffects`: Arctic Reach, Holy
      Reach, Booming Voice, Netherwind Regalia. The mods are `SpellMod_Radius_Flat` and `SpellMod_Radius_Pct`. They skip
      a radius of 0, which reaches every enemy.
    - If a spell's range is the radius of its area around the caster, a radius mod moves its range too, in any encounter.
      Once the encounter spreads its enemies, a player casts it only while an enemy is in the area, the target or another
      (`castReaches` in `sim/core/spell.go`). The Spell In Range value reads the same rule.
- **Loop over `spell.ReachedTargets(sim)`, never `sim.Encounter.ActiveTargetUnits`, in an area hit.** For a chain or a
  capped area, loop over `spell.ReachedTargetsFrom(sim, first, count)`. `spell.Reaches(sim, enemy)` tests one enemy. All
  three read the target of the spell's last cast. The AoE cap, an even split, `MaxTargets` and a chain's jumps count the enemies reached alone.
    - An `IsAOE` dot casts its tick spell on the caster, and the tick's area is around the target the dot's own spell was
      cast on. So pass the tick's target on to `Cast`.
    - If an area on the ground stays where it was put, call `spell.LayArea()` when it goes down, as Consecration and the
      fire totems do. A trap calls `spell.LayAreaOn(spot)` as it springs. It lasts until the next one or the iteration's
      end. An area around the target, as Flamestrike's, needs no call. A ground channel
      (Blizzard, Hurricane, Rain of Fire, Volley) needs no call, since a walk ends it.
    - If a ground area puts a dot of its own on each enemy inside, register it with `shared.RegisterCloud`, as Caustic Smog
      Potion and Chained Essence of Eranikus do. It lays the area, puts the dot on the enemies a plan brings in later, for
      the ticks left, and takes it off one that walks out.
    - If a ground area puts an aura of its own on each enemy inside, put it on the late enemies in a handler of
      `Encounter.OnEnemyArrival`. It runs at an add's spawn, at the end of an enemy's walk, when a target is back from its
      downtimes, and as an enemy crosses the edge of an area `spell.WatchArea` watches. A downtime that keeps debuffs
      leaves the aura running, so skip an enemy that still carries it.
    - An `IsAOE` dot finds late enemies at its next tick.
    - Set `config.Area` by hand where the spell cannot tell. An area on `TARGET_DEST_DEST` reads as around the target, so
      Consecration's tick and Fire Nova's hit set the caster. Explosive Trap's hit names an entry list, and the clouds of
      Caustic Smog Potion and Chained Essence of Eranikus state no area.

## What the row forbids

- **Core checks `CastRequirement` on every cast.** It covers form or stance, weapon or shield, and "not usable in
  combat" (`castRequirementFailure` in `shapeshift.go`). The check runs in `Cast` and in `CanCompleteCast` (so in
  `CanCast`), before `ExtraCastCondition`, which never restates it (`wowsims-abilities-auras` §An
  ability, and for ranks `auras-and-dots.md`).

## Hooks

- **A hook is attached once, at registration, on every path that needs it.** Examples are every attack that breaks
  stealth and a queued swing for every spec that registers it. Never attach one in a reset, which runs every
  iteration. A rule every class needs goes in core once. `RegisterSpell` panics past 1000 spells, the sign of a
  per-iteration registration. It also panics on a `DamageMultiplier` or `ThreatMultiplier` other than 0 with
  `ProcMaskUnknown` (`spell.go`).

## Whose state

- **An effect on several targets reads each hit target's state**, never the primary target's. A map read for a key it
  may lack does not stand for 0.
- **Tags are every caster's.** `GetAurasWithTag` on a unit returns every registered aura with the tag, any caster's,
  active or not. `HasAuraWithTag` is true for a registered aura that is not up (`aura.go`). Filter by caster and use
  `GetActiveAuraWithTag` or `IsActive()`. A per-caster debuff's label and slots are `wowsims-abilities-auras` §An aura
  or dot.
- **A per-hand copy's `ActionID.Tag` is its hand's `ItemSlot`.** `ActionID.WithHand` (`sim/core/agent.go`) tags the
  main-hand copy 14 and the off-hand copy 15. That includes the auto attack's two swings. The UI names those two tags as
  the hands (`ui/sim/proto/action_id/index.ts`). An extra attack is the main-hand swing tagged with the granting
  spell's id. Tags 1 and 2 are not hands. Each spell or item gives them its own meaning, such as a queue spell or
  Weaponmaster's weapon branches.

## Auras and exclusive effects

- **`MakePermanent` sets `NeverExpires` and re-activates the aura in its `OnReset`** (`aura_helpers.go`). An aura with
  duration 0 panics on activation (`aura.go`).
- **A dot tick rolls its amount, not its hit** (`docs/spell_data/auras-and-dots.md`). If a spell's ticks roll hit,
  pass `Spell.OutcomeTickMagicHitAndCrit` or `Dot.OutcomeTickMagicHit`. A proc's damage over time with no defense
  type and no direct hit rolls no hit, on its landing or its ticks (EV-0326). Always Hit on a triggered spell:
  `.github/skills/wowsims-abilities-auras/references/rulings.md`.
- **`Dot.Apply` on an active dot deactivates and reactivates it, so its tick timer restarts** (`dot.go`). To keep the
  tick grid on a stack, call `Dot.Refresh` and then set the stacks: `SetStacks` in Lacerate, `AddStack` in Deadly
  Poison.
- **Within an exclusive category the enabled effect with the highest `Priority` applies.** `YieldsTies` takes the
  category only by outbidding (`exclusive_effect.go`). The `SingleAura` reset is `wowsims-abilities-auras` §Buffs and
  debuffs.

## Targets and encounter plans

- **Zero active targets is a legal state** (`Target.Disable`, `moveRaidOffTarget` in `target.go`).
    - Units on a disabled target, its tank among them, move to the enabled target with the lowest index and look at
      their rotation again. With none left they keep the disabled target, their auto attacks stop, and `Target.Enable`
      resumes them (`returnStrandedRaid`). While a target is in the unit's reach, it takes the lowest one in reach
      instead (`nextTargetFor`).
    - A target disabled at start strands the raid at the pull the same way (`moveRaidOffDisabledTargets`). A tank starts
      on the first enabled target it tanks.
    - Code that reads the current target may meet a disabled one.
    - `Target.Disable` interrupts the target's own hardcast, so it does not land once the target is back. It also ends
      every raid unit's channel on the target with no further tick, for a disable, cleared or not, and a death alike. A
      ground channel lives on its caster and runs on.
    - A dot keeps ticking on a target disabled without clearing its debuffs, as in a plan's downtime that keeps them.
- **The code that spawns an add decides when it gets the raid's debuffs** (`SourceExternalDebuff`).
    - Every target's reset puts them on. So a target up from the pull gets them at the pull.
    - `Encounter.ScheduleAddRaidDebuffs` takes an apply, a delay and a jitter at each spawn. The debuffs land delay ±
      jitter later, or stay off with apply off (`target_raid_debuffs.go`).
    - A plan's add wave (`plan_runner.go`) holds them on its pool targets as the sim's reset starts, before those
      targets' own resets. It calls `ScheduleAddRaidDebuffs` for each add at each spawn with the wave's Raid debuffs,
      Debuff delay and Debuff jitter (seconds, zero values apply at once), and disables them after each despawn's
      death.
    - The jitter rolls on `sim.addDebuffRand`, a stream apart from the combat rolls like `sim.deathRand`. So gear does
      not move a landing.
- **`Disable` with its auras expired leaves every permanent aura on**, the raid's debuffs among them. `expireAll`
  walks only the auras with a duration (`aura.go`).
    - Code that takes a target away disables the raid's debuffs with `Target.DisableRaidDebuffs`. It lands them after a
      spawn with `ApplyRaidDebuffsAt`, through `Encounter.ScheduleAddRaidDebuffs` or at times of its own. That runs each
      one's `OnReset` again, so Sunder Armor ramps up anew.
    - A plan's downtime that clears debuffs disables them at its start and lands them at its end, once no other
      clearing downtime on the target runs, whether or not the target comes back then.
    - A held target's reset skips those `OnReset`s.
    - Every target's hold clears as the sim's reset starts, and a plan's add wave then holds its pool targets' again.
    - A landing due while the sim resets, before the target's own reset, only releases the hold. So that reset puts the
      debuffs on before the raid's reset reads them.
    - A raid debuff on a timer of its own (`scheduledAura` in `sim/core/buffs/drivers.go`) ticks nothing on a held
      target. Each landing replaces the schedule still running.
    - A player's own cast of the same debuff is untouched.
- **A death runs in one order** (`Target.Die`, `target_death.go`). The kill share is rolled once on `sim.deathRand`, a
  stream apart from the combat rolls. `OnTargetDies` runs for every raid unit, `OnKill` after it when the roll credits
  the raid, and `Disable` last.
    - A death listener gets a nil spell. An aura on the dying target is checked in `ExtraCondition`, which runs inside
      `Die`.
    - The proc side is `docs/spell_data/procs.md`, which also says why a rated trigger hears no death.
    - Only a plan's add dies, at its despawn, with its wave's kill share (0.2 in the Dynamic Adds preset).
- **Execute phases are per target** (`target_health.go`): an Execute-type check reads `result.Target` or the cast's
  target, never the encounter's first target.
    - Each target keeps only the times it reaches 35%, 20% and 25%. 35% and 20% fall at the encounter's execute
      proportions of the fight, and 25% falls two thirds of the way between them (`resetExecutePhases`). A plan's
      health curve for its boss or add sets where each crossing falls instead. `IsBelowExecuteHealth` reads any of the
      three.
    - An enemy has no health bar to read.
    - Give stats against targets below 35%, 25% or 20% health with `AttachStatsBelowHealth`
      (`attack_table_helpers.go`). It reads a friendly target's health bar too. Only the stats its comment names
      count.
    - A buff a target's phase grants sits on the caster and carries to another target (Decimation's 440873). A bonus
      whose spells state no buff counts per target (Quietus, Early Demise).
- **Fights are time-based**: there is no health-based fight length, and no damage taken moves a target's execute
  phases.
- **An encounter plan is a timeline of fractions of the rolled fight duration** (`plan_runner.go` and the
  `plan_*.go` lanes). Jitter is rolled per occurrence at reset from `sim.planRand`, a stream apart from the
  combat and kill rolls, so it does not move with gear. An add's `lifetime_jitter` is rolled on it at the add's spawn. `PlanRepeat.count` is repeats after the first, 0 until the
  fight ends. A boss ability's end is a Thrash, Swing Timing or Pulse window's end, while a Spell Hit, Strike or Area
  Hit ignores it and repeats as an add wave does (`plan_boss_abilities.go`, `occurrences` in
  `ui/features/encounter-planner/model/lanes.ts`). Overlapping downtimes on a target are a union. Boss health keyframes
  get (0, 100) and (1, 0) added and are clamped. Add waves take targets from a pool allocated at construction. A
  malformed plan never panics: what construction drops is logged at each reset (`constructNotes`).
- **A planned move runs the player straight away from his target, keeps him there and runs him back**
  (`sim/core/plan_moves.go`). Until he sets off back (`heldOut`) nothing brings him in: no Move of his rotation, no run
  after his target, and no cast with `SpellFlagMovesToTarget`. A melee player whose target is out of his reach from where
  he stood runs to the target instead. An enemy he tanks comes along, so a tank's move is a walk in place,
  which waits while he walks along with that enemy.
- **Every unit stands on a `Spot`, and only `sim/core/movement.go` writes it.** The boss, the encounter's first target,
  starts at (0, 0), and a player on the X axis at the distance setting. Read yards through `unit.DistanceTo(target)`. Walk a
  unit with `MoveTo` or `MoveToOver`. Put it somewhere at once with `StandAt` or `StandBeside`, which start and stop
  the auto attacks as a step does.
    - `Encounter.spread` is on once a target or add other than the boss has `stands_at`, a wave walks in, or the plan has an
      enemy move.
      Without it every enemy stays at (0, 0), an enemy reaches its tank from anywhere, and nobody runs. The `.results`
      files rest on that, so gate a new rule about places on it.
    - `stands_at` puts an enemy that many yards to its `side` of the first player, and it stays there (`place` in
      `sim/core/placement.go`): +Y is his left, -Y his right, +X behind him and -X in front, through the boss. An add at 0
      takes its wave's distance and side, and one with neither comes in beside the boss. A wave's add and a target back from
      a downtime count from his spot at that moment. The boss comes back where he went down.
    - A wave's add with `walk_in_yards` spawns that far from its place, on its side, and walks there in `walk_in_seconds` or
      at 8 yd a second (`appear`). It is a walk as any other. A melee player it is headed to waits for it. Its tank turns to
      it when a walk of its ends in his reach, or once he is back if a planned move had him out (`missedAdds`).
    - A wave with `attack_first` draws the raid off its targets as each add gets to its place (`turnToAttackFirst` in
      `sim/core/target.go`), and `nextTargetFor` takes its adds in place before any other enemy. A tank takes such an add
      that is on him first, then any enemy on him, which one who attacks at range has to reach. A tank stays on what
      attacks him, and a unit on a target its rotation chose stays there while that is up (`choseTarget`). A unit that also
      attacks at range takes only an add in its reach, and looks once it is back if a planned move had it out.
    - An enemy there from the pull stands to the side of the place where the first player's run-in ends, from the reset on
      (`runInEnds`): after the walks and charges of his prepull, the nearest range his priority list walks or charges to, if
      that is nearer. A rotation setting that is off leaves its walks out. No other condition is read.
    - A cast that carries its caster says where he lands in `SpellConfig.LandsAt`.
    - An enemy move walks its target along the line between it and the first player, to a spot fixed as it sets off
      (`moveSpot` in `sim/core/plan_enemy_moves.go`). At 0 yards an add walks to the boss and the boss to (0, 0). The enemy
      casts and swings on the way and is not `Moving`. One that is down stays.
    - A unit that attacks in melee alone runs after a target that stands or walks out of its reach (`chase` in
      `sim/core/chase.go`), pets included, and stops 4.5 yd from it. A unit that also attacks at range never does, nor
      does a Holy paladin (`meleeOnly`). Its rotation has to move it. A Move, a Charge or a pet's walk under way turns
      with its target.
    - A Move that re-checks walks along with an enemy that walks on, until its condition turns false (`keepUp`). A plain
      Move ends once it has the enemy at its range. A unit in Auto Shot range takes the next plain one only when the
      enemy is 2 yd off that range, since each step cuts a windup short.
    - At one instant an enemy comes back or spawns first, then the boss moves, then the others.
    - With `spread` a friend is in range of every cast. A heal or buff cast with an enemy targeted lands on its caster,
      so it is in range too (`landsOnFriend` in `sim/core/spell.go`).
    - Off (0, 0) the yards are rounded to a millionth, or a Move would read a hair more than its range and never be done.
    - `trackRanges` starts and stops the auto attacks a step brings into or out of range, an enemy's on its tank included.
      `scheduleRangeEdge` wakes the sim at the next crossing, a watched area's edge included. A pet that is not out and a target that is down start
      none. During a tank swap the reach counts to the tank whose turn it is.
    - A unit whose target goes takes the lowest target in its reach, else the nearest (`nextTargetFor`). An add's spawn
      takes its tank off the boss only if it is in his reach. When the boss comes back, a melee player finishes a wave's add
      first and leaves another target of the encounter's own at once, unless he is its tank or his rotation switched
      to it (`choseTarget`).
      One who also attacks at range leaves a target out of his reach once another is up in it. A target dummy that tanks is in
      reach from anywhere.
    - A melee tank goes back the same way to the first target up that is on him, else to the boss (`homeOf` in
      `sim/core/target.go`). Any fight with a plan has this rule, without `spread` too.
    - Melee reach is 5 yd. A hunter reaches Auto Shot's range, and a caster the longest range among the damaging spells its
      rotation casts (`rangedReach`).
    - The APL's Number of Targets counts the enemies up to 8 yd from the player's target or from the player. Without
      `spread` every active enemy counts.
    - If code picks the targets of a melee hit by hand, read their reach: through `NextActiveTargetUnitInMeleeReach` for a
      second target, as Sweeping Strikes and Blade Flurry do, or through `spell.Reaches`.
    - Switch a unit's target through `SetCurrentTarget`. It starts or stops the auto attacks when the switch brings them
      into or out of range. An assignment to `CurrentTarget` leaves them running out of range.
    - Which enemies an area or chain hit reaches is in §How many targets.
- **A plan's area damage comes from the environment or from a boss** (`registerArea`, `targetless` in
  `plan_boss_abilities.go`). An Environment Pulse's ticks and Area Hit are target 0's spells, for its level and its
  metrics, applied with `SkipCastAndApplyEffects`, so they land with every target down or dead and nothing interrupts
  them. A Boss one is its `target_index` target's spell, a hardcast of `cast_time` (0 casts instantly): the Area Hit
  lands when the cast completes, and so does a Pulse window's first tick, the rolled ticks starting one interval after
  it. A target that is not active at the occurrence or window start casts nothing, a downtime or death mid-cast stops
  the cast and with it that window's ticks, and a tick due while the target is down does not land. A cast that fails,
  as one does while the target is mid hardcast of another ability, does the same. Both sources hit every player and
  every enabled pet and skip the caster's damage dealt modifiers. Only a resistible one rolls spell hit and partial
  resists. An avoidable one skips a player from when a plan's move takes him out until he is back (`movedOut`), not during
  an APL move. It hits again once Intercept or anything else has replaced or stopped his run back. A Spell Hit's or a
  Boss area ability's hardcast holds the caster's swing and starts a full swing at its end unless `keeps_swing_timer`
  sets `SpellFlagKeepsSwingTimer`.
    - If `spare_chance` is above 0, each occurrence or tick leaves out each player and pet at that chance. Every
      player and pet draws from `sim.planRand`, enabled or not (`spares`). At 0 nothing draws.
    - If `fear_duration` is above 0, each player and pet hit takes the core Fear (`incapacitate.go`) for that long. A
      damaging hit fears only where it lands, and a fear immunity such as Berserker Rage keeps it off. With no damage,
      the ability only fears.
- **A plan's tank swap moves a target's single-target attacks, not its `CurrentTarget`** (`plan_tank_swaps.go`).
  While a window runs, the melee swing, a Strike, a Thrash's extra attacks and a Spell Hit go to the target's other
  tank: the first player in a tank slot that is not its tank, or a tank outside the sim, on which they are spent.
  Area Hit and Pulse hit everyone as before. The swing keeps its timer through the window. Code that asks whom a
  target attacks reads `tankSwapVictim` first. A player a swap brings a target onto counts as tanking from setup.
- **A pool target is a target of the results, after the encounter's own.** Its label stays `Target N`, which the log
  and the UI's log parser key on. Its metrics carry the wave and add it spawns as (`UnitMetrics.plan_add`, copied
  by the concurrent combiner too), and `EncounterMetrics.makeNew` in `ui/sim/proto/sim_result.ts` names it from
  them. Every slot is listed, whether or not it spawned in an iteration.

## Target ± runs

- **Target ± runs in 100-iteration blocks, and a fixed count in one block per worker.** Block `k` of a run uses seed
  `RandomSeed + k·blockSize`. A block is not split across workers.
    - `RunSim` (one goroutine) and the `RunRaidSimConcurrent` entries (`SimWorkers`) all go through `dispatchSim` in
      `sim/core/sim.go`. It asks the mode once (`IsPrecisionRun`: a precision is set) and calls `runPrecisionTargetSim`
      or `runFixedSim`. Both run one lane on `RunLanes`.
    - `runPrecisionTargetSim` runs on `rounds.PrecisionTarget` in blocks of `rounds.BlockIterations` (100).
    - `runFixedSim` splits the count evenly into one block per worker (`ceil(count / workers)`, the last block shorter).
      It runs them on `rounds.Fixed`, which combines every block in block order.
    - A fixed count of one block of 100 or less, or one on a single worker, is one plain sim.
    - Iteration `i` runs at seed `RandomSeed + i` however the count is split. So every worker count runs the same
      iterations. Only the float summation order depends on the worker count, so only the last digits do (about 1e-13
      relative).
    - Results match one sim of the whole count within that float noise. `CompareResults` in `sim/core/test_suite.go`
      checks it for every class suite test.
    - Target ±, stat weights, the stat sweep and Batch keep blocks of 100. Their results stay independent of the worker
      count.
- **`runIterations` is one sim of the request's iterations at its seed.** Only what cannot be blocks runs on it. That
  is each block, the presim's own sim, a count of one block or less and a count on one worker. `RunSimWithAPLHook` runs
  on it too, as its hook keeps state across one sim's iterations. A browser runner's block and a wasm worker's whole
  fixed-count request are such a sim, so neither nests a run of blocks.
- **Each tool asks its mode through one helper** (`sim/core/precision.go`): `IsPrecisionRun` for the single sim and
  Batch, `isStatWeightsPrecisionRun`, `isStatSweepPrecisionRun`, and `Sweep.IsPrecisionRun` on the sweep's rule. The
  browser has the same names in `ui/sim/settings/precision.ts` (`isPrecisionRun`, `simMaxIterations`,
  `isStatWeightsPrecisionRun`, `isStatSweepPrecisionRun`).
    - A target message that is set is Target ±. One that is not is the fixed count.
    - A set target of 0 or below, or one that is not a number, ends the run with an error naming the field. The checks
      are `ValidateSimPrecision`, `validateStatWeightsTarget`, `validateStatSweepTarget` and `validateBulkSimFinish`.
      `core.RoundDecide` refuses the same rule.
    - Batch with neither a precision nor a count is an error too.
- **The single sim's rule (`rounds.PrecisionTarget`, `sim/core/rounds`) stops the run once the 95 % ± of the role
  metric's mean is at most the target percent, or at the cap.**
    - The cap is `SimPrecision.max_iteration_multiplier` thousand iterations. Without it, the cap is
      `SimOptions.iterations`, which carries the cap of a request without the field. With neither, it is the int32 range
      (`simMaxIterations`).
    - Below the cap, nothing stops before 1,000 iterations.
    - The browser decides with the same rule through `core.RoundDecide`. It rebuilds the rule from the request and loads
      the state the last decision returned, so the call holds nothing between rounds.
- **A block's panic reaches the caller.** `rounds.Run` recovers a panic on a block's goroutine. It panics with it, the
  block's stack in the message, on the goroutine that called it. A sim with `IsTest` set recovers nothing, so a class
  suite test whose sim panics fails under its own name.
- **The stop is a pure function of the in-order prefix of rounds.** A round is decided only after every earlier one.
  A block's error counts only when its round is decided. So the same seed gives the same stop point and result
  whatever the worker count. A fixed count alone sizes its blocks by the worker count, so its last digits vary with it.
- **Presims resolve once per lane**, natively in `resolveRequestPresims` (`sim/core/presim.go`). In the browser
  `WorkerPool.resolvePresims` resolves them, and it reaches `ResolvePresims` through the wasm worker.
    - `RunLanes` resolves lane 0 before the first block. Only when lane 0 had something to presim, it resolves every
      other lane on the worker that takes its first block.
    - A presim writes only the healing model (`ApplyToConfig` in `health.go`). So lane 0 keeps its resolved request, and
      every other lane keeps only the healing models it resolved to. Each block writes them into the lane's request as
      it builds it.
    - A presim that comes to 0 healing per second writes its model too, marked `HealingModel.presimmed`. A sim applies
      that model as it stands without a presim, so no block presims again.
    - A panic of a lane's presim is the run's error, as a sim's is. Outside tests, the async entry points
      (`StatWeightsAsync`, `StatSweepAsync`, `bulk.BulkSimAsync`) recover a panic outside every sim the same way
      (`RecoveredError`).
    - The single sim announces lane 0's presim in both runners (`OnPresim`, `onPresim`: a report with `presim_running`
      before it and one without after). The browser reads whether the request presims from a copy of Go's
      `requestNeedsPresim` in `round_runner.ts`, so a new presimmer changes both.
    - Stat weights, the sweep and Batch announce none.
- **The code is `RunLanes` in `sim/core/round_runner.go` over `rounds.Run` natively and `runLanes` in
  `ui/sim/wasm/round_runner.ts` in the browser.**
    - In the browser `runPrecisionTargetSim` (`ui/sim/wasm/precision_target_sim.ts`) decides each round through
      `WorkerPool.roundDecide` on the worker whose block completed it.
    - In the browser `runFixedSim` (`ui/sim/wasm/fixed_sim.ts`) runs one block per pool worker
      (`RunLanesOptions.blockIterations`) and combines every block of the count with no decision.
    - Both run on `runSingleSim` (`ui/sim/wasm/single_sim.ts`).
    - Natively `raidSimResultCombiner` (`sim/core/sim_concurrent.go`) takes each block as its round is decided.
    - In the browser worker 0 holds the combiner as a session (`sim/core/sim_combination_session.go`:
      `raidSimResultCombinationOpen`, `Add`, `Close`) under an id the page chooses. The page sends the open and then
      each decided round's block in block order without waiting for any answer. So the blocks start while the open is
      out. The page keeps only what the progress averages read, and it drops the session on every early end.
    - `Sim.dispatchSim` (`ui/sim/sim.ts`) asks the mode first and then whether wasm workers run concurrently. Without
      them, and for a count of one block or less, one worker runs the request whole through `raidSimAsync`. That is
      Go's `dispatchSim` on one worker, where a fixed count is one plain sim.
    - Every run gives its lanes as a count and a builder (`RunLanesOptions.LaneCount` and `LaneRequest`, `laneCount` and
      `laneRequest`). The builder makes a lane's request when a block or a presim needs it. So every lane runs at lane
      0's seed, and the run holds no request per lane but lane 0's.
- **Both runners count progress the same way.**
    - A block stops counting once its lane has left in an earlier round. So the count steps back when a lane leaves
      with blocks run ahead. The last report reads the iterations of the rounds each lane was decided in. That is what
      the result keeps, plus a stat sweep's dropped lanes up to the cap's round.
    - A one-lane run also counts only the blocks that start below the rule's projection. So its count steps back when
      the projection falls. A run of many lanes raises the total to the count.
    - The fraction shown never falls, because the total is lowered to hold it. Both runners report the total before that
      alongside (`Progress.Projected`, `LanesProgress.projected`) for a time left to read.
    - The single sim's time left starts at its first report with a ± after the presim. It starts again when the count
      steps back (`ui/features/results/components/SimResultsPanel/results_panel_store.ts`).
    - The browser reports nothing while a decision is pending. It counts a block's last message only once the block is
      handed in. This is because Go decides a round before it reports again, and a Go block's reports stop one iteration
      short of its count.
- **Progress carries the ± the rule stops on and its target** (`ProgressMetrics.precision_error`, `precision_target`),
  in the target's unit. So a Target ± run reads out the ± narrowing toward the target while the bar stays on the
  iterations.
    - The value is the rule's after its last decision. For the single sim it is `ErrorPct`. For stat weights it is the
      widest EP ± among the stats the round decided in the targeted metrics. For a stat sweep it is the widest 90 % ±
      among the lanes the round decided (lanes dropped at the capped step left out). In Batch it is the widest ± among
      the shown rows and the baseline (`BulkRankingDecideResult.error_pct`, its target from
      `BulkRankingOpenResult.target_error_pct`).
    - Before the first decision the ± is 0, and without a target both are.
    - The single sim reports its count from the first block's report on, against the cap until the first decision. It
      reports its DPS and HPS as the average of every block counted. That means the decided rounds and the pending
      blocks past them, with a running block at its last report. The code is `Progress.PendingDps` and `PendingHps` in
      `sim/core/rounds/run.go`, and `LanesProgress` in the browser.
    - Round 0 cannot be decided before block 0 ends, and with many workers a whole wave of blocks ends with it. So until
      the first ± the sidebar shows that average, "calculating" for a readout and a pulsing bar with no fraction. That
      is because the cap forecasts nothing (`hasKnownTotal` in `ui/features/results/model/target_precision.ts`). The
      sidebar shows no count there, because one would give way to the ± a moment later.
    - In the browser `RoundDecideResult.precision_error` carries the ± and each tool keeps the last decided value.
      Natively the progress closure reads the rule's field on the goroutine that decides it.
    - A ± that is not a number is left out of a widest.
    - The readout (`runningPrecisionLine` in `ui/features/results/model/target_precision.ts`) shows the target alone for
      a ± of 0. It shows a ± at one decimal more than its target, so a ± that rounds to the target reads as still above
      it.
    - Without power tools the target is not the user's to set. The sidebar and the stat weights dialog then read how far
      the run is in whole percent in its place, "calculating" before a forecast (`runningReadout`). Batch then shows no
      ± and no count, because its bar already reads the batch in whole percent.
    - A single sim forecasts its total before its first decision. A block reports the sums of its raid DPS and HPS as it
      runs (`ProgressMetrics.dps_sum_sq` and `hps_sum_sq` from a wasm block). Once every block that has reported holds
      `rounds.ForecastFloorIterations` between them, the rule's own projection over those sums is the total. The code is
      `PrecisionTarget.Forecast` and `forecast` in `ui/sim/wasm/precision_target_sim.ts`, with the same cases in both
      tests. The total sits inside the runner's hold so the fraction never falls.
    - `ProgressMetrics.projected_iterations` says a forecast is there, and the bar and the percent run from it. So on
      many workers they do not wait for the whole first wave.
    - Threat, DTPS and TMI targets get no forecast, as a running block reports raid DPS and HPS alone.
- **Stat weights decide the same way.** `statWeightRule` (`sim/core/statweight_rule.go`) decides natively inside
  `RunLanes`.
    - In the browser `runConcurrentStatWeights` (`ui/sim/wasm/stat_weights.ts`) sends each round to `core.RoundDecide`
      with the rule from `StatWeightRequestsData.rule`. The round that ends the run returns the inputs
      `statWeightCompute` takes (`RoundDecideResult.weights_calc`). TS adds no floats.
    - The rule lists every stat after each round, whether it has left and how far it is toward that
      (`RoundDecideResult.weight_stats`, `ProgressMetrics.weight_stats`). Each round gets a list of its own, as the
      progress message keeps it on another goroutine.
    - With a target, how far a stat is toward leaving is the iterations per side it ran over those `perSide` expects it
      to reach. The count `perSide` expects includes the floor and the wait for the reference stats, the same count the
      run's projection sums. With a fixed count every stat runs it in the same rounds, so each is as far as the count
      is run.
    - The dialog shows a row per stat as a Batch step reads (`EpStatProgress`). The row has a spinner while the stat
      runs and a mark once it has left. Its progress is a line along its bottom edge, held where it would fall.
    - The stats all run in the same rounds, so the run's ± is the widest among the stats the round decided.
    - From the floor on, a targeted metric leaves the target for good once its reference stat's weight is within its
      own 50 % ± of 0 (`dropUnmeasurableMetrics`). The run then decides by the other targeted metrics. The dropped
      metric's EPs read 0, and its weights stay.
- **A stat sweep runs each stat as one run whose lanes are its steps** (`rounds.Sweep` in `sim/core/rounds/sweep.go`).
  Natively it is `runStatSweep` in `sim/core/statsweep.go`, also on `/statSweepAsync`. On two or more wasm workers it
  is `runConcurrentStatSweep` in `ui/sim/wasm/stat_sweep.ts`.
    - Lane 0 is change 0, then the steps above it going up, then the steps below it going down, all at one seed.
    - Each lane folds its five metrics one value at a time from `all_values`. So a step's point is a plain sim's of its
      request at the same seed and count. It matches within the float noise of the plain sim's combining its blocks.
    - Without a target every lane runs the count. With one, a lane leaves once its metric's 90 % ± is at most the
      target, at 1,000 iterations or later. Otherwise it leaves at Max × 1,000. A stdev that is not a number reads as 0.
    - Two upward steps in a row whose five sums equal the step below's, bit for bit, cap the stat. The check runs in the
      round where lanes reach 1,000 iterations, or the count when lower. The step before them is the capped step. The
      second repeat leaves with what it ran, and every step above it leaves with none.
    - `RoundDecideResult.sweep` and `ProgressMetrics.sweep_lanes` carry every lane that has left. So the dialog draws a
      point as its lane leaves, and a stopped sweep keeps them.
- **Batch is a rule on the same runners.** The ranking (`sim/core/bulk/ranking.go`) decides natively inside
  `RunLanes`. In the browser one wasm worker holds it as a session (`ranking_session.go`). It gets each round's values
  from `runLanes`, which holds no worker while the decision waits (`decideWorker`). `wowsims-bulk-sim` §The ranking has
  the rule.
- **TMI is not bit-equal across platforms** (owner, 2026-11-30): amd64 and wasm differ in the last digits of TMI and of
  the TMI weights. DPS, HPS, TPS, DTPS and chance of death are equal. Accepted as is. Every stat sweep compares
  TMI with the other four metrics for the cap. A sweep that follows TMI stops on it. So a sweep's cap, stops and TMI
  points can differ between native and wasm.

## Protos

- **On a merge, master keeps its field numbers and the branch renumbers its own new fields.** No saved setting holds
  a field master does not have yet, so renumbering a branch field costs nothing. Renumbering master's breaks every
  branch built on it.
- **No proto3 `optional` field**: the `npx protoc` behind `make ui/generated/proto/api.ts` rejects it. "Unset means X"
  is a plain field whose zero value means none or the default, or a message-typed field.
- **A new field takes the next free number at the end of its message**, and no field is dropped, moved or reused. The
  sim is live in alpha and saved settings carry the numbers. A field, enum value or message that only travels within a
  run may be removed with its number and name reserved. Progress, results, a session's calls and the database's rows
  are such fields, since saves and sim links leave `Player.database` out. It may also be renamed under its number with
  its old name reserved. Either needs the same change to raise
  `current_version_number`. The full ruling is in `references/rulings.md`.
- **`TestProtoVersioning` (`sim/core/proto_test.go`) runs `buf breaking` against master** (a deploy run: the master
  tip before its push, a release: the released commit).
    - A breaking change fails unless `current_version_number` in `proto/common.proto` goes up with it. A raised number
      with no breaking change fails too.
    - After a raise, `make update-tests` writes the number to `sim/core/TestProtoVersioning.results`. The deploy run
      commits it to `.deployedprotoversion`.
    - A raise comes with a UI migration in `applyIndividualSimSettings` (`ui/sim/state/serialization.ts`) for settings
      and sim links saved under the older number. `AGENTS.md` has the steps.

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that re-derive
each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
