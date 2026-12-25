# EV-0320: Proc rates of nine weapons with no rate or a carry-over

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; every rate is observed. Arcanite Champion reads half its carry-over rate of 1.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3005), every report on disk whose gear
  snapshots show a wearer of these weapons; 110 reports for them, 6,874 for the whole count. Each section lists its
  reports, the 10 with the most procs where it has over 30
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-14 to 2026-12-19
- Pull request: #1720
- Later count: Teebu's Blazing Longsword, §Count of the 2026-11-05 to 2026-12-24 reports

The game files state no rate for any of them. Each proc spell has no proc row, or its `ProcChance` column reads 101, as
each override row's `Reason` says.

## Method

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on these weapons. For a proc that travels, read
the window off its landed procs too, as the owner ruled on 2026-12-14 for a missile whose failed outcomes log late.
`landed_window.py` in `requests/forever-nonfinal-1219/analysis/missiles-a` and `missiles-b` in the log parser's folder
reads it, and the sections give both windows.

## Teebu's Blazing Longsword (item 1728, spell 1300753): 1.95, observed

- Count: §Count of the 2026-11-05 to 2026-12-24 reports

8,196 procs on 87,104 rolling hits, 28 wearers, 46 runs, in the main hand: all hits 1.947 [1.903, 1.992].

- Rate: the sim takes the all-hits read, 1.95 (owner ruling, 2026-12-25). 40 of the 46 runs are dual wielders', whose
  white swings take a hand label. With the hands split by damage, all hits read 1.913 [1.862, 1.969], which rounds to
  1.9.
- Observed: no lone-unit rate checks the rate, since the proc's travel window ends past 400 ms.
- One-hand white swings: 2.108 [1.846, 2.565], 48 procs on 471 lone units, 4 wearers, under 50 procs.
- Specials: 2.074 [1.807, 2.336], 167 procs on 1,666 lone units, 19 wearers. Cleave gives 97 of the procs, Heroic
  Strike 32 and Revenge 28.
- Dual-wield white swings, which set no rate: 0.676 [0.264, 1.505], 5 procs on 153 lone units, 15 wearers, under 50
  procs.
- Two-roll abilities, priced as one roll and left out of the rate: 3 procs on 13 lone units.
- Travel time: the proc lands a median 185 ms after its hit, 98th percentile 943 ms, window [-20, 953] ms at 1,600 ms
  isolation (94 isolated hits). A miss logs a median 268 ms before a landed bolt would (82 isolated misses against 771
  landed bolts). Move each miss by that before crediting it.
- Dates: the reports that start before 2026-12-14 18:41 UTC read 1.98, 1,816 procs, 13 wearers. Those after it read
  1.94, 6,380 procs, 20 wearers.
- Paladins: left out of the rate.
- Swapped stretches: none.
- Other runs left out: 6 that a second report logs too.
- Game build: 1.60.1.71139 in 1 report, 71309 in 1, 71346 in 13, 71427 in 12, 71542 in 16 and 71619 in 3.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      19 | 5,397 | 57,111 | 1.96 |
| Warrior |       9 | 2,799 | 29,993 | 1.93 |

46 reports from 2026-12-01 to 2026-12-24. The 10 with the most procs, with their fights: Fjr9ZMLHq2nmVw7Q 1-21, 23-62,
64-69, 72-80, 82-100; C9VBDWMf4RH1jYZq 1-2, 4-12, 14-18, 20-30; ay64XkmwdbCYtFR3 1-9, 11-64; TRn3za4tAdrY1y6m 1-2,
4-49; GJa6wLk2rfnYWNy1 1-28, 30-31, 33-60, 62-68; gQtAZLBfJ4WznwCj 1, 3-42, 44-63; 8g4LNZkaQtRrC9FG 6-35, 37-73;
YHPbp6mdJz2ax7ZB 4-34, 36-75; JBV3TLQWR6nXbgdG 1, 3-52, 54-57; MYmaKZbxBNWHzRFt 2-53.

