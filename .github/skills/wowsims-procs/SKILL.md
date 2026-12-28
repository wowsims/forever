---
name: wowsims-procs
description: 'Use when WoWSims Forever Go code builds or fixes a proc: calling spelldata.ProcTrigger or its ProcOpts (PPM, Chance, WeaponProc), reading ProcChanceSource or a ProcChance of 100 or 101, reading what DecodeProcTypeMask made of a row, porting a proc-chance talent, taking an ICD from the row, using a charged buff, or wiring an item, enchant, set, extra-attack or weapon-totem proc. Use it too when a trigger never fires, a bleed tick procs nothing, a hand trigger fires on every hit or on a dodge, the build panics with "states no proc chance", Windfury or an oil hears the wrong hits, a charge outlives the cast that should use it, or a measured rate disagrees with the tooltip. Reading a row is wowsims-spell-store; the buff a proc applies is wowsims-abilities-auras; when a handler runs is wowsims-core-mechanics; item effect routing is wowsims-consumables-items; the proc audit is wowsims-db-pipeline; tests that prove a rate are wowsims-testing; the map of spell skills is wowsims-spells.'
---

# wowsims-procs

A proc is a listener the game files describe: which hits it hears, how often it fires and how long it rests.
`spelldata.ProcTrigger` builds all of that from the row, and the caller adds the name, the handler and only what the
game files leave out. The rule this skill exists for: the `ProcChance` column is not a chance until
`ProcChanceSource` says so, and a listener typed by hand around it fires on the wrong hits, or on every hit. The
rulings the code follows are in `references/rulings.md`. Text here follows `wowsims-conventions`. The page below holds
the detail.

## Where things live

| Path                                        | What it is                                                                                         |
| ------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `sim/core/spelldata/resolve_proc.go`        | `ProcTrigger`, its `ProcOpt`s, `StatedChance`                                                      |
| `sim/core/spelldata/charges.go`             | `AttachChargeSpender`, the listener that uses a charged buff                                       |
| `sim/core/spelldata/item_proc.go`           | `ItemProcUnsupportedWithRate`: whether an item's rows say enough to build                          |
| `sim/core/proc_types.go`                    | `DecodeProcTypeMask` and the `ProcHint` bits                                                       |
| `sim/core/aura_helpers.go`                  | `core.ProcTrigger`, `MakeProcTriggerAura`, the one-line handlers, the roll, the ICD, `OncePerCast` |
| `sim/core/procs.go`                         | `DynamicProcManager` and the procs-per-minute managers                                             |
| `sim/core/buffs/drivers.go`                 | the Windfury Totem and Flametongue Totem procs                                                     |
| `sim/common/forever/item_procs.go`          | `registerItemProc` and `chanceOnHit`, for a hand-written item proc                                 |
| `sim/common/shared/`                        | the item, enchant and set proc builders (`NewSpellData*Proc`)                                      |
| `tools/database/overrides/weapon_procs.go`  | a chance-on-hit weapon's procs per minute, which the game files do not carry                       |
| `tools/database/overrides/enchant_procs.go` | a permanent enchant's rate where its spell states none or the 100/101 sentinel                     |

| You are…                                                                               | Open                                                                                    |
| -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| building a trigger from a row: the four chance shapes, what it fills, the rate options | `docs/spell_data/procs.md`, the opening tables                                          |
| porting a proc-chance or proc-cooldown talent, a pet's or a target-side trigger        | `docs/spell_data/procs.md`, the paragraphs on `ProcSpellClassFlags`                     |
| reading what the decoder made of a row, or a tooltip hint                              | `docs/spell_data/procs.md` §The decoder and the tooltip hints                           |
| registering an item, enchant or set proc                                               | `docs/spell_data/procs.md` §Item and enchant procs                                      |
| deciding a weapon proc's mask, an unstated rate, or a charge used by a channel         | `references/rulings.md`                                                                 |
| the review case behind a rule below: a typed ICD, a look-alike effect, a cast listener | `.github/skills/wowsims-review/references/defects.md` §The wrong rank, the wrong effect |
| the review case behind a charged buff with no spender                                  | `.github/skills/wowsims-review/references/defects.md` §What a cast uses, and when       |

## Building a trigger from a row

What `ProcTrigger` fills and the Elemental Devastation example are in `procs.md`. What the page leaves to this skill:

