# EV-0257: Frost Oil's and Shadow Oil's hits gain their per-level points from BaseLevel

- Claim: the hit of Frost Oil (350025) and of Shadow Oil (350026) gains its per-level points from level 0, its
  BaseLevel, up to its MaxLevel, not from its SpellLevel (8 and 12): before spell power Frost Oil's hit lands for 39 to
  44 and Shadow Oil's for 63 to 72, where counting from SpellLevel would give 33 to 38 and 52 to 61.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the oil user's own events in 53 reports for Frost Oil
  and 69 for Shadow Oil, one player in each, 121 reports in all, listed under §Reports
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date. 70888 was listed from 2026-11-10 15:11 UTC in the US and
  2026-11-11 02:19 UTC in the EU, so the one report starting between those, at 2026-11-11 00:31 UTC, ran 70862 if it
  is an EU report. The hotfix each player ran is not recorded.
- Date: Frost Oil 2026-11-11 to 2026-12-02, Shadow Oil 2026-11-15 to 2026-12-02
- Pull request: #1383

## Method

A hit is a normal hit of the spell by the player, not a crit, with nothing resisted or absorbed. That gives 6,523
hits of Frost Oil and 3,114 of Shadow Oil.

The roll before spell power is the base points spread by half the Variance either way, each end rounded. It adds the
per-level points for each level counted, the low end rounded down and the high end up. The rolls are:

- Frost Oil: 33 ± 2 plus 0.7 a level.
- Shadow Oil: 52 ± 4 plus 0.9 a level.

Do not read the players' levels. Take each player at or above MaxLevel (12 and 17) for the ranges. So counting from
level 0 adds 8.4 and 15.3, and counting from SpellLevel adds 2.8 and 4.5. Both spells took spell power (0.269 and 0.56
of it in the game files) when these reports ran. Hotfix push 115203 removed both coefficients. The count does not read a player's spell power, so the hits above both ranges stay unread.
Both spells state BaseLevel 0, so the count tells level 0 from SpellLevel. Two cases are not measured:

- A spell whose BaseLevel lies above 0 and below its SpellLevel.
- A rank granted at level 60, such as Conjure Water rank 8 (468766).

| Spell      | Hits from level 0 | Hits from SpellLevel | Hits below both | Players | Player medians from level 0 | Player medians from SpellLevel | Player medians above both |
| ---------- | ----------------: | -------------------: | --------------: | ------: | --------------------------: | -----------------------------: | ------------------------: |
| Frost Oil  |  2,570 (39 to 44) |        84 (33 to 38) |              54 |      53 |                          15 |                              1 |                        37 |
| Shadow Oil |    846 (63 to 72) |        94 (52 to 61) |              37 |      69 |                          15 |                              1 |                        53 |

The hits by amount around the two ranges:

| Spell      | Amount: hits                                                                                                      |
| ---------- | ----------------------------------------------------------------------------------------------------------------- |
| Frost Oil  | 36: 13, 37: 13, 38: 25, 39: 174, 40: 447, 41: 601, 42: 615, 43: 515, 44: 218, 45: 123, 46: 102                    |
| Shadow Oil | 60: 18, 61: 15, 62: 26, 63: 58, 64: 84, 65: 104, 66: 89, 67: 96, 68: 96, 69: 100, 70: 118, 71: 73, 72: 28, 73: 30 |

## Reports

