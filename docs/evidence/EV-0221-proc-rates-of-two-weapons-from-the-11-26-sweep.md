# EV-0221: Proc rates of two weapons from the 2026-11-26 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; both rates are measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the two weapons; 18 reports in all for them, of the count's 353
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in
  the US and the EU); 202 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 12 of them for
  these weapons, and 66 after 2026-11-24 01:00 UTC, 9 of them for these weapons. The sim's item database is
  1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-26
- Pull request: #1262
- Later count: The Judge's Gavel, §Count of the 2026-11-05 to 2026-12-19 reports

## Method

The count is EV-0183 §Method, run again by the automated sweep of 2026-11-26 17:57 over every wearer stream on disk. The
sweep covers seven weapons:

- The two here.
- Electrified Dagger, whose home is EV-0183.
- Shimmering Platinum Warhammer, whose home is EV-0177.
- Felstriker, Shadowblade and The Cruel Hand of Timmy, whose home is EV-0136.

Analyzer version 19 differs from version 18 only on melee-table strike procs and on Torturing Poker. The change touches
none of these weapons: no proc row of theirs has DefenseType 2, the melee table. Count paladins in a rate by EV-0155's
and EV-0156's rolls. Do so wherever their rate does not read apart from the other classes'. This follows the owner
ruling of 2026-11-23 and EV-0184. The sweep's counts leave paladins out and keep their lone white swings of one-hand
wearers as a check, which each weapon's section gives. Make a check's "paladins in" read by adding the paladins' lone
units at their rate. Give each paladin lone unit as many rolling hits as the other wearers' lone units have. Make no cut
for the 2026-11-23 hotfix. Its note reads "Fixed an issue where a few spells and abilities were causing more weapon
procs than intended". EV-0186 cut at 2026-11-24 01:00 UTC instead. 66 of this count's reports start after that time.

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-11-26-1757`, whose `results.json` (`analyze.py` version
19, cache `cache_v18`) holds each weapon's count. Take the rate from each result's `all_hits`, matched on item and
`effect_spell`. Round it to the nearest 0.05 at full precision. The result's `ppm`, a lone-unit rate where one has
enough procs, sets no rate. Give a lone-unit rate from fewer than 5 wearers a Poisson interval on its procs.

Also split each section's count at 2026-11-24 01:00 UTC, by report start. Take each side's read as its runs' procs over
their expected procs at 1 PPM. Take its interval from 2,000 bootstrap draws over runs, with a Poisson interval beside it
under 5 wearers. Run the analyzer again on the reports from that time on alone (`analyze_posthotfix.py`, the run
`runs/2026-11-26-posthotfix`). Each of the 103 items with 100 or more procs and 5 or more wearers there has an all-hits
interval overlapping the whole count's. So the hotfix moved no rate, and each weapon takes the whole count's.
Shadowblade's reports from that time on read lower than those before it (their intervals meet at 1.01), and Shimmering
Platinum Warhammer's higher. The owner ruled on 2026-11-26 that both stay observed.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon           |  Item | Rate | Call     | All hits [95%]    | Procs / hits | Wearers | One-hand white | Specials  |
| ---------------- | ----: | ---: | -------- | ----------------- | -----------: | ------: | -------------- | --------- |
| Alcor's Sunrazor | 14555 | 1.95 | measured | 1.95 [1.84, 1.99] | 595 / 14,084 |       6 | 1.92 (52)      | 2.52 (43) |

## Alcor's Sunrazor (item 14555, spell 18833): 1.95, measured

595 procs on 14,084 rolling hits, 6 wearers, 12 runs, in the main hand or the off hand: all hits 1.95 [1.84, 1.99]. The
rate is all hits, which the one-hand white rate agrees with. One-hand white: 1.92 [1.43, 2.52], 52 procs on 1,251 lone
units, 3 wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no rate: 1.90 [1.57, 2.28], 117
procs on 2,842 lone units, 3 wearers (a Poisson interval: under 5 wearers). Specials: 2.52 [1.83, 3.40], 43 procs on 787
lone units, 4 wearers (a Poisson interval: under 5 wearers). Two-roll abilities, priced as one roll: 0.00, 0 procs on 3
lone units (Execute), left out of the rate. No paladin wears it in the count. Direct: window [-10, 100] ms, median 0 ms,
98th percentile 1 ms, 120 isolated hits. Reports from 2026-11-18 to 2026-11-26.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.94 [1.78, 2.09] (Poisson [1.72, 2.19]: under 5 wearers), 264 procs, 4
  wearers.
- The reports from then on read 1.96 [1.81, 2.15] (Poisson [1.75, 2.18]: under 5 wearers), 331 procs, 3 wearers.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       2 |   345 | 8,064 | 1.97 |
| Warrior |       4 |   250 | 6,020 | 1.92 |

Reports and fights: 83B9JpGFmVtkThWL 2; 9wm8cNnWv7p2DCbV 1-3; CxbgQvRAL61MZdc4 4; HYgxLwn9ZfqyVBN7 1; HvKhpmJaD63Ytzgk
1; KL9mjTYDkwMztf8r 2-5; KZAyNqgzHQ8VwtdB 3-8; M1n84TjqH3admxtc 1; PafbczYWBMjgHCG7 77; TgQJ7t3wHrzPqM4C 2;
W2d6nPMQ9tV1BjZx 2-3; pQxYvP8khVb7ZMwB 1-3.

## The Judge's Gavel (item 12528, spell 56): 1.05, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

1,296 procs on 21,878 rolling hits, 26 wearers, 26 runs, in the main hand: all hits 1.041 [0.991, 1.082].

- Rate: all hits, which the one-hand white rate agrees with.
- Classes: 1 warrior beside the shamans counts as a second class (owner ruling, 2026-12-19).
- One-hand white swings: 1.016 [0.913, 1.098], 369 procs on 6,382 lone units, 26 wearers.
- Specials: 0.764 [0.000, 2.196], 9 procs on 207 lone units, 7 wearers, under 50 procs.
- Two-roll abilities, priced as one roll: 2.55, 8 procs on 55 lone units, left out of the rate.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 11 ms, 326 isolated hits.
- Stun: the sim does not simulate it (the generator lists it as a missing effect). The rate is recorded on the item's
  effect.
- Paladins: left out of the rate.
- Left out: 7 of 33 runs in Cat or Bear Form.
- Swapped stretches: dropping them (40 active minutes, 4% of hits, in 3 runs) moved the read from 1.001 to 1.041.
- Game build: 1.60.1.70959 in 1 report, 71037 in 2, 71037 or 71091 in 2 (between the US and the EU dates), 71091 in 1,
  71139 in 10, 71309 in 6, 71346 in 1 and 71427 in 3.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Shaman  |      25 | 1,235 | 20,742 | 1.05 |
| Warrior |       1 |    61 |  1,136 | 0.94 |

26 reports from 2026-11-20 to 2026-12-16, with their fights: 1Fd69nQBqNWJHCXZ 10; 2DyNLc3q8vbmfK6h 1-14, 16;
39fPtHDZQxVpnqTB 54-55, 57-65; 6VbzLDqxjGXKBR9Q 1-21; 7AaFTKmBnZ6wc3yq 1-13; 8GHAfMvNmbRrWQKj 1-25; 8ghPD6kpwR4LCxc1
1-4; 9jPQ2bpghmWZynCJ 44-45; AYBb1dZGp2wDgPjX 1-22; F6nJCt3fkPWvYqjy 1-32; Gph6gaZYMz92RbcJ 15; KPBDTyjRrwc9nN8W 4-8;
LvVk7pQ1cAFaPHD8 3-10; MGCynk2bVrHYPdXx 1-5; TRBpca3wfFJAVyQh 1-2; V9CWdamr24H1QBYP 1, 3-10; VBJ4tcbmzW7Cj9dD 1;
XAftaRTYKVd8QcHW 6, 8-10; Zc6rHGwgT12t7AjC 1-17, 19-24; akfCQbA17HcmNMTn 3-9; bNfrjh3dkPDBc6QC 1-6; jDmbJA49cXdayRqv
1-8; mQY9Ky8hw1MxapZD 1-3; vLa1NzdYWTJbjc7V 1-18, 20-33, 35-42; wCVavrGfjkWAb1Ld 5-12, 14-21; wpQv8xM6739trjBq 3.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer of The Judge's Gavel; 26 reports for it, 6,874 for the whole count
- Game build: 1.60.1.70959 to 1.60.1.71427 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-20 to 2026-12-16
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on The Judge's Gavel.