- **A one-line handler is a core function**: `core.ActivateAura(aura)`, `CastAtTarget(spell)`, `CastOnSelf(spell)` or
  `CastAtAttacker(spell)`. It binds its argument when the trigger is built, so register the spell or aura first. If a
  field is set later, keep a closure, as Bloodthrill does with `OverpowerAura` (`sim/warrior/talents_arms.go`).
- **Register it one of two ways**, name set first (see Traps). `unit.MakeProcTriggerAura(trigger)` gives it an aura
  of its own, up all fight. `buff.AttachProcTriggerCallback(&unit, trigger)` hears hits only while that buff is up.
- **The ICD is the spell's** (`s.ICD()`). An ICD typed by hand where the game files state one is a defect.
- **A buff with charges needs a spender.** `ProcCharges` becomes the buff's `MaxStacks` through `AuraConfig`. Nothing
  takes a stack off until `spelldata.AttachChargeSpender(character, buff, row, name)` is attached. The spender uses one
  charge per cast however many targets the cast hits (`core.OncePerCast`). It uses a channel's charge once at the
  channel's end when the buff names its spells by class flags. A buff that names none is used by the first hit it
  hears, mid-channel too. An option's `ExtraCondition` narrows the spells that use it (Revelation turns melee and
  ranged attacks away). If a miss, dodge or parry uses the charge too, pass `spelldata.SpentByAnyResult()`. A charge
  gained during a running channel that the buff's class flags name is still kept for that channel's end. Without a
  spender one proc pays for every cast in the buff's duration.
- **An extra attack goes through `unit.ExtraAttackProc(&trigger, tagSpellID, count)`.** It sets `TriggerImmediately`
  itself and never hears its own swing. It swings once the triggering hit is dealt, and returns an `OnInit` for the
  proc's aura (`.ApplyOnInit`). The item shape is `shared.NewSpellDataExtraAttackProc`.
- **When a handler runs against the cast that procced it**, and what `TriggerImmediately` changes, is
  `wowsims-core-mechanics` `## Cast order`.

## Chance and masks

The four `ProcChanceSource` shapes, the decoder, the proc-chance talents and every `ProcOpt` (the option table) are in
`procs.md`.

- **A `ProcMask` set on the returned trigger narrows the listener but not a manager already built.**
- **A cast listener on a proc that depends on the hit is a defect.** A dodged or missed cast still procs, for the
  reason in `wowsims-core-mechanics` `## Cast order`. `ProcTrigger` on the rank decodes the hit listener the game
  files state.
- **Read the chance off the effect the tooltip names**, never a look-alike effect whose ladder happens to fit.
- **A weapon proc never hears an ability that requires a shield or has magic or no DefenseType.** Core keeps an
  item's chance-on-hit effects and combat enchants from hearing Shield Slam, Shield Bash, Thunder Clap and Sweeping
  Strikes' copied hit 12723. Equip procs still hear them, and auto attacks are exempt, so a wand's shots cast weapon
  procs. The rulings are in `references/rulings.md`.
- **A druid in Cat, Bear or Dire Bear Form casts weapon procs off the paw's white swing only** (R-0064). Its form
  abilities and Windfury Totem hits cast none while `FeralCombatEnabled` is on. Equip procs and Windfury Totem still
  hear form specials.
- **A Windfury Totem hit is a main-hand swing to a spell's melee swing bit** (`HearsCountedSwings`, EV-0136), though
  its mask is a main-hand special's. A `core.ProcTrigger` typed by hand on white hits does not hear it until it sets
  that field. A handler that tells swings apart by mask checks `core.SpellFlagCountsAsSwing` too.
  `docs/spell_data/procs.md` §The decoder and the tooltip hints has the rule and its exceptions.
