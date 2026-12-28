# EV-0234: Proc rates of five weapons from the 2026-11-29 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Blight's, Ebon Hilt of Marduk's, Hand of Edward the Odd's and Soul Breaker's rates are measured, and Bludgeon of
  the Grinning Dog's observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the five weapons; 58 reports in all for them, of the count's 311
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC in the US and the EU); 217 reports of the count start after hotfix push 114313
  (2026-11-20 23:47 UTC), 54 of them for these weapons, and 120 after 2026-11-24 01:00 UTC, 40 of them for these
  weapons. The sim's item database is 1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-12 to 2026-11-29
- Pull request: #1302
- Later count: Bludgeon of the Grinning Dog, §Count of the 2026-11-05 to 2026-12-08 reports
- Later count: Blight and Hand of Edward the Odd, §Count of the 2026-11-24 to 2026-12-14 reports
- Later count: Soul Breaker, §Count of the 2026-11-05 to 2026-12-19 reports

## Method

The count is EV-0183 §Method, run again by the automated sweep of 2026-11-29 07:30. It covers every wearer stream on
disk for eleven weapons: the five here, and the others, whose homes are elsewhere. Kang the Decapitator, Linken's Sword
of Mastery, Pendulum of Doom and Supercharger Battle Axe have their home in EV-0136. Wraith Scythe's home is EV-0153.
Sword of Zeal's is EV-0175. Analyzer version 19 leaves the side effects of a melee-table strike proc that lands with its
hit out of every lone unit, procced or not. Three of the eleven procs are such strikes:

- Kang the Decapitator's Rend (17153).
- Bludgeon of the Grinning Dog's Bludgeon (1300209).
- Pendulum of Doom's Fatal Wound (10373).