## Gutwrencher (item 5616, spell 1294426): 2.05, observed

442 procs on 8,080 rolling hits, 11 wearers, 12 runs, in the main hand or the off hand: all hits 2.051 [1.864, 2.183].

- Observed: no lone-unit rate checks the rate, since nearly every wearer holds it in the off hand. The interval is wider
  than 10% of the rate.
- Classes: 1 hunter gives 0.8% of the rolling hits, and rogues give the rest.
- One-hand white swings: none. Every wearer holds a weapon in each hand.
- Specials: 1.875 [0.047, 10.447], 1 proc on 20 lone units, 1 wearer (a Poisson interval: under 5 wearers), under 50
  procs.
- Dual-wield white swings, which set no rate: 1.795 [1.447, 2.046], 201 procs on 4,198 lone units, 11 wearers.
- Hands: 1 run in the main hand and 11 in the off hand.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 142 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (54 active minutes, 14% of hits, in 3 runs) moved the read from 1.770 to 2.051.
- Game build: 1.60.1.70938 in 1 report, 70959 in 1, 71037 in 1, 71139 in 1, 71309 in 2 and 71346 in 6.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |      10 |   438 | 8,014 | 2.05 |
| Hunter |       1 |     4 |    66 | 2.27 |

12 reports from 2026-11-16 to 2026-12-13, with their fights: 2Y3whZFt8xMdg6Q9 1-18; 7YKFdxrDHLGcybjT 5-11;
CfFJ4qDW3znp9yYT 17; Gn6BQJzjfV2FCpyW 107-115; H2vxLqnkmWAY6TKD 62-63; JzGXdLCj2KcTgPMh 1-6; MHch4BJCnN3DzWmV 9-12,
14-58; Nvapk4hrbL1Bj8yZ 21-23, 25-31; bmBN1JVMXGzn6jqx 15; cThaF8YmndtrWQA7 1-8; pCjdMQw32FtPkYGN 1-4; yMvL2kVTX7RjnKPc
1-13.

## Fight Club (item 7736, spell 1293654): 0.45, observed

286 procs on 17,090 rolling hits, 14 wearers, 14 runs, in the main hand or the off hand: all hits 0.447 [0.397, 0.508].

- Observed: the one-hand white and specials rates agree, but the interval is wider than 10% of the rate.
- One-hand white swings: 0.345 [0.222, 0.508], 50 procs on 3,870 lone units, 9 wearers.
- Specials: 0.603 [0.460, 0.760], 80 procs on 3,540 lone units, 13 wearers.
- Dual-wield white swings, which set no rate: 0.472 [0.308, 0.692], 26 procs on 1,470 lone units, 4 wearers (a Poisson
  interval: under 5 wearers), under 50 procs.
- Hands: 13 runs in the main hand and 1 in the off hand.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 0 ms, 129 isolated hits.
- Other items: Silent Fang also carries the proc spell, so only players whose gear shows Fight Club count.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (16 active minutes, 3% of hits, in 1 run) moved the read from 0.442 to 0.447.
- Game build: 1.60.1.70938 in 1 report, 70959 in 1, 71037 in 3, 71139 in 7, 71309 in 1 and 71346 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      12 |   259 | 15,827 | 0.44 |
| Rogue   |       2 |    27 |  1,263 | 0.57 |

14 reports from 2026-11-14 to 2026-12-09, with their fights: 13dwcvpVM6mK7DkT 1-6; 6PTkDzHQ8n1xKWwq 1-16;
Jz21cfwrxWLZkARp 8, 10-17; LfKW7wmJDzT63cyd 1-7, 10-12; N7GC8pxY9BLab4Kk 1-8; P7VA3fqaWMkKpgGm 5-7, 9; T26p8QXqPWfMx31t
1-5, 7, 9-13; TjRnfNbzpXH8VwPD 4-8; Vyj9Rg1YJpkWx4HB 1-3; W4KzyLNaZ97TqGYM 1-7; WArFgtQkb7Tnc2R8 1-5; jG9HVPntwq3pgb76
1-2; mAwQn61fk4YzcL3P 1-5; xhZQJaFjrc1wBpNM 1-2, 4.

