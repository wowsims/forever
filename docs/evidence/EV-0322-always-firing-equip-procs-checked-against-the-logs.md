# EV-0322: Always-firing equip procs checked against the logs

- Claim: the equip procs below whose game files rows state a `ProcChance` of 100 and no rate fire on nearly every hit
  their flags hear, as the sim models them: 94 to 99% of the units on most targets; Force Reactive Disk fires on 93.4%
  of blocks outside its 1 s ICD while it is worn; Torturing Poker procs from the strikes of the hand that holds it, and
  from a Shank only in the main hand.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3005), every report on disk whose gear
  snapshots show a wearer of these items; 741 reports, each section giving its count, span and builds
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-12-19
- Pull request: #1720
- Later count: Torturing Poker's ability strikes by hand, Shank among them, §Count of the 2026-11-14 to 2026-12-19
  reports
- Later count: Force Reactive Disk, §Count of the 2026-12-13 to 2026-12-19 reports

Three items of this sweep have their counts in their homes, each under §Count of the 2026-11-13 to 2026-12-19 reports:
Aegis of the Scarlet Commander in EV-0047, Warblade of Caer Darrow in EV-0156 and Force Imbued Gauntlets in EV-0195.
EV-0155 counts Shank on an off-hand Torturing Poker by hotfix period.

## Method

Take every wearer stream on disk whose gear snapshot shows the item, in the fights whose gear lists it. Drop a fight
from a run where the item procs on under half the hits it should, as a swap or a stale snapshot (`--swapcut 0.5`).

For a proc on hits the wearer deals:

1. Count as a unit each landed hit of the wearer: a white swing, an Auto Shot or an ability's damage, hit, crit, block,
   glance or partial resist.
2. Match each event of the proc spell, the wearer its source and an enemy its target, to the earliest unmatched landed
   hit on that target from 20 ms before to 100 ms after it. Hurricane's proc lands up to 2,000 ms after an Auto Shot.
3. Take the share of units with a proc, by hit kind, with killing blows apart. Take the interval from 2,000 draws that
   resample the wearers.
4. Leave out Iceblade Hacker's every-hit strike 1298414 as a unit: it fires as a proc.

For the stacks of Blade of Hanna and Torturing Poker:

1. Blade of Hanna: count every white swing of the wearer as a unit, whatever its outcome. Match each Improving Form
   1325509 apply or stack to a swing from 50 ms before to 100 ms after it, each stack once. Count the wearer's landed
   hits other than white swings with no white swing within 300 ms either side the same way.
2. Torturing Poker: follow the wearer's own Tortured 1293451 stacks on each target from its applies, stacks and
   removes. Compare each landed Torture 1293429 with 1 plus the stacks already on its target. Count each Torture, landed
   or not, followed by a Tortured apply, stack or refresh on its target within 100 ms.

For a proc on hits the wearer takes:

1. Count as a block each hit taken with the block outcome or a blocked amount, and split the hits taken by outcome and
   kind.
2. Join the proc's events within 100 ms into one proc. Credit each proc to the latest hit taken in the 100 ms before it.
3. Leave a hit inside the spell's cooldown after a credited proc out as no trial.

The scripts are `count.py`, `hands.py`, `hanna_unmatched.py`, `torture_stacks.py` and `run_all.sh` in `requests/forever-nonfinal-1219/analysis/chance` in the log
parser's folder, and `taken.py` and `spellfit.py` in `analysis/spells-taken`. Each item's output is `out_<item>.txt` in
the first folder and `out/taken_<item>.txt` or `out/<item>.txt` in the second. Blade of Hanna's outcomes are in
`out_2801_outcomes.txt`, and Torturing Poker's stacks with Blade of Hanna's other hits in `out_7682_stacks.txt`.

## Summary

