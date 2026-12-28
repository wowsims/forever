# EV-0161: Revelation on paladin and warrior tanks, and the other listeners that hear an item's spell

- Claim: On a paladin tank, Shieldsworn's strike (Holy Shield 456544, spell level 30) rolls Enchant Weapon - Revelation
  (8217) at the level ramp's share and Blessing of Sacrifice's moved damage rolls it; shield spikes, Holy Shield's
  damage on a block, Retribution Aura and Consecration roll nothing, and no warrior gains a Revelation buff. An item's
  magic spell also rolls the paladin's Vengeance, as it rolls Revelation (EV-0149). Insight (enchant 8216) rolls when
  the wearer casts a spell of a school other than physical and no melee or ranged attack, at the share of its chance
  the spell's level gives, as Revelation's does (EV-0149); an item's or a consumable's use rolls at its use spell's
  level, whatever the school. A buff of ten minutes or more, a permanent one, a spell with no level, Prayer Beads
  Blessing and a spell that suppresses caster procs (Hunter's Mark) roll none, Life Tap 9% where a damage spell reads
  35% (EV-0229), and a spell's own landing rolls nothing past its cast. Holy Strike, a melee attack of the Holy school,
  rolls at its landing. Insight also rolls on the hits of what the wearer's spells set off (a channel's ticks,
  Lightning Shield's orb, Touch of Weakness, Prayer of Mending's bounces) and of what an equip effect's proc or a
  weapon imbue casts, at their level share, and not on a periodic tick, a damage shield, a trap, Shadowguard,
  Judgement of Light's heal or Lightning Overload's copy.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the paladins and warriors wearing 8217 in either hand
  or gaining a Revelation buff in 110 reports, the paladins with Crest of Retribution damage and Vengeance in 4 reports,
  and the wearers of 8216 in 6 reports; one report is in the first two sets, so the Reports section lists 119. All
  fights.
- Game build: 1.60.1.70888, 1.60.1.70938 and 1.60.1.70938 or 70959 by event time against the time the CDN first
  listed each build (70959 on 2026-11-17 15:19 UTC), as in EV-0149; the Revelation section has the procs on each. The
  hotfix each player ran is not recorded.
- Date: 2026-11-11 to 2026-11-20
- Pull request: #1135
- Later count: Insight on an item's spells, imbue hits and Lightning Shield's orb, §Count of the 2026-11-10 to
  2026-11-28 reports; Insight on an item's spells and uses, §Count of the 2026-11-07 to 2026-12-02 reports

The proc, the roll and the level ramp are EV-0149's. A proc is an application or a refresh of the class's Revelation
buff on the wearer. A roll is a landed hit of the wearer that does not crit.

## Revelation on paladin tanks

Take every paladin and warrior who wears 8217 in either hand or gains a Revelation buff. Use the Warcraft Logs reports
up to 2026-11-20 09:36 UTC. Count a paladin as a tank in a report only where they cast Holy Shield or carry Righteous
Fury. The result is 2,922 procs in 110 reports, with events from 2026-11-11 12:10 to 2026-11-20 09:36 UTC, US, EU and CN
regions. Count a hit apart here when it is a landed non-crit hit of the wearer. No hit of a spell known to roll may fall
from 400 ms before it to 400 ms after it. The known spells are:

- The cast spells.
- Seal of Light's heal.
- Crest of Retribution.
- Krol'dok Resolve.
- The other item spells with the magic defense type.
- Shieldsworn's strike.

Count a proc within 60 ms after the hit.

| Hit                                              | Hits counted apart | Procs |
| ------------------------------------------------ | -----------------: | ----: |
| Blessing of Sacrifice 20729, the damage it moves |                195 |    19 |
| Shield Spike 1308777                             |             13,204 |     0 |
| Mithril Shield Spike 9782                        |             14,235 |     0 |
| Thorium Shield Spike 16624                       |             14,021 |     9 |
| Holy Shield on a block 1239570                   |             39,537 |     6 |
| Retribution Aura 10301                           |             88,145 |     8 |
| Consecration 1280349                             |            144,973 |     5 |
| Holy Strike 10333                                |             17,299 |     0 |
| Seal of Fury 20418                               |             69,857 |     0 |
| White swings                                     |            105,835 |     1 |

