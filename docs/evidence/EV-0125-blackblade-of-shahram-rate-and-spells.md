# EV-0125: Blackblade of Shahram's rate and what Shahram casts

- Claim: Blackblade of Shahram 12592 summons Shahram (16602) 1.0 times a minute on landed main-hand hits. Each Shahram
  casts exactly one of his six spells, picked about 34:25:11:10:10:10 (Flames, Will, Might, Blessing, Fist, Curse), and
  starts its hardcast about 1.0 to 1.8 s after the summon. Will lands on the wearer alone, Blessing on the players of
  the wearer's party and never on a pet, Flames, Curse and Might on enemies, and Fist, 30% melee attack speed for 8 s,
  on the wearer from hotfix push 114378 and on Shahram himself before it; every copy of his Will or Blessing runs on its
  own timer. Flames can miss and crit; the sim rolls it on the wearer's spell hit and spell crit, an owner ruling.
- Sources: public reports on forever.warcraftlogs.com, two paladins wearing the sword in the main hand:
  NXMZV9xjvWpB7GtP fight 13 and D463FZBX1C9maJ7b fight 7.
- Game build: 1.60.1.70938; the hotfix state and relogs were not recorded.
- Date: 2026-11-13 (NXMZV9xjvWpB7GtP) and 2026-11-14 (D463FZBX1C9maJ7b)
- Pull request: #1051
- Later count: Blackblade of Shahram's rate and Shahram's spells, §Count of the 2026-11-13 to 2026-11-24 reports
- Later count: Fist of Shahram on the wearer, §Count of the 2026-11-24 to 2026-11-25 reports and combat log
- Later count: Shahram's spells and the rate, §Count of the 2026-11-27 to 2026-12-18 reports

A proc is one summon line of 16602 by the wearer. A hit is either of these:

- a landed damage line of the wearer on an enemy (hit, crit, block, glance or crush)
- a melee cast that lands with no damage line, counted at its debuff

Leave out the sword's chain and the ticks of damage over time. A white swing and the Seal of Righteousness hit it
triggers share a millisecond, so cluster hits within 100 ms of each other. Assign each proc to the cluster whose first
hit lies from 400 ms before to 25 ms after it. The summon is logged at the cast line of a melee cast, 17 ms before its
damage line. It is logged about 17 ms after a white swing.

## Which hits roll

Ranged-type hits (Judgement of Righteousness) roll nothing, 0 of 95 isolated ones, and a Judgement of Command rolls once
(EV-0155). A Seal of Righteousness hit rolls the sword as well. The counts:

- Clusters of a white swing and its seal hit procced 12 times in 98 (12.2%).
- Single white swings procced 10 times in 168 (6.0%).
- A fit with the seal rolling explains the clusters better than one without it (log-likelihood -277.6 against -282.0).

## Rate

- Count: §Count of the 2026-11-13 to 2026-11-24 reports
- Count: §Count of the 2026-11-27 to 2026-12-18 reports
- Proc: weapon proc 16602
- Rate: 1 PPM, measured

1,332 procs on 23,438 rolling hits, 13 wearers (10 warriors and 3 hunters), 20 runs, in the main hand: all hits 0.974
[0.919, 1.028]. The rate is all hits, which the one-hand white and specials rates agree with. One-hand white: 1.06
[0.91, 1.23], 170 procs on 2,755 lone units, 13 wearers. Specials: 0.98 [0.80, 1.22], 80 procs on 1,404 lone units, 13
wearers. Rend landings give 33 procs on 499 of them. Leave two-roll abilities, priced as one roll, out of the rate. They
read 0.81, 12 procs on 255 lone units (Execute 12 on 249 and Mongoose Bite 0 on 6). Direct: window [-20, 100] ms, median
0 ms, 98th percentile 0 ms, 244 isolated hits.

