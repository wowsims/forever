# EV-0250: Icy Chill's proc rate

- Claim: Enchant Weapon - Icy Chill 1894 casts Chilled 20005 at 1 proc per minute, read as procs per minute on the base
  speed of the weapon each rolling hit comes from, with seal strikes and debuff-only landings rolling it; whether the
  rate is a PPM or a flat chance per hit is not settled. The rate is observed: the interval's low end, 0.89, is 11 %
  under the rate of 1, and the kind of rate is open.
- Sources: one combat log of a group in Stratholme, logged with advanced combat logging: a level 60 Protection paladin
  in Seal of Fury, wearing Sageblade 22383 (1.8 s) with Icy Chill in the main hand and a shield; and Warcraft Logs
  (forever.warcraftlogs.com, zone 3000), every indexed report that shows Chilled 20005 or Icy Chill 20029, with the
  full stream of every player who casts Chilled: 29 runs in 29 reports, listed below, one of them the same paladin's log
- Game build: 1.60.1.70959 and later by report date (71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC
  in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU; a build after
  71139 is not recorded); 25 runs start after hotfix push 114313 (2026-11-20 23:47 UTC) and 23 after 2026-11-24 01:00
  UTC. The local log's header gives 1.60.1 with no build number; the hotfix each player ran is not recorded
- Date: 2026-11-18 to 2026-12-03; the local log 2026-12-03, 11:28 to 13:31 on the logging machine's clock
- Pull request: #1359

## Method

The rate is the procs over Σ(weapon base speed ÷ 60) of the rolling hits on the enchanted hand. Each run's gear follows
the wearer's combatantinfo events in time, and a proc counts only while the logged gear holds Icy Chill. Rolls, one
each:

- landed white swings of the enchanted hand. A dual wielder's swings split by hand on their damage before armor (Otsu
  on its logarithm). A run whose swings do not split cleanly (eta under 0.85) is left out whole.
