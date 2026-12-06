# EV-0139: Deep Wounds ticks from the average damage of the weapon that crit

- Claim: an off-hand crit starts Deep Wounds, and the bleed is sized from the off hand's average weapon damage without
  the off-hand damage penalty; main-hand swings, main-hand abilities and Windfury Totem hits size it from the main
  hand. Attack Power and the warrior's damage bonuses do not count. A Thunder Clap crit starts no bleed.
- Sources: combat logs. A level 60 dual-wield Fury warrior in an Upper Blackrock Spire group with Windfury Totem
  (2026-11-16); a level 30 dual-wield warrior in Duskwood (2026-10-13); bystander warriors in the logger's own logs
  2026-11-08 to 2026-11-16. Thunder Clap: 24 Warcraft Logs reports, listed in its section.
- Game build: 1.60.1 as the log header states it; the build number and hotfix were not recorded.
- Date: 2026-10-13 and 2026-11-08 to 2026-11-16
- Pull request: #1077

`SWING_DAMAGE` has no hand field. So take a swing's hand from its base damage. A dual wielder's swings fall in two
clusters. The `SWING_MISSED` lines do carry the off-hand flag and confirm the warrior dual-wields. Count a crit only
when its target had no Deep Wound from that warrior and the crit did not kill. The first condition is needed because a
refresh logs no aura event.

Take only crits whose target is in log range. Leave out a swing whose `SWING_DAMAGE_LANDED` twin is missing, because the
log drops the target's aura events with it.

## Which crits start the bleed

`SPELL_AURA_APPLIED` 412609 within 150 ms of the crit, on targets without the bleed:

| Crit               | Level 60 warrior, 2026-11-16 | Other dual wielders, 2026-11-12 to 11-14 |
| ------------------ | ---------------------------- | ---------------------------------------- |
| Off-hand swing     | 17/17                        | 4/4                                      |
| Main-hand swing    | 16/16                        | 4/4                                      |
| Windfury Totem hit | 7/7                          |                                          |
| Whirlwind          | 76/76                        | 12/12                                    |

Off-hand swing crits with no other crit by the same warrior on that target within 150 ms: 16/16, and 5/5 for Windfury
Totem hits. Bystander warriors' one-hand and two-hand swing crits: 183/183.

## How large the ticks are

Take the first tick of each application that no later crit refreshed before that tick. The level 60 warrior's weapons,
from the log's `COMBATANT_INFO`: main hand 80–149 (average 114.5), off hand 73–136 (average 104.5). Deep Wounds 3/3 is
60% of the average over 4 ticks. 17.2 logs as 17 and 15.7 as 15. Whirlwind's strikes split by base damage, and the
off-hand strike's base is below 300.

| Started by           | n   | Logged first tick   | Main hand's share | Critting weapon's share | Off hand with its 50% penalty |
| -------------------- | --- | ------------------- | ----------------- | ----------------------- | ----------------------------- |
| Main-hand swing      | 10  | 17 (one 18, one 26) | 17.2              | 17.2                    |                               |
| Cleave               | 7   | 17–18               | 17.2              | 17.2                    |                               |
| Windfury Totem hit   | 1   | 17                  | 17.2              | 17.2                    |                               |
| Off-hand swing       | 10  | 14–16, median 15    | 17.2              | 15.7                    | 7.8                           |
| Whirlwind, main hand | 16  | 17 (13 of 16)       | 17.2              | 17.2                    |                               |
| Whirlwind, off hand  | 24  | 15–16 (22 of 24)    | 17.2              | 15.7                    | 7.8                           |

When both of a Whirlwind's strikes crit in one batch, the two amounts add up. The first tick reads 32 (6 of 8) or 36,
against 17.2 + 15.7 = 32.9. The main-hand swing that ticked 26 is not explained.

The level 30 warrior (main hand average 46.5, off hand 4.7): main-hand crits tick 6 (n 26), off-hand crits 1 (n 14 of
15). The main-hand rule would give 6 for both. The off hand's share is 0.7 a tick, which logs as 1, so how the game
rounds a tick below 1 is not settled.

## Damage bonuses

Death Wish (12328, +20% physical damage done) does not scale the ticks, neither at the application nor while the bleed
ticks. The level 60 warrior's first ticks, single-crit applications as above, with Death Wish up at the application:

| Started by     | Without Death Wish | Under Death Wish | +20% |
| -------------- | ------------------ | ---------------- | ---- |
| Main-hand crit | 17 (n 28)          | 17 (n 6, one 15) | 20.6 |
| Off-hand crit  | 15 (n 31)          | 15 (n 5)         | 18.8 |

One bleed ticked 45 and 45 across Death Wish ending between the two ticks.

Enrage, from four other warriors' logs (2026-11-11 to 2026-11-16), reads the same, but on ticks of 3 to 42. That is too
small a sample to rule on its own. Across Enrage starting or ending between two ticks of one bleed, the pairs read:

- 15 and 15.
- 13 and 13.
- 42 and 42.
- 25 and 25.

A fresh main-hand bleed ticks 6 under Enrage against 4, 6 and 6 without. An off-hand one ticks 3 under Enrage against 3
without.

## Thunder Clap

A Thunder Clap crit starts no bleed. Warcraft Logs wearer streams of 25 warriors who apply Deep Wound, in 24 reports
from 2026-11-10 to 2026-11-16. Count a crit when all of these hold:

- Its target had no Deep Wound event from the warrior in the 12 s before.
- Its target took Deep Wound from that warrior at some point in the report.
- The crit did not kill its target.
- The target took no other crit from the warrior within 150 ms.

The control is the same warriors' white swing crits within 20 s of a counted Thunder Clap crit. It stays below 100%
because the logs drop aura events of targets out of the logger's range.

| Crit                                    | Deep Wound applied within 150 ms |
| --------------------------------------- | -------------------------------- |
| Thunder Clap                            | 0 / 79                           |
| White swing, within 20 s of those claps | 70 / 94                          |

Reports: 176QTFWR8PtdfGZB, 1mRKL7Tb8qwjkgv3, 1yjwF8MxXqvtD4bT, 214ndcFyjpPM8wah, 2wMznDRvmkpbtHxA, 2ywhMnJq4Y3zaWtg,
3yM21KdFP7LnrBvx, 6v4wTWQkjb3Xd7mM, 9pMcvgxrQNfLZ7hd, CRDXNJwfamHWTx2K, FN8krKfCb3BXWmwV, Fz2wJmfGKPnvTy9h,
HmF9nyBdrvAL1wKt, HtQr7kYaNq9MGgvZ, MB1yTdQ9xmRXPaK8, MwVH1KQmak73NPd8, NXMZV9xjvWpB7GtP, P1yKzX3Q8NgFYxZH,
VLz78BfZyWa3Cxr2, VtjvpP8bwcgCYTXF, b1Lmt96A8wRxzKQT, mRxb9L2wNkMJTWXY, rnfRqHt9Vk8g1JB7, vZqVmLYQa6jwP3A9.
