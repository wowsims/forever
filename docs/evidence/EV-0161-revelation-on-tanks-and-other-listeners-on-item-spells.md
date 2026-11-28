# EV-0161: Revelation on paladin and warrior tanks, and the other listeners that hear an item's spell

- Claim: On a paladin tank, Shieldsworn's strike (Holy Shield 456544, spell level 30) rolls Enchant Weapon - Revelation
  (8217) at the level ramp's share and Blessing of Sacrifice's moved damage rolls it; shield spikes, Holy Shield's
  damage on a block, Retribution Aura and Consecration roll nothing, and no warrior gains a Revelation buff. An item's
  magic spell also rolls the paladin's Vengeance, as it rolls Revelation (EV-0149). It rolls no Insight (enchant 8216), which rolls when the wearer casts a spell of a school other than physical, an
  on-use item's use included, and no melee or ranged attack, at the share of its chance the spell's level gives, as
  Revelation's does (EV-0149). A buff of ten minutes or more, a permanent one, a spell with no level, a consumable's
  use, Life Tap and a spell that suppresses caster procs (Hunter's Mark) roll none, and a spell's own landing rolls
  nothing past its cast. Holy Strike, a melee attack of the Holy school, rolls at its landing. Insight also rolls on
  the hits of what the wearer's spells set off (a channel's ticks, Lightning Shield's orb, Touch of Weakness, Prayer
  of Mending's bounces), and not on a periodic tick, a damage shield, a trap, Shadowguard, Lightning Overload's copy
  or anything an item or an enchantment casts.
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
  2026-11-28 reports

The proc, the roll and the level ramp are EV-0149's: a proc is an application or a refresh of the class's Revelation
buff on the wearer, and a roll a landed hit of the wearer that does not crit.

## Revelation on paladin tanks

Every paladin and warrior who wears 8217 in either hand or gains a Revelation buff, in the Warcraft Logs reports up to
2026-11-20 09:36 UTC. A paladin counts as a tank in a report where they cast Holy Shield or carry Righteous Fury:
2,922 procs in 110 reports, events from 2026-11-11 12:10 to 2026-11-20 09:36 UTC, US, EU and CN regions. Counted apart
here means a landed non-crit hit of the wearer with no hit of a spell known to roll (the cast spells, Seal of Light's
heal, Crest of Retribution, Krol'dok Resolve, the other item spells with the magic defense type and Shieldsworn's
strike) from 400 ms before it to 400 ms after, and a proc within 60 ms after it.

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

Blessing of Sacrifice's moved damage logs as the paladin's damage on the blessed player; its rows have the magic
defense type and spell level 46 and 54. The spikes' rows deal their damage from the aura's own trigger and have no
defense type; the Thorium spike's 9 sit at the damage shields' rate.

Shieldsworn's strike 456544 is a spell of its own that a Holy Strike casts while Holy Shield is up. Counted apart from
the other rolling spells, by the Holy Strike rank beside it, a stand-in for the wearer's level:

| Holy Strike rank | Strikes | Procs | Chance |
| ---------------- | ------: | ----: | -----: |
| 2495             |     156 |    10 |  6.41% |
| 5569             |     495 |    35 |  7.07% |
| 10332            |     549 |    10 |  1.82% |
| 10333            |  13,838 |   114 |  0.82% |

At the top rank that is the tenth of the chance the level ramp gives a spell of level 30 at 60.

Procs by source, each put to the first of these with a hit of the wearer from 400 ms before it to 50 ms after: cast
spells 605, Seal of Light 55, Crest of Retribution 1,440, Krol'dok Resolve 444, other item spells 147, Shieldsworn's
strike 184, none of them 47. Procs by build window: 70888 6, 70938 1,426, 70938 or 70959 1,490.

Warriors: 7 wear 8217, one of them a tank, and none gains a Revelation buff of any class.

## Other listeners on an item's spell

Vengeance, which can proc from procs and hears spell hits, rolls on an item's magic spell.

- Vengeance (talent 20049, buff 20050, logged as Conviction) on the 4 paladins in 222 reports with Crest of Retribution
  damage who have the talent. Only an application and a new stack are logged, so the count keeps crits with the buff
  at 1 to 4 stacks and no other crit of the wearer within 300 ms, and a stack within 60 ms after. White swings 77 of
  77, Flame Wrath 16559 14 of 14, Shadow Bolt 17483 8 of 8, Flame Lash 27655 4 of 4, Smokey's Lighter 17283 3 of 3,
  Consecration 0 of 319. No Crest of Retribution crit falls with the buff at 1 to 4 stacks.
- Insight (enchant 8216, trigger 1248758, buff 1299796) on an item's spells, Flametongue and Frostbrand Attack and
  Lightning Shield's orb: §Count of the 2026-11-10 to 2026-11-28 reports.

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

Insight on an item's spell and an imbue's hit. After each gain of 1299796 the 45 s lockout runs; from its end every one of the wearer's
events that could roll it is a roll until the next gain: a landed direct damage or heal line, one per ability and
millisecond, or a cast other than a white swing. A gain goes to the roll within 75 ms before it, and the stretch is
left out when that millisecond holds rolls of two kinds or another roll falls within 75 ms after the gain. A stretch
with no gain counts its rolls as misses to the fight's end, in a fight where the wearer gains Insight. Melee and
ranged attacks, which Insight's row does not hear, read the false credit this leaves.

| Roll                                                          | Gains | Rolls  | Rate  | 95% range      |
| ------------------------------------------------------------- | ----- | ------ | ----- | -------------- |
| Melee or ranged hit (no roll, the false credit)               | 1,059 | 71,918 | 1.47% | 1.39% to 1.56% |
| Flametongue Attack (spell level 1), wearers at 60             | 7     | 6,756  | 0.10% | 0.05% to 0.21% |
| Flametongue Attack, wearers under 60                          | 7     | 818    | 0.86% | 0.42% to 1.76% |
| Frostbrand Attack 16353 (spell level 58), wearers at 60       | 0     | 50     | 0%    | 0% to 7.1%     |
| Frostbrand Attack, lower ranks, wearers under 60              | 0     | 17     | 0%    | 0% to 18.4%    |
| Lightning Shield's orb 26363 (spell level 56), at 60          | 25    | 277    | 9.0%  | 6.2% to 13.0%  |
| Flame Lash 27655, an item's spell                             | 5     | 187    | 2.7%  | 1.2% to 6.1%   |
| Flame Wrath 16559 and 16560                                   | 0     | 389    | 0%    | 0% to 1.0%     |
| Grounded Electroshock 1315996 (Bolt's Charged Eyeball)        | 0     | 253    | 0%    | 0% to 1.5%     |
| Firebolt 18083                                                | 1     | 69     | 1.4%  | 0.3% to 7.8%   |
| Fireball 18796, Crest of Retribution 17496, Shadow Bolt 17483 | 0     | 25     | 0%    | 0% to 13.3%    |

The orb's hits with nothing else of the wearer within 400 ms, the lockout ready, read 12 gains in 220 (5.5%, 3.1% to
9.3%), where the wearer's lone heals read 25% (Chain Heal 2,862 of 11,212); that count has no gate on the enchant
being worn. Counted the same way, the hits and heals of spells the wearer never casts split by where they come
from: the spells of items and enchantments roll 1 gain in 897, the class's 3,378 in 124,557. Of the class's, what
the wearer's casts set off rolls it, Blizzard's ticks 65 of 826, Hellfire Effect 46 of 575, Prayer of Mending's
bounces 2,981 of 27,218, Vampiric Embrace's heals 35 of 695 and Touch of Weakness 4 of 44, and passive damage and
heals roll nothing: Retribution Aura 5 of 7,051, Thorns 0 of 312, Consecration 1 of 3,560, Shadowguard 0 of 74,
Explosive Trap Effect 0 of 178 and Frenzied Regeneration 0 of 249. No Insight wearer's poison hit, and no Insight
wearer with Barovian Family Sword, Skullforge Reaver, Demonfork, Sul'thraze the Lasher or Demon Forged Breastplate,
is in the reports.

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

At an on-use item's cast, counted as the lone hits above (nothing else of the wearer's within 400 ms, a gain within 75
ms after, the lockout ready), 241 gains fall in 7,768 casts (3.1%). The trinkets read as the wearer's own casts do
(Burst of Knowledge 38 of 138, Second Wind 54 of 205, Serenity 63 of 278), and so do the runes and Healthstones (Demonic
Rune 6 of 20, Dark Rune 2 of 7, Major Healthstone 3 of 12). Potions, oils and explosives read none: Restore Mana 1 of
626, Lesser Mana Oil 0 of 592, Healing Potion 1 of 83, and the grenades, dynamite, bombs and Sapper Charges 0 of 54. The
wearer's own casts with a cost read 18.3% (83,695 of 457,712) the same way, those without one 8.4% (11,779 of 139,502).