Blessing of Sacrifice's moved damage logs as the paladin's damage on the blessed player. Its rows have the magic defense
type and spell level 46 and 54. The spikes' rows deal their damage from the aura's own trigger and have no defense type.
The Thorium spike's 9 procs sit at the damage shields' rate.

Shieldsworn's strike 456544 is a spell of its own. A Holy Strike casts it while Holy Shield is up. Count it apart from
the other rolling spells, by the Holy Strike rank beside it. That rank stands in for the wearer's level:

| Holy Strike rank | Strikes | Procs | Chance |
| ---------------- | ------: | ----: | -----: |
| 2495             |     156 |    10 |  6.41% |
| 5569             |     495 |    35 |  7.07% |
| 10332            |     549 |    10 |  1.82% |
| 10333            |  13,838 |   114 |  0.82% |

At the top rank that is the tenth of the chance the level ramp gives a spell of level 30 at 60.

Put each proc to the first of these sources that has a hit of the wearer. The window runs from 400 ms before the proc to
50 ms after. Procs by source:

- Cast spells 605.
- Seal of Light 55.
- Crest of Retribution 1,440.
- Krol'dok Resolve 444.
- Other item spells 147.
- Shieldsworn's strike 184.
- None of them 47.

Procs by build window: 70888 6, 70938 1,426, 70938 or 70959 1,490.

Warriors: 7 wear 8217, one of them a tank, and none gains a Revelation buff of any class.

## Other listeners on an item's spell

Vengeance, which can proc from procs and hears spell hits, rolls on an item's magic spell.

- Vengeance (talent 20049, buff 20050, logged as Conviction) on the 4 paladins in 222 reports with Crest of Retribution
  damage who have the talent. Only an application and a new stack are logged. Keep crits with the buff at 1 to 4 stacks
  and no other crit of the wearer within 300 ms. Count a stack within 60 ms after such a crit. By source:
    - White swings 77 of 77.
    - Flame Wrath 16559 14 of 14.
    - Shadow Bolt 17483 8 of 8.
    - Flame Lash 27655 4 of 4.
    - Smokey's Lighter 17283 3 of 3.
    - Consecration 0 of 319.

    No Crest of Retribution crit falls with the buff at 1 to 4 stacks.

- Insight (enchant 8216, trigger 1248758, buff 1299796) on an item's spells, Flametongue and Frostbrand Attack and
  Lightning Shield's orb: §Count of the 2026-11-10 to 2026-11-28 reports and §Count of the 2026-11-07 to 2026-12-02
  reports.

## Reports

