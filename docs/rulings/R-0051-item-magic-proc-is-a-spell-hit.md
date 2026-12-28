# R-0051: An item's magic proc is a spell hit to the listeners that hear procs

- Skill: wowsims-procs
- Code: `sim/common/shared/shared_utils.go`, `spellDataProcDamageSpell` and `attachProcDamage`;
  `sim/paladin/holy_shield.go`, Shieldsworn's strike; `sim/mage/combustion.go`, the charges' listener;
  `sim/rogue/poisons.go`, `sim/shaman/weapon_imbues.go`, `sim/core/buffs/drivers.go`, the poisons' and imbues' hits;
  `sim/common/forever/items_armor.go`, `procDotConfig`, an item proc's hand-built dot; `sim/core/buffs/paladin.go`, Judgement of Light's heal; `sim/core/flags.go`,
  `SpellFlagNotCastByWearer`, and `sim/common/forever/enchants.go`, Insight's listener
- Pull request: #1135, #1289
- Evidence: EV-0149, EV-0161, EV-0226

The shared builders build an item, enchant or set proc's spell from its row. They cover `NewSpellDataDamageProc`, a set
bonus proc, a consumable's combat spell and an absorb's break damage. Such a spell takes `ProcMaskSpellDamage` when it
has the magic defense type and deals its damage as a spell of its own. That holds whether a weapon proc or an equip
proc cast it.

The spell keeps `SpellFlagProc`, so a listener on spell damage hears it only if the listener can proc from procs.
Revelation and the paladin's Vengeance roll on it in game.

A spell with no defense type of its own, such as a shield spike's, keeps `ProcMaskEmpty`. So does Holy Shield's damage
on a block, which `holy_shield.go` builds. None of those listeners rolls on them. A heal a proc casts takes
`ProcMaskSpellHealing` and is heard the same way.

Insight (8216) rolls when the wearer casts a spell of a school other than physical and no melee or ranged attack, at
the share of its chance the spell's level gives, as Revelation's does (EV-0149). An item's or a consumable's use rolls
at its use spell's level whatever the school, and completes a cast for it to hear, which no other cast listener
matches. A buff of ten minutes or more or a permanent one, a spell with no level, Prayer Beads Blessing and a spell that
suppresses caster procs roll none, Life Tap rolls none here where the logs read 9% against a damage spell's 35%
(EV-0229), and a spell's own landing rolls nothing past its cast. A melee attack
of another school, Holy Strike, rolls at its landing. It also rolls, at the level share, on the hits and heals of what
the wearer's spells set off (a channel's ticks, Lightning Shield's orb, Touch of Weakness, Prayer of Mending's bounces)
and of what an equip effect's proc, a set bonus or a weapon enchantment casts (Flame Lash, Frostbrand), and not on a
physical one, a periodic tick or a damage shield. Each spell rolls once a moment, however many targets it reaches, and
two spells at one moment roll once each (EV-0229). A totem's attack, a trap, Judgement of Light's heal,
Lightning Overload's copy and the poisons carry `SpellFlagNotCastByWearer`, which Insight's listener skips (EV-0161).
No Insight wearer's weapon with a chance on hit is in the reports with the enchant on it; its spell takes the item
spells' level share. Shadowguard's strike rolls none by name. No Insight wearer's poison hit is in the reports; the
poisons keep the flag by the owner's ruling.

A proc's damage over time is spell damage whatever defense type its row states: the shared builder gives a row of no
defense type `ProcMaskSpellDamage` when it deals its spell school's damage over time (Barovian Family Sword's Siphon
Health), and an item whose code builds its dot takes it through `procDotConfig` (Skullforge Brand, Demonfork, Demon
Forged Breastplate, Shadow Lash, Cloud of Chained Essence). Bolt's Charged Eyeball rolls on Venomhide Poison's and Cloud
of Chained Essence's ticks, rows with no defense type, at the chance it rolls on every tick, where it rolls nothing on
the damage shields' hits (EV-0226).

A weapon imbue's or a poison's hit is the same: `ProcMaskSpellDamage` with `SpellFlagProc`, since none of their spells
carries Not A Proc. The hits are those of Flametongue Weapon and Totem, Frostbrand, Lightning Shield's orb, rogue
poisons, Shadowguard and Touch of Weakness.

- Lightning Shield's orb rolls Revelation (EV-0149).
- Flametongue Weapon's attack rolls Revelation only at low levels, and none from about level 32 up, as its spell level
  of 1 gives (EV-0149).
- Flametongue Totem's crits give Vengeance as Fiery Weapon's do (EV-0226).

Revelation and Vengeance can proc from procs. Bolt's Charged Eyeball cannot, so it hears no hit of Instant Poison,
Lightning Shield, Shadowguard or Touch of Weakness. The rest follow from the game files.

A hand-written listener can test `ProcMaskSpellDamage` itself, rather than through a `ProcTrigger`. If its spell cannot
proc from procs, make the listener leave out `SpellFlagProc` spells too, as Combustion's does.

Not settled:

- An on-use item's direct spell, an explosive's and a hand-written item spell (`NewProcDamageEffect`, Force Reactive
  Disk) keep the mask their code gives them.
- A modifier keyed on the mask (Shatter, Fire Power) reaches an item's magic proc or an imbue's hit with no
  measurement behind it.
