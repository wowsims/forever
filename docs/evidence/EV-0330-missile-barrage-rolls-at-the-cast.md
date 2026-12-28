# EV-0330: Missile Barrage rolls at the cast of the bolt, a miss included

- Claim: Missile Barrage (talent 400588, buff 400589) rolls when a trigger bolt's cast completes, not when it lands. A
  bolt that misses rolls at its cast at the landed rate, and no gain logs at an impact. Arcane Blast rolls at 40% and
  Arcane Wrath, Fireball, Frostbolt and Frostfire Bolt at 20% (rank 2).
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every mage stream on disk: 427 streams of players in 419
  reports, 420 of them with trigger events and 306 with a Missile Barrage gain. The report codes and fights are not
  listed here.
- Game build: 1.60.1.71037 to 1.60.1.71542 by report start: 71037 in 1 report, 71139 in 49, 71309 in 58, 71346 in 172,
  71427 in 113 and 71542 in 26, dated as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports dates them (71139 from
  2026-11-25 19:14 UTC, 71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09 00:58 UTC, 71427 from 2026-12-14 18:41
  UTC, 71542 from 2026-12-18 00:58 UTC). The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-22 to 2026-12-19
- Pull request: #1737

The cast is the Warcraft Logs `cast` event, the completion of the cast, not its `begincast`. The gain is the `cast`
event of buff 400589, one per `applybuff` or `refreshbuff`. The game files state the talent's harmful-spell mask, which
decodes to the landing (EV-0094).

## Method

Pair each own trigger cast (Arcane Blast, Arcane Wrath, Fireball, Frostbolt, Frostfire Bolt) with its first non-tick
damage event of the same spell id on the same target within 3 s. A cast whose pair says miss or resist is a missed bolt.
Label each gain at the cast, at the impact or ambiguous when it sits within 30 ms of both. Keep the clean casts for
the timing: no other own trigger cast and no impact within 30 ms of either end. Take the bolts that travel 300 ms or
more, so the cast and the impact are apart. Leave out the shorter ones. Give each share with a 95% interval.

For the per-cast chance, count a gain within 30 ms of the cast on the 306 players with a gain, every cast with a paired
damage event.

## Timing of the bolts that travel 300 ms or more

| Bolt           | Wearers | Median travel | Landed: gain at cast  | Landed: at impact | Missed: gain at cast | Missed: at impact |
| -------------- | ------: | ------------: | --------------------- | ----------------- | -------------------- | ----------------- |
| Fireball       |     145 |        936 ms | 1,677 / 8,966 = 18.7% | 1 / 8,966         | 65 / 312 = 20.8%     | 0 / 312           |
| Frostbolt      |     250 |        744 ms | 4,296 / 46,083 = 9.3% | 0 / 46,083        | 157 / 1,698 = 9.2%   | 0 / 1,698         |
| Frostfire Bolt |      43 |        923 ms | 104 / 1,571 = 6.6%    | 0 / 1,571         | 2 / 42 = 4.8%        | 0 / 42            |

The wearer counts include mages without the talent, so these shares are below the talent's chance.

## Chance per cast, talent holders

| Bolt           | Landed                               | Missed                           |
| -------------- | ------------------------------------ | -------------------------------- |
| Arcane Blast   | 23,830 / 59,586 = 40.0% [39.6, 40.4] | 947 / 2,387 = 39.7% [37.7, 41.7] |
| Arcane Wrath   | 4,673 / 22,772 = 20.5% [20.0, 21.1]  | 103 / 481 = 21.4% [18.0, 25.3]   |
| Fireball       | 1,833 / 9,352 = 19.6% [18.8, 20.4]   | 68 / 322 = 21.1% [17.0, 25.9]    |
| Frostbolt      | 5,008 / 32,022 = 15.6% [15.2, 16.0]  | 162 / 947 = 17.1% [14.8, 19.6]   |
| Frostfire Bolt | 114 / 659 = 17.3% [14.6, 20.4]       | 2 / 15                           |

## Findings

- Missile Barrage: the gain logs 0 to 1 ms after the cast of the bolt. Fireball gains read 0 ms 1,487 times and 1 ms 258
  times, Frostbolt 3,650 and 792, Frostfire Bolt 63 and 40. A few gains log 2 to 19 ms after it. The median gain is
  735 ms (Frostbolt), 900 ms (Fireball) and 934 ms (Frostfire Bolt) before the impact.
- Missile Barrage: of the 37,042 gains on the 306 players, 36,966 log within 30 ms after a trigger cast. 44 of those
  also sit beside the impact of a 300+ ms bolt, 31 have no trigger cast and no impact within 30 ms, and 1 sits only
  beside an impact.
- Missile Barrage: a bolt that misses rolls at its cast as often as one that lands (the second table). The rates read
  rank 2: Arcane Blast 40%, the other four 20%.
- Frostbolt: the rate reads 15.6% over all talent holders, under the 20% of the other bolts. Kept to the fights with a
  gain it reads 18.6% [18.1, 19.0] of 29,006. Fights with 30 or more Frostbolts spread from 0 to 36%, with 39 of 242
  under 12%. A mix of players on rank 1 fits that, but talent ranks were not read, so the cause is not settled. By
  spell id, 10181 reads 14.9% of 28,103 and 116 reads 19.5% of 4,621.
- Stormcaller's Garb 3-piece (set 501) and Netherwind Regalia 8-piece (set 210): no data. No indexed wearer, no report
  lists their spells (26119, 26121, 22007, 22008) and no stream holds a 26121 or 22008 event.