Join summons within 50 ms of each other into one proc, as for the events of any proc. Counting each summon as a proc of
its own adds 46 procs. Of these, 28 log at the same millisecond as another summon and 18 log 1 to 41 ms after one.
Counted that way, all hits read 1.008 [0.953, 1.060] on 1,378 procs. Every group of summons at one millisecond lies
beside as many rolling hits or more. Leave paladins out of the rate. Their lone white swings, a check that sets no rate,
read 1.07 [0.94, 1.21], 113 procs on 1,817 lone units, 29 wearers.

| Class   | Wearers | Runs | Procs |   Hits |  PPM | PPM, each summon a proc |
| ------- | ------: | ---: | ----: | -----: | ---: | ----------------------: |
| Warrior |      10 |   16 | 1,288 | 22,808 | 0.97 |                    1.00 |
| Hunter  |       3 |    4 |    44 |    630 | 1.20 |                    1.20 |

The streams from 2026-12-01 to 2026-12-16 agree. They give 488 procs on 8,256 rolling hits, 10 warriors and hunters,
12 runs: all hits 1.01 [0.88, 1.09]. One-hand white reads 1.14 [0.70, 1.62] (48 procs) and specials 1.22 [0.83, 1.71]
(20 procs). The paladins' lone white swings read 1.09 [0.92, 1.31], 110 procs, 23 wearers.

## Shahram's spells

- Count: §Count of the 2026-11-13 to 2026-11-24 reports
- Count: §Count of the 2026-11-24 to 2026-11-25 reports and combat log
- Count: §Count of the 2026-11-27 to 2026-12-18 reports
- Weights: 34:25:11:10:10:10, observed
- Flames: rolls the wearer's spell hit and spell crit, an owner ruling

A pick is the spell of the begincast Shahram logs 0.5 to 3 s after his summon. 3,689 of the 3,754 summons have one, and
each Shahram casts that spell and nothing else. Of the 65 summons without one:

- 56 log nothing more from that Shahram within 4 s.
- 8 log an application of Will and 1 of Blessing.
- 28 fall within 1.5 s of a fight's end.

| Spell                     | Picks | Share | 95% interval   | 34:25:11:10:10:10 |
| ------------------------- | ----: | ----: | -------------- | ----------------: |
| Flames of Shahram 16596   | 7,342 | 34.2% | [33.6%, 34.8%] |               34% |
| Will of Shahram 16598     | 5,364 | 25.0% | [24.4%, 25.6%] |               25% |
| Might of Shahram 16600    | 2,360 | 11.0% | [10.6%, 11.4%] |               11% |
| Blessing of Shahram 16599 | 2,148 | 10.0% | [9.6%, 10.4%]  |               10% |
| Fist of Shahram 16601     | 2,102 |  9.8% | [9.4%, 10.2%]  |               10% |
| Curse of Shahram 16597    | 2,159 | 10.1% | [9.7%, 10.5%]  |               10% |

The picks are 21,475 in all, from three samples:

| Sample                                    |  Picks | Flames |  Will | Might | Blessing | Fist | Curse |
| ----------------------------------------- | -----: | -----: | ----: | ----: | -------: | ---: | ----: |
| Streams, 2026-11-13 to 2026-11-24         |  3,689 |  34.5% | 25.6% | 10.9% |    10.0% | 9.6% |  9.4% |
| Streams, 2026-12-01 to 2026-12-16         |  2,869 |  32.9% | 24.5% | 11.6% |    10.6% | 9.9% | 10.5% |
| Shahram's begincasts, 2026-11-27 to 12-18 | 14,917 |  34.4% | 24.9% | 10.9% |     9.9% | 9.8% | 10.1% |

- The three samples do not differ (p = 0.70).
- Might comes up more often than each of the three other small spells in every sample. Blessing, Fist and Curse come up
  equally often (p = 0.65). With Might among them, they do not (p = 0.0005).
- The weights 34:25:11:10:10:10 fit all the picks (chi-square 1.26, p = 0.94) and each sample (p = 0.76, 0.54 and
  0.88). The owner chose them.
