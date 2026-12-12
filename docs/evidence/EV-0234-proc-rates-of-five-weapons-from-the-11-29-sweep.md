# EV-0234: Proc rates of five weapons from the 2026-11-29 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Ebon Hilt of Marduk's rate is measured, and Blight's, Bludgeon of the Grinning Dog's, Hand of Edward the Odd's and
  Soul Breaker's observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the five weapons; 58 reports in all for them, of the count's 311
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC in the US and the EU); 217 reports of the count start after hotfix push 114313
  (2026-11-20 23:47 UTC), 54 of them for these weapons, and 120 after 2026-11-24 01:00 UTC, 40 of them for these
  weapons. The sim's item database is 1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-12 to 2026-11-29
- Pull request: #1302
- Later count: Blight and Bludgeon of the Grinning Dog, §Count of the 2026-11-05 to 2026-12-08 reports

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

| Weapon                 |  Item | Rate | Call     | All hits [95%]    | Procs / hits | Wearers | One-hand white | Specials   |
| ---------------------- | ----: | ---: | -------- | ----------------- | -----------: | ------: | -------------- | ---------- |
| Ebon Hilt of Marduk    | 14576 | 1.95 | measured | 1.96 [1.84, 2.02] |  804 / 9,105 |       8 | -              | 2.02 (149) |
| Hand of Edward the Odd |  2243 | 1.15 | observed | 1.17 [1.02, 1.37] |  123 / 3,930 |      19 | -              | -          |
| Soul Breaker           | 13408 | 1.85 | observed | 1.87 [1.66, 2.04] |  380 / 7,617 |       7 | 1.64 (24)      | 1.71 (54)  |

## Blight (item 7959, spell 9796): 0.95, observed

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

298 procs on 4,988 rolling hits, 7 wearers, 7 runs, in the main hand: all hits 0.97 [0.76, 1.10]. The rate is all hits,
which the one-hand white rate agrees with. The specials stay under 50 procs. Observed: the interval is wider than 10% of
the rate. One-hand white: 0.98 [0.65, 1.28], 81 procs on 1,336 lone units, 7 wearers. Specials: 0.92 [0.62, 1.16], 49
procs on 865 lone units, 7 wearers. Two-roll abilities, priced as one roll: 0.84, 4 procs on 77 lone units, left out of
the rate. The paladin check sets no rate. It reads lone white swings 0.93 [0.67, 1.22], 50 procs on 874 lone units, 10
wearers. That is not apart from all hits. Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 133 isolated
hits. Lone units are isolated on the hit's own target. Dropping the swapped stretches (12 active minutes, 7% of hits, in
1 run) moved the read from 0.90 to 0.97. One run logged in two reports counts once. Left out: 6 of 13 runs in Cat or
Bear Form. Reports from 2026-11-19 to 2026-12-01.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       5 |   278 | 4,616 | 0.98 |
| Hunter  |       2 |    20 |   372 | 0.87 |

Reports and fights: 8Zp12yQdxz67MaDL 1-3; Dxr3CjhXMgWFmVPA 1-5; MYzLRNfvxwBgTh1t 1-4; RAz4WCtdvjw2JT6p 1-8;
bxrzpqBVNQFZwjmT 1-3; cmFqbBM3XVGgLQHd 1-6; hZ8LV7Q1aNBCkw6m 1-5.

## Bludgeon of the Grinning Dog (item 10627, spell 1300209): 2.95, observed

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

1,936 procs on 11,671 rolling hits, 6 wearers, 10 runs, in the main hand: all hits 2.93 [2.85, 3.02]. The rate is all
hits, which the one-hand white rate agrees with. The specials stay under 50 procs. Observed: every wearer is a shaman.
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

## Hand of Edward the Odd (item 2243, spell 18803): 1.15, observed

