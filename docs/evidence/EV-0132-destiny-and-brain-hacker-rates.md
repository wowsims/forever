# EV-0132: Destiny's and Brain Hacker's proc rates

- Claim: Destiny (647, +200 Strength from 17152) procs once a minute and Brain Hacker (1263, 17148) 0.95 times a
  minute, each priced on the weapon base speed of each hit that rolls it; Destiny's chance per white swing does
  not fall with haste.
- Sources: Warcraft Logs, the fights from the first combatant info listing the weapon on the wearer to the last.
  Destiny: 1ZyhaVDdFtTYWMcC fights 10 to 12; xbJBZj14NWCXrhAm fights 5 to 12; VLz78BfZyWa3Cxr2 fights 1 to 9;
  vZqVmLYQa6jwP3A9 fights 2 to 16 and 18 to 21; Qb1yWxa8vHCGL7Yr fights 12 to 15; nX1qbatTzGZ3CAwB fights 1 and 3 to 7;
  zFXxNAn69HBGRaqg fights 1 to 10 (two wearers).
- Game build: 1.60.1.70938; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-16
- Pull request: #1059
- Later count: Brain Hacker, §Count of the 2026-11-06 to 2026-11-21 reports
- Later count: Destiny, §Count of the 2026-11-24 to 2026-12-14 reports

## Method

Count §Destiny's chance against haste this way. A proc is an application or refresh of Destiny's 17152 on the wearer. A
hit is a landed, non-periodic damage event of the wearer with melee defense. A hit covers these:

- White swings.
- Melee abilities.
- Melee hits logged under a spell id the wearer logs no cast of:
    - Execute's 20647
    - Judgement of Command
    - Seal of Righteousness
    - Sweeping Strikes' 26654
    - Windfury Totem hits

Take the rate per minute as the chance per hit times 60 over the weapon's base speed of 3.6 s. So haste raises procs a
minute without moving it.

Credit each proc to a hit by log order. Destiny's buff logs just before the damage of the hit that rolled it. 497 of 654
credited procs land 0 to 1 ms before, and the rest within 20 ms. Give a buff to the first hit within 20 ms after it.
Otherwise give it to the last hit within 20 ms before it (8 procs). 16 procs found no hit.

## Destiny

- Count: §Count of the 2026-11-24 to 2026-12-14 reports
- Rate: 1 PPM, measured

All hits read 1.000 [0.998, 1.003]: 982,477 procs on 16,367,166.5 rolling hits, 6,292 wearers, 15,557 runs, in the main
hand. The rate is all hits, which the one-hand white rate agrees with. It is measured: wearers of three classes give it,
and its interval lies within 0.3% of it. The procs run from 2026-11-24 to 2026-12-14. The class rows below sum to
982,476, one proc short of the total, which does not move the read.

- One-hand white: 0.990 [0.982, 0.999], 51,059 procs on 859,206 lone units, 6,216 wearers. It overlaps all hits by
  0.001, the thinnest pass of the count.
- Specials: 0.987 [0.979, 0.995], 56,242 procs on 950,083 lone units, 6,210 wearers, just under the all-hits interval.
- One-hand white without paladins: 0.975 [0.962, 0.989], 21,853 procs on 373,469 lone units, 1,540 wearers, nearly all
  warriors. It reads under the warriors' all hits, 0.998 [0.993, 1.003]. The cause is not settled.
- Paladins' lone units: one-hand white 1.002 [0.991, 1.014], 29,206 procs on 485,737 lone units, 4,676 wearers. Specials
  0.985 [0.976, 0.994], 44,918 procs on 760,351 lone units.
- Two-roll abilities, priced as one roll: 0.969, 5 procs on 86 lone units.
- Direct: window [-20, 100] ms, median 0 ms, 98th percentile 0 ms, 40,587 isolated hits.
- Paladins: in, since their read is not apart. Paladins alone read 1.001 [0.999, 1.004], 733,169 procs on 12,203,351
  hits. The other classes read 0.998 [0.993, 1.002], 249,307 procs on 4,163,815.5 hits.
- Swapped stretches: dropping them (5,820 active minutes, 1.6% of hits, in 509 runs) moved the read from 0.985 to 1.000.
- Dates: before 2026-11-25 01:15 UTC, 14 warriors read 1.012 [0.960, 1.069], against 1.000 after it. The reads by game
  build overlap: 0.999 [0.992, 1.005] up to 2026-12-05 00:57 UTC, 0.996 [0.989, 1.003] up to 2026-12-09 00:58 UTC and
  1.001 [0.999, 1.004] after.

| Class        | Wearers |   Procs |        Hits |   PPM |
| ------------ | ------: | ------: | ----------: | ----: |
| Paladin      |   4,739 | 733,169 |  12,203,351 | 1.001 |
| Warrior      |   1,549 | 249,051 | 4,159,180.5 | 0.998 |
| Hunter       |       1 |     254 |       4,623 | 0.916 |
| Not recorded |       3 |       2 |          12 | 2.778 |