- The weights 7:5:2:2:2:2 do not fit them (p = 9e-5), nor do 3:3:1:1:1:1.
- In the begincast sample the picks do not differ by the master's class (p = 0.55): 11,442 under paladins, 3,289
  under warriors and 186 under hunters.
- Nor do they differ between raids and dungeons (p = 0.51): 14,018 picks in raids and 899 in dungeons.

Shahram's hardcast and each spell read as follows:

- The hardcast begins 917 to 2,570 ms after the summon, median 1,419 ms, 2nd to 98th percentile 1,017 to 1,804 ms.
  Of the 3,689 picks, 3,506 begin within 1,030 to 1,830 ms. It runs a median 1,003 ms, 2nd to 98th percentile 974 to
  1,058 ms.
- Flames lands on the enemies around Shahram, 0 to 26 a cast. Of its 3,246 damage lines, 3,238 are on creatures and
  their pets. The other 8 are on players and a player's pet whom the wearer's side damages and never heals or buffs. Of
  the 3,246 lines, 18 are misses, 83 immune and 3,145 land. The 3,145 are 2,314 hits, 812 partly resisted hits, 16 crits
  and 3 partly resisted crits, so 19 of them crit. Normal hits deal up to 182 (median 125). Of the 16 crits with no
  partial resist, 14 deal 151 to 231, within 1.5 times the row's 90 to 160. The sim rolls Flames on the wearer's spell
  hit and spell crit, for the spell crit multiplier. That is the owner's ruling, not a fit to these counts.
- Curse and Might land on the enemies around Shahram. All 863 of Curse's applications and 957 of Might's 961 are on
  creatures and their pets. The other 4 of Might's are on players in one report, all of whom the wearer's side damages.
  2 of the 4 land on a player the wearer's side also heals and blesses.
- Will lands on the wearer alone, 937 applications. Each copy is removed a median 20,005 ms after its own application,
  2nd to 98th percentile 19,946 to 20,043 ms. There is no refresh and no stack count. A copy was applied 144 times with
  one other copy up and 19 times with two.
- Blessing lands on the wearer and up to 4 other players of the wearer's party. It has 366 applications on the wearer,
  1,359 on other players and 132 on pets. Each pet's copy is removed within about 10 ms (median 10 ms, 98th percentile
  35 ms) and never ticks. In 35 of the 38 fights whose roster holds more than 5 players, a wearer's Blessings reach no
  more than 4 other players between them. Each player's copy ticks 50 mana and 50 health every 5 s for 20 s. Two copies
  on one player tick side by side, each on its own beat: 102 times a second copy landed while the first was up.
- Fist lands on the wearer. It has 66 applications of 16601 by Shahram on the wearer and none on Shahram. Each is
  removed 7.94 to 8.09 s after it lands, the row's 8 s. In the combat log the wearer's main-hand swings come 2.14 to
  2.37 s apart under Fist, median 2.28 s over 13 intervals. The swings have a median of 2.92 to 3.02 s in the 15 s
  before and after each Fist. Swings under Fist come 30% faster, the row's 30% melee attack speed.
- Two Fists on one wearer run side by side. A Fist landed 3 times while another was up (0, 5.7 and 6.4 s after it). Each
  copy was removed 8.0 s after its own landing, with no refresh. Whether their speed adds up is not seen. The one wearer
  with a gap between the two is a warrior whose Flurry was up in the same window. The sim counts the speed once, an
  owner ruling. In the reports from before hotfix push 114378, Fist lands on Shahram himself, 352 times.