The strike chain (EV-0145) gives each one more roll on the main-hand white swing that casts it. Where a paladin's rate
does not read apart from the other classes', paladins count in a rate by EV-0155's and EV-0156's rolls. That follows the
owner ruling of 2026-11-23 and EV-0184. This count keeps the sweep's rates instead, which leave paladins out (owner
decision, PR #1302). Each weapon's section gives the paladins' lone white swings of one-hand wearers as a check, which
sets no rate. A check's "paladins in" read adds the paladins' lone units at their rate. It does so on as many rolling
hits per lone unit as the other wearers' lone one-hand white swings. Leave out the whole of a druid run that casts a
form or a feral ability.

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-11-29-0730`, whose `results.json` (`analyze.py` version
19, cache `cache_v18`) holds each weapon's count. Take the rate from each result's `all_hits`, matched on item and
`effect_spell`, rounded to the nearest 0.05 at full precision. The result's `ppm`, a lone-unit rate where one has enough
procs, sets no rate. Give a lone-unit rate from fewer than 5 wearers a Poisson interval on its procs.

Split the count in each section also by report start at 2026-11-24 01:00 UTC. That is the 2026-11-23 hotfix ("Fixed an
issue where a few spells and abilities were causing more weapon procs than intended"). Each side's read is its runs'
procs over their expected procs at 1 PPM. Take the read's interval from 2,000 bootstrap draws over runs, with a Poisson
interval beside it under 5 wearers. The script is `ev_sections.py` in the run. It takes report starts from the report
index. On each of the eleven weapons the two sides' intervals overlap, so each weapon takes the whole count's rate.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon              |  Item | Rate | Call     | All hits [95%]    | Procs / hits | Wearers | One-hand white | Specials   |
| ------------------- | ----: | ---: | -------- | ----------------- | -----------: | ------: | -------------- | ---------- |
| Ebon Hilt of Marduk | 14576 | 1.95 | measured | 1.96 [1.84, 2.02] |  804 / 9,105 |       8 | -              | 2.02 (149) |

## Blight (item 7959, spell 9796): 1, measured

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

1,029 procs on 16,904 rolling hits, 20 wearers, 25 runs, in the main hand: all hits 0.987 [0.933, 1.047].

- Rate: all hits, which the one-hand white and specials rates agree with.
- Paladins count. They read 0.987 [0.933, 1.048], 649 procs, 10 wearers. The other classes read 0.988 [0.867, 1.110],
  380 procs, 10 wearers. The two overlap.
- Without paladins the interval is wider than 10% of the rate, so the rate is measured only with them in.
- One-hand white: 1.030 [0.855, 1.210], 167 procs on 2,628 lone units, 20 wearers. Without paladins it reads 1.016
  [0.747, 1.255], 109 procs on 1,740 lone units, 10 wearers.
- Specials: 0.837 [0.637, 1.014], 99 procs on 1,919 lone units, 19 wearers.
- Paladins' lone units: one-hand white 1.059 [0.875, 1.354], 58 procs on 888, and specials 0.689 [0.462, 1.040], 38
  procs on 895.
- Two-roll abilities, priced as one roll: 1.80, 1 proc on 9 lone units, left out of the rate.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 132 isolated hits. At 1,000 ms isolation the window
  stays [-10, 100] ms, on 71 hits.
- Swapped stretches: dropping them (17.8 active minutes, 2.4% of hits, in 3 runs) moved the read from 0.963 to 0.987.
- Left out: 6 runs of druids who cast a form or a feral ability.
- Reports from 2026-11-25 to 2026-12-10, 25 in all: 2 on build 71091, 11 on 71139, 11 on 71309 and 1 on 71346.

| Class   | Wearers | Procs |   Hits |   PPM |
| ------- | ------: | ----: | -----: | ----: |
| Paladin |      10 |   649 | 10,665 | 0.987 |
| Warrior |       7 |   371 |  6,021 | 0.999 |
| Hunter  |       3 |     9 |    218 | 0.669 |

Reports and fights, the 10 with the most procs: Dxr3CjhXMgWFmVPA 1; Fg7QWYbGVqKLtkv2 1-3; QZfjq42nATY1hD3x 1-5;
RAz4WCtdvjw2JT6p 1-6; TQLZYF8q72KpRch3 1-2; Tcydf4mQFbnjWvDX 24, 26-28; XyAJzNWLYK6vZcgG 1-3; md6kD432TZcbRyKG 5-12;
prfg7QjBR8PMH9wa 1-16; wy3PXTvKVHBMg4kJ 1, 3-11.

## Bludgeon of the Grinning Dog (item 10627, spell 1300209): 2.95, observed

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

1,936 procs on 11,671 rolling hits, 6 wearers, 10 runs, in the main hand: all hits 2.93 [2.85, 3.02]. The rate is all
hits, which the one-hand white rate agrees with. Observed: every wearer is a shaman.
One-hand white: 2.85 [2.62, 3.11], 550 procs on 3,406 lone units, 6 wearers. Specials: none. No paladin wears it in the
count. Direct: window [-12, 100] ms, median 0 ms, 98th percentile 1 ms, 462 isolated hits. Left out: 5 of 15 runs in Cat
or Bear Form. Reports from 2026-11-16 to 2026-11-29.

| Class  | Wearers | Procs |   Hits |  PPM |
| ------ | ------: | ----: | -----: | ---: |
| Shaman |       6 | 1,936 | 11,671 | 2.93 |

Reports and fights: 1CjmyXK6z4YBhGrb 1-10; CRGvcP3dBmbtkWV2 1-21; G7fZJ8PNbYmKzkB6 1-3; GpHW3Q8KDxnjwMgF 1-11;
MDPTNtc39qbgJwxL 1-12, 15-25; Qyq2NwYhkXgbTJ1B 1-6; XndKhRQ81aYtBqGW 1-10; amqB4bYJCrdhFkAn 1-15; nF4X8dBhqvjZpPWr 1-2;
p4gCL23XyDQJ6nc1 1, 3-14.

## Ebon Hilt of Marduk (item 14576, spell 18656): 1.95, measured

804 procs on 9,105 rolling hits, 8 wearers, 9 runs, in the main hand: all hits 1.96 [1.84, 2.02]. The rate is all hits,
which the specials rate agrees with. One-hand white: none. Dual-wield white, which sets no rate: 1.98 [1.86, 2.14], 151
procs on 1,695 lone units, 8 wearers. Specials: 2.02 [1.66, 2.29], 149 procs on 1,641 lone units, 8 wearers. Two-roll
abilities, priced as one roll: 0.79, 2 procs on 56 lone units. By ability, that is Execute 1 on 44 and Mongoose Bite 1
on 12. Leave these out of the rate. No paladin wears it in the count. Direct: window [-10, 100] ms, median 0 ms, 98th
percentile 1 ms, 191 isolated hits. Lone units are isolated on the hit's own target. Reports from 2026-11-21 to
2026-11-28.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.84 [1.48, 1.96] (Poisson [1.57, 2.16]: under 5 wearers), 156 procs, 3
  wearers.
- The reports from then on 1.99 [1.90, 2.05], 648 procs, 5 wearers.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       6 |   676 | 7,645 | 1.96 |
| Warrior |       1 |   107 | 1,221 | 1.95 |
| Hunter  |       1 |    21 |   239 | 1.96 |

Reports and fights: 91ZrDXTwWdMPFR7g 1-4; 9HYg2M68RZCfvTjF 1-2; CxpHYfFXgjPchnyb 3; Ghx9KMbWLCmTkDgA 2-3;
L1rD4aNkQdxzcPyT 4; WxqYzDJghXcGm8T3 2; nKHFA8mk4TZCLD2x 6-30, 32-37; rYd6CTBtabD9NXVM 1-2; x1JXr8P6GnwtAf9L 4-8.

## Hand of Edward the Odd (item 2243, spell 18803): 1, measured

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

66,011 procs on 2,451,725 rolling hits, 769 wearers, 1,689 runs, in the main hand: all hits 1.010 [1.002, 1.018].

- Rate: all hits, which the one-hand white and specials rates agree with.
- Wearers: 474 paladins, 208 shamans, 62 druids in caster form, 24 priests and one of unknown class. Paladins hold 98%
  of the procs.
- Paladins count. They read 1.009 [1.002, 1.017], 64,573 procs, 474 wearers. The other classes read 1.023 [0.967,
  1.079], 1,438 procs. The two overlap. The other classes' interval alone lies within 10% of their read.
- One-hand white: 1.017 [0.963, 1.073], 1,233 procs on 45,452 lone units, 701 wearers. Without paladins it reads 1.021
  [0.915, 1.119], 346 procs on 12,706 lone units, 241 wearers.
- Specials: 0.998 [0.948, 1.050], 1,535 procs on 57,702 lone units, 485 wearers, almost all of them Holy Strike.
- Paladins' lone units: one-hand white 1.016 [0.953, 1.082], 887 procs on 32,746, and specials 0.999 [0.950, 1.052],
  1,497 procs on 56,177.
- Direct: window [-20, 100] ms, median 0 ms, 2nd percentile -16 ms, 98th percentile 0 ms, 699 isolated hits.
- The proc, Focus, logs at its white swing. Where a seal hit, a Flametongue hit or a Windfury hit follows that swing, it
  logs 15 to 25 ms after it. Both fall inside the window.
- Swapped stretches: dropping them (536 active minutes, 1.3% of hits, in 39 runs) moved the read from 0.996 to 1.010.
- Left out: 270 runs of druids who cast a form or a feral ability.
- Procs from 2026-11-24 to 2026-12-14, in 1,654 reports. In 1,608 of them a wearer's gear shows the weapon. Of those, 5
  ran on build 71037, 10 on 71091, 211 on 71139, 233 on 71309 and 1,149 on 71346.

Across dates and builds, which set no rate:

- The reports from 2026-11-24 01:00 to 2026-11-25 01:15 UTC read 1.064 [0.971, 1.174], 41 procs, 6 wearers, none of
  them paladins. The reports from then on read 1.010 [1.002, 1.017], 65,970 procs. The two overlap.
- The other classes read 1.171 [1.026, 1.308] from 2026-11-25 to 2026-12-05, 176 procs, 39 wearers. From 2026-12-05 on
  they read 1.003 [0.940, 1.063], 1,218 procs, 273 wearers. The two overlap. These windows hold 1,435 of the other
  classes' 1,438 procs.
- Paladins read 0.97, 1.00, 1.01 and 1.01 on builds 71091, 71139, 71309 and 71346.

| Class   | Wearers |  Procs |      Hits |   PPM |
| ------- | ------: | -----: | --------: | ----: |
| Paladin |     474 | 64,573 | 2,399,004 | 1.009 |
| Shaman  |     208 |  1,349 |    49,844 | 1.015 |
| Druid   |      62 |     71 |     2,294 | 1.161 |
| Priest  |      24 |     18 |       572 | 1.180 |
| Unknown |       1 |      0 |        11 | 0.000 |

Reports and fights, the 10 with the most procs: BNcMvWmJVd7D21n6 3, 7, 11-14, 16-17, 19-20, 22, 27-28, 31;
HwNvKcr14QnDkg9L 1, 4-10, 12, 15-21, 23-28; LcQntWP3aYg6Jy1C 1-3, 5-8, 10-11, 13-16, 18-20; PmB14KNG9rdVQJFw 1, 3-31;
Xp61YycFwbKHAZq3 1-7, 9-13, 15-20, 22; bDMtdBQ72JpmaRkV 1-4, 7, 9-10, 12-17; dNgqxPW4Qcp3D8KG 1-3, 5-11, 13-19;
hB3Dg9XFpTrvyMZ1 1-6, 9, 11-19, 21-25; jH6Mf9FRC3pB4PaY 1-2, 4-8, 10-21; rZ9QTVMzkmPKBARv 3, 6-16, 18-20, 22-35, 37-42.

## Soul Breaker (item 13408, spell 17506): 1.95, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

1,457 procs on 28,292 rolling hits, 34 wearers, 34 runs, in the main hand: all hits 1.931 [1.812, 2.068]. The read sits
just above 1.925, the edge between 1.9 and 1.95.

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 1.786 [1.589, 1.996], 308 procs on 6,467 lone units, 14 wearers.
- Specials: 1.619 [1.401, 1.826], 172 procs on 3,983 lone units, 30 wearers.
- Dual-wield white swings, which set no rate: 1.787 [1.409, 2.059], 184 procs on 3,861 lone units, 17 wearers.
- Two-roll abilities, priced as one roll: 1.41, 6 procs on 160 lone units, left out of the rate.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 519 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (66 active minutes, 6% of hits, in 5 runs) moved the read from 1.806 to 1.931.
- Game build: 1.60.1.70959 in 1 report, 71037 in 4, 71139 in 7, 71309 in 4, 71346 in 8, 71427 in 9 and 71542 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      24 | 1,321 | 25,565 | 1.94 |
| Hunter  |       9 |    75 |  1,601 | 1.76 |
| Rogue   |       1 |    61 |  1,126 | 2.03 |

34 reports from 2026-11-20 to 2026-12-18. The 10 with the most procs, with their fights: KF1f4Aghwk6GH823 29-34;
LjwkKfDcGYXnmR1B 1-3; mkZA6Fya7YQH9jtM 80-82; tvZC8JrypHWVnFcN 8-12, 14-25; zKwThnX9cQMr4LZv 3-7; 1pXbtk2V8RYB36Ax 1-4;
rB7AMCkW49hGypDY 1-2; 7dmwryA962JFNHqR 3-4; ZpGQnfY6wP9XhMV3 30-60; yqbx6nkLM4WGmJaX 1-2.

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the count, 10 of them for
  this weapon
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on this weapon.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, dungeons and the raids of zones 3001 to 3003), every report from
  2026-11-24 01:00 UTC on that shows a wearer of Blight or Hand of Edward the Odd, 25 for Blight and 1,654 for Hand of
  Edward the Odd; each weapon's section gives the reports with the most procs
- Game build: 1.60.1.71037 to 1.60.1.71346 by report date (71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25
  02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC, 71346 from
  2026-12-09 00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-24 to 2026-12-14
- Pull request: #1573

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on these weapons.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer of Soul Breaker; 34 reports for it, 6,874 for the whole count
- Game build: 1.60.1.70959 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-20 to 2026-12-18
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on Soul Breaker.
