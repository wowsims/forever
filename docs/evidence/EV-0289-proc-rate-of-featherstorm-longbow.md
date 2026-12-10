# EV-0289: Proc rate of Featherstorm Longbow

- Claim: Featherstorm Longbow (item 278219) casts Storm Shot 1306765 at about 2.4 procs per minute, priced on the
  weapon's 2.9 s base speed for each landed Auto Shot, Arcane Shot, Multi-Shot target, Aimed Shot and Sniper Shot. The
  rate is observed: 4 wearers, all hunters.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3002, Hyjal Summit), the fights in which each wearer's
  CombatantInfo shows the bow: 1ajKJVNQpPBTWZqD 34, 35, 45, 46, 48, 50; 9m4tBba6j3AcdvVh 100, 101, 108-124;
  CDv7RLb9cK6h4TyQ 59-61, 69-73, 75; tPYh4ZXHWrqxyL6G 88-95, 97-104
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded.
- Date: 2026-12-09 22:43 to 2026-12-10 01:53 UTC, by report start
- Pull request: #1519

## Method

1. Find the reports that log Storm Shot 1306765 in their ability list. Fetch every Storm Shot event, and take each
   source as a wearer.
2. Fetch each wearer's damage, cast and CombatantInfo events over the whole report.
3. Keep the fights whose CombatantInfo lists item 278219. Fights with no CombatantInfo are left out, trash included.
4. Count each Storm Shot damage event as a proc, a miss included.
5. Count the wearer's landed hits (normal, crit, block, glancing) of Auto Shot, Arcane Shot, Multi-Shot (each target),
   Aimed Shot and Sniper Shot. Leave out periodic ticks and Volley.
6. Take the rate as the procs over the sum of the hits times 2.9 s over 60, rounded to the nearest 0.05. Take the
   interval as the wider of the per-hit Wilson interval and 2,000 bootstrap draws of whole wearers.

## Count

395 procs on 3,427 hits: 2.385 PPM, 2.17 to 2.61 per hit (Wilson) and 2.16 to 2.56 by wearer (bootstrap). That is a
chance of 11.5% a hit. The owner sets the rate to 2 (count 2.385).

| Report           | Fights | Procs | Hits |  PPM |
| ---------------- | -----: | ----: | ---: | ---: |
| 1ajKJVNQpPBTWZqD |      6 |    33 |  243 | 2.81 |
| 9m4tBba6j3AcdvVh |     19 |   172 | 1417 | 2.51 |
| CDv7RLb9cK6h4TyQ |      9 |    75 |  742 | 2.09 |
| tPYh4ZXHWrqxyL6G |     16 |   115 | 1025 | 2.32 |

- Storm Shot is a missile. It lands a median 0.58 s after the last landed shot before it, and 1.68 s at the 90th
  percentile. Over the whole reports, 400 of the 433 procs have a hit of the wearer's within 2 s before them, and 394 of
  those land on that hit's target.
- Serpent Sting does not roll it. Over the whole reports, a Serpent Sting cast with no shot within 1.5 s either side is
  followed by a Storm Shot within 1.5 s 12 times in 510, against a chance of 11.5% a shot.
- Volley does not roll it. Over the whole reports, none of the 59 procs without a shot 0.15 to 1.3 s before them has a
  Volley wave in that window.
- Counting Multi-Shot once a cast reads 2.16 to 2.81 by wearer, about as wide as counting each target. Leaving it out
  reads 2.56 to 3.35. The count takes each target, as EV-0136 §Method does.
