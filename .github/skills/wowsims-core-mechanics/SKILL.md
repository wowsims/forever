---
name: wowsims-core-mechanics
description: "Use when WoWSims Forever Go code depends on what sim/core does around a spell that its row cannot show: the order of applyEffects, OnCastComplete and proc handlers (TriggerImmediately, SpellBatchWindow), costs, miss refunds, combo points and charges, how damage scales, how many targets an area hits, what CastRequirement refuses, registration hooks, whose auras a tag reads, the ActionID tag of a weapon hand's copy, aura lifetimes, exclusive categories, hit tables, resists, dot tick outcomes, pets, rage and threat, target death and the target lifecycle, per-target execute phases, encounter plans, and proto field rules. Use it too when asked whether the sim models something (a racial, crit damage, resists, rage, stat scaling), when a handler sees or misses the cast that procced it, a refund goes wrong, another caster's dot counts, a registration panics, or a new proto bool reads false in saved settings. Reading a row is wowsims-spell-store; building an ability or aura is wowsims-abilities-auras; proc triggers are wowsims-procs; the pick at a cast end is wowsims-apl; runtime proofs are wowsims-testing; the map is wowsims-spells."
---

# wowsims-core-mechanics

The game files say what a spell is; `sim/core` decides when its effects run, what the cast uses, which targets it
reaches and whose state it reads, so a spell that matches the game files can still be wrong here. The rule this
skill exists for: a claim about core's timing (an order, a use, a refund) is proven at runtime, never by reading the
call order alone. The rulings the code follows are in `references/rulings.md`; text here follows `wowsims-conventions`.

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
- **A proc handler runs inside `applyEffects` only with `TriggerImmediately`.** Without it, which is how
  `spelldata.ProcTrigger` builds one, it is a pending action one `SpellBatchWindow` (10 ms) later (`aura_helpers.go`),
  after `OnCastComplete`; a stepped test needs `sim.Step()` to see it fire.
- **`sim.RunAfterCurrentEvent` from a deferred handler runs after the other deferred handlers of that instant.**
  Pending actions at one time and priority run in the order queued (`AddPendingAction`); Vengeance's stack uses it.
- **`CallbackOnCastComplete` carries no result**, so `Outcome` and `RequireDamageDealt` are never read and no manager
  rolls (`aura_helpers.go`). A proc off the cast's hit roll uses `CallbackOnCastResult` (`spell_result.go`). Prove an order at runtime: `wowsims-testing` `## Proving a claim at runtime`.

## What a cast uses

- **Core takes the cost at the cast; a refund is the spell's own call.** `spell.IssueRefund(sim)` gives back the cost's
  `Refund` share and a mana cost refunds nothing (`mana.go`). `SpellConfig` sets the share from the row's `MissRefund()`
  (0.8 where the spell flags Discount Power On Miss), the default unless verified spell-specific behaviour differs.