| Item                          | Item id | Row     | Counted on              |  Units | With a proc | Share [95%]         | Wearers |
| ----------------------------- | ------: | ------- | ----------------------- | -----: | ----------: | ------------------- | ------: |
| Storm Gauntlets               |   12632 | 16615   | landed white swings     | 16,420 |      15,788 | 96.2% [94.4, 97.4]  |      76 |
| Fiery Plate Gauntlets         |   12631 | 7721    | landed white swings     |  3,434 |       3,385 | 98.6% [97.2, 99.8]  |       7 |
| Hurricane                     |    2824 | 1316319 | landed Auto Shots       | 65,359 |      62,269 | 95.3% [94.7, 95.9]  |     106 |
| Blade of Hanna                |    2801 | 1325535 | landed white swings     | 10,487 |      10,443 | 99.6% [98.9, 99.8]  |      11 |
| Thorncursed Grips             |  274159 | 1293331 | landed white swings     | 47,626 |      45,056 | 94.6% [92.8, 96.1]  |      51 |
| Dormant Heart of the Mountain |  249473 | 1249118 | casts of the four heals |  4,220 |       4,127 | 97.8% [96.3, 99.1]  |      57 |
| Crest of Retribution          |   13375 | 17495   | blocks                  | 82,126 |      73,505 | 89.5% [83.6, 94.6]  |     184 |
| Bandsaw Wristbands            |  273293 | 1292039 | blocks                  | 18,098 |      17,543 | 96.9% [93.5, 98.9]  |      55 |
| Unearthed Barrier             |  286982 | 1324686 | blocks                  |  1,034 |       1,027 | 99.3% [99.0, 100.0] |       3 |

## Melee and ranged hits

- Storm Gauntlets: every landed hit: 32,847 of 38,698 (84.9% [79.1, 90.3]), lowered by seals and Judgements. Shamans'
  specials read 94.4% and their white swings 97.2%. On 88 targets with 30 or more white swings at 90% or more, white
  swings read 98.8% (12,673 of 12,827). Wearers: 79 shamans and 15 paladins. 95 reports from 2026-12-01 to 2026-12-19,
  builds 1.60.1.71139 to 71542.
- Fiery Plate Gauntlets: every landed hit: 5,785 of 5,967 (97.0% [95.5, 99.2]). On 28 targets with 30 or more white
  swings at 90% or more, white swings read 99.3% (3,108 of 3,129). Wearers: 7 warriors. 7 reports from 2026-12-13 to
  2026-12-18, builds 1.60.1.71346 to 71542.
- Hurricane: every landed Auto Shot: 62,269 of 65,359 (95.3% [94.7, 95.9]), 96.5% without killing blows. On 249 targets
  with 30 or more Auto Shots at 90% or more, they read 97.0% (54,381 of 56,061). The proc logs 300 to 1,240 ms after its
  shot. Wearers: 106 hunters. 105 reports from 2026-12-01 to 2026-12-19, builds 1.60.1.71139 to 71542.
- Thorncursed Grips: every landed melee hit: 73,300 of 80,354 (91.2% [88.8, 93.4]). On 256 targets with 30 or more white
  swings at 90% or more, white swings read 96.9% (37,708 of 38,921). Each proc deals 2 Nature damage to the target and 2
  to the wearer. Wearers: 26 rogues, 19 hunters, 12 druids, 7 shamans and 1 warrior. 65 reports from 2026-11-13 to
  2026-12-18, builds 1.60.1.70938 to 71542.
- Blade of Hanna: every white swing adds an Improving Form stack, whatever its outcome. Landed white swings read 99.6%
  (10,443 of 10,487). Missed swings read 71 of 71, dodged 425 of 426, parried 227 of 227 and immune 45 of 45. Hits,
  crits, blocks and glances each read 99.5% or more. Windfury Totem's hits with no white swing within 300 ms add one, 369
  of 369. The wearer's other landed hits with no white swing within 300 ms add one on 2.4% (620 of 25,973), the most
  on Holy Strike (92 of 1,093) and Raptor Strike (86 of 641). Wearers: 7 paladins, 3 warriors and 3 hunters, 11
  players in 13 runs. 13 reports from 2026-12-01 to 2026-12-18, builds 1.60.1.71139 to 71542.