## Dark Iron Pulverizer (item 11608, spell 15283): 0.2, observed

162 procs on 13,840 rolling hits, 9 wearers, 10 runs, in the main hand: all hits 0.190 [0.168, 0.226].

- Observed: the one-hand white swings stay under 50 procs, and the interval is wider than 10% of the rate.
- One-hand white swings: 0.210 [0.164, 0.304], 41 procs on 3,169 lone units, 9 wearers, under 50 procs.
- Specials: 0.649 [0.134, 1.896], 3 procs on 75 lone units, 2 wearers (a Poisson interval: under 5 wearers), under 50
  procs.
- Travel time: the proc lands a median 124 ms after its hit, 98th percentile 233 ms, window [-20, 243] ms at 400 ms
  isolation (35 isolated hits).
- Paladins: left out of the rate.
- Left out: 5 of 15 runs in Cat or Bear Form.
- Swapped stretches: none.
- Game build: 1.60.1.71037 in 1 report, 71139 in 2, 71309 in 4, 71346 in 1, 71427 in 1 and 71542 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Shaman  |       8 |   150 | 12,771 | 0.19 |
| Warrior |       1 |    12 |  1,069 | 0.18 |

10 reports from 2026-11-21 to 2026-12-18, with their fights: 6XKNhHQPW7ngcTyB 1-9; CTbzZdKLD2PpRHNh 1-17;
ManQy86KNkYx3Jfg 1-2; PynAwZ7YCc3kBmvD 2, 4-12, 14-16, 19, 22-49, 51-75, 78-79; X3h6gpnRP4MDqxtF 4-9; Xd4pNmRfFMJ3cq16
1-11; byNvQRYtTWGJ3Dw2 48; tAph72G46VrjmTKX 1-2; yCfJZ8Pr73waWFzc 40-91; yfhmZgK9zq62J7px 4.

## Smoldering Claw (item 12243, spell 15662): 1.8, observed

61 procs on 701 rolling hits, 9 wearers, 9 runs, in the main hand: all hits 1.800 [1.068, 2.285].

- Observed: no lone-unit rate checks the rate. One proc lands on an isolated hit, so no window is measured, and the
  interval is wider than 10% of the rate.
- Travel time: not measured. One proc lands on an isolated hit.
- Paladins: left out of the rate.
- Left out: 45 of 54 runs in Cat or Bear Form.
- Swapped stretches: none.
- Game build: 1.60.1.71037 in 1 report, 71139 in 5, 71346 in 2 and 71427 in 1.

| Class   | Wearers | Procs | Hits |  PPM |
| ------- | ------: | ----: | ---: | ---: |
| Hunter  |       8 |    25 |  356 | 1.45 |
| Warrior |       1 |    36 |  345 | 2.16 |

9 reports from 2026-11-22 to 2026-12-16, with their fights: 1PC6yHQBz4Thp7xw 51; AFRK1hWxbnB2ap8w 57; Fk2XtABC9KqZLmgh
1, 3-26, 28-39, 41-43, 45-49; HnxGQJdNc9fgVwB1 3-5; R792cjGCzgx4NaTM 1-2; cvA1n6tmbyChdrW2 1-3; pgq7hRnXFzjLDyfA 1-2;
t9ZVAprDQwacP7v8 2-8; yC4cbBvRWZF9APTh 1-4.

## Arcanite Champion (item 12790, spell 16916): 0.5, observed

216 procs on 7,344 rolling hits, 6 wearers, 6 runs, in the main hand: all hits 0.506 [0.407, 0.572].

- Observed: every wearer is a warrior, the one-hand white swings and the specials stay under 50 procs, and the interval
  is wider than 10% of the rate.
