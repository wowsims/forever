# EV-0302: Pets take the owner's attack and cast speed

- Claim: a tamed hunter pet and a warlock demon swing at the owner's melee attack speed, and an Imp casts at the
  owner's cast speed, from the owner's own auras (Berserking, Rapid Fire, the world buffs); a tamed pet's swing does not
  take ranged-only speed (Quick Shots); a hawk's swing takes Quick Shots and Rapid Fire but not Berserking or the world
  buffs.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 361 dungeon and raid reports from 2026-11-30 23:02 UTC to
  2026-12-12 01:16 UTC whose hunter or warlock streams were on disk; the reports behind each small group are listed
  below
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date (71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09
  00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-30 to 2026-12-12
- Pull request: #<this PR>
- Later count: the Imp and demon swings under the warlock's Berserking, §Count of the 2026-12-14 to 2026-12-15 reports

## Method

Read every white swing of each pet (ability 1) and each Imp Firebolt (11763 and its ranks) from `begincast` to `cast`.
Sort pets by kind:

- Hawk: the actor with game id 264850. One hawk actor logs every summon under its own `sourceInstance`, so take a hawk's
  gaps within one instance.
- Tamed pet: casts Claw, Bite or Growl.
- Demon: Imp by Firebolt, Succubus by Lash of Pain or Soothing Kiss.
- Leave out traps and guardians.

Take the gaps between a pet's consecutive swings from 0.4 s to 4 s (6 s for a hawk). For each window of an owner aura
(Berserking 20554, Rapid Fire 3045, Quick Shots 6150, from its `applybuff` to its `removebuff`) and each Frenzy (19615)
window on a tamed pet, divide the pet's median gap inside the window by its median gap in the 60 s before it. Leave out
gaps that end inside another of these windows.

The world buffs (Warchief's Blessing, Might of Stormwind) are already up when most logs start. Their haste aura
(1304594, 1304678: 15% melee and ranged attack speed, 15% cast speed) logs no `removebuff`; the outer aura (16609, 460939) logs one when the buff ends. At each such end, divide the pet's median gap (or Firebolt hardcast) in the 180 s
after it by the median in the 180 s before it. Split the ends by whether the owner died within 5 s of it.

No world buff event in any of these logs targets a pet, while other buffs on pets (Trueshot Aura, Blood Pact, Prayer of
Mending) log on the pet.

## Swing and hardcast ratios

Inside over before; for a world buff end, after over before.

| Pet            | Owner aura                     | Owners | Windows | Median | Interquartile  |
| -------------- | ------------------------------ | -----: | ------: | -----: | -------------- |
| Tamed pet      | Berserking                     |     11 |      39 |  0.911 | 0.907 to 0.917 |
| Tamed pet      | Rapid Fire                     |    197 |     813 |  0.716 | 0.703 to 0.720 |
| Tamed pet      | Quick Shots                    |    199 |   2,904 |  1.000 | 0.998 to 1.002 |
| Tamed pet      | Frenzy (on the pet)            |    144 |   2,302 |  0.771 | 0.769 to 0.774 |
| Tamed pet      | World buff end, no death       |     46 |      46 |  1.149 | 1.147 to 1.152 |
| Tamed pet      | World buff end, at owner death |      8 |       8 |  1.152 | 1.149 to 1.457 |
| Succubus       | Berserking                     |      2 |       7 |  0.910 | 0.909 to 0.911 |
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
  so the pet takes the owner's speed; it has no aura of its own.
- Succubus: takes Berserking and the world buff.
- Imp: its Firebolt hardcast reads 2.00 s and 1.74 s with the owner's world buff up, and slows by 15% when the buff
  ends, the owner alive.
- Imp and demon swings under the warlock's Berserking: §Count of the 2026-12-14 to 2026-12-15 reports.
- Hawk: takes Quick Shots and Rapid Fire, and neither Berserking nor the world buff.

## Reports of the small groups

| Group                                     | Reports                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tamed pet, Berserking                     | 9gd8NtqQJkKfcxpF, 9qpfd4Wg6KhPJF3B, GHYh62TQrjFXP4JC, Ldp19V3xYA4HQwGB, MHW7G4PqKbfFaN6Y, RDYqycvpTb49N78A, RvzPgc9HLCykV2wQ, WPd9TmMVygZwFtnj, XAHxcJzv1dKakPGY, gXVAc7G6K1xzZfpk, vczhPC9GLJF71NVd                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Tamed pet, world buff end, no death       | 1K72FLaf4hyzZ9Qr, 1mtJwCfLhH79X3pa, 2Jqh367RQtm49yDr, 2Nr3ZLhPwYDcB4H9, 2kpR6hvWJdQC9nP7, 3h9LpPcGnbY8kgwW, 4pwtjADLB8bH2ZJK, 8PVXDd6L1KAnMNQz, 9qpfd4Wg6KhPJF3B, 9wXfD6CbGjhAVQ2y, ArbvgFnd9qPcYQx3, B7qNDbHGYz86hdW9, BWF4xpVL8RAjmY9Z, CQgbZDLt3WYkwa8x, FRVd4Qgjw6PWknhG, FzPDKw48jXZ3G2Hf, GHYh62TQrjFXP4JC, JMDxnfqR4ZAz3CWy, JxVZ6y8pfM4cvzq1, KanbcR9QZ7gyHMBx, L7rmTkhFtpHDjJ9C, MwZcfaRyHb7PJhCW, NvVXDpCzgcJtmr37, Q1XV84zABMZHpLRN, T7W3nmKMDPqYGyHN, VXfADmCcyd7Gq6LB, XC1czWpTJ9ZgY3VM, XWv6MG48pwT2fkHY, Y42hyZvzr6qW9Hwf, YV2arZf4BqgmC17R, ZTXDb4GxCV8twP92, Ztkz1GfA3NxmrQnB, aDLRnxqyWH7AmtVw, afBwbH61Yd3XRm8P, axBX3wQdMqNWYAKL, bwPRpxBrd1V7thJX, dR4qKGBmJHxbf3n7, fFBjpLNPdmTAvHX9, gDXRJbfdBKv87pPF, h7G9C4jQfDtAFBgn, ndKcwAZJLDrhvpRX, qyWHvdZYfK72C1jX, xTnV7P9LBXDgtfKR, xVB46HGahLQXkDvT, zJCbD7vwdQmRah2r, zgnKDYB19yZQPcq4 |
| Tamed pet, world buff end, at owner death | 93VGRKfgbTPhdJFC, FnbvQmcHrgD3pW41, HCqvXpwDR1Q7fVZy, JaZMtVqAwDb1RQYH, VdXfv18Qhx46tzrY, XwqdfH6zbpQFvhLc, axF4GP8LYtk3DKcf, n1GzvFdhrJcmxwTR                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| Succubus, Berserking                      | JtwyjBR4C2rpWaNx, aGNwb9Fy1hkCTJfv                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| Succubus, world buff end, no death        | FGJrCHxWvB2TZKnD, fPzpLJy78612HxWw, mHXFGVx2wvzPgMZW                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| Imp, world buff end, no death             | JGpaX2TDqgK3CY7m, MzYQ4gpPABvhX2xH, RVA2vctBy4j8qXxC, g9LhvNq8raBzpb16, tmhRfxnXJyQdY8kZ                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Imp, world buff end, at owner death       | 72tdwk3bxRhFH4fj, KaVC8R9F4rQPxLtk, LfaMd61zqHrgCptx, TQWmjACzVHYFXayJ, c2Dy6GdxYN9vLAJ4, t1DBAVWfTmY4xMa3                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| Hawk, Berserking                          | 1Y6AQyPHbKxw2fdq, 9qpfd4Wg6KhPJF3B, MHW7G4PqKbfFaN6Y, QrqHRPLhM6ztkfbN, WPd9TmMVygZwFtnj, XAHxcJzv1dKakPGY, vczhPC9GLJF71NVd, y7HcqvPAKQWdaRbN                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| Hawk, world buff end, no death            | 2Nr3ZLhPwYDcB4H9, 3h9LpPcGnbY8kgwW, 4pwtjADLB8bH2ZJK, 9YwXfHvTZRFb27Kq, 9qpfd4Wg6KhPJF3B, AHkzLQBcTDCZFJWV, ArbvgFnd9qPcYQx3, BWF4xpVL8RAjmY9Z, CQgbZDLt3WYkwa8x, FPgxQMnWKzLYXfm1, FQNBfb7tpn8LKxw9, G4Fv7Hn3NZ169gbf, JcrQw2pLfPBZWAHm, KanbcR9QZ7gyHMBx, MwZcfaRyHb7PJhCW, NmTnJHA8YPKkZWFV, Ppr6DkXHCqaJdGRF, VXfADmCcyd7Gq6LB, XHNCy4Kn3b8hYfrj, XWv6MG48pwT2fkHY, Y42hyZvzr6qW9Hwf, ZPV1MzdjYFty9gxm, aDLRnxqyWH7AmtVw, aDbQHhGz8XY2v6w1, afBwbH61Yd3XRm8P, axBX3wQdMqNWYAKL, cQBgJ2PbdYDV3Tt4, gDXRJbfdBKv87pPF, h7G9C4jQfDtAFBgn, ndKcwAZJLDrhvpRX, qyWHvdZYfK72C1jX, xz4tVn2b1ZFBJhdX, zgnKDYB19yZQPcq4                                                                                                                                                                                                                                           |
| Hawk, world buff end, at owner death      | HCqvXpwDR1Q7fVZy, JaZMtVqAwDb1RQYH, VdXfv18Qhx46tzrY, axF4GP8LYtk3DKcf, p4RKmDx3ZbzGw8Hf                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

## Count of the 2026-12-14 to 2026-12-15 reports

- Sources: Warcraft Logs, the 42 raid reports listed below (Barrow Deeps, Hyjal Summit, Onyxia's Lair), 2026-12-14 20:14
  UTC to 2026-12-15 03:33 UTC
- Game build: not recorded

Find warlocks with their own Berserking in the 600 newest raid reports that show Berserking, a warlock and Firebolt (147
reports have one). Fetch those warlocks' Berserking and their demons' `begincast` and `cast` events. Read each
Berserking window as in §Method, a Firebolt hardcast inside it over the median in the 60 s before it, and a demon's white
swings (the `cast` of ability 1) the same way.

| Demon          | Owner aura | Warlocks | Windows | Median | Interquartile  |
| -------------- | ---------- | -------: | ------: | -----: | -------------- |
| Imp (Firebolt) | Berserking |       40 |     155 |  0.910 | 0.908 to 0.912 |
| Demon swing    | Berserking |        3 |      11 |  0.910 | 0.909 to 0.910 |

- Imp: its Firebolt hardcast reads 1.82 s inside Berserking (1,182 casts) and 1.98 s outside it (19,706 casts), so the
  Imp takes the warlock's 10% cast speed.
- Demon swing: takes the warlock's 10% attack speed.

| Group                   | Reports                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Imp, Berserking         | 2JgdLhXM4R9wKPy8, 6AC3jnBcbM8zd7v4, B3CYJDLAjQZ6mkW4, BCFNp2PRGqkaYmV9, BvFhPk6tQYdW8jfJ, G6qLw8NZBrb4zmAQ, Gv8ZV9NXQL1CPmq6, H3gZ8pcRjtFYVqnP, HRmVD68Pdtf4GX3a, KfFHXtdDCynABYgQ, LaGzw4gyZWMAFJVt, LcZV3wgK74bTfAN2, Lfn6Jxmyt8BrTckb, LkTVhY38pgtXfnay, MXdN4GytPwYVfb6q, MchZVpb2ykLHntKf, NYRT1HWAntchqx69, PyvVxTG4p6Rm9tYb, Qqjp1VGPny89Brtg, RQgxcvWGn4kpaNdY, Rqg76j2WH8zpnKr1, T42F9VPv8Gw3fcCd, TCZwhXF9PMQJ4dDR, VYm1WavL3gqTAbcK, VhWxr6vd7C9LZ28N, YNLWbgQxqdAGK3CV, YzhVgKRNacMWP6v8, Z2JGXBm7jgzWybMh, ZNYjmRDAaLzV8p6c, f7kPdgBRazhFqrZG, gLPc8FYVQBGaxARw, gYbZ3TdmKq6DJtan, kAb6wW9zcpD28jdP, mHNDFrgLpX98aqbG, mxJvAjbpcPqg8BCa, pVm8fTBz9dCyRJKt, ra9Vj8A1vWZRYyFf, wM2Z67BbAKG3zfay, yZFk4nTdDCLwmMQf |
| Demon swing, Berserking | 2w8tKagmpvWzVLXR, QJg7CmfaX1vhA8wj, dzkKhYP7XLb9qcmF                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
