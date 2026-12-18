# Overrides

`tools/database/overrides/spell_overrides.go` holds the numbers the store carries that the game files
do not state. One row per number:

```go
{
	SpellID: 23686,
	Field:   PPM,
	Value:   1,
	Reason:  "Darkmoon Card: Maelstrom: column reads 100, tooltip says 'Chance to strike'",
	Source:  "EV-0283",
},
```

The next reader weighs the number against `Reason` and `Source`, and the generator refuses a row without
a reason. `Source` names where the number came from:

- For a value that is not a proc rate: `tooltip`, `owner decision` or another note.
- For a hand-kept proc rate: one of `vanilla-carryover`, `tbc-carryover`, `observed` or the id of a measurement on
  Forever, `EV-<n>` (`docs/evidence/README.md`). An `observed` rate is measured here from too few logs to call final.

The generator refuses any other `Source` on a rate. Only an evidence id counts as measured. A carry-over or an
`observed` rate is listed as unvalidated on the gear it reaches.

Every field names a rule the generator checks before it writes the value, so a stale override lasts
until the next regeneration at most:

|                                   |                                                                                       | stale when                               |
| --------------------------------- | ------------------------------------------------------------------------------------- | ---------------------------------------- |
| `PPM`                             | procs per minute, onto `Spell.RPPM`                                                   | the spell gets a `SpellProcsPerMinuteID` |
| `FlatThreat`                      | threat the tooltip states without a number                                            | the spell gains a threat effect          |
| `ThreatPerSpellLevel`             | flat threat of the value times the rank's spell level, onto `Spell.FlatThreat`        | the spell gains a threat effect          |
| `APCoefDirect` / `APCoefPeriodic` | an attack power coefficient the game files keep in script                             | the game files state one on that effect  |
| `APCoefThreat`                    | the attack power share of the threat effect                                           | the game files state one on it           |
| `SPCoefDirect`                    | a spell power coefficient the direct effect does not state                            | the game files state one on that effect  |
| `ProcChancePct`                   | a whole percentage onto `Spell.ProcChance`                                            | the tooltip states a chance of its own   |
| `DurationMs`                      | an aura duration                                                                      | the game files state a `SpellDuration`   |
| `ICDMs`                           | the ICD between two procs, onto `Spell.ICDMs`                                         | the spell gets a `ProcCategoryRecovery`  |
| `StatMask`                        | the stats of an `A_MOD_TOTAL_STAT_PERCENTAGE` effect, onto its second misc value      | the effect states either misc value      |
| `Hint`                            | the `ProcHint` bits the tooltip's wording did not yield                               | -                                        |
| `ProcClassMask`                   | the proc effect's class mask word, where the game files' names no spell of the family | the effect states the same word          |

The generator also refuses two cases that have nothing to do with the field:

- An override names a spell the store does not carry.
- Two overrides set the same field on one spell.

Every applied override leaves an `// override: <field> <value> -- <reason>` comment on the row it wrote to. So the
generated store shows which numbers are not the game files'.

If a `PPM` override sits on the spell an item or enchant proc is routed through, the proc loses its
`states no rate` refusal. The routing spell is the `TriggerSpellID` of the proc's commented-out registration, the id on
its `// trigger N` line. If that was its only refusal, the proc registers. The spell it is routed through depends on the
kind of proc:

- A combat enchant (Effect 1) or a chance-on-hit item effect: the combat spell itself, such as Fiery Weapon's 13897 or
  Unholy Weapon's 20006. It is not the spell that grants the enchant. The rate is measured on the hits of the weapon
  carrying it (`NewDynamicLegacyProcForEnchant(id, ppm, 0)`, or `...ForWeapon` for an item).