- **A damage proc's direct `E_SCHOOL_DAMAGE` hit with no defense type keeps none** (`procDamageSpell`). It rolls no
  hit table and crits for 200% at the caster's class base spell crit alone (`OutcomeBaseSpellCrit`, EV-0324). Stratholme
  Holy Water's hit, Fertile Bulb's Spore Burst and the Runes' damage to their user follow the rule too. No log has
  measured Spore Burst (its row matches Holy Water's). The hits that an `A_PERIODIC_TRIGGER_SPELL` on the user casts
  follow it as well, Cloak of Fire's among them (`periodicDamageSpell`). An `A_PROC_TRIGGER_DAMAGE` with none never
  crits (EV-0296).
- **A damage proc's damage over time with no defense type, and no direct hit, lands with no roll** (`procDamageSpell`,
  EV-0326). Its ticks roll no hit. They crit for 150% at the class base spell crit alone where the spell states
  Periodic Can Crit (`OutcomeTickBaseSpellCrit`), and never where it does not (`shared.NoDefenseTypeTickOutcome`).
  Siphon Health follows it, Blood Siphon through `registerLeechDrain`, and 1300240, the debuff Chained Essence of
  Eranikus's cloud puts on enemies, through the item's own tick (EV-0191). Any other damage with none takes the table
  its school gives (`damageDefenseType`): weapon damage, an `E_HEALTH_LEECH`, a spell that deals a direct hit and
  `A_PERIODIC_DAMAGE`, an on-use item's own spell and a consumable imbue's hit. No log has measured Linken's Boomerang,
  Shard of the Fallen Star or Instant Toxin, which take it too.
