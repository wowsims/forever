# EV-0022: Weapon rates, paladin procs and Two-Handed Weapon Specialization's Holy reach from a levelling log corpus

- Claim: the procs per minute of Ripsaw, The Hand of Antu'sul, Jang'thraze the Protector, Thrash Blade and Bigger Rock on
  Bigger Stick, and that a druid's form specials roll no chance-on-hit weapon; Redoubt rolls on every melee swing taken,
  Shieldsworn's spell block comes with every Holy Strike while its mana and Holy Shield damage need a landed strike, Seal
  of Fury's shield is a flat share in the open world, and Touch of the Grave has a 15 s cooldown; Two-Handed Weapon
  Specialization's Holy part reaches every Holy damage spell counted: Retribution Aura, Consecration, Exorcism, Hammer
  of Wrath and Judgement of Righteousness.
- Sources: combat log corpus of 44 logs on 1.60.1, 18 levelling logs with StatLedger and 26 from other players; logs from
  the beta realms (11 to 17 October) counted apart
- Game build: 1.60.1
- Date: 2026-11-12 for the weapon rates; not recorded for the rest
- Pull request: #982
- Later count: Bigger Rock on Bigger Stick, §Count of the 2026-11-14 to 2026-11-15 reports
- Later count: Two-Handed Weapon Specialization's Holy part, §Count of the 2026-11-21 to 2026-11-27 reports

The #958 log of the same date is a different pass (EV-0021).

## Weapon rates

Each rate is the procs over the landed hits of the weapon, white swings and specials alike, at the weapon's speed.
The measured rows already in the override table count them the same way.

| Weapon                                        | Procs / hits | PPM (95%)           | Row | Players           |
| --------------------------------------------- | ------------ | ------------------- | --- | ----------------- |
| Ripsaw 9478, Wound 1292573                    | 185 / 2018   | 2.04 (1.77 to 2.34) | 2   | 1, main-hand hits |
| The Hand of Antu'sul 9639, Thunder Clap 13532 | 91 / 991     | 2.04 (1.64 to 2.44) | 2   | 1                 |
| Jang'thraze the Protector 11086, absorb 11657 | 181 / 1972   | 2.90 (2.50 to 3.30) | 2.9 | 1                 |
| Thrash Blade 17705                            | 61 / 1425    | 0.95 (0.74 to 1.21) | 1   | 1, main-hand hits |

Bigger Rock on Bigger Stick answers whether an unstated rate is procs per minute or a flat chance.
Bigger Rock on Bigger Stick reads 11.7% a swing at its own 3.4 speed, 8.6% at a bear's 2.5 and 2.5% at a cat's 1.0.

- Procs per minute fits (deviance 2.9 on 5 degrees of freedom).
- A flat chance does not fit (49 on 5).

Long sims with the weapons equipped fire the registered procs as measured. The Hand of Antu'sul on the default
Protection paladin procs on these shares of its hits:

- White swings: 8.0%.
- Reckoning's swings: 8.3%.
- Holy Strikes: 9.7%.
- Judgement of Fury hits: 9.4%.
- Seal of Fury hits: 9.5%.

2 PPM at 2.7 speed is 9.0%.

A druid's form specials roll no chance-on-hit weapon: 2 procs in 7736 hits, from 3 druids and 2 weapons.

| Druid                                | Maul    | Swipe (target hits) | Claw    | Lacerate |
| ------------------------------------ | ------- | ------------------- | ------- | -------- |
| One druid                            | 0 / 441 | 0 / 5401            | 0 / 248 | 0 / 309  |
| Two more druids, with another weapon | 1 / 869 | 0 / 238             | 1 / 180 | 0 / 50   |

Their white swings roll at the weapon's rate. Combat enchants on those hits are unmeasured.

## Redoubt, Shieldsworn, Seal of Fury and Touch of the Grave

| Reading                                                                              | Measured                                                                                             |
| ------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- |
| Redoubt on avoided swings (dodged, parried, missed, fully blocked or fully absorbed) | 152 of 1394, 10.9%, about forty paladins                                                             |
| Redoubt on swings that dealt damage                                                  | 364 of 3501, 10.4%                                                                                   |
| Redoubt on melee abilities                                                           | 17 of 138                                                                                            |
| Redoubt on ranged attacks                                                            | 0 of 62                                                                                              |
| Shieldsworn's spell block on avoided Holy Strikes                                    | 46 of 46 on four paladins (15 of 15 on the two source logs), and 61 of 61 strikes made with a shield |
| Shield Specialization mana and Holy Shield damage on avoided strikes                 | 0 of 31 and 0 of 12                                                                                  |
| The same on landed strikes                                                           | 141 of 143 and 50 of 52                                                                              |
| Seal of Fury's shield in the open world                                              | 4077 of 4078 logged shields at the flat share                                                        |
| Seal of Fury's shield in a dungeon                                                   | scaled by expected creature health, see below                                                        |
| Touch of the Grave cooldown                                                          | 57 players, 707 drains, none closer than 14.99 s                                                     |

Inside a dungeon, Seal of Fury's shield scales by expected creature health at a base level over the mob's level.
The dungeon's lowest mob level is the base in five dungeons:

- Scarlet Monastery: base 30 on two players.
- Shadowfang Keep, the Stockade, Gnomeregan and Ruins of Lordaeron: one player each, base levels not recorded.

Against mobs of the paladin's own level, the shield stays flat: 118 of 118, three cases on two players.

The sim reproduces two of these readings. Redoubt rolls after 41 of 410 dodged, parried or missed boss swings.
Before the change, the sim gave Redoubt no roll (0 of 444). Shieldsworn's spell block comes with 409 of 409 dodged or
missed strikes.

## Two-Handed Weapon Specialization's Holy part

- Count: §Count of the 2026-11-21 to 2026-11-27 reports

## Count of the 2026-11-14 to 2026-11-15 reports

