# EV-0266: Champion of the Light's spell damage from Intellect

- Claim: Champion of the Light rank 5 adds 60% of the paladin's Intellect to their spell damage, 12% a rank, as the
  game files state; the logged spell power leaves it out, and Holy damage takes it.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-01 22:30 to 2026-12-05 07:58 UTC, every fight of each
  paladin; rank 5 paladins' hits in these 60: 1DHtpTd3YymW78xz, 1HvYrLwmgTb7Axad, 1PJRzgLcd3pT8tCY, 1R2CwcPbDXNWrypA,
  2YjfLpwC3AdPFm7H, 6LW4gb8HvyxX3p1Z, 6dnFTaPV9QCzyRbB, 6f4AdCwnB9vtR7Pp, 7jLcXMarJHw69WKx, 8L1b9MDGKnvH3ABx,
  9DacNztvCWXZPQfn, 9GNZahPMBXVYHzxL, AqGKgBhXzVpmaYCQ, AxNn36vVcbFK7yGD, B8zLGvqxADr2bXCV, D4bjKNvBTdA13gcM,
  DtmbPQd9XKak7vZ6, DvanK37MrjV1WZBc, FhKYCbV2xTc19XWp, H3x8LjDrKzcf2Xn6, LHv68zqG4Jd2bN3R, LpyjzxHw62rn7ZBb,
  MkvgK3DdbpFXytjT, NMD4Vd31rZyQhBJK, NpfPzHaBA3cGkmr6, PJq1mZQvLak4yBw2, Prx8YRMKF9jpGX7D, QtMGrFx6pvVyqJhC,
  T9wCf6QMBHvmqt7j, TCgvdfQR9jrhBkqD, VqDj9mTr3CZ42dXv, VqmQjrhvNZknWGdR, W6pCXMFP9J2DcQRB, XNDa6H9YfBAgLxj2,
  XtLAK6kbdPTw2z39, Y7zLfMbgrRZ4PH9a, YaH4QDTq6ACfzZyr, aQcpDNvKyMtLXFjx, aVZrvkCzbmGLtcgH, abvYhcjFZmCryNGT,
  d1fXDLraH9kj7tVq, dLpyrwaYqWJvkh6x, dPCbLr9qJNycYTFn, f8bd1jRC2yZkqnN4, fXcvrDT9wJ6NLRad, gLx8QFC4wjKJHDbW,
  hmXAr6DjCt83aPpn, kHgTafQXyvLt4P23, kf9FXNrWMDTxLqRP, kyH9Dm283jpqnPBM, n81hFYyqzjTx9gHk, p6dYJMtwqCacF9rx,
  q8mbkMrRGt1JngdP, qdtQ2HDmyhG83A9Y, qrNTVHdQ1n9CyARY, r3kNndXWx9pbRDft, tXFW8K47z3Qk6Pcv, tXGmhNZdAgHyYkCK,
  wrdvZnGPJ7RyADzb, xLK4Nzp7cknVXCTr
- Game build: 1.60.1.71139, and 1.60.1.71309 from 2026-12-05 00:57 UTC, whose values went live about 05:09 to 05:12
  UTC; Hammer of Wrath, Exorcism and Judgement of Righteousness keep their base and spell power share across it. The
  hotfix push each player ran is not recorded
- Date: 2026-12-01 to 2026-12-05
- Pull request: #1416

## Method

Count only non-crit hits at level 60 with no resist or absorb, deduplicated. Count only hits against targets with no
debuff that raises the Holy damage they take. Pair each hit with the spell power of the paladin's casts around it.
Leave out paladins who wear spell damage against Undead. Leave out character-reports with Holy Shield or Seal of Fury
hits, which come from another spec or a shield. Leave out the Crusader's Wrath proc.

Read each hit as damage = M × (base + c × (logged spell power + s × Intellect)). Take the base and c from the game
files. Hammer of Wrath has 498 + 0.429, Exorcism 502 + 0.429 and Judgement of Righteousness 178.5 + 0.429.

M is Vengeance times Two-Handed Weapon Specialization, Improved Seals on the judgement and Libram of Law. Vengeance is
3% a stack, rebuilt at each hit from the paladin's own crits. Intellect is the combatant info's, moved by the Intellect
buffs' own aura events. Ranges are 95%, bootstrapped over paladins.

| Spell                      | Paladins |  Hits | Share of Intellect (s), M as read |
| -------------------------- | -------: | ----: | --------------------------------- |
| Hammer of Wrath            |       44 | 2,183 | 0.573 [0.562, 0.584]              |
| Judgement of Righteousness |       43 | 2,018 | 0.584 [0.574, 0.592]              |
| Exorcism                   |       17 |   406 | 0.564 [0.483, 0.602]              |
| The three                  |       47 | 4,607 | 0.577 [0.567, 0.586]              |

The three spells' bases differ against their spell power, so a common error in M moves their shares apart. The three
shares agree at M times 0.996 [0.991, 1.000], where the share reads 0.596 [0.577, 0.614].

Hits after 05:12 UTC on 2026-12-05 read 0.581 [0.566, 0.594] (23 paladins, 1,497 hits). The share reads 0.56 to 0.58
at every Vengeance stack count from 0 to 5. Across paladins, the extra spell power rises with Intellect at 0.555
[0.501, 0.594] a point, with an intercept of 5 [−3, 15] spell power. Rank 3's Hammer of Wrath reads 0.36 [0.23, 0.43]
(3 paladins, 42 hits), where the rank gives 0.36.

Paladins without the talent read 0.005 [−0.031, 0.048] on the same three spells (34 paladins, 1,387 hits). One more
paladin, about 335 spell power over on every spell, is left out. On Seal of Fury, paladins without the talent read
−0.005 (93 paladins, 61,234 hits). Shares of 0.6 and 0.4 planted in those hits read back as 0.605 and 0.405.

Whether Intellect from buffs counts is not settled. The hits' buffs do not show Arcane Brilliance reliably. If every
buff's Intellect is left out, the share reads about 0.57.