- One-hand white swings: 0.532 [0.214, 0.667], 30 procs on 970 lone units, 6 wearers, under 50 procs.
- Specials: 0.292 [0.248, 0.512], 9 procs on 530 lone units, 6 wearers, under 50 procs.
- Two-roll abilities, priced as one roll: 0.68, 9 procs on 228 lone units, left out of the rate.
- Direct: window [-12, 100] ms, median 0 ms, 98th percentile 17 ms, 42 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (13 active minutes, 5% of hits, in 2 runs) moved the read from 0.492 to 0.506.
- Game build: 1.60.1.71346 in 4 reports, 71427 in 1 and 71542 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       6 |   216 | 7,344 | 0.51 |

6 reports from 2026-12-10 to 2026-12-18, with their fights: 2gjmMTBdvhLzD4GY 31-33, 35-37; Bh4vH1TVtgXkGRKy 10-19,
21-25, 27-54, 56-66; FyR9VK24TC6HmX3k 3-14; Ttgb7aZLdc23wf6q 89-125, 127-128; aAH64XNCWyLM7fVx 1-60; j6gpft1kQ8HbDPcm 4,
6-8, 10-24.

## Dark Iron Rifle (item 16004, spell 29641): 4.9, observed

2,338 procs on 10,590 rolling hits, 12 wearers, 12 runs, in the ranged slot: all hits 4.906 [4.698, 5.112].

- Observed: every wearer is a hunter, and the proc travels past 400 ms, so no lone-unit rate checks the rate.
- Lone Auto Shots, which set no rate: 4.489 [4.119, 4.869], 320 procs on 1,584 lone units, 12 wearers. On the window
  read off the landed procs ([-20, 1133] ms) they read 4.346 [3.918, 4.715] on 381 procs.
- Specials, which set no rate: 5.480 [5.086, 6.188], 271 procs on 1,099 lone units, 12 wearers. On the landed window
  they read 5.154 [4.767, 5.748] on 279 procs.
- Travel time: the proc lands a median 688 ms after its hit, 98th percentile 1322 ms, window [-20, 1332] ms at 2,000 ms
  isolation (391 isolated hits).
- Paladins: left out of the rate.
- Swapped stretches: none.
- Game build: 1.60.1.71139 in 3 reports, 71309 in 4, 71346 in 2, 71427 in 2 and 71542 in 1.

| Class  | Wearers | Procs |   Hits |  PPM |
| ------ | ------: | ----: | -----: | ---: |
| Hunter |      12 | 2,338 | 10,590 | 4.91 |

12 reports from 2026-11-27 to 2026-12-18, with their fights: 3nPwAKQz1D7dLGmH 1-5; 9pAdbPH27M8ZkJBj 1-7;
DGmjRx2bvwThZVcg 65-66; JVrcXqmvFpQkzgHj 1, 3; MQ7zqNJvkdGjnmBF 1-10, 12-19; bCjARF13QxMB92PG 1-4; gQRXbdvGa1zpPB3N
9-22, 24-52; wcVzgDQ1AmBhpY9v 8-9; xGWF9nJ6NYqrZc1t 1-2; xKrdDjf1tRgNC2YV 1; xWB2mHnZbRCra63z 1, 3-40; yZFk4nTdDCLwmMQf
13-14.

## Ichor Spitter (item 17002, spell 17511): 1.05, observed

221 procs on 5,144 rolling hits, 5 wearers, 5 runs, in the main hand or the off hand: all hits 1.074 [1.003, 1.191]. The
read sits just under 1.075, the edge between 1.05 and 1.1.

- Observed: no lone-unit rate checks the rate, and the 5 wearers give an interval wider than 10% of it.
- One-hand white swings: none. Every wearer holds a weapon in each hand.
- Specials: 1.364 [0.624, 2.589], 9 procs on 165 lone units, 1 wearer (a Poisson interval: under 5 wearers), under 50
  procs.
