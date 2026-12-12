# EV-0116: What channel ticks, waves and casts roll: Arcane Concentration and Judgement of Wisdom

- Claim: Blizzard ticks never roll Arcane Concentration, and Hellfire Effect and Rain of Fire waves never return
  Judgement of Wisdom mana. A Blizzard cast rolls Arcane Concentration once, whatever the number of enemies in its
  area, and the roll keeps a share of the talent's chance that falls as the rank's spell level drops under the mage's
  level: all of it within 11 levels and none from 32 levels under. A Rain of Fire cast returns Judgement of Wisdom
  mana once for each debuffed enemy in its area, and a Hellfire cast returns none.
- Sources: Forever dungeon reports on Warcraft Logs, 45 with Hellfire or Rain of Fire, listed below; fights where the
  warlock cast the spell
- Game build: 1.60.1.70862, 1.60.1.70888 and 1.60.1.70938, by report date (counts per section below); hotfix state not
  recorded. No hotfix changed Hellfire Effect or the Judgement of Wisdom rows on these builds.
- Date: 2026-11-07 to 2026-11-14
- Pull request: #1021
- Later count: Arcane Concentration on Blizzard ticks, §Count of the 2026-11-07 to 2026-11-26 logs
- Later count: Arcane Concentration on Blizzard casts, §Count of the 2026-11-11 to 2026-12-01 reports

Take reports from a search of 3,226 zone 3000 reports for the spells' ids. Count a hit only when it lands. Tie a gain or
a payment to a hit or a cast by its timestamp, with the windows below.

## Arcane Concentration and Blizzard ticks

- Count: §Count of the 2026-11-07 to 2026-11-26 logs

## Arcane Concentration and Blizzard casts

- Count: §Count of the 2026-11-11 to 2026-12-01 reports

## Judgement of Wisdom, Hellfire and Rain of Fire

Reports (45; builds 70862: 7, 70888: 3, 70938: 35): 1A6dkC8FLqvxrfQz, 1KF2jNqTzc6VJ9fp, 1NBKq2mDWghwR69z,
1QLd8NAZqKhDGRzy, 1aBhkzdDMZKGtb37, 1b7PdYR4HhDXBGT6, 1kKGT9BfgJjbFdNH, 1nTQBK4hmcaLbFZV, 27jZGhfHgp1LR8MB,
2HMyR6kfbWKzBhtv, 2bdPF6mYxvJgZXK7, 2zjykrAbfwG1LZBM, 34QpBng2Hw1t97NP, 3B4wmh7JGkQq2Ndj, 3T8GrWJRdBkvy4gz,
3bqWjVMPpDfdCgYz, 3grN8Rct9Xzknm1H, 3yjCr7kWwFnVRXTd, 3ytgzKdVNcxfLvAC, 49qnrcjm3ZGAPYgW, 4BAyv1YW2hdpq3fc,
6B8DyLqvZR1VFX2W, 6WgpmHQrv9kn1ZXJ, 6cB7yxbjPAYaRn9W, 6f2mtzphbVCgKYJ3, 7cpTkjaFB3mz6VgM, 7pALnmqJNKbk4cZ8,
7tLY1pVK9wRWPABX, 813rPaLtcdpHy67q, 8LaNq1JXfZzy3Dj9, 8NMWGB1n6zdLtPrY, 8YLV79MjFGtR2QWc, 8f1N9WC6ky3jZcaK,
8gXL7ZMhQPmynT9w, 9YgjFwnydrJN4b1Z, 9zBrCg3GdAQ14va2, 9zYTDgb68c24vJNm, 9zxHaWbYT3gqDQvF, ACJ4XDNLKgkZdtjc,
AH19FhrR27gZdzmV, AHaVwhrgcm9NM2TZ, AQdfnNFX82TtVagp, AZc2TaQNgb8VGX4C, Avwb6ZLJHQKyfhM9, B7hYPwdmMb49fa2A.

The mana logs as a resource change with the warlock as source and target, so the log does not name the enemy that paid.
Count a hit only on a target with a Judgement of Wisdom debuff up. A clean hit has no other own hit or cast from 30 ms
before it to 30 ms after.

