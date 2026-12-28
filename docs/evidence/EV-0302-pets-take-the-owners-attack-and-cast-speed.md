# EV-0302: Pets take the owner's attack and cast speed

- Claim: a tamed hunter pet and a warlock demon swing at the owner's melee attack speed, and an Imp casts at the owner's
  cast speed, from the owner's own auras (Berserking, Rapid Fire, the world buffs) and from the haste rating on the
  owner's items; a tamed pet's swing does not take ranged-only speed (Quick Shots); a hawk's swing takes Quick Shots and
  Rapid Fire but not Berserking, the world buffs or haste rating.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 361 dungeon and raid reports from 2026-11-30 23:02 UTC to
  2026-12-12 01:16 UTC whose hunter or warlock streams were on disk; the reports behind each small group are listed
  below
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date (71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09
  00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-30 to 2026-12-12
- Pull request: #1598
- Later count: the Imp's Firebolt and the demons' swings under the warlock's Berserking, §Count of the 2026-12-14 to
  2026-12-15 reports
- Later count: demons, tamed pets and hawks under the owner's haste rating, §Count of the 2026-12-10 to 2026-12-25
  reports

## Method

Read every white swing of each pet (ability 1). Read each Imp Firebolt (11763 and its ranks) from its `begincast` to
its `cast`. Sort pets by kind:

- Hawk: the actor with game id 264850. One hawk actor logs every summon under its own `sourceInstance`, so take a hawk's
  gaps within one instance.
- Tamed pet: casts Claw, Bite or Growl.
- Demon: Imp by Firebolt, Succubus by Lash of Pain or Soothing Kiss.
- Leave out traps and guardians.

Take the gaps between a pet's consecutive swings from 0.4 s to 4 s (6 s for a hawk). Take each window of an owner aura
from its `applybuff` to its `removebuff`: Berserking 20554, Rapid Fire 3045 and Quick Shots 6150. Take each Frenzy
(19615) window on a tamed pet the same way. Divide the pet's median gap inside a window by its median gap in the 60 s
before it. Leave out gaps that end inside another of these windows.

The world buffs (Warchief's Blessing, Might of Stormwind) are already up when most logs start. Their haste aura
(1304594, 1304678: 15% melee and ranged attack speed, 15% cast speed) logs no `removebuff`. The outer aura
(16609, 460939) logs one when the buff ends. At each such end, divide the pet's median gap (or Firebolt hardcast) in
the 180 s after it by the median in the 180 s before it. Split the ends by whether the owner died within 5 s of it.

## Swing and hardcast ratios

Inside over before, and after over before for a world buff end.

| Pet            | Owner aura                     | Owners | Windows | Median | Interquartile  |
| -------------- | ------------------------------ | -----: | ------: | -----: | -------------- |
| Tamed pet      | Berserking                     |     11 |      39 |  0.911 | 0.907 to 0.917 |
| Tamed pet      | Rapid Fire                     |    197 |     813 |  0.716 | 0.703 to 0.720 |
| Tamed pet      | Quick Shots                    |    199 |   2,904 |  1.000 | 0.998 to 1.002 |
| Tamed pet      | Frenzy (on the pet)            |    144 |   2,302 |  0.771 | 0.769 to 0.774 |
| Tamed pet      | World buff end, no death       |     46 |      46 |  1.149 | 1.147 to 1.152 |
| Tamed pet      | World buff end, at owner death |      8 |       8 |  1.152 | 1.149 to 1.457 |
| Succubus       | World buff end, no death       |      3 |       3 |  1.149 | 1.145 to 1.149 |
| Imp (Firebolt) | World buff end, no death       |      5 |       5 |  1.148 | 1.147 to 1.151 |
| Imp (Firebolt) | World buff end, at owner death |      6 |       6 |  1.150 | 1.147 to 1.152 |
| Hawk           | Berserking                     |      8 |      34 |  1.000 | 0.999 to 1.001 |
| Hawk           | Rapid Fire                     |    164 |     544 |  0.715 | 0.714 to 0.716 |
| Hawk           | Quick Shots                    |    155 |   1,942 |  0.770 | 0.769 to 0.772 |
| Hawk           | World buff end, no death       |     33 |      33 |  1.000 | 1.000 to 1.001 |
| Hawk           | World buff end, at owner death |      5 |       5 |  1.000 | 1.000 to 1.000 |

Berserking is 10% (0.909), Rapid Fire 40% (0.714), Quick Shots 30% ranged only (0.769), Frenzy 30% (0.769) and the world
buff 15% (1.150 when it ends).

- Tamed pet: takes Berserking, Rapid Fire and the world buff, and not Quick Shots. Berserking is on the owner alone,
  so the pet takes the owner's speed with no aura of its own.
- Succubus: takes the world buff.
- Imp: its Firebolt hardcast reads 2.00 s without the owner's world buff and 1.74 s with it. It slows by 15% when the
  buff ends, the owner alive.
- Hawk: takes Quick Shots and Rapid Fire, and neither Berserking nor the world buff.
- World buffs on pets: no world buff event in any of these logs targets a pet. Other buffs on pets (Trueshot Aura,
  Blood Pact, Prayer of Mending) log on the pet.

## Reports of the small groups

- Tamed pet, Berserking: 9gd8NtqQJkKfcxpF, 9qpfd4Wg6KhPJF3B, GHYh62TQrjFXP4JC, Ldp19V3xYA4HQwGB, MHW7G4PqKbfFaN6Y,
  RDYqycvpTb49N78A, RvzPgc9HLCykV2wQ, WPd9TmMVygZwFtnj, XAHxcJzv1dKakPGY, gXVAc7G6K1xzZfpk, vczhPC9GLJF71NVd
- Tamed pet, world buff end, no death: 1K72FLaf4hyzZ9Qr, 1mtJwCfLhH79X3pa, 2Jqh367RQtm49yDr, 2Nr3ZLhPwYDcB4H9,
  2kpR6hvWJdQC9nP7, 3h9LpPcGnbY8kgwW, 4pwtjADLB8bH2ZJK, 8PVXDd6L1KAnMNQz, 9qpfd4Wg6KhPJF3B, 9wXfD6CbGjhAVQ2y,
  ArbvgFnd9qPcYQx3, B7qNDbHGYz86hdW9, BWF4xpVL8RAjmY9Z, CQgbZDLt3WYkwa8x, FRVd4Qgjw6PWknhG, FzPDKw48jXZ3G2Hf,
  GHYh62TQrjFXP4JC, JMDxnfqR4ZAz3CWy, JxVZ6y8pfM4cvzq1, KanbcR9QZ7gyHMBx, L7rmTkhFtpHDjJ9C, MwZcfaRyHb7PJhCW,
  NvVXDpCzgcJtmr37, Q1XV84zABMZHpLRN, T7W3nmKMDPqYGyHN, VXfADmCcyd7Gq6LB, XC1czWpTJ9ZgY3VM, XWv6MG48pwT2fkHY,
  Y42hyZvzr6qW9Hwf, YV2arZf4BqgmC17R, ZTXDb4GxCV8twP92, Ztkz1GfA3NxmrQnB, aDLRnxqyWH7AmtVw, afBwbH61Yd3XRm8P,
  axBX3wQdMqNWYAKL, bwPRpxBrd1V7thJX, dR4qKGBmJHxbf3n7, fFBjpLNPdmTAvHX9, gDXRJbfdBKv87pPF, h7G9C4jQfDtAFBgn,
  ndKcwAZJLDrhvpRX, qyWHvdZYfK72C1jX, xTnV7P9LBXDgtfKR, xVB46HGahLQXkDvT, zJCbD7vwdQmRah2r, zgnKDYB19yZQPcq4
- Tamed pet, world buff end, at owner death: 93VGRKfgbTPhdJFC, FnbvQmcHrgD3pW41, HCqvXpwDR1Q7fVZy, JaZMtVqAwDb1RQYH,
  VdXfv18Qhx46tzrY, XwqdfH6zbpQFvhLc, axF4GP8LYtk3DKcf, n1GzvFdhrJcmxwTR
- Succubus, world buff end, no death: FGJrCHxWvB2TZKnD, fPzpLJy78612HxWw, mHXFGVx2wvzPgMZW
- Imp, world buff end, no death: JGpaX2TDqgK3CY7m, MzYQ4gpPABvhX2xH, RVA2vctBy4j8qXxC, g9LhvNq8raBzpb16,
  tmhRfxnXJyQdY8kZ
- Imp, world buff end, at owner death: 72tdwk3bxRhFH4fj, KaVC8R9F4rQPxLtk, LfaMd61zqHrgCptx, TQWmjACzVHYFXayJ,
  c2Dy6GdxYN9vLAJ4, t1DBAVWfTmY4xMa3
- Hawk, Berserking: 1Y6AQyPHbKxw2fdq, 9qpfd4Wg6KhPJF3B, MHW7G4PqKbfFaN6Y, QrqHRPLhM6ztkfbN, WPd9TmMVygZwFtnj,
  XAHxcJzv1dKakPGY, vczhPC9GLJF71NVd, y7HcqvPAKQWdaRbN
- Hawk, world buff end, no death: 2Nr3ZLhPwYDcB4H9, 3h9LpPcGnbY8kgwW, 4pwtjADLB8bH2ZJK, 9YwXfHvTZRFb27Kq,
  9qpfd4Wg6KhPJF3B, AHkzLQBcTDCZFJWV, ArbvgFnd9qPcYQx3, BWF4xpVL8RAjmY9Z, CQgbZDLt3WYkwa8x, FPgxQMnWKzLYXfm1,
  FQNBfb7tpn8LKxw9, G4Fv7Hn3NZ169gbf, JcrQw2pLfPBZWAHm, KanbcR9QZ7gyHMBx, MwZcfaRyHb7PJhCW, NmTnJHA8YPKkZWFV,
  Ppr6DkXHCqaJdGRF, VXfADmCcyd7Gq6LB, XHNCy4Kn3b8hYfrj, XWv6MG48pwT2fkHY, Y42hyZvzr6qW9Hwf, ZPV1MzdjYFty9gxm,
  aDLRnxqyWH7AmtVw, aDbQHhGz8XY2v6w1, afBwbH61Yd3XRm8P, axBX3wQdMqNWYAKL, cQBgJ2PbdYDV3Tt4, gDXRJbfdBKv87pPF,
  h7G9C4jQfDtAFBgn, ndKcwAZJLDrhvpRX, qyWHvdZYfK72C1jX, xz4tVn2b1ZFBJhdX, zgnKDYB19yZQPcq4
- Hawk, world buff end, at owner death: HCqvXpwDR1Q7fVZy, JaZMtVqAwDb1RQYH, VdXfv18Qhx46tzrY, axF4GP8LYtk3DKcf,
  p4RKmDx3ZbzGw8Hf

## Count of the 2026-12-14 to 2026-12-15 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the 42 raid reports listed below (Barrow Deeps, Hyjal Summit,
  Onyxia's Lair)
- Game build: not recorded
- Date: 2026-12-14 20:14 UTC to 2026-12-15 03:33 UTC
- Pull request: #1598

Take the 600 newest raid reports that show Berserking, a warlock and Firebolt. Find the warlocks with their own
Berserking in them (147 of the reports have one). Fetch those warlocks' Berserking and their demons' `begincast` and
`cast` events. Take each Berserking window as in §Method. Divide the median Firebolt hardcast inside it by the median
in the 60 s before it. Read a demon's white swings (the `cast` of ability 1) the same way.

| Demon          | Owner aura | Warlocks | Windows | Median | Interquartile  |
| -------------- | ---------- | -------: | ------: | -----: | -------------- |
| Imp (Firebolt) | Berserking |       40 |     155 |  0.910 | 0.908 to 0.912 |
| Demon swing    | Berserking |        3 |      11 |  0.910 | 0.909 to 0.910 |

- Imp: its Firebolt hardcast reads 1.82 s inside Berserking (1,182 casts) and 1.98 s outside it (19,706 casts), so the
  Imp takes the warlock's 10% cast speed.
- Demon swing: takes the warlock's 10% attack speed.

Reports:

- Imp, Berserking: 2JgdLhXM4R9wKPy8, 6AC3jnBcbM8zd7v4, B3CYJDLAjQZ6mkW4, BCFNp2PRGqkaYmV9, BvFhPk6tQYdW8jfJ,
  G6qLw8NZBrb4zmAQ, Gv8ZV9NXQL1CPmq6, H3gZ8pcRjtFYVqnP, HRmVD68Pdtf4GX3a, KfFHXtdDCynABYgQ, LaGzw4gyZWMAFJVt,
  LcZV3wgK74bTfAN2, Lfn6Jxmyt8BrTckb, LkTVhY38pgtXfnay, MXdN4GytPwYVfb6q, MchZVpb2ykLHntKf, NYRT1HWAntchqx69,
  PyvVxTG4p6Rm9tYb, Qqjp1VGPny89Brtg, RQgxcvWGn4kpaNdY, Rqg76j2WH8zpnKr1, T42F9VPv8Gw3fcCd, TCZwhXF9PMQJ4dDR,
  VYm1WavL3gqTAbcK, VhWxr6vd7C9LZ28N, YNLWbgQxqdAGK3CV, YzhVgKRNacMWP6v8, Z2JGXBm7jgzWybMh, ZNYjmRDAaLzV8p6c,
  f7kPdgBRazhFqrZG, gLPc8FYVQBGaxARw, gYbZ3TdmKq6DJtan, kAb6wW9zcpD28jdP, mHNDFrgLpX98aqbG, mxJvAjbpcPqg8BCa,
  pVm8fTBz9dCyRJKt, ra9Vj8A1vWZRYyFf, wM2Z67BbAKG3zfay, yZFk4nTdDCLwmMQf
- Demon swing, Berserking: 2w8tKagmpvWzVLXR, QJg7CmfaX1vhA8wj, dzkKhYP7XLb9qcmF

## Count of the 2026-12-10 to 2026-12-25 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), one kill each of 39 Demonology warlocks in Barrow Deeps, Hyjal
  Summit and Onyxia's Lair, listed below as report and fight, and one raid report each of 42 hunters, listed below
- Game build: 1.60.1.71346 to 1.60.1.71619 by report date; the hotfix each player ran is not recorded
- Date: 2026-12-10 00:58 UTC to 2026-12-25 15:37 UTC
- Pull request: #1820

Take the Demonology rankings of every encounter in the three raids. Pick 20 warlocks whose gear carries haste rating.
Each wears Parallax (278671) and nothing else with the stat: 20 haste rating, 2%, in the fight's combatant info. Pick
20 more with no haste rating. Take one kill of each. Read a Succubus's white swings (the damage events of ability 1) as
the gaps between them from 0.3 s to 4 s, and an Imp's Firebolt (11763) from its `begincast` to its `cast`. Take the
median of each demon. Split the warlocks by a "Haste +1%" enchant (931 or 2543), which the demon takes too. One
warlock's demon did neither.

"Expected" is 2.002 s, the median of the 15 demons with neither, over 1.02 for the haste rating and over 1.01 for the
enchant.

| Demon          | Haste rating | Haste +1% enchant | Warlocks | Swings or casts | Expected | Median of each demon, s                                              |
| -------------- | -----------: | ----------------- | -------: | --------------: | -------: | -------------------------------------------------------------------- |
| Succubus swing |            0 | no                |        5 |             548 |    2.002 | 1.106, 2.001, 2.003, 2.005, 2.006                                    |
| Succubus swing |            0 | yes               |        2 |             213 |    1.982 | 1.985, 1.986                                                         |
| Succubus swing |           20 | no                |        3 |             271 |    1.963 | 1.965, 1.966, 1.966                                                  |
| Succubus swing |           20 | yes               |        3 |             314 |    1.943 | 1.946, 1.947, 1.947                                                  |
| Imp Firebolt   |            0 | no                |       10 |             904 |    2.002 | 1.964, 1.966, 1.989, 1.999, 1.999, 2.002, 2.002, 2.004, 2.005, 2.007 |
| Imp Firebolt   |            0 | yes               |        2 |             143 |    1.982 | 1.983, 1.985                                                         |
| Imp Firebolt   |           20 | no                |        7 |             644 |    1.963 | 1.963, 1.964, 1.964, 1.964, 1.965, 1.965, 1.967                      |
| Imp Firebolt   |           20 | yes               |        7 |             544 |    1.943 | 1.907, 1.942, 1.943, 1.944, 1.945, 1.945, 1.948                      |

- Haste rating: all 6 Succubi and all 14 Imps of the wearers are faster by its 2%, on top of the enchant.
- Not explained: one Succubus at 1.106 s, three Imps 2% faster than expected (two without haste rating, one with), and
  one Imp at 1.989 s with neither. A Flask of Natural Swiftness (1293743, 2% haste in two of these raids) is not the
  cause: every Imp's warlock starts the fight under Flask of Supreme Power (17628).

Hunters: take the reports in which a hunter wears an item with haste rating in some fights and none in others, one
report a hunter. 40 wear Inverted Stopwatch (278975, 15 haste rating, 1.5%) and 2 Songwood Grasps (278941, 10, 1%).
Leave out the fights pulled under a world buff or Flask of Natural Swiftness. Read each pet's gaps between white swings
within a fight, a hawk's within one summon. A tamed pet's gaps peak near 2.0 s, and near 1.54 s, where Frenzy's 30% puts
them. A hawk's peak outside Quick Shots and Rapid Fire is near 2.2 s with a quiver and 2.5 s without. Take the median of
the gaps within 0.03 s of a peak. Divide the one without haste rating by the one with it. Leave out a peak with under 25
gaps on either side.

| Pet       | Haste rating | Peak         | Hunters | Gaps without | Gaps with | Median ratio | Range          |
| --------- | -----------: | ------------ | ------: | -----------: | --------: | -----------: | -------------- |
| Tamed pet |           15 | 2.0 s        |       5 |          938 |       612 |        1.016 | 1.015 to 1.016 |
| Tamed pet |           15 | 1.54 s       |       7 |        3,468 |     1,676 |        1.015 | 1.014 to 1.016 |
| Tamed pet |           10 | 2.0 s        |       1 |          157 |        55 |        1.012 |                |
| Tamed pet |           10 | 1.54 s       |       1 |          206 |        87 |        1.010 |                |
| Hawk      |           15 | 2.2 to 2.5 s |      39 |       20,573 |    13,441 |        1.000 | 0.999 to 1.001 |
| Hawk      |           10 | 2.2 s        |       2 |        1,149 |       498 |        1.000 | 1.000 to 1.001 |

- Tamed pet: takes the hunter's haste rating.
- Hawk: takes none of it.

Reports and fights:

- Succubus, no haste rating: BDVKgh4b3rMRwc7f 5, JwQBnqWNT48XarMD 69, MV3zaCZPtgA2LvhH 67, mr6QCH3p7xRf2nTN 46,
  CAMQnm7T1NBd8vHP 59; with the enchant rfKGngMydpjTCqA3 71, 4yxmzKwLXTak2h8Q 12
- Succubus, 20 haste rating: Qwa1LqF784pdHhYZ 57, 3LATJpqrv1NfkCGW 42, g2qa49L8nGZ7MKzB 26; with the enchant
  BcVFYKk3vXjhAZzP 50, LZpgJ7fYtDNATxqM 44, mTWvFfjMnHPzGpcx 64
- Imp, no haste rating: XFQVCGT2cDJ98ZnM 17, FnRzPKypL9V6WMxb 67, fv7DrZ8yMCRQ6HWB 6, xGkMLBYjJ26K1NDt 54,
  gNRr7ZTBPWQdhJXY 52, pMjtZQAY83WxrmbX 61, dnvgRwC9B3qAZ6mc 35, yahmBVWpP864QkqD 60, RxV9L8hQTHWF1kYP 29,
  2xcMkN8WX7L3zBnV 13; with the enchant D6GkMP89tvr4JgH3 52, wLhVYd7yDmzAPRWj 60
- Imp, 20 haste rating: Cqvwg3dV2mFh4WaK 1, AtmjRn34B9KxZPDG 47, YJ9WzmVZrATnLyca 41, jR4GnbTJwWcD7rfy 45,
  hQc9Gz3jrkD8g6qB 32, Vk62TLBjdP8yQMCa 42, cYwPfWDmtMH8gpT9 33; with the enchant KZRAc89NhMd7GJnQ 71,
  c4H2VQpKhw3XRnNa 3, D4xdKgkrJbXMNA3y 50, 9Y78PtvakZTLFJrH 62, Ltbp2VKnJdGWm3CM 36, Tv2JLzNg8DrR1kZB 66,
  FP6XmW98fYHgLRqK 5

Hunters' reports:

- Tamed pet: A4jWYadDPRnvrCcy, CVX94DGKbBQ6MmRP, DGBhaJ4Tr7tCNwA2, K1kJfxwFHQMcXm9P, Rf3HtVJXnYNhvFG8,
  ZTJx9HwVXfLpFyAd, bHQJZAGL6hmvTgYq, zjJVyFYvKaW7Apf4
- Hawk: 27nbYfKZVkJLDwdF, 87KdyV641xP3GWwB, 8WNgkaX1KPnTyDmw, 9BWymPZhX6Gz7gfj, 9jwdmHfzhBkpaGyn, A4jWYadDPRnvrCcy,
  BzKq36yrDfpmN1vL, CVX94DGKbBQ6MmRP, DGBhaJ4Tr7tCNwA2, Fan8MzAwBycRqWCp, N2kcXrFGd7qB6nxJ, NTkFrQnV2ApPM1wd,
  PgNz2DnCrhpRM48t, QvbXqakm3yj6wMNC, Rf3HtVJXnYNhvFG8, T14raJw3jpXAMDk2, T8f9jqhG7N46A1HW, TCxkFNPzgWjhAZvY,
  TQAHC4cFhY3rwndD, V8mDApkBM7GzKFRx, VCc2nazMKjmLq68r, VpfJHYQWxRZ3cXNv, WQnZN9PtfpJGwmgb, Wjwxr6kbHPyMQzCn,
  XC2kbWBqKyctLgn4, ZFnYL4WaRj97rBTX, ZTJx9HwVXfLpFyAd, bHQJZAGL6hmvTgYq, dhbNaf8XCpPmjVBM, hn9N7DbwA3aMVyqr,
  j8QabRm7Z2VCJLGD, jXTPt1GyzQCZYW9g, naYdBxjgGHZWtMmD, pTMfDW6Hbacg93qR, qAfh67Za1xN8cMjr, qN3r2xRwJnDCb6TB,
  vBnjKR4A8dawzkhZ, w8FX6cVpCAmdhgyz, wFpcVdYLNgCzXWjf, zjJVyFYvKaW7Apf4, zmP31GXL2HY7yxhF