## Count of the 2026-11-13 to 2026-11-24 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every report on disk that holds a summon of 16602. The
  rate runs and their fights: 1JLq46yg7wYNhan9 17-28; 2x7ZjvdbRwFMWKTP 3-45; 3X9ychCWZz1vTVxA 9-41; 4VtCK6Qqr1MD2hpc 4;
  ARwPXzLJk78HgVQq 1; CV1DwP4Bct23AzGY 42; JRtbDP4L3BdazHrV 1-2; PC9bgYJBDN8cMnAT 4; WFMjbyKYzvfNkPhH 6-14;
  WdbKG4RkmjxA7YV3 1-3; WwAp7qrmHYNDPzfg 4-9; YAQ1TL6rbFck3JNC 4; aDHTPGq6htJFx8Nw 1-8; bAJFX6m7ftYWCKHP 1-4;
  bR9LQtgmKwZ3r6kW 1-25; n2HkhcYFrLK1tfZj 1-2; nqDL2hKfQB4yvjgJ 1-18; pHdqPxhAYLQTwya7 1-2; qtNCmzfYQwAnRMkZ 1-9;
  tmHdvqxYj1z28PFy 1-9. The picks, every fight with a summon of: 1JLq46yg7wYNhan9, 2q1MandA4HXxL7Ym,
  2x7ZjvdbRwFMWKTP, 37YWanvb6KqcxPh1, 3X9ychCWZz1vTVxA, 4f2ygdYCzFAvqc6K, 4MDFjtr2ngHbWK7d, 4VtCK6Qqr1MD2hpc,
  67fqCHN9ZManpxrk, 6xygv7QnbRjLXGVf, 74h9PQwZNdxGpbCk, 9HTwnpy1qjJ4rDVx, 9jxRWGhpcFbZ14A6, A6qcQ9jtTNXKbvYh,
  aDHTPGq6htJFx8Nw, ARwPXzLJk78HgVQq, bAJFX6m7ftYWCKHP, bR9LQtgmKwZ3r6kW, cMPjHwfyp3zLtJ6C, CqPk8KgFWYTMnw3D,
  CV1DwP4Bct23AzGY, D463FZBX1C9maJ7b, daV6M4rtT7bcD1vm, Gjd4M6kTqVPXY7cL, gpXqDYBNbxKc1y7W, HqwZG7rfy6dg9RL2,
  jAqXz8PN92ZbG3nc, JRtbDP4L3BdazHrV, KYRHMqa28bVmk3QC, LYw76XG1CFHQNdJz, m4dCL16tqnN2D3hW, MazXZJYPrAkG7vWm,
  MDk4wyGC1dbrY8cH, n2HkhcYFrLK1tfZj, Nm6gT8bzpRGHJqfA, nqDL2hKfQB4yvjgJ, nW8CDGVNP3xhtAa6, NXMZV9xjvWpB7GtP,
  PafbczYWBMjgHCG7, PC9bgYJBDN8cMnAT, pHdqPxhAYLQTwya7, pHxtWjvhNAGq4Dc6, qtNCmzfYQwAnRMkZ, qzRy8Y1pWbwdBAkg,
  RWBahpJkAgVPGNFx, t3g6TX91AGmz8yhr, tmHdvqxYj1z28PFy, TQHpwRCAYtLXZKcG, VCJMzXad3Q6vbjRk, vH9PnJDV81wrthRj,
  vwxP1TaLzG8A4m7h, w1T3Z2hQHpkPcAxY, WdbKG4RkmjxA7YV3, WFMjbyKYzvfNkPhH, WwAp7qrmHYNDPzfg, xhzFqGmY3P4Nr2QR,
  YAQ1TL6rbFck3JNC, yBHqgjMPA2hGzCpx, YLdrGB6ygJ3aqxkD, Z6Xm92K3zgfrqM84, z9dafy3kFWZK4Gb8, ZaJPCDqQYvt37TAr and
  zhBG1Z4HA7Lm63FR
- Game build: 1.60.1.70938 to 1.60.1.71037 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC). Of the 63 pick reports 9 are on 70938, 13 on 70959 and 41 on 71037, and of the 20 rate reports 4, 4 and 12; 39
  pick reports and 11 rate reports start after hotfix push 114313 (2026-11-20 23:47 UTC). The sim's database is
  1.60.1.71037, push 114366; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-24
- Pull request: #1195

