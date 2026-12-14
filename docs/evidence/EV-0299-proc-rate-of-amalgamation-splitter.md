# EV-0299: Proc rate of Amalgamation Splitter

- Claim: Amalgamation Splitter 280207 casts Split 1308463 at about 2 PPM, observed on two paladin wearers, and every landed main-hand hit, Windfury Totem hit and seal hit rolls it.
- Sources: Warcraft Logs (forever.warcraftlogs.com) `Gt2cZBNAwHQWa8RY` fight 2 (Servant of Allistarj, 43 minutes)
  and the raid report `c3Av1pRwFD7T92rX` (zone 3003, 56 fights). Each report has one wearer, a protection paladin
  with a shield.
- Game build: 1.60.1.71346. Both reports ran after the 2026-12-11 hotfix push. The reports are other players', so the
  hotfix each player ran is not recorded.
- Date: 2026-12-12 12:22 UTC to 2026-12-14 12:01 UTC
- Pull request: #1570

No rate in game files. The Split spell reads 101 in its `ProcChance` column and has no `SpellProcsPerMinuteID`.

## Method

1. Take every event with the wearer as source.
2. Count each `applydebuff` and `refreshdebuff` of Split (1308463) as one proc.
3. Count the rolling hits: each landed white swing, Holy Strike, Windfury Totem hit and Seal of Fury or Seal of
   Righteousness hit. Landed means a hit, crit, block or glancing outcome.
4. Divide the procs by the rolling hits for the chance per hit.
5. Multiply that chance by 60 / 2.0 for the PPM, since the sword's base speed is 2.0 s.
6. For the lone check, take the landed white swings with no other event of the wearer within 300 ms. Ignore Fiery
   Weapon, Retribution Aura and Light's Fury events there. Count the white swings with a Seal of Fury hit within 60 ms
   after them as a second group.

The script is `split_rate.py` in `requests/forever-splitter-1214` in the log parser's folder. It reads both wearer
streams from the log store.

## Rate

| Report             | Procs | White | Holy Strike | Windfury Totem | Seal hits | Chance per hit |  PPM | 95% interval |
| ------------------ | ----: | ----: | ----------: | -------------: | --------: | -------------: | ---: | -----------: |
| `Gt2cZBNAwHQWa8RY` |   155 | 1,553 |         215 |              0 |       672 |          6.35% | 1.91 | 1.62 to 2.20 |
| `c3Av1pRwFD7T92rX` |   317 | 1,856 |         492 |            227 |     2,060 |          6.84% | 2.05 | 1.83 to 2.27 |
| Both               |   472 | 3,409 |         707 |            227 |     2,732 |          6.67% | 2.00 | 1.83 to 2.18 |

The intervals are binomial over hits, since two wearers are too few for a bootstrap over wearers.

| Lone unit                           | `Gt2cZBNAwHQWa8RY` | `c3Av1pRwFD7T92rX` |
| ----------------------------------- | -----------------: | -----------------: |
| White swing alone                   |     46 / 621, 7.4% |           0 / 7, - |
| White swing with a Seal of Fury hit |    31 / 243, 12.8% |    40 / 324, 12.3% |
| Holy Strike alone                   |       4 / 88, 4.5% |       2 / 52, 3.8% |

## Findings

- A Seal of Fury hit rolls the proc as a second roll after its white swing. A white swing with a Seal of Fury hit
  procs about twice as often as a lone white swing.
- Without the seal hits as rolls, the two reports read 2.63 and 3.69 PPM and disagree. With them, both read 2.0.
- A lone white swing reads 2.2 PPM on 46 procs. That is under the 50 procs a lone check needs, but it falls inside
  the interval.
- Lone Holy Strikes read about 4% on 6 procs, too few to compare with the white swings.
- In the raid report, 1,003 of Split's 1,160 ticks deal 40 to 42 before resistances, three times its 14. The wearer
  tanked, so it stood in front of its targets. The other report's target takes 1 damage from every hit after its
  first five Split ticks of 42.
- Both wearers are paladins with one weapon, so the rate stays observed. A wearer of another class, or a dual
  wielder, would check it.
