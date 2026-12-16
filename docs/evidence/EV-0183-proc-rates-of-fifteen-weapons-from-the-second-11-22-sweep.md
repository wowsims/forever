# EV-0183: Proc rates of fifteen weapons from the second 2026-11-22 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Glacial Blade's, Hedgecutter's and Mug O' Hurt's rates are measured, and the others observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the 15 weapons; 193 reports in all for them, of the count's 3,714
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 748 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 55 of them for these weapons.
  The sim's database is 1.60.1.71037, push 114332; the hotfix each player ran is not recorded
- Date: 2026-11-06 to 2026-11-22
- Pull request: #1180
- Later count: Electrified Dagger, §Count of the 2026-11-13 to 2026-11-26 reports
- Later count: Glacial Blade, §Count of the 2026-11-13 to 2026-12-02 reports
- Later count: Hedgecutter, §Count of the 2026-11-24 to 2026-12-14 reports

## Method

Run EV-0153's Method again over every wearer stream on disk for the 94 items it rates. These are the items here and
those of EV-0120, EV-0121, EV-0125, EV-0131, EV-0133, EV-0136, EV-0146, EV-0150, EV-0153, EV-0157, EV-0177 and EV-0178.
Leave out the same classes and forms. Use the same intervals, lone-unit checks, swap drop, credit windows and calls of
measured or observed.

- Mutilate: each strike rolls its own hand once (EV-0155). Count each Mutilate from hotfix push 114313 (2026-11-20 23:47
  UTC) as those rolls. Leave out the Mutilates before it with their procs, as with the two-roll abilities.
- Shank: it rolls the off-hand weapon once (EV-0155). Count each Shank from 2026-11-20 as an off-hand roll.
- Lone-unit rate: if it has fewer than 5 wearers, give it a Poisson interval on its procs.

Rolls and procs follow EV-0155 with these rules.

