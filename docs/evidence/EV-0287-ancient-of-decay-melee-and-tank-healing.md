# EV-0287: Ancient of Decay's melee and the healing on his tanks

- Claim: A raid boss's minimum base damage and attack power are its own values times the melee mod of its content's
  ExpectedStatMod row, and each point of attack power adds 0.00143 of the minimum base damage before that mod. Ancient
  of Decay's own values are 4,843 to 5,405 and 321 attack power, on a 3.0 s swing, under Hyjal Summit's mod 537 (1.05
  since push 114976, 1.40 before it). His tanks receive about 1.26 times their damage taken as healing.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000). Swings before the hotfix: 60 kills of Ancient of Decay,
  47 of the Time-Lost Battalion (Basaltus) and 40 of Bandalar in Hyjal Summit, and 40 of Onyxia. Swings after it: 40
  kills of each of the same four. Healing: 20 Ancient of Decay kills per tank class after the hotfix. Dungeon mobs: 54
  runs of 13 dungeons and raids. The Ancient of Decay reports are listed at the end. The game files rows are
  ExpectedStatMod 537, ContentTuningXExpected for ContentTuning 5084 and MapDifficulty 6007 (Hyjal Summit, 20 players).
- Game build: 1.60.1.71346. Hotfix push 114976 changes ExpectedStatMod 537's creature melee mod from 1.40 (the build
  without hotfixes) to 1.05; hotfixes to push 115026 change it no further. In the logs it lands on 2026-12-10 between
  22:33 and 23:28 UTC. The logs are other players' public reports, and boss melee is set server-side, so a relog does
  not apply.
- Date: 2026-12-09 23:16 to 2026-12-10 06:45 UTC (before the hotfix); 2026-12-12 04:08 to 2026-12-13 11:34 UTC (after)
- Pull request: #1513

## Swings

Take every melee swing a boss lands on a player. Read its `unmitigatedAmount`, the swing before armor and every other
reduction, crits and crushing blows included (EV-0275). Read the boss's attack power from the white hits on it. Count a
swing when the last reading in the 1.5 s before it and the first in the 1.5 s after it agree. A demoralizing debuff
takes 204 off the boss's attack power: 246 is 450 less 204, 133 is 337 less 204.

| Boss             |  Mod | Kills | Attack power | Swings |    Min | Median |    Max |
| ---------------- | ---: | ----: | -----------: | -----: | -----: | -----: | -----: |
| Ancient of Decay | 1.40 |    60 |          246 |  1,249 |  8,501 |  8,905 |  9,256 |
| Ancient of Decay | 1.40 |    60 |          450 |    579 |  9,929 | 10,297 | 10,657 |
| Ancient of Decay | 1.05 |    40 |          133 |    712 |  6,019 |  6,315 |  6,594 |
| Ancient of Decay | 1.05 |    40 |          337 |    482 |  7,431 |  7,713 |  7,993 |
| Basaltus         | 1.40 |    47 |          246 |    694 |  9,316 |  9,715 | 10,125 |
| Basaltus         | 1.40 |    47 |          450 |    198 | 10,864 | 11,206 | 11,652 |
| Basaltus         | 1.05 |    40 |          133 |    597 |  6,601 |  6,910 |  7,212 |
| Basaltus         | 1.05 |    40 |          337 |    295 |  8,127 |  8,443 |  8,744 |
| Onyxia           | 1.40 |    40 |          246 |  1,914 |  7,738 |  8,084 |  8,437 |
| Onyxia           | 1.40 |    40 |          450 |    559 |  9,022 |  9,359 |  9,712 |
| Onyxia           | 1.05 |    40 |          133 |  2,177 |  5,480 |  5,752 |  6,012 |
| Onyxia           | 1.05 |    40 |          337 |    497 |  6,757 |  7,061 |  7,285 |
| Bandalar         | 1.40 |    40 |          246 |  2,008 |  6,190 |  6,478 |  6,750 |
| Bandalar         | 1.40 |    40 |          450 |    161 |  7,246 |  7,505 |  7,769 |
| Bandalar         | 1.05 |    40 |          133 |  1,398 |  4,378 |  4,603 |  4,807 |
| Bandalar         | 1.05 |    40 |          337 |    347 |  5,414 |  5,644 |  5,829 |

Draw one line through a boss's two minimums and one through its two maximums, per mod. Each line's value at 0 attack
power is an end of the base damage roll. Its slope is the damage per point of attack power. The spread is the high end
over the low end, less 1.

| Boss             |  Mod | Base damage at 0 attack power | Share of the minimum per point | Spread |
| ---------------- | ---: | ----------------------------: | -----------------------------: | -----: |
| Ancient of Decay | 1.40 |                6,779 to 7,567 |                        0.00102 |  0.116 |
| Ancient of Decay | 1.05 |                5,098 to 5,682 |                        0.00135 |  0.114 |
| Basaltus         | 1.40 |                7,449 to 8,284 |                        0.00101 |  0.112 |
| Basaltus         | 1.05 |                5,606 to 6,213 |                        0.00134 |  0.108 |
| Onyxia           | 1.40 |                6,190 to 6,900 |                        0.00101 |  0.115 |
| Onyxia           | 1.05 |                4,647 to 5,182 |                        0.00134 |  0.115 |
| Bandalar         | 1.40 |                4,917 to 5,521 |                        0.00103 |  0.123 |
| Bandalar         | 1.05 |                3,703 to 4,141 |                        0.00136 |  0.118 |