- An equip aura (Effect 3): the aura carrying the proc trigger (Revelation's 1248806), not the spell it
  triggers (1248808) nor the grant (1248805). The rate is measured on the aura's own proc mask. So an aura
  whose flags decode to no mask stays refused as `no proc mask to measure its rate on`.

A procs-per-minute enchant proc rolls on weapon hits only. Its mask keeps its melee and ranged bits,
and a spell or heal hit never procs it. `dpmForMask` strips the other bits for every enchant.
`spelldata.EnchantAuraUnsupported` refuses a rate on an equip aura that hears only spells, as
`a procs-per-minute rate hears no weapon hits in this mask`. So the aura stays listed and does not register a proc
that would never fire. If the game does let spells proc an enchant, state it as an exception there, by enchant. There
is none today. A stated chance (Fiery Blaze 36's 15%, Insight 8216's 35%) is not a rate, and it hears what its spell
says.

Revelation 8217 stays listed. Its rate is scripted, and the game files do not state it. Trigger
1248806's `ProcChance` 100 is the sentinel beside the tooltip's "a chance", and its effect entry
resolves no stats from 1248808.

A rate follows the weapon the enchant sits on. A weapon enchant, ranged ones included
(`NewDynamicLegacyProcForEnchantWithMask`), rolls only on the hand carrying it, at that weapon's speed.
An item swap moves it with the weapon. An enchant on something other than a weapon (armor, a cloak,
a shield or a held-in-off-hand item) is priced off the main hand. `NewLegacyPPMManager` prices
every mask but the off hand's and the ranged one's at the main hand's speed.

Where a combat spell and an aura apply the same spell (Crusader), the slot whose spell states a rate is
the one kept. So putting the override on the combat spell keeps the combat spell. After adding a row,
run `gen_spelldata` and then `gen_db`, which classifies the procs out of the store compiled into it.
`TestEnchantProcRoutingTakesAPPMOverride` in `tools/database` and `TestSpellDataProcTakesAPPMOverride`
in `sim/common/shared` pin both halves on those three rows with a rate that exists only in the test.
`TestEnchantAuraPPMFollowsItsWeapon` beside the latter pins the routing by slot, and
`TestEnchantPPMFollowsTheEnchantedWeapon` in `sim/core` pins the move across an item swap.

`overrides.AreaBonuses` is the second table in the same file. It is for an effect whose tooltip says it is
doubled in some kind of area, at a time of day or in water. Examples are Molten Fury's "This effect is doubled in
Volcanic areas" and Moonwoven's "This effect is doubled at Night".
The table covers such an effect while the game files state no companion row for it. It also covers an effect whose
companion row names no area and is linked by no other row. A row names the `proto.AreaType` values (any one of them counts), the factor on the effect's amounts and the factor on its duration.
These go onto `Spell.AreaBonusTypes`, `AreaMultiplier` and `AreaDurationMultiplier`. `row.AreaBonus()` reads them as two
`core.AreaBonus` values, which `character.RegisterArea` turns into the factors in the encounter and lists on the stats
sheet. The override is stale once the spell states a `RequiredAreasID` of its own. The on-use stat actives that
`shared.NewSimpleStatActive` registers read the area bonus. So do the on-use resource gains that
`shared.NewSpellDataEnergizeOnUse` registers, and the set bonuses `shared.ParsedSetBonus` parses. An equip spell whose
stats fold into its item keeps the single amount in the item's `stats`. `gen_db` writes the rest to the item's
`areaStats`, which holds one area per spell. A proc chance the tooltip says is doubled has no reader yet.

`overrides.VersusBonuses` is the third table. It is for a spell whose tooltip says it deals, restores or procs N times
as much against some creatures. Examples are "Deals $s2 times as much damage to Plants" and "Attacks against Dwarves
are $s2 times as likely to activate this effect". No column names that factor. A row names the mob types and creature
families, and the effect whose base points are the factor. Where no effect states a factor, the row carries a
`Multiplier` of its own (Gloves of Holy Might's tripling). These go onto `Spell.VersusEffectIndex`,
`VersusMultiplier`, `VersusMobTypes` and `VersusFamilies`, and `row.VersusBonus()` reads them.
`shared.RegisterVersus` hands the bonus to a spell and the stats sheet. The generator refuses two kinds of row:

- A row whose effect no longer holds a factor above 1 on an `E_NONE`, `E_DUMMY`, `A_DUMMY` or trigger effect.
- A row with a `Multiplier` once the game files state a factor above 1 on an `E_NONE`, `E_DUMMY` or `A_DUMMY` effect.

A consumable's spells take these overrides like any other spell's. The lists that add, remove or replace a
consumable itself are in [Consumables](../consumables.md).

`tools/database/overrides/extra_spells.go` is another hand-kept list. It holds spells the generator force-includes
although no class, item, enchant or set reaches them, such as a spell a server script casts or a summoned
creature's own spell. Each entry states a reason and a source like an override, and the generator refuses one without
a reason. The extras are added while the store renders. So adding one without regenerating fails the check rather than
shipping a store that does not match its source.

`overrides.HandTriggers` (`tools/database/overrides/hand_triggers.go`) links a spell to one a
server-side handler casts off it, which no effect, `$<id>` token or skill line names. The store adds
each link to `Triggered()` and `Drivers()` beside the edges the effects state. The closure follows the link, so the
linked spell is carried. Caustic Smog Potion's cloud 1252526 creates an area trigger and nothing else. The link to
1252543 is what lets `shared.DamageCloudOf` find the damage it puts on the enemies inside. An entry states a reason and
a source, and the generator refuses one without a reason. It also refuses an entry the game files have caught up with.
Once an effect of the spell states the linked spell as its `TriggerID`, the regeneration fails. The failure reads
`the hand trigger ... is stale` and stays until the entry is removed.

`overrides.EffectStatAuras` (`tools/database/overrides/effect_stat_auras.go`) maps an item to the stacking aura that
holds its stats. It covers an item whose spells reach no aura with its stats. The server applies the stacks, and no
effect or `$<id>` token names them.
`dbc.ItemEffectStats` walks the aura with the item's spells, and the gear picker's stat filter reads the result as the
item's `effect_stats`. Each entry says why on its line. Once the item's spells reach the aura, `gen_db -gen=db` stops
with `its entry in overrides.EffectStatAuras is stale`. Remove the entry then.