- main-hand melee specials (Heroic Strike, Revenge, Cleave, Sinister Strike, Hemorrhage, Raptor Strike and the rest of
  the melee table's hits).
- Holy Strike, Windfury Totem strikes and seal strikes (Seal of Fury, Seal of Command, Seal of Righteousness).
- debuff-only landings on the main hand (Sunder Armor, Rend, Cheap Shot, Kidney Shot, Garrote, Rupture, Expose Armor):
  casts with no miss logged.
- off-hand Shanks from 2026-11-20 UTC, and a dual wielder's smaller Whirlwind hit on the off hand.

Shield Slam, Shield Bash, Thunder Clap, Volley, Iceblade Hacker's strike 1298414 and Blade Flurry roll nothing. Killing
blows, Execute, Mutilate, Judgement of Command, Mocking Blow and Mongoose Bite are left out (EV-0153, EV-0155). Every
proc from 20 ms before them to 50 ms after, and the hits within 20 ms, are left out with them. A proc is a Chilled event
from the wearer: applied, refreshed on a target that still had it, or resisted or immune. Events on one target within
50 ms are one proc. A report's repeated events count once. Intervals are a 2,000-draw bootstrap over wearers.

Left out:

- two dual-wielding rogues whose swings do not split
- two players with no gear logged
- 21 procs while the logged gear held no Icy Chill (out-of-date gear records)

No other game files row grants Chilled 1307019, the only other spell that triggers 20005.

## Rates

| Count                                       | Procs |  Rolls | Wearers | PPM [95%]         |
| ------------------------------------------- | ----: | -----: | ------: | ----------------- |
| Every run                                   | 1,067 | 33,560 |      24 | 0.97 [0.89, 1.03] |
| Every run after 2026-11-24 01:00 UTC        |   889 | 28,871 |      19 | 0.95 [0.88, 1.02] |
| Every run but the local log's               |   925 | 28,679 |      23 | 0.97 [0.87, 1.04] |
| No paladins                                 |   594 | 19,564 |      16 | 0.98 [0.84, 1.05] |
| Warriors                                    |   335 | 11,094 |       7 | 0.93 [0.77, 1.03] |
| Rogues (eight off-hand runs, one main-hand) |   253 |  8,351 |       5 | 1.04 [0.74, 1.17] |
| Paladins, local log's run left out          |   331 |  9,115 |       7 | 0.95 [0.82, 1.08] |
| Paladins, seal strikes rolling nothing      |   331 |  5,502 |       7 | 1.54 [1.23, 1.85] |
| Lone white swings of one-weapon wearers     |    78 |  2,541 |      16 | 0.94 [0.69, 1.11] |

The paladins read with the other classes only when their seal strikes roll. The local log's run reads 1.63 with them
left out.

A lone white swing has no other event of the wearer within 150 ms either side. A proc on its target from 10 ms before to
100 ms after counts for it (local log left out). Lone Sunder Armor and Rend landings proc 20 times in 753 (2.66 %, 5
warriors) against 3.07 % for the lone white swings. So debuff-only landings roll it. With them left out, the classes
other than paladins read 1.05 [0.92, 1.14].

Weapons from 1.6 s to 3.7 s do not tell procs per minute from a flat chance per hit. The log-likelihood of the PPM fit
less the flat fit (3.33 % a hit), each at its best value, reads:

- +8.4 [−2.6, +21.1] over every run but the local log's
- +1.6 [−5.6, +9.2] without paladins

Its interval holds zero within each class.

## Runs

| Report             | Date  | Class   | Weapon with Icy Chill                              | Procs | Rolls | White, specials, landings, Windfury, seals |  PPM |
| ------------------ | ----- | ------- | -------------------------------------------------- | ----: | ----: | ------------------------------------------ | ---: |
| `ThQZgGc3Vm2fCr7P` | 11-20 | Hunter  | Beastslayer's Trident 279910 (3.3 s, main hand)    |     3 |    16 | 14, 1, 0, 1, 0                             | 3.41 |
| `pJa6D7cbg3yZ8NMB` | 11-24 | Hunter  | Flameslash Crescent 280056 (3.6 s, main hand)      |     1 |    18 | 12, 6, 0, 0, 0                             | 0.93 |
| `8vXQDZKGARW9n6gH` | 11-27 | Hunter  | Assassination Blade 13036 (2.7 s, main hand)       |     1 |    81 | 38, 41, 0, 2, 0                            | 0.27 |
| `mnKzAQMJhZG62F4w` | 11-20 | Paladin | Ice Barbed Spear 19106 (3.6 s, main hand)          |    10 |   189 | 101, 30, 0, 0, 58                          | 0.88 |
| `jCTtBRnZ3yDa7FrH` | 11-22 | Paladin | The Unstoppable Force 19323 (3.6 s, main hand)     |    31 |   717 | 378, 151, 0, 18, 170                       | 0.73 |
| `GdJv28g43yrTVxcF` | 11-27 | Paladin | Relentless Scythe 13163 (3.3 s, main hand)         |    22 |   533 | 251, 91, 0, 0, 191                         | 0.75 |
| `YBzXKtwCk7NWQGcP` | 11-29 | Paladin | Hand of Edward the Odd 2243 (1.6 s, main hand)     |    84 | 2,945 | 1,208, 262, 0, 165, 1,310                  | 1.07 |
| `MKRk1zqvXh6LbarC` | 12-01 | Paladin | Iceblade Hacker 13952 (2.0 s, main hand)           |    64 | 1,525 | 650, 170, 0, 60, 645                       | 1.26 |
| `mDVbn4JrZHzCfQwW` | 12-02 | Paladin | Scaleguard Scimitar 280022 (2.2 s, main hand)      |    45 | 1,464 | 636, 179, 0, 93, 556                       | 0.84 |
| `MCVBjGP64QtxKqhY` | 12-02 | Paladin | Scaleguard Scimitar 280022 (2.2 s, main hand)      |    33 |   989 | 493, 129, 0, 0, 367                        | 0.91 |
| `QmDZtpdgc3AYbfT1` | 12-02 | Paladin | Dreadforge Retaliator 11931 (3.7 s, main hand)     |    42 |   753 | 318, 119, 0, 0, 316                        | 0.90 |
| `Wc6Zd1nbBAXMkzaF` | 12-03 | Paladin | Sageblade 22383 (1.8 s, main hand), local log      |   142 | 4,881 | 2,262, 350, 0, 295, 1,974                  | 0.97 |
| `W6qw7QMy4FKTPtXC` | 11-20 | Rogue   | Dal'Rend's Tribal Guardian 12939 (1.8 s, off hand) |    20 |   859 | 702, 157, 0, 0, 0                          | 0.78 |
| `8hxtdD1nQAW9Y6Xv` | 11-23 | Rogue   | Katerina's Shanker 276738 (1.7 s, off hand)        |    58 | 1,500 | 1,233, 267, 0, 0, 0                        | 1.36 |
| `3wTxahHpG4DYPCgd` | 11-25 | Rogue   | Katerina's Shanker 276738 (1.7 s, off hand)        |    34 |   955 | 814, 141, 0, 0, 0                          | 1.26 |
| `rWkZJj6Vcwf19zPK` | 11-27 | Rogue   | Silent Fang 13953 (1.6 s, main hand)               |     5 |   362 | 150, 157, 18, 37, 0                        | 0.52 |
| `4j6JbWqcmp8LaytZ` | 11-28 | Rogue   | Firebreather 10797 (2.2 s, off hand)               |    32 |   616 | 447, 169, 0, 0, 0                          | 1.42 |
| `7AYJZ2qKTW861xrp` | 11-29 | Rogue   | Katerina's Shanker 276738 (1.7 s, off hand)        |    45 | 1,486 | 1,240, 246, 0, 0, 0                        | 1.07 |
| `V9zntAaZdkFX472R` | 11-29 | Rogue   | Katerina's Shanker 276738 (1.7 s, off hand)        |    16 |   815 | 668, 147, 0, 0, 0                          | 0.69 |
| `kxmP2D6njf4zN8rX` | 11-30 | Rogue   | Katerina's Shanker 276738 (1.7 s, off hand)        |    22 |   926 | 785, 141, 0, 0, 0                          | 0.84 |
| `hTcLqHbRFzCd6tAY` | 11-30 | Rogue   | Keris of Zul'Serak 12582 (1.8 s, off hand)         |    21 |   832 | 704, 128, 0, 0, 0                          | 0.84 |
| `JDqCtVvWRhHb4M2n` | 11-30 | Warlock | Soul Harvester 20536 (3.3 s, main hand)            |     1 |     4 | 4, 0, 0, 0, 0                              | 4.55 |
| `krA2h3ZCfBXMmT4F` | 11-18 | Warrior | Hammer of the Northern Wind 810 (2.1 s, main hand) |    56 | 1,408 | 636, 593, 179, 0, 0                        | 1.14 |
| `wM6tJNAgXHK1mZ2r` | 11-26 | Warrior | Greatflank Flayer 281587 (2.3 s, main hand)        |    29 |   885 | 377, 376, 0, 132, 0                        | 0.85 |
| `2mqWBQ1ZnFdMw6Lk` | 11-26 | Warrior | Crystal-Infused Cleaver 279908 (2.5 s, main hand)  |    27 |   952 | 303, 574, 1, 74, 0                         | 0.68 |
| `wX3tK9hCypjFL8mN` | 11-29 | Warrior | Fist of the Damned 10804 (1.9 s, main hand)        |    28 |   881 | 559, 192, 40, 90, 0                        | 1.00 |
| `RQGwhvWCtDJgd3r4` | 11-30 | Warrior | Silent Fang 13953 (1.6 s, main hand)               |   136 | 4,948 | 1,937, 1,900, 426, 685, 0                  | 1.03 |
| `HnxGQJdNc9fgVwB1` | 12-02 | Warrior | Greatflank Flayer 281587 (2.3 s, main hand)        |    39 | 1,142 | 435, 324, 383, 0, 0                        | 0.89 |
| `CBTj7x6P3NtZkQV4` | 12-02 | Warrior | Argent Avenger 13246 (2.2 s, main hand)            |    20 |   878 | 422, 177, 279, 0, 0                        | 0.62 |

Five of the rogue runs are one player's (the five with Katerina's Shanker), as are the two Scaleguard Scimitar
runs. The bootstrap draws each player as one wearer.

## The local log

The same paladin's local log is counted by EV-0228's method on Σ(1.8 s ÷ 60) of these rolls:

- the landed main-hand white swings (Reckoning's extra swings among them)
- Holy Strikes
- Windfury Totem hits
- Seal of Fury's hits

It gives 147 procs over 4,869 rolls (2,258, 1,969, 347, 295) and 1.01 [0.86, 1.18] PPM. With Seal of Fury's hits left
out it gives 1.69 [1.44, 1.98]. A proc there is applied (124), refreshed on a target that still had it (17), or
resisted or immune (6). 56 killing blows and 1 proc are dropped (EV-0153). Its Warcraft Logs report
`Wc6Zd1nbBAXMkzaF`, counted by the method above, gives 142 procs over 4,881 rolls, 0.97 (the row above). The two counts
have not been reconciled. Special attacks roll it:

- 9 procs land on a Holy Strike's target within 50 ms of the strike, with no other rolling hit between.
- 13 procs land within 50 ms of a Windfury Totem hit, with no other rolling hit between.
