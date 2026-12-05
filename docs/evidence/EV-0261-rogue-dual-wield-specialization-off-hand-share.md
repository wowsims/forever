# EV-0261: Rogue Dual Wield Specialization's off-hand damage

- Claim: a rogue's off-hand hit with Dual Wield Specialization 2/2 deals as much as a main-hand hit at the same weapon
  damage and attack power, the +100% off-hand damage of the talent's row (13715 rank 2), and with 0/2 half as much.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 00:09 to 2026-12-05 08:01 UTC, 73 rogues in 90 reports;
  2/2 after the switch in these 10: 9Bx2q3ynJvWAw6t7, K36T7FL4Pxw9bdDZ, KdR2CQp7Tcj1LMJh, KjncLwWr7XdyJ693,
  M3JCG1HkAXYg76pV, Nr1m9nwqPL8VJ2Gz, QM6RfqN8tPnLxm7r, WPYCtfqK8RzT67hN, k9ma2ynXNpPjvQr8, vW7nYmaK9q2Frgwx
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05, and the talents switched per
  player until about 06:25 UTC; a rogue's off-hand switched from 05:19 onward, as each entered an instance again
- Date: 2026-12-04 to 2026-12-05
- Pull request: not recorded

## Method

The swing timer gives each white swing its hand, so only rogues whose two weapons differ in speed by 1.3 times or more
count. Each non-crit swing with no overkill is read as its unmitigated amount over the middle of its weapon's roll plus
the weapon's speed times the sheet attack power over 14; the sheet attack power is the logged one less
floor(14 × the main hand's mean damage ÷ its normalization speed). A row is one rogue's fight, cut into 10-minute
windows, with 15 or more readings on each hand, and its value is the median off-hand reading over the median main-hand
one. The talent rank and both weapons come from the rogue's combatant info, which must agree before and after the row;
the rank is talent node 141297, and only ranks 0 and 2 show. A row is marked old or new by its own reading, not by the
clock.

| Rank, session          | Rows | Rogues | Reports | Off hand / main hand, 95% range |
| ---------------------- | ---: | -----: | ------: | ------------------------------- |
| 0/2, before the switch |   36 |      6 |       7 | 0.517                           |
| 0/2, after             |   16 |      6 |         | 0.510                           |
| 2/2, old reading       |  211 |     31 |      37 | 0.778, 0.774 to 0.781           |
| 2/2, new reading       |   33 |     10 |      10 | 1.060, 1.023 to 1.071           |

After the switch, 70 more rows of 19 rogues still read the old share, the last at 07:54 UTC.
Every group reads about 2 to 4% over its row's share, the 0/2 group at 0.51 against 0.50, from the swing reading's own
offset. Two rogues read in both states go from 0.769 to 1.010 and from 0.809 to 1.066.
