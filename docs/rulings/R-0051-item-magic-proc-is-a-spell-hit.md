# R-0051: An item's magic proc is a spell hit to the listeners that hear procs

- Skill: wowsims-procs
- Code: `sim/common/shared/shared_utils.go`, `spellDataProcDamageSpell` and `attachProcDamage`;
  `sim/paladin/holy_shield.go`, Shieldsworn's strike; `sim/mage/combustion.go`, the charges' listener;
  `sim/rogue/poisons.go`, `sim/shaman/weapon_imbues.go`, `sim/core/buffs/drivers.go`, the poisons' and imbues' hits
- Pull request: #1135
- Evidence: EV-0149, EV-0161, EV-0226

An item, enchant or set proc casts a spell that the shared builders build from its row. The builders cover
`NewSpellDataDamageProc`, a set bonus proc, a consumable's combat spell and an absorb's break damage. That spell deals
its damage as a spell of its own. If the spell has the magic defense type, it takes `ProcMaskSpellDamage`, whether a
weapon proc or an equip proc cast it.

The spell keeps `SpellFlagProc`, so a listener on spell damage hears it only if the listener can proc from procs.
Revelation, Insight and the paladin's Vengeance roll on it in game.

A spell with no defense type of its own, such as a shield spike's, keeps `ProcMaskEmpty`. So does Holy Shield's damage
on a block, which `holy_shield.go` builds. None of those listeners rolls on them. A heal a proc casts takes
`ProcMaskSpellHealing` and is heard the same way.

A weapon imbue's or a poison's hit is the same: `ProcMaskSpellDamage` with `SpellFlagProc`, since none of their spells
carries Not A Proc. The hits are those of Flametongue Weapon and Totem, Frostbrand, Lightning Shield's orb, rogue
poisons, Shadowguard and Touch of Weakness.

- Lightning Shield's orb rolls Revelation (EV-0149).
- Flametongue Weapon's attack rolls Revelation only at low levels, and none from about level 32 up, as its spell level
  of 1 gives (EV-0149).
- Flametongue Totem's crits give Vengeance as Fiery Weapon's do (EV-0226).

Revelation and Vengeance can proc from procs. Bolt's Charged Eyeball cannot, and it hears no hit of Instant Poison,
Lightning Shield, Shadowguard or Touch of Weakness. The rest follow from the game files.

A hand-written listener can test `ProcMaskSpellDamage` itself, rather than through a `ProcTrigger`. If its spell cannot
proc from procs, make the listener leave out `SpellFlagProc` spells too, as Combustion's does.

Not settled:

- An on-use item's spell, an explosive's and a hand-written item spell (`NewProcDamageEffect`, Force Reactive Disk)
  keep the mask their code gives them.
- A modifier keyed on the mask (Shatter, Fire Power) reaches an item's magic proc or an imbue's hit with no
  measurement behind it.
- Whether Insight (8216) rolls on an imbue's or a poison's hit. The sim lets it do so from its spell's Can Proc From
  Procs (EV-0161 reads 8 of 1,093 lone Flametongue and Frostbrand hits).