- Dual-wield white swings, which set no rate: 0.826 [0.648, 1.027], 59 procs on 1,785 lone units, 5 wearers.
- Two-roll abilities, priced as one roll: 2.68, 6 procs on 56 lone units, left out of the rate.
- Hands: 1 run in the main hand and 4 in the off hand.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 53 isolated hits.
- Other items: Serpent Slicer also carries the proc spell, so only players whose gear shows Ichor Spitter count.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (6 active minutes, 3% of hits, in 1 run) moved the read from 1.047 to 1.074.
- Game build: 1.60.1.70959 in 1 report, 71139 in 1, 71346 in 1 and 71427 in 2.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       3 |   171 | 4,036 | 1.06 |
| Rogue   |       2 |    50 | 1,108 | 1.13 |

5 reports from 2026-11-17 to 2026-12-17, with their fights: 9wR2nPyFjH4XJmhq 19-20, 22-41, 43-45, 47-62;
9yKpBGWwfFT4QkxC 1-11; HwyJMCLKfbY1PkmG 7-11, 13-28; cpB1nWtQP6Yjdzvg 11-30; qkPhYLBF9fvKCJaw 6-8.

## Xorothian Firestick (item 18755, spell 1302343): 1.9, observed

1,678 procs on 20,509 rolling hits, 31 wearers, 42 runs, in the ranged slot: all hits 1.888 [1.809, 1.979].

- Observed: the hunters give every proc but 4, and the proc travels past 400 ms, so no lone-unit rate checks the rate.
- Classes: 11 warriors give 0.3% of the rolling hits, and hunters give the rest.
- Lone Auto Shots, which set no rate: 1.538 [0.995, 1.830], 66 procs on 990 lone units, 31 wearers.
- Specials, which set no rate: 1.728 [1.416, 1.997], 79 procs on 1,055 lone units, 20 wearers.
- Travel time: the proc lands a median 796 ms after its hit, 98th percentile 1733 ms, window [-20, 1743] ms at 2,500 ms
  isolation (80 isolated hits).
- Paladins: left out of the rate.
- Swapped stretches: none.
- Game build: 1.60.1.71037 in 1 report, 71037 or 71091 in 1 (between the US and the EU dates), 71139 in 9, 71309 in 2,
  71346 in 16, 71427 in 9 and 71542 in 4.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Hunter  |      20 | 1,674 | 20,449 | 1.89 |
| Warrior |      11 |     4 |     60 | 1.54 |

42 reports from 2026-11-22 to 2026-12-19. The 10 with the most procs, with their fights: ahY84HRw3F1XTqdW 1-7, 9-24,
26-49, 51-54, 56-57; cZ4vxYDdgm3fFnPa 8-47, 49-56; aJdnDNZtLTqRF6k2 1-30; M1bZXVjBtYmQR7GK 1, 3-27, 29-40;
LtFV7H6d1nKhJWpD 1-18, 20-32; 8rPFMZWCvAjY1D2a 46-55, 58, 61-68, 72-76; nqVjdvbfDF9tLYxB 1, 3-15, 17-18, 20;
Dfc7MCzwTakv12yR 3-7; RJ2jkHT6mz3C7dqt 5-6, 8-9, 11-12, 14-23, 26-27, 29-38, 40-46, 48-58, 60-63, 65-80, 82-83, 85-94,
96-99, 101-107, 109, 111, 113-164, 166; X8JCGb3PWNtZ69xn 48-81, 84-87, 90-95, 97-98, 100-111.

## Count of the 2026-11-05 to 2026-12-24 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of the count's items; 13,117 reports for the count's 300 item effects, 46 of them for Teebu's Blazing
  Longsword. The count also rewrites Claymore of Two Moons' rate in EV-0163
- Game build: 1.60.1.70790 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them, and 71619 from 2026-12-22 22:02 UTC. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-24, with the wearer streams fetched up to 2026-12-25
- Pull request: #1817

Run EV-0136 §Second count of the 2026-11-05 to 2026-12-21 reports again with the same `analyze.py`, version 30. Call
each rate measured or observed by that count's rules.

The scripts are in `requests/forever-sweep-auto` in the log parser's folder. `runs/2026-12-25-1055/results.json` holds
each item's count, matched on item and `effect_spell`.
