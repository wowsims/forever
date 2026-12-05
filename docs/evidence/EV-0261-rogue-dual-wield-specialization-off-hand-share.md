# EV-0261: Rogue Dual Wield Specialization's off-hand damage

- Claim: with Dual Wield Specialization 2/2 a rogue's off-hand white swing deals as much as a main-hand one at the same
  weapon damage and attack power, the talent's +100% off-hand damage (13715 rank 2); with 0/2 it deals half as much.
  Off-hand specials are not measured.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 00:09 to 2026-12-05 08:01 UTC, every fight of 73 rogues in
  90 reports; 2/2 in these 10: 9Bx2q3ynJvWAw6t7, K36T7FL4Pxw9bdDZ, KdR2CQp7Tcj1LMJh, KjncLwWr7XdyJ693, M3JCG1HkAXYg76pV,
  Nr1m9nwqPL8VJ2Gz, QM6RfqN8tPnLxm7r, WPYCtfqK8RzT67hN, k9ma2ynXNpPjvQr8, vW7nYmaK9q2Frgwx; 0/2 in these 11:
  4qVRhMFzrgPJ8TCB, 6pkcTW8fRwB2avKN, 9XQCDJGgr8PL1nKk, KdR2CQp7Tcj1LMJh, R7GfynY4ZxA6cV9W, TtQ9f3yKxzDFBGm2,
  VYBcftrx6N8GmHKk, nKVMND14wTdPz3qJ, ncBkYLJMxzWDrp8h, vDmzQNBcMnpRGCtw, wBMntyfcxmW4KZCD
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05; rogues' off hands switched from
  05:19 onward, and the one rogue read on both sides switched on entering an instance again; the hotfix push each player
  ran is not recorded
- Date: 2026-12-04 to 2026-12-05
- Pull request: #1416

## Method

The swing timer gives each white swing its hand, so only rogues whose two weapons differ in speed by 1.3 times or more
count. Each non-crit swing with no overkill is read as its unmitigated amount over the middle of its weapon's roll plus
the weapon's speed times the sheet attack power over 14; the sheet attack power is the logged one less floor(14 × the
main hand's mean damage ÷ its normalization speed), 2.4 for a one-hand weapon and 1.7 for a dagger. A row is a 10-minute
window of one rogue's fight with 15 or more readings on each hand and a main-hand reading over 0.6, and its value is the
median off-hand reading over the median main-hand one. The talent rank and both weapons come from the rogue's combatant
info, which must agree before and after the row; the rank is talent node 141297, and only ranks 0 and 2 show. A 2/2 row
counts once its own reading shows the switch.

| Rank, state            | Rows | Rogues | Reports | Off hand / main hand, 95% range |
| ---------------------- | ---: | -----: | ------- | ------------------------------- |
| 0/2, before the switch |   36 |      6 | 7       | 0.518, 0.512 to 0.520           |
| 0/2, after             |   16 |      6 | 6       | 0.510, 0.493 to 0.519           |
| 2/2                    |   33 |     10 | 10      | 1.062, 1.026 to 1.070           |

Every group reads 2 to 6% over the talent's share, the 0/2 groups at 0.51 against 0.50, from the swing reading's own
offset. On a dagger main hand the log over-reports attack power (EV-0086), so rows with one read the sheet attack power
too high and both hands low; the hand whose reading holds the larger share of attack power drops more, which can move
a row's ratio either way. The one rogue read on both sides of the switch rises 1.31 times.