1DVFRby49Pg2tpzG, 1MA3qWLGa8v2hdXP, 1QRqZbYKXAmfD4gc, 1gzMYWQmFdtTJXcb, 1z6PXMGdQBDvrCqx, 26NKMABVWZ1CY3HP,
2Cg8R4ZMz7HV3rfN, 2PfTacjwkD9xJtzd, 2ghMyWmCFVtzTGv9, 3pBbkwHZcVYJdavj, 4Tb63aXJykLnKWgN, 4azX71FvCjQgmJkc,
4hHBvakRnT7p1GVK, 6CqXJpKNPtB2YhL7, 6QMFGaq7Ptjmyn1C, 7KZzkbdXjBHGWQJa, 7mFKVrW6QLHy3fgk, 8HxyMGJQwXNFPBAZ,
9R8rhcAwz6V17fpF, 9h3cXRZ7LfM6gPwb, AKQPn8Ha7wG1XJVv, ARwPXzLJk78HgVQq, C8hLYZf7Tdgz46DN, CA9rN6hjpPHFdMvB,
CqPk8KgFWYTMnw3D, D9frqPV8dam7B1AM, DZCc2gtwhW3FBKyx, FaBKy41kwpxCRGfr, GDzTwLKkX42ZpVvn, GP4zxdtkFDcA7LhW,
GWMx4hcJFCYHR6dk, HwyJMCLKfbY1PkmG, JctLn6NBFx2rwGjv, JfwkMdTjLaDtVpXz, JpMACkXNqrQjbBaF, KNtHCAPd97ZMTLBf,
KfjzWvhFNCDMLPwx, KjMFGvmkR7LDYz8y, Ky6k1d7mP2zVXWpt, Mg2ay1xDjkYpBqRX, N9PGBMt7faY6W2J8, NTJzVdMZBQDaqG83,
NXMZV9xjvWpB7GtP, NbMzcKyJPVYBDpnh, NtkdG1bPK9TBCDfH, Nxznkwgt78HVyvPC, P28Rgzc6kWVXNhwj, P3QtFzTLVp1aWBbA,
QczFgrTbG4CPpB3n, RJXQC67jbzATWdx1, Rk1qQxgLcZPmpBaf, RwPHNk3B6fMGvQcV, TQtaGPBgpC1KZy7c, TqDxtfJKXPCLk3zG,
V4b63zWRYL8yZmtc, VYBjgJx8aZtRhmpy, VgvHznLqA3PhXQjN, VqAygFH69PTC8Y7w, X4wDxLvF3YgfyKW7, XAMgrj3C9JLh1Kzc,
XG8yAaRFZnYbJCth, Xa6zFyNWmYdp3BZL, Xagb2QHKCf6rDwA9, Xhz8p6yB7bYqFaJ2, Z4VAmgDfJ9GPFjtc, Z6Xm92K3zgfrqM84,
ZAcmWFYBpjPJ7VKL, ZTGq13h7DH2bYrNw, ZkgVjD9fcKFP8bnL, aYtRFrf3kGAwxq1c, bNZvk628gXLz7t3c, bQw4YVFNJZBt2THG,
bahZczXqfLk3pQR2, bx9rg8PMj4ACT6Dp, dCFnA2kaP9MVYNhc, dwJNZnKW3ApzMCf6, f6mp4yJZwxAR7NLz, fFd4BgHwTaWXqJkp,
fTx6mHq2par1RPJX, gBDMLv8J1K7nqkpd, hDJKcgjxvWQfHt9M, hVJ6Km2AGkLPdt8B, hYjVWRNBGDKLxTpc, hZPWBMjdQgVJp4AK,
hfJzLYkNGarbVvWK, kVY4TxntBWArNjyK, kaPpXgt1bWJBr4z2, kph1Df7CqFVxQ2PW, mAW1KFR9YP8r3bNx, mahRZxnfrQ2N4jKL,
mbpQYGL8jaqgdrAz, mhZ8WvgabzLwD9FK, nLAb7KXamThYCp6d, pHqbZzVRTWy3N2nv, pzK2aRDNyrBG3AWX, q9K4Zv2mk3dnGaAP,
qgKwp4NVTZYJAzv8, qkctgyRMaFxXVnmz, rRG9MzWL4dQJ38hc, rpGZKzCgPdfm6RWM, rwxL1aVmWyBYA89g, tgd6xBMhfQvDq4K2,
tpKhjLGfwCzb6dA2, vdD1pLX6tkMamzqn, wvDFQB4cjG1dLyTh, x3njCmpkVYf7WDgh, ynL7Gb2MpkZT46j3, z7jmPBaWv4TQJ2AF,
zFXxNAn69HBGRaqg, zpw3WxckYDjXBJRy, DrnNChtLJb8pmAVd, GJwfBzhCqj6HtLKn, M3C87Yx2fKTvzgJ1, Tx7MPH9f8Ga6hdrF,
c1WPVLQ6Xw29RTCZ, vGJMahXtgTzFRmCQ, 6CN9XfdkHq148yZQ, Hwq97xLh6gv8ZPrY, qQ4BrAY1Xjh8Hfvy.

