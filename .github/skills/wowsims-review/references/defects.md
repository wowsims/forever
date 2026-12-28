# Defects a spell review looks for

Each section is one defect class from `SKILL.md`, the cases reviews of class ports found, and the fix that
reads the row. The cases name the spell and the numbers, so each one can be checked again with
`go run ./tools/spelldata <id>`.

## A number the row states, typed by hand

- **Vigor 14983:** `spellData.Vigor.ValueAt(rank)` already answers 5 and 10. A second `5.0 * rank` on top
  made the maximum energy 120 at rank 2. The fix is `100.0 + spellData.Vigor.ValueAt(rank)`.
- **Expose Armor 11198:** the 450 armor per combo point is effect 1's `PointsPerResource` (-450).
- **Quietus 1310728:** two `A_DUMMY` effects still carry the numbers, 2/4/6/8/10 and 35. An `A_DUMMY` row
  is unparsed, not empty: read `EffectAt(n).FractionAt(rank)` and `EffectN(n).BaseValue()` off it.
- **Murder 14158:** `A_MOD_DAMAGE_DONE_VERSUS` misc 80 is Giant | Humanoid, not Dragonkin, and it is a
  parse row: `spelldata.ParseStatic(&rogue.Character, spellData.Murder.Rank(rank))`.

## Hand code the resolvers already build

- **Blade Flurry 13877:** 15 s, 2 min, 25 energy and `A_MOD_MELEE_HASTE_3` 20 were all typed by hand.
  `spelldata.SpellConfig` and `AuraConfig` plus `ParseEffects` build the same spell and restore the class
  flags the hand config dropped.
- **Slice and Dice:** the haste came from `EffectAt(2).FractionAt(2)`, a literal rank. `ParseEffects` on the
  rank already bound attaches it.
- **Feral `comboPointCost`, a hand refund, Enrage's ticks:**
    - A loop over `rank.Powers` where `rank.Power(dbcenums.POWER_COMBO_POINTS)` answers.
    - A second `RefundsOnMiss` check where `SpellConfig` already set the refund from `MissRefund()`. The
      class calls `spell.RefundOnMiss(sim, result)` and nothing else.
    - A hand `PeriodicAction` where `spelldata.DotConfig(rank, periodic)` works out the ticks
      (`sim/common/shared/spell_data_energize.go` does it for an `A_PERIODIC_ENERGIZE` row).
- **Rake, Pounce and Lacerate `OnTick`:** with an attack power coefficient of 0, each equals
  `DotConfig`'s default tick and can go.

## A placeholder that is not an override

- **Feral attack power coefficients:** five Go constants, with a PR body saying the generator refuses them
  once the game files state them. Only an override does that. Rip 9896's `A_PERIODIC_DAMAGE` takes an
  `APCoefPeriodic` override. Ferocious Bite 22829's `E_SCHOOL_DAMAGE` takes an `APCoefDirect` one. `APCoeff()`
  reads both. The multiply by combo points stays in code.

## The wrong rank, the wrong effect

- **`Highest()` is the ladder's last entry, not its top rank.** `spellData.MutilateTriggered` lists
  399960 ... 1310706 in id order, and 1310706 is Rank 1 with 23 damage where the rank-4 hands carry 67. Each
  hand's spell is the cast spell's own trigger: `mutilateCastRank.EffectN(2).Trigger()` (main hand, 1241586) and
  `EffectN(3).Trigger()` (off hand, 1241590).
- **Hack and Slash:** the proc chance is effect 3, not effect 1 (the Dagger and Fist crit). The ICD is
  the spell's 200 ms, not 500. The reads are `EffectAt(3).FractionAt(rank)` and `Rank(rank).ICD()`. The two
  effects share a 1..5 ladder, so nothing moved. The code still named the wrong one.
- **Furor 17056:** the tooltip prices the energy with `$m2`, effect 2. The code read effect 1, the rage
  chance, whose curve happens to match.
- **Heart of the Wild 17003:** the tooltip's `$s1` is Intellect and `$s3` cat Strength. The code read
  each from the other's effect. Both hold 2/4/6/8/10, so nothing moved. If an `A_MOD_TOTAL_STAT_PERCENTAGE`
  effect sets a second misc value, that value names its stats, as a bitmask (8 Intellect, 4 Stamina, 1
  Strength). The first value then does not count: 17003 states 0 and 8. `Effect.TotalStatPercentStats()`
  reads the bitmask, as the parse and `go run ./tools/spelldata` do. A hand read of `Misc` gets the wrong stat.
