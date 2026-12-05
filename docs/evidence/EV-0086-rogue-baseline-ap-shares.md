# EV-0086: Rogue attack power shares for Eviscerate, Garrote, Rupture and the poisons

- Claim: each share is its base share, 0.04 attack power a point per combo point for Eviscerate, 0.03 for Garrote, the
  sim's table for Rupture, 0.009 for each Deadly Poison tick and stack and 0.01 for Instant Poison, times the raise
  build 1.60.1.71309 gave its spell's base damage: 1.113, 1.185, 1.175, 4/3 and 1.205.
- Sources: in-game tests; the Instant Poison share was confirmed by a tester; nothing else recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #140, whose body reads "Includes all talents and spells and default APL"
- Later count: Deadly Poison, §Count of the 2026-11-24 log
- Later count: the raise of every share, §Count of the 2026-12-04 to 2026-12-05 reports

The Eviscerate and Garrote shares are marked as estimated from in-game tests. The Instant Poison share is marked as
confirmed by a tester. No counts were recorded.

## Deadly Poison

- Count: §Count of the 2026-11-24 log
- Count: §Count of the 2026-12-04 to 2026-12-05 reports

## Count of the 2026-11-24 log

- Sources: combat log `WoWCombatLog-112426_191754`, one level 60 rogue, three Scholomance runs
- Game build: 1.60.1.71091; the hotfix push and whether the player relogged after it not recorded
- Date: 2026-11-24 19:17 to 23:25 UTC−5 (2026-11-25 00:17 to 04:25 UTC)
- Pull request: #1219

The talent sets are EV-0192's. The third run's combat set takes Venom and Improved Poisons 4/5, and the others neither.
Each Deadly Poison IV tick (18 a stack in build 1.60.1.71091) is read by its base amount, before crit, with the stacks from its
aura events, outside Venom's buff and leaving out ticks partly resisted, absorbed or killing. The attack power is the
character sheet's: the logged attack power less 14 times the main-hand weapon's damage per second, 620 for this sword.
The per-stack amount is the slope of the ticks over 1 to 5 stacks.

| Part                 | Ticks | Sheet attack power, mean | Per stack | 71091 formula, 18 + 0.009 × attack power | Read / formula |
| -------------------- | ----- | ------------------------ | --------- | ---------------------------------------- | -------------- |
| First run, combat    | 471   | 912                      | 26.09     | 26.21                                    | 0.995          |
| Second run, subtlety | 305   | 844                      | 25.38     | 25.59                                    | 0.992          |
| Third run, combat    | 58    | 857                      | 25.23     | 25.71                                    | 0.981          |
| Third run, subtlety  | 121   | 832                      | 25.74     | 25.49                                    | 1.010          |

The two large parts differ by 68 attack power and by 0.71 a stack, where a 0.009 share a tick gives 0.61 and the same
share spread over the 4 ticks gives 0.15, so the share is per tick and no multiplier sits on top of it. At every stack
count from 1 to 5 the ticks read about 2 under the stacks times the formula (24.4 against 26.2 at one stack and 128.6
against 131.0 at five in the first run); that offset is not explained.

## Count of the 2026-12-04 to 2026-12-05 reports

- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 00:09 to 2026-12-05 08:01 UTC, 154 level 60 rogues; 234
  reports hold hits before the switch and these 42 after it: 3tXH8JBbWqx2Fw7p, 4qVRhMFzrgPJ8TCB, 6ftHXR1yFqnP9dMG,
  7Z9tYX1cCGJbB6yD, 7zLWNRMPTmnpVj8v, 8hfXrM6KzAJZgqQD, 9PhX8y6c3fHtMC7W, Av3XyY2ntC7MdDPg, FawhV1XRTm4Jgb7A,
  FdkL6m7rbwfzHRGp, Gf84XZwBD9Y7byNr, GkqFpyv8Kb2wNa6Z, H1gYVyZkKcQ7vtba, HKagX1LC3MbdFYrw, KBnyQzmbDqkcZAN8,
  KdR2CQp7Tcj1LMJh, KvwdHTjmzkcfAP6X, NnHpC1G6MkBmLq7T, QVGXyZ3Jjq9vTzLm, QgNmr798GBkjLRqf, RtPdYLKhcmBHf97G,
  VnZgNTAJCzrqwG3m, WBwYcJLyDbPVkgGQ, WkD9X7dnMTz3ZhKy, XjmatVh1RvJ3g2y6, YGZFV37KtMX9B1Hk, ZB8dwayHkT1CVPhf,
  azp7qcdm9xFhybtP, bjx1GLvgXr4czfyD, bqQPJz2v4CMtw6hy, dkvrchwpKMzCNR9m, f2DA1MZK7Gb3JgRr, gCAaMBxkcqjnmJzX,
  hYAjLkTZNgFtpV21, k9ma2ynXNpPjvQr8, mPKCjbByhkaAt4Wp, p32fnYt9Bcq6PKvh, vbLDFya3r2BCpTwx, wfm8QXdgk24JMxCz,
  wp6NnDj8v2MYQBAg, xFpDQCy8am2AM1kh, yRrNHZVhCb9PQn2A; and combat log `WoWCombatLog-120426_220151`, one level 60
  rogue, Blackrock Spire