Reports and fights, the 10 of 12,754 reports with the most procs: YFkDQLjn13b8vyfr 1-3, 9-12, 14, 16, 26, 31-35, 37,
40-42, 45, 47-54, 56-73, 75-76, 79, 86, 88, 91, 93, 109, 122-124, 130, 144, 157, 160; 6NcA2qF3TmwDn4XZ 1-14, 16, 18-30,
32-48, 50, 52; DYChGP9JdzaFR43b 1, 3-8, 10-14, 16-18, 20-38, 40, 42-50, 52-56; RxAjK4HG9MYQPFrm 1-12, 14-20, 22-42,
44-46; 8RMPaWjdcAGX6yk3 1-23, 25-26, 29, 31-34, 36-43, 45-51, 53-54, 57-59; pqD97mRAax8TnMkr 4-5, 7-13, 15-16, 18-49,
51-70, 72-85; k3b7196CNdzXqhrY 1, 5-6, 8-52, 54-73, 75-95, 97-110; twc1kMFWvy2j8bTn 1, 3-20; Jgqm63kHGTD7nQjt 1-2, 5-9,
11-35, 38-43; hVaNf9Q4ZcMxBKtm 1-9, 11-14, 20-21, 26, 28-30, 34, 36-37, 39, 41, 44, 47-48, 54-55, 63, 65-66, 68-75, 77.

## Destiny's chance against haste

The chance per white swing shows no clear fall with haste. The rate is priced on the base speed, as every weapon rate
is. Bin each landed white swing by the base speed over the time since the previous swing. Take only swings 0.5 to 1.1
times the base apart:

| Haste        | White swings | Procs | Chance | 95%         |
| ------------ | ------------ | ----- | ------ | ----------- |
| below 1.05   | 1342         | 99    | 7.38%  | 6.1 to 8.9  |
| 1.05 to 1.15 | 745          | 49    | 6.58%  | 5.0 to 8.6  |
| 1.15 to 1.30 | 347          | 24    | 6.92%  | 4.7 to 10.1 |
| 1.30 and up  | 350          | 24    | 6.86%  | 4.7 to 10.0 |

A rate on the base speed (1.17 PPM, log-likelihood -709.0) fits these swings slightly better than one on the hasted
interval (1.29 PPM, -710.4).

## Brain Hacker

- Count: §Count of the 2026-11-06 to 2026-11-21 reports
- Rate: 0.95 PPM, measured

All hits read 0.93 [0.90, 0.96]: 990 procs on 18,309 rolling hits, 9 wearers, 12 runs, in the main hand. The rate is all
hits, which the one-hand white rate agrees with. The specials stay under 50 procs.

- One-hand white: 0.95 [0.88, 1.04], 251 procs on 4,540 lone units, 9 wearers.
- Specials: 8.57, 1 proc on 2 lone units, 1 wearer.
- Two-roll abilities, priced as one roll: 2.45, 4 procs on 28 lone units.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 200 isolated hits.
- Paladin check, which sets no rate: lone white swings 0.65, 10 procs on 262 lone units, 3 wearers.

Dropping the swapped stretches (27 active minutes, 9% of hits, in 2 runs) moved the read from 0.84 to 0.93. Split by
report date, the reports before 2026-11-18 read 0.98 (289 procs), and the reports from 2026-11-18 to push 114313 read
0.91 (701 procs). The reports run from 2026-11-16 to 2026-11-20.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Shaman  |       8 |   957 | 17,771 | 0.92 |
| Warrior |       1 |    33 |    538 | 1.05 |

Reports and fights: 1Tf47h2MvyczZbVK 3, 5, 7, 10-11, 13-20, 22-29, 31-33; 97HMYjdamngzW61A 1-6; CN68qfBaY3MLXkGP 1-2;
CqPk8KgFWYTMnw3D 1-4, 6-9, 11-12; FHA7TKpb3ncBqgMC 2-5; JjYkyzampgwCVPNr 1-6; jKdvhBa6WmJ1zq4D 1; KcLtDQRdjbrxyqXJ 3-5;
pQxYvP8khVb7ZMwB 1-3; tNjpX1d9L4A8CJBw 2, 4; vQfM3qZDHdmnJTpV 1-2; xm4JpaRkNncvP7dw 1-14.

## Count of the 2026-11-06 to 2026-11-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for its weapon; 12 reports in all
- Game build: by report date, 1.60.1.70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC and 71037 from
  2026-11-20 18:23 UTC; no report starts after hotfix push 114313 (2026-11-20 23:47 UTC). The sim's database is
  1.60.1.71037, push 114326; the hotfix each player ran is not recorded
- Date: 2026-11-16 to 2026-11-20
- Pull request: #1156

Run EV-0153 §Count of the 2026-11-06 to 2026-11-21 reports on Brain Hacker. On Brain Hacker every class past the first
is one wearer.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), every report from 2026-11-24 01:00 UTC on that shows a wearer of
  Destiny; 12,754 reports in all, and Destiny's section lists the 10 with the most procs
- Game build: 1.60.1.71037 to 1.60.1.71346 by report date (71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25
  02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC, 71346 from
  2026-12-09 00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-24 to 2026-12-14
- Pull request: #1573

Run EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports on Destiny.