## Count of the 2026-11-10 to 2026-11-28 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every player whose gear lists enchant 8216: 4,858
  players in 4,073 reports. The report codes are in the scripts' inputs and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139 by each report's region and start, against the time the CDN first listed
  each build (EV-0226 lists them). The hotfix each player ran is not recorded.
- Date: 2026-11-10 to 2026-11-28
- Pull request: #1289

Insight on an item's spell, an imbue's hit and an item's use: §Count of the 2026-11-07 to 2026-12-02 reports. The
count this section first held tested the lockout from the roll's own time and took a gain only after the roll, which
leaves out a roll whose gain the log writes a few milliseconds before its hit, so it read every roll that gains as
none. The tables below test the lockout from 75 ms before the roll and take a gain on either side. No Insight wearer's
poison hit, and no Insight wearer with Barovian Family Sword, Skullforge Reaver, Demonfork, Sul'thraze the Lasher or
Demon Forged Breastplate, is in the reports.

By the kind of event, against a placebo. Each of the wearer's events counts when the lockout is ready and no event of
another ability of the wearer's falls within 500 ms of it, ticks included. It gains when an apply of 1299796 falls
within 75 ms either side; the placebo counts a gain 250 to 400 ms after it instead, a window as wide where nothing of
the wearer's happens. A kind that rolls Insight reads well above its placebo; one that only shares a moment with what
rolls it reads near it. A cast's own landing at the same moment counts as the cast.

| Event                                                                  | Events  | Gains  | Rate  | Placebo |
| ---------------------------------------------------------------------- | ------- | ------ | ----- | ------- |
| Cast of a spell costing something, landing at once                     | 113,175 | 23,323 | 20.6% | 0.00%   |
| Cast of a spell costing something, landing later (travel, cast time)   | 118,829 | 26,833 | 22.6% | 0.02%   |
| Cast of a spell costing something, landing nothing (buff, totem, aura) | 183,228 | 24,502 | 13.4% | 0.01%   |
| Landing of a cast made up to 3 s earlier                               | 86,870  | 1,573  | 1.8%  | 0.60%   |
| Cast of a free spell, landing nothing (Water Shield 0 of 10,051)       | 29,599  | 197    | 0.67% | 0.00%   |
| Wand Shoot's cast                                                      | 68,004  | 4      | 0.01% | 0.09%   |
| Channel's cast, free in the row (Penance, Arcane Missiles)             | 27,286  | 11,679 | 42.8% | 0.00%   |
| Channel tick (Blizzard, Hurricane, Rain of Fire, Hellfire Effect)      | 8,022   | 2,009  | 25.0% | 0.00%   |
| Lightning Shield's orb                                                 | 260     | 67     | 25.8% | 0%      |
| Touch of Weakness                                                      | 44      | 15     | 34.1% | 0%      |
| Prayer of Mending's bounce                                             | 3,330   | 493    | 14.8% | 0.18%   |
| Shadowguard                                                            | 39      | 0      | 0%    | 0%      |
| Lightning Overload's copy (408477, 408475)                             | 117     | 0      | 0%    | 0%      |
| Periodic tick, damage                                                  | 48,905  | 149    | 0.30% | 0.09%   |
| Periodic tick, heal                                                    | 608,635 | 1,549  | 0.25% | 0.15%   |
| Damage shield (Retribution Aura, Thorns)                               | 7,221   | 15     | 0.21% | 0%      |
| Consecration's pulse                                                   | 3,081   | 1      | 0.03% | 0.06%   |
| A trap's hit                                                           | 145     | 1      | 0.69% | 0%      |
| Frenzied Regeneration's heal                                           | 159     | 0      | 0%    | 0%      |
| Item, enchant or imbue spell                                           | 477     | 6      | 1.3%  | 0%      |
| Melee or ranged hit                                                    | 6,321   | 66     | 1.0%  | 0%      |
| On-use item's cast, not a consumable                                   | 4,144   | 179    | 4.3%  | 0%      |
| On-use consumable's cast                                               | 2,917   | 26     | 0.89% | 0%      |

