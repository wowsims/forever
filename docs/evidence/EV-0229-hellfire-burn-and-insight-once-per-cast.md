# EV-0229: Hellfire's burn on the caster, and Insight rolling once per cast

- Claim: Hellfire's burn on the caster (effect 2 of the channel row, 11684 at rank 3) takes the caster's Fire damage
  done modifiers and crits for the caster's spell crit damage, ×2 with Ruin and ×1.5 without. Enchant Weapon - Insight
  8216 rolls its trigger 1248758 once per cast, on a heal or a hit, however many targets the cast reaches, and a
  hit of a spell 40 or more levels under the wearer rolls nothing. An Arcane Missiles channel rolls it at its start and
  at each missile's cast.
- Sources: a combat log of a group (Flexi): three warlocks at level 60 (Destruction and Demonology with Ruin 5,
  Affliction without Ruin, Affliction and Destruction with Ruin 5 on Hellfire rank 2), and three Insight wearers, a
  Restoration and Balance druid, a Restoration shaman and a Holy priest below level 60
- Game build: 1.60.1.71091 until 2026-11-25 19:11 UTC and 1.60.1.71139 from 20:16 UTC, after hotfix push 114399,
  relogged
- Date: 2026-11-25 14:33 to 2026-11-26 03:51 UTC
- Pull request: #1280
- Later count: Insight by spell level, §Count of the 2026-11-29 to 2026-11-30 logs
- Later count: Insight on Arcane Missiles, §Count of the 2026-11-16 to 2026-12-03 reports

## Hellfire's burn

Count each damage line of the channel's spell id with the warlock as source and target as one burn. Take the base as the
line's amount before crit, resist and absorb. No line was resisted, and absorbed lines keep their base.

| Warlock                                    | Burns | Crits                    | Base, non-crit | Crit amount ÷ non-crit amount |
| ------------------------------------------ | ----: | ------------------------ | -------------: | ----------------------------: |
| Destruction, Ruin 5                        | 1,081 | 154 (14.2% [12.3, 16.5]) |          286.5 |                          2.00 |
| Affliction, no Ruin                        | 1,175 | 173 (14.7% [12.8, 16.9]) |          218.0 |                          1.50 |
| Affliction and Destruction, Ruin 5, rank 2 |   168 | 21 (12.5% [8.3, 18.4])   |          147.6 |                          2.00 |

