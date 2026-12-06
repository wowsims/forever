# EV-0249: Conviction's crit misses Hammer of Wrath, Judgement of Righteousness and Judgement of Fury

- Claim: Conviction (20117) adds no crit to Hammer of Wrath, Judgement of Righteousness or Judgement of Fury, the
  paladin's ranged-defense attacks, at any rank. Holy Strike, Seal of Command and Judgement of Command do get it.
  Reported as https://github.com/ClassicWoWCommunity/forever-bugs/issues/643.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 14,219 reports from 2026-11-25 to 2026-12-02 where a
  paladin deals damage with one of the three spells (US 7,019, EU 6,529, KR 567, CN 87, TW 17); all fights
- Game build: 1.60.1.71091 and 1.60.1.71139 by event time against the time each region's CDN first listed each build;
  the hotfix each player ran is not recorded
- Date: 2026-11-25 00:00 to 2026-12-02 16:29 UTC
- Pull request: #1349

## Method

Count every damage event of:

- Hammer of Wrath (24239, 24274, 24275).
- Judgement of Righteousness (20187, 20280 to 20286).
- Judgement of Fury (20183, 20411 to 20414, 1311650, 1311655).
- Judgement of Command (20425, 20467, 20961 to 20968).

Count the same player's Holy Strike and Seal of Command (20424) hits in the same report as well. A landed hit is a
normal hit or a crit. Each spell's crit rate is set against a reference crit rate. The reference is that of the player's
own Holy Strike and Seal of Command hits in that report. It is weighted by the player's hits with the spell. A
player-report counts when it has at least 30 landed reference hits. The Conviction rank comes from the talents in the
report's gear snapshots, and a player-report showing two ranks is left out. A stretch of play logged in two reports
counts once.

The gap is the reference crit rate minus the spell's crit rate, in points.

| Conviction | Spell                               | Characters | Landed hits |   Crit | Reference crit |   Gap |
| ---------- | ----------------------------------- | ---------: | ----------: | -----: | -------------: | ----: |
| 0/3        | Hammer of Wrath                     |      1,056 |      11,119 |  7.46% |          7.27% | -0.19 |
| 0/3        | Judgement of Righteousness and Fury |      2,770 |     593,234 |  7.17% |          6.90% | -0.27 |
| 0/3        | Judgement of Command                |         64 |       5,160 |  7.34% |          6.94% | -0.41 |
| 1/3        | Hammer of Wrath                     |        121 |       1,221 |  6.55% |          9.15% |  2.60 |
| 1/3        | Judgement of Righteousness and Fury |        228 |      45,805 |  7.51% |          8.80% |  1.29 |
| 1/3        | Judgement of Command                |         27 |       2,362 |  8.00% |          7.26% | -0.74 |
| 2/3        | Hammer of Wrath                     |        133 |       1,599 |  7.50% |         12.01% |  4.51 |
| 2/3        | Judgement of Righteousness and Fury |        318 |      66,774 |  7.34% |         11.03% |  3.69 |
| 2/3        | Judgement of Command                |         49 |       6,156 | 10.82% |         10.74% | -0.08 |
| 3/3        | Hammer of Wrath                     |      7,720 |     451,660 | 10.96% |         16.47% |  5.50 |
| 3/3        | Judgement of Righteousness and Fury |      9,857 |   1,833,452 |  8.44% |         13.94% |  5.50 |
| 3/3        | Judgement of Command                |      5,751 |     954,461 | 16.46% |         16.24% | -0.22 |

At 3/3 the gap holds on every day of the count:

- Hammer of Wrath: 5.2 to 5.8.
- Judgement of Righteousness and Fury: 5.3 to 5.6.

Judgement of Command shows no gap on any day: -0.4 to 0.
