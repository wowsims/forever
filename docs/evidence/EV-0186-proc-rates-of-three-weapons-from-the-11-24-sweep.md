# EV-0186: Proc rates of three weapons from the 2026-11-24 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Winter's Bite's rate is measured, and Ragehammer's and Whipfang's Skinsearer's observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the three weapons; 25 reports in all for them, of the count's 36
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 20 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 13 of them for these weapons, and
  none start after 2026-11-24 01:00 UTC. The sim's database is 1.60.1.71037, push 114366; the hotfix each player ran is
  not recorded
- Date: 2026-11-06 to 2026-11-23
- Pull request: #1198
- Later count: Whipfang's Skinsearer and Winter's Bite, §Count of the 2026-11-05 to 2026-12-08 reports

## Method

The count is EV-0183 §Method, run again by the automated sweep of 2026-11-24 14:50 over every wearer stream on disk. The
sweep covers four weapons: the three here and Hedgecutter, whose home is EV-0183. Analyzer version 19 differs from
version 18 only on melee-table strike procs and on Torturing Poker, and touches none of these weapons. Count paladins in
a rate by EV-0155's and EV-0156's rolls. Do so wherever their rate does not read apart from the other classes'. This
follows the owner ruling of 2026-11-23 and EV-0184. The sweep's counts leave paladins out and keep their lone white
swings of one-hand wearers as a check. Ragehammer's paladin check reads 1.93 [1.42, 2.57] against 2.02 on all hits, not
apart. Paladins in at that rate, on as many hits per lone unit as the shamans', read 2.00, so the rate is 2.0 either
way. Hedgecutter's paladin wearers all carry an off-hand item, so the count holds no paladin check for it. The sweep
cuts at 2026-11-24 01:00 UTC for the 2026-11-23 hotfix. Its note reads "Fixed an issue where a few spells and abilities
were causing more weapon procs than intended". One Hedgecutter report, dCzLqgx2cBH31Jwb, runs on to 07:44 UTC.

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-11-24-1450`, whose `results.json` (`analyze.py` version
19, cache `cache_v18`) holds each weapon's count. Take the rate as each result's `all_hits`, matched on item and
`effect_spell`. Round it to the nearest 0.05 at full precision. The result's `ppm`, a lone-unit rate where one has
enough procs, sets no rate. Give a lone-unit rate from fewer than 5 wearers a Poisson interval on its procs.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon     |  Item | Rate | Call     | All hits [95%]    | Procs / hits | Wearers | One-hand white | Specials |
| ---------- | ----: | ---: | -------- | ----------------- | -----------: | ------: | -------------- | -------- |
| Ragehammer | 10626 |    2 | observed | 2.02 [1.87, 2.16] |  536 / 4,311 |       5 | 2.01 (161)     | 3.56 (9) |

## Ragehammer (item 10626, spell 12686): 2, observed

536 procs on 4,311 rolling hits, 5 wearers, 5 runs, in the main hand: all hits 2.02 [1.87, 2.16]. The rate is all hits,
which the one-hand white rate agrees with. Observed: every wearer is a shaman. One-hand white: 2.01 [1.70, 2.28], 161
procs on 1,301 lone units, 5 wearers. Specials: 3.56 [2.12, 5.72], 9 procs on 41 lone units, 5 wearers, every one a
Stormstrike. The paladin check sets no rate. Lone white swings read 1.93 [1.42, 2.57], 47 procs on 394 lone units, 3
wearers (a Poisson interval: under 5 wearers). Direct: window [-20, 100] ms, median 0 ms, 98th percentile 0 ms, 147
isolated hits. Left out: 2 of 7 runs in Cat or Bear Form. Reports from 2026-11-16 to 2026-11-23.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Shaman |       5 |   536 | 4,311 | 2.02 |

Reports and fights: AtdvyFrPCWzMTKp2 1-3; P6RGB3A9FxNVQrkw 1-8; QN8pLwHmn19zCPkA 1-5, 7-8; mayrdRq4hwZBjCQN 1-6;
pr3mcRDhzXQHwkx1 1-7.

## Whipfang's Skinsearer (item 284386, spell 1316039): 0.85, observed

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

198 procs on 8,180 rolling hits, 16 wearers, 16 runs, in the main hand or the off hand: all hits 0.83 [0.66, 0.93]. The
rate is all hits, which the one-hand white rate agrees with. The specials stay under 50 procs. Observed: the interval is
wider than 10% of the rate. One-hand white: 0.94 [0.71, 1.21], 59 procs on 2,160 lone units, 3 wearers (a Poisson
interval: under 5 wearers). Dual-wield white, which sets no rate: 0.76 [0.55, 1.02], 44 procs on 1,986 lone units, 11
wearers. Specials: 0.80 [0.43, 0.97], 25 procs on 1,067 lone units, 8 wearers. No paladin wears it in the count. Direct:
window [6, 100] ms, median 33 ms, 98th percentile 46 ms, 100 isolated hits. Dropping the swapped stretches (24 active
minutes, 9% of hits, in 2 runs) moved the read from 0.78 to 0.83. Reports from 2026-11-06 to 2026-11-30.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       4 |   109 | 4,365 | 0.86 |
| Rogue   |       7 |    85 | 3,560 | 0.82 |
| Hunter  |       5 |     4 |   255 | 0.54 |

Reports and fights: 2mNyRawv7fGMDYVx 1-3; 72gPMatGLpwd93jW 1-12; BxwQZPMADJf3bYF9 1-3; Cr4Y2BKd9tmRQVZD 3, 5-6, 8;
HjPpLZkTBmdMVWD6 1-2; M4THD3Qq9dBpbKvg 1-2; MY3f8DRHk1XWtmwx 1, 3; QNH9RXxhVTpD7wFf 1, 3-17; WhwcvTCZFPDxanyr 22-65;
ZVkWt4Fh9McBGy3x 1-7; hAGwPapbQFyVjKWk 1, 3-6; hRVgWcLv7fAt4MFP 1-14; hcPvrAHMG69VJxBQ 1-2; rcG1wFyYfDhQJRn7 1-7;
yPwYXVdkJb6Km14z 1-6; yqjrvnhW8YNVdg4A 1-19, 21.

## Winter's Bite (item 10623, spell 13439): 3, measured

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

978 procs on 9,355 rolling hits, 10 wearers, 16 runs, in the main hand: all hits 2.99 [2.74, 3.18]. The rate is all
hits, which the one-hand white and specials rates agree with. One-hand white: 3.13 [2.45, 3.94], 73 procs on 666 lone
units, 4 wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no rate: 2.52 [2.16, 2.70], 163
procs on 1,846 lone units, 6 wearers. Specials: 2.66 [2.43, 3.03], 85 procs on 913 lone units, 10 wearers. Two-roll
abilities, priced as one roll: 1.38, 3 procs on 62 lone units, left out of the rate. The paladin check sets no rate. It
reads lone white swings 2.81 [2.05, 4.66], 25 procs on 254 lone units, 5 wearers. That is not apart from all hits.
Travel time: the proc lands a median 103 ms after its hit, 98th percentile 250 ms, window [-20, 260] ms (193 isolated
hits). Lone units are isolated on the hit's own target. Dropping the swapped stretches (40 active minutes, 11% of hits,
in 3 runs) moved the read from 2.67 to 2.99. Reports from 2026-11-19 to 2026-12-01.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       7 |   634 | 5,930 | 3.05 |
| Hunter  |       2 |   244 | 2,266 | 3.08 |
| Rogue   |       1 |   100 | 1,158 | 2.47 |

Reports and fights: 3b6cFDHGVxPQmY1M 1-5; 6rBtPT2AZaFv3J4H 1-9; 6zHgax7vFKqLrdmZ 1-2, 4, 6-8; 7q6NKLWFTtjVv4Xw 1;
CZ1RadYTjgxW4wnJ 2; G7atjZ3v6KVcgQAJ 32-36; Km8h41BaHvqWZPQF 1-3; M7fnK21qrx3FBhGZ 1-2; PnGVKYJvkrxAtf8X 7-9, 11-13;
V7hx4A186zjtDg23 1-16; WJh8kcgXT2CnfNPz 1-10, 12; XRaybqFnGfpk6HVv 1-14; bH46WKfh9Q1kG3B2 1; pHwxR3Bm7PWbhL2d 1-2;
tBk9vLmJgqwX84ar 1-7; vL6N1dRqFymVnGHz 1.

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the count, 32 of them for
  these weapons
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on these weapons.