- Torturing Poker: it fires on its own hand's landed hits. White swings of both hands read 47.8% (13,833 of 28,928).
  Split by hand on damage size, the swings of the hand that holds it read 93.6% (main hand, 2,684 swings) and 88.6% (off
  hand, 4,794), and those of the other hand 9.9% and 2.9%. The split labels about 1 swing in 10 wrong, so these fit
  every own-hand hit. Wearers: 18 rogues, 4 hunters and 2 warriors. 24 reports from 2026-11-14 to 2026-12-19, builds
  1.60.1.70938 to 71542.
- Torturing Poker, stacks: a landed Torture deals 1 Fire plus 1 for each Tortured stack already on its target, 15,125 of
  17,739 (85.3%). 1,854 read less, mostly partial resists, and 760 read more. The stack goes on after the hit: 17,208
  of 17,739 landed Tortures (97.0%) have a Tortured apply, stack or refresh within 100 ms after them. A missed Torture
  adds one on 40 of 1,123. No target holds more than 10 stacks. Same 24 runs and reports.
- Torturing Poker, ability strikes by hand, Shank among them.
    - Count: §Count of the 2026-11-14 to 2026-12-19 reports
- Swine Fists: it fires on hits against quilboars and boars alone. On the 37 targets with a share over 50%, landed hits
  read 95.8% (1,021 of 1,066). Quilguard Champion, Razorfen Defender, Death's Head Necromancer, Bonesnout the Unbroken,
  Charlga Razorflank and the other Razorfen quilboars are among them. Every other target reads 0 of 105,787. Wearers: 47
  rogues, 25 druids, 13 hunters, 7 shamans and 1 warrior. 92 reports from 2026-11-13 to 2026-12-19, builds 1.60.1.70938
  to 71542.

## Heals and blocks

- Dormant Heart of the Mountain: casts of Greater Heal, Healing Touch, Healing Wave or Holy Light: 97.8% [96.3, 99.1] on
  57 casters, 4,127 of 4,220 rolls, and 96.9% on all 73 wearers with paladins and hybrids. A flat chance fits far better
  than procs per minute on cast time (by 85.7 [24.5, 155.9] in log-likelihood). 71 reports from 2026-12-09 to
  2026-12-18, builds 1.60.1.71346 to 71542.
- Crest of Retribution: 89.5% [83.6, 94.6] of 82,126 blocks on 184 wearers, the median wearer 97.5%. Blocks within 20 s
  of the last proc read 93.8 to 95.8%, and those 20 s or more after it 48.7% (5,021 of 10,313), where the item is likely
  swapped out. Partial blocks read 92.4% and full blocks 83.5%. Wearers: 154 warriors, 29 paladins and 1 shaman. 213
  reports from 2026-11-27 to 2026-12-19, builds 1.60.1.71139 to 71542.
- Bandsaw Wristbands: 96.9% [93.5, 98.9] of 18,098 blocks on 55 wearers, the median wearer 99.4%. Partial blocks read
  97.0% and full blocks 98.1%. Wearers: 47 warriors and 8 paladins. 66 reports from 2026-11-14 to 2026-12-19, builds
  1.60.1.70938 to 71542.
- Unearthed Barrier: 99.3% [99.0, 100.0] of 1,034 blocks on 3 warriors. Partial blocks read 99.3% and full blocks 100%
  (70 of 70). 4 reports from 2026-11-17 to 2026-12-18, builds 1.60.1.70938 to 71542.
- Force Reactive Disk, a proc on each block outside its ICD.
    - Count: §Count of the 2026-12-13 to 2026-12-19 reports