- **A spell's own proc mask decides which listeners hear it**, and the hit table decides the mask, not the school.
  The cases (a weapon proc's strike off either hand, oils) are in `references/rulings.md`.
- **Suppress Caster Procs and Suppress Target Procs keep a spell's hits from `ProcTrigger` listeners on the side each
  bit names** (EV-0165). Suppress Caster Procs also keeps its completed cast from the caster's cast triggers.
  `rowFlags` passes all three suppress bits on only if a row effect does more than a dummy, a script or a cast of
  another spell. So a dummy the sim folds with its damage (Execute 20662) carries none of them. A dummy the sim
  registers as a spell of its own sets the bit from its row at the call site. Judgement of Command's landing does so
  (`sim/paladin/seal_of_command.go`). An aura with hand-written hit callbacks checks the flag itself.
- **A death listener (`CallbackOnKill`, `CallbackOnTargetDies`) gets a nil spell**, and a rated trigger hears no
  death. `procs.md` has both (the two death bits). `wowsims-core-mechanics` `## Targets` has the order of a death.
- **A chance that falls with the spell's level takes `core.SpellLevelShare(level, spellLevel)`** of it. The share is
  all of it to 12 levels under the caster and none from 32 under (EV-0149). Revelation and Insight take it on each
  spell (EV-0229). Arcane Concentration takes it on Blizzard's cast alone, since a direct spell keeps its full chance
  at any rank (EV-0116). Neither Revelation nor Insight rolls on a spell with no SpellLevels row (EV-0149, R-0051).

## Item and enchant procs

`procs.md` §Item and enchant procs covers:

- registration
- every `NewSpellData*Proc` shape
- the enchant slot rules
- `ItemProcUnsupportedWithRate`
- the two local snapshot lists

`wowsims-consumables-items` says which builder an item effect routes to.

- **A hand-written item proc in `sim/common/forever/` registers through `registerItemProc`.** It sets the listener's
  name and the item's action, and keeps the proc live while the item is worn. Two listeners on one item need a name
  each. For a "Chance on hit" effect, pass `chanceOnHit(itemID, ppm)` to `spelldata.ProcTrigger`. It rolls that rate on
  the item's own weapon. `core.EntryPPM(effects, spellID)` reads the rate an item's entry states.
- **If a built proc spell needs a second effect, add it with `shared.ThenApply(config, after)`.** It runs after the
  config's own `ApplyEffects`.
- **A rate the game files lack**: `wowsims-db-pipeline` `## Overrides`.
- **A spell that deals, restores or procs N times as much against some creatures** names them only in its tooltip.
  Put its spell id, effect index and the mob types or creature families in `overrides.VersusBonuses`
  (`tools/database/overrides/spell_overrides.go`, `docs/spell_data/overrides.md`). Without that, the spell deals 1× and
  the stats sheet's Versus bonuses group leaves the item out. A factor no effect states is the override's
  `Multiplier`. A hand-written effect sets `SpellConfig.VersusBonus` through `shared.RegisterVersus` on the spell. A
  proc that is N times as likely against them (Hand of Justice, Ironfoe, Argent Defender) takes the bonus with
  `VersusEffectKindProcChance`. Its `Against` goes to `NewTargetScaledChanceManager` or
  `NewAttackerSwingPPMManager` as the scale. The generated damage, energize and on-use builders read a `VersusBonuses`
  row on the spell they build from. They apply it as a factor on the damage or the restore. So a "times as likely" row
  comes with a hand-written effect. `go run ./tools/spelldata <id>` prints the versus and area overrides on `versus` and
  `area` lines.

## Measuring a rate

- **Read the tooltip before the column.** The tooltip decides which `ProcChanceSource` shape a row is (the opening
  table of `procs.md`). A 101 usually means no proc at all. If the game files lack a rate, add an override. It goes
  onto the row's `RPPM` first (`Field: PPM` in `spell_overrides.go`, as for Omen of Clarity), or into an override row
  on gear. Use a `PPM(n)` literal with a review TODO only where no override fits. If an item's code reads its rate from
  its chance-on-hit entry (`newEntryRateItemEffect`), put the rate in `WeaponProcs`, never in a `Spells` PPM override.
  The entry carries only the `WeaponProcs` rate. The generator's missing check still counts either as a rate.
- **A measured procs per minute is rounded to the nearest 0.05** from the fit at full precision (1.7269 is 1.75). The
  evidence file gives both. A fit printed on a finer grid (1.725) is not a rounded rate.
- **A set proc whose pieces only one class can wear, or a weapon only one class is seen wielding, is measured on that
  class alone** (owner rulings, 2026-11-30 and 2026-12-14, the second for Hexcalibur on paladins). Its count needs no
  second class to call the rate final.
- **A missile proc whose failed outcomes log late reads its credit window off its landed outcomes** (owner ruling,
  2026-12-14, EV-0136 for Witchfury and Nightblade).
- **Lone Shank units are an off-hand weapon's specials rate** (owner ruling, 2026-12-19). A lone unit is a rolling hit
  with no other event of the wearer within the credit window's far edge either side. Shank rolls the off hand alone,
  so it checks a weapon worn in the off hand that no one-hand white rate can check (EV-0136 for Frightalon).
- **One warrior beside the shamans makes the second class** (owner ruling, 2026-12-19, EV-0221 for The Judge's Gavel).
- **A chain proc's rate counts each chain once** (owner ruling, 2026-12-19, EV-0136 for Thornspike). Code that strikes
  each enemy of the chain rolls that rate once.
- **Spells a proc casts beside its own spell join its proc set** (owner ruling, 2026-12-19). They count with it as one
  proc, and a unit that holds them stays lone (EV-0136 for Strike of the Hydra's two Hydra Strikes).
- **A leech's heals on the wearer are no proc marks** (owner ruling, 2026-12-19). They log one a second while the
  leech runs, with no tick flag, so they read as new procs. Counted as marks, they break lone units and stretch the
  window (EV-0228 for Demonfork, EV-0321 for Spire of Hakkar).
- **An unstated rate follows the carry-over ruling** in `references/rulings.md`. Its `Source` sets the rate's
  `ProcRateStatus` (`proto/ui.proto`, set by `rateOrigin` and `knownRates` in `tools/database/gen_effects.go`). The gear
  tab's notice shows the status (`ui/features/gear/item_notices.tsx`). The values of `Source`:
    - `vanilla-carryover` and `tbc-carryover` name their origin.
    - `observed` is a rate measured on this server from too few logs to call final. The gear tab still warns.
    - A measured rate's `Source` is its `EV-` evidence id (`docs/evidence/README.md`), which shows none.

    A hand-kept rate's `Source` is one of those four, and the generator refuses any other. A gear rate kept as a literal
    in the sim gets no notice.

- **The gear tab and the item tooltips state the rate the sim rolls** from the `proc_rate` `gen_db` writes on each item
  and enchant in `db.json` and the database's `set_bonus_proc_rates` (`proto/ui.proto`). The sim never reads them. A
  tooltip writes the rate after the line of each spell in the rate's `spells`, with its ICD and its factor. For
  hand-written gear the generator reads the rate from its rows (`shippedRateInputs` and `knownRates` in
  `tools/database/gen_effects.go`). The proc rows are:
    - an item's chance-on-hit entry or equip spell with proc flags
    - an enchant's proc slot
    - a set bonus row `shared.IsSetBonusProc` names

    Each proc row takes the first of these rates:
    - the gear's own `WeaponProcs` or `EnchantProcs` rate for its spell
    - the spell's rate override
    - the row's procs per minute or chance

    A piece whose rows disagree or state none shows no rate. So does one whose tooltip prints the chance as a fraction
    of the column (`${$h/2}%`), unless its `gear_proc_rates.go` row states the rate (The Lion Horn of Stormwind).
    If the rates' spells state different ICDs, the rate names no spells, and no tooltip line shows it.

- **Hand-written code that rolls something the game files do not state takes a row** in
  `tools/database/overrides/gear_proc_rates.go`. The rows cover code that:
    - scales the chance by target (Ironfoe)
    - halves the chance by area
    - adds a flat chance
    - splits the procs (Bolt's Charged Eyeball)

    Code that prices spell hits on their cast time and weapon hits on weapon speed takes no row here. Both roll the
    spell's one procs per minute rate (Highborne Research Tablet, Scented Runewood Brooch).

    A row with no `Kind` leaves the gear with no rate and may leave `Source` empty. A row with a `Kind` states its
    `Rate`, with the status its `Source` gives (`tooltip` is the game files'). The comments on the `GearProcRate`
    struct describe its other fields: `Spell`, `Versus` and `Area`.

    Gear listed unvalidated still shows its unvalidated rate, with the row's factor where the two rates agree. Gear
    missing its effect shows none. The test refuses a `Kind` with no factor on gear whose tooltip prints a fraction of
    the column. The row's `Reason` names what the code rolls. Without the row the gear tab shows a number the sim does
    not roll, and no test fails. `wowsims-review` step 4 checks for it.

- **The class `.results` never move on a proc rate**: `wowsims-testing` `## Proving a claim at runtime`.
- **A measured rate that disagrees with the tooltip** is decided by `wowsims-spells`
  `## When a sim number disagrees with the game files`. The outcome is a comment at the proc's code. Omen of Clarity's
  is in `sim/druid/omen_of_clarity.go` and Revelation's in `sim/common/forever/enchants.go`.
- **Which hits a weapon rate counts** is EV-0155's class census: each landed hit that rolls, priced on its own weapon's
  base speed. A weapon rate count also follows these rules:
    - Execute and Judgement of Command roll the weapon once (EV-0155).
    - A count of reports from before hotfix push 114313 (2026-11-20 23:47 UTC) leaves Execute out with its procs. A
      count from before hotfix push 114399 (2026-11-25 01:15 UTC) leaves Judgement of Command out.
    - Druids in a form are left out of every rate.
    - Paladins count from 2026-11-25 01:15 UTC (owner ruling, 2026-12-14), by EV-0155's and EV-0156's rolls.
    - A weapon where the paladins' rate reads apart from the other classes' even so leaves them out and says why (owner
      ruling, 2026-11-23). The ruling takes the place of the rulings of 2026-11-19 in EV-0153 and 2026-11-22 in EV-0179.
      The owner keeps them in Masterwork Stormhammer's rate (owner ruling, 2026-12-14, EV-0184).
    - A proc that lands on the target logs almost never on a killing blow, so for such a proc a killing blow is no roll.
    - A report that lists one stretch of the log under several fight ids repeats its events, which count once
      (EV-0153).

## Traps

- **A trigger named after its spell never hears anything when the buff shares that name.** `ProcTrigger` names the
  trigger after the spell. `MakeProcTriggerAura` registers through `GetOrRegisterAura`, which hands back the
  `AuraConfig` buff of the same label and drops the listener. Set `trigger.Name = "<X> - Trigger"` (PR #140). A death
  listener loses its kill or death the same way, so Rapid Killing (`sim/hunter/talents_marksmanship.go`) and Spirit
  Tap (`sim/priest/talents_shadow.go`) name their triggers.
- **A periodic listener built from a row never hears a bleed.** `DecodeProcTypeMask` files
  `PROC_FLAG_DEAL_HARMFUL_PERIODIC` under `ProcMaskSpellDamage`, and a bleed tick carries a melee mask. Set
  `trigger.ProcMask = core.ProcMaskUnknown` at the call site, as Thousand Cuts does (`sim/rogue/talents_subtlety.go`).
- **A harmful-spell-only mask (0x10000) decodes to the spell's landing** (EV-0094, EV-0328). A miss or a resist
  rolls nothing, and an area spell rolls once for each enemy it lands on, unless the trigger's ICD stops the rest.
  `procs.md` §The decoder and the tooltip
  hints has the rest. Missile Barrage is the measured exception: the talent rolls at the cast, a miss included, and
  stays on the cast (EV-0330). Stormcaller's Garb's 3-piece and Netherwind Regalia's 8-piece set the cast at their
  call sites, which no log has checked.
- **Two triggers on one aura with the same callback keep only the last.** `AttachProcTriggerCallback`
  (`sim/core/aura_helpers.go`) assigns the aura's `OnCastComplete`, `OnSpellHitDealt` and the rest outright. So a
  second cast listener on a set bonus aura silently drops the first. Give each trigger its own callback or its own
  aura (`MakeProcTriggerAura`).
- **A `core.ProcTrigger` typed by hand with no chance fires on every qualifying hit.** Core turns a `ProcChance` of 0
  into 1. Only `spelldata.ProcTrigger` panics on a row that states no rate.
- **`spelldata.Proc()` does not make a spell a proc.** It marks the spell passive with no cast or cost. It leaves
  `core.SpellFlagProc` off, so every trigger hears it. If the game triggers a spell (a channel's tick, a wave, an
  item's bolt, a poison's hit), add the flag from its row with `spelldata.Triggered()`. Volley's waves, Hellfire
  Effect, Blizzard's tick and Consecration's pulses use it. A spell built on the player's own cast row leaves it off.
- **What the game casts for something other than the wearer carries `core.SpellFlagNotCastByWearer`:** a totem's
  attack, a trap, a poison's hit, Judgement of Light's heal and Lightning Overload's copy. An item's, a set bonus's and
  a weapon enchantment's or imbue's proc is the wearer's and goes without it (EV-0161). Insight's listener skips it
  (R-0051).
- **A dot's tick is no cast, but a tick its aura casts is.** A listener that cannot proc from procs hears every dot's
  ticks, a proc's dot's included (Deadly Poison, Wound, Immolation Trap). It does not hear a tick that is the hit of
  a spell the aura casts each period. Two cases (EV-0226):
    - A Treat As Periodic spell (`ATTR_EX_3_TREAT_AS_PERIODIC`, Consecration's pulses).
    - A periodic dummy or trigger with no periodic damage of its own (Ignite, Deep Wounds).

    `spelldata.SpellConfig` sets `SpellFlagTicksAreCasts` from the row. Such a spell holds the dot, carries the proc
    flag and deals through `CalcPeriodicDamage` (`sim/paladin/consecration.go`). Whether a periodic listener that can
    proc from procs hears those ticks is unmeasured. The sim lets it. A wave without the attribute, Hurricane's or Rain
    of Fire's, is a direct hit.

- **A poison's or an imbue's hit is a proc's spell damage** (R-0051). It is `ProcMaskSpellDamage` with
  `SpellFlagProc`, so only a listener that can proc from procs hears it.
- **A mask that pairs the harmful-spell bit with melee or ranged bits needs damage.** A debuff or a dot's application
  that lands for nothing rolls none of the three items measured with that shape. `DecodeProcTypeMask` applies the
  rule to every such mask (EV-0021, EV-0226). A mask of spell bits alone hears those landings.
- **Some items roll on landings that deal no damage all the same.** Their mask is that one, or melee and ranged bits
  alone, which needs damage too. No proc field tells them from the items that do not, so the rule is per item. If an
  item's logs show it, give its trigger `spelldata.ZeroDamageLandings()`. Howling Hide (`shared.ProcTriggerExtras`),
  Swine Fists (EV-0327) and Right Tusk of Umbrinoth (EV-0337) take it. Under the option, a melee or ranged hit that
  deals no damage as part of another cast still rolls nothing. So Execute's cast attack leaves the roll to the damage
  (EV-0155).

## Keeping this skill true

Where this skill and the code disagree, the code is right. Fix the skill in the same change. The commands that
re-derive each claim, the "You changed → Update" table and the path check are in `references/maintenance.md`.

When this skill teaches you a ruling, trap or workflow fact, write it down in the same change. `AGENTS.md` says where.
If one file owns the rule, write a comment at the code. Otherwise write it in this skill, or in a `docs/rulings/` file
that `references/rulings.md` indexes. A memory file is a pointer to this skill, not a second copy.
