# EV-0352: Resistance left after Spell Piercing resists 0.75R / 5L of a spell

- Claim: a target with resistance R left after the caster's Spell Piercing resists 0.75R / 5L of a spell's damage on
  average, L being the caster's level. Mobs' spells on players follow it from level 50 to 63. Players' spells on mobs lose
  that share for each point of resistance a curse takes off.
- Sources: 755 Warcraft Logs raid and dungeon reports of Forever, among them DZhmbgWXykTNqv8Q, k3wqN1bnJTxY9Mfg,
  bQN7qz42CFapx8hr, Lv4mVf3M8htWcgyx, 4kjh1y3MACn6FdQ9, FfkTQxHjMJPRy4wY, NYzJA8QPvC19LMx7 and DqQzGXpdvcNwgmMB. Combat
  logs of one character, levels 21 to 60, whose StatLedger sheet states the resistance. For
  §Curse of the Elements on mobs, 283 reports, among them VXqBMPrbWwKfQ3Fg, 6xaCH9J3rZDQpM8Y, gBjhn7F18kpAMRaD and
  ja6Wf4AMmP3gvnNH. For §Spell Piercing on mobs, 241 reports from 2026-12-16 on
- Game build: the reports on 1.60.1.71427 (16), 1.60.1.71542 (293) and 1.60.1.71619 (446), by their region and start
  time. Those of §Curse of the Elements on mobs on the same builds (49, 93 and 141). The combat logs run from 1.60.1.70862 to 1.60.1.71542. The hotfix each player ran is not recorded
- Date: 2026-12-16 to 2026-12-30 for the reports, 2026-11-08 to 2026-12-18 for the combat logs
- Pull request: #1873

## Mobs' spells on players

Divide a hit's `resisted` by its `unmitigatedAmount`. The sum of amount and `resisted` leaves out the player's own
damage reductions and reads a warrior's 30% as 32.3%. Average over the hits, and bootstrap over the reports for the 95%
intervals.

Add up a player's resistance from:

- the gear's stats, enchants and random suffixes
- the set bonuses, an item's set read off ItemSparse. Two sets that share one bonus spell give it once
- Shadow Resistance Aura (EV-0350)
- the larger of Shadow Protection and Mark of the Wild (EV-0350)
- potions, elixirs and other buffs

Count two groups, and leave out players whose sets change inside the report:

- Arcane: Geode Pulse of Amethrax, a level 63 boss, on players with Mark of the Wild alone.
- Shadow: the ten raid spells of EV-0350 on players with both Shadow Resistance Aura and Shadow Protection, mages,
  warlocks and priests left out. The logs do not state these casters' levels.

| School | Resistance |   Hits | Reports | Average resist (95% interval) | 0.75R / 5L at 63 | R / (R + 523) |
| ------ | ---------- | -----: | ------: | ----------------------------- | ---------------: | ------------: |
| Arcane | 27         | 37,830 |     367 | 6.46% [6.38, 6.53]            |            6.43% |         4.91% |
| Arcane | 35         | 64,549 |     395 | 8.22% [8.16, 8.29]            |            8.33% |         6.27% |
| Arcane | 40         |  7,411 |     171 | 9.41% [9.25, 9.58]            |            9.52% |         7.10% |
| Shadow | 120        |  8,984 |     368 | 28.60% [28.41, 28.80]         |           28.57% |        18.66% |
| Shadow | 128        | 19,313 |     448 | 30.47% [30.37, 30.58]         |           30.48% |        19.66% |
| Shadow | 138        |  3,283 |     154 | 32.93% [32.65, 33.21]         |           32.86% |        20.88% |
| Shadow | 140 to 159 |  2,613 |     109 | 34.99% [34.46, 35.47]         |           34.72% |        21.80% |
| Shadow | 160 to 199 |  1,502 |      35 | 42.26% [41.61, 43.02]         |           42.58% |        25.48% |
| Shadow | 200 to 259 |    298 |       8 | 50.60% [48.28, 54.11]         |           51.72% |        29.35% |

- Shape: over both groups the best R / k has k = 421 [420, 422], where 5 × 63 / 0.75 is 420. The best R / (R + K), at
  K = 308, fits worse by 8,183 in log-likelihood.
- Steps: at 120 resistance 4.0, 27.7, 46.7 and 21.5% of hits lose 10, 20, 30 and 40%. The triangle of EV-0142 around
  28.57% gives 3.6, 28.6, 46.4 and 21.4%.
- Above an average of 75%: not measured. 87 hits on one player at 314 resistance lose 71.7%, on steps of 60, 70 and 75%.

## Known resistance, casters below 63

