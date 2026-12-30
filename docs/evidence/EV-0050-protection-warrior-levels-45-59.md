# EV-0050: Protection warrior levels 45 to 59, threat, Enrage, Rock on Stick, rage and damage shields

- Claim: Shield Slam Ranks 2 to 4, Cleave Ranks 3 to 5 and Heroic Strike Rank 8 carry their own flat threat, Enrage
  rolls 25% on non-physical spell hits taken from others (EV-0345), Rock on Stick procs 1.85 times a minute, damage
  taken rage holds near 38% through attacker level 59, and Razorsteel Shoulders' shield and Thorns reflect almost
  nothing on a block that takes the whole hit.
- Sources: combat logs, ThreatLog and StatLedger of one protection warrior at levels 45 to 59; each later count gives
  its own
- Game build: 1.60.1.70862 to 1.60.1.70938; each later count gives its own
- Date: 2026-11-09 to 2026-11-13 per the pull request; the override rows read 2026-11-14; each later count gives its own
- Pull request: #1008; Heroic Strike Rank 8's reading is #1236 and #1254; each later count gives its own
- Later count: Cleave Rank 3, §Count of the 2026-11-17 to 2026-11-20 logs
- Later count: Shield Slam Rank 4 and Cleave Rank 5, §Count of the 2026-11-24 to 2026-11-26 logs
- Later count: Shield Slam Ranks 2 and 3 and Cleave Rank 4, §Count of the 2026-11-21 to 2026-12-02 logs

## Flat threat

- Count: §Count of the 2026-11-17 to 2026-11-20 logs
- Count: §Count of the 2026-11-24 to 2026-11-26 logs
- Count: §Count of the 2026-11-21 to 2026-12-02 logs

The ThreatLog reads each Shield Slam rank as its damage plus its own flat. The flat is added once on a crit. Each Cleave
rank is a flat split over the targets it lands on.

| Spell                        | Measured                                                                               |
| ---------------------------- | -------------------------------------------------------------------------------------- |
| Shield Slam Rank 1 (23922)   | 178.1 [177.8, 178.4], n 134                                                            |
| Heroic Strike Rank 8 (11567) | 145: levels 58 and 59, whole-point flat 313 on 9 of 15 windows; level 60, 145.07 (n 7) |

The flats 178, 203 and 229 are not 4.45 a level, and 62 and 80 are not 1.5 a level. So no rank's flat follows from the
ones below it.

Heroic Strike Rank 8 makes its damage plus 145 threat, times the stance, where Rank 4's 2.5 a spell level would
give 140. Its windows come from levels 58 (1.60.1.70888, 16 windows) and 59 (1.60.1.70938, one), in Defensive Stance
with Defiance, and from level 60. For level 60, §Count of the 2026-11-24 to 2026-11-26 logs gives the builds.

A window is the threat the warrior's threat log gained over one landed Heroic Strike Rank 8 hit. Match the hit by its
label, on a mob the warrior was engaged with. Take every other term in the window as a rule already measured, each event
rounded to the nearest whole point:

- White swings, item procs and Rend damage: times the stance.
- Bloodrage ticks, Revenge, Thunder Clap, Shield Slam, Heroic Strike Rank 5 and Sunder Armor (EV-0211).

Leave out windows with a term no rule covers, such as Taunt, a stance swap, Execute or Whirlwind. Leave out the first
window of a pull too. Take what is left as the strike's own whole-point threat y. Take the flat that y implies as F = y
/ 2.16 − damage.

At levels 58 and 59, 17 windows are kept. 15 of them lie within 10 of the median of F, 144.72 (mean 143.34 [141.86,
144.82]). The table reads those 15 windows:

| Flat | round(2.16 x (damage + flat)), exact | Within 1 | round(2.16 x damage) + round(2.16 x flat), exact | Within 1 |
| ---- | ------------------------------------ | -------- | ------------------------------------------------ | -------- |
| 139  | 0                                    | 2        | 2                                                | 2        |
| 140  | 0                                    | 0        | 0                                                | 0        |
| 142  | 1                                    | 1        | 1                                                | 1        |
| 145  | 6                                    | 11       | 9                                                | 11       |
| 146  | 0                                    | 0        | 0                                                | 2        |

Every other flat from 136 to 150 matches no window exactly.

The whole-point flat, y − round(2.16 x damage), reads:

- 313 on 9 windows.
- 314 on 2 windows.
- 307 on 1 window.
- 300 on 2 windows.
- 295 on 1 window.

round(2.16 x 145) is 313, and 140 would read 302, which no window does.

The 16 windows on a single mob read the same way. Their median is 144.71, and 145 is exact on 5 by the first form and
8 by the second. Of them, 14 lie within 10 of the median.

At level 60, 7 windows read 145.07 [144.91, 145.80]. These windows may also hold other measured abilities. 145 is exact
on 3 by the first form and 4 by the second, 146 on 1 and 2, and 140 on none. Together, the 22 windows read 145 exact on
9 by the first form and 13 by the second, and 140 on none.

## Enrage

Ranks 1 to 5 proc on 3,439 of 11,773 swings taken (29.2%). They proc on 236 of 812 physical spell hits (29.1%) and on
268 of 1,087 non-physical spell hits (24.7% [22.2, 27.3]). They never proc on full blocks, avoided hits or ticks.
Resists, absorbs, Enrage already being up and the matching window do not explain the lower non-physical rate. Unresisted
hits alone read 24.9%. Windows of 100 to 250 ms read 25.0 to 25.2%. The game files state 30% for all of them.