- A debuff-only landing (Sunder Armor, Rend's landing, Cheap Shot, a sting) rolls a weapon proc once. It rolls an equip
  proc only where its own lone landings proc at half the white chance or more.
- Sap and Death Mark landings roll nothing.
- Shield Slam and Shield Bash roll equip procs, never weapon procs.
- Count a proc that lands on two targets as two procs.
- Leave out hits within the window of a killing blow or a two-roll ability, with the procs in that window. The window
  is 800 ms for a missile proc.
- A missile strike that lands late rolls its weapon again. The sim adds that chain itself, so leave its chain procs out
  of all hits.
- Do not let a missile proc's own side effects break a lone unit.
- Label the white swings of a dual wielder with two weapons of one speed by damage size, not timing.
- Give melee- and ranged-delivered units each their own travel window. Each lone-unit rate names the window it read on.
  A rate on a window past 400 ms checks nothing.
- Start a missile's window at -20 ms. A delayed window holds only if the longer isolation steps leave it where it is.
- Isolate the lone units of a single-target proc that lands on its hit's target on that target alone.
- Take the rate of an item that rolls on weapon hits and spells from the weapon hits. Take its spell side from casters.
  Price each spell hit on its cast time, 1.5 s at least.

Scripts and inputs are in `forever-sweep-auto`. The run `runs/2026-11-22-2335-v18` holds every item's count in its
`results.json` (`analyze.py` version 18, cache `cache_v18`), rerun on the wearer streams of the 2026-11-22 23:35 sweep.
Take the rate from each result's `all_hits`, matched on item and `effect_spell`. Round it to the nearest 0.05 at full
precision. The result's `ppm` is a lone-unit rate where one has enough procs. It sets no rate.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon                    |   Item | Rate | Call     | All hits [95%]    |   Procs / hits | Wearers | One-hand white | Specials  |
| ------------------------- | -----: | ---: | -------- | ----------------- | -------------: | ------: | -------------- | --------- |
| Bloodpike                 |  13057 |  0.9 | observed | 0.90 [0.77, 0.96] |    170 / 3,533 |      13 | 0.85 (57)      | 0.70 (30) |
| Darkmist Dirk             | 285102 | 3.65 | observed | 3.66 [3.18, 3.79] |    418 / 4,280 |       5 | -              | 3.59 (42) |
| Flesh Piercer             |   3336 | 0.95 | observed | 0.95 [0.85, 1.04] |   519 / 16,313 |      20 | -              | 0.88 (65) |
| Frightskull Shaft         |  14531 |    3 | observed | 3.02 [2.93, 3.16] |  1,036 / 6,046 |       6 | 2.78 (254)     | -         |
| Gargoyle Shredder Talons  |  13399 | 2.05 | observed | 2.06 [1.82, 2.19] |    282 / 4,556 |       5 | -              | -         |
| Mug O' Hurt               |   4090 | 2.15 | measured | 2.13 [2.01, 2.23] |    590 / 9,774 |       9 | 1.90 (80)      | 1.72 (21) |
| Naraxis' Fang             |   4449 |  2.1 | observed | 2.11 [2.02, 2.31] |    357 / 6,337 |       8 | 2.68 (2)       | 3.07 (19) |
| Needletooth's Needletooth | 282703 |    4 | observed | 3.98 [3.86, 4.18] | 1,353 / 12,012 |      10 | -              | 2.76 (21) |
| Runic Darkblade           |   3822 |    2 | observed | 2.00 [1.68, 2.10] |    444 / 4,044 |      18 | 2.05 (133)     | 1.96 (68) |
| Searing Needle            |  12531 |  2.8 | observed | 2.80 [2.68, 2.94] |    594 / 7,059 |      13 | -              | 3.17 (6)  |
| The Unstoppable Force     |  19323 | 1.05 | observed | 1.06 [1.02, 1.12] | 1,470 / 23,174 |      18 | 1.14 (391)     | 0.00 (0)  |
| Venom Web Fang            |    899 |  1.1 | observed | 1.09 [0.96, 1.22] |    255 / 9,385 |      18 | 1.38 (2)       | 0.70 (11) |

## Bloodpike (item 13057, spell 18202): 0.9, observed

170 procs on 3,533 rolling hits, 13 wearers, 16 runs, in the main hand: all hits 0.90 [0.77, 0.96].

- Rate: all hits, which the one-hand white rate agrees with.
- Observed: the interval is wider than 10% of the rate.
- One-hand white: 0.85 [0.50, 1.00], 57 procs on 1,256 lone units, 13 wearers.
- Specials: 0.70 [0.49, 1.20], 30 procs on 803 lone units, 12 wearers.
- Two-roll abilities are priced as one roll: 1.93, 7 procs on 68 lone units (Execute 2 on 27 and Mongoose Bite 5 on 41).
  They are left out of the rate.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 0 ms, 97 isolated hits.
- Swapped stretches: dropping them (7.7 active minutes, 4% of hits, in 1 run) moved the read from 0.86 to 0.90.
- Left out: 34 of 50 runs in Cat or Bear Form.
- Reports from 2026-11-13 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Hunter  |      12 |   130 | 2,720 | 0.90 |
| Warrior |       1 |    40 |   813 | 0.92 |

Reports and fights: 3HFWCJzxwqVAgMmB 1-3; 4fdqGcQjnvYg839V 1-3; B3pPdXHwrJkbKzhx 1-2; BCfabHPZ2YkqK7c8 1-2;
FRnrthqDC29Gajgy 1-3; GHw4ZrQRTk9BczXF 6-12; L2CWacgHtKQ9NFRM 1-9; NxmwqXVA7JkpP8Qn 1-4; Tby1rLwFvkgRtxpn 15-27, 29-35;
aDhRj9cFYQLn6Kzk 1; bNadwz7k2rM1htLP 1; d1gNRY9bxLtmqQyJ 1-2; dT4RAM6tkfaGJmBP 1-5; h9Nv8qJwW3QbRYpD 1-2;
w1Mrf9TACycaXhvY 1-7; wdRgBVHMYcvX94fr 1-17.

## Darkmist Dirk (item 285102, spell 1317583): 3.65, observed

418 procs on 4,280 rolling hits, 5 wearers, 5 runs, in the main hand or the off hand: all hits 3.66 [3.18, 3.79].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. The interval is wider than 10% of the rate.
- One-hand white: none.
- Dual-wield white, which sets no rate: 3.51 [2.96, 4.13], 143 procs on 1,529 lone units, 4 wearers (a Poisson
  interval: under 5 wearers).
- Specials: 3.59 [2.59, 4.85], 42 procs on 439 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 115 isolated hits.
- Reports from 2026-11-13 to 2026-11-20.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |       3 |   397 | 4,054 | 3.67 |
| Hunter |       2 |    21 |   226 | 3.48 |

Reports and fights: NvrDh4t3a1zcyfBd 1-10; R8LnATFfcY4KZmv1 1-7; hf1pF42aPHMv9kLX 15-20, 22, 24-36; r1tJ39Xp7M8byN64
7-8, 10-11; wL9nrZqGN71QTcKk 1-3.

## Electrified Dagger (item 19100, spell 23592): 1.35, observed

- Count: §Count of the 2026-11-13 to 2026-11-26 reports

979 procs on 24,050 rolling hits, 15 wearers, 23 runs, in the main hand or the off hand: all hits 1.36 [1.27, 1.46].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. Every wearer is a rogue.
- One-hand white: none.
- Dual-wield white, which sets no rate: 1.33 [1.23, 1.48], 240 procs on 6,013 lone units, 15 wearers.
- Specials: 1.10 [0.62, 1.82], 15 procs on 454 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- No paladin wears it in the count.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 148 isolated hits.
- Swapped stretches: dropping them (13 active minutes, 1% of hits, in 2 runs) moved the read from 1.34 to 1.36.
- Reports from 2026-11-17 to 2026-11-26.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.30 [1.17, 1.44], 447 procs, 10 wearers.
- The reports from then on read 1.40 [1.29, 1.52], 532 procs, 7 wearers.

| Class | Wearers | Procs |   Hits |  PPM |
| ----- | ------: | ----: | -----: | ---: |
| Rogue |      15 |   979 | 24,050 | 1.36 |

Reports and fights: 26RK9CBMPd3hHLm1 1, 3; 4P6DwTZCpKhA2fRx 1-6; 6FGBpCzVjqbXL8aY 1-6; 6nDXNY3H2gc4JdCL 1-3;
83zLZQ4mYRPVrWaw 1-2; B6JLrnWKF9htyjv2 1; DH46zMyNxbfvRB3d 1; HG9xpPjdkr3VM8zt 1-2; Hg3j9FQxmNGP2DZM 3; JWwXvLm1C9TgGykB
2; NjA7nRMvt2y3BqdQ 3-4; Pz3XcdNk8xCRjaTA 11-14, 16-20, 22-25, 27-30, 32-38, 40-49, 51-78, 80-84, 86-89, 91-97;
QHqPwymAX4rLv6at 1-2; WqfyDhVHxT93Q7Pt 25-30; ZrYG8vXWTC6F4yQh 2-4; gCH7z2k6DnpjF4df 1-3; gLZ3CQrKAJvVXFY8 1;
gRWbpVBwcJxPjKZ1 4; mDtg7CTxPqhKzGvQ 1; mr8DVQNXZ7CTJK6y 2-4; mvpgNjDRWKkXJ2tM 2; tPbh63Rc4J8xdv1Q 1-9; x8DrRH6NKhac7QZv
1-3.

## Flesh Piercer (item 3336, spell 18078): 0.95, observed

519 procs on 16,313 rolling hits, 20 wearers, 26 runs, in the main hand or the off hand: all hits 0.95 [0.85, 1.04].

- Rate: all hits, which the specials rate agrees with.
- Observed: the interval is wider than 10% of the rate.
- One-hand white: none.
- Dual-wield white, which sets no rate: 0.87 [0.77, 0.99], 161 procs on 5,581 lone units, 19 wearers.
- Specials: 0.88 [0.53, 1.14], 65 procs on 2,217 lone units, 11 wearers. Sinister Strike gives 61 procs on 1,850 of
  them.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 147 isolated hits.
- Swapped stretches: dropping them (59 active minutes, 9% of hits, in 4 runs) moved the read from 0.87 to 0.95.
- Reports from 2026-11-07 to 2026-11-22.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      18 |   498 | 15,760 | 0.95 |
| Warrior |       1 |    20 |    535 | 1.12 |
| Hunter  |       1 |     1 |     17 | 1.73 |

Reports and fights: 12xHrDfyTcWRk9M4 1-2, 4-5; 1KtWbHDQdyZAwrfa 1-19; 1grJhFB7DP6Nd2Wj 1-8; 2PtRnKzqJDMvG6rX 1-2;
7kxNnWGw2FzfLJtR 5-8; 7qGfC4xYgJz91Qmw 1-6; 93ygXAq67nFGMxBh 1-3; AbBcj4dL7yXVzCft 1-3; B8APxj1fHGLRpz7k 1, 3;
Ccarqm7TZDg4kxJW 1-4; D2p7zZ86V4KBGgrM 1-10; DpGahT9jyNQW42BK 1-12; GcjZ39HkxPXBAq7v 1-2; QNT4bZ6HB71mdaAF 1-8;
RC9LfKAhdmV8J2nH 1-21; XGtYA7qMNQk39ZD1 1-7, 9-11; Z68xDjRV2H3JtWfq 1; b6QHjXT2GF7A1YPr 1-8; bKfP317hkVcdG6LH 1-3;
bRDCX4NtdJKaxWhH 1-2; cG82vnXYjAVaTN1z 1-4; d1ZzbXAgTBjLMNfY 1-16; dV1C9qMBN7bZkcna 1-2; n7fPc4YgR3jBKGqd 1-5;
vPwpdrLM7tn3f4Wh 1; x4hVmK9AH817JPbW 1-15.

## Frightskull Shaft (item 14531, spell 18633): 3, observed

1,036 procs on 6,046 rolling hits, 6 wearers, 6 runs, in the main hand: all hits 3.02 [2.93, 3.16].

- Rate: all hits, which the one-hand white rate agrees with.
- Observed: every wearer is a shaman.
- One-hand white: 2.78 [2.53, 3.08], 254 procs on 1,615 lone units, 6 wearers.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 0 ms, 217 isolated hits.
- Swapped stretches: dropping them (13 active minutes, 5% of hits, in 1 run) moved the read from 2.86 to 3.02.
- The paladin check, which sets no rate: lone white swings 2.97, 33 procs on 196 lone units, 2 wearers.
- Left out: 1 of 7 runs in Cat or Bear Form.
- Reports from 2026-11-16 to 2026-11-22.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Shaman |       6 | 1,036 | 6,046 | 3.02 |

Reports and fights: BCq3RcM6kYdFtGJj 1; BX8n2xTycaKr4CGL 3-15; MRJHKBWt2TCp17PG 1-2, 4-7; Nxznkwgt78HVyvPC 1-10;
WcCH7rnkQdaLZJ6j 1-3; XfrWGm96NY1BTMng 1-2.

## Gargoyle Shredder Talons (item 13399, spell 1320824): 2.05, observed

282 procs on 4,556 rolling hits, 5 wearers, 5 runs, in the off hand: all hits 2.06 [1.82, 2.19]. Neither the one-hand
white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. The interval is wider than 10% of the rate.
- One-hand white: none.
- Dual-wield white, which sets no rate: 1.92 [1.60, 2.29], 124 procs on 2,153 lone units, 4 wearers (a Poisson
  interval: under 5 wearers).
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 0 ms, 83 isolated hits.
- Swapped stretches: dropping them (37 active minutes, 18% of hits, in 2 runs) moved the read from 1.69 to 2.06.
- Reports from 2026-11-16 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       3 |   144 | 2,391 | 2.01 |
| Warrior |       2 |   138 | 2,165 | 2.13 |

Reports and fights: Kjk8dnN3y7BDhYAg 20; Qr9PmCnptRWMjN7k 27-31; d1vn7jt4RH2ZmLAB 1-2, 4-9; fMLcHzyZvt7QTCmg 1-9;
ra2vD4ZnN79zkGbj 1.

## Glacial Blade (item 19099, spell 18398): 1.35, measured

- Count: §Count of the 2026-11-13 to 2026-12-02 reports

4,892 procs on 119,953 rolling hits, 93 wearers, 114 runs, in the main hand or the off hand: all hits 1.35 [1.31, 1.39].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white: 1.18 [0.93, 1.46], 81 procs on 2,277 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 1.31 [1.24, 1.38], 1,165 procs on 29,390 lone units, 84 wearers.
- Specials: 1.29 [1.06, 1.58], 164 procs on 4,191 lone units, 33 wearers.
- Two-roll abilities, priced as one roll: 0.00, 0 procs on 31 lone units (Execute), left out of the rate.
- No paladin wears it in the count.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 920 isolated hits. Lone units are isolated on the
  hit's own target.
- Swapped stretches: dropping them (103 active minutes, 3% of hits, in 9 runs, one of them dropped whole) moved the read
  from 1.32 to 1.36. With the chance rise of the drop taken back out, the read is 1.35.
- 6 runs logged in two reports count once.
- Reports from 2026-11-20 to 2026-12-02.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.28 [1.21, 1.36], 607 procs, 12 wearers.
- The reports from then on read 1.36 [1.32, 1.40], 4,285 procs, 82 wearers.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |      83 | 4,451 | 108,880 | 1.35 |
| Warrior |       9 |   440 |  11,069 | 1.32 |
| Hunter  |       1 |     0 |       4 | 0.00 |

Reports and fights: 1HtGWYxpBvLXydaw 1-2; 2NVBZ6fwyQFJYthC 1-3; 2mNDdPRQjHZvwt6K 5-6; 2wyBNkmTADHcJFf6 3;
31nFRtzc4A9Tybwh 1; 439wqZz6dnTAgDyJ 1-4; 49v2KV6RbYA8rkX7 2, 4; 6BzTgadv2VMDRKH7 1-2; 6Dbd2zT8AHZNhJwr 3-4;
6ydDMG7FZhWjXxPr 1; 8PYgTyFdqmxf6Npv 1-2; 9MCgdywjfYt2pVJn 1-4; 9zL6N3jrKfZaqJD1 1-4; A1H6bwZWLPjMpNYm 1-2;
AcP9Y3qbw2G7fxgn 1-3; B8Md6DvZNXkbrxC1 1-2; BktCDhG4XAmf3Pc7 1-5, 8-12; C7DFYMH8nwpRqPth 1; CWQ8BRa2t6pDydwY 20-22;
DWZHa2PNkYqbLGpQ 1; F4zwRVaZpr6mKgQc 7; FnMWb9KQC13ZDwLv 2-8; GD26JWT9QRqhCyFg 3-36; GJLchrYxzgRQ93MF 1-5;
GRQ9cDT2xmpPaHzK 2-5; HGbYNn6XFMmaZPgx 1-3; HKh7ZG9vrY8FcRfa 4-5; HVqarzn6jBwXYN3v 1; HbCqgVf3Dkpm1ry2 5;
HfAcRBLNbtGK38rq 1-2; JAcHMBm7Xt1vag3j 2-4; JCkKnYB2PQh61Db8 1-2; KAjPhVFZrYaDfq2W 1, 3-6; Ktd8vn3HhLT4cAmM 1;
LzT73X4Mqgn9FPN2 1-2; MFg6jz4KQkbmaYJX 1; PVX7qTpJNLFyArd2 2-4; Q7JZbBmVHFj3zMLk 2, 4; Qr9RPBnZ2dVWY7pw 1-3;
QyW7KdMHbxADLwnv 1-2; R2FpPWLDb13f98VB 3; RBP41J3k2vKy8CaM 2; RC4bGXn28WZ1H3Kr 4; RPdNzZTGQcJMH9f7 5-6; RdMYJLbFvzK8km9h
5-6; RkZ1wFxgmQLJ8fvy 3-7; TdGFLx8npvJ6fZKM 4; TkXnmhpJR1jPV9cG 1-6; V7DWX8FN1J2kvRQK 2-3; VQM7q9dCzDmhWA3j 1-2;
VQZh2N6wTPJkYn8v 1-3; Vk876p1hMNjA4gCK 1-17; VzKp4DjZ6cqRNQkX 2; W16FpcK83xBkrgNq 3; W4PdRBZpkfNDV23X 2-3;
WFAyXmN4TtfxbaLR 2; WJHMX1mVatPKwf6T 154 fights from 1 to 174; X7Jv2KRA3DcTmfF4 2-3; XHAarkKdWGC3Zn1R 2-6;
XQjazqWFL182ZykP 1-12; XY9QH8jG72tgP1TJ 1-2; Xjrt9FRMWqJyKdpa 2-3; YD9Gh6VKA1WgtNMx 2; YrDvyxK1HjqCwFV4 6;
YtvMJ8fQLAqwXWra 1-3; ZDvdaAgXzhypRKtn 1; ZvNxQYCmXg7npKf6 1-3; bNp6yMgPWw1mV2aX 1-2; bmNLMA1QdaPDkCp4 1-9;
bmxj4gKAywLMpBhr 2821 fights from 1 to 3219; c4F6GCHrLbvPVQg8 2, 4; cLHNq8zD4db91JpF 3; ctHj1NARQ6BWMJ8X 1-2;
dh86yzDVk2wJTHXM 1; dqnamBZYFTMx3XPy 1-3; fWZ8gmKwYv2jBMnr 2-8; gFRVPzcQxkh1Npqd 3; h4a6NWFz2xCgyRQ7 1; hJ8Yq14BgCf7XbvN
3; hLRqVrzvF8ptTwA2 2; hY9Qc1wBaj2ANtmF 1-3; hb7PLBVW1GJaQdmX 1; jTK9rntWqzRGBkPY 2-3; jfgX7Rx9pbqKrWBz 1-4;
jyFc8YnZ6hdVkQCp 1; jyp9FPAWMBtN62Dv 1-2; k2TZKYWwvpx6BGhc 2-3; k3g24nmcWFZNvHx1 1; m4fkcgFvj9zaAWBp 1-3;
mHvPfB1k9Y3QWKdq 39, 41-104; mRYLVDZz8q1MPa2g 1; mhayJtWNcDjBTGrY 2; mqAC9Mxb2jKaXLW3 2, 4-5; n4q6fxmaLKB8wcXJ 1-2;
nDqyGgFr2BQWLXad 4-7; ncQpF6X9KbN7JhGM 2-3; nvDPTXybqd7LZKhg 2-3; pDhHwcLdBXWNxr8k 1; pqTJFQv98mLjzNVg 1-3;
pzqmvw9ArhNPF4gT 1-3; qab9ZtVfnGh7FkcL 4-36; qp46TzYx1NdJZPKt 4; rPGWNVBTzfc1x3h6 1; rTR6CfPzNqvk4wG8 1-5;
vQGbV31mYyzN4Xhq 1-2, 4-5; vwdFz2YXJHbxCQqn 1; wkrzY3mDh7RGfMc2 54; wyxgXLcZz4qNTJBr 1-10; x4vVKBRGNzWahw6Q 1;
yDwBXH4grxq316kv 1-7; ytAkVpZLQWFDf72z 2-4; z1dafpqhmA8LgTB7 1; zFadBfPncVwqt2YJ 1; zFgthGWvPMJ6aDLc 1-5.

## Hedgecutter (item 18498, spell 1302344): 2.05, measured

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

10,106 procs on 155,964.3 rolling hits, 92 wearers, 133 runs, in the main hand or the off hand: all hits 2.046 [2.007,
2.090].

- Rate: all hits, which the one-hand white and specials rates agree with.
- The rate rests on the point estimate. The interval's low end, 2.007, sits under 2.025, the edge between 2.0 and 2.05.
  The read before the swap drop is 2.025.
- Paladins count. They read 1.998 [1.952, 2.062], 3,982 procs, 21 wearers. The other classes read 2.079 [2.027,
  2.128], 6,124 procs, 71 wearers. The two overlap.
- Hands: 85 runs in the main hand and 48 in the off hand. The white swings of 67 dual-wield runs are split between the
  hands, 63 runs by damage and 4 by the weapons' speeds.
- One-hand white: 2.068 [1.920, 2.193], 1,159 procs on 17,700 lone units, 50 wearers. Without paladins it reads 2.076
  [1.928, 2.204], 1,083 procs on 16,475 lone units, 29 wearers.
- Dual-wield white, which sets no rate: 1.995 [1.880, 2.091], 1,339 procs on 21,192 lone units, 45 wearers.
- Specials: 2.094 [1.971, 2.216], 702 procs on 10,589 lone units, 57 wearers.
- Paladins' lone units: one-hand white 1.959 [1.633, 2.373], 76 procs on 1,225, and specials 2.007 [1.657, 2.380], 145
  procs on 2,282.
- Two-roll abilities, priced as one roll: 0.89, 4 procs on 142 lone units, left out of the rate.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,324 isolated hits.
- Swapped stretches: dropping them (35.9 active minutes, 1% of hits, in 3 runs) moved the read from 2.025 to 2.046.
- Players who proc it with no gear showing the weapon add 6 wearers. With them the read is 2.044 [2.004, 2.090],
  10,208 procs on 157,683 rolling hits.
- Reports from 2026-11-25 to 2026-12-14, 133 in all: 4 on build 71091, 42 on 71139, 25 on 71309 and 62 on 71346.

| Class   | Wearers | Procs |     Hits |   PPM |
| ------- | ------: | ----: | -------: | ----: |
| Warrior |      56 | 5,318 | 80,693.4 | 2.081 |
| Paladin |      21 | 3,982 |   62,929 | 1.998 |
| Rogue   |       9 |   684 | 10,538.9 | 2.050 |
| Hunter  |       6 |   122 |    1,803 | 2.137 |

Reports and fights, the 10 with the most procs: 2pC7rFNZxzqjJQhn 4-10; 9r4YhwAQZ2XnxMaT 1, 3-16; Ghf3TV6HBAmXqbDd
17-18, 20-22; GranT8cX72h931ZB 1-2; LH3zgJhNfcmW647T 3-6; Lv8Zjt6MJDYPAVzh 27-28, 39-46, 48-54, 56-71, 73-82, 84;
WRkGA1dtJf7ZwbB9 1-3, 5-14, 16-21, 23-26, 28, 30-35, 37-39, 43-52, 54-58; ftv9zFkVRJwNdnb8 1-15, 17-52;
mqCBhRNDF4YXjPzW 1-12; zM3kmrqyGpxZ4h9f 1, 3-4.

## Mug O' Hurt (item 4090, spell 13496): 2.15, measured

590 procs on 9,774 rolling hits, 9 wearers, 10 runs, in the main hand or the off hand: all hits 2.13 [2.01, 2.23].

- Rate: all hits, which the one-hand white rate agrees with.
- One-hand white: 1.90 [1.51, 2.36], 80 procs on 1,486 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 2.04 [1.85, 2.19], 136 procs on 2,350 lone units, 7 wearers.
- Specials: 1.72 [1.06, 2.62], 21 procs on 432 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 147 isolated hits.
- Swapped stretches: dropping them (16 active minutes, 3% of hits, in 2 runs) moved the read from 2.06 to 2.13.
- Reports from 2026-11-15 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       3 |   299 | 4,851 | 2.18 |
| Rogue   |       6 |   291 | 4,923 | 2.09 |

Reports and fights: Bmw1jxaLbfzRF2WP 1-3; JwCKxjf984AZ2QdM 1-19; Lz2fJ1CtaPgAk49W 1; Vxvw2gM8Cz4TAZFK 14-35, 37-38,
40-41; ZRtnF29rMkgVydmJ 1; g7LxM62qdYmVJhDA 1-16; krA2h3ZCfBXMmT4F 1-8, 10; n8qwgXyvNbFhJxrK 1-5; rp72ZYxmG68tMJ3Q 1;
wRWZtcVCk3QJKDa6 1, 3.

## Naraxis' Fang (item 4449, spell 16400): 2.1, observed

357 procs on 6,337 rolling hits, 8 wearers, 10 runs, in the main hand or the off hand: all hits 2.11 [2.02, 2.31].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate.
- One-hand white: 2.68 [0.32, 9.68], 2 procs on 28 lone units, 1 wearer (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 2.12 [1.89, 2.32], 165 procs on 2,920 lone units, 7 wearers.
- Specials: 3.07 [1.85, 4.80], 19 procs on 232 lone units, 3 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 0 ms, 124 isolated hits.
- Reports from 2026-11-13 to 2026-11-22.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |       6 |   352 | 6,265 | 2.11 |
| Hunter |       2 |     5 |    71 | 2.63 |

Reports and fights: 2m7hJVxgNdM8DTyb 1-3; 7A3kJP2ncwj89hVx 1; 9DpJ4jLhmMrqNK38 1-3; KbhdJBtAm3McFpZr 1-8;
NDHgq2hvyaTMfBm7 1-15; NFZkg9qWJhxTDPBM 1-12; abmBWK2ZRrVvtXch 1-6; akfrAm74NYHVqKgP 1; bPqj8zkJN3YatpwD 1-2;
ydb2wTpBFPgfWrCm 1-3.

## Needletooth's Needletooth (item 282703, spell 1314305): 4, observed

1,353 procs on 12,012 rolling hits, 10 wearers, 15 runs, in the main hand or the off hand: all hits 3.98 [3.86, 4.18].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. Every wearer is a rogue.
- One-hand white: none.
- Dual-wield white, which sets no rate: 3.38 [2.95, 3.71], 252 procs on 2,633 lone units, 10 wearers.
- Specials: 2.76 [1.46, 3.73], 21 procs on 269 lone units, 6 wearers.
- Travel time: the proc lands a median 141 ms after its hit, 98th percentile 263 ms, window [-20, 273] ms (244 isolated
  hits).
- Swapped stretches: dropping them (20 active minutes, 6% of hits, in 1 run) moved the read from 3.73 to 3.98.
- All hits leave out 47 chain procs, a late Puncture's second roll, which the sim adds itself. With them all hits read
  4.11 [3.93, 4.47], and the main-hand runs 4.47.
- The 59 procs within 800 ms after a killing blow or a two-roll ability are left out with the hits beside them.
  Mutilate before push 114313 is among those abilities.
- Reports from 2026-11-13 to 2026-11-22.

| Class | Wearers | Procs |   Hits |  PPM |
| ----- | ------: | ----: | -----: | ---: |
| Rogue |      10 | 1,353 | 12,012 | 3.98 |

Reports and fights: 6q3DL8zbTahFMYwR 1; 6wTrKxAH49QhkMyg 1-10; 9dr8fLZc7PkH6KNw 1; Atbk8RdhcYHZK2Lx 1-2, 4-7;
BAKxn2GMyVhdXFN9 1; C9tYRWgh3yrvZqQT 1-3, 5-13; CwXy1rQ6pHj2FfbW 1-10; DGxVHRvhb4tpgwf8 1-19; JqGf1CNAZhm4bMrW 1;
MQN29wtPzWYkKm6h 1-4; Ncg28vrtLzkDBw93 1-10; YTtFk7y8b6d92Gw4 1-5; haDR7cLrFYPZK1QT 1-14; pqR7YdvjkwXZyhC1 1;
vPwpdrLM7tn3f4Wh 1.

## Runic Darkblade (item 3822, spell 16409): 2, observed

444 procs on 4,044 rolling hits, 18 wearers, 22 runs, in the main hand: all hits 2.00 [1.68, 2.10].

- Rate: all hits, which the one-hand white and specials rates agree with.
- Observed: the interval is wider than 10% of the rate.
- One-hand white: 2.05 [1.77, 2.21], 133 procs on 1,180 lone units, 18 wearers.
- Specials: 1.96 [1.35, 2.16], 68 procs on 632 lone units, 13 wearers. Cleave gives 26 procs on 202 of them.
- Two-roll abilities are priced as one roll: 1.33, 11 procs on 150 lone units. Execute gives 11 on 136, Mocking Blow 0
  on 3 and Mongoose Bite 0 on 11. These units are left out of the rate.
- Travel time: the proc lands a median 160 ms after its hit, 98th percentile 349 ms, window [-20, 359] ms (181 isolated
  hits).
- Swapped stretches: dropping them (23 active minutes, 9% of hits, in 2 runs) moved the read from 1.82 to 2.00.
- The paladin check, which sets no rate: lone white swings 1.96, 67 procs on 622 lone units, 11 wearers.
- Reports from 2026-11-10 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       5 |   410 | 3,604 | 2.07 |
| Hunter  |      13 |    34 |   440 | 1.40 |

Reports and fights: 1bxfCJMQhwnra8yF 1-2; 2AkBjF16x3rwVLXC 1; 2v3c1tVwAmWCpQJF 1-3; 3vVtMWRcg9H4FTPw 1; AkRKf9tvFmL4xXCj
1-2; CH2dG7zJjqtRWTLr 1, 3-12; DLjAJ7VfXna8YtgZ 1-20; GJpYk7V1CyaKNPLb 1; H1kAdBR79zM4TChG 1; JQH2y6NWBXchGRbg 1;
Lt6jZNqM4CBGv9Fh 1-2; QFxf2YycX4K1G67q 1; RVTNDtGcvLjFzqnX 1-4; bpM8VcnfdmyxZ1vg 1-7, 9-17, 19-20, 22-23;
gBqYT9Da3KkpXHQj 1-4; gnZqNkAG9JDT2pQW 1; gqZDft46RKC2NLF7 11-12; h8gm2HFjGaZN4kKQ 1; nQf7GH3av6mDA4wT 1, 3-11;
qrKPAtNvzfGpC7JR 1, 3-6; tv1PgkxVBcK74zM6 1-3; wATW3ryJnMP2BGjR 1-16.

## Searing Needle (item 12531, spell 16454): 2.8, observed

594 procs on 7,059 rolling hits, 13 wearers, 14 runs, in the main hand or the off hand: all hits 2.80 [2.68, 2.94].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate.
- One-hand white: none.
- Dual-wield white, which sets no rate: 2.70 [2.48, 3.02], 231 procs on 2,851 lone units, 11 wearers.
- Specials: 3.17 [1.17, 6.91], 6 procs on 63 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 150 isolated hits.
- Swapped stretches: dropping them (35 active minutes, 15% of hits, in 2 runs) moved the read from 2.38 to 2.80.
- Reports from 2026-11-15 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       9 |   377 | 4,415 | 2.85 |
| Hunter  |       3 |   110 | 1,365 | 2.69 |
| Warrior |       1 |   107 | 1,279 | 2.79 |

Reports and fights: 2AvFk4PJmBhyb89n 1; 2FXvGj386wa1ptHA 1-6, 8-12; 3ZnAfaWCBgJhxbVY 8; 4D9aqWFLJVvn7bYx 1-2;
9HD3NG4X8fALbgCy 1-5; GZxDpHnRMJ2YdyqW 1; JfwkMdTjLaDtVpXz 1-2; PHDt27hA391NBRXM 1, 3; QFRazgkZ6DHY178w 1-5;
RXPaYhrcHBQfv6m4 1-4; X47TDyBdAh2nQ6LK 1-10; ZzL7AbmQjJkrHdGn 1; kv32zprHjRfnZPh9 4-17; zPAaF3j9RMWKfJ4d 1.

## The Unstoppable Force (item 19323, spell 23454): 1.05, observed

1,470 procs on 23,174 rolling hits, 18 wearers, 25 runs, in the main hand: all hits 1.06 [1.02, 1.12].

- Rate: all hits, which the one-hand white rate agrees with.
- Observed: every wearer is a shaman.
- One-hand white: 1.14 [1.08, 1.22], 391 procs on 5,740 lone units, 18 wearers.
- Specials: 0.00, 0 procs on 6 lone units, 3 wearers.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 304 isolated hits.
- Left out: 15 of 40 runs in Cat or Bear Form.
- Reports from 2026-11-17 to 2026-11-22.

| Class  | Wearers | Procs |   Hits |  PPM |
| ------ | ------: | ----: | -----: | ---: |
| Shaman |      18 | 1,470 | 23,174 | 1.06 |

Reports and fights: 1YNQGtxavZV8bn3f 1, 3-4; 2mXywBCLNJHRW1xc 47-51; 3LTJqR7mjXtGxA2B 33; 3TdF61x7gMQ28pKX 4-35;
7RzFd1VfWgjZ3wML 1-8, 10-11, 13, 15-16; BfYZrMW4xdLvk36F 2-5; G29y3QBWV7XDR6mj 1-11; GXR7nt6ZCL4DQzxP 1;
Grm31RaDY9H6JLz2 1; HDFXxRcPGpdn73j6 1-8; LK46AC1ytPNQm9cD 1; LW1pRgPwCmXBqk9a 1-11, 13-27; RkqGcKZ9TBv1NgpA 1;
RyZmJKC4D8ztQLxY 1; Tdva3pHk4tmCfjZK 1-2; ZfXrLy2MdY6kzah8 2-7; ZqtpzHLbAQKWMcwN 1-3; bGTptRMWJyg4N7HQ 1-2;
fjPTxNBrbkJ6v3Q1 14-15; gnBdKW9myaxzNP3b 1; mTrJ2BgzPbDf4vLN 2-5; mzW48RckNaC1Tgpn 1-3; nvLk92CcVYAwxtaB 1-4;
qbtZdThvBCXVcfAW 1-6; zM4Dd8QKwBATnJR9 1-33.

## Venom Web Fang (item 899, spell 18077): 1.1, observed

255 procs on 9,385 rolling hits, 18 wearers, 20 runs, in the main hand or the off hand: all hits 1.09 [0.96, 1.22].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. The interval is wider than 10% of the rate.
- One-hand white: 1.38 [0.17, 4.98], 2 procs on 58 lone units, 1 wearer (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 1.22 [1.03, 1.43], 172 procs on 5,638 lone units, 17 wearers.
- Specials: 0.70 [0.16, 1.03], 11 procs on 625 lone units, 10 wearers.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 126 isolated hits.
- Swapped stretches: dropping them (55 active minutes, 10% of hits, in 2 runs) moved the read from 0.97 to 1.09.
- Reports from 2026-11-08 to 2026-11-22.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |      15 |   249 | 9,194 | 1.08 |
| Hunter |       3 |     6 |   191 | 1.25 |

Reports and fights: 1q8H9N7AM4ztBLZa 1-3; 4y2tDjL3wXdGTVaM 1-4; 9PjzqQhvgkA7T6K3 1-9; BNDKL8gfy3wXpjHV 1-4;
BYWx47AydwZcrDhz 1-3; CxbNBR6zJFpH3nYv 1-3; WjnNbmcqYtkpK3TL 1-49; XTH4hjrCaFymLfV9 1-3; a1zJ9xNVBy7trP23 1;
ah4jpXRfKY7FrPdG 1-5; b1ZxqrmHWn48MYQ9 1-3; cfBNnYH4Xp18F3bk 1-15; dfpkK4jbyY97LwxP 1; mrC9TwxYgb8H4F1d 1-4;
qGzkgDbAXjpc8Qad 1-5; rFcbq4XAamKhZ8gk 1-3; tbJx8pVKDrMBCYaP 1-4; wrx8NJY1tZKFgkyq 2-6; xMB7vGKDqz6knCW3 1-5;
zD4VF1278AymkKXY 4-5.

## Count of the 2026-11-13 to 2026-11-26 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Electrified Dagger section
  lists, from every wearer stream on disk for it; 353 reports in all for the count, 23 of them for Electrified Dagger
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in
  the US and the EU); 202 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 20 of them for
  Electrified Dagger, and 66 after 2026-11-24 01:00 UTC, 11 of them for Electrified Dagger. The sim's item database is
  1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-26
- Pull request: #1262

The count is EV-0221 §Method, run on this weapon.

## Count of the 2026-11-13 to 2026-12-02 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Glacial Blade section lists,
  from every wearer stream on disk for it; 311 reports in all for the count, 114 of them for Glacial Blade
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in
  the US and the EU); 243 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 112 of them for
  Glacial Blade, and 187 after 2026-11-24 01:00 UTC, 100 of them for Glacial Blade. The sim's item database is
  1.60.1.71139, push 114510; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-12-02
- Pull request: #1345

The count is EV-0247 §Method, run on this weapon.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, dungeons and the raids of zones 3001 to 3003), the 133 reports from
  2026-11-24 01:00 UTC on that show a Hedgecutter wearer; the Hedgecutter section gives the reports with the most procs
- Game build: 1.60.1.71091 to 1.60.1.71346 by report date (71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309
  from 2026-12-05 00:57 UTC, 71346 from 2026-12-09 00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-12-14
- Pull request: #1573

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on this weapon.
