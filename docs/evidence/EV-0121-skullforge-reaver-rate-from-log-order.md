# EV-0121: Skullforge Reaver's rate from the order of the log lines

- Claim: Skullforge Reaver 13361 casts Skullforge Brand (17484) 2 times a minute on the hits of the hand that holds it,
  white swings and main-hand melee casts alike, before the brand's own hit roll; the rate is measured.
- Sources: public reports on forever.warcraftlogs.com, zone 3000, with the fights each wearer had it on. Rogue:
  123jYCvkVGrHfXWt fights 1 to 30, 1z4vRDqGdM2cVPXk 1 to 8, 2wMznDRvmkpbtHxA 1 to 7, 9zxHaWbYT3gqDQvF 17 to 18,
  CfHvwytKJ6P4q7ag 1 to 24, ZfbY6RgWjx9hmpGz 1 to 14, vZqVmLYQa6jwP3A9 5 to 21, vwYF4Z2C38cfKTDB 1 to 9. Warrior:
  NXMZV9xjvWpB7GtP 28 to 122. Hunter: NXMZV9xjvWpB7GtP 107 to 122.
- Game build: 1.60.1.70938; the hotfix state and relogs were not recorded. No hotfix on this build changed 17484, the
  item's on-hit entry or its 2.5 s speed.
- Date: 2026-11-14 to 2026-11-15
- Pull request: #1040
- Later count: the rate, §Count of the 2026-11-05 to 2026-12-20 reports

A wearer is a player whose combatant info lists the item. Count a run that two players logged once. A proc is a brand
that landed or one that failed. A landed brand logs an applydebuff or refreshdebuff line. A failed one logs a damage
line of 17484 that is not a tick, resisted, immune or missed: 95 of them. Either line follows the damage line of the hit
that rolled it, in the same millisecond. Of 2,121 attributed procs, 1,961 share the hit's millisecond and 132 come
within 10 ms after it. So attribute each proc to the last landed hit logged before it within 50 ms. If none, attribute
it to the first hit after it within 30 ms. 32 procs matched no hit. Count a melee cast that lands with no damage line,
such as Cheap Shot, at its debuff line.

Every wearer held the sword in the main hand with a weapon in the off hand. For each run, split the white swings by hand
on their damage, into two groups on the logarithm of the damage before armor. The combat log gives that damage before
the critical strike bonus. A rate is the chance times 60 over the sword's 2.5 s speed. A proc on a target that
already carries the brand logs refreshdebuff, so that proc refreshes the brand. The brand's drain and heal ticks crit
(about 11% of each).

| Hit                   | Procs / hits | Chance | PPM [95%]         | Wearer bootstrap [95%] |
| --------------------- | ------------ | ------ | ----------------- | ---------------------- |
| Main-hand white swing | 955 / 11,599 | 8.23%  | 1.98 [1.86, 2.10] | [1.74, 2.06]           |
| Main-hand melee cast  | 906 / 11,490 | 7.89%  | 1.89 [1.78, 2.01] | [1.82, 2.05]           |
| Windfury Totem hit    | 248 / 3,731  | 6.65%  | 1.60 [1.41, 1.80] |                        |
| Off-hand white swing  | 12 / 12,870  | 0.09%  |                   |                        |
| Ranged-type hit       | 0 / 579      | 0%     |                   |                        |

The melee casts are Sinister Strike, Eviscerate, Whirlwind, Bloodthirst, Cleave and Cheap Shot's debuff. White swings
and melee casts roll at one rate. Windfury Totem hits roll it too, at a lower rate (1.60, interval 1.41 to 1.80). 248
procs do not settle whether the Windfury hit rolls at a rate of its own. Off-hand swings give 12 procs in 12,870 and
ranged-type hits none in 579, against 8.23% for main-hand swings. So neither rolls it. §Rate gives the rate. The counts
come from 6 wearers (4 rogues, 1 warrior and 1 hunter) over 9 runs.

## Rate

- Count: §Count of the 2026-11-05 to 2026-12-20 reports
- Proc: weapon proc 17484
- Rate: 2 PPM, measured

6,569 procs on 78,907 rolling hits, 75 wearers, 78 runs, in the main hand or the off hand: all hits 1.998 [1.944,
2.053].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 1.961 [1.645, 2.299], 313 procs on 3,830 lone units, 13 wearers.
- Specials: 1.864 [1.737, 2.014], 854 procs on 10,994 lone units, 57 wearers. Sinister Strike gives 344 of the procs.
- Dual-wield white swings, which set no rate: 1.723 [1.645, 1.809], 1,039 procs on 14,475 lone units, 61 wearers.
- Two-roll abilities, priced as one roll: 1.846, 45 procs on 585 lone units (Execute 30 on 393 and Mongoose Bite 15 on
  192), left out of the rate.
- Hands: the runs with the sword in the main hand read 1.99 (5,416 procs, 61 runs, 59 wearers), those with it in the
  off hand 2.04 (1,153 procs, 17 runs, 16 wearers). In the off hand its own swings roll it.
- Classes: warriors read 2.015 [1.947, 2.075], rogues 2.007 [1.921, 2.092] and hunters 1.677 [1.536, 2.526].
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,586 isolated hits.
- Swapped stretches: dropping them (68 active minutes, 3% of hits, in 8 runs) moved the read from 1.937 to 1.998.
- Paladins: left out of the rate.
- Duplicate runs: 10 runs logged in two reports count once.
- Game build: 1.60.1.70938 in 1 report, 71139 in 12, 71309 in 5, 71346 in 26, 71427 in 27 and 71542 in 17.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      40 | 3,484 | 41,497 | 2.01 |
| Rogue   |      29 | 2,863 | 34,233 | 2.01 |
| Hunter  |       6 |   222 |  3,177 | 1.68 |

88 reports from 2026-11-13 to 2026-12-18. The 10 with the most procs, with their fights: 6FdV8p2zDbNGAwXB 6-37,
39-79; NxP4vtgDhZwcG7fJ 32-57; nxN1wR2Zqf6LXYKm 1-42; NdpRBnk3TGc1y9xf 72-86; FkWvCpaDtXMzJNH7 1-6, 8-17, 19-56;
tw7MBaKkzg4mWCAZ 4-17, 19-26, 28-29, 31-36; 2zcp8tfNZKxdPARv 1-50, 52-55; 7NhV3k6LpGjJ24fz 7, 9-23, 25-32;
nAXYDatCyM2m3WZ8 1-17; 3kyrqbt4wgNzPYDB 1, 3-11, 13-28, 30-36, 38-44.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of the sword; 88 reports for it
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; §Rate gives its reports' builds. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-11-13 to 2026-12-18
- Pull request: not yet opened

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on the sword.