## Count of the 2026-11-14 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the Torturing Poker wearer runs listed in
  `requests/forever-nonfinal-1219/analysis/poker-mh/README.md` (24 runs, Shank and the other specials) and
  `analysis/poker-oh-strikes/README.md` (14 runs, Whirlwind and Mutilate) in the log parser's folder. No report is in
  both. pBDRbPHGqmdTgnQ8/10 fight 6 and k9XvKwtgzHFZJnVq/14 fight 24 log one pull
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start. Only events after hotfix push 114281 (2026-11-20 01:10
  UTC) are counted. The hotfix each player ran is not recorded
- Date: 2026-11-14 to 2026-12-19
- Pull request: #1726

Take the gear snapshots for the hand that holds the item. Leave out every event before hotfix push 114281. Count a
Torture 1293429 on the unit's target from 20 ms before to 100 ms after it. Then:

1. In `poker-mh`, take a lone strike as a landed Shank or other melee special with no other landed hit of the wearer
   within 150 ms either side.
2. In `poker-oh-strikes`, take as a unit:
    - the main-hand hit 1680 and the off-hand hit 462891 of a Whirlwind on one target within 2 ms, split by which hits
      landed
    - the main-hand and the off-hand strike of a Mutilate on one target within 50 ms
    - any other landed melee special, Shank among them
3. In `poker-oh-strikes`, keep a unit when no other landed hit of the wearer reaches its target within 150 ms either
   side. Exempt the unit's own strikes, ticks, poisons and Torture. Leave out units with overkill.
4. In `poker-oh-strikes`, count only from 3 s before the first to 3 s after the last Torture of each fight, as swaps
   leave no gear snapshot.
5. Take the interval from 2,000 draws that resample the wearers, or an exact Poisson interval under 5 wearers.

The scripts are `perwearer.py`, `byability.py` and `summary.py` in `analysis/poker-mh`, and `count.py` and `summary.py`
in `analysis/poker-oh-strikes`. Their output is `summary.txt` and `byability.txt` in the first folder and `count.txt`
and `summary.txt` in the second.

| Poker     | Lone unit, after the push             | Wearers | With a Torture | Share [95%]        |
| --------- | ------------------------------------- | ------: | -------------: | ------------------ |
| Main hand | Shank (poker-mh)                      |       6 |      404 / 427 | 94.6% [90.3, 99.1] |
| Main hand | Shank (poker-oh-strikes)              |       2 |      130 / 131 | 99.2% [82.9, 100]  |
| Main hand | other melee specials (poker-mh)       |       - |  1,459 / 1,648 | 88.5%              |
| Main hand | main-hand specials (poker-oh-strikes) |       3 |      324 / 349 | 92.8% [83.0, 100]  |
| Main hand | Whirlwind, only the main-hand hit     |       1 |        15 / 22 | 68.2% [38.2, 100]  |
| Main hand | Whirlwind, only the off-hand hit      |       1 |         0 / 36 | 0.0% [0, 10.2]     |
| Main hand | Whirlwind, both hits                  |       1 |      276 / 323 | 85.4% [75.7, 96.1] |
| Main hand | Mutilate pair                         |       2 |      257 / 261 | 98.5% [86.8, 100]  |
| Off hand  | main-hand specials (poker-mh)         |       - |      0 / 2,154 | 0.0%               |
| Off hand  | main-hand specials (poker-oh-strikes) |      11 |      5 / 1,705 | 0.3% [0.0, 0.9]    |
| Off hand  | Whirlwind, only the off-hand hit      |       8 |       90 / 118 | 76.3% [65.8, 84.3] |
| Off hand  | Whirlwind, only the main-hand hit     |       7 |         1 / 96 | 1.0% [0.0, 3.6]    |
| Off hand  | Whirlwind, both hits                  |       8 |    880 / 1,096 | 80.3% [70.9, 85.6] |
| Off hand  | Mutilate pair                         |       3 |      447 / 453 | 98.7% [89.7, 100]  |

- Torturing Poker, Shank: a lone Shank procs a main-hand Poker. Every main-hand wearer reads 88 to 100%. An off-hand
  Poker never procs from a Shank (EV-0155).