| Clean landed hits                                                          |   Hits |          Mana within 30 ms |
| -------------------------------------------------------------------------- | -----: | -------------------------: |
| Direct spells (Shadow Bolt, Searing Pain, Incinerate, Immolate, Soul Fire) |    706 | 315 (45%; 49.5% at 300 ms) |
| Wand                                                                       |    224 |                        47% |
| Dot ticks                                                                  | 10,817 |                       0.4% |
| Hellfire Effect                                                            |    502 |                          0 |
| Rain of Fire waves                                                         |    588 |                          0 |

Rolling at the direct rate, Hellfire Effect would give 173 to 226 payments and the waves 214 to 265. No mana event has
a channel hit as its only candidate. None of the 1,406 landed channel hits, clean or not, is followed by mana within
30 ms.

The Rain of Fire cast pays 0 to 22 ms after the cast line (16 of 110 at 0 to 1 ms). It pays once for each debuffed enemy
its first wave hits:

| Debuffed enemies in the first wave | Casts paid | Payments |
| ---------------------------------- | ---------: | -------: |
| 0                                  |   4 of 118 |        4 |
| 1                                  |  66 of 139 |       67 |
| 2                                  |   21 of 29 |       31 |
| 3                                  |     7 of 8 |       16 |

With no Judgement of Wisdom debuff up it pays 0 of 1,275 times. Hellfire casts pay 0 of 121 with a debuff up and 0 of
756 without. Every effect of the Hellfire cast row targets the caster. As a control, Touch of the Grave drains on 25.5%
and 21.0% of the same Undead casters' direct hits. It drains on none of their casts (Blizzard 0 of 324, Rain of Fire 0
of 171, Hellfire 0 of 100). So the casts land as hits that deal no damage.

The Blizzard reports hold no Judgement of Wisdom mana for mages. So the Blizzard cast's payment per enemy follows the
row, which matches Rain of Fire's.

## Count of the 2026-11-07 to 2026-11-26 logs

- Sources: 40 Forever dungeon reports on Warcraft Logs, listed below, fights where the mage cast Blizzard; a combat log
  of a level 60 Frost mage with Arcane Concentration 5 in a group
- Game build: the reports 1.60.1.70862, 1.60.1.70888 and 1.60.1.70938, by report date, hotfix state not recorded; no
  hotfix changed the Blizzard tick rows, Arcane Concentration 11213 or Clearcasting 12536 on those builds. The combat log
  1.60.1.71091 until 2026-11-25 19:11 UTC and 1.60.1.71139 from 20:16 UTC, after hotfix push 114399, relogged
- Date: the reports 2026-11-07 to 2026-11-14; the combat log 2026-11-25 14:33 to 2026-11-26 03:51 UTC
- Pull request: #1021 (the reports); #1280 (the combat log)

Reports (40; builds 70862: 1, 70888: 2, 70938: 37): 176QTFWR8PtdfGZB, 17AwLhaHjGqWtgrk, 19KWay63j2HvGdgQ,
1BNXynxVbH4kGt8R, 1YJdRn73FrtMwvxp, 1ZJVMgcYWTyRQh2w, 1ZyhaVDdFtTYWMcC, 1hRZ2v8PwKWt7DkX, 1pDcTvkrCBhZJRgf,
21YWbyCHgRZ4xKFz, 2NtYqxGZK1nDTCBh, 2RdqgkHFNVMnKCh8, 2xhVyXGW7gaDjA4J, 31XVLHBdfaFMn7qT, 3ZkcGqzWn28BQD4r,
3cWGP7L8k9tMDJAQ, 3g24PkCNcApvHnh7, 3grN8Rct9Xzknm1H, 3tvhxT7fRQNdL1wK, 436rTjRbcgA27Z91, 49kgZ36jfGADhRwc,
4BFrCYZajATmLfgn, 4LrMDtG6T8AVRJzQ, 4xD1ztgPHnjbfAJ3, 4xQYfaGrkwBAnzWV, 4yR3BPdmJQkr2FCH, 64aPK71NMR9LFB3Y,
6KnwtMdF4gkxGy1N, 6NW8rCvj4bctK7PZ, 6TcNHMBR8afV3jq7, 6Yb2VmchGXjZKv9w, 6Zzwx92Wh4qFVLBp, 6jqwbMpRFxTmHKkX,
72rtnzHfdYM4DLv8, 78Bfj6rPXNndxQDg, 7XK1DyrJ2TfAQ48p, 7ZxcPNTjqvfzQHgX, 7cpTkjaFB3mz6VgM, 7kxNnWGw2FzfLJtR,
7qgPz34dAnxGT9MN. 48 mages gained Clearcasting. 35 of them cast Blizzard.

