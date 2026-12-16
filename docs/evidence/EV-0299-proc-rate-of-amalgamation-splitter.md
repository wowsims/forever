# EV-0299: Proc rate of Amalgamation Splitter

- Claim: Amalgamation Splitter 280207 procs Split 1308463 at 2.25 PPM, observed, a seal hit rolls it again, and Split deals triple damage from the front.
- Later count: the rate, §Count of the 2026-12-09 to 2026-12-16 reports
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

## Count of the 2026-12-09 to 2026-12-16 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the wearers EV-0293 takes: 6 reports, five of raid zones 3001 to
  3003 and `Gt2cZBNAwHQWa8RY` of zone 3000, listed below
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix
  each player ran is not recorded. The window spans the 16 December class tuning (push 115073), split below
- Date: 2026-12-12 to 2026-12-16
- Pull request: pending

The count is EV-0293 §Method.

874 procs on 11,535 rolling hits, 5 wearers, 6 runs: all hits 2.273 [2.112, 2.339], which rounds to 2.25. Observed:
836 of the procs, 96%, come from 3 paladins. The 2 warriors read 2.33 (38 procs on 489 hits), too few to check the
rate. One-hand white 1.24 [0.48, 1.71], 6 procs on 145 lone units. Specials 2.23 [2.01, 4.29], 16 procs on 215 lone
units, 2 wearers. Both are under the 50 procs a lone check needs. Direct: window [-11, 100] ms. The reports before
2026-12-16 read 2.17 (325 procs, 5 runs), the later one 2.34 (549 procs, 1 run).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Paladin |       3 |   836 | 11,046 |
| Warrior |       2 |    38 |    489 |

Reports: 4PZfpDLy9GJ7MvxC; FvwDrLjpAbRhKkW1; Gt2cZBNAwHQWa8RY; c3Av1pRwFD7T92rX; cDJK47Y1Pmtk68rN; hCxPrZMB6paWnw4f.
