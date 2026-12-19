# EV-0299: Proc rate of Amalgamation Splitter

- Claim: Amalgamation Splitter 280207 procs Split 1308463 at 2.25 PPM, measured, a seal hit rolls it again, and Split deals triple damage from the front.
- Later count: the rate, §Count of the 2026-12-12 to 2026-12-19 reports
- Sources: Warcraft Logs (forever.warcraftlogs.com) `Gt2cZBNAwHQWa8RY` fight 2 (Kirith the Damned, 43 minutes on
  Servant of Allistarj) and the raid report `c3Av1pRwFD7T92rX` (zone 3003, 56 fights). Each report has one
  wearer, a protection paladin with a shield.
- Game build: 1.60.1.71346, after the 2026-12-11 hotfix push. Relog not recorded (other players' reports).
- Date: 2026-12-12 12:22 UTC to 2026-12-14 11:02 UTC
- Pull request: #1570

No rate in game files. The Split spell reads 101 in its `ProcChance` column and has no `SpellProcsPerMinuteID`.

## Method

1. Take every event with the wearer as source.
2. Count each `applydebuff` and `refreshdebuff` of Split (1308463) as one proc. Count each Split `damage` event that is
   not a tick as one proc too. It is a missed or immune application.
3. Count the rolling hits: each landed white swing, Holy Strike, Windfury Totem hit and Seal of Fury or Seal of
   Righteousness hit. Landed means a hit, crit, block or glancing outcome.
4. Keep killing blows and the procs beside them. The target of fight 2 logs overkill on every hit after its first 26 but
   never dies, and its procs land after those hits. In the raid report, leaving out its 16 killing blows moves the rate
   to 2.18.
5. Divide the procs by the rolling hits for the chance per hit.
6. Multiply that chance by 60 / 2.0 for the PPM, since the sword's base speed is 2.0 s.
7. Take the interval as an exact Poisson interval on the procs, since there are fewer than 5 wearers.
8. For the lone check, take each landed white swing with no other wearer damage or cast within 300 ms. Leave out ticks
   and Fiery Weapon, Retribution Aura and Light's Fury events there. Count the white swings with a seal hit within 60 ms
   after them as a second group.

The script is `split_rate.py` in `requests/forever-splitter-1214` in the log parser's folder. It reads both wearer
streams from the log store.

## The two reports

| Report             | Procs | White | Holy Strike | Windfury Totem | Seal hits | Chance per hit |  PPM | 95% interval |
| ------------------ | ----: | ----: | ----------: | -------------: | --------: | -------------: | ---: | -----------: |
| `Gt2cZBNAwHQWa8RY` |   155 | 1,553 |         215 |              0 |       672 |          6.35% | 1.91 | 1.62 to 2.23 |
| `c3Av1pRwFD7T92rX` |   335 | 1,856 |         492 |            227 |     2,060 |          7.23% | 2.17 | 1.94 to 2.41 |

In the raid report, 18 of the procs are missed or immune applications.

| Lone unit                   | `Gt2cZBNAwHQWa8RY` | `c3Av1pRwFD7T92rX` |
| --------------------------- | -----------------: | -----------------: |
| White swing alone           |     46 / 621, 7.4% |           0 / 7, - |
| White swing with a seal hit |    31 / 243, 12.8% |    43 / 324, 13.3% |
| Holy Strike alone           |       4 / 88, 4.5% |       2 / 52, 3.8% |

## Findings

- A white swing with a seal hit procs 13.1% of the time (74 / 567). Two rolls at the two reports' chance per hit
  together, 6.93% (490 procs on 7,075 hits), give 13.4%. So the seal hit rolls the proc a second time, as on Flurry Axe
  (EV-0120).
- Without the seal hits as rolls, the two reports read 2.63 and 3.90 PPM and disagree. With them, they read 1.91 and
  2.17.
- Lone Holy Strikes read about 4% on 6 procs, too few to compare with the white swings.
- In the raid report, 1,003 of Split's 1,142 ticks deal 40 to 42 before resistances, three times its 14. The wearer
  tanked, so it stood in front of its targets. The other report's target takes 1 damage from every hit after its
  first five Split ticks of 42.

## Count of the 2026-12-12 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), every wearer the report index holds, one run in each of 96
  reports of zones 3000 to 3006. 36 repeat a run another report holds, so 60 runs count, listed below
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. 55 of the 60 runs come from 2026-12-16 on,
  after the 16 December class tuning (push 115073). The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-12-12 to 2026-12-19
- Pull request: #1712

The count is EV-0293 §Method on `analyze.py` version 23. It ends a wearer's run at the first fight whose gear holds
the sword in the other hand. Three warriors move it between hands within one report, in 4 of the 60 runs.

The scripts and results are in `requests/forever-amalgamation-splitter-1219` in the log parser's folder.
`all_classes.py` counts every class, and `summarize.py` reads the results.

Direct: window [-11, 100] ms.

| Rate                      |   PPM | 95% interval | Procs | Hits or lone units | Wearers |
| ------------------------- | ----: | -----------: | ----: | -----------------: | ------: |
| All hits                  | 2.234 | 2.168, 2.291 | 6,885 |             92,478 |      44 |
| All hits without paladins | 2.238 | 2.165, 2.309 | 4,482 |             60,072 |      33 |
| One-hand white            | 2.138 | 2.021, 2.236 |   949 |             13,316 |      36 |
| Specials                  | 2.154 | 2.037, 2.265 | 1,026 |             14,287 |      26 |
| Dual-wield white          | 2.116 | 1.925, 2.398 |   321 |              4,552 |       8 |

| Class   | Wearers | Procs |  PPM |
| ------- | ------: | ----: | ---: |
| Warrior |      32 | 4,358 | 2.23 |
| Paladin |      11 | 2,403 | 2.22 |
| Rogue   |       1 |   124 | 2.47 |

- Rate: all hits read 2.234, which rounds to 2.25.
- Measured: the lone one-hand white and specials rates read about 4% under all hits, and their intervals overlap the
  all-hits interval. Wearers of three classes give the rate, and its interval lies within 3% of it.
- Class tuning: the reports before 2026-12-16 read 2.17 (325 procs, 4 wearers), the later ones 2.24 [2.17, 2.29]
  (6,560 procs, 43 wearers).
- Rogue: the one rogue wears the sword in the off hand. The count tells its swings from the main hand's by timing and
  damage.

Reports: 1DprYFdVbXCPHK6W; 2b1RKNMXH4nQckVz; 2nKqXYfQ7DGFJPyT; 2wbMJRngyzWA7tXL; 4PZfpDLy9GJ7MvxC; 7WBG98TFLg4yaCMf; 7dMtfwPg3xAc2JCF; 83zVtTr29QZJpXjx; 8dRNkK47pgqLXVBC; 9kNG1QfXv6rCcVj4; AvxtNjW9PQg3BDJr; DghXLbWNtJdkv2V9; FdVgBPctn7RkpGMW; FvwDrLjpAbRhKkW1; Fx1fqJBTPbM4N3Az; Gg9X4CZNHdPytwfv; Gt2cZBNAwHQWa8RY; H9QPX1WqGyj8BcVJ; JGVM17N9ZX6KmqRf; KbyAqTv1RPWLNxzV; LJqaxDWcHbZfmrVh; MWvdy8JDkLxGVaCm; NYQADjpr1kh7PBa6; NZFHbwhRMkV2TKfA; PFhapHT7JNQtgmr9; PfjXBwcAqn3YkvCJ; T3cWjqzMaYmQbw81; W38HRg1AFn2zh6GJ; WMfgmy2RYqNP1hnk; XGhfQF6b8Kq1V2zk; XP7pf9zWwYqnghQr; XPLYnz7rwFA8HxNp; YcDTLv6HgmphBtk9; Yck4mTbHja9BQyKx; YrRTkQAK4MH18nCy; a81jgQXPNb6d7Ym9; ayZ6QmkcHNVxw1Kb; b4ftz9pgamc3wBDR; c3Av1pRwFD7T92rX; cDJK47Y1Pmtk68rN; cFMRxLkYZWTBg9Nb; dMtb4jNqVnf3zraT; gmdJFbj2TZayLKwP; hCxPrZMB6paWnw4f; hk49fm67KaA8H2MG; hvM136ZzQxqn9BwX; jTG3zPYV1Cwka7Zd; jWNyYbFRxakKGqTP; n7vfmMqL4rZybpg2; npFZyVtTMX2Rv9kr; npJa6ZBGx7qfdDKt; pzFXMqtgvhZAdQ2P; q2TB3CQv1LxVmNnM; qHgWQaXrYmcpBMFd; qjXvBP3zkKbpZ9Cw; rzbBHTpRD1Yn8v2J; vPq4xFbaTjz6Nk8t; xbN23q1D8TtzLnWm; xdgyZB7HaFqJX3LY; zd1XvCFahLRTgt2H.