In the reports, a gain counts for a tick when the only own hit in the 300 ms before it is a tick. Leave out hits within
1 s of an earlier gain. The same mages' direct spells gain on 1,209 of 14,856 hits (8.1%):

- Arcane Explosion 7.8%
- Arcane Blast 8.9%
- Frostbolt 8.1%
- Flamestrike 7.1%
- Fire Blast 7.2%
- Cone of Cold 9.3%

In the combat log, a gain is an apply or refresh of Clearcasting 12536 on the mage, merged per millisecond. A tick batch
more than 0.2 s from a cast gains when one falls within 60 ms after it. Count each landing of the mage's other direct
spells within 50 ms once. Those spells gain on 102 of 1,177 with the cooldown ready (8.7%):

- Frostbolt 62 of 675
- Ice Lance 16 of 226
- Arcane Explosion 14 of 141
- Cone of Cold 6 of 65

| What lands                   | Reports                         | Combat log | Both       |
| ---------------------------- | ------------------------------- | ---------- | ---------- |
| Blizzard tick batches, gains | 2 of 5,258 (16,865 target hits) | 0 of 2,962 | 2 of 8,220 |

If the tick batches rolled like a direct hit they would gain 383 times in the reports' batches (1,250 for each target).
The 2 tick gains have no other own event near them. 13 more share their window with a tick and a mage spell. Counting
all 15 still gives 15 against 383. Windows of 150, 300 and 500 ms give the same 2.

## Count of the 2026-11-11 to 2026-12-01 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every mage with Arcane Concentration whose damage
  and buff events were fetched: 222,522 Blizzard casts of 5,678 mages in 5,108 reports, all fights. The 405 reports
  with a cast from 2026-12-01 01:00 UTC are listed below
- Game build: 1.60.1.70888 to 1.60.1.71139, by report date; the casts from 2026-12-01 01:00 UTC ran after hotfix
  push 114497. Which push changed the roll is not recorded, nor the hotfix each player ran
- Date: 2026-11-11 to 2026-12-01
- Pull request: #1334

The events fetched hold damage and buffs and no casts. So a Blizzard cast is the channel's buff applied to the mage. The
buff is 10187 at rank 6, and 10, 6141, 8427, 10185 and 10186 at ranks 1 to 5. The mage's level is the talent points in
the fight's combatantinfo plus 9, and the Arcane Concentration points are those of talent entry 130539 there. A cast
gains when Clearcasting 12536 is applied or refreshed on the mage in either window:

- At the cast: from 1 ms before it to 2 ms after it.
- Later: 5 to 45 ms after it.

Count a cast that two reports hold once.

The roll gains in the later window on most mages and at the cast on some. Casts before 2026-12-01 01:00 UTC also gain at
the cast from a roll the game no longer makes. Read them in the later window alone. Read them as a share of the same
window's rate on ranks within 11 levels of the mage. Rank 6 casts gain at the cast on 8.9% in the hour from 2026-12-01
00:00 UTC and on 1.6% in the hour from 01:00. So the time is known to the hour.

Casts of rank 6 by level 60 mages from 2026-12-01 01:00 UTC, with a gain in either window:

| Arcane Concentration points |  Casts | Mages | Gains | Rate             |
| --------------------------- | -----: | ----: | ----: | ---------------- |
| 1                           |     74 |     4 |     1 | 1.4%             |
| 2                           |    131 |     4 |    10 | 7.6%             |
| 3                           |    352 |     9 |    19 | 5.4% [3.5, 8.3]  |
| 4                           |    363 |    10 |    20 | 5.5% [3.6, 8.4]  |
| 5                           | 11,580 |   366 | 1,014 | 8.76% [8.3, 9.3] |