The cast rule, by the spell's row, over the costed and free casts with 100 lone casts or more: a rule by school
(physical none), defense type (ranged none, melee at its landing), duration (ten minutes or more none) and the level
share agrees with the logs on 261 spells and differs on 40. Of those 40, 19 are low ranks the wearers below 60 cast,
which the level share at the wearer's own level rolls; 3 are long buffs reading 7% to 9% (Aspect of the Hawk, a rank of
Mark of the Wild, a rank of Thorns); and 18 are Hunter's Mark and spells the sim never casts (resurrections, Mind
Soothe, Mind Vision, Levitate, weapon oils, potions, quest items); the rule that tested a cost agreed on 217 and
differed on 84. Physical spells read none: the forms (Cat Form 3 of 818, Dire Bear Form 0 of 93), Dash, Prowl and the
racials; a melee or ranged attack reads none (Swipe 0 of 664, Maul 0 of 357, Raptor Strike 0 of 212, Arcane Shot 0 of
334, Multi-Shot 0 of 197), and Holy Strike reads 57 of 299 when it lands and 0 of 42 when it does not. A free spell
rolls as a costed one does: Barkskin 51 of 344, Dark Sacrifice 25 of 145, Power Infusion (spell level 40) 87 of 583.
Life Tap reads 65 of 1,433 and Hunter's Mark 0 of 1,132, whose row suppresses caster procs. The heals the wearer casts
whose cast the log does not show read as casts (Chain Heal 144 of 605, Prayer of Healing 37 of 178).

By the cast spell's level, the wearers at level 60, costed casts that land:

| Spell level | Gains  | Casts   | Rate  | Level share |
| ----------- | ------ | ------- | ----- | ----------- |
| 0 to 27     | 42     | 12,858  | 0.3%  | 0           |
| 28 to 31    | 12     | 1,043   | 1.2%  | 0.1         |
| 32 to 35    | 709    | 8,893   | 8.0%  | 0.3         |
| 36 to 39    | 188    | 1,551   | 12.1% | 0.5         |
| 40 to 43    | 1,282  | 7,417   | 17.3% | 0.7         |
| 44 to 47    | 1,369  | 6,297   | 21.7% | 0.9         |
| 48 to 63    | 33,748 | 134,403 | 25.1% | 1           |

By the buff's duration, magic casts at the full level share:

| Duration         | Examples                                                                                                     | Rate         |
| ---------------- | ------------------------------------------------------------------------------------------------------------ | ------------ |
| 2 to 5 minutes   | Hex of Weakness 111 of 328, Windfury Totem 638 of 4,287, Mana Spring Totem 453 of 2,889                      | 8% to 34%    |
| 10 to 60 minutes | Inner Fire 66 of 3,533, Thorns 132 of 2,745, Power Word: Fortitude 35 of 3,065, Mark of the Wild 20 of 1,457 | 0% to 5%     |
| Permanent        | Devotion Aura 1 of 69, Ghost Wolf 4 of 2,117                                                                 | 0.2% to 1.4% |

## Count of the 2026-11-07 to 2026-12-02 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every player whose gear lists enchant 8216 or who
  gains buff 1299796: 9,875 players in 7,694 reports, counted at level 60. The report codes are in the scripts'
  inputs and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139 by each report's region and start, against the time the CDN first listed
  each build. No hotfix export touched 1248757, 1248758 or 1299796; the hotfix each player ran is not recorded.
- Date: 2026-11-07 to 2026-12-02
- Pull request: #1289

A moment is the wearer's casts, hits and heals within 10 ms of each other. It counts from 45 to 75 s after the
wearer's last gain of 1299796, testing the cooldown from 75 ms before the moment, so the enchant is still worn, and it
gains when an apply of 1299796 falls within 75 ms of it. Counted without the 75 s end, a weapon proc reads the moments
after the wearer took Insight's weapon off: no wearer of Flame Wrath, Axe of the Deep Woods or Sul'thraze the Lasher
has 8216 on it, and their procs read 1 of 88 that way.