- **Initiative 13976:** 33/67/100% from effect 1 and a hit listener. A hand trigger with no chance fired at
  every rank, and on `CallbackOnCastComplete`, which has no result, so a dodged Garrote still awarded the
  point. `spelldata.ProcTrigger` on the rank decodes both.

## Core's order

- **Clearcasting and the attack that procs it: checked, not a finding.** `cast.go` runs `applyEffects`,
  then `Unit.OnCastComplete`. That order read as though a Claw that procs Omen of Clarity would consume the
  Clearcasting it just gained. It does not: the Omen trigger comes from `spelldata.ProcTrigger`, which leaves
  `TriggerImmediately` false, so the handler runs one `SpellBatchWindow` later (`aura_helpers.go`), after
  `OnCastComplete`. Over 2000 stepped Claws, all 60 Clearcasting gains survived the Claw that procced them.
  The same order is a real defect for a hand-built trigger that sets `TriggerImmediately`. This was posted
  as a finding from reading the code and withdrawn once a runtime probe contradicted it.
- **`CallbackOnCastComplete` has no result** (`aura_helpers.go`), so `Outcome: OutcomeLanded` on such a
  trigger is never consulted.

## What a cast uses, and when

- **Ferocious Bite** used all its extra energy when it missed or was dodged or parried. In game a failed Bite keeps its
  extra energy and its combo points, so both are used inside `result.Landed()`. A failed Bite gets 80% of its base cost
  back, as its Discount Power On Miss states (EV-0031). The runtime regressions check two things. A dodged 5-point Bite
  keeps its 5 points and its extra energy and gets the spell's refund. A landed one uses both.
- **Cutthroat 462707** carries one charge, and nothing consumed it, so one proc allowed every Ambush the
  energy paid for in its 10 s.

## What scales

- **A flat weapon bonus is added before the weapon percent.** Ravage 9867 states +98 and 350%. Its
  tooltip reads "350% damage plus 343", which is 98 x 3.5. Shred, Ravage and Claw added the flat bonus
  after the multiplier and lost 44, 245 and 11.5 per hit.
- **Lacerate** ticked for the spell's 15 at every stack count. Its direct hit counts the stacks after the new
  application, though the tooltip says "per existing application". In game the first Lacerate hits, and hits grow
  1:2:3:4:5 with the stacks (EV-0040).
- **Rupture 11275:** effect 1's `PointsPerResource` 4.73 was dropped, so a 5-point Rupture ticked for 35
  instead of 58.65 before attack power.
- **A spell-school hit or a heal handed `Average()`.** Cannonball Runner's cannon passed `AverageAt` to its area hit,
  and with no coefficient on the row it hit for one fixed amount. A hit with a variance hands the damage or heal call
  `Roll(sim)`, `RollAt` at another level, one call a target on an area hit (EV-0267).
  `grep -rn 'Average' <diff's sim files>` lists the candidates; an expected-damage calculator keeps `Average()`.
- **Furor:** the energy counted every second out of Cat Form, bear time included, and capped at maximum
  energy instead of the talent's cap. With Furor untaken the cat kept whatever the energy bar held, since the
  bar ticks in every form.

## How many targets

- **Demoralizing Roar 9898:** effect 1 targets `TARGET_UNIT_SRC_AREA_ENEMY` (`EffectN(1).HitsAnArea()` is
  true), and only `CurrentTarget` got the debuff.
- **Berserk 417141:** "strike up to $s3 targets" is 3 in all. The code hit 1 + 3.

## What the row forbids

- **Prowl 9913:** attribute word 0 has `0x10000000`, not usable in combat. It was recast on its 10 s
  category cooldown, and the .results showed 18 Prowls, 9 Pounces and 9 Ravages in 180 s.
- **Stealth's form was set and never cleared,** so the stance requirement on Ambush and Garrote was always
  met or never. Tie `ShapeshiftForm` to the aura's gain and expiry.
- **Faerie Fire 9907:** an `ExtraCastCondition` refused a recast while the druid's own debuff was up. The
  game files do not forbid that, so the rotation could never refresh it early.
- **Cutthroat 462707 is `A_MOD_IGNORE_SHAPESHIFT` on Ambush,** which the parse does not carry. The aura sets
  `Ambush.CastRequirement.CasterForm` on gain and clears it on expiry, rather than a stealth check in
  `ExtraCastCondition`.

