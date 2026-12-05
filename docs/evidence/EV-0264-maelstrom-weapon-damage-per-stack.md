# EV-0264: Maelstrom Weapon's damage per stack on Lightning Bolt

- Claim: each Maelstrom Weapon stack raises Lightning Bolt's damage by the talent rank's effect 5 (15% at rank 5),
  priced at the cast: the cast uses the stacks, and the bolt keeps the bonus when it lands with none left. What it
  does to Lightning Overload is not measured.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 to 2026-12-05, 350 reports, 22,237 bolts paired with
  their hits; the per-stack fit from the 18 rank 5 players whose bolts switch inside one report, one in each of
  1a8pyrkCVdZYFTm4, 4qVRhMFzrgPJ8TCB, 6H7VRTZYDwtnG2NP, 83N9RvLx2yfpqtBA, CYHX2njaDk8mNKzB, GAJH6LDn4MZpYT9m,
  LYkPVcyrQm49fjga, M9RxtP1JvzA3KcgL, NcjVHa6rZB4xCzwR, PCdZYc7p6KkVmHG2, TCgvdfQR9jrhBkqD, VDvKH18WwYcM2PfQ,
  VPcLAqGJxYQ4Bb9m, g2qfpJGRH8vW1zFA, kDGBzYw4xHyaFcNd, nqDpjKMPYR4zQv6t, v27PrAGDJ4ky6pY1, zgGLm96JvcAHrBCY
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05, and the talents switched per
  player until about 06:25 UTC; the shamans' bolts switched from 05:09 to about 06:25
- Date: 2026-12-04 to 2026-12-05
- Pull request: not recorded

## Method

Each rank 10 Lightning Bolt (15208) is paired with its hit and read as its damage before armor and crit over the row's
361.5 plus 0.714 of the spell power at the cast, with the stacks of the buff at the cast and at the landing. A player's
base is the median of their bolts before their first bolt with the bonus; each later bolt is read over that base, by
the stacks at the cast.

| Stacks at the cast | Bolts | Over the base, median | Rank 5, 15% a stack |
| -----------------: | ----: | --------------------: | ------------------: |
|                  0 |    12 |                 0.982 |                1.00 |
|                  1 |    12 |                 1.144 |                1.15 |
|                  2 |    24 |                 1.301 |                1.30 |
|                  3 |    36 |                 1.443 |                1.45 |
|                  4 |   112 |                 1.677 |                1.60 |
|                  5 |   658 |                 1.745 |                1.75 |

The four-stack bolts read high; none of them has a fifth stack logged within 150 ms after the cast, and the cause is not
found. At five stacks, 8 rank 1 players read about 1.15 to 1.23 and 2 rank 3 players about 1.45.

From 04:48 UTC on 2026-12-05, 6,766 of the 6,921 rank 10 bolts cast with stacks land with none. Bolts cast at five
stacks that land with one or two stacks gained in flight read 1.715 (9 bolts) and 1.732 (5), the five stacks at the
cast and not the stacks at the landing.

Lightning Overload (408477) reads 0.502 of its bolt before the switch (106 pairs). Every overload paired with its bolt
lands before 04:57 UTC, so no overload with the bonus is counted.