The hits and heals of an item's, an enchantment's or an imbue's spell, at moments that hold one such hit and nothing
else of the wearer's but swings, shots and physical, melee or ranged attacks, with no other moment within 500 ms that
holds more than those. A periodic tick is no moment, so a damage over time counts by its first hit.

| Spell                                                | Spell level | What casts it               | Moments | Gains | Rate               |
| ---------------------------------------------------- | ----------: | --------------------------- | ------: | ----: | ------------------ |
| Flame Lash 27655                                     |          60 | Heart of Wyrmthalak's equip |     248 |    86 | 34.7% [29.0, 40.8] |
| Grace of the Seven 1300891                           |          60 | The Hammer of Grace's equip |      14 |     8 | 57.1%              |
| Frostbrand Attack 16353                              |          58 | the shaman's weapon imbue   |     113 |    41 | 36.3% [28.0, 45.5] |
| Flametongue Attack 10444                             |           1 | the shaman's weapon imbue   |   6,691 |    56 | 0.8%               |
| Flametongue Attack 16368                             |           1 | Flametongue Totem           |      72 |    16 | 22.2% [14.2, 33.1] |
| Fire Shield 11771, 11770 and 8316                    |    24 to 54 | the Imp's damage shield     |     285 |     0 | 0%                 |
| Ancient Power 1265634, Grounded Electroshock 1315996 |        none | an equip effect             |     361 |     0 | 0%                 |

By spell level, every such spell that is not physical: level 48 and up 137 of 644 (21.3%), 28 to 47 0 of 27, 0 to 27
73 of 6,976 (1.0%), no level 0 of 370. Physical ones read 300 of 5,294 (5.7%), the false credit of the swings they
come with. Flametongue Totem's attack, at spell level 1, reads well above that and is not explained; the shaman's own
Flametongue Weapon, at the same level, reads none.

An item's or a consumable's use, at a cast with nothing else of the wearer's within 400 ms, by the use spell's row:

| Use spell                                                      |     Spell level | Duration  | Casts | Gains | Rate               |
| -------------------------------------------------------------- | --------------: | --------- | ----: | ----: | ------------------ |
| Serenity 1291103                                               |              60 | 15 s      |   483 |   121 | 25.1% [21.4, 29.1] |
| Second Wind 15604                                              |              60 | 10 s      |   229 |    63 | 27.5% [22.1, 33.6] |
| Burst of Knowledge 15646                                       |              60 | 10 s      |   132 |    41 | 31.1% [23.8, 39.4] |
| Mana Spring Totem 24854                                        |              50 | 24 s      |    54 |    15 | 27.8%              |
| Demonic Rune 16666 and Dark Rune 27869                         |              58 | none      |    40 |     9 | 22.5%              |
| Major Healthstone 11732                                        |              58 | none      |    11 |     5 | 45.5%              |
| Replenish Mana 10058 and 10057                                 |       58 and 48 | none      |    27 |     9 | 33.3%              |
| Prayer Beads Blessing 24354                                    |              52 | none      |    95 |     0 | 0% [0, 3.9]        |
| Scrolls (Armor, Spirit, Intellect, Strength, Agility, Stamina) |        50 to 65 | 30 min    |   183 |     8 | 4.4%               |
| Blackhand's Breadth 1318944, Analyzing Weaknesses 1291101      |            none | 20 s      |    45 |     0 | 0%                 |
| Potions, elixirs, oils and food at level 15 or under, or none  | 0 to 15 or none | up to 1 h | 2,154 |     1 | 0.05%              |

A use rolls by its spell's level and duration as a cast does, consumable or not, and its school does not count: the
mana gems and the Healthstone are physical. Prayer Beads Blessing, a level 52 heal with no defense type, reads none and
is not explained.

Judgement of Light's heal on the wearer, at moments that hold it and a swing or a melee attack and nothing else of the
wearer's within 500 ms, counted with the cooldown ready and no 75 s end: 1 gain in 177 moments, where the paladins'
swings with Seal of Light's heal beside them read 12 of 50.