1aqH87dcWVpCAR49, 3Qfc9mXPrC4LvAYa, 3k79xHW6ANPhdCnB, 3r2Lc17kjdyNJbhY, 3xYFXGpKCwrfgjdR, 4LVh8gpZv1Hc793R,
4MmPTkfjFHbYZKny, 4dFmR3AMLYTJwcN2, 69BT1jX4RtDYCQm3, 6FWCxmqzAXPR7brh, 6Jj7fMNz1XwvG4bD, 78f2kXWKMghGVxLc,
82kbLgVtYWaHAzqx, 8fhXAcD9gCQqMPzw, 96cP7tanHACXTdJ3, 9gAyThvWbV3fnaQJ, 9ypfqvHW6CnKQYzZ, BAGmWcnTxrM9jHFa,
C18pcNtwj4aRDbQk, CAtzWPVnRpTaZNK2, CNkxD7BJgWvdyGH9, CV1DwP4Bct23AzGY, Cn24Mz8tqAcTbpmZ, CvXgHtfw2TAx4kWy,
D4pMwLagy7bXWQGP, DHPyhJnbxVXwqL81, DfMFk4WnxwYQ9Jjy, Dk9nht8jaqMC7JBV, Dr8kfAv94CKQdtXm, DyCTVw2vH7qRWL3G,
F6xzGf7yYnDXhkrP, FPbDzv18kpx3GWjN, FRaW4pvYHc6tfVAN, G4pgH7K2W6VhFAdb, G9NmY7ARvHKyb8Cn, GCTBJQDqh1RywZ2M,
GKJg97XZzB3hPLmF, GRF4brLcWktdQ9zy, GXmnxzAfNabcMB6Z, H3TqYxR1k4phg2yw, H813VqJGAjyak7YT, H9zWjDmtYqJPLwcQ,
HkynYAjBCvN19rmh, KDaNT2AhXZ8xymqH, KhRvX9dMryYQ8T6c, LJKatxPjfDqWwFhQ, LNbjwpJhRTZzGP3C, LNkzZDmPG9CKw8vV,
N7hTxqrzCkmWY1gL, NrnDjX89MqWzh4Bt, P7N9YcF2H6vz4KZh, P9jxQmbVBwKYdqCM, PCW1JNXVx2B8nDyh, PMqKcQyA6ak7Lb9Z,
QHqPwymAX4rLv6at, R9JmTLqfBQwXhH6b, RFGVCxDvb8mf2dPT, RP9DyLmfGQNpbHh6, RZXGr61cVWvALTCP, Rf46XG9WapPqjYrk,
Rk1qQxgLcZPmpBaf, TndajWC3c76QymF4, V46zckLwTBpMAYfC, VLz78BfZyWa3Cxr2, VW6NT73MXFw8r4CQ, Vvhkgc1rpfDFjLZX,
W4X1hvLP3yrfdxCZ, WFMjbyKYzvfNkPhH, WfKv2TphtRrzNA3d, WhzNZmB1VpkFLnJ4, XJxYHW6agjNRnKPB, XcTRLaV3N1YrtH9d,
XrkzTt6f1CnxypRv, Y6LGBHaq8AVfjQrn, YD9Gh6VKA1WgtNMx, YFcHyxv1d2Zt9qVj, ZDYjbLwfJTaV4GHq, ZKazBd6RDqvhXHQG,
ZMp73LDNGr26hAqc, ZRBV9yATwxar8Dd2, Zt39p2gFrGXTayMh, ZyaFBXWLK2Rd8fqm, a2MybmTGLPr9AtqB, a8Yb2TZygdRnzDFL,
aVRjFpT61ZAfMWHB, adzWfghGTA3pLnJX, b9B4aC82PXYypWLq, cXZVw2Pyhd8kWYpH, dJnLqGK6kwHvBabm, fL8Aaxjkt9yhVqz6,
g6kmKP3bwVJv2pMh, gBDMLv8J1K7nqkpd, kCQ1jFKvZDzfgPbR, kfRJ3FaGxm6hXcQz, m7MZtW4ALTQz6aRr, mGAwDvzjyVTtbnpK,
nAG4rP3Qbv7xmYCy, nVQjZtHX6h3z4GKq, pyKk8LnNZQbFAhqM, rJR39MYVP2dFnKGv, rYpLvh2jPZNDxBQw, rxV3YBpKnyQgaZT1,
t7mDkLy2G6fVhXHJ, tGRZHM9wFgNYmf1L, tXzaMRZ9Fj7KcN1f, tdyQ1vaM6xmkzXYV, tnf4ZhzKMk3FNyRW, tpVb8fFJM1aTNQcw,
vXgf74VFrjGykJh3, wHM7GcnBJpt62aPY, wR89cFpAaNxDQBTv, wrb2kjcx78yWMHV3, xd9MBjC2w4GXT8yJ, ydbTrYDQv8kNnwmX,
yn37d21Kp4jDWFTX, z3tX9FZjkAaV4DGB, z4DmgHWGP8RFr36q, zALCVaDpXWTJ9rKP, zFXxNAn69HBGRaqg, zVhC3bma8v4jTBp9,
zhPbYBykpdCa3gKn.
