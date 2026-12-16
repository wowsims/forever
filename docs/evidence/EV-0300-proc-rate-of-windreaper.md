# EV-0300: Proc rate of Windreaper

- Claim: Windreaper (item 15853) applies Windreaper (20586) at 2 procs per minute, priced on the weapon base speed (2.3)
  of each hit that rolls it, with a missed or immune application counted as a proc, observed on 12 wearers of five
  classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 16 reports and fights listed below, every report from
  2026-11-24 01:00 UTC on that shows a wearer
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date (71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09
  00:58 UTC): 4 reports on 71139, 1 on 71309 and 11 on 71346, in the EU and the US; the hotfix each player ran is not
  recorded
- Date: 2026-11-26 to 2026-12-13
- Pull request: #1573

No rate in game files. The spell's `ProcChance` column reads 101 and it has no `SpellProcsPerMinuteID`.

## Method

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on the axe with these additions:

- Count each `applydebuff` and `refreshdebuff` of Windreaper (20586) as one proc.
- Count each Windreaper damage line that is not a tick as one proc too. It deals 0 and is a missed or immune
  application.
- Credit the procs on [-10, 100] ms. The debuff is direct: read off 73 lone hits with a proc, its median delay is 0 ms
  and its 98th percentile 1 ms.

## Rate

| Read                | Wearers | Procs | Rolling hits | PPM [95%]                      |
| ------------------- | ------: | ----: | -----------: | ------------------------------ |
| All hits (Rate)     |      12 |   858 |       11,312 | 1.979 [1.739, 2.177]           |
| Without the paladin |      11 |   737 |        9,865 | 1.949 [1.697, 2.171]           |
| Warriors            |       7 |   590 |        7,822 | 1.968 [1.645, 2.239]           |
| Rogues              |       2 |    89 |        1,285 | 1.807 [1.451, 2.223] (Poisson) |
| The paladin         |       1 |   121 |        1,447 | 2.181 [1.810, 2.607] (Poisson) |
| The hunter          |       1 |    56 |          753 | 1.940 [1.466, 2.519] (Poisson) |
| The shaman          |       1 |     2 |            5 | 10.435 (Poisson)               |

| Lone unit        | Wearers | Procs | Units | PPM [95%]                      |
| ---------------- | ------: | ----: | ----: | ------------------------------ |
| One-hand white   |       1 |     3 |    39 | 2.007 [0.414, 5.864] (Poisson) |
| Specials         |       5 |    29 |   456 | 1.659 [1.263, 1.995]           |
| Dual-wield white |      10 |   242 | 3,698 | 1.707 [1.490, 1.896]           |

| Report           | Fights               | Class   | Hand | Procs | Rolling hits |
| ---------------- | -------------------- | ------- | ---- | ----: | -----------: |
| ZmDk7ChMqxTLK61R | 7                    | Paladin | Main |   121 |        1,447 |
| xdghzD4JV2kRwy9G | 1                    | Warrior | Main |   104 |        1,223 |
| G8wyXrtW3mHLdfbQ | 1-19, 21-45, 48, 49  | Warrior | Off  |    96 |        1,527 |
| 3HkyDRzP2pFKAwZY | 1, 2                 | Warrior | Off  |    75 |          881 |
| pj3wVkNfBWHArLt1 | 47-49, 52-54, 56, 57 | Warrior | Off  |    57 |          560 |
| Cf7QnFdBzpKy1vtb | 28-35                | Hunter  | Main |    56 |          753 |
| qmf7WMzFp6N34dVw | 1-7, 9-14, 16-18     | Warrior | Main |    50 |          992 |
| jdbxmztAwkfL7PcN | 1-6                  | Warrior | Off  |    47 |          541 |
| pqJc6wxC4aMfRb31 | 1-3                  | Warrior | Off  |    47 |          743 |
| xwpAzvH9rndb2PYt | 5, 6                 | Rogue   | Off  |    45 |          731 |
| pKmt3rGYBvgJF98k | 1                    | Rogue   | Main |    44 |          554 |
| gTxC63XQGwy9t7VW | 27-29, 31, 32, 34    | Warrior | Off  |    43 |          515 |
| CLbwcFPzT2YAypZf | 1, 2                 | Warrior | Main |    38 |          413 |
| ndwbXK8McRg6haz4 | 1, 4                 | Warrior | Off  |    26 |          322 |
| MmGvpd8PtVCYywD3 | 1-3                  | Warrior | Main |     7 |          105 |
| QHjMhAJ72d8m46fq | 31, 33-35            | Shaman  | Main |     2 |            5 |

## Findings

- Windreaper: all hits read 1.979 [1.739, 2.177], which rounds to 2.0.
- Status: the rate is observed. No lone read reaches 50 procs (the specials have 29), and the interval's low end is
  12% under the read. The credit window and the 12 wearers of five classes pass.
- Lone checks: most wearers dual-wield, and few wield the 2.3 s axe alone in one hand. Only more specials can check
  the rate. Dual-wield white swings set no rate.
- Failed applications: over every report date, 37 of the 959 procs miss and 37 meet an immune target, 7.7% of the
  procs. Each deals 0. Leaving them out reads about 1.83, so the debuff rolls a spell hit and respects immunity on top
  of the 2.0 trigger rate.
- Refreshes: a refresh logs as `refreshdebuff`, so the count misses none.
- The paladin: one wearer, counted from 2026-11-25 01:15 UTC, reads 2.181 [1.810, 2.607]. That overlaps the other
  classes' 1.949 [1.697, 2.171], so the paladin is in.
- Side reads: with the players who source the debuff and show no snapshot of the axe, the read is 1.978 [1.759,
  2.168] on 13 wearers. Before 2026-11-24 01:00 UTC the axe reads 1.96 on 101 procs, too few to show the 2026-11-23
  hotfix left it alone.
- Swap drop: no stretch leaves the count.
- Hands: 8 runs hold the axe in the main hand and 8 in the off hand. Every dual-wield run splits its white swings
  between the hands by damage.