- Sources: 76 public reports on forever.warcraftlogs.com (zone 3000 listing, 2026-11-14 17:49 to 2026-11-15 07:00 UTC),
  every fight Bigger Rock on Bigger Stick was worn in: 17RQWNTLJAgGBhrx, 1PcrGTyatDAFx8Yk, 49dLXZ3g7NhzqABb,
  6H1QkhV2qANXvKFc, 7AmNxqPcC8LdZWtD, 7dWytj1K24G6ckJ9, 8ndg4zGq9mfVWvQk, 9rPwVnazMdWYxj8X, BLXHnFRfrhPGYa76,
  BcDaTm9KbgyXZJLC, C64x3BnYWMQZkA8T, CRgvLNQYd8y3c2m6, FXaN14xP7VhbDpQM, Fx94JmkLncTXBPQy, G7KxnMVrJw19gv2q,
  GTJw7YXampLrWcgM, GjmZfc8aLPFQVXKN, GyZmK2b8c9LMtDdw, L7VBmjgyHRCzqYa2, LQvTgHXDf3Vq1zYA, LyjHDc4nCYmBMRNX,
  PCW1JNXVx2B8nDyh, PDT2yACNzd4LMZ98, QHjqK4G3pzgRWaN6, QajbfyAcJdRCkP92, QxRZFwrkKgJPdB82, RmTM8XL4aBJY12Ak,
  RtZaGw26kvVcAjK8, TFYgK8vGyQc1MzrL, TkfYVFdKBth9C3mR, VThFn29CGbX713cy, WbfQZpaPAkL8tzdv, XvjpYan3qxF9WRgz,
  XyPY7tNcdb1fFDCZ, YAVgyZp9FNMKCh4D, YBDwzFPf9WH7pgv8, YHXAcJxWG89pMFgf, YXgt6fkMdBTKDrAn, Z4w7HKFPvcrTWd3M,
  ZH7zNkqT9j3G1Qm4, Za21hDrqWXn6Rz3M, avm98fMJj3Zc7hP1, b2YKZcFzWPtkxfpg, bcLyFrwNCaH4f9DZ, c6DWA1CV2tdmRFqL,
  cHMQhVq76BR9YFNm, cdFkXVKH1xm2JhpW, cmnDzYT96jLbRyPV, d6TMB1P784WZHVhF, dJa2G7PHZg9wt6QX, dYzgZkCNJFQAXtBP,
  fLyrVbpZAWxzQFYk, fgw1ckK8HTAvQ3pq, garVmPTCWnAh2HfG, grjxzfTdLQKbnBwZ, hRZr7VPfazMjxJym, hatJzXGTk7qjmLPf,
  hf1pF42aPHMv9kLX, j2FY7nBLCcakV9TK, j39RX7DxTqgzWHmB, k26rdYnGDNZ3b81P, m3Fjgrt124A7advV, mpRWCjLgVDxZb9Tr,
  nfLmGxNDqJpyXB6k, ngAGhLYavywCM2F3, ntaAc893bkmBd1Cg, nvXGCNxKYDHrPgjc, pb7dQrAw8CGWjMk4, qKzDTJjwvXM264Q7,
  qP2MRFvJ16NBZGgm, qyVW9rhmwbnpfc4x, tpWza62JNFrTm9hH, v6hC8nkRyQjbgJHX, yYnGv1tHqWDV8bMA, zH3TmcCQRb4Pa8tk,
  zvkWdnQb3t7yCmKZ
- Game build: 1.60.1.70938. The hotfix pushes inside the window (2026-11-14 19:52 to 2026-11-15 06:22 UTC) add 29
  items and change housing and profession spells only, none of the items or proc spells measured here; whether the
  players relogged is not recorded.
- Date: 2026-11-14 and 2026-11-15
- Pull request: #1032

The count is EV-0119 §Method, run on Bigger Rock on Bigger Stick. The rate is the pooled rate of the table, all its
rows, rounded to the nearest 0.05 step. The owner sets that rate to 1.5 (pooled 1.55). Its proc spell is Bigger Rock to
the Face.

| Item                        | Class   | Hits   | Procs / isolated hits | Chance | PPM [95%]         | Wearers |
| --------------------------- | ------- | ------ | --------------------- | ------ | ----------------- | ------- |
| Bigger Rock on Bigger Stick | Paladin | cast   | 350 / 3862            | 9.1%   | 1.60 [1.45, 1.77] | 28      |
| Bigger Rock on Bigger Stick | Paladin | white  | 530 / 6487            | 8.2%   | 1.44 [1.33, 1.56] | 28      |
| Bigger Rock on Bigger Stick | Shaman  | cast   | 590 / 6061            | 9.7%   | 1.72 [1.59, 1.85] | 41      |
| Bigger Rock on Bigger Stick | Shaman  | white  | 1496 / 17002          | 8.8%   | 1.55 [1.48, 1.63] | 42      |
| Bigger Rock on Bigger Stick | Warrior | cast   | 159 / 1880            | 8.5%   | 1.49 [1.29, 1.73] | 7       |
| Bigger Rock on Bigger Stick | Warrior | white  | 270 / 3474            | 7.8%   | 1.37 [1.22, 1.54] | 7       |
| Bigger Rock on Bigger Stick | all     | pooled | 3395 / 38766          | 8.76%  | 1.55 [1.50, 1.60] | –       |

## Count of the 2026-11-21 to 2026-11-27 reports

- Sources: public reports on forever.warcraftlogs.com, zone 3000, the paladin streams of the 1,083 reports listed under
  §Reports, all starting at or after 2026-11-21 00:00 UTC
- Game build: 1.60.1.71037 to 1.60.1.71139 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-21 to 2026-11-27
- Pull request: #1287

The count starts after hotfix push 114094, which gave 20111 the attribute that lets its aura reach beyond the weapon.
A paladin's points in the talent are read off the talents in its combatant info, and the two-hander off its main hand.
The count sets paladins with 3/3 and a two-hander against paladins with no point in the talent. A run logged in two
reports counts once.

Retribution Aura's damage needs no spell power estimate.
If a paladin has no spell power on its gear and no Champion of the Light, read its hits as follows.
Count only hits that do not crit, with no Vengeance up.
Divide the lowest mean hit of a paladin by the amount the game files state. The table reads:

| Retribution Aura | No points          | 3/3 with a two-hander     |
| ---------------- | ------------------ | ------------------------- |
| 7294             | 1.000, 18 paladins | 1.050, 1 paladin, 84 hits |
| 10298            | 1.000, 12 paladins | 1.054, 5 paladins         |
| 10299            | 0.932, 12 paladins | 1.054, 1 paladin          |
| 10300            | 0.943, 7 paladins  | 1.074, 1 paladin          |

Exorcism, Hammer of Wrath and Judgement of Righteousness scale with spell power, which the reports do not carry. Each
paladin's spell power is taken from its own Retribution Aura 10301 hits.
Set each hit against the amount the game files give at that spell power:

| Spell                            | 3/3 with a two-hander    | Over paladins with no points                                  |
| -------------------------------- | ------------------------ | ------------------------------------------------------------- |
| Exorcism 10314                   | 75 paladins, 1,430 hits  | 1.055 [1.041, 1.069], 102 paladins                            |
| Exorcism 10313                   | 25 paladins, 352 hits    | 1.065 [1.008, 1.124], 13 paladins                             |
| Exorcism 10312                   | 6 paladins, 128 hits     | 1.070 [1.010, 1.106], 11 paladins                             |
| Hammer of Wrath 24239            | 154 paladins, 4,232 hits | 1.026 [0.969, 1.075], 24 paladins; 1.061 [1.043, 1.093] alone |
| Hammer of Wrath 24274            | 48 paladins, 1,119 hits  | 1.049 [1.026, 1.070], 8 paladins                              |
| Judgement of Righteousness 20286 | 161 paladins, 5,586 hits | 1.145 [1.016, 1.250], 34 paladins; 1.031 [1.007, 1.054] alone |

"Alone" is the same reading in reports with one paladin. The estimate assumes Retribution Aura 10301 takes the bonus
as the four ranks above do. Without that the three spells read about 1.04, and neither reading gives 1.00.
Consecration's flat tick 1280349, which took the bonus before the push as well, reads:

- 1.062 [1.058, 1.066] over 69 paladins with the talent and 236 without.

### Reports

The Retribution Aura reading and the three spells' rest on these 580 reports:

17qJwWpzKx93dNQF, 1DphBamzGfHvMnC9, 1GzyVFrPntN4wqT3, 1Kn7qmzVA8jtMHyk, 1LdQV84zhktHAaTp, 1NxTCjDZWd2gqkAn,
1TKGMnB8ctmLpP7N, 1Tpq8grAPKV7FRt6, 1ZfhArNnJX3gtPcB, 1xQMcH6aTWzCJ8XZ, 1xqRkXMpVBW82CHY, 1xvcXyZ8q2KhrjtP,
2NdqPDAnRkcYKymT, 2PkVvHQCKbyTfAJZ, 2RTQkMVPrZJGj4Xb, 2W6hMTrYqyRtL8wJ, 2fHzBmjCqXwyJLxQ, 2hcGL8FdDgK9xbrn,
2kvTfQHXr7VM1ZzR, 2q1MandA4HXxL7Ym, 2tnVfmyxNJY7rjPG, 2ztdfwHnv4PgYAxh, 34VCpxDkA67yXMRh, 37YWanvb6KqcxPh1,
38brBWmH9RLxYGva, 3BtPwr19KCMq6dfm, 3CXr8BZMjQV2P6zA, 3GDkvFaVHyPwZBbT, 3XmnkY9GfarbgHWV, 3njQ1qNxzC4g7HfW,
3r4pzgfc172HvbwC, 3vqd7j8h9rktfnMP, 47fTkRKLxMVBQrb2, 4Jyxhd3YkT9ABa2q, 4KAvaGncpZV2XxMz, 4Ktph9HWDPzj3c7v,
4MDFjtr2ngHbWK7d, 4XLqQjchbAzvVG9k, 4YhFbCdznkj9f6yX, 4ZLqKxbPXVpTafGM, 4awATLXZNJf2rkB6, 4cA7dB1LRTJnCQVx,
4nNpQ8LTWJVmK9zC, 4rmpzxaNB1nVLGvX, 67fqCHN9ZManpxrk, 6AQy17cKmDxqRLj8, 6GXLaVnCxj9HZN74, 6RNYaMxnb3mQ2XBt,
6RqzaWpYKx7XgjNr, 6VHGFCyBrvNw4AQc, 6X9NgbRChJYmprA7, 6bc8TJd7rCkamNKG, 6hRXTC1Wg2bp8xmA, 6qKXWBx1QvcpkTDt,
6qtBhwN9grpafnDC, 72Aj1QBxcKCtLYNp, 78XZRAyGrMYjwFDL, 7CrXyLht63MGfVb1, 7bntpkR6acHT4f2g, 7cWCr8jm4z2Ld9DF,
7dgQ1JGLAwNMc6rn, 7gCbcw9nrFGZJW83, 7mbkajTnAdPWBXCF, 7pN6RJXVqnFBfkaW, 7xD3CJ4kyjBwdngz, 81DqGMFYnZyRaVtH,
82aGWzBbKRJrjN7c, 86TqPwkhaybCJXWD, 8ACfQgLnHmTMNFxh, 8FKtkJ6ZQvMAdChx, 8GhFACrmbZv6fyzd, 8QBr62LATKxn3CvZ,
8VhQt4NWJ1mrMPRd, 8ZKPH6nTG7RDr3Vb, 8mMb4WKCLkrdpRNy, 8nQDR2Nq1GkLatHh, 8nafFyTwpvHVAc2G, 91QqvPjTdBg8hFLH,
96cP7tanHACXTdJ3, 96hcF3zPjVJK74Xp, 9AnYja6GJBqp7hkW, 9CgtkpAYqGjxP34Q, 9FR6h1P7gXBw8DL3, 9HTwnpy1qjJ4rDVx,
9T1NCP4vxBztFYZH, 9Tythdxr8B163mfc, 9cKfby8FBVZ6jA4J, 9jxRWGhpcFbZ14A6, A2GQnyktwCM6xd8T, A3fPr6hC8yNjz4TL,
A6qcQ9jtTNXKbvYh, A86pf24tnjvyBLqF, A9tLGgVcCBbDhJ7v, AB9mrk6C8vathbVH, ABYfC7d1zrxbwRhv, AG8BtLMJDganhZqC,
AMz3V19cYJDPRGxd, ARMrB9JYb2D1TLZC, AcHqVj39zMG2tBvh, AckpFX7QzHGMPmWT, AgLGDpdPrCNbXQ1m, AgQXzkmVdFcDCJjR,
AjWBvdLHzwRMT1kQ, Ap49agwB2DjCqTKX, ApdMH6bGhQWkjwV8, ApkFaxd9VJ2WKHC1, Axc8F6bfLaqg7BM2, B1WTnYLQqAX87caN,
B1WXm7QGV4hdHLbK, B2Cr1pw93vkndx6K, B7xXw4CjR6mDTp39, B8YhdtQbP7pGLnqM, BA4vwHzdK9CY2ZVN, BJKCH3pRvYwfLQA1,
BK9Jc4DgLQPxAf1C, BPVxqXWLc3FJTpMh, BTGkdCFrYaMXcK6j, BcXxkd4J8ACDvgQa, Bm94aWXPCyqfJ7kn, BrqpdcJZWn87kzKQ,
Btxk2TjrPZ7XYhwz, BvnzVNcQdKkyr31H, By24Afp8wQZn3aTJ, C4Jk2BbWPL9cnQYq, C6VJxRjXQb4FDvqf, C7BVnK4jJNyZMPzg,
CARgtYzynZd4w8Tc, CDpJm842TqvMHWK1, CTAQ8wN2gmDd4bKk, CV1DwP4Bct23AzGY, CWXBLFfMDAcxN8Jh, CXxJY7qTBQj6zrb8,
CdD1GTmxtWzKfjZY, ChAHD6rfYm23KJFd, ChXdtwa6PfVnj72H, CmytZpRw1ghTQDjB, Crphga8WmQ1FkfPt, D1hQVa9WdRwYgT7n,
DBtbX3zxp4NGTwm2, DMcXAzH4Ltq7KFV9, DRyzwVQch9aGtJFZ, DVJNHq2rBQnRTcxY, DVXTdwtYgJRNZBnG, DWjrdMCGpVYQN61a,
DXYJ2tmBKnqvwjAg, Da4mrGzPCLV3fRYp, DfMFk4WnxwYQ9Jjy, DfmZ1A8HwytVKJPx, Dk9nht8jaqMC7JBV, Dr8kfAv94CKQdtXm,
Dxmw1fJXY2ancgW3, F4XV6AnYhjK1zfqR, F4tPJ1naGrxXw32Z, FQ8z7pvRdACD6Vkm, FgkCy4tnvcdDPTZJ, FmCKyHA8aJxG1QVk,
Fr2YcVMyWAgQv3XH, FrtNA7VgxfGHjdKY, FzXGfVJr679TcNRB, G3QzKA8m4dFNv9gW, G6WAPnwKBRC2dkjX, G6fHbyCrcm4RnMLK,
G7YxnWBjNwHaJyr2, G8V6HwM1cTR9nWYk, G9NmY7ARvHKyb8Cn, GKw3dVycHTp4Rz8x, GRATFpytvL61qZWw, GTpK3MPycgkV9Rh2,
GX6Q1VbJ43YNpgK8, GXR7nt6ZCL4DQzxP, Gh6TaJX7DpHPW84r, Gh7apbAxTcXmCdJ8, Ghq9A8TmRBX1d7Pg, GhrqkVf4NKXBdL7w,
Gp4FkNwgRtQm9Jav, Gqvf8dNR3mpJQg2b, GtR3T8NAhXxWdQZ6, H3Pta4JbGg2fMFcB, H3TqYxR1k4phg2yw, H6hnfmvc39wqtC1D,
H74fPNCzKbvtWTGJ, HBTaRJQbMr2xpcN8, HNDXaqgxpjQznYL9, HPVRpGm31KQTbrNd, HTxwDrGLQFZ63h14, HYgxLwn9ZfqyVBN7,
HdZVFxP8BNrA9LKm, HfAcRBLNbtGK38rq, Hfr4C7dw8QK6P9qa, Hk2aWJDcB7zYAPC1, HmzAt2rjDVpw7G6v, HqN89W1GxZmwKCAp,
HqwZG7rfy6dg9RL2, HvKhpmJaD63Ytzgk, Hz8rx32AM97yKPcC, JAPL169xftdn2RGk, JFZ1yXwVfNpPjvmg, JFvtwZkq6yA1TzCB,
JNQHXxFyP8GRbMjB, JWk8ZvcHtRAML2dz, JctKLwGFbVd8QR2v, JfRHQ6XCjhz3b4Mr, Jqck2vGzfa7Ldp6C, JqznAcxDtY4TrGH8,
K1LZ6RcbPfztrdaY, K3fTgQYRjdJAqacz, K3xmjRCnMpV2c4qr, K69R4GZ3xdnwcMFf, K74YMcdmbN3X1qLg, K7GkFZhAdPvBW1g8,
K8RQY6qLxA7aVNhC, K8kwZPmy9LNxfGYM, KA9GJXfvPqdZ7Btg, KBnjRA8TXQxJwNtk, KNYqn8bcp42rgfJD, KNkCx8pqdvFrmLhJ,
KPz6dmYkQM1B7tNC, KTPmpLFv2arCZQM1, Kafm7RvyBTpnM1QZ, Kg71YzrL29FaDQwV, KnbcNJh9LVMQyYB8, KpGVLtw2m4abgj9y,
KrWLQhNymAx4b6HY, KvZ7f3GLJQ9MVmPB, L4GbPrC2hv6TRckQ, L4GgDdhCHJzx7qFZ, L7fPJM4Fq9Y8mdVR, L9BdJqGgZFpkCtnr,
L9fXHdaK3cPt7VvZ, LaxT1XFh98HAzpPR, Lfh9P4J61VytWGkw, LwTNrdJ6zjnmCKZg, M7rbCABmXtVTZH3v, MH9gFnGK1bvaYhNA,
MKjXLWxn7t2maqd9, MXDKc6LGpHq3k1vf, Mdy1jhwxF8AtRTKQ, MpaBFLAfqTb7dzcY, MqGj1HJfX7CgrP32, MqmRkWz6ZFwAfKxp,
MyZGhvYbCJVtdj7H, N8wyX9FR3TnPBpx2, NAK8CyqwtV2RbB97, NBJvV6WCg9ktZrHD, NC2m46DxFhBz1vwd, ND2ZM8dCmFBXKWnz,
NGDTVLr7vzQjnCYt, NZ8jY4wW6vTAcPCJ, NZHxnkw4RQ2T7Wg8, NfVtCBWXdb2c9r1Y, Nn2GzpaC6rh93Bqf, P9jxQmbVBwKYdqCM,
PC1M9hHgNxzn7VjF, PD74RWzd1vAmYV23, PR1XaHMzYL6m47Gq, PR8dn7gT932ZbK6H, PVHbqvaXgcWGF6hf, PcJyYBT7WGMqpLm8,
PdFTZN1kDpWxtyfa, PdFynjQZ8aA6hgqJ, PrbwXCWMymjL8Hak, PvTg8dk24FwzX1hZ, Q4qpAfNLdWx3KT6h, QBdJpmVM31WY72fH,
QHZCpDWdmPJBRFLt, QRGNbq3pH8ZKjJAB, QWGm4XvafMDhkVJY, QawpRxqVhrA4NGXZ, QdwJD6mHNVfBxrFp, Qn4dj1wYXBqD3m7L,
QqLkgPf3Z4dznBtr, QtgCbHWcFXN6jMAn, QvXKRxd7GBh4VjwP, R6ybrhfFWG7gvtJ1, R9JmTLqfBQwXhH6b, RQJTXpABKkaFxhjt,
RQLP96W41TZpMDxc, RQdWNhKTP2qBw7nA, RT1Nz9qP7b3LJdW6, RT416mPWkvJFgM2w, RWBahpJkAgVPGNFx, RWjNGhpVvJ36c74n,
Rfkdb89YQNxyL62M, RjKZgWQXzCDy96fB, RkqGcKZ9TBv1NgpA, RrqyGjMmAxHJZL6g, RyDHdZQYVB2PcLqf, T1zFLdXyHm8xWcDZ,
TDgxaVBAWQ96HdXv, TK24w8Fvpc1xDbRr, TLz2dBaAhGmHfgFD, TN2bP8zQdyxVBDgR, TXwZBQHj1Y2LPM4C, TY6PgvCzwMt8HJkD,
Ta4fLJj32kWzmXgw, TcNp6AFaCRXkdBVL, TdZh3tDzaQ9Kx2VW, Tm42j9AJcV6hrbC8, Tqwtgd2NYv8WrDba, TrARcLPHq61MVg4n,
TrGWBmHZ6p9DwvaJ, V1XQN8DmnyzRakKW, V26p8tfmBF1KdgN9, V4dBhLwD3YZpgPJk, VDHGAnJ4FLvw3TqW, VGzkZ8tdYFRwfX2n,
VHWwATjhrxtnzCyL, VY1qcrJ4HxjCFnfX, VmgqPWGND3RztJBc, Vnv8MY4q3ZKmypg9, Vtb8Qkyr7A1zpCKw, VtvCpR9TK4jHhNwc,
Vvhkgc1rpfDFjLZX, Vy7hfAMHLgkcWrqw, W28BmZap9hvFkt1R, W6NMxX7BkTYQdr1v, W9RBymHfwz7TK8Gq, WHYFqtknwJ4Xg2fK,
WQDN17aAkMT2tf4q, WRXxpjZcGbt4C16d, WVj7gKrz2tT6yfwa, WX9qwgrB3xGph7mJ, WaptR789mXANCh3v, WjDJXCHz8kwxTpQA,
WkQXqbMK7JjV4ABd, Wq4XVPGA6CvpZwxR, WwPYbgvAQr6pNVMd, X6krbCcwV3ZHLp9J, X73w8hANRMqvam4k, XJf6ZABVhHaxgmdy,
XKfM2vAnWPHtq9G4, XQDYTCwN8JkqgVWa, XQmMHk8y1JxC7Kq3, XqQYd9BpCGFmcjJK, XqpfVay26LGdQmkh, XwPJHVmAjQh3YTF2,
XytmY8TQFjpC7fKP, Y29j4KZCAcvXy7Hx, Y6LGBHaq8AVfjQrn, YFkDQLjn13b8vyfr, YTyBWAPjJVN9gmMF, YVdTBKcmMqGNF1yQ,
YZ1wNWbFA9H68Xrp, YabqrnBWdgQLpx3t, Ydbat6hRBJgDy9G2, Yg1xfCnHTqzbJNyv, Yyrb2WHMXnjg4qhk, ZDaJNBWT69jHfGX8,
ZNYqwcFVjxz63ABk, ZcC6xT3QhDgrHdKL, ZdQAV3Dy12W8vB6R, ZdngxT71CyYaFRMv, ZrYG8vXWTC6F4yQh, Ztd2myTWRM8BYNQ1,
a3XBGfYHjFAwZNdy, aMZY9nWkmKByVTAv, aNYA9PzjCMbpGtfv, aRLP2JdQntKzTx3f, anAt8MrDB3kpQ6Lw, ax8YgMTZpWn134fJ,
b6M8QqVjYpTNa1Dm, bFBk93mWvrMYTzP1, bXBgzWNVT96xjKaG, bZ8fqNxvWBwMnkXa, bdK1Xvg36T9Lrmfc, bfWDTQPjnt9Ygd2K,
bgycvf8pzGCqNBDm, bkvZtGC3WaAmw9rg, bnGFMvrLfDYqBN1z, bp8jCcfTa7g2P3xX, bpAFaRQj4BJ2CwZ3, c1p3Cm6bx79GgZjq,
c2HF3NWbaGxjfD47, c8zBgFj4raCKkGL2, cPn3g4AVrzFC28Zp, cQmtM3HFqA9h6vRK, cVF2KvqXwt37rfJz, cWnGN8dJmBPR4FwD,
cXL1Zp2FjNDnPdTH, cbnDh3GYMVX29xCd, cfJ82BVhmCWjwGKk, cmjTnH2apGryXR1Z, cvRt64Ldnx9wjXFa, d1JDaQ8q39CTp2gN,
d69tmxLbpG7Wq3kh, d92kGH46DPbmJAFW, d9zp84MZF32VcjCa, dKX2RrGT3Y9hnF4M, dKf8Nhr4MJkQPzqw, dL4trnyq9paPGKJc,
dZ9XapFTVWH14MJ8, dgxVz1N6JjLk87Hm, dh91QyRWVkN2aZXF, djZxw6JQNvF3p9tb, dk84NYFCVJaqL2BZ, dtCm3xkDnZ69GAzy,
dtqaDCLhXYb6BM1r, dwXv9MZWLKGFJBry, f3nGB2Fqc9zgQaWD, fGN4YpAdHJgVTy8D, fN7tCbBLrch1mWFv, fNB1YKqMvkmnw49L,
fVaQLr7wXTDZRdHn, fZQT3VFYG8LMjpNW, fh7tXKrzyw12dLW4, fjqGhPJdTmDxwH4V, fmkdpwVvgcntZxQM, fxpmV6DvZFQP8Hdt,
fytcnzZ3q8wJMp6X, g1YV283cxqG4pWm6, g1jbdaw47PcBWfCp, gCY8xcNAV9JkFL1Q, gDhPdH67mBMwaG3Z, gKYxMJ891D4CcrTn,
gaQPAhN7zfcFd2XB, gaTQH7Jq6fR3XVGk, gdN1cBza69wJGKZf, gm1dVZJCztNTwq8Q, gtpw7dDWYBfZacz8, gv9V6Ty1Qa3MBZW7,
gzXV4ArFDqyxG7Mf, h2FHr9mngGdYNwf8, h78XbgTK2zvrjfkH, hCm9xAQktZgq27dc, hDwjHp3BzvGNKQ47, hFd38mrtGvzTXMWV,
hHVqt8Wjv2wk4bmg, hR9BDKbcPFNxqVka, hRA8aFDXMVrw4gbq, haAMFPjKd3xvNpJr, hfdjyxV9GLrBQYcA, hvDbwf81aPNry2pc,
hxp4F8HyNrQnBG6g, jTK2ZJGvdg1Qfn7D, jXRnGCBtVYDqfQZK, jY9zAXQnLkGqwh8P, jaVWhxJM7LF28dR6, k6qa2JPBHGvYdWnT,
k8tr6TpNAzRdanWX, kBQNP7Rmxwvr3tY1, kBQdFHLZDJarNMjT, kBq6hmt8xCAvZrJy, kCAvWahQ6n7yd3rZ, kTKH1qFZYJhWvXVQ,
kX7FtxzjfYnw69TB, kXCv8JGrBKRj6QNg, kXtwmgzJ8hT4rK7d, kaV6Qg34v2xYRCT1, kj7ch2vw63DrdFLz, kpwtR3yJmZMVCYrf,
kqZhtBzNx4cVRYwW, kr83aFhpMDfRyzvT, krybD6pn23qctVAv, m1APDyT73GFKd2wL, m1GhaMXgbHPLn387, m4dCL16tqnN2D3hW,
mFNr9v8BCQh3f24g, mGaj83FNknJHpBvX, mTk2BJK7FLQWwcC8, mY9aApqQ6NdHjGLW, mdwkArzCj27X41DZ, mfA6MCQkPbFdRrz4,
mhA2QR4BP6LN8FYf, mj1kGdT2tJNrqR8K, mpPxkJzbQyLfrX96, nRawyr8fVmPg1z2K, nTz1vgfdJYW8XpKF, nW8CDGVNP3xhtAa6,
nYaVHwrBD3Ffbv2y, nYtvxcMjAaDLpzf9, nw2xkAQPabFB8Rgd, nwzB76QmRjhX1TLC, nzcBtpgDa3dLrTmV, p27aftcMZRrQWd1K,
p2D4K8RMktFVgT9Z, p8jYznr1xbMakgLV, pBDLzZTdxGQmqNCR, pBxZRYvLNfVDn42H, pHxtWjvhNAGq4Dc6, pKf7NdLngQxP13k2,
pPQD8rgT2tdaYxG4, pPqJfKV2k748Ldgb, pQR7HzLhDNWTqKZ4, pgqkzDfhVT3mtndJ, pkGMLWf49anFx7yA, pkPK1vjc2t7rTgZH,
pqKWtfN2n4J1TGwg, prGRAQNfTdxFBk72, pt1N84zWcXAZnCfY, q67Y8Pb9WKNzAyh3, qLMkzwp97H8rAJWQ, qQJPwYDvVcmWnh4z,
qTBFXxkNMavY92b6, qTNVfgKrcaR2BH6h, qbRGkr2J4yQgaDxY, qcN8ZYVRbvG4k7AK, qfhXJ2rAxyCkTvHG, qmYP9J6HByRKFWvX,
qrCmT4HYWA7KLRkB, r2dNzwXQ8nfkjgBq, rApMHbqFCyLh87GV, rDQvKCTYfVxWj1Xq, rHLfPxvRCX83G79k, rJaTCp796xwvqL1g,
rakK3JgWVztdnMfR, rdKvh7BR63YzwNWg, rdq9znPJg486tAXj, rdtjnfKcwkvN4Zhb, rfgDYKah8wpGbxnX, rvPn71AMTwajKNdG,
rvc39NCA1dpaGKFL, t1yGxzP7L3Aa6CQr, t7mDkLy2G6fVhXHJ, tBVKZzdATj8kx3fF, tC3vwdKyajnPxcfr, tGRZHM9wFgNYmf1L,
tHmvawdXAzRC72qD, tKWDPrJAxYvNLqm9, tLbxT8vzGVdh2jXJ, tMgf3AKWjBChp9X7, tPB1XdqVKxQyTRw2, tQ1ymLaFbAT8c6KV,
tZY2KRFTGfyh9WMV, tmbaz3Z1JxMA7RYH, tpVb8fFJM1aTNQcw, tpgAXh6aLnFDKyQ9, tqxDCdPfNkXKQjyp, tqxpQJPZDHkLA2Ka,
v2t1VkGxK4Dm9Yp3, v4ynHhcF829VprmA, vBkH8W6NVg17DnPX, vGW4kA6pNVwn1Z8c, vJmHxwgrWjR2Kfnk, vNJaB1t9d2hTPxAC,
vTW2MZKhFA9GcyaV, vgxq8Hkm1X79MaGJ, w2F1fVA9cY3djhNJ, wADJ74mV2NdcCLpX, wBL8JWmnbtr3zyNa, wCFPYVcykNZQKL2t,
wFgnz9tGRTMYK4Pr, wRBLd8bjVnvMqKZ7, wWX2379x8aY4C6zf, wXRCbqdLt6mAg8aV, wa1LDhZMzWyd7NCn, wafLQr31X6VYCmNZ,
wr3M9DfXFQZTqj72, wvtyBRzc7mXfbZV6, wxR6KAYyncqvf8HP, x1WVhMmGHqrXgJK4, xFY1LmP4twqnyGTR, xGyATg1HbPpRDLqW,
xY1MJ7WcVCGHQmgZ, xbRZTD2aYhHFXmGB, xdZBDCg6aVFfhr1M, xnRmFTKtYdJCGPaq, xvHCBa46VGXD2L8w, y72Cf4pTxQ1WFbaV,
y7TJp42XGtDcRWbq, y7qaY9Hrc4QxgCFW, yMbqGLNh6X2fHC3D, yPJ6pm4Q8M9qfLag, yTF7wAJ8DXRW6YnZ, yW4DYmfQzHwXtRV1,
yaLC4tG2WN9wr8JT, yaWvJ4Fj7YCQZT8N, ygMZKDTYd4qCQ9mP, z4DmgHWGP8RFr36q, z7gjr82BtZCmLQvX, zDjbNBLmTKqy27QP,
zKNw1PR6Bg84ZqjT, zPGf2QWgj4rhZXvL, zQV8vpGTDNr7j6YC, zRHK2GChqwxZW9VB, zW8FZL4Q9gjJT2X1, zXpWRQjwqZ1xn946,
zY7HNRDbc8ACwLp6, zdXvb4R2NtpVJ3fk, zmb3Ddp2ftWgXZvk, zqDZF1raYfbp8m47

