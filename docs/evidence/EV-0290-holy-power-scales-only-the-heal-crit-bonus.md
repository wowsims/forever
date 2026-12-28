# EV-0290: Holy Power scales only the heal crit bonus

- Claim: Holy Power adds to the crit bonus only, so at 5/5 a paladin heal crit heals for 1 + 0.5 × 1.5 = 1.75× a
  normal heal, not 1.5 × 1.5 = 2.25×. This holds for Flash of Light, Holy Light and Holy Shock.
- Sources: 81 local combat logs (paladins seen in dungeons and the 2026-12-09 raid, levels 32 to 61 as the logs'
  advanced fields give them; 32 paladins with at least 8 comparable crits), from one player's client. No Warcraft Logs
  report.
- Game build: 1.60.1.70888 to 1.60.1.71346 (the US build live at each log's start). The paladins counted below ran on
  1.60.1.70959, 1.60.1.71037, 1.60.1.71139, 1.60.1.71309 and 1.60.1.71346. Hotfix state not recorded.
- Date: 2026-11-12 to 2026-12-10
- Pull request: #1487

## Method

Every `SPELL_HEAL` cast by a player for Flash of Light, Holy Light or Holy Shock, 10,141 heals by 506 paladins. Each
crit is divided by the median of the same caster's non-crit heals of the same spell id (rank) on the same target
within 120 s before or after it. Same spell id keeps the rank fixed. Same target keeps healing-taken effects on the
target fixed, which spread the ratio to 2.0× to 2.4× when crits are compared against heals on any target. The amount is
the full heal, overheal included. 1,512 crits have a non-crit to compare against. Each caster with at least 8 such crits
gets one row, and the reading is the caster's median, which talent ranks set.

The two readings give these values for 1 to 5 ranks:

| Holy Power | Bonus only: 1 + 0.5 × (1 + rank × 0.1) | Whole crit: 1.5 × (1 + rank × 0.1) |
| ---------- | -------------------------------------: | ---------------------------------: |
| 0/5        |                                   1.50 |                               1.50 |
| 1/5        |                                   1.55 |                               1.65 |
| 2/5        |                                   1.60 |                               1.80 |
| 3/5        |                                   1.65 |                               1.95 |
| 4/5        |                                   1.70 |                               2.10 |
| 5/5        |                                   1.75 |                               2.25 |

## Per caster

Casters are numbered by crit count; the logs name characters, this file does not.

| Caster | Levels | Heals | Crits compared | Median crit / normal | Middle half | Reads as               |
| ------ | ------ | ----: | -------------: | -------------------: | ----------- | ---------------------- |
| P1     | 46-51  |   819 |            162 |                1.504 | 1.48-1.53   | no Holy Power          |
| P2     | 61     |   731 |            130 |                1.752 | 1.72-1.79   | 5/5, bonus only        |
| P3     | 54     |   701 |            116 |                1.743 | 1.71-1.78   | 5/5, bonus only        |
| P4     | 61     |   652 |            107 |                1.747 | 1.72-1.77   | 5/5, bonus only        |
| P5     | 51     |   621 |             95 |                1.707 | 1.68-1.73   | 4/5, bonus only        |
| P6     | 58     |   427 |             76 |                1.765 | 1.73-1.81   | 5/5, bonus only        |
| P7     | 58     |   394 |             72 |                1.764 | 1.73-1.79   | 5/5, bonus only        |
| P8     | 60     |   256 |             58 |                1.751 | 1.72-1.79   | 5/5, bonus only        |
| P9     | 59     |   235 |             50 |                1.741 | 1.72-1.78   | 5/5, bonus only        |
| P10    | 59     |   200 |             47 |                1.745 | 1.72-1.78   | 5/5, bonus only        |
| P11    | 57     |   230 |             30 |                1.746 | 1.72-1.79   | 5/5, bonus only        |
| P12    | 32-34  |   307 |             28 |                1.503 | 1.45-1.52   | no Holy Power          |
| P13    | 59     |   152 |             28 |                1.763 | 1.72-1.80   | 5/5, bonus only        |
| P14    | 41     |   202 |             26 |                1.758 | 1.72-1.78   | 5/5, bonus only        |
| P15    | 60     |   130 |             23 |                1.735 | 1.72-1.78   | 5/5, bonus only        |
| P16    | 56     |    73 |             21 |                1.762 | 1.71-1.79   | 5/5, bonus only        |
| P17    | 57-60  |    77 |             19 |                1.793 | 1.74-1.97   | 5/5, bonus only        |
| P18    | 54     |   111 |             18 |                1.737 | 1.69-1.77   | 5/5, bonus only        |
| P19    | 54     |    78 |             17 |                1.746 | 1.71-1.78   | 5/5, bonus only        |
| P20    | 57     |    82 |             16 |                1.727 | 1.70-1.77   | 5/5, bonus only        |
| P21    | 51     |   128 |             16 |                1.653 | 1.61-1.68   | 3/5 bonus or 1/5 whole |
| P22    | 59     |   109 |             16 |                1.750 | 1.70-1.77   | 5/5, bonus only        |
| P23    | 45     |    90 |             15 |                1.784 | 1.75-1.84   | 5/5, bonus only        |
| P24    | 57     |    58 |             13 |                1.763 | 1.69-1.79   | 5/5, bonus only        |
| P25    | 60     |   113 |             13 |                1.741 | 1.72-1.77   | 5/5, bonus only        |
| P26    | 60     |    96 |             12 |                1.731 | 1.72-1.79   | 5/5, bonus only        |
| P27    | 50     |    41 |             10 |                1.726 | 1.44-1.77   | 5/5, bonus only        |
| P28    | 48     |   131 |             10 |                1.771 | 1.74-1.80   | 5/5, bonus only        |
| P29    | 57     |    83 |              8 |                1.759 | 1.73-1.81   | 5/5, bonus only        |
| P30    | 51     |    76 |              8 |                1.782 | 1.74-1.87   | 5/5, bonus only        |
| P31    | 51-54  |    43 |              8 |                1.510 | 1.47-1.54   | no Holy Power          |
| P32    | 54-57  |    63 |              8 |                1.531 | 1.46-1.56   | no Holy Power          |

27 of the 32 casters sit at 1.70 to 1.80, 4 at 1.50, 1 at 1.65, and none near 2.25. 1.75 is a 5/5 value only under
the bonus-only reading, and 1.70 (P5) is 4/5 under it; the whole-crit reading gives neither.

## Per spell and rank

The 28 casters with a median of 1.6 or more against the 4 below it:

| Casters       | Spell          | Spell id | Crits | Median |
| ------------- | -------------- | -------- | ----: | -----: |
| 1.6 and above | Flash of Light | 19940    |    34 |  1.751 |
| 1.6 and above | Flash of Light | 19941    |    33 |  1.748 |
| 1.6 and above | Flash of Light | 19942    |   129 |  1.712 |
| 1.6 and above | Flash of Light | 19943    |   669 |  1.750 |
| 1.6 and above | Holy Light     | 10328    |     9 |  1.788 |
| 1.6 and above | Holy Light     | 10329    |    71 |  1.752 |
| 1.6 and above | Holy Shock     | 1311605  |     3 |  1.736 |
| 1.6 and above | Holy Shock     | 25903    |    94 |  1.749 |
| 1.6 and above | Holy Shock     | 25913    |    28 |  1.750 |
| below 1.6     | Flash of Light | 19940    |     6 |  1.512 |
| below 1.6     | Flash of Light | 19942    |     1 |  1.470 |
| below 1.6     | Flash of Light | 19943    |     8 |  1.531 |
| below 1.6     | Holy Light     | 10328    |     7 |  1.515 |
| below 1.6     | Holy Light     | 3472     |   156 |  1.505 |
| below 1.6     | Holy Shock     | 1311605  |    28 |  1.498 |

## Per build

The 28 casters at 1.6 or more, by the build live when each log started:

| Build        | Casters | Crits | Median |
| ------------ | ------: | ----: | -----: |
| 1.60.1.70959 |       1 |    26 |  1.758 |
| 1.60.1.71037 |       1 |    47 |  1.745 |
| 1.60.1.71139 |      18 |   411 |  1.736 |
| 1.60.1.71309 |       3 |   322 |  1.752 |
| 1.60.1.71346 |       5 |   264 |  1.756 |

## Spread

Of the 1,276 compared crits of the 32 casters, 1,168 fall between 1.425 and 1.875, in two peaks at 1.50 and 1.75.
62 sit below 1.425 and 46 above 1.875, 32 of them at 1.975 or more and a few as high as 7.0. They are single heals against a window whose normal
heals differ from the crit's for a reason the log does not show (a target's healing-taken effect starting or ending
inside the window, a heal-increasing buff on the caster); none of them moves a caster's median.
