# EV-0336: Pets take the owner's power against a creature type

- Claim: on EU realms a hawk takes the same share of the owner's attack power against a creature type as of its plain
  attack power, a tamed hunter pet about a tenth or a little less, and a Sayaad a tenth of the warlock's spell damage
  against one as spell damage, while on US, Korean and Taiwanese realms no pet takes any.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 389 Hyjal Summit reports that hold a pet with hits on both kinds of
  boss, from 2026-12-19 to 2026-12-24. The reports of the wearers are under §Reports
- Game build: 1.60.1.71542 and 1.60.1.71619 by report date; the four scaling spells state the effects from hotfix push
  115243, first seen on 2026-12-23 at 01:15 UTC. Whether each player relogged is not recorded
- Date: 2026-12-19 to 2026-12-24 04:41 UTC
- Pull request: #1806

## Method

Take owners who wear items with a bonus against Undead on the undead bosses: 78 attack power or more for a hunter (Seal of
the Dawn), 46 spell damage or more for a warlock (Rune of the Dawn). Take their pets' normal, unblocked hits before
armor on level 63 bosses only: Gharalis and Kathris (Undead) against bosses of other types. Leave out the Council of
Thorns, whose fight raises damage, and every lower level target, on which a hit reads lower. Count a raid uploaded twice
once. Every demon counted is a Sayaad.

Compare hits of one pet at one logged attack power and one set of logged buffs. The logged attack power leaves out the
bonus. A swing is a uniform roll and a bonus moves both ends of it alike, so the shift is the middle of the range on the
undead bosses less the middle on the others. Cut the hits further above the lowest one than the roll is wide (33% for a
tamed pet, 17% for a hawk, 35% for a demon) and drop a group whose shift is above 8%. Turn the shift into attack power
with the swing's own size and its logged attack power. The controls are the pets of owners without such an item, and
wearers' pets from before the push.

Lash of Pain (11780) does not roll and gains 0.5 damage a point of the demon's spell damage. Take each demon's hit on the
undead bosses less its hit on the others. Leave out a demon whose hits on one side sit on more than one level
(8 of the 19 EU demons).

## Swings

The share is the attack power gained over the owner's bonus. The intervals are 95%, bootstrapped over the pets.

| Pet   | Owners                      | Pets | Undead hits | Attack power gained  | Share                 |
| ----- | --------------------------- | ---- | ----------- | -------------------- | --------------------- |
| Hawk  | EU, wearing it              | 37   | 1,495       | +70.2 (61.9 to 79.4) | 0.88 (0.77 to 0.99)   |
| Hawk  | US, KR and TW, wearing it   | 43   | 1,499       | -2.0 (-6.6 to 2.3)   | -0.03 (-0.08 to 0.03) |
| Hawk  | before the push, wearing it | 8    | 240         | +2.8 (-15.0 to 21.4) | 0.04 (-0.19 to 0.28)  |
| Hawk  | EU, without                 | 13   | 459         | -3.5 (-10.7 to 4.1)  |                       |
| Tamed | EU, wearing it              | 71   | 3,366       | +5.7 (3.3 to 8.2)    | 0.07 (0.04 to 0.11)   |
| Tamed | US, KR and TW, wearing it   | 4    | 344         | +0.6 (-3.7 to 6.8)   | 0.01 (-0.05 to 0.09)  |
| Tamed | before the push, wearing it | 11   | 661         | -2.4 (-6.9 to 3.0)   | -0.03 (-0.09 to 0.04) |
| Tamed | EU, without                 | 36   | 1,661       | -0.5 (-5.6 to 4.0)   |                       |
| Demon | EU, wearing it              | 6    | 281         | +8.0 (-3.5 to 18.1)  | 0.16 (-0.07 to 0.36)  |
| Demon | US, KR and TW, wearing it   | 3    | 132         | -1.3 (-7.4 to 7.4)   | -0.03 (-0.16 to 0.16) |
| Demon | before the push, wearing it | 5    | 275         | -3.5 (-10.0 to 2.0)  | -0.08 (-0.22 to 0.04) |

- The hawk's share holds the 0.8 it takes of plain attack power.
- Every one of the 37 EU hawks gains, in reports from 2026-12-23 10:49 to 22:14 UTC. The hawks of the other regions
  gain nothing in reports from 2026-12-23 02:01 to 2026-12-24 00:31 UTC.
