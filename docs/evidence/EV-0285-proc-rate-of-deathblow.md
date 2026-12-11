# EV-0285: Proc rate of Deathblow

- Claim: Deathblow (10628) procs Fatal Wound (1300185) at 1.95 PPM, priced on the weapon base speed (2.8 s) of each hit
  that rolls it, with paladins counted by EV-0155's and EV-0156's rolls; the rate is measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 17 reports with Deathblow in a player's gear, listed
  below
- Game build: 1.60.1.70938 to 1.60.1.71309 by report start (table below). The hotfix each player ran is not recorded
- Date: report starts from 2026-11-17 13:20 UTC to 2026-12-08 12:53 UTC
- Pull request: #1511

## Method

The game files give the item a chance-on-hit effect with no proc row, so the rate comes from logs alone. Take every
zone 3000 report that lists Deathblow in a player's gear, and each wearer's events from it. Run
`forever-sweep-auto/analyze.py` version 21 with two changes: count paladins, and count a Fatal Wound that kills its
target. Deathblow is a two-hander, so no hand split enters the count.

- Count a proc as a damage event of Fatal Wound on a target. Join events of one proc within 50 ms.
- Count a Fatal Wound that kills its target as a proc of the hit that cast it. Version 21 takes it for a killing blow
  and leaves it out with that hit, which reads the rate low.
- Count each landed melee hit that rolls weapon procs once, priced at 2.8 s.
- Count the Fatal Wound that a white swing casts as one more roll (the chain, EV-0145), unless it kills the target.
- Leave out Execute and Judgement of Command.
- Leave out the killing blows of every other hit.
- Leave out every proc and hit from 20 ms before to 50 ms after a hit left out by these two rules.
- Leave out stretches of over 300 s of activity with no proc where 5 or more were due (a swapped-out weapon).
- Read the lone rates over hits that stand alone on their target. No other event of the wearer lands there within
  100 ms before or after.
- Do not count a side effect as such an event. It is a spell off the melee and ranged tables that the wearer did not
  cast, up to 50 ms after another event.
- Credit a lone hit with a proc from 11 ms before to 100 ms after it. Such a hit rolls once.
- Draw each interval as a 2,000-draw bootstrap over wearers. Under 5 wearers, give a Poisson interval on the procs.

Leave out 13 more reports that hold the proc. No gear snapshot in them shows the weapon.

## Rates

| Rate                        | Wearers | Procs |   Hits |  PPM | 95%                  |
| --------------------------- | ------: | ----: | -----: | ---: | -------------------- |
| All hits                    |      15 | 1,051 | 11,645 | 1.93 | [1.85, 2.02]         |
| Lone white swings           |      15 |   265 |  3,093 | 1.84 | [1.65, 2.04]         |
| Lone specials, all warriors |       3 |    55 |    544 | 2.17 | Poisson [1.63, 2.82] |

All hits by class:

| Class   | Wearers | Runs | Procs |  Hits |  PPM | 95%                  |
| ------- | ------: | ---: | ----: | ----: | ---: | -------------------- |
| Paladin |      11 |   13 |   863 | 9,426 | 1.96 | [1.89, 2.04]         |
| Warrior |       3 |    3 |   188 | 2,207 | 1.83 | Poisson [1.57, 2.11] |
| Hunter  |       1 |    1 |     0 |    12 | 0.00 | Poisson [0.00, 6.59] |

All hits by game build:

| Game build   | Wearers | Runs | Procs |  Hits |  PPM | 95%                  |
| ------------ | ------: | ---: | ----: | ----: | ---: | -------------------- |
| 1.60.1.70938 |       1 |    1 |    33 |   316 | 2.24 | Poisson [1.54, 3.14] |
| 1.60.1.70959 |       1 |    1 |    33 |   336 | 2.10 | Poisson [1.45, 2.96] |
| 1.60.1.71037 |       1 |    1 |    66 |   794 | 1.78 | Poisson [1.38, 2.27] |
| 1.60.1.71139 |       9 |   11 |   699 | 7,663 | 1.95 | [1.89, 2.04]         |
| 1.60.1.71309 |       3 |    3 |   220 | 2,536 | 1.86 | Poisson [1.62, 2.12] |

## Findings

- Rate: the lone white swings agree with all hits, so the all-hits rate stands. It rounds to 1.95.
- Rate: it is measured. The lone white swings check it, the wearers are of more than one class, and the interval lies
  within 10% of the rate.
- Paladins: they bring 82% of the procs and do not read apart from the warriors. Lone white swings read 1.96
  [1.80, 2.20] on paladins and 1.50 (Poisson [1.13, 1.95]) on warriors.
- Paladins: every run is after the Judgement hotfix of 2026-11-13.
- Specials: they read above all hits, and the two intervals overlap.
- Holy Strike: it rolls once. Lone Holy Strikes proc 86 times in 994 units, 0.95 of the paladins' lone white chance.
- Lethal procs: 40 Fatal Wounds kill their target. Each lands beside a hit of the wearer on that target that did not
  kill it.
- Swap drop: it removed 45 active minutes (1,778 hits) from one warrior's Maraudon run. They are minutes 0 to 9, 14 to
  50 and 59 to 109.
- Swap drop: the warrior held other weapons there. The white swings come 2.8 s apart in the kept stretches only, and the
  gear snapshot at minute 71 shows two one-handers.
- Swap drop: without it, all hits read 1.68. Without that warrior they read 1.93.
- Hotfix periods: the 3 reports before 2026-11-24 01:00 UTC read 1.96 (Poisson [1.64, 2.32]). The 14 after hotfix push
  114399 (2026-11-25 01:15 UTC) read 1.93 [1.83, 2.02]. No report starts between the two.

## Damage

The spell deals 159 Physical damage with a variance of 0.33 (133 to 186), and 75% more to a target below 25% health. The
runs hold 1,217 Fatal Wounds, those the rate leaves out included. The 924 that landed with no crit, block or absorb fall
into two groups before armor:

| Group | Procs | Damage before armor | Mean |
| ----- | ----: | ------------------- | ---: |
| Low   |   711 | 134 to 225          |  178 |
| High  |   213 | 238 to 392          |  318 |

- Low-health bonus: the groups' means are 1.79 times apart, against the game files' 1.75. The wearers' damage bonuses
  carry both groups past the top of the spell's range.
- Low-health bonus: the wearer kills the target within 5 s of 84 of the 213 high procs (39%) and of 47 of the 711 low
  ones (7%).
- Health threshold: the logs hold no target health, so the 25% is the game files' alone.

## Reports and fights

6q1mWrtM7zXFckvp 1-3; 934QXJdDCf6VpgKw 9; y7qaY9Hrc4QxgCFW 1-14, 16-17; qJM3g8h9ac2KmbdL 1; h9f6AZtxCaKRG4k7 1-2, 4-6;
NJ2xDHnCAR8BXLMt 1-13; 1p2tRLAP9jNQXvFC 1-15; 8PCkfZcJvBpNyTGg 1-3; NfjZMFxWtd2ywL9q 1-2, 4-5; kD2zJgV4wAT39vGZ 1-8,
10-17; wDHVvR1GCTcNxzqQ 5-8, 10; gaQtkmq3d7bWj1NJ 1-5; wg3Fr7QWC8TakNq1 1-12; 6Ljxf8Hamp3JCqdN 1-17; 1gxcpvNFPBQ6TwdC
1-2; GLy6PfHqJDVjY1zn 1-11; BFHmpP1M89b6D7Ak 1-4.