- **Combo points are not part of the cost.** The spell uses them through `SpendComboPoints` (`energy.go`), each
  resource on its own: a failed Ferocious Bite gets 80% of its base cost back and keeps its points and its extra
  energy. The points sit on one unit: a gain on another unit drops them (booked as a loss on the gain's metrics), a target swap
  alone keeps them, and finishers and Current Combo Points read the points on their cast or given target.
- **A one-charge buff is used by the cast it modifies**; the spender is `wowsims-procs`. A spell's own charges
  (`MaxCharges`) are used by `ConsumeCharge` and refuse the cast at zero.

## What scales

- **A flat weapon bonus is added before the weapon percent multiplies it** (`WeaponStrike` in `sim/core/spelldata/`).
- **`PointsPerResource` is the amount per combo point** (a parsed stat takes it at full points), and a tick that should
  scale with stacks or combo points reads them.
- **Crit damage** is `(base × CritMultiplierPct × CritDamageMultiplier × table − 1) × (CritMultiplierAdditive + 1) + 1`
  (`spell.go`).
- **The versus tag on a damage line names the stats the hit's damage read against the mob type** (`versusLogTag` in
  `sim/core/attack_table_helpers.go`). `MeleeAttackPower`, `RangedAttackPower` and `BonusDamage` mark each versus stat
  they read on the spell, and each result takes the marks made since the spell's last result, so a single-target spell
  or an item declares nothing and a second hit in one cast names only its own reads. An area or cleave hit whose base damage
  reads attack power once, on its first target, passes the stat and the damage a point of it adds (`core.StatRead`)
  to `CalcCleaveDamageReading` or `CalcAoeDamageReading`. Each target's hit then takes its own versus share of the
  stat, and its tag names the stat only when that share is not 0 (Whirlwind, Thunder Clap, Cleave, Multi-Shot,
  Ravager's Bladestorm). The weapon helpers' `PerAttackPower` forms (`sim/core/attack.go`) and a spell's
  `WeaponPercent` give the damage per point. The other area and cleave iterations (`CalcAoeDamage`,
  `CalcCleaveDamage` and their deal and periodic forms) hand the marks read before them to every target's result.
  The attack power a target grants its attackers (`BonusAttackPower`, and `BonusRangedAttackPower` from Hunter's
  Mark) still comes from the first target alone. A formula that adds a versus
  stat by hand reads it through `spell.VersusStat` (Seal of Command), not the attack table. A read outside the damage
  stays off the tag: threat's attack power share, an expected-damage value, and a read before the cast or tick. An
  item's versus bonus is named by the item when its spell is parsed with `spelldata.ForItem`.
- **Spell power read by hand takes no spell damage against the target's creature type.** `BonusDamage`, which a spell's
  or dot's `BonusCoefficient` adds, takes it, and `MeleeAttackPower(target)` and `RangedAttackPower(target)` take the
  attack power; `spell.SpellDamage(target)` leaves it out. A formula that multiplies `spell.SpellDamage(target)` itself
  adds `coefficient * spell.VersusStat(target, stats.SpellDamage)` where the logs show the spell takes it (Seal of
  Command) and leaves it out where they show it does not (Holy Strike, Seal of Fury; EV-0143, EV-0189). A damage shield
  sets `SpellFlagIgnoreTargetSchoolBonus` (EV-0141), and a totem's attack `SpellFlagNoDamageVersus`, which drops the
  aura 168 multiplier.
- **The versus tag names every versus effect and nothing else**, so a versus effect coded by hand goes through a
  tracked helper, never a bare check of `MobType` or `CreatureFamily`. Stats, damage and crit damage against a mob type
  go through `AddMobTypeBonusStats`, `AttachMobTypeBonusStats`, `MultiplyDamageVersus` or `MultiplyCritDamageVersus`
  ("+81 AttackPower", "x1.05", "x1.5 crit"). Crit chance against one target goes through `AddCritChanceVersus`
  ("+10% crit chance"). A factor on base damage is `SpellConfig.VersusBonus` ("x2 base"). A spell cast by a proc that
  fires only, or more often, against some targets sets `VersusProc` ("x3 proc chance", "proc only"). The header names
  the target's family when an entry matched it by its family. A versus factor on something other than damage, such as
  a stun's duration or a restore, and a cast allowed only on some targets, get no tag. Which targets an effect names is
  a `core.VersusTargets` (`Matches`, `AnyIn`): a spell's `TargetCreatureTypes()`, a mask's `spelldata.TargetCreatures`,
  and `shared.OnlyAgainst` for a proc that fires only on hits against them. A target of a creature family and no mob
  type of its own counts as the family's mob type in every versus check (`creatureFamilyMobTypes` in
  `sim/core/versus.go`, which `NewTarget` reads; `gen_db -gen=go-to-ts` copies it for the UI's `targetMobType` in
  `ui/sim/proto/target.ts`). A source's factor goes through
  `character.RegisterVersus` or `shared.RegisterVersus` with its `VersusEffectKind` (`Damage`, `Restore`,
  `ProcChance`, `CritChance`, `Duration`), or `RegisterVersusProc` for a proc against the targets alone (`ProcOnly`),
  which list it on the stats sheet. A buff's stats against mob types, attached with `AttachMobTypeBonusStats` or
  parsed onto an aura that expires, are listed through `Aura.RegisterVersusStats` as `VersusEffectKindStats`
  ("+35 Spell Damage while active"); a permanent aura's, or one the build phase turns on, show in the sheet's own
  versus stats instead. Each
  helper takes the `ActionID` the bonus is credited to (the item for an item's stats and spells, the spell for an
  enchant with no item, a set bonus, a talent or a racial); the stats sheet's Versus bonuses group shows one row per
  credited source. An item's factor is listed only while the item is worn, and in its gear chip's tooltip; an
  enchant's or a set bonus's only while the worn gear gives it, so one only the item swap set holds is left out
  (`registerSwapOnly`).