Run EV-0153 §Method on Blackblade of Shahram over every wearer stream on disk. Run it twice. Once, take summons within
50 ms of each other as one proc. Once, take each summon as a proc of its own. Read the picks and their targets from the
same reports. Match them to each Shahram by his instance. Reports VtjvpP8bwcgCYTXF and NdTXJzkWHLZrVQYm log the same run
as 1JLq46yg7wYNhan9, every summon of theirs matching one of its own about 3 s apart. Count the run once. Leave both out
of the picks. Leave NdTXJzkWHLZrVQYm, the one among the rate runs, out of the rate. Report YLdrGB6ygJ3aqxkD logs each
event of its wearers about seven times. Count each once. Scripts and outputs: `requests/forever-shahram-1124` in the log
parser's folder.

## Count of the 2026-11-24 to 2026-11-25 reports and combat log

- Sources: a combat log of a level 60 Retribution paladin wearing the sword in the main hand, solo, 2026-11-25; and
  Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports whose Fist lands on the wearer, every fight:
  BcXxkd4J8ACDvgQa, CWXBLFfMDAcxN8Jh, JYxQXLkWCqGdjg2c, d69tmxLbpG7Wq3kh, QwkWxF8acytAqpbv, 6RqzaWpYKx7XgjNr,
  rK4xzdAWtHvc6La9, QqjRyKvTMAGCFd98 and HyPYXLWAr49CnZmN
- Game build: 1.60.1.71091, after hotfix push 114378 (2026-11-24), which moves Fist of Shahram 16601 onto Shahram's
  master; the hotfix each player ran is not recorded
- Date: 2026-11-24 to 2026-11-25
- Pull request: #1217

Take the 16 reports on disk from 2026-11-24 12:00 UTC on with a wearer of the sword. In the 9 above, every Fist lands on
the wearer. In 5 others, all started before 2026-11-24 20:00 UTC, every Fist lands on Shahram. 2 hold no Fist. Match a
Fist's copy to its removal by Shahram's instance. The two Fists 0 s apart come from two summons at one millisecond, both
picking Fist. The 48 summons in the combat log pick Flames 17, Will 12, Might 7, Fist 5, Blessing 5 and Curse 2. Each
Shahram casts one spell, his hardcast beginning 1.01 to 1.81 s after the summon (median 1.42 s). None of this moves the
picks or timing above. Scripts and outputs: `requests/forever-shahram-fist-1125` in the log parser's folder.

## Count of the 2026-11-27 to 2026-12-18 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000 and the raid zones 3001 to 3006). The streams: every
  wearer stream on disk from 2026-12-01 on that holds a summon of 16602, 40 reports and 35 wearers. The begincasts: 205
  Shahram actors (creature 10718), one a report, drawn at random from the reports from 2026-11-27 on whose index holds
  one, with a paladin, warrior or hunter as master. Neither sample shares a report with the other
- Game build: 1.60.1.71091 to 1.60.1.71427 by report date (71346 from 2026-12-09 00:58 UTC, 71427 from 2026-12-14 18:41
  UTC). Of the 205 begincast reports 13 are on 71091, 108 on 71346 and 84 on 71427. Of the 40 stream reports 23 are on
  71091, 16 on 71346 and 1 on 71427. The hotfix each player ran is not recorded
- Date: 2026-11-27 to 2026-12-18

Run §Count of the 2026-11-13 to 2026-11-24 reports on the streams. Run the rate with the sweep analyzer (v22) as well.

1. Take a pick as the spell of the begincast Shahram logs 0.5 to 3 s after his summon.
2. Count a summon twice in two reports of one run once: same wearer, clocks a constant offset apart.
3. Of the 2,894 summons left, 2,869 have a pick.

The hardcast begins 1,018 to 1,805 ms after the summon (2nd to 98th percentile, median 1,412 ms). It runs a median
1,003 ms. Flames crits 5.2% of its landed hits from a paladin's Shahram and 3.0% from a warrior's.

For the begincast sample, fetch the begincasts of each Shahram actor. Count each begincast of one of his six spells
once, keyed on its time, instance and spell. Scripts and outputs: `requests/forever-shahram-1218` in the log parser's
folder.