- The mod: base damage falls to 0.75 of its value with the mod, 1.05 / 1.40, on every boss. The top attack power falls
  from 450 to 337 in the same ratio, so a boss's own attack power is 321 at level 63.
- Attack power: each point adds the same damage under either mod, so the share of the minimum rises from 0.00102 to
  0.00136, 0.00102 times 1.40 / 1.05. Before the mod it is 0.00143 of the minimum.
- Ancient of Decay's own base: 6,779 / 1.40 = 4,843 to 7,567 / 1.40 = 5,405; 5,098 / 1.05 = 4,855 after the hotfix.
- Swing timer: Ancient of Decay's common gaps are 3.0 and 3.6 s, and 1.8 and 2.15 s. 3.6 s is the 3.0 s swing under a
  20% attack speed slow. The short gaps are 60% of each, a swing hastened by a parry.
- Other Hyjal bosses: Gharalis, Old Gloomlurker and The Wild King also swing 0.75 as hard after the hotfix, and Gharalis
  and Old Gloomlurker fit 0.00132 to 0.00141 after it and 0.00098 to 0.00101 before it.
- Dungeon mobs, before the hotfix: melee mobs of level 54 to 61 gain about 0.00135 of their median base swing per point,
  and melee raid mobs about 0.00095. Mobs with mana read 0.00131 in dungeons and 0.00106 in raids.

## Healing on the tanks

Take the warriors, paladins and druids that tank Ancient of Decay after the hotfix, 20 kills per class. Divide by the
time the tank is being hit. Count overhealing in the healing. The cadence is the median gap between other players' heals
on the tank. The variation is twice the distance from that median to the 75th percentile. The table gives medians over
tanks.

| Class   | Damage taken / s | Healing / s | Healing / damage taken | Cadence | Variation | Absorbs | Inspiration |
| ------- | ---------------: | ----------: | ---------------------: | ------: | --------: | ------: | ----------: |
| Warrior |              972 |       1,340 |                   1.33 |  0.58 s |    1.27 s |    0.9% |         62% |
| Paladin |              960 |       1,239 |                   1.28 |  0.71 s |    1.53 s |    8.0% |         52% |
| Druid   |            1,037 |       1,209 |                   1.23 |  0.63 s |    1.42 s |    1.3% |         47% |
| All     |              998 |       1,267 |                   1.26 |  0.63 s |    1.45 s |    3.3% |         53% |

- Inspiration: the uptime counts Ancestral Fortitude too.
- Overhealing: 32% of the healing, the median over all 60 tanks.
- Damage: before the hotfix, melee was 53% of it, Putrid Strike (physical) 17%, and Nature damage the rest. The hotfix
  cuts the melee, so damage taken falls 15%, not 25%.

## Reports

Before the hotfix:

`19Yr8Hw26F4QMVRZ`, `1nwD739NkAFq2Wgv`, `2xQvNXWMyz4dJRam`, `3tpjb1y9FAWKBkx8`, `4ANrWymXaZp6Kk1P`, `4tYzPqnHwKcdLFZB`,
`6jpwtBAfyCPTYM29`, `8n72xaH3bTXJv4Fd`, `9WZNX2qkdPTy3QzD`, `CF2PdR34XqArZvTG`, `DJ1jgYPWVdQ7fhaT`, `Da839QbKnJG6VBWc`,
`DaH2vZt3FbLJKWBn`, `FPYMTJ9jf6d1a3yG`, `GDxXvBZRp9gqw4cK`, `GWVwTaBFx2b6Dvk8`, `Gd3LY2V7hXfTA8t4`, `JvDAcjk9X8L2r43h`,
`K2qzLJ8McTmBfdnN`, `KGr4AYhJ7MHDQgR9`, `KZ4Nm7t1XJaBnyvD`, `L7Mwq6zFHDAhQd3v`, `LjPhkpVDtR1v72bc`, `Ly42hMWvZzK6Pd93`,
`MZ3rmfYV1NAG8ayh`, `N1ZY83q6fFxBGA2V`, `N6pH4qGg9vhWXbzA`, `NnytbzYPVW1DgZpF`, `NqK6M4DWtm1v9PAa`, `NwGJtB7ZhA91PVWj`,
`Q6YMyRAtjJ7Zdkhn`, `RKH8AWfcb1P9VwYh`, `RPBgwh8QX23LkzTm`, `RrWqjc1kdMhm24Az`, `RtZpHFwMfAhBcLja`, `TxVw1NjBz9Zcda4h`,
`VLFBPMyKXjqZH6Ab`, `WKvMqQ2xa14cjn8f`, `Y4avcBZFrxnq3LPz`, `Y6NFHhm9BfL3TnAz`, `ZTbjkKVG4nAXQhrg`, `ZW3Bp7C8VTvDqxkh`,
`aCqJc761HkvWVpDR`, `b6NVcrQ9DAHGY1C3`, `bmRrkWdp8GVQ6ygZ`, `da8D9yMZCTJPvQr3`, `fcjmJ4VrPxBTXCZa`, `mY8tgkXvwy1JqxzT`,
`n1G4WBHqybphQtNP`, `n4NYJv72tp9QHaWA`, `nLVjCPMcy3DRQdrW`, `nVCmdZjhgQM296T7`, `pF1bXzT4kPQ9NCHM`, `pZcAqkvaP8TBMtN4`,
`q1PdWTJCjgRAQDVH`, `qQN1zTnvdLfGDw3F`, `rRHFmtvQpkyWdxaN`, `tbmBZdcGgvD6pjXK`, `wt2pD1mQkC697znH`, `yC18DTZV2LQqx9mr`,
`yRc8FTK3pt7DdnLP`, `z3qW4GJ8r9TPZbY1`.