## Hooks

- **Maul in Cat Form:** the cat spec registered Maul but never set `ReplaceMHSwing`. So a queued Maul never
  swung, used no rage, and its queue aura then refused every later queue.
- **`BreakStealth` missing** from Hemorrhage, Slice and Dice and Venom, unlike every other attack. So a cast
  out of Vanish left the rogue with no auto attacks.
- **Prowl broken twice on leaving Cat Form:** `forms.go` and `prowl.go` both hooked the form's expiry. The
  `IsActive` check in `breakProwl` hid it. One hook goes.
- **Form-breaking consumables re-wrapped on every reset:** the druid wrapped each major cooldown's
  `ShouldActivate` in `Reset`. That allocates a closure per cooldown per iteration and depends on
  `majorCooldownManager.reset` copying fresh cooldowns first. It also missed cooldowns with user timings,
  which `shouldActivateHelper` (`major_cooldown.go`) returns on before it reaches `ShouldActivate`. A rule
  that belongs to every class goes in core once.

## Whose state

- **Rend and Tear on Swipe and Primal Bite:** the bonus against a bleeding target was worked out once from
  the primary target. It was dealt to every target hit. Each target's damage reads its own bleed.
- **Soul Siphon:** `GetAurasWithTag` returns every caster's dots on the target, so another warlock's Agony
  counted.
- **Amplify Curse:** a map read for a target it had no key for answered 0, so an Agony applied without its
  `ApplyEffects` ticked for nothing.

## What the gear tab states

The rule is `wowsims-procs` `## Measuring a rate`. The generator reads hand-written gear's rate from its rows, and
`tools/database/overrides/gear_proc_rates.go` holds the gear whose code rolls something else. Two defects, both
silent: no test fails. To list the diff's hand-written registrations, the rolls in them and the table's rows side
by side, run:

```
git diff origin/master...HEAD -U0 -- sim/ tools/database/overrides/gear_proc_rates.go ':!*_auto_gen.go' | grep -E '^\+\+\+|^[-+].*(core\.New(Item|Enchant)Effect|core\.NewItemSet|NewSpellData[A-Za-z]*Proc|Rate:|ProcChance|DPM =|PPM\(|sim\.Proc\(|InArea)|^[-+]\s+ID:'
```

- **A hand-written proc that rolls something the game files do not state, with no row in the table**, shows the
  game files' number on the gear tab. The sim does not roll that number. Read each changed trigger for a factor on
  `ProcChance` or a procs per minute literal. Look for a `NewTargetScaledChanceManager` or
  `NewAttackerSwingPPMManager`. Look for an `InArea` check or a `sim.Proc` that drops some procs. Ironfoe, Argent
  Defender and Bolt's Charged Eyeball are the rows' cases. A row also guards gear whose
  override is not yet measured, so a later `Source` change in `spell_overrides.go` alone does not show the wrong
  number.
- **A stale row** hides or misstates a rate: its gear's code now rolls what the game files state, or something other
  than its `Reason` says. Whenever the diff touches either, read the code each row names against its `Reason`.

## Silent no-ops and orphans

- **Enrage 5229** lost its armor penalty ("reduces base armor by 27% in Bear Form and 16% in Dire Bear
  Form"). **Frenzied Regeneration 22842** registered an aura that uses no rage and heals nothing. Both
  have no `// TODO:`.
- **Soul Harvesting and Fel Concentration** had their stubs deleted, so points in them did nothing and the
  markers were gone.
- **Orphans:** `SpellIsPassive` lost its only caller, and three empty `register*` functions were left
  uncalled. Warlock masks named `WarlockSpellCurseOfAgony`, which nothing registers, and missed Bane of
  Agony.

## One copy of each rule

- **Drain Life, Drain Soul and Wrack** repeated the same `OnTick`, `ApplyEffects` and `ExpectedTickDamage`,
  apart from the tick effect. One builder taking the rank and its tick keeps them from drifting.
- **Rip's combo-point map** was set to nil in `Reset` and allocated again by the first Rip of each iteration.
  Every entry is written before it is read, so one map built at registration does.

## Proc triggers

The `wowsims-procs` `## Traps` cover the two that silence a row-built trigger:

- A trigger named after its spell collides with an `AuraConfig` buff of the same label.
- A periodic row decodes to `ProcMaskSpellDamage`, which a bleed tick does not carry.