Consecration's reading rests on 902 reports: 399 of those above and these 503:

13zHb8c9LtRhkMYr, 14tADW8fNJVQXHrc, 16BYdxwbpcHjryCh, 18rGgL2wPx7qmdFJ, 1CPRqfXVdkxnvTcD, 1DLQRC687z3ZrdPJ,
1MdJNWwkzCP42a3n, 1MyCXrhHbDB3RWFJ, 1YNQGtxavZV8bn3f, 1jAJ2pgtxkfLdhWq, 1k6M4r7mhz3wN8DK, 1r6gcjKk9VRGLW8J,
26WkGHdCc8BJVQmY, 28zNQK6a3ht9WPLG, 2NXchLjKqyQCanG8, 2NZxVQF3zjpkPLB8, 2d69FD7QXBaVmNtH, 2gw3GJC8H9Wac7VN,
2mH6cWdbnJCrptTZ, 2mqWBQ1ZnFdMw6Lk, 2qbMfC7Hg4wPXGVJ, 2zgQcv3AZRGm4MP7, 36Phf2K4BA9Jwrdc, 3X9ychCWZz1vTVxA,
3XfvJLYxcjGkg4Vb, 3acmGYqFhJRr2Qy9, 3akrHZT21hBmvQ8y, 3bLGXJxjMayZzgKB, 3qWHZBcKabFCxhzQ, 3rVjZ4gfbQm12Y6F,
3wnhGaBAmXpFk9Pz, 43z1gkhLftpc2VDA, 46jDKG8RZ9kWmdBN, 4GqKWrXd38Ag2wCJ, 4JfTm67hHAkgFwKB, 4NPTQjzHdJXV2k3C,
4ZNgpQTt89WPbjr1, 4ZX2AmrDnwGpd8WN, 4rHAVy3Ldbx2CJT1, 4zkBMtWVxb6HLnZN, 68B7qNxMZLtRAh9j, 6LY9avWMhZnmBFwb,
6MGyXhNF8gBj1a4C, 6NamK8QR3rCnhjxd, 6cYXnPWar1RwZK9D, 6fxJHmdyR8DTLhBt, 6g8WbNn9GT1XmDLx, 6j39DT4FKvcfCzQr,
6xygv7QnbRjLXGVf, 71RnmWvJ8Vkgrwy3, 79thcj6D2Ly1graw, 7CtxrXhp9vNAQHq2, 7GQH4fq8B2nRbtwL, 7JFdHpjVavhgNPRr,
7Tjny9D2bBpC3v8r, 7WhVamJDw1Ljvn8b, 7YcB9haxNGD463Cj, 7ZBmLpGN4VzH8yhc, 7bjXHQLvh123AtF4, 7rT1HbgmL9FDXvVP,
7tbPVvTkC6JYgyMa, 7xgA8aQCKXwB4kNr, 7ycTLwMgDBZ1z3Hr, 87b1gQfKRmdXM94x, 893b4Q7YMpDzNjxd, 8FczyNZC1bdp6w3P,
8HamhRy6wjgBzYr3, 8Xwf7YLnZcGHx6Np, 8ZjXWMvdhzwb1T6g, 8fpFjB7AdCVrPm9D, 9HZyfzQWVjB84Jrh, 9K8tJGrwBM3ZyVAC,
9WNwMp4QmchzHCk2, 9mWvTABwdH1KP73L, 9vGdVxzTMhKbXwZY, AB2wHk1PRbcXYhx9, ABmV4xfYvHKQNTgJ, AWDftL9aJZmMBxHp,
AYpMTHNX7y9vwDWf, Ac362Zxk9XKjbpfC, AdGw8Zz2hBPmJrap, Ah2pbDJqBXNtrF9d, AkaD9BMXTvRZj3fw, AzC64VwWcap9mNkZ,
AzmTJFgQ1rBPwMxv, B1wqgdmvzbnj6yGX, B3HVn4JQrhLdawxZ, BA3j69YLxpDP7Fkb, BXLbtpMR6j7fYyKq, BZaYpb9RcnKwDXtv,
BpPK1dqgHmabYhzX, BqrLfbNgtGDTcAhk, C4xBDqkhFGfnMHw1, CDdGfqmvn3HkMWtR, CXNKZaGRcHkg1VLx, CbmhaRgpvDHNX4fA,
ChazYDLAj8rnxVdw, Cvky42NQqX7bmxwz, Cx9qMztn78vjWAQh, CyNXHdAzDWvQZ6aR, D82hkm93KVGdfFMC, D9Fkx617XvGNA4Yf,
DA47QHNxLKkTMZW3, DKHYfqCj81yaNc4k, DLAGvQh8bd9MTmCj, DTGwzYd9jvHVmQNb, DnzJyMTBN1krtY6x, F3JdMzcTY8NX2LPQ,
F7p2MZCnTdYJ36Q1, FBPLVZp2gjGf9HyR, FBTAPRnfg6Gmj9bX, FBYV8WKrcvpGj1z4, FdmJ1jrcPg3bHtzC, FnQyGZLWmNhgJz9V,
Fqa2PczWH8YfXCd9, FrKL89R7QdV4AhjB, G91hAB8gPKqFRwvy, GCTBJQDqh1RywZ2M, GFbA7pqrf4C2mcYB, GJKwWba3fDrPyj2Q,
GJyYKLgQVH4b3fWx, GT7k4DdPbY3t6pAa, GXAQ2PhtzbkZ74Ng, GZWPrbJVN37dkH1D, GftnZTy6PMKBzYNg, GgyA7z9tVMNqX43h,
GkbhZnVD7T4r1tBM, GrbTp2FYqw8aC67j, GvBdKFbyLQnH76Jz, GxKNW36ZdkLBDzhf, H4Mra9t3CKQXmPpT, HBh1mZXVkKDPfynF,
HDMJ3rqcmLWPaGZ1, HJV8mW7rQ4DNj3kL, HKWTCMt2FqgnackY, HTfBj1ztqYcbpRvr, HTkMr7BAN3acwjRv, HYGjphRQ6ctFfg17,
HZV6hxmMYvqbz13T, HfRP1vZaV2YCM6Wq, HgfPRCaVm2JjwkLA, Hj738YfrZ1anAdxJ, HjTJVp93ZQvBbDKw, HmZRwXDp3qKNbzQB,
J19aNAxc2qHLp6Cf, J1zXHRfCw384bAyG, J6MXbPQ84dDx1fYj, JArgtvKmpXFGCyPD, JCKxQ1PgBdv3T4z9, JG89gCcma1Lbxrfn,
JZT2zp76A9HanMFm, Jc6AGf2bhLyqWRFj, JxBnpdT2j86qzLA9, JxCtX3QvY2ALnNf4, K3bAXnqxy1p2HDka, K6xF3DcnyajMVCN4,
K7RmXfaMTjbGwzcQ, KD9rkAV2THwZXzGj, KH8YAd72PWfMJN3V, KVzqPncy1HNFRMkp, KWAqhdrnxDYb2BT3, KZAyNqgzHQ8VwtdB,
KaDHpG7jWZq9Mbrv, Kdp4ArYMTxCZWHcX, KgZMjvNmcWPBXGfx, KkgF1hCnZG4f6pyb, KrDG4wFNQpdVR1kv, KtkDR4XrTMhPFbBp,
Kzawj3nrLN8FtJ1C, L1HV6DZB8gYwKja4, L6rP2DgBtTG4KHv3, L8wfArCJdjpR4NGg, LBZWap49jNFyD3VP, LBcP63bfFnmJzC9Y,
LF7bMxdTH13ZYaGp, LJKatxPjfDqWwFhQ, LwVQz8aXFHmgdZND, Lyt7P3VHpzC14dmZ, Lz7yajnTJRH1P3rG, M4Hnv3DBGYy7K6Ta,
M6xCmY3Pd4wgkaZQ, MAf2yzqWt6knxGhN, MJBrZgnwHK8RYA1d, MPnk2pB91WVZTrgD, MYNnaPpDFAZVvzGr, MtLkrVv8whNAdK2C,
Mtqz1p49BfvnGyAd, MygGCx7pWTn6bKh1, NCtdmkZ6qXvxA2Vz, NJ2xDHnCAR8BXLMt, Nf3yxkm6XQrF2LAq, NgxjrYwAtDTnzKJM,
Nj4JHgdzAC7tXxhF, NnzKjcv4MJ8pW1QZ, NqzkyL6jhaZKJXwC, NwnQXD6tLAMx2yJG, NxBmWtLrhjHKMF1Y, NzhLWx6baZkXTVFv,
P1A8hzZfTGxaNv2g, PAx7fVrv6dZ9cNKC, PG3aKBnDJtpwdjfv, PJL3nYkF4hHAZ8jb, PMqKcQyA6ak7Lb9Z, PYLvhN2G31nMHxVB,
PfyTD632r9nXGbFv, PmQ8aYbMfhxctC6k, Pn4VmwMyJBALQZTc, PpTcnbZ4zqtkmgNf, PyjdHqGZ319xFvMf, Q1NWw3LGjptDgz4F,
Q1Vaghd6b4Mcn78D, QL67hAdbrGV23Jp9, QVdbpPYcLJmhjxqF, QY7qXWwt896A2GpH, Qw2akVCYKBFfqHvd, QwDMY8PBx2KgJby6,
R4y92czhFrkmtfYA, R6nwtk9bJLpWQ7zT, R8m3xZ19bHTGrP4M, RBzLxAJH7kfThy69, RDzYNLwKPBkaGqAy, RFWrmtvz3gAhPkjZ,
RG7VfaxzJFtKH9Tj, RPMvL1HC8n4AdTwW, RQpaX7B8PYVhD3vy, Rb6m7grDXTKv1Wnx, RbDj8htnZCBaWzr2, RjxBmPQTMq9ZahNb,
RpWmra2VMtH173kn, RtK3z4a9D7F2Zbd1, Rw4FAdzMD7Vp6na3, T3a8ZkW2dJ6jrMvN, T3tYRyr7WAQFjd2H, TY8hRktpNaCnDXM2,
Tb1347Ydh9cgMFw8, Tmbn84VwC13A7kDr, TmpqMftny1hV6akj, TnktYFprB2WdvRgZ, TtxDArM917n3kvqC, TwML1maJHcVt4nr3,
TyLX62gKGVbJQq4W, TzkJ7c9dKqwxDLWA, V3FnJHrq7NWyDfx2, V4FWBAJKbHZN1cG9, V7AMDmcZWBYFpQx4, V7rWM1fCGc9jHQKt,
VDxG26HRdgamMr8J, VPjL78AzYRkbpKr4, VQ9cjWYDRqFHwTvn, Vaw2xM7Cg8BAQWHq, Vc1NqHTMg7kwrCZ9, W42QvP9xzZGhNqgD,
WG8mDbR6Ffwj7gMc, WGHjMwrZKdXVvR8L, WPK7fkNR1QXJmnab, WT3Jd6tHr78YZD91, WYjHkp62XwC4PNVr, WbnaLTZy3Xdcz6qg,
WdbKG4RkmjxA7YV3, Whwg8QmTVK1JNXac, WkDMPfz92g4xaYqR, WtPgjyzN6Y9wfMrX, Ww7g2kXh3ZMYHLcd, X6VrbmcFnw9P8qpt,
XN9vKF1yL4zr87GP, XNZGPQjVvk2BtACR, XVGLhJMyQgzbF4rH, XfzKn3A1xVM2c7Pa, XjYJfR93hFqrxdC6, XqCjzDTyx7VdQHGF,
XqCydHNfMbG8PxW3, XwnjqRN4ZzLvg6Hh, Xxdp4CwDkaP9b7Jg, XyAJzNWLYK6vZcgG, XzhAtaMyC7bv1ZGg, YJk2gqQRyHtmCG67,
YLdrGB6ygJ3aqxkD, YTfZ8ygqFncjWtPJ, YVMcL1DBkbNC9hxH, YfMyHA28Wq4h6Zmw, YhjAfbXmTJr1w6aP, YpBzGKLbAVq6Dr43,
Z9MAbRgxBtQTN6wG, ZB4q27cwCW1xMDyL, ZDWf9phdnbVJHgc8, ZNHL8xW3Kz1tDrwG, ZNnVbJTgDQvAmkj1, Zt4Rqa6zLWXbFB2m,
ZtmLFqCnr9MABpcx, a7BhrgyQtXKvD3fw, a7VDZcCkGArwj9Nn, a87AtKXBVGz9kHfT, a8bVYw4zgT3NMpZG, a9D4j3MTzB1Lyhfm,
aAZ12KcHvhgGBXPY, aArB7Nt1fvDdKn3z, aLbKnMpWdh3TgrtV, aQWT6p3GM7C4VAYq, aT6n7KM3N2zV4HvP, aTqvhfLVtnrj36Ag,
aYFy3jKM1n9ZT2pv, aZpGJT1d8kfLFxN9, acMDjXZRNFzvP9C4, akbgxr4CdvnwXcyK, ap4mkNjTcXDA6zqH, b3ny2awfxjWHqBFQ,
b7A2GwV6LX1py8an, bBjn8atJXLpZK16A, bK7gCYxWA2cMmt4F, bNxzM64QYFGnh2TA, bTxQgcYFKBRztv9H, bVCar7hZYNDT64pM,
ba9Xj6JFCyM12YTx, bcA4thgFNvTp7fJ8, bhG6AgnxKYpRaLy4, bhQYN6cjvq2tg39x, bjw3fxTzarpPRWM4, br9J72jyxwK1vPDt,
c4C7HaT2WdfFnJNx, c6jzx4GN8RWJV2rF, cDqA68wHMpG9XtvQ, cXGKwPDbh9myrQTB, cY12RCrHq9Dv67Tx, cZ9B6Ay3RDTWgq4K,
caACJQLHpMW63wFK, cf9LwRYktpgvZdH8, cpNH4V8G9PDWZA6Q, d6V8hWkNFQ1yKPTt, dDnjV4YFPmHtvW9g, dF3NTmwQ6YBZxg2p,
dPJwm1Bj7rQTxg6p, dPYjVg2Mw7ftmp6X, dQq4Y8AXDh67nCf1, dkrFLhPZwtxnDgfp, dnmhxPyrQj71vpZ9, f2caBgzHkKRbN3F7,
f32xyDMjJvAdBHa9, fA2BqFcawjW6KkNx, fFLqRBygmYJKPvzn, fLjb6AkMvG7RXZpW, fM4nQ2tKmpyWBLXj, fMBa8pz9tn2jFNg1,
fQBvKMVdw1RNZHpJ, fRbxm7XVTNw8CYhK, fWTHCc7tQvLDA1xV, fkJYbVK4tnT7mCx2, fnXdvVwPqFQh7C6t, frGARNWFpvzMwkQx,
g1Z7RMA63HBCLtdD, g4XLpB9NAJPw8r76, g7xGQA9Pd3Da8k1F, gLJ4YfQMWrdVXNPx, gW3Lq6KYRfTaCAX7, gZ4JNBfHzL6C8cPK,
gZxQ7pwnNrya3zhj, gbPJcNvHG6ydWazX, gpqyFGB3MXWcdjQK, gt2k1FTHwybp948h, gy2JmzwBj6MTKcqD, h3bXNZAL1BFC76PW,
h76zTrwcRQmWYvVH, h7nvgWkjYN6watz8, h9f6AZtxCaKRG4k7, hCjR7DZrwf9T8Hpk, hDWb67AqHCYF4nGg, hV9G7gfAjyrckqXN,
hZwnNYgLKGMbXkFD, hmACT7MGjPKNrbnF, hwBvpVCGWtH7gKXf, hxkaznrQZLPwM9CT, j6avdVGFPHQLpXnB, j7x2dX9DCc16kw4H,
jAqXz8PN92ZbG3nc, jGdntFWfrzT4qNcA, jMmXg1YJzHT4pZ8b, jTYMFPGQwLXVqRag, jZKRVvhCXWwMcATb, jhFx2XRzg9t7bnqN,
jnRgAW43cLfTdpaC, jrzv4GRTAdfa9ZnH, k9VyMhnXLHBWdv4p, kB9pVaYtb3C4GHA6, kTMRVFyAtgDpWH39, kYhH4d13pTFMLGBX,
kYvf6GwJ7BAThRXL, khnPbGzBX3xrTaAq, kjGgzv6mnQxRw9WF, kv824Q6wrtHbjWcC, kzRvV8MCX4qjDr6G, m3VkZ1hWgYQFBA28,
mByrn4hLG8pFbK17, mC4grGRVQt7bWzaq, mP7DvAt8gTNYGh96, mQG9BbgMHTWhcfrw, mQxY8pRvq6GZykDj, mVTX89qHahAvYG7d,
mXv9TLrc73JbCjKy, mawfVDYkcCTXJrgx, mdqwXZT98yF24fhG, mn4rDtPhMbBjRFCv, mprAaDbTyH7Pvj9R, mtZQYWVLd9J2FA4z,
n2vGkQhMjbrVaf7X, nNaMPcDkxp8tFBzG, nf7Vka8WJQdLP9yq, nfC91mcXzG4Dq8rd, nrb6jT9M8wvZGNzK, ntb9cBmQDyVAr4Hp,
p62vxGtyAqhgB31a, p7JF1WtkqdGmTz6x, p7yNQBqAHGbX3DMw, pAfkcXGzqbKBMyx3, pC4NWrygnRVYtLMb, pWkGJH9gh7Rjw2DM,
pYcgRJndKxf7mkCG, phDrLBTt2Z4RWm9a, pnJhFXBQWN3aZTfL, prC4b1DB9TncPJXa, q7WCbM43jVX2hkBY, qJM3g8h9ac2KmbdL,
qNW6chZ3xKJyzDpQ, qRp4hAPFGCyf6d91, qd4Jz7prt1XgD9Nm, qg8hFPkMNXKWV12m, qpRrg3FTZd7KWmbf, r9YyDGd8Mpk264mF,
rK4xzdAWtHvc6La9, rQ9Td4BFRxjXwLCA, rTJ2d6QwfypanWhv, rTzFjbtDqY4xVC6f, rV3PvW4Ybd968Hhq, rW7LgCmD2wy6pJRt,
rYj7BxLKmAN8t2fv, rbLjaDMTJ4R8yW3X, rgGzYpRAq2Lc1TZN, rvYCKmDXywQhfd1c, rxMg2qay9DcpAZP6, tBhGz9pPL4wAHKRC,
tCycqZ3AjPMDwpBH, tGBNadZg7VYMnXKA, tLqczFYa1QHZAky7, tMd916zx3Tb8KQXF, tPpHCJ7ZQj3DnFf6, tXwZJ3YMpg6vDGK9,
tdgRQcrLDf7qbWjY, tfVvJR3aZFgz2CXn, tfdhHTZx8B6azF24, tnvK918jwD7ZaqQd, tr4wnmvhKCJ2786R, twN4W6cRgDyMA2vT,
v3wnGDTZQ1FW7gcA, v3zFR4Kkfq7McbwC, v8WDNj6fQKk4XGYB, vA1pV97CnHNrLgM4, vATykarB32KzHJpj, vBa18pAWbDVKcCPY,
vGxLrFDkg823p9qK, vNTdcYygrDPFWXk1, vPtbzZL1fXFKqYNV, vXtCnFpq63c8QrxD, vgP3mBXfNjqWbJVh, vkDNAZwPx1GaTbhy,
vpmnQy1gjYD89JtB, w4PmGQYKqZBcxT6r, wB2TRPGLVM1kj3g8, wKD36vgyhPBMrVRq, wM6tJNAgXHK1mZ2r, wVFNjbyzkTJK7Xt6,
wXtjcA9ZVxFDmRGL, wdRZpaVcAtDkGPNx, wrZMkKa4BFHqPLAb, wxG7DfAyJWTR1BYQ, x3D6b9cH4jk2YBJm, x6h24RZfAkVNDjJG,
x8hDWm6Ly3vr9c1Y, xCX8YjaRrvKq6tfg, xD4PmaJMrFkz1cH6, xDwFaXG9nCqjmKHQ, xLW6ctd18fKZ4Vqn, xYvZt3LdKCwz8H7T,
xaJmwfck4bKqpQrG, xt7BwRzWVvbKJTXp, y9mBZDJ2pqWwkcRH, yMYVXpTNcxLJGBCz, yRYx2r7cb1w8nmtG, yTazAKXYtPhpN2mZ,
yatjYw6fLr7Zkdg1, yfJRHLFGZ8vpkM4A, yhq2JbVLM1H4CfmF, yjQ4JrR9bXZ1aWPk, ytYxDTd1Q8pW7CBX, yw6Hzd1mphGk8vTJ,
ywQgk4DtJLRWKYq3, yzB2n7cmdAGgV3Rw, zFrw1PcLAV79KDxH, zN3XLGdycR9QkMFb, zV8jZwTtD6PfRaMB, zYjf8K7Xvw2QhNAg,
zaL39HNqKXDA6gMd, zcxQyPkdpqf9LRhA, zp62Nc3GRYfVPtJA, zr6R4LyA29ZJN3T7, ztGLgnRx3MwrdPDX