- Game build: 1.60.1.71309. Its values reached each player between 05:07 and 05:09 UTC on 2026-12-05; the rogue of
  the combat log took them on entering the instance again at 05:08 UTC, with no relog
- Date: 2026-12-04 to 2026-12-05; the combat log 2026-12-04 22:01 to 2026-12-05 00:43 UTC−5 (03:01 to 05:43 UTC)
- Pull request: #1415

The reports compare each rogue with themselves before and after the switch, at the same talent ranks. Each session (one
rogue's hits in a report with no 4-minute gap) is marked old or new by its own values, not by the clock, and the hits
from 05:06 to 05:12 UTC are left out. Only non-crit hits of rank 8 Eviscerate at 5 combo points, Garrote rank 6,
Rupture rank 6 at 5 combo points, Deadly Poison IV a stack and Instant Poison VI count, taken before armor, with no
partial resist, at level 60. The attack power is the sheet's, the logged attack power less 14 times the main-hand
weapon's damage per second. After the switch some rogues' Eviscerate kept Aggression's old 15% until a gap in their
log, and those sessions count as they are; sessions with the new 30% are divided by 1.30 / 1.15, since Aggression and
Coup de Grace multiply.

The combat log reads each hit's amount before modifiers and crit, at the attack power of the rogue's last cast: a
straight line for Rupture at each combo point count, Garrote and Instant Poison, read at 1750 logged attack power, and
Eviscerate's mean, at a mean of 1739 logged attack power before and 1754 after.

If only the base had risen and the share had stayed, each ratio would read the "share kept" column. For the reports it
puts the sim's base share on both bases; for the combat log it puts the attack power part read before the switch on the
new base: (new base + old part) / (old base + old part).

| Spell, reports                     | Rogues | After / before, 95% range | Share kept | Base raise |
| ---------------------------------- | ------ | ------------------------- | ---------- | ---------- |
| Eviscerate                         | 16     | 1.116, 1.105 to 1.127     | 1.095      | 1.113      |
| Eviscerate, Aggression's new value | 9      | 1.119, 1.111 to 1.129     | 1.093      | 1.113      |
| Instant Poison                     | 39     | 1.203, 1.196 to 1.209     | 1.182      | 1.205      |
| Deadly Poison, a stack             | 25     | 1.335, 1.313 to 1.357     | 1.222      | 4/3        |
| Garrote                            | 18     | 1.191, 1.174 to 1.209     | 1.135      | 1.185      |
| Rupture, 5 combo points            | 3      | 1.136, 1.07 to 1.17       | 1.114      | 1.175      |

| Spell, combat log          | Hits before / after | After / before | Share kept | Base raise |
| -------------------------- | ------------------- | -------------- | ---------- | ---------- |
| Eviscerate, 5 combo points | 71 / 32             | 1.112          | 1.079      | 1.113      |
| Instant Poison             | 737 / 208           | 1.209          | 1.185      | 1.205      |
| Garrote                    | 885 / 430           | 1.187          | 1.116      | 1.185      |
| Rupture, 3 combo points    | 44 / 65 casts       | 1.173          | 1.082      | 1.174      |
| Rupture, 4 combo points    | 57 / 17 casts       | 1.175          | 1.086      | 1.174      |
| Rupture, 5 combo points    | 33 / 11 casts       | 1.174          | 1.089      | 1.175      |

Every ratio fits the base raise and none the kept share, save the three rogues of Rupture in the reports, which the
combat log's 227 casts settle. The Rupture ticks above the base read the same from 3 to 5 combo points, 55 to 57
before and 64 to 67 after. The count reads the raise alone, not the base shares.