## Rock on Stick

Rock to the Face procs 399 times on 4,980 landed main-hand hits without extra attacks or haste. That is 1.85 procs a
minute [1.68, 2.03] at 2.6 speed. White swings, specials and Sunder Armor casts roll it. Shield Slam (3 of 1,664),
Shield Bash and Thunder Clap do not.

## Damage-taken rage

Here k is 2.5 x (1 - A), as in EV-0048, read from rage using attackers' physical swings on landed damage:

| Attacker level | n   | k                    | Sim before |
| -------------- | --- | -------------------- | ---------- |
| 55             | 281 | 1.550 [1.545, 1.555] | 1.547      |
| 56             | 233 | 1.545 [1.539, 1.551] | 1.542      |
| 57             | 186 | 1.551 [1.547, 1.556] | 1.536      |
| 58             | 180 | 1.559 [1.550, 1.573] | 1.530      |
| 59             | 38  | 1.544 [1.536, 1.551] | 1.524      |

No log covers attackers at level 60 to 62. Their rows interpolate from 38%, with 60 at 38.5% in place of 39.3%.

## Damage shields

Razorsteel Shoulders' shield answered 15,042 of 15,069 hits and 3,835 of 3,840 partial blocks, and 34 of 5,281 full
blocks. Thorns answered 1 of 8,334 full blocks. Mithril Shield Spike and Scarlet Retribution fire on every block in
game, and both go through the block proc path.

## Count of the 2026-11-17 to 2026-11-20 logs

- Sources: combat logs, ThreatLog and StatLedger of one protection warrior at levels 42 to 47
- Game build: 1.60.1.70938 on 2026-11-17, 1.60.1.70959 from the 2026-11-18 09:07 login; hotfixes 114140 to 114286
  each taken at a login once pushed; no reading moves between them
- Date: 2026-11-17 to 2026-11-20
- Pull request: #1157

Run EV-0043's method per log as EV-0174 describes. Read Cleave as one flat per cast, split over the targets it lands on.

| Spell                 | Measured                                                                                                                                                                                                     |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Cleave Rank 3 (11608) | 62 a cast: one target landed, median 62.00 (n 9, party n 21), within 1 of 62 on 6 of 9 and 15 of 21 against 1 of 9 and 1 of 21 for 60; two landed, 61.59 a cast (n 137, party 191); flat from level 42 to 47 |

## Count of the 2026-11-24 to 2026-11-26 logs

- Sources: combat logs, ThreatLog and StatLedger of one protection warrior at level 60 in dungeon groups, Defiance 3
- Game build: 1.60.1.71091 on 2026-11-24 and 1.60.1.71139 from the 2026-11-25 18:17 login; the hotfix is not recorded;
  no reading moves between the two builds
- Date: 2026-11-24 to 2026-11-26
- Pull request: #1254

Run EV-0220's method. Take each flat as the window's own threat divided by 2.16, less the damage. Read Cleave's flat as
one flat a cast, split over the targets it lands on.

| Spell                      | Measured                                                                                                                                                                                                                                                                                                              |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Shield Slam Rank 4 (23925) | 254.28 [254.22, 254.35] (n 85, strict): 254.22 on 1.60.1.71091 (n 21), 254.31 on 71139 (n 64), 254.37 on crits (n 13); round(2.16 x damage) + round(2.16 x 254) exact on 57 of 85, 255 on 9; the flat holds from block value 62 to 67                                                                                 |
| Cleave Rank 5 (20569)      | 100 a cast: 99.93 [99.67, 100.63] on two landed (n 7, strict), 100 exact on 5 of 7 and 96 on none; 100.33 [99.89, 103.26] with the loose windows (n 12), 100 exact on 6 and 96 on none; 31 casts that landed on one mob read a median 99.94, and the 13 of them with no rage in the window read 99.78 to 100.22 on 11 |

## Count of the 2026-11-21 to 2026-12-02 logs

- Sources: combat logs, ThreatLog and StatLedger of one protection warrior at levels 47 to 54, alone and in groups,
  Defiance 3 and Bastion 5; EV-0248 lists the logs
- Game build: 1.60.1.71037 on 2026-11-21 and 2026-11-22, 1.60.1.71139 from the 2026-11-25 20:23 login; each session on
  the newest hotfix out at its login (pushes from 114309 on), relogged at least daily; no reading moves at a build or
  hotfix change
- Date: 2026-11-21 to 2026-12-02
- Pull request: #1346

Run EV-0248's method, reading the flats as in §Count of the 2026-11-24 to 2026-11-26 logs.

| Spell                      | Measured                                                                                                                                                                                                                            |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Shield Slam Rank 2 (23923) | clean one mob, median 202.79 (n 22), 2+ mobs, median 202.76 (n 7); every window by log 202.48 to 202.96 (n 68), party 202.73 to 203.39 (n 113); 202.69 on the last 1.60.1.71037 log, 202.61 on the first 71139 log; levels 48 to 54 |
| Shield Slam Rank 3 (23924) | clean one mob, medians by log 229.17 to 229.31 (n 5), party 229.15 [229.01, 229.28] (n 7), 2+ mobs 229.06 (n 1); every party window by log 229.19 to 229.28 (n 19); at level 54                                                     |
| Cleave Rank 4 (11609)      | 80 a cast: one target landed, median 79.98 (n 8), within 1 of 80 on 3 and of 75 or 85 on none; party 79.94 (n 21), 80 on 11 and 78 on 1; two landed, 78.78 a cast (n 63), party 78.85 (n 167); levels 51 to 54                      |
