# EV-0287: Ancient of Decay's melee and the healing on his tanks

- Claim: Ancient of Decay swings every 3.0 s for 6,780 to 7,570 before armor and has 450 attack power, a raid boss's
  swing gains 0.00102 of its minimum base damage per point of attack power, and his tanks receive about 1.22 times their
  damage taken as healing.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000). Swings: 60 kills of Ancient of Decay, 47 of the
  Time-Lost Battalion (Basaltus) and 40 of Bandalar in Hyjal Summit, and 40 of Onyxia. Healing: 20 Ancient of Decay
  kills
  per tank class, from 42 reports. Dungeon mobs: 54 runs of 13 dungeons and raids. The Ancient of Decay reports are
  listed at the end. The other reports are too many to list.
- Game build: 1.60.1.71346, after the 2026-12-09 hotfix (push 114916). The logs are other players' public reports, and
  boss melee is set server-side, so a relog does not apply.
- Date: 2026-12-09 23:16 to 2026-12-10 06:45 UTC
- Pull request: #1513

## Swings

Take every melee swing a boss lands on a player. Read its `unmitigatedAmount`, the swing before armor and every other
reduction, crits and crushing blows included (EV-0275). Read the boss's attack power from the white hits on it. Count a
swing when the last reading in the 1.5 s before it and the first in the 1.5 s after it agree. 246 is 450 less the 204 of
a demoralizing debuff.

| Boss             | Kills | Attack power | Swings |    Min | Median |    Max |
| ---------------- | ----: | -----------: | -----: | -----: | -----: | -----: |
| Ancient of Decay |    60 |          246 |  1,249 |  8,501 |  8,905 |  9,256 |
| Ancient of Decay |    60 |          450 |    579 |  9,929 | 10,297 | 10,657 |
| Basaltus         |    47 |          246 |    694 |  9,316 |  9,715 | 10,125 |
| Basaltus         |    47 |          450 |    198 | 10,864 | 11,206 | 11,652 |
| Onyxia           |    40 |          246 |  1,914 |  7,738 |  8,084 |  8,437 |
| Onyxia           |    40 |          450 |    559 |  9,022 |  9,359 |  9,712 |
| Bandalar         |    40 |          246 |  2,008 |  6,190 |  6,478 |  6,750 |
| Bandalar         |    40 |          450 |    161 |  7,246 |  7,505 |  7,769 |

Draw one line through a boss's two minimums and one through its two maximums. Each line's value at 0 attack power is an
end of the base damage roll. Its slope is the damage per point of attack power. The spread is the high end over the low
end, less 1. Take the gaps between a boss's consecutive swings, 0.3 to 8 s apart, rounded to 50 ms.

| Boss             | Base damage at 0 attack power | Damage per attack power, min / max | Share of the minimum | Spread |
| ---------------- | ----------------------------: | ---------------------------------: | -------------------: | -----: |
| Ancient of Decay |                6,779 to 7,567 |                        7.00 / 6.87 |              0.00102 |  0.116 |
| Basaltus         |                7,449 to 8,284 |                        7.59 / 7.49 |              0.00101 |  0.112 |
| Onyxia           |                6,190 to 6,900 |                        6.29 / 6.25 |              0.00101 |  0.115 |
| Bandalar         |                4,917 to 5,521 |                        5.18 / 5.00 |              0.00103 |  0.123 |

- Attack power: the slopes of a boss's low and high rolls agree within 4%, so it adds the same damage to each.
- Swing timer: Ancient of Decay's common gaps are 3.0 and 3.6 s, and 1.8 and 2.15 s. 3.6 s is the 3.0 s swing under a
  20% attack speed slow. The short gaps are 60% of each, a swing hastened by a parry.
- Other bosses: Gharalis, Old Gloomlurker, Kathris and Astraea fit 0.00098 to 0.00107. Nythus and The Wild King fit
  0.00110 and 0.00108 from 6 and 3 kills. Bosses whose lowest swing sits far below the median give no fit.
- Dungeon mobs: the share is not the raid bosses'. Melee mobs of level 54 to 61 gain about 0.00135 of their median base
  swing per point, and melee raid mobs about 0.00095. Mobs with mana read 0.00131 in dungeons and 0.00106 in raids.

## Healing on the tanks