After it:

`1cjDWRF6vpr7kHJT`, `1dDMrgPQRHz9hcp2`, `2GzpFY3HtLqj6DKy`, `2PJYNmdwztQVjnXL`, `2kPCwxNpAhvfQzWL`, `4rQCjPNazLJHAqvx`,
`972ZxCtdTyWvN4kp`, `9Lm3qvQ27xVbwrRf`, `AfQkvYraNgZm93X2`, `AmCw9qzp82R4cvdh`, `AtBwhFJpy2Q614P9`, `BVb2a1m3fM7G8KWH`,
`BX4Rr1WHqxGDztcd`, `Bnry47A92FLDVJkz`, `ChH9J1WPBc7p2fLZ`, `CqXxnhvwgGQDNbJ7`, `D3G1HvZ9XdAgaQFY`, `DGw1jLmv3JzPqXBd`,
`FXzhY491AcMC6wt2`, `G8tMpgQKkmLrn4CR`, `GT81Yr9L4PjkfZc2`, `GVvtYpN1BznrDgyR`, `GhqJ9n43xkaARpLg`, `H3kBWprw7xf2V16h`,
`HnZq1aAQw974vVf6`, `LYn7GaRHDvgMBxW2`, `MGcxyd8tNqfp79Hj`, `MVH2dkrJjQvnDzWh`, `MXPRz2JZCHbykNTY`, `MZgRvXh6JTfzbwVn`,
`MtQJ4g1hGFwRvqTz`, `P739NxdBkp41QaLD`, `PG6JVvBdmQxkya9M`, `PqApQjtdZbX1c8kR`, `Q4VMNqyLRdDw8B6x`, `RgkTKP4rnxV86jGy`,
`VF9nkAw2DYG7RzPN`, `W8z6NmA2h1KbDR9J`, `WgdrfTX79pk2Cvj3`, `WjDNF6zyaZ82JvdT`, `WmyV4DzcpGQn78Cw`, `XCnfZvBxG9j3b6hg`,
`XJDCmAx8tGvHYgNy`, `Y3rAtQDNRVm271yH`, `YCqFpbjMXRB2wNQ9`, `YHNjh2GrzdRfyVv3`, `Z36FRBLDkpwc9T47`, `ZDTYKLRCMv63NdJQ`,
`byFj6rR7vGPYmqTh`, `cHjbXL14KwNqPt9h`, `caZ7VMvJ68PQAmW2`, `cn1hLkG76BTWQXZf`, `f42VTWQpNP7Zw3X8`, `fBghNCyDx8c6RJnT`,
`fLBnp1tTKqWAHv6R`, `fdAaLNJkrRK6mwYv`, `gMKhTywx4nb2RfJV`, `gPd98jb17kv3tycX`, `gZHzPb79Fk864jCr`, `gZWm43Hv7qJzhcbK`,
`gcQXFnxM4p7PZ83k`, `hFf7V1mqGx9bNcPZ`, `jMDLXtTy4B21fzm7`, `k8fHzRJ6ZAGVn9q3`, `kHp6PnxafKq1RLJb`, `kWbnx7MvJQfpyq4t`,
`mAr3fhwFZYz9kWbP`, `mFxLB4W8KPNGcrny`, `mcRx7AghpzdyJVwD`, `mzR34KLfFQbgA1Zc`, `p2rfYGRacZB9FkKy`, `p81GrQdLqN7b9yAB`,
`rbRkTM8nBv2yPNW3`, `rfnGWtY1XzPhRHgb`, `tBKDm3hv7f9p2kdN`, `th4GT3RNLn9BwJzW`, `vQmKkzwY2Xr89tVF`, `vdJN2KTRA9wHMBaL`,
`w4cpdakJzxA3yK7P`, `wMyCTD4Hh1BnNKvA`, `wrjDatP927RMBmb1`, `xMQ2WGjLXh6wZBDy`, `xQDh9mbkTrFfjtqg`, `zCMKZ4LJcAVx7m9P`.
