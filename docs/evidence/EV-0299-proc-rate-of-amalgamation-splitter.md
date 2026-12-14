# EV-0299: Proc rate of Amalgamation Splitter

- Claim: Amalgamation Splitter 280207 casts Split 1308463 at about 2.1 PPM, observed on two paladin wearers, with a Seal of Fury hit rolling it a second time after its white swing, and Split deals 3 times its damage from the front.
- Sources: Warcraft Logs (forever.warcraftlogs.com) `Gt2cZBNAwHQWa8RY` fight 2 (named Kirith the Damned, 43 minutes
  of hits on Servant of Allistarj) and the raid report `c3Av1pRwFD7T92rX` (zone 3003, 56 fights). Each report has one
  wearer, a protection paladin with a shield.
- Game build: 1.60.1.71346, after the 2026-12-11 hotfix push. Relog not recorded (other players' reports).
- Date: 2026-12-12 12:22 UTC to 2026-12-14 11:02 UTC
- Pull request: #1570

No rate in game files. The Split spell reads 101 in its `ProcChance` column and has no `SpellProcsPerMinuteID`.

## Method

1. Take every event with the wearer as source.
2. Count each `applydebuff` and `refreshdebuff` of Split (1308463) as one proc. Count each Split `damage` event that is
   not a tick as one proc too: it is a missed or immune application.
3. Count the rolling hits: each landed white swing, Holy Strike, Windfury Totem hit and Seal of Fury or Seal of
   Righteousness hit. Landed means a hit, crit, block or glancing outcome.
4. Keep killing blows and the procs beside them. The target of fight 2 logs overkill on every hit but never dies, and
   its procs land after those hits. In the raid report, leaving out its 16 killing blows leaves the rate at 2.17.
5. Divide the procs by the rolling hits for the chance per hit.
6. Multiply that chance by 60 / 2.0 for the PPM, since the sword's base speed is 2.0 s.
7. Take the interval as an exact Poisson interval on the procs, since there are fewer than 5 wearers.
8. For the lone check, take the landed white swings with no other damage or cast event of the wearer within 300 ms,
   ticks left out. Ignore Fiery Weapon, Retribution Aura and Light's Fury events there. Count the white swings with a
   seal hit within 60 ms after them as a second group.

The script is `split_rate.py` in `requests/forever-splitter-1214` in the log parser's folder. It reads both wearer
streams from the log store.

## Rate

| Report             | Procs | White | Holy Strike | Windfury Totem | Seal hits | Chance per hit |  PPM | 95% interval |
| ------------------ | ----: | ----: | ----------: | -------------: | --------: | -------------: | ---: | -----------: |
| `Gt2cZBNAwHQWa8RY` |   155 | 1,553 |         215 |              0 |       672 |          6.35% | 1.91 | 1.62 to 2.23 |
| `c3Av1pRwFD7T92rX` |   335 | 1,856 |         492 |            227 |     2,060 |          7.23% | 2.17 | 1.94 to 2.41 |
| Both               |   490 | 3,409 |         707 |            227 |     2,732 |          6.93% | 2.08 | 1.90 to 2.27 |

In the raid report, 18 of the procs are missed or immune applications.

| Lone unit                   | `Gt2cZBNAwHQWa8RY` | `c3Av1pRwFD7T92rX` |
| --------------------------- | -----------------: | -----------------: |
| White swing alone           |     46 / 621, 7.4% |           0 / 7, - |
| White swing with a seal hit |    31 / 243, 12.8% |    43 / 324, 13.3% |
| Holy Strike alone           |       4 / 88, 4.5% |       2 / 52, 3.8% |

## Findings

- A white swing with a seal hit procs 13.1% of the time (74 / 567). Two rolls at the all-hits chance give 13.4%, so the
  seal hit rolls the proc a second time, as on Flurry Axe (EV-0120).
- Without the seal hits as rolls, the two reports read 2.63 and 3.90 PPM and disagree. With them, they read 1.91 and
  2.17.
- Lone white swings read 2.22 PPM [1.63, 2.96] on 46 procs, under the 50 a lone check needs. Its interval overlaps the
  all-hits interval.
- Lone Holy Strikes read about 4% on 6 procs, too few to compare with the white swings.
- In the raid report, 1,003 of Split's 1,142 ticks deal 40 to 42 before resistances, three times its 14. The wearer
  tanked, so it stood in front of its targets. The other report's target takes 1 damage from every hit after its
  first five Split ticks of 42.
- Both wearers are paladins, so the rate stays observed. Lone white swings of one-hand wearers of another class, with
  50 or more procs, would check it.