Take the warriors, paladins and druids that tank Ancient of Decay, up to 20 kills per class. Divide by the time the tank
is being hit. Count overhealing in the healing. The cadence is the median gap between other players' heals on the tank.
The variation is twice the distance from that median to the 75th percentile. The table gives medians over tanks.

| Class   | Damage taken / s | Healing / s | Healing / damage taken | Cadence | Variation | Absorbs | Inspiration |
| ------- | ---------------: | ----------: | ---------------------: | ------: | --------: | ------: | ----------: |
| Warrior |            1,203 |       1,518 |                   1.28 |  0.68 s |    1.49 s |    3.4% |         87% |
| Paladin |            1,164 |       1,519 |                   1.26 |  0.65 s |    1.35 s |    7.2% |         63% |
| Druid   |            1,221 |       1,441 |                   1.21 |  0.75 s |    1.40 s |    2.8% |         58% |
| All     |            1,178 |       1,485 |                   1.22 |  0.73 s |    1.36 s |    4.0% |         67% |

- Inspiration: the uptime counts Ancestral Fortitude too.
- Damage: melee is 53% of it, Putrid Strike (physical) 17%, and Nature damage the rest.
- Melee alone: while he swings at them, warriors take a median 598 per second, paladins 560 and druids 722.

## Reports

- Ancient of Decay reports: `19Yr8Hw26F4QMVRZ`, `1nwD739NkAFq2Wgv`, `2xQvNXWMyz4dJRam`, `3tpjb1y9FAWKBkx8`,
  `4ANrWymXaZp6Kk1P`,
  `4tYzPqnHwKcdLFZB`, `6jpwtBAfyCPTYM29`, `8n72xaH3bTXJv4Fd`, `9WZNX2qkdPTy3QzD`, `CF2PdR34XqArZvTG`,
  `DJ1jgYPWVdQ7fhaT`, `Da839QbKnJG6VBWc`, `DaH2vZt3FbLJKWBn`, `FPYMTJ9jf6d1a3yG`, `GDxXvBZRp9gqw4cK`,
  `GWVwTaBFx2b6Dvk8`, `Gd3LY2V7hXfTA8t4`, `JvDAcjk9X8L2r43h`, `K2qzLJ8McTmBfdnN`, `KGr4AYhJ7MHDQgR9`,
  `KZ4Nm7t1XJaBnyvD`, `L7Mwq6zFHDAhQd3v`, `LjPhkpVDtR1v72bc`, `Ly42hMWvZzK6Pd93`, `MZ3rmfYV1NAG8ayh`,
  `N1ZY83q6fFxBGA2V`, `N6pH4qGg9vhWXbzA`, `NnytbzYPVW1DgZpF`, `NqK6M4DWtm1v9PAa`, `NwGJtB7ZhA91PVWj`,
  `Q6YMyRAtjJ7Zdkhn`, `RKH8AWfcb1P9VwYh`, `RPBgwh8QX23LkzTm`, `RrWqjc1kdMhm24Az`, `RtZpHFwMfAhBcLja`,
  `TxVw1NjBz9Zcda4h`, `VLFBPMyKXjqZH6Ab`, `WKvMqQ2xa14cjn8f`, `Y4avcBZFrxnq3LPz`, `Y6NFHhm9BfL3TnAz`,
  `ZTbjkKVG4nAXQhrg`, `ZW3Bp7C8VTvDqxkh`, `aCqJc761HkvWVpDR`, `b6NVcrQ9DAHGY1C3`, `bmRrkWdp8GVQ6ygZ`,
  `da8D9yMZCTJPvQr3`, `fcjmJ4VrPxBTXCZa`, `mY8tgkXvwy1JqxzT`, `n1G4WBHqybphQtNP`, `n4NYJv72tp9QHaWA`,
  `nLVjCPMcy3DRQdrW`, `nVCmdZjhgQM296T7`, `pF1bXzT4kPQ9NCHM`, `pZcAqkvaP8TBMtN4`, `q1PdWTJCjgRAQDVH`,
  `qQN1zTnvdLfGDw3F`,
  `rRHFmtvQpkyWdxaN`, `tbmBZdcGgvD6pjXK`, `wt2pD1mQkC697znH`, `yC18DTZV2LQqx9mr`, `yRc8FTK3pt7DdnLP`,
  `z3qW4GJ8r9TPZbY1`.