Take the hits on the character from the combat logs, each with the resistance the sheet stated at that moment and the
mob's level from the log. Leave out ticks, spells that never took a partial resist, and Unholy Aura (17466), which
resists about twice the line for a cause not found. Bootstrap over the 21 days.

| Mob level | Hits | Average resistance | Average resist (95% interval) | 0.75R / 5L | R / (R + 8L + 19) |
| --------- | ---: | -----------------: | ----------------------------- | ---------: | ----------------: |
| under 50  |   78 |                9.0 | 3.2% [2.3, 6.0]               |       3.4% |              2.6% |
| 50 to 57  |  261 |               27.1 | 7.6% [7.0, 8.4]               |       7.3% |              5.5% |
| 58 to 60  |  716 |               39.2 | 10.2% [7.7, 12.4]             |       9.9% |              7.2% |
| 61 to 63  |  107 |               62.2 | 15.4% [6.2, 18.4]             |      15.0% |             10.4% |

- Whose level: 391 hits by mobs two or more levels below the player read 1.02 times the line at the mob's level and 1.09
  times the line at the player's.
- Schools: 478 Shadow, 294 Nature, 178 Arcane, 154 Fire and 58 Frost hits.

## Curse of the Elements on mobs

A mob's resistance is not in a log, but Curse of the Elements (1311680) takes 75 off it. So compare one caster's direct
hits on the same mob and school in one report, with the curse up and without it. The line takes 18.8 points off the
share per curse at caster level 60, which is 0.250 per point of resistance.

- Count mobs that resist less than 65% without the curse and more than 6% with it, on 200 hits or more of each.
- Leave out hits within 0.4 s of a change of the curse.
- Leave out the time before a removal that has no application in the log. The curse was up, since those hits read the
  cursed share.

| Hits                                |   Hits | Reports | Points per point of resistance (95% interval) | R / (R + 499) |
| ----------------------------------- | -----: | ------: | --------------------------------------------- | ------------: |
| all casters                         | 19,602 |     283 | 0.250 [0.246, 0.253]                          |         0.056 |
| mages                               | 13,483 |     232 | 0.250 [0.246, 0.255]                          |         0.053 |
| shamans                             |  4,449 |     136 | 0.249 [0.241, 0.257]                          |         0.064 |
| warlocks                            |  1,038 |      53 | 0.254 [0.239, 0.273]                          |         0.059 |
| druids                              |    473 |      27 | 0.246 [0.228, 0.270]                          |         0.053 |
| Fire                                | 13,490 |     263 | 0.249 [0.245, 0.254]                          |         0.056 |
| Arcane                              |  3,736 |      73 | 0.252 [0.246, 0.260]                          |         0.061 |
| Nature                              |  2,229 |      78 | 0.250 [0.239, 0.260]                          |         0.051 |
| mobs that resist 30 to 45% uncursed |  5,170 |      78 | 0.248 [0.239, 0.256]                          |         0.086 |
| mobs that resist 45 to 65% uncursed | 14,432 |     275 | 0.250 [0.246, 0.255]                          |         0.047 |

- Onyxian Warder: 56.7% of a Fire hit is resisted without the curse and 38.0% with it, over 170 reports.
- Mobs: the others are Chromatic Elite Guard, Chromatic Dragonspawn, Rage Talon Dragonspawn, Rage Talon Dragon Guard and
  Gyth. Their pairs of mob and school fall by 17.5 to 19.4 points.
- Shape: the fall is the same from a high and a middling share, as on a line.

## Spell Piercing on mobs

Compare casters of one class on the same mob and school in the same report, by
their Spell Piercing from gear, enchants, sets and Arcane Subtlety. Count mobs that resist 20% or more. The line takes
0.250 points off the share per point of piercing at level 60, and R / (R + 499) about 0.07.

| Hits                        |   Hits | Reports | Points per point of piercing (95% interval) |
| --------------------------- | -----: | ------: | ------------------------------------------- |
| all casters                 | 50,429 |     241 | 0.284 [0.249, 0.322]                        |
| mages                       | 17,356 |     118 | 0.366 [0.305, 0.448]                        |
| other classes               | 33,073 |     188 | 0.216 [0.177, 0.253]                        |
| mobs that resist 20 to 40%  | 12,791 |     117 | 0.303 [0.237, 0.358]                        |
| mobs that resist 40% and up | 37,638 |     221 | 0.278 [0.235, 0.325]                        |

- Shape: the slope at 40% and up is no smaller than at 20 to 40%, as on a line. R / (R + 499) would fall from 0.090 to
  0.065.
- Mages: they read above the line, for a cause not found.