- **An area factor goes through `character.RegisterArea`** (`sim/core/area.go`) with a `core.AreaBonus` (the
  `AreaTargets` and the factor) and a `VersusEffectKind` (`Effect` for stats, regeneration or a heal). It returns the
  factor in the encounter, 1 outside its areas, since the areas are fixed for the run, and lists it on the stats sheet
  under its area in every encounter. A spell's `overrides.AreaBonuses` entry reads as `spelldata.Spell.AreaBonus()`. A
  rule on top of the factor stays at its site (Everlook Delivery Bot's halved counts rounded down, listed as
  `HitsNeeded`). A flat amount in
  the areas goes through `character.RegisterAreaAmount`, which lists the amount and returns whether the encounter is
  in them (Krol'dok Battlegear's `FlatHeal`); a check with nothing to list is `AreaTargets.In` or `Encounter.InArea`.
- **Periodic physical damage meets the armor its attributes name** (EV-0194). `SpellConfig` reads them: none
  where the spell sets Attributes[6] 0x200000 (Garrote, Rip, the warrior's Rend), a tenth of what armor penetration
  leaves where it sets only Attributes[0] 0x40000 (`SpellFlagTenthResistance`, the weapons' Rends), and the whole armor
  where it sets neither (`SpellFlagApplyArmorReduction`, Wound). A periodic spell built by hand with no row ignores
  armor, and one that pays out damage that already met armor (Death Mark, Lacerating Strikes) sets
  `SpellFlagIgnoreResists` (`sim/core/spell_resistances.go`).

## How many targets

- **An area effect reaches every enemy in it** (`Effect.HitsAnArea()`, `HitsACone()`, `HitsAroundTheCaster()` in
  `sim/core/spelldata/resolve_spell.go`). `MaxTargets` has no `SpellConfig` field: a caller that caps reads
  `s.MaxTargets`, and "up to $s3 targets" or `SPELLMOD_JUMP_TARGETS` is the total count.
- **An area limited to creature types skips the enemies outside them.** They take no roll (Holy Wrath, and Stratholme
  Holy Water's 17291 through `calcMultiTargetDamage` in `sim/common/shared/shared_utils.go`, EV-0231) and count toward
  neither a split, `MaxTargets` nor the AoE cap (R-0058). `spell.CalcDamageOnEach` rolls the damage on the enemies
  kept, and `core.AOECapMultiplierOf` gives the cap for their count.

## What the row forbids

- **Core checks `CastRequirement` on every cast**: form or stance, weapon or shield, "not usable in combat"
  (`castRequirementFailure` in `shapeshift.go`), in `Cast` and in `CanCompleteCast` (so in `CanCast`), before
  `ExtraCastCondition`, which never restates it (`wowsims-abilities-auras` §An ability; ranks: `auras-and-dots.md`).

## Hooks

- **A hook is attached once, at registration, on every path that needs it** (every attack that breaks stealth, a
  queued swing for every spec that registers it), and never in a reset, which runs every iteration. A rule every class
  needs goes in core once. `RegisterSpell` panics past 1000 spells, the sign of a per-iteration registration, and on a
  `DamageMultiplier` or `ThreatMultiplier` other than 0 with `ProcMaskUnknown` (`spell.go`).

## Whose state

- **An effect on several targets reads each hit target's state**, never the primary target's, and a map read for a key
  it may lack does not stand for 0.
- **Tags are every caster's.** `GetAurasWithTag` on a unit returns every registered aura with the tag, any caster's,
  active or not, and `HasAuraWithTag` is true for a registered aura that is not up (`aura.go`); filter by caster and use
  `GetActiveAuraWithTag` or `IsActive()`. A per-caster debuff's label and slots are `wowsims-abilities-auras` §An aura
  or dot.
- **A per-hand copy's `ActionID.Tag` is its hand's `ItemSlot`.** `ActionID.WithHand` (`sim/core/agent.go`) tags the
  main-hand copy 14 and the off-hand copy 15, the auto attack's two swings included, and the UI names those two tags as
  the hands (`ui/sim/proto/action_id/index.ts`). An extra attack is the main-hand swing tagged with the granting spell's
  id. Tags 1 and 2 are not hands: each spell or item gives them its own meaning, such as a queue spell or Weaponmaster's
  weapon branches.

## Auras and exclusive effects

- **`MakePermanent` sets `NeverExpires` and re-activates the aura in its `OnReset`** (`aura_helpers.go`); an aura with
  duration 0 panics on activation (`aura.go`).
- **A dot tick rolls its amount, not its hit** (`docs/spell_data/auras-and-dots.md`); a spell whose ticks roll hit
  passes `Spell.OutcomeTickMagicHitAndCrit` or `Dot.OutcomeTickMagicHit`. Always Hit on a triggered spell:
  `.github/skills/wowsims-abilities-auras/references/rulings.md`.
- **`Dot.Apply` on an active dot deactivates and reactivates it, so its tick timer restarts** (`dot.go`). A stack that
  keeps the tick grid calls `Dot.Refresh` and then sets the stacks: `SetStacks` in Lacerate, `AddStack` in Deadly
  Poison.
- **Within an exclusive category the enabled effect with the highest `Priority` applies**; `YieldsTies` takes the
  category only by outbidding (`exclusive_effect.go`). The `SingleAura` reset is `wowsims-abilities-auras` §Buffs and
  debuffs.

## Targets and encounter plans

- **Zero active targets is a legal state** (`Target.Disable`, `moveRaidOffTarget` in `target.go`). Units on a disabled
  target, its tank among them, move to the enabled target with the lowest index and look at their rotation again; with
  none left they keep the disabled target, their auto attacks stop and `Target.Enable` resumes them
  (`returnStrandedRaid`). A target disabled at start strands the raid at the pull the same way
  (`moveRaidOffDisabledTargets`), and a tank starts on the first enabled target it tanks. Code that reads the current
  target may meet a disabled one. `Target.Disable` interrupts the target's own hardcast, so it does not land once the
  target is back, and ends every raid unit's channel on the target with no further tick, for a disable, cleared or
  not, and a death alike; a ground channel lives on its caster and runs on. A dot keeps ticking on a target disabled
  without clearing its debuffs, as in a plan's downtime that keeps them.
- **The code that spawns an add decides when it gets the raid's debuffs** (`SourceExternalDebuff`). Every target's
  reset puts them on, so a target up from the pull gets them at the pull. `Encounter.ScheduleAddRaidDebuffs` takes an
  apply, a delay and a jitter at each spawn: the debuffs land delay ± jitter later, or stay off with apply off
  (`target_raid_debuffs.go`). A plan's add wave (`plan_runner.go`) holds them on its pool targets as the sim's
  reset starts, before those targets' own resets, calls it for each add at each spawn with the wave's Raid debuffs,
  Debuff delay and Debuff jitter (seconds; zero values apply at once), and disables them after each despawn's
  death. The jitter rolls on `sim.addDebuffRand`, a stream apart from the combat rolls like `sim.deathRand`, so gear
  does not move a landing.
- **`Disable` with its auras expired leaves every permanent aura on**, the raid's debuffs among them: `expireAll`
  walks only the auras with a duration (`aura.go`). Code that takes a target away disables the raid's debuffs with
  `Target.DisableRaidDebuffs` and lands them after a spawn with `ApplyRaidDebuffsAt`, through
  `Encounter.ScheduleAddRaidDebuffs` or at times of its own, which runs each one's `OnReset` again, so Sunder Armor ramps
  up anew. A plan's downtime that clears debuffs disables them at its start and lands them at its end, once no other
  clearing downtime on the target runs, whether or not the target comes back then. A held target's reset skips those
  `OnReset`s. Every target's hold clears as the sim's reset starts, and a plan's add wave then holds its pool targets'
  again. A landing due while the sim resets, before the target's own reset, only releases the hold, so that reset puts
  the debuffs on before the raid's reset reads them. A raid debuff on a timer of its own (`scheduledAura` in
  `sim/core/buffs/drivers.go`) ticks nothing on a held target, and each landing replaces the schedule still running. A
  player's own cast of the same debuff is untouched.
- **A death runs in one order** (`Target.Die`, `target_death.go`): the kill share is rolled once on `sim.deathRand`, a
  stream apart from the combat rolls, `OnTargetDies` runs for every raid unit, `OnKill` after it when the roll credits
  the raid, `Disable` last. A death listener gets a nil spell; an aura on the dying target is checked in
  `ExtraCondition`, which runs inside `Die`. The proc side is `docs/spell_data/procs.md`, which also says why a rated
  trigger hears no death. Only a plan's add dies, at its despawn, with its wave's kill share (0.2 in the Dynamic
  Adds preset).
- **Execute phases are per target** (`target_health.go`): an Execute-type check reads `result.Target` or the cast's
  target, never the encounter's first target. Each target keeps only the times it reaches 35% and 20%, at the
  encounter's execute proportions of the fight, and 25% two thirds of the way between them (`resetExecutePhases`), or
  where a plan's health curve for its boss or add crosses each; `IsBelowExecuteHealth` reads any of the three. An enemy
  has no health bar to read. A buff a target's phase grants sits on the caster and carries to another target
  (Decimation's 440873); a bonus whose spells state no buff counts per target (Quietus, Early Demise).
- **Fights are time-based**: there is no health-based fight length, and no damage taken moves a target's execute
  phases.
- **An encounter plan is a timeline of fractions of the rolled fight duration** (`plan_runner.go` and the
  `plan_*.go` lanes). Jitter is rolled per occurrence at reset from `sim.planRand`, a stream apart from the
  combat and kill rolls, so it does not move with gear. `PlanRepeat.count` is repeats after the first, 0 until the fight ends;
  a boss ability's end is a Thrash, Swing Timing or Pulse window's end, while a Spell Hit, Strike or Area Hit ignores it
  and repeats as an add wave does (`plan_boss_abilities.go`, `occurrences` in
  `ui/features/encounter-planner/model/lanes.ts`); overlapping downtimes on a target are a union; boss health keyframes get (0, 100) and (1, 0) added and are clamped;
  add waves take targets from a pool allocated at construction. A malformed plan never panics: what construction drops
  is logged at each reset (`constructNotes`).
- **A plan's area damage comes from the environment or from a boss** (`registerArea`, `targetless` in
  `plan_boss_abilities.go`). An Environment Pulse's ticks and Area Hit are target 0's spells, for its level and its
  metrics, applied with `SkipCastAndApplyEffects`, so they land with every target down or dead and nothing interrupts
  them. A Boss one is its `target_index` target's spell, a hardcast of `cast_time` (0 casts instantly): the Area Hit
  lands when the cast completes, and so does a Pulse window's first tick, the rolled ticks starting one interval after
  it. A target that is not active at the occurrence or window start casts nothing, a downtime or death mid-cast stops
  the cast and with it that window's ticks, and a tick due while the target is down does not land. A cast that fails,
  as one does while the target is mid hardcast of another ability, does the same. Both sources hit every player and
  every enabled pet and skip the caster's damage dealt modifiers; only a resistible one rolls spell hit and partial
  resists. An avoidable one skips a player from the walk start of a plan's move to its end (`walkEnds`), not an APL
  move. A Spell Hit's or a Boss area ability's hardcast holds the caster's swing and starts a full swing at its end
  unless `keeps_swing_timer` sets `SpellFlagKeepsSwingTimer`.
- **A plan's tank swap moves a target's single-target attacks, not its `CurrentTarget`** (`plan_tank_swaps.go`).
  While a window runs, the melee swing, a Strike, a Thrash's extra attacks and a Spell Hit go to the target's other
  tank: the first player in a tank slot that is not its tank, or a tank outside the sim, on which they are spent.
  Area Hit and Pulse hit everyone as before. The swing keeps its timer through the window. Code that asks whom a
  target attacks reads `tankSwapVictim` first; a player a swap brings a target onto counts as tanking from setup.
- **A pool target is a target of the results, after the encounter's own.** Its label stays `Target N`, which the log
  and the UI's log parser key on; its metrics carry the wave and add it spawns as (`UnitMetrics.plan_add`, copied
  by the concurrent combiner too), and `EncounterMetrics.makeNew` in `ui/sim/proto/sim_result.ts` names it from
  them. Every slot is listed, whether or not it spawned in an iteration.

## Protos

- **On a merge, master keeps its field numbers and the branch renumbers its own new fields.** No saved setting holds
  a field master does not have yet, so renumbering a branch field costs nothing, while renumbering master's breaks
  every branch built on it.
- **No proto3 `optional` field**: the `npx protoc` behind `make ui/generated/proto/api.ts` rejects it. "Unset means X"
  is a plain field whose zero value means none or the default, or a message-typed field.
- **A new field takes the next free number at the end of its message**, and no field is dropped, moved or reused: the
  sim is live in alpha and saved settings carry the numbers. The full ruling is in `references/rulings.md`.
- **`TestProtoVersioning` (`sim/core/proto_test.go`) runs `buf breaking` against master** (a deploy run: the master
  tip before its push, a release: the released commit). A breaking change fails unless `current_version_number` in
  `proto/common.proto` goes up with it, and a raised number with no breaking change fails too. After a raise,
  `make update-tests` writes the number to `sim/core/TestProtoVersioning.results`, and the deploy run commits it to
  `.deployedprotoversion`. A raise comes with a UI migration in `applyIndividualSimSettings`
  (`ui/sim/state/serialization.ts`) for settings and sim links saved under the older number; `AGENTS.md` has the
  steps.

## Keeping this skill true

The code is right where this skill and the code disagree; fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

A ruling, trap or workflow fact learned while using this skill is written down in the same change that uses it, where
`AGENTS.md` says: a comment at the code when one file owns the rule, this skill, or a `docs/rulings/` file its `references/rulings.md` indexes, otherwise. A memory file is a pointer
to this skill, not a second copy.