123 procs on 3,930 rolling hits, 19 wearers, 27 runs, in the main hand: all hits 1.17 [1.02, 1.37]. The analyzer finds
no proc after an isolated hit, so it measures no window and no lone unit. No lone-unit rate checks the all-hits rate.
Observed: the interval is wider than 10% of the rate and no lone-unit rate checks it. The 3 druid wearers cast no form
or feral ability. Without them all hits read 1.16. The paladin check sets no rate. It reads lone white swings 0.77
[0.54, 0.99], 35 procs on 1,710 lone units, 36 wearers, apart from all hits. So paladins stay out of the rate. 3 runs
logged in two reports count once. Left out: 6 of 33 runs in Cat or Bear Form. Reports from 2026-11-20 to 2026-11-29.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.21 [0.84, 1.63] (Poisson [0.81, 1.74]: under 5 wearers), 29 procs, 3
  wearers.
- The reports from then on 1.16 [0.97, 1.39], 94 procs, 17 wearers.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Shaman |      14 |   117 | 3,795 | 1.16 |
| Druid  |       3 |     5 |   111 | 1.69 |
| Priest |       2 |     1 |    24 | 1.56 |

Reports and fights: 2rWKqk4JTd3bMPmN 2-5; 2xcrwLDmK93RpajH 1-2; 4A8RTXLg32nDkwhV 1-2; AMJNPry1zcfbhp9Y 3-17;
AW94LzwTvkpbNfRJ 1, 3-11; CKXRHYFjDhMJN836 4-43, 45-58, 60-63, 65-71; GftnZTy6PMKBzYNg 1-16; H1XMrcwL8dqFQ3NB 1-4;
H4k1pd8F2b9GmvKM 1-5; LC9GJ74H6cvDAN2Q 1, 3; NLgGJhYQZyPWvdFz 1-2; PVHbqvaXgcWGF6hf 2; QkwFgDBP8fvz1K6W 2-5;
TWrFLYwN6tCK9fdm 2, 4-6; V46zckLwTBpMAYfC 2; VHTZCA9z6M4rNfgR 4-8; WaJ26QHRdywtZmhX 1-5, 7; XHkWdq9276tcTVap 2-3, 5-7;
bjK4Cr6wmaWA2pYV 2; cPn3g4AVrzFC28Zp 26; dbJr4PQqyh93ADRX 1; ftqKjgaPmbNvM21n 1-3; hWvTxLktRGzfjqHJ 1-3;
mKrkhp8GRAQPwVND 1-3; thDJ8pbqRLrW6QMw 24-26; vhHkwZ1cQJYnfLDt 1-2; xb49gaHAVryMZh2t 2, 4.

## Soul Breaker (item 13408, spell 17506): 1.85, observed

380 procs on 7,617 rolling hits, 7 wearers, 8 runs, in the main hand: all hits 1.87 [1.66, 2.04]. The rate is all hits,
which the specials rate agrees with. Observed: the interval is wider than 10% of the rate. One-hand white: 1.64 [1.05,
2.44], 24 procs on 548 lone units, 2 wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no
rate: 1.70 [1.34, 2.12], 78 procs on 1,724 lone units, 4 wearers (a Poisson interval: under 5 wearers). Specials: 1.71
[1.50, 1.91], 54 procs on 1,182 lone units, 7 wearers. Two-roll abilities, priced as one roll: 2.01, 3 procs on 56 lone
units. By ability, that is Execute 3 on 50, Mocking Blow 0 on 1 and Mongoose Bite 0 on 5. Leave these out of the rate.
No paladin wears it in the count. Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 106 isolated hits.
Lone units are isolated on the hit's own target. Dropping the swapped stretches (30 active minutes, 9% of hits, in 2
runs) moved the read from 1.70 to 1.87. Reports from 2026-11-20 to 2026-11-28.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.74 [0.48, 1.87] (Poisson [1.24, 2.37]: under 5 wearers), 40 procs, 2
  wearers.
- The reports from then on 1.89 [1.65, 2.07], 340 procs, 5 wearers.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       5 |   340 | 6,756 | 1.89 |
| Hunter  |       2 |    40 |   861 | 1.74 |

Reports and fights: 1pXbtk2V8RYB36Ax 1-4; AbRPBd3nDF7CN9v1 1-5; LjwkKfDcGYXnmR1B 1-3; QN7nvZAP6Da8kGBF 1-2, 5;
aKrfc3hJQ4FCR86w 1-2; apg4X7PYHzTKjv83 3; nqrRpBJx3b9Tw42Q 3; tA29NyM6arRXTJzL 1-2.

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the count, 17 of them for
  these weapons
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on these weapons.
