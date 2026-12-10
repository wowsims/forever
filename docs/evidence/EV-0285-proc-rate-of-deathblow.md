# EV-0285: Proc rate of Deathblow

- Claim: Deathblow (10628) procs Fatal Wound (1300185) at 1.9 PPM, priced on the weapon base speed (2.8 s) of each hit
  that rolls it, with paladins counted by EV-0155's and EV-0156's rolls. The rate is measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 17 reports with Deathblow in a player's gear, listed
  below
- Game build: 1.60.1.70938 to 1.60.1.71309 by report start (table below). The hotfix each player ran is not recorded
- Date: report starts from 2026-11-17 13:20 UTC to 2026-12-08 12:53 UTC
- Pull request: #PRNUM

## Method

The game files give the item a chance-on-hit effect with no proc row, so the rate comes from logs alone. Take every
zone 3000 report that lists Deathblow in a player's gear, and each wearer's events from it. Run
`forever-sweep-auto/analyze.py` version 21 with paladins counted. Deathblow is a two-hander, so no hand split enters the
count.

- Count a proc as a damage event of Fatal Wound on a target. Join events of one proc within 50 ms.
- Count each landed melee hit that rolls weapon procs once, priced at 2.8 s.
- Count the Fatal Wound that a white swing casts as one more roll (the chain, EV-0145).
- Leave out Execute and Judgement of Command, and the procs beside them.
- Leave out killing blows.
- Leave out stretches of over 300 s of activity with no proc where 5 or more were due (a swapped-out weapon).
- Read the lone rates over hits with no other event of the wearer on the same target within the proc's window, [-11, 100]
  ms. Such a hit rolls once.
- Draw each interval as a 2,000-draw bootstrap over wearers. Under 5 wearers, give a Poisson interval on the procs.

Leave out 13 more reports that hold the proc. No gear snapshot in them shows the weapon.

## Rates

| Rate                        | Wearers | Procs |   Hits |  PPM | 95%          |
| --------------------------- | ------: | ----: | -----: | ---: | ------------ |
| All hits                    |      15 | 1,019 | 11,611 | 1.88 | [1.81, 1.96] |
| Lone white swings           |      15 |   265 |  3,093 | 1.84 | [1.65, 2.04] |
| Lone specials, all warriors |       3 |    55 |    544 | 2.17 | [1.95, 2.31] |

The specials' interval is the bootstrap over their 3 wearers.

| Class   | Wearers | Runs | Procs |  Hits |  PPM | 95%                  |
| ------- | ------: | ---: | ----: | ----: | ---: | -------------------- |
| Paladin |      11 |   13 |   835 | 9,397 | 1.90 | [1.84, 1.99]         |
| Warrior |       3 |    3 |   184 | 2,202 | 1.79 | Poisson [1.54, 2.07] |
| Hunter  |       1 |    1 |     0 |    12 | 0.00 | Poisson [0.00, 6.59] |

| Game build   | Wearers | Runs | Procs |  Hits |  PPM | 95%                  |
| ------------ | ------: | ---: | ----: | ----: | ---: | -------------------- |
| 1.60.1.70938 |       1 |    1 |    33 |   316 | 2.24 | Poisson [1.54, 3.14] |
| 1.60.1.70959 |       1 |    1 |    33 |   336 | 2.10 | Poisson [1.45, 2.96] |
| 1.60.1.71037 |       1 |    1 |    65 |   793 | 1.76 | Poisson [1.36, 2.24] |
| 1.60.1.71139 |       9 |   11 |   673 | 7,636 | 1.89 | [1.82, 1.97]         |
| 1.60.1.71309 |       3 |    3 |   215 | 2,530 | 1.82 | Poisson [1.59, 2.08] |

## Findings

- Rate: the lone white swings agree with all hits, so the all-hits rate stands. It rounds to 1.9.
- Rate: it is measured. The lone white swings check it, the wearers are of more than one class, and the interval lies
  within 10% of the rate.
- Paladins: they bring 82% of the procs and do not read apart from the warriors.
- Specials: they read above all hits, and the two intervals overlap.
- Holy Strike: it rolls once. Lone Holy Strikes proc 86 times in 994 units, 0.95 of the paladins' lone white chance.
- Swap drop: it removed 45 active minutes (1,778 hits) from one warrior run, which has no proc between minute 15 and
  minute 50 of a Maraudon run and none after minute 60. Without the drop, all hits read 1.63. Without that warrior they
  read 1.87.
- Hotfix periods: the 3 reports before 2026-11-24 01:00 UTC read 1.94 (Poisson [1.62, 2.31]). The 14 after hotfix push
  114399 (2026-11-25 01:15 UTC) read 1.87 [1.79, 1.96]. No report starts between the two.

## Damage

The spell row deals 159 Physical damage with a variance of 0.33 (133 to 186), and 75% more to a target below 25%
health. The 924 procs that neither crit nor were blocked or absorbed fall into two groups before armor:

| Group | Procs | Damage before armor | Mean |
| ----- | ----: | ------------------- | ---: |
| Low   |   712 | 134 to 238          |  178 |
| High  |   212 | 246 to 392          |  319 |

- Low-health bonus: the groups' means are 1.79 times apart, against the row's 1.75. The wearers' damage bonuses raise
  both groups above the row's range.
- Low-health bonus: the wearer kills the target within 5 s of 83 of the 212 high procs (39%) and of 48 of the 712 low
  ones (7%).
- Health threshold: the logs hold no target health, so the 25% is the game files' alone.

## Reports and fights

6q1mWrtM7zXFckvp 1-3; 934QXJdDCf6VpgKw 9; y7qaY9Hrc4QxgCFW 1-14, 16-17; qJM3g8h9ac2KmbdL 1; h9f6AZtxCaKRG4k7 1-2, 4-6;
NJ2xDHnCAR8BXLMt 1-13; 1p2tRLAP9jNQXvFC 1-15; 8PCkfZcJvBpNyTGg 1-3; NfjZMFxWtd2ywL9q 1-2, 4-5; kD2zJgV4wAT39vGZ 1-8,
10-17; wDHVvR1GCTcNxzqQ 5-8, 10; gaQtkmq3d7bWj1NJ 1-5; wg3Fr7QWC8TakNq1 1-12; 6Ljxf8Hamp3JCqdN 1-17; 1gxcpvNFPBQ6TwdC
1-2; GLy6PfHqJDVjY1zn 1-11; BFHmpP1M89b6D7Ak 1-4.