At 5 points, 841 of the gains fall in the later window and 173 at the cast. The gains at the cast are the same roll:

- Of the 150 mages with 3 or more gains, 3 have all of them at the cast and none later. Chance gives 0.2 such mages.
- Of the same 150 mages, 81 have all of them later.
- Casts in reports that began after 01:00 UTC gain at the cast as often (1.4% of 10,369).

Level 60 mages with 5 points gain on 10.0% of 693,366 Arcane Explosions at rank 6 over the whole count. So the cast's
8.76% sits under one roll at the talent's chance. Not explained.

The roll is not one for each enemy. Take casts of ranks 5 and 6 by level 60 mages before 2026-12-01 01:00 UTC. By the
enemies the first tick hits, their gains in the later window read as a share of one roll at 2% a point:

- No enemy hit: 0.75 (2,866 casts).
- 1 enemy: 0.78 (2,949).
- 2 or 3 enemies: 0.79 (69,224).
- 4 to 9 enemies: 0.77 (103,138).
- 10 or more enemies: 0.76 (5,641).

The share by the levels the mage is above the rank's spell level, every mage level and rank, the later window:

| Levels above the spell level |   Casts | Share of one roll | Against 0 to 11 levels | (32 − levels) / 20 |
| ---------------------------- | ------: | ----------------- | ---------------------: | -----------------: |
| 0 to 3                       | 191,214 | 0.77 [0.76, 0.79] |                   1.00 |               1.00 |
| 4 to 7                       |  19,019 | 0.74 [0.70, 0.78] |                   0.96 |               1.00 |
| 8 to 11                      |   7,379 | 0.79 [0.73, 0.86] |                   1.03 |               1.00 |
| 12 to 15                     |     393 | 0.88 [0.54, 1.29] |                   1.14 |               0.93 |
| 16 to 19                     |     294 | 0.56 [0.29, 0.91] |                   0.73 |               0.73 |
| 20 to 23                     |      11 | 0.96 [0.00, 4.77] |                   1.25 |               0.53 |
| 24 to 27                     |      71 | 0.57 [0.01, 1.42] |                   0.74 |               0.33 |
| 28 to 31                     |      43 | 1.31 [0.03, 3.24] |                   1.70 |               0.13 |
| 32 to 35                     |      89 | 0.00 [0.00, 0.24] |                   0.00 |               0.00 |
| 36 to 39                     |     181 | 0.00 [0.00, 0.12] |                   0.00 |               0.00 |
| 40 to 43                     |   2,981 | 0.03 [0.01, 0.05] |                   0.04 |               0.00 |

The last column is the line fitted to Revelation's logs (EV-0149), at the middle of each row. The counts settle its two
ends for this roll: the full share to 11 levels above the spell level and none from 32. The 812 casts in the rows
between cannot tell that line from a step. Leave out the 847 casts whose level estimate is under the rank's spell level.
At level 60 with 5 points, from 2026-12-01 01:00 UTC, rank 1 gains on 1 of 302 casts and rank 5 on 30 of 308.

A direct spell keeps the full chance at any rank. For level 60 mages with 5 points, count each spell's landings within
50 ms as one cast. Take a gain from 30 ms before the first landing to 45 ms after it. The gains read:

- Arcane Explosion rank 1: 10.0% of 16,254 casts.
- Frost Nova rank 1: 9.7% of 24,030.
- Frostbolt rank 1: 9.6% of 45,772.
- Fireball rank 1: 9.5% of 11,500.
- Arcane Explosion rank 6, for comparison: 10.0% of 693,366.

The same window 300 ms later reads 0.1%.

