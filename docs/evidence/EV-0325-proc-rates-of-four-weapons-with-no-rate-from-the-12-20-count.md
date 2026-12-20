# EV-0325: Proc rates of four weapons with no rate from the 2026-12-20 count

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; every rate is observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of these weapons; 23 reports for them, 7,833 for the whole count. Each section lists its reports with their
  fights
- Game build: 1.60.1.70938 to 1.60.1.71346 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-13 to 2026-12-11
- Pull request: not yet opened

The game files state no rate for any of them. Each proc spell has no proc row, or its `ProcChance` column reads 101, as
each override row's `Reason` says.

## Method

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on these weapons.

## Duskbringer (item 2205, spell 18217): 1.9, observed

64 procs on 597 rolling hits, 3 wearers, 3 runs, in the main hand: all hits 1.892, a Poisson interval of [1.457, 2.416]
(under 5 wearers).

- Observed: under 5 wearers, and the one-hand white swings and the specials stay under 50 procs.
- One-hand white swings: 1.548, 20 procs on 228 lone units, 3 wearers, under 50 procs.
- Specials: 1.994, 20 procs on 177 lone units, 3 wearers, under 50 procs.
- Travel time: the proc lands a median 179 ms after its hit, 98th percentile 336 ms, window [-20, 346] ms at 500 ms
  isolation (38 isolated hits).
- Paladins: their lone white swings read 1.765, 16 procs on 160 lone units, 3 wearers, a check only.
- Swapped stretches: none.
- Game build: 1.60.1.71037 in 2 reports and 71139 in 1.

| Class   | Wearers | Procs | Hits |  PPM |
| ------- | ------: | ----: | ---: | ---: |
| Warrior |       1 |    57 |  537 | 1.87 |
| Hunter  |       2 |     7 |   60 | 2.06 |

3 reports from 2026-11-22 to 2026-12-01, with their fights: DW2GbvB1P4FwVJQy 3; fNB2DW4nqAzXwjCp 1-4; h3czXyVd7mkCpJGj
1-7.

## Howling Blade (item 6331, spell 13490): 1.05, observed

99 procs on 3,133 rolling hits, 5 wearers, 5 runs, in the main hand or the off hand: all hits 1.053 [0.801, 1.220].

- Observed: no lone-unit rate checks the rate. No proc lands on an isolated hit, so no window is measured, and the
  interval is wider than 10% of the rate.
- Hands: 1 run in the main hand and 4 in the off hand.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (21 active minutes, 12% of hits, in 2 runs) moved the read from 0.928 to 1.053.
- Game build: 1.60.1.70938 in 1 report, 71037 in 1, 71139 in 1 and 71309 in 2.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |       4 |    92 | 2,942 | 1.04 |
| Hunter |       1 |     7 |   191 | 1.22 |

5 reports from 2026-11-13 to 2026-12-08, with their fights: 8JtR3rGjbw2YcQam 1-2; 9raFbRWNK8CwQc72 1-20;
K8c4QLqJydX6239R 1-2; VYBNbJx7G8kP6vXd 10-15; g9YfmtpHZDhRw4Tz 1-5, 7-8.

## The Shatterer (item 7954, spell 13534): 0.7, observed

204 procs on 6,992 rolling hits, 8 wearers, 8 runs, in the main hand or the off hand: all hits 0.710 [0.569, 0.850].

- Observed: the one-hand white swings and the specials stay under 50 procs, and the interval is wider than 10% of the
  rate.
- One-hand white swings: 0.576 [0.341, 0.911], 18 procs on 760 lone units, 2 wearers (a Poisson interval: under 5
  wearers), under 50 procs.
- Specials: 0.707 [0.339, 0.921], 17 procs on 585 lone units, 6 wearers, under 50 procs.
- Dual-wield white swings, which set no rate: 0.728 [0.362, 0.967], 33 procs on 1,102 lone units, 6 wearers, under 50
  procs.
- Hands: 6 runs in the main hand and 2 in the off hand.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 61 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (28 active minutes, 13% of hits, in 3 runs) moved the read from 0.633 to 0.729, and
  taking the chance rise back out (1.028) to 0.710.
- Game build: 1.60.1.71037 in 1 report, 71139 in 5, 71309 in 1 and 71346 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       4 |   103 | 3,347 | 0.75 |
| Warrior |       4 |   101 | 3,645 | 0.67 |

8 reports from 2026-11-22 to 2026-12-11, with their fights: 1wfJvD7X4CA8znxH 1-2; Ata3v7KVMhW2dqNC 1-2;
H3PBcWNzjfC6KY7M 1; HFryNQ64a7JxbGDq 1, 3-4; Q4P6yFhKgkmBJ7w1 3-4; bMdnGj98xfv2qD6P 1-9; d9L1j4GRKy8QqmPF 2-4, 6-8;
yfndzbwVvX1C3xgp 1-8.

## High Elf's Recurve (item 284050, spell 1314888): 1.1, observed

273 procs on 6,080 rolling hits, 7 wearers, 7 runs, in the ranged slot: all hits 1.078 [0.961, 1.214].

- Observed: the lone Auto Shots and the specials agree, but the interval is wider than 10% of the rate.
- Classes: every wearer is a hunter.
- Lone Auto Shots: 1.106 [1.059, 1.178], 132 procs on 2,864 lone units, 7 wearers.
- Specials: 1.087 [0.690, 1.425], 75 procs on 1,656 lone units, 7 wearers.
- Direct: window [-3, 100] ms, median 20 ms, 98th percentile 34 ms, 205 isolated hits.
- Swapped stretches: dropping them (8.5 active minutes, 2% of hits, in 1 run) moved the read from 1.055 to 1.078.
- Game build: 1.60.1.70938 in 2 reports, 71037 in 2, 71037 or 71091 in 1 and 71139 in 2.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Hunter |       7 |   273 | 6,080 | 1.08 |

7 reports from 2026-11-16 to 2026-12-02, with their fights: 3Nwp2MvmkjHhA1JT 1-3; 46awKGMCZbqxVmJL 1-9;
6TdrFzWyRB7J8fNt 1-17; D8CvW3y2QAxj1zf6 1-12; r4NZ7Pgtfp9B1FJT 4-15; wKM4HhymVFQBt69X 1-2; yLPAnRjh16BpmQHf 1-9.