- Torturing Poker, Shank timing: Torture lands 20 to 40 ms after 350 of the 404 main-hand Shanks with a Torture. White
  swings and the other specials show the same delay.
- Torturing Poker, main-hand specials: they reach a main-hand Poker and not an off-hand one. `byability.txt` in
  `analysis/poker-mh` gives each ability's count. All 5 off-hand procs are on one wearer (2zx6HnX4DCwKQjZG/1), whose
  Whirlwind pairs the matcher partly missed.
- Torturing Poker, Whirlwind: each hit reaches only the Poker in its own hand. Every off-hand wearer reads above 0 on its
  off-hand-only units. The main-hand reading rests on one wearer (mL39g4Yrzdx6KP18/5). A landed Whirlwind hit reads 68
  to 85%, below Shank and Mutilate. That gap was not followed up.
- Torturing Poker, Mutilate: a lone Mutilate procs either hand's Poker once per pair, never twice. No pair has one
  strike alone, so the logs do not show which strike rolled. The off-hand strike is inferred: the same three off-hand
  rogues read 0 of 180 on their lone main-hand specials. The off-hand wearers ran from 2026-11-21
  to 2026-11-26, all on the 399960/399961 ladder.

## Count of the 2026-12-13 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), 35 reports with a wearer of Force Reactive Disk, the runs of
  `analysis/spells-taken/runs/taken_18168.pkl`
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start. The hotfix each player ran is not recorded
- Date: 2026-12-13 to 2026-12-19
- Pull request: #1837

Force Reactive Disk 18168 carries two block triggers with a 1 s ICD each. 22618 states a chance of 100 and casts the
charge 22600. 22620 states 50 and damages the shield. The charge flies at 20 yd/s.

1. Count blocks within 100 ms of each other as one block, and charge hits within 60 ms of each other as one proc.
2. Credit each proc to the latest block up to 450 ms before it. 540 of 3,636 procs match no free block and are left out.
3. Keep the blocks with another proc of the wearer within 20 s before and within 20 s after. A shield swapped out in a
   fight leaves no gear snapshot, so the other blocks do not show whether the shield was worn.
4. Take the interval from 2,000 draws that resample the wearers.

The script is `disk.py` in `requests/forever-totem-storm-1227` in the log parser's folder.

| Time since the last proc | Blocks with a proc | Share [95%]        |
| ------------------------ | -----------------: | ------------------ |
| Under 0.5 s              |           17 / 244 | 7.0%               |
| 0.5 to 0.9 s             |           14 / 248 | 5.6%               |
| 0.9 to 1.0 s             |             4 / 57 | 7.0%               |
| 1.0 to 1.1 s             |            41 / 44 | 93.2%              |
| 1.1 to 1.5 s             |          256 / 263 | 97.3%              |
| 1.5 to 3.0 s             |        962 / 1,006 | 95.6%              |
| 3.0 to 20 s              |      1,204 / 1,323 | 91.0%              |
| All inside 1 s           |           35 / 549 | 6.4% [3.4, 10.1]   |
| All from 1 s on          |      2,463 / 2,636 | 93.4% [90.4, 95.9] |

- Force Reactive Disk, ICD: 1 s, as the game files state.
- Force Reactive Disk, chance: every block outside the ICD, as the game files state. Among wearers with 20 or more
  blocks, the median reads 95.8%, in the range of the other always-firing procs.
- Force Reactive Disk, full blocks: 94.2% (98 of 104). Partial blocks read 93.4% (2,365 of 2,532).
- Force Reactive Disk, other stretches: the blocks step 3 leaves out read 35.7% (595 of 1,666).
- Force Reactive Disk, lowest wearer with 20 or more blocks: one reads 64.1% of 103 blocks, 91 of them against Treants.
  Two others read 93.4% and 98.5% against Treants. The cause is not known.
- Wearers: 33 warriors and 1 shaman.