Reports with a cast from 2026-12-01 01:00 UTC (405):
1GdJvPfTFKBmDn6Q, 1X3JgHkaKwLNmfD4, 1Yq8ANhmyQPH6TZD, 1f3xkbNjHRzLpdGg, 1gM7D2Ra6hTkXycQ, 1z3RdMh6PkNW9aVT,
2NwH6bQYGTMLJDgk, 2dR7jHQJrTf6Akwq, 2fVxbrQJKyRmA3BN, 2qZFXRPLgvz7ymBV, 2rBJ9Fp8ngY1bj34, 2rKHhWBJzfdycC1j,
2vh4pc8GaVBrDkJA, 3JXv4cawjfP2n7qW, 3gf9bqGJNTFwjdWZ, 42HfMdCPWhpAvTwa, 42gd1WpmqHP38Rkx, 48CbJ2APNnDcpZ6T,
4NBtwcyWTXdQpAgv, 4T83rKFRnAwjWPYV, 4Zd2j3XTmbBcFWpL, 4jQ68G7VpPXrTvKd, 4pjyv7FbQZnHLd9B, 4vLDbFPNqagdzfA8,
69M23haqtTcgnBYH, 69yW7AzapjhYv4Vn, 6M8A9d2WkBb4mZC3, 6NRgQwM39P1ZXLvb, 6RntBwJTbdcXLFGy, 6VPh1gayXBA4RHcG,
6WhNHT2B7KbaFwxm, 6kXLBG1y9bZfc4qa, 6r79ndqpGvywctzJ, 6w4nBmbvkJr79FDP, 748mqWGpAacVtQvf, 7HfG32vN1XQ6PMD8,
7JpLvGqadnAWNFzD, 7aWng9CyXfhbzA6Z, 7c3V1HXPBd2nkpTQ, 7dXwmT4BFkCWqHth, 7g4xrVWz6K1MmdDn, 7hRMHNXKTjbZG4F8,
7vF2J6zTWcp39Gdw, 7vcKWCBRDGYf6x8p, 83Jv74zRTgHVwxKk, 86JFW9LbxPr3ndgH, 87tDMPXpwbWqhHkv, 89DTA7YMaxGtZPBm,
8GCtnLvphFMP3yk2, 8NwBX4RD1hQn6qfa, 8Q3ZnJz9MyN6BKTH, 8RqGZ72jp3hJ4vP1, 8Tn671aFXJrjhdvL, 8WYnVahjH9R7XZkc,
8aFDYWLBz9PpGTrf, 8bXxyzQ4hptCjHnR, 8ptLq2K6aB1CkWTA, 8zrKJYbgxcWyw7Bh, 913cWndFfr6QLJvj, 9AF2vyL7QRDfCdxJ,
9JNYfh7cXDqRBZLQ, 9TKaypLYwzmqchNd, 9Z361fbMmwdLVtAP, 9qmY8rNDcR4HPzWA, 9v8yrRXAkpmVjT6B, 9wAQd2nFgaXJDjcK,
A4t1cCHjhRxTX8pv, A7qV246Wzda3nXTj, AFCdx23paVMtH9Nc, ALRMdFTrHng7QzwV, ARCTMw67gpvFaN1Y, ARKYwzH34yfTBFnP,
ATMNjhp8mWfny3qL, AYB9k4fJcHVpwFnx, Abdzf2cNTFjLW4VC, AgtTWZadRDKvpx7n, AnRZCtwMaThcYxJk, B3rMFfxknNmK74t8,
B7ZdkvgFyPxpYh9W, B8YQ7y2Dt9JxPhcV, BCJm9j7r6Qw8k1fR, BFQqx7zAtMmG2aCk, BWF4xpVL8RAjmY9Z, BWm9AtR3LncyDrxQ,
BY1P4DmRxgKaFwAk, BaWhGp3my9tYfqJR, Bmx3TgtwrfGLph4P, C2xrLpqvX9GHkg4a, C419JPRMxVchLYyb, C7tMmnX1QP2aKJcw,
C9NgkXtZRpmyQL83, CAxcMrdzk8a3PVtN, CFMqJpWRBAh7nvgZ, CJ1XxfD37Qr4bHv6, CXWKTDAnBJr6PacM, Cgqy3wxmzZcrR41L,
CmkgW9JDyGRv1ZMz, CpQmbG7JzMBZFgwx, Ct4ngxzrDAGF6Mv7, CwALfQkvZjV13TY8, Cz6DdPGwKgfqkcNv, D1mcf8xtT4XFhbW2,
D2A6MpCP73aBYrwF, D8kjFa6q9zHxMgft, DGz7bYBaMdLcxvgW, Dqmya89WY7fdLMHT, Dy1pAmCXB647NH8x, F47ZhPHB36XNRca9,
F6yAV7438vhWDGkf, FD8ZKx4z1gBpWQHR, FMwjHvAc9gCkNdnW, FWq3TzZ9nM8VNt7c, FYvfrx2VcBRaGZmy, FbWpKxLAD1hT4XfM,
FgyTQmd1M9CXDRBA, FnDL1CJkfBgQwMRj, FyMLnk8gKP1wBQ6b, G16YF2v9nwk37Ccz, G3CrW9YPDdbg2Tp1, GB1yAcdqgQCmRz7T,
GCqagX74rRZJNjDy, GKA1qxRjTQc4g8ka, GLftTAhd1xjQDN2J, GMLNk6xvgTqpabrC, GPhvcbDxyTfkj1qK, GWCkw7vfbTt6jMdr,
GYAnK24awB18QrJc, GZPyAh7g8pFwf6nT, Gf8HX7LzhjwKTFpM, GhkXQ9ZpDbRHqrdW, GmdZF7wNLkCg4WqV, GmyLZdcQKnDqJVNb,
GwJzXjW1KRy7Dbxn, GzCPxdLMvYJHpKjh, H3mWkYvwLPD2za9F, HCqvXpwDR1Q7fVZy, HVqarzn6jBwXYN3v, HZAbdBYRtj6p4kKL,
HdtyRmNv7j2CPc6w, HpzXmMZCR2DYFbdL, J9Pgd2axwDjARV4y, JG7np3rjkKzTLZqh, JK3jdrMw4ZbDc2qh, JMVD3LbHzmxP1hCf,
JQLDCmhHqrK471jf, JXGkAZ31Yzfw68jL, JY6m9d1gtDWq48ZR, JbFf2aynm471qMRk, Jwn7xvaqdbDCY1Fg, JzRNAwmvfcPtX6ng,
K3tx4M6DqCrJhAjH, K4awhNgRnYWbCxV7, K6pQjdyJzmF2n3hc, KFVgzj4bp1ytBZXx, KG9CyHfRW7gAVwqF, KGBmaTrzbhnWZRFw,
KP6QnWVGbqYchwgC, KRAy1X4JY3WGcZMP, Kg9Z6aGT4jmfn2zx, KnAB7par6wx9QLzR, L4pwf36AdCqMBTPn, LDXmGYd9NgncWywM,
LFptayckd8NgQz9K, LPDm8fvhY46dKpbN, LQzF3wMDGkr6jgTn, LXjK8x4JZYTcNz7F, Lh47DQqAyZNKGckb, M9PnfJDp8NZtVRqw,
MBWQHbgjxD7F62Xt, MCDtWkH3VfTFqgn2, MQDk1RYFmjAbXtrP, MQvdVafKGXrAH6m8, MaJLgfYrk1Kp2VBb, Mb6af4WNyAC7q93R,
Mcqf4HhTj9AWPBYp, MdAcHfwCWBJnYQXN, MdkYmz9TZFnCyRQw, N6fRQyvh1Xc97nzJ, N78xjtBVX3WTvKYn, NAMvDqk7hm9znZg2,
NDFTVwyAmbMK12jk, NXGzHcAbxFvPqp28, Nf3vF486LYxpb2td, NjR2QMgqZ6bdpvCA, NvLYK3cAhWmC81pn, NxgzHdfBXWaPnKQ8,
P9zJQBwZVDfLvXh7, PBbc6mkgHTXKCM28, Ppn4bXhvCWwgKa1f, PvNxMfcVwJ14zByb, Q7cZrBRATGVpxgmL, Q9p3zTxadyXBgr4V,
QJK7MH9dBCjZfnqb, QmX8yngwPpGTdRrB, QnytF9HjmN1A3wvJ, Qt7ycMBYxKL8P3Dw, RFvWymfzM13tpba8, RGjhv2JNatQ4rbP6,
RKjbraHcqwJxnLM9, RNTq1HtfYJdBaDwk, RNTrwLDmp9BXkx3F, RTY9kGFHZr8hnDxc, RfdW7TYD36NrAXMB, Rhc3HFAgnQyvPt4X,
Rp2M36dy7j9mz8hB, T79nBaKzdvr46wAf, TAykxFdXctwrfWV6, TCx4XNwGDpfPq326, THgawv2y7bPV4dZr, TPRKvH2cbyWJfrGn,
TXBn2Py83zJ7WtZD, TktzwhnXxAjp49yq, TrkM6KGxgCbLA4Py, VBaWqNmRbxj39A7Y, VC3kfxZGAFRr8Yt7, VJLb6v8cq72NHPRx,
VPh7paFHyBdMWxmK, VQZh2N6wTPJkYn8v, VYpH7PAMJjcdgtD3, VbaCAHzWFrMgfkBc, VwpTPWyFM7cB3aKD, W76xBG4jzZnN1Jb3,
W94Z27qN8LHrwTKj, WCTc1RHFApGgVnyk, WfcB61Xz2xdVPQmy, WtBZK8RhrwGx3bNP, WtRqvf1NVYHh6F7B, WvwjJqtrGDkM7ZTL,
Wwadm7GkFbj2JrgQ, XG6gwnjvFTpzfWma, XHNCy4Kn3b8hYfrj, XjWzHDvT2wCGrctV, XvhL3W8mbaAKxGRT, XwnGqK7JLyD8dakr,
Xwry7PfZgQzhTk8b, Xwt1aHLn4jzZ2dAx, YLtVhZqNraJpBjTM, YMmhJZAQzWw1RTr4, Ym21hgfRtrWAJLQ3, YrJ7aPnNQDvA8gFG,
Z3J7VrQkm9HFpcjC, Z94mqcxjr6vypAPN, ZA3ftTqMPjhyk91c, ZG3hxCVc9J4vz2Lm, ZWB8yKJwtMcQHdaF, ZjqfNLrt9g1c3pKw,
Zk2GKAdacFLgjw9y, ZpmdkK7nDGYvghQP, Zq7TgyhF4fJmz1Hn, ZqHhRaYrmdLNCX79, Zv792rzqLNa1KAT4, Zw6cMCgqGJT29rnp,
ZzGdpvaYhbPNxwWn, a8wTzvPqp3N1hcRX, a91mMdC6TtPAV8ky, aCn2ZzFBtJvbWT1r, aMmkc9zqNdwBx6Zb, aRYGDM9gPjNT14Qq,
aWJtRgwmFkcVbdKB, ad3pWRJwbfPQ2gFA, agTBmrvRZNVfYXhA, akrKjZV4byvT6CzB, awntKVP8gBCGHZmX, axF4GP8LYtk3DKcf,
azTDg3mGkqytMrnZ, b27tjH1CpaWrRkVg, b4ALpKxWwc8HYkqT, bKpVyvdP9NQ2T8fr, bMzRacQjf8mC74Wk, bPxwBfaK2QJ8yzkD,
bQ8xJa9HqngpRNGj, bc9mN8zCjvtwaMrf, bfdVc83xBzLT7mY2, bpz7CDcdfXM4FvPw, bqvwMf9YH4gRtjKc, cZwCabgf93WMFLrX,
cqa8LFzg2WMJDZCk, cqyxf1NPnC8WQJL9, d2pmbTFtGP6c9AQr, d4Y3ZLgatNPrFjJT, d8vKXxJ4CbGPmq7r, dG6YRJmncQa4z7xX,
dMDb1JH4VRP7kAXC, dYMwLn1PKDaZJzb8, dmAFNcKDZrjz438y, dy2ckNAGj1V8mznB, dzBj61qtCJpMHRWn, f9vjwn3JpxQ6H2YV,
fKPB8j1vzxbpFncZ, fLJmjCV3GYXT9vKD, fQzv1mYXWFgG4bnD, fWcP2MKJFyrm1a9t, fg8TF1y6jMqDwdPN, fjVwTJZvky4K86dn,
fk16mWp3NyLtVrRJ, frJLAwknX8dbC2ap, gBJcw9Q3RKNypfCj, gH3bZk8jLFvtMQmY, gyFRwvtkazMBdWYH, h2KCRNF3TrQqXdtk,
h2TtvVNKHkP3rxaz, hBGc7bDF23MKJvpz, hHjpvZrzVLWkwGyn, hV8JDfkwvznMQjAd, hfxYMGkjmHKpTwA4, hrpjLHN9g3PmFtdQ,
j3tXNmz9hyZvVcBn, jY6PpAwVbqDm2ZMf, jYWACFJaDXRKxb1B, jYnm8hvNVpfxTcXa, jmACGBfJk8N1qcF9, jrDtnpLzbPyfkm6X,
jyc42dzkJDxgNqaB, jzKfk39b7vV4nF28, kB4vWbtCFLxaTqpG, kCvfVJb1rQpNZMjG, kGj2AKfFb6MVvq1D, kNXW4CvwFgH9MZm3,
kVwdz7JBN184WYRM, kWZ6y3KAmza74TPq, kWzqF8m9d1DQP2Ly, kbBVvh2LHZ3xFwmt, kbMNfY9zcgCQ1jZT, kwjGmfPKTCnYxV4D,
mBKyQXxbakLj3C4Y, mKqHBp3Gtnc84hv6, mVap26bP19N3YWHn, my8xV9bfW64pwv1q, mzc6xfK9gBjyYt7H, n7AfCVKDxL1raYZP,
n9rp7BcFmVDY8TgL, nFkrjBtNZLRGq4V2, nL69GbNg2vTpXK4M, nZfmz61LqkF7Bwjb, naphP3vfjZLC6TXM, ntbqrC936FmWB1dx,
p1b6PKnhWFdz3RCX, p6bQYjN2dtCrLzvJ, pFzcaYP8njGVANvD, pH6AnBMtfWT2Vcgx, pd27kYLC6vNTZwa1, pfBDQKJwxyjPRM23,
phWzG8ay4TfdZKRv, pk1Y3B4nCTVN6Lcg, pxCnWvhMbzPk9FY3, q72QTBPYGzaWjfHA, q7QKyr8TVZGmgnk9, qJby6Vt2W3FA7YHa,
qTvAb7hm2t9HKZN3, qab9ZtVfnGh7FkcL, qfbyNGg17aJ6tMnd, qjp4XnhwcPyH8gtR, qmtn6xFjkNYhDawX, rB9tzhmRJvTnjKgf,
rCdMK8VvqPWJDB26, rDbaZY2h7dWx1CMc, rWTC7KHAnytxzMaJ, ry69gxCtLcvq183D, t3ZbBadcpQYT8hyz, t7qLmT2JfgBavMzw,
t9KMqa4Z7z3cAGfm, tAKb6nGVmqdhFvBX, tAkCZ7Rgp6KVcF9z, tCbz9jN2ZMPxL7pk, tHpACXRafZc4Vz7r, tRGbjV7Q1yf6P8Y3,
tYD8zvkcnBVrLayp, tYnJRPpQ2c7j4Lkq, tacVWfA4b6v98xRF, tnQb7xc3hfwrKTLY, tzxghvMnCRpFkBDq, v4fH1wp6Jxbqmcdz,
vB26kyqXx194RAVj, vKCjGhZfxRDPdy4T, vQYgd4MHcDfjaCtR, vX6Rpkaj7ZdPA2NM, vYap4tqZD637c1jH, vawQ68h1b9gP2tzn,
vrRVwTD9JMkC6gx3, vynzF2Z7AGY69rpJ, vzCa1fTnX8Q9D3Hw, wkJQ9HXdyFDpcxmR, x7Cp9HWt6YfGk4XZ, xKCqyNQkD2tTBbGR,
xP4L9TjdmBFJWGc3, xQXWRZvP6AKhm7kr, xYyHzCV1b6vgq7dK, xZK4jWqnMCRAkza2, xcbJzwDFQ618kKVf, xwAJTXKqdR8tLNaY,
xz9qZdm1hfGgWRpy, y61LCbVckfRHD8qY, yRnv4G83KDxCYXWM, yaAqkHtwfvpNWbMK, ygK7bDM8JHravjhz, ynzAXkm14pQDfvPJ,
yqzbcBMAPHwXgvNj, z6T1P9pcLMDk3FZm, z9BXCtQbGyF8vN7m, zKWMjmNgF1J8fGvk, zcRbHGJjXLZdWh3r, zrpaCHDjxVv3K2MJ,
ztNX4hf3gcqWCn6F, zwaZDPp9AJG3nvgM, zytQCH697f2bV8BZ.