- The tamed pet's share holds the 0.1 it takes of plain attack power only with the pet of 3XzA6cgjLZFxbWfk, whose two
  lowest hits stand apart from the rest. Without that pet it is 0.06 (0.04 to 0.09).
- The demons' swings agree with the 0.17 they take of plain spell damage. They are too few to rule out 0.

## Lash of Pain

| Owners                      | Demons | Undead hits | Median gain | Range        |
| --------------------------- | ------ | ----------- | ----------- | ------------ |
| EU, wearing it              | 11     | 221         | +2.00       | -4.0 to 2.75 |
| US, KR and TW, wearing it   | 3      | 64          | 0           | 0 to 0       |
| before the push, wearing it | 14     | 270         | 0           | -0.25 to 3.5 |
| EU, without                 | 4      | 85          | -0.04       | -0.75 to 0   |

- A tenth of 46 spell damage is 4.6, which adds 2 to 2.3 damage. 10 of the 11 EU demons gain 2.0 to 2.75.
- Only bonuses against Undead were counted.

## Reports

The reports counted after the push, by the wearers' pets.

- Hawks, EU: 1RgmqnQfkHJCbwpG, 1aRGtAzB9bpdmhfZ, 2fnHZv8gPra1YqFd, 3XzA6cgjLZFxbWfk, 4vkwc3g7QyRjN8nY,
  6HVpZYkCNRMrta8K, 6JcYBvRadWCKVpQw, 7Y9rh4nFZKPNvbqf, 7qp3Gm8xNJCdFM9t, 87JYqAG2LFmWQBya, 8tvLJMFQRTk92bVm,
  A34Pxn1dv27XHZJL, A9XNTFakLjQ2VY8Z, AY7JX6DTMB4HRFmj, BtfFC8NPVKQmnzGy, DdVtkxMygPzhRrQW, F4btG7WBA1Tzvykw,
  FVxym7z1rKMkbgjA, G1D7HaBQZ4bgrkM8, KZjwxgvnWMmt3YTa, MQVcp4gvNyKTL9Wb, Mv2TRPB4hfaAkXtG, RhGpWw9jXQZNdgCz,
  TDpL3mYwXrWRgPxy, XwxhF93VavtLd2B8, bFgqCh32cpAWN4yR, dDmXGPcrMZbfaCx1, gj6fr4q9hQTFXvH3, jr8kPm1tRbT3nyFa,
  k9BTXad8nRMfFqYv, kwG7q39vVpjDdJHb, mx3CDXgJMk6vQ2ya, nRkJcY4hGtMwgyA9, naXt8z7GjMRYwT3f, wxPVAF4W6KvG2trQ,
  xCrRf7MHLZgK1aPv, yB82JzjY4M9GcCgN.
- Hawks, US, KR and TW: 14XVtDkabxGHPKTj, 2RckbYJWtFXmL8rP, 64qjVdA8DPJaChF9, 84KztCgFHcrf7RTX, 8LjmzAhtwdqyNRVv,
  AC8bNfamKLjTVcDp, AMdfk9Cnch7Kq3DP, DXw1jRnzJvL9xgmK, FVRN2pJYfDPnQGHh, GtC2VjqBgnx6dKZN, Gz3Z2jQcnAhK4m9g,
  HaGKBdyXwRpvLPtj, Hf93ndqhmK1JYFQW, Hjfz2h1wqTMKRYQy, LQtj86CG1FzAxHgh, NQvHtyfRMAm1j7Yw, QH2VAFGk4J791cNZ,
  VkgMDyY18twZBjTA, YZFmdWA6kByph1G4, Zmft4RpYBv3L7hyK, bMhfzX19WNnpQYTJ, cWn3GQqM4b1zJBfp, d1nF8PHNXCJpkvg7,
  dFxKyhY8QnvWZM9B, dp1DFtJWXnBYTGMZ, h67CAXfTJk3YMqFP, jBd4gZn7z1khHYKw, k4D9JQvnVxX8qHZ3, kDN3WqKtagfjZBnv,
  nC2KRAJGmwXdbhvp, pBQGCT7xWa13NqFt, pKP1xrLWy7Hw4Jvf, pnVP92WH8dbfaCtA, q7FYQgDzLdmARhnc, r9YGvm6yDRtXz8FM,
  rkQC7Lg1XwczZfMJ, rp7RX4QKCnqdYjBw, tRLMTbn8HjFyYKD1, tYTVQjZdcNhADXPC, wDyP7MfBhpqxYr1N, y824Z6T3L19tJA7v,
  yzTp6dgrWR4k8NwA.