The Destruction warlock's base is 1.30 times the row's 220.6 at his spell power. The 1.30 is the product of his Fire
damage done auras (Touch of Fire 1.15, Master Demonologist's imp 1.10, Soul Link 1.03). 911 of his 927 non-crit burns
were partly absorbed. The crit chance of the burn against the warlocks' spell crit was not read: the log carries no crit
sheet.

## Insight

Count each heal or direct hit of a wearer as one landing. Count landings of one spell within 50 ms as one. Count a
landing as rolling when the 45 s cooldown has run out since the wearer's last 1299796 gain. Count it as a gain when an
apply or refresh of 1299796 falls within 60 ms after it.

| Spell      | Landings with the cooldown ready | Gains | Rate               |
| ---------- | -------------------------------: | ----: | ------------------ |
| Chain Heal |                              128 |    43 | 33.6% [26.0, 42.1] |
| Wrath      |                              105 |    38 | 36.2%              |
| Riptide    |                              101 |    33 | 32.7%              |
| Regrowth   |                               60 |    20 | 33.3%              |

A Chain Heal reaches about 2.9 targets, where a roll for each target at 35% would gain on about 72% of casts. The
smallest gap between two gains is 45.0 s. The priest below level 60 gained on fewer of his Lesser Heals (5 of 54) and
Renews (6 of 47). The druid gained on 70 of 292 Rejuvenations (24.0%). Neither is explained.

## Insight by spell level

- Count: §Count of the 2026-11-29 to 2026-11-30 logs

## Count of the 2026-11-29 to 2026-11-30 logs

- Sources: two combat logs of a level 60 Frost mage with Insight on the weapon, pulling groups of up to 103 enemies
- Game build: 1.60.1.71139, after hotfix push 114399, relogged
- Date: 2026-11-29 and 2026-11-30
- Pull request: #1334

Count each landing of one spell within 50 ms once. Count an Ice Lance's or a Frostbolt's cast and hit as one landing.
Count each Blizzard tick as a landing of its own. Count a landing as rolling when no gain of buff 1299796 fell in the 45
s before it. Count it as a gain when an apply of 1299796 falls from 40 ms before it to 40 ms after.

| Spell                    | Spell level | Landings with the cooldown ready | Gains |
| ------------------------ | ----------: | -------------------------------: | ----: |
| Blizzard tick, rank 6    |          60 |                              343 |   134 |
| Chilled, from Ice Armor  |          60 |                              250 |   105 |
| Ice Lance, rank 6        |          56 |                               23 |    13 |
| Frostbolt, rank 10       |          56 |                               12 |     2 |
| Cone of Cold, rank 5     |          58 |                               15 |     6 |
| Arcane Explosion, rank 6 |          54 |                               15 |     7 |
| Blizzard tick, rank 1    |          20 |                            1,165 |     0 |
| Ice Lance, rank 1        |          20 |                                8 |     0 |
| Arcane Explosion, rank 1 |          14 |                               31 |     0 |
| Frost Nova, rank 1       |          10 |                               13 |     0 |

The spells within 6 levels of the mage gain on 267 of 658 landings (40.6% [36.9, 44.4]). The spells 40 or more levels
under gain on 0 of 1,217. The logs hold no hit or heal between those, so where the chance starts to fall is not read.
EV-0149 has that line for Revelation.

The casts that deal no damage do not fit either rate, and none is explained:

- A rank 6 Blizzard cast gains on 35 of 149 with the cooldown ready, and a rank 1 cast on 5 of 193.
- Ice Barrier's rank 4 (spell level 58) gains on 6 of 118, and its rank 1 (spell level 40) on 4 of 8.
- Mage Armor gains on 7 of 22.
- Blink, Mana Shield and Ice Armor gain on 0 of 176.

## Insight on Arcane Missiles

- Count: §Count of the 2026-11-16 to 2026-12-03 reports

## Count of the 2026-11-16 to 2026-12-03 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the streams of 12 mage wearers in 2jL7TrZMxAR3khbt,
  cKG7yDArxfqhJPp6, fkDFRWAw9KjvhPZT, HANhFyMdmPaztgWY, KyqPxrhM6JCLTp7Y, pQyRcKAC28BxT7MP, Rkx2G4MnL3K9NgbB,
  TLA3h16VtQBgMdjG, WNnqFrVJ24cAGp9k, wr2Xh84BW6vRtbZ9, XY9QH8jG72tgP1TJ and ZAarC1VDMWXbYkzK, and the caster events of
  97 mage wearers in 96 reports, too many to list
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date, with the date each build went live in EV-0243; the hotfix
  each player ran is not recorded
- Date: 2026-11-16 to 2026-12-03
- Pull request: #1368

An Arcane Missiles channel logs nothing as it starts. Each missile logs a cast as the channel fires it and its landing
0.1 to 1.5 s later. In the wearer streams a channel is a run of missile casts no more than 1.1 s apart. Count starts
as EV-0025's §Count of the 2026-11-11 to 2026-12-01 reports counts them, with the 45 s cooldown ready. Count a missile
cast when no gain of buff 1299796 fell in the 45 s before it. Count it as a gain when an apply or refresh logs within 10
ms of it.

| Roll                                                        | Counted | Gains |
| ----------------------------------------------------------- | ------: | ----: |
| Channel start                                               |      13 |     4 |
| First missile's cast                                        |      53 |    15 |
| A later missile's cast                                      |     106 |    38 |
| A later missile's cast, not the last, runs of five or fewer |      84 |    30 |

Each of the 41 gains inside a channel logs within 10 ms of a missile's cast. 24 of the 30 in the last row have no
missile landing within 60 ms.

The caster events hold no casts. So take a channel there as a run of three or more missile landings no more than 1.2 s
apart. Count it only when the cooldown is ready 2.5 s before its first landing. Require that the mage has no other
landing in those 2.5 s. 64 of 108 gain 2.5 s to 0.1 s before the first landing. That window holds the start and the
first missile's cast, where two rolls at 35% give 62.
