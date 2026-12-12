# EV-0175: Proc rate of the Sword of Zeal

- Claim: Sword of Zeal procs Zeal at 2 PPM, priced on the weapon base speed of each hit that rolls it; the rate is
  measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights listed below, from every wearer
  stream on disk for the weapon; 75 reports in all, of the count's 311
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC in the US and the EU); 217 reports of the count start after hotfix push 114313
  (2026-11-20 23:47 UTC), 54 of them for Sword of Zeal, and 120 after 2026-11-24 01:00 UTC, 23 of them for Sword of
  Zeal. The sim's item database is 1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-12 to 2026-11-29
- Pull request: #1302

## Method

The count is EV-0234 §Method, run on this weapon.

## Rate

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon        | Item | Rate | Call     | All hits [95%]    |    Procs / hits | Wearers | One-hand white | Specials     |
| ------------- | ---: | ---: | -------- | ----------------- | --------------: | ------: | -------------- | ------------ |
| Sword of Zeal | 6622 |    2 | measured | 1.99 [1.96, 2.03] | 9,519 / 102,544 |      48 | 2.01 (302)     | 2.02 (1,377) |

## Sword of Zeal (item 6622, spell 8191): 2, measured

9,519 procs on 102,544 rolling hits, 48 wearers, 75 runs, in the main hand: all hits 1.99 [1.96, 2.03]. The rate is all
hits. The one-hand white and specials rates agree with it.

- One-hand white: 2.01 [1.79, 2.25], 302 procs on 3,214 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 1.66 [1.58, 1.75], 958 procs on 12,351 lone units, 47 wearers.
- The two pooled, which set no rate either: 1.73 [1.64, 1.82] on 1,260 procs.
- Specials: 2.02 [1.93, 2.11], 1,377 procs on 14,628 lone units, 48 wearers.
- Two-roll abilities, priced as one roll, are left out of the rate: 2.42, 113 procs on 1,002 lone units.
    - Execute: 85 procs on 695.
    - Mongoose Bite: 28 procs on 307.

No paladin wears it in the count. Direct: window [-20, 100] ms, median 0 ms, 98th percentile 0 ms, 1,682 isolated hits.

Dropping the swapped stretches moved the read from 1.98 to 1.99. Those stretches hold 18 active minutes, 0.7% of hits,
in 2 runs. One run logged in two reports counts once. Reports from 2026-11-13 to 2026-11-29.

Across the 2026-11-23 hotfix, which sets no rate:

- Reports before 2026-11-24 01:00 UTC: 1.98 [1.93, 2.03], 6,305 procs, 33 wearers.
- Reports from then on: 2.01 [1.95, 2.07], 3,214 procs, 20 wearers.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      35 | 6,443 | 68,690 | 2.01 |
| Warrior |       4 | 2,500 | 27,805 | 1.93 |
| Hunter  |       9 |   576 |  6,048 | 2.04 |

Reports and fights: 1z8TVhfbGpAFMwy2 1-5; 2YMHxKd8h1zwrAZW 1; 2mXywBCLNJHRW1xc 47-51; 36XqpAkDvTmjZrhR 1-30;
3ynKbjzH826YxNgc 1-2; 63QrzvTALnZKgx7Y 1; 6c8P4BLaVAj3bpK7 1-9; 7YZCHRjDh9wQMFy6 1-4; 7faQXRhyZr6V32Fk 5-8, 10-13,
15-22, 24-28, 30-35; 7tf9xk14DBqPXjWa 1-3; 82WLwYNzvjB3bXM6 1-2; 8ATZQ31xabwdgf2y 1; 9zV8D3nxcAwQqhTa 1-3;
ARMrB9JYb2D1TLZC 7-15; AXvy9JkawFZRgdNx 1, 3; C2dpqPGHK4ryZkRa 1-4; FxrqVQjY6NnRZTGB 1-8; GFBCh3VZH7TmAkL4 2-3;
GfMQw7CnvJZ64zRg 1-7; H4nMT6FVBwXmJbP1 12-54; Ht1CryL9kJDKFabv 1; JmFDqhnYr3wxtZ6K 2; K1x8cnbBz2kqHRg6 1;
KAv7LjkFHTwpZbD3 1-2; KVg6aCmnTLcFjvXR 1, 3; Kn8GNcY23qFzQyJP 1-2; L49qmxFXhVWbt18z 38-45; L7tdvhcYjgwHTrMz 1;
LhwmgkKDv8bCj6G1 5; LzVJcMYDhqfb8KFA 2-6; MCNJpyvAKkmQDxXf 1-3; NaGRxz46BDw29ZCF 3-4; NmzjdYVK2bv8MJBw 1;
NtxKh7PgTAaZnHJd 1-4, 6-7, 9-11; PBLXNA3MhxYWmTKp 1-4; PdFynjQZ8aA6hgqJ 3-6; R3V6pyDLtAvd2qHm 21; RY9qdZmKhWr7JXnx 2-4;
RwMv31La6FBZ9HDP 1, 3-24; T9FpP7vKQaL6nNj4 1-6; VMBZcafW2JLbT6dK 1-2; WTpxnRAydvmMb6DB 1, 3; YWMHmXF3RngrpG97 1;
YmDQRkyM1AbLrTfj 2-3; YwJVCfGj3hnFpRy1 1-2; a8pkMYqbnvx1TW2Z 2-7; b3KYyqB7vCpPhTrW 1, 3; c8GXF6yzamRvNPpB 1-3;
fFNJ7HtK49hLDvCd 1-5, 7-9; gH6JxFpYQaXWkMbA 1; gRrPYMv7waz4jQKb 1-3; gVHqdJ1Xwf3kBny9 1; jNVAY2Pav8GcbFWn 1-2;
kFx7PqanVmQ9vyRB 3-5; kGjNAHY2Mqz1dfCJ 1-4, 7; m69XVCZpd7Dn8AyH 4-8; p3dCwMJ2tYfm8bhq 3; pyhwdHcqRamYDXzK 2-5;
qX8Pzy94apngQF7v 9-40, 42-44, 46-51; qgfYWFzjGtmJTpAX 1-7; rJR39MYVP2dFnKGv 2; rXBJW9Qjq7cMLykG 1; rcM96QNt3CkxTWmg 1;
rdpNhPJzxbRFL6ja 1, 4; tQvgam4P62MdjCGc 1-3, 5; tqxpQJPZDHkLA2Ka 3-5; twbXvRT6Wx7gDayG 1-6; twgy41aHZFz6DkA7 1, 3-17;
vCVWXzTfjhgRHkYd 1-3; vH9PnJDV81wrthRj 2-5; wAbTZ4cMa8t3NXH2 2-5; wFjBdZtXxvm39yzq 1-3; wc9dvnta1bz8K3QP 5-7;
wh2p6j3rZfHMaYzv 1-17, 19; zv6x7pjRVCdWZqYJ 1-2.
