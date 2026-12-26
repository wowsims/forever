# EV-0342: How far chain hits, Cleave and Swipe reach

- Claim: A spell or ranged chain (Chain Lightning, Buriza-Do Spike, Multi-Shot) jumps up to 12.5 yd, from the enemy it
  struck last to the nearest one it has not struck. Cleave and the druid's Swipe strike the enemies nearest to the
  caster within 8 yd of the caster and in front of it. Sweeping Strikes and Blade Flurry strike within 5 yd of the caster. The
  hunter pet's Swipe strikes the enemies nearest to its target, within its melee reach. The hunter pet's Pinch,
  Dismember, Mine!, Savage Rend and Tendon Rip strike one enemy.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), 362 reports fetched with the position of every
  struck unit, and 99 raw combat logs. Reports per spell under Reports. The pet strikes: 1,213 reports in the log
  parser's store
- Game build: 1.60.1.70790 to 1.60.1.71542 by report date. Most reports are other players', so the hotfix each player
  ran is not recorded
- Date: 2026-11-05 to 2026-12-25
- Pull request: #719

The game files give a chain its number of targets and no jump distance.

## Method

1. Take the position a hit event gives the enemy it struck. For an enemy left out, take its nearest position in time.
   Keep creatures that stand still, are alive and can be struck.
2. Measure centre to centre in two dimensions. The logs hold no height.
3. Keep small creatures: those whose players' white swings land from 5 yd or less in 90% of cases.
4. For a chain, compare each jump with the nearest enemy left out while the chain had a target left. For an area, compare
   the struck enemies with those left out while a target was left.
5. Fit the edge as the distance where the struck share falls to half. Bootstrap the interval over reports.
6. Take the reach from the farthest jump or hit, not from the edge, and take the hitboxes off it. Whirlwind and Thunder
   Clap state 8 yd and end at 10.1 yd, so a player and a small creature add about 2 yd.

## Reach

| Spell                               | Struck | Left out | Reports | Edge, yd [95%]       | Farthest struck | Reach |
| ----------------------------------- | -----: | -------: | ------: | -------------------- | --------------: | ----: |
| Whirlwind and Thunder Clap, control | 12,093 |      342 |     331 | 10.09 [9.77, 10.31]  |            10.3 |     8 |
| Chain Lightning                     | 21,530 |      438 |     234 | 12.47 [12.10, 13.31] |            14.4 |  12.5 |
| Multi-Shot                          |  8,740 |      110 |     262 | 13.79 [13.59, 14.49] |            14.6 |  12.5 |
| Buriza-Do Spike                     |  3,998 |      147 |      32 | 14.98 [14.66, 15.46] |            14.6 |  12.5 |
| Cleave, from the caster             |  5,592 |       87 |     260 | 10.75 [9.42, 11.70]  |            10.6 |     8 |
| Druid's Swipe, from the caster      | 22,374 |      256 |     169 | 11.46 [11.16, 11.83] |            11.5 |     8 |
| Pet's Swipe, from the pet           |  3,003 |      840 |      32 | 5.90 [5.87, 5.93]    |             6.8 | melee |

One farther hit each is left out of the last column but one: Chain Lightning 15.3, Multi-Shot 15.2 and Buriza-Do Spike
16.4 yd. The first and the last are on Ancient Protectors, a larger creature.

- **The three chains share one distance.** Between two Blackthorne Rangers, Chain Lightning struck up to 14.4 yd and left
  out from 14.9 yd. Buriza-Do Spike struck up to 14.6 yd and left out from 15.0 yd. Multi-Shot struck up to 14.6 yd,
  once at 15.1 yd, and left out from 14.5 yd.
- **The farthest jumps give 12.5 yd, the edges less.** Less 2 yd, the farthest jumps of the three give 12.4 to 12.6 yd.
  Their edges give 10.4 yd for Chain Lightning, 11.7 yd for Multi-Shot and 12.9 yd for Buriza-Do Spike. A near enemy left
  out for any other reason pulls an edge in, and it cannot lengthen a jump that landed.
- **12.5 yd rests on the hitboxes.** Two small creatures add about 2 yd. 5, 7.5, 8 and 15 yd do not fit. 10 yd would need
  about 2 yd for each creature, where the cloud of EV-0191 shows about 1.
- **The druid's Swipe** fits 8 yd if a bear's hitbox is about 1 yd larger than a player's.
- **Sweeping Strikes** (12723) and **Blade Flurry** (26654) end at 5.0 yd from the caster: the 99th percentiles are 4.9 yd
  of 791 hits and 4.8 yd of 1,012 hits. Two or three hits of each lie past 5.1 yd, the farthest at 6.6 yd.

## Which enemy is next

The casts where two rules name different enemies:

| Spell           | Rule that fits                   | Casts for | Casts against | The other rule        |
| --------------- | -------------------------------- | --------: | ------------: | --------------------- |
| Chain Lightning | nearest to the enemy struck last |       252 |            20 | nearest to the first  |
| Multi-Shot      | nearest to the enemy struck last |       152 |             4 | nearest to the first  |
| Cleave          | nearest to the caster            |     6,309 |            35 | nearest to its target |
| Druid's Swipe   | nearest to the caster            |     9,329 |           345 | nearest to its target |
| Pet's Swipe     | nearest to its target            |       321 |            25 | nearest to the pet    |

- **Buriza-Do Spike:** the missile's flight time fits the way from the enemy struck last in 185 of 186 jumps.
- **In front:** Cleave and the druid's Swipe struck none of the 14 enemies within 60 degrees of straight behind the
  caster in the raw logs, and nearly every one in the front half.

## Pet strikes

Casts of the five strikes and of Swipe as the control, with the other enemies the hunter or the pet struck within 1.5 s:

| Strike            |  Casts | With another enemy in the fight | Struck two or more |
| ----------------- | -----: | ------------------------------: | -----------------: |
| Savage Rend       | 11,001 |                           8,334 |                  0 |
| Tendon Rip        |    634 |                             451 |                  0 |
| Dismember         |    370 |                             314 |                  0 |
| Mine!             |    216 |                             164 |                  0 |
| Pinch             |      8 |                               5 |                  0 |
| Swipe, as control |    700 |                             683 |                629 |

## Reports

| Spell                      | Reports, raw logs among them | Dates                    |
| -------------------------- | ---------------------------- | ------------------------ |
| Whirlwind and Thunder Clap | 390 (88)                     | 2026-11-05 to 2026-12-25 |
| Chain Lightning            | 279 (18)                     | 2026-11-10 to 2026-12-23 |
| Multi-Shot                 | 299 (45)                     | 2026-11-07 to 2026-12-23 |
| Buriza-Do Spike            | 32                           | 2026-12-17 to 2026-12-23 |
| Cleave                     | 375 (81)                     | 2026-11-06 to 2026-12-25 |
| Druid's Swipe              | 241 (42)                     | 2026-11-06 to 2026-12-23 |
| Pet's Swipe                | 39 (10)                      | 2026-11-11 to 2026-12-23 |
| Sweeping Strikes           | 66 (16)                      | 2026-11-08 to 2026-12-23 |

Not measured: a split by build, Chain Heal, and the chains of Thornspike and Rotcleaver, which have too few targets
apart.

The counts come from `final.py`, `same.py`, `path.py`, `cleave3.py`, `facing.py`, `ss.py` and `petstrikes.py` of
`requests/forever-chain-reach-1226` in the log parser's folder. Their output is in its `out` folder.
