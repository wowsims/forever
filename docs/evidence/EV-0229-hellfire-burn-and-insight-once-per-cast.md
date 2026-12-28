# EV-0229: Hellfire's burn on the caster, and Insight rolling once per spell a moment

- Claim: Hellfire's burn on the caster (effect 2 of the channel row, 11684 at rank 3) takes the caster's Fire damage
  done modifiers and crits for the caster's spell crit damage, ×2 with Ruin and ×1.5 without. Enchant Weapon - Insight
  8216 rolls its trigger 1248758 once per spell a moment, however many targets the spell reaches, two spells at one
  moment rolling once each, and a spell 40 or more levels under the wearer rolls nothing. An
  Arcane Missiles channel rolls it at its start and at each missile's cast.
- Sources: a combat log of a group (Flexi): three warlocks at level 60 (Destruction and Demonology with Ruin 5,
  Affliction without Ruin, Affliction and Destruction with Ruin 5 on Hellfire rank 2), and three Insight wearers, a
  Restoration and Balance druid, a Restoration shaman and a Holy priest below level 60
- Game build: 1.60.1.71091 until 2026-11-25 19:11 UTC and 1.60.1.71139 from 20:16 UTC, after hotfix push 114399,
  relogged
- Date: 2026-11-25 14:33 to 2026-11-26 03:51 UTC
- Pull request: #1280
- Later count: Insight by spell level, §Count of the 2026-11-29 to 2026-11-30 logs
- Later count: Insight on Arcane Missiles, §Count of the 2026-11-16 to 2026-12-03 reports
- Later count: Insight on two spells at one moment, §Count of the 2026-11-07 to 2026-12-02 reports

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

Over the reports, Mage Armor reads 1 of 137 (EV-0161, a buff of ten minutes or more) and Ice Barrier the 14.5% of §Count
of the 2026-11-07 to 2026-12-02 reports.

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

## Count of the 2026-11-07 to 2026-12-02 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every player whose gear lists enchant 8216 or who
  gains buff 1299796: 9,875 players in 7,694 reports, counted at level 60. The report codes are in the scripts' inputs
  and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139 by each report's region and start, against the time the CDN first listed
  each build. No hotfix export touched 1248757, 1248758 or 1299796; the hotfix each player ran is not recorded.
- Date: 2026-11-07 to 2026-12-02
- Pull request: #1289

A moment is the wearer's casts, hits and heals within 10 ms of each other, counted when nothing else of the wearer's
falls within 500 ms of it and it holds only the casts of one spell or of two and their own landings. Each spell is at
the full level share: spell level 48 and up, not physical, no melee or ranged attack and no buff of ten minutes or more.
It counts from 46 to 75 s after the wearer's last gain of 1299796, past the 45 s cooldown while the enchant is still
worn, and gains when an apply of 1299796 falls from 75 ms before it to 75 ms after it.

| Moment     | Moments |  Gains | Rate               |
| ---------- | ------: | -----: | ------------------ |
| One spell  | 160,954 | 43,700 | 27.2% [26.9, 27.4] |
| Two spells |   3,357 |  1,606 | 47.8% [46.2, 49.5] |

One roll a moment reads the two-spell moments at the one-spell rate, 27.2%; one roll a spell reads 1 − (1 − 0.272)²,
46.9%. Each build with 50 moments or more of both kinds reads the same, two spells at 44.3% to 51.8% against one at
26.3% to 28.1%. From 45.1 to 50 s after the gain, one spell reads 30.7% (28,170 of 91,727) and two 52.8% (1,026 of
1,942), where one roll a spell reads 52.0%.

The one-spell rate is not one chance. From 45.1 to 50 s after the gain, by spell, two ranks of one spell read alike
(Power Word: Shield 19.9% and 21.9%, Renew 23.7% and 23.9%), so the level share does not explain it:

| Spells, those with 150 moments or more                                                                                                                     | Rate                                                             |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Damage, 23 spells                                                                                                                                          | 27% (Searing Totem) to 44% (Arcane Blast), 19 of them 33% to 41% |
| Other heals: Chain Heal, Holy Light, Flash Heal, Greater Heal, Flash of Light, Healing Wave, Lesser Healing Wave, Regrowth, Prayer of Healing, Wild Growth | 23% to 34%                                                       |
| Heals over time and shields: Renew, Rejuvenation, Riptide, Power Word: Shield                                                                              | 20% to 27%                                                       |
| Totems that buff: Strength of Earth, Stoneskin, Windfury, Mana Spring                                                                                      | 17% to 18%                                                       |
| Ice Barrier 22 of 152, Seal of Wisdom 39 of 295, Life Tap 32 of 354                                                                                        | 9% to 15%                                                        |
| Mind Soothe 0 of 274, Resurrection 0 of 188                                                                                                                | 0%                                                               |

The share each kind keeps is not explained.
