# EV-0352: Resistance left after Spell Piercing resists 0.75R / 5L of a spell

- Claim: resistance R left after the caster's Spell Piercing resists 0.75R / 5L of a spell's damage on average, L being
  the caster's level, for mobs' spells on players, players' spells on mobs and Goblin Sapper Charge on its user. A spell
  with no defense type that targets its own caster loses no damage to resistance and takes no Spell Piercing bonus, Shadow
  Word: Death's hit on the priest (1309598) excepted.
- Sources: Warcraft Logs raid and dungeon reports of Forever, and combat logs of one character from level 21 to 60 whose
  StatLedger sheet states the resistance:
    - §Mobs' spells on players: 755 reports, among them DZhmbgWXykTNqv8Q, k3wqN1bnJTxY9Mfg, bQN7qz42CFapx8hr,
      Lv4mVf3M8htWcgyx, 4kjh1y3MACn6FdQ9, FfkTQxHjMJPRy4wY, NYzJA8QPvC19LMx7 and DqQzGXpdvcNwgmMB
    - §Curse of the Elements on mobs: 283 reports, among them VXqBMPrbWwKfQ3Fg, 6xaCH9J3rZDQpM8Y, gBjhn7F18kpAMRaD and
      ja6Wf4AMmP3gvnNH
    - §Damage players deal themselves: 2,026 reports, among them nmTNjxCRG19f2ApD, JyLznw1RMFx4Pv2g, D2WvrJPgwx7TA4Y8 and
      41A738NjfkBRbdLY
    - §Damage with no defense type on its own caster: 9,493 reports, among them W8FH13cvLBdx2tVZ, MjmT2FqVvzt4H3aA,
      9Nzq2dM3BAphFDmr, qzj4dKX1CLwDJBxv and WhrVHL23Aacmqn7K
- Game build: 1.60.1.71427, 1.60.1.71542 and 1.60.1.71619, by the reports' region and start time. That is 16, 293 and 446
  reports of §Mobs' spells on players, 49, 93 and 141 of §Curse of the Elements on mobs, 361, 707 and 958 of §Damage
  players deal themselves, and 1,426, 3,201 and 4,866 of §Damage with no defense type on its own caster. The
  combat logs run from 1.60.1.70862 to 1.60.1.71542. The hotfix each player ran is not recorded
- Date: 2026-12-16 to 2026-12-30 for the reports, 2026-11-08 to 2026-12-18 for the combat logs
- Pull request: #1873, and #1874 for §Damage with no defense type on its own caster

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

Compare casters of one class on the same mob and school in the same report, by their Spell Piercing from gear, enchants
and sets. Hold the curse as in §Curse of the Elements on mobs, and compare mages with the same rank of Arcane Subtlety
only. Count mobs that resist 20 to 65%. The line takes 0.250 points off the share per point of piercing at level 60, and
R / (R + 499) about 0.07.

| Hits                             |   Hits | Reports | Points per point of piercing (95% interval) |
| -------------------------------- | -----: | ------: | ------------------------------------------- |
| all casters                      | 47,068 |     237 | 0.259 [0.234, 0.283]                        |
| mages with Arcane Subtlety 2/2   | 14,922 |     111 | 0.289 [0.244, 0.324]                        |
| other classes                    | 32,141 |     184 | 0.245 [0.219, 0.276]                        |
| other classes, under 10 piercing | 25,830 |     165 | 0.252 [0.196, 0.315]                        |
| mobs that resist 20 to 40%       | 12,365 |     128 | 0.287 [0.230, 0.345]                        |
| mobs that resist 40 to 65%       | 34,703 |     213 | 0.252 [0.223, 0.281]                        |

- Arcane Subtlety 2/2: at equal gear, mages lose 3.72 points less [3.50, 3.95] than the other classes on the same mob,
  over 51,041 hits in 313 reports. The line gives 3.75 for its 15 resistance.
- First points: within the target's resistance they count as much as later ones. The 1% cut of EV-0142 holds only beyond
  it.

## Damage players deal themselves

Take hits whose source and target are the same player, all by level 60 casters. Add up the resistance as in §Mobs'
spells on players, and leave out hits within 0.5 s of a change of a resistance buff.

Goblin Sapper Charge (13241), on players whose Fire resistance comes from gear and Mark of the Wild, and from one Fire
Resistance Aura or Totem besides where the table says so:

| Buffs               | Resistance |  Hits | Reports | Average resist (95% interval) | 0.75R / 5L at 60 | R / (R + 499) |
| ------------------- | ---------: | ----: | ------: | ----------------------------- | ---------------: | ------------: |
| Mark                |       27.0 | 1,004 |     209 | 7.18% [6.52, 7.82]            |            6.75% |         5.13% |
| Mark                |       31.9 |   197 |      42 | 6.95% [5.68, 8.34]            |            7.98% |         6.01% |
| Mark                |       35.0 | 1,855 |     301 | 8.99% [8.54, 9.43]            |            8.75% |         6.55% |
| Mark                |       40.5 | 2,311 |     368 | 10.22% [9.77, 10.76]          |           10.12% |         7.51% |
| Mark                |       49.5 | 3,166 |     438 | 12.66% [12.21, 13.13]         |           12.37% |         9.02% |
| Mark                |       66.5 |    58 |      22 | 16.21% [13.45, 20.00]         |           16.63% |        11.76% |
| Mark, aura or totem |       87.0 |    68 |      44 | 20.74% [17.94, 23.46]         |           21.75% |        14.85% |
| Mark, aura or totem |       94.7 |   157 |     114 | 21.97% [20.30, 23.68]         |           23.68% |        15.95% |
| Mark, aura or totem |      105.8 |   525 |     226 | 24.95% [23.71, 26.23]         |           26.44% |        17.49% |

- Shape: the best R / k has k = 386 [380, 390] with Mark alone and 398 [382, 408] with an aura or totem, where 5 × 60 /
  0.75 is 400.
- No resistance counted: 2,746 hits on players with no resistance buff in the log lose 10.07%, so the log misses some
  buffs.

## Damage with no defense type on its own caster

Take reports that list a spell with no defense type or with Attributes[0] 0x20000000, or Goblin Sapper Charge, and a
random sample of them for a spell in many reports. Most were picked for Satchel of Potions, Ez-Thro Dynamite Backfire and
Curse of Thorns. Count direct hits as in §Damage players deal themselves, on players with resistance to the spell's
school. The expected column is how many hits the roll of EV-0142 resists in part, around 0.75R / 5L with L at 60 for
every caster. A report uploaded twice counts twice.

These spells have no defense type and one damage effect that targets their caster:

| Spell                           | School | Average resistance |   Hits | Reports | Partly resisted | Expected |
| ------------------------------- | ------ | -----------------: | -----: | ------: | --------------: | -------: |
| Dark Rune 27869                 | Shadow |               57.3 | 91,060 |   6,112 |               0 |   71,304 |
| Demonic Rune 16666              | Shadow |               55.7 | 72,903 |   5,997 |               0 |   55,748 |
| Curse of Thorns 16248           | Shadow |               35.7 | 16,878 |     675 |               0 |    9,410 |
| Curse of Thorns 1304472         | Shadow |                5.8 |  1,157 |     101 |               0 |      126 |
| Ez-Thro Dynamite Backfire 8332  | Fire   |               30.8 |    710 |     424 |               0 |      364 |
| Satchel of Potions 1309685      | Fire   |               25.2 |    342 |     227 |               0 |      141 |
| Ez-Thro Dynamite Backfire 23001 | Fire   |               38.8 |    120 |      65 |               0 |       79 |

These spells differ in one of the two. Gravity Well is a mob's spell, counted on the players it hits:

| Spell                      | School | Defense type | Target                       | Average resistance |   Hits | Partly resisted | Expected |
| -------------------------- | ------ | ------------ | ---------------------------- | -----------------: | -----: | --------------: | -------: |
| Goblin Sapper Charge 13241 | Fire   | magic        | its caster                   |               41.0 | 59,285 |          40,518 |   39,826 |
| Conflagration 16806        | Fire   | none         | an area, its caster included |               37.1 | 42,410 |          32,386 |   24,694 |
| Gravity Well 1294928       | Shadow | none         | the mob's enemy              |               62.8 |  7,825 |           6,854 |    6,184 |

- Cause: it takes both, no defense type and the caster as the effect's target. Conflagration's row counts only the hits
  on the player it comes from. Cloak of Fire's hits on enemies resist too (EV-0324).
- Conflagration: 31% more hits resist than expected. The cause is not found.
- Attributes[0] 0x20000000: not the cause. Both runes set it, the other five spells of the first table do not. Gravity
  Well sets it and resists, as do Rootbound Agony 1270260 (3,197,091 of 4,286,649 hits) and Rime Slam 1302623 (20,711 of
  26,712), which have the magic defense type.
- Spell Piercing: 328 hits of the two runes on players with 6 or more piercing beyond their Shadow resistance, in 1,500
  of the reports, take no bonus. The rate of EV-0142 expects 70.
- Shadow Word: Death 1309598: an exception, left out. It has no defense type and targets its caster, but the logs name
  no source for its hit on the priest. That hit loses 30% on average with no resistance counted (12,325 hits), 59% at
  85 (61,429 hits) and 64% at 128 (14,456 hits), more than the line at every resistance. The cause is not found.