- Tamed pets, EU: 1VXxQq3b6wfF74Cj, 3XzA6cgjLZFxbWfk, 3xVycg6HM4tLzpNq, 68DNpw7XLbRfAnH9, 6JcYBvRadWCKVpQw,
  7rx42jgak1pfWXbD, A47Xr1RVfYdDpJWH, A9XNTFakLjQ2VY8Z, AY7JX6DTMB4HRFmj, Ac8HTNCqwX1yGK3Q, AtmjRn34B9KxZPDG,
  BVydCbwXmRqx21Kr, D3XFq86HRBdMxYmG, DWdH43Mam8Tcbfkq, DdVtkxMygPzhRrQW, F4btG7WBA1Tzvykw, FVQy4wMgNRa6xtAX,
  FfmvwxaQHqCnTkjV, Ft2NCWLB4M7pcAGq, G1D7HaBQZ4bgrkM8, GLJpmr3Z41KXfYaD, GPQ9kC3fcFhw6Lnz, HWqK28yNMFLBXhQd,
  KZjwxgvnWMmt3YTa, L2RnHzmMNDWyjTZP, LJVmP1NM8Rqh7Xdg, Lt6jVpBhT8N92dGm, M8fD4QArmdkjGPwT, MQVcp4gvNyKTL9Wb,
  Mv2TRPB4hfaAkXtG, QdkjbpNKaqTtgrB1, R3g7XP4a9dFvDjpq, RhGpWw9jXQZNdgCz, TBrF7DbdZ1zxn3q9, TDpL3mYwXrWRgPxy,
  WgXDxB6ra74yVNvf, Xjn4WHMdgALQfZhv, Ygfm4yjwRav7KcCT, YtV8p6gyAhrqNLwm, ZfDgXFRWJ1MxaY9k, cYZ8wbB9QGJDrh4M,
  d7whTNgyKCkaf2vc, dDmXGPcrMZbfaCx1, fFp2xtq4Y8X9HVzn, gj6fr4q9hQTFXvH3, hZAgz96NbqcPf7mW, jr8kPm1tRbT3nyFa,
  k9BTXad8nRMfFqYv, kwG7q39vVpjDdJHb, naXt8z7GjMRYwT3f, q12TLfwCNzBxWmnZ, qDP3yzRW1ZgH2wpn, qjyJmrQRAxfpBWHL,
  rDQLx63t1wXmVBAa, rFfn38mdC7WTA2K9, rGD3bCxMXnWzNY8k, t73ndjNYxF1gkGQJ, vBY8M6y9bKwAjqnP, vd6P4whcjqBRyNZ9,
  vmhPXztanyKAGHNJ, w3Vf4tMYJrZhBvDd, wxPVAF4W6KvG2trQ, wy13HgDb6NLh72GX, xTykGQMVCZPDYjzJ, xZjRpzLHwvhQBr7f,
  xyb1wgckFQHZpvtK, yB82JzjY4M9GcCgN, yD2x8LrJC9An4F3R, zJGjfPFWytnkT1cB, zX4JQjbDktpgPaGc.
- Demon swings, EU: 3b9Xxmd1DhzCTqYF, 9Lb3Ba1jWFphkG6f, BYQPJrhVaAwgc3dD, JQqmNyMLhX6PgRrt, L7bpCHdvgy9ZhkMx,
  cpryLNFD2KmMHaW4.
- Lash of Pain, EU: 7zTb4JK2hRt8pgDa, 9Lb3Ba1jWFphkG6f, CzgjG6xJykhqFMRP, G7hqand9bwxWrgPD, Hwa62MZrDY1L7BPG,
  J1XfdVP3atHrngqG, WkQZNYn2JKHBFA1D, cpryLNFD2KmMHaW4, mWvg76KLNMrVA3f2, r2HqFJpzfVjYcZtn, zx9Dy3taAV6dQWGn.
