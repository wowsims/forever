# EV-0008: Windfury Totem rolls on melee abilities, never on spells

- Claim: Windfury Totem rolls on a main-hand melee swing or melee ability that lands, Stormstrike, Shred, Rake,
  Ferocious Bite, Claw and bear Swipe included, and never on avoided hits, off-hand swings, DoT ticks or spells. Holy
  Strike rolls it while it strikes with the weapon and never once Shieldsworn makes it strike with the shield, and
  Shield Slam and Shield Bash never roll it. Of the triggered hits whose spells carry Not a Proc, the Seal of Command
  hit, Judgement of Command and Retaliation roll it at about a white swing's chance, and Windfury Weapon hits never roll
  it. Of the off-hand abilities, a rogue's Shank rolls it (EV-0155). A melee ability that lands and deals no damage
  rolls it too: Sunder Armor, Disarm and Rend at about a warrior's white swing chance, Kidney Shot, Expose Armor and
  Rupture at about a rogue's Sinister Strike chance, and Garrote and Cheap Shot. A warrior's Hamstring rolls it at
  about the chance of the warrior's other main-hand specials.
- Sources: combat logs after the hotfix, ranks 1 to 3 of the totem, seven players; report codes not recorded
- Game build: not recorded
- Date: 2026-11-13
- Pull request: #1006
- Later count: the triggered hits with Not a Proc, Holy Strike, Shield Slam and Shield Bash, §Count of the 2026-11-25
  to 2026-11-27 reports
- Later count: the melee abilities that deal no damage, §Count of the 2026-11-14 to 2026-12-02 reports
- Later count: Hamstring against the warrior's other main-hand specials, §Count of the 2026-12-01 to 2026-12-20
  reports

Combat logs after the hotfix of 2026-11-13. The rule for which abilities rolled the totem came from logs before the
hotfix. An ability rolled it only where its row requires a main-hand weapon or goes off on the next swing.

| Hit                                              | Rolls the totem                                      |
| ------------------------------------------------ | ---------------------------------------------------- |
| Main-hand white swing                            | 851 of 4,574 (18.6%) at rank 3, 145 of 858 at rank 2 |
| Holy Strike                                      | 58 of 277, 22 of 73                                  |
| Stormstrike                                      | 58 of 295, 17 of 100                                 |
| Shred, Rake (first hit), Ferocious Bite, Claw    | 53 of 332, 33 of 213, 11 of 78, 3 of 31              |
| Bear Swipe, per target hit                       | 27 of 140                                            |
| Sinister Strike, Eviscerate                      | 25 of 107, 3 of 24                                   |
| Extra attack swings                              | 34 of 216                                            |
| Avoided hits, off-hand swings, DoT ticks, spells | never                                                |

Before the hotfix Holy Strike read 0 of 115, Stormstrike 0 of 111 and Sweeping Strikes 0 of 166.

In the sim, off-hand autos (rogue 0 of 2,406, Fury 0 of 1,318) never roll it. Nor do Whirlwind's off-hand hit, ranged
attacks, Thunder Clap, shouts, Consecration, seals other than Command, shocks, Deep Wound or poisons.

Of the triggered hits whose spells carry Not a Proc:

- The Seal of Command hit (20424), Judgement of Command and Retaliation roll the totem at about a white swing's chance.
- Windfury Weapon hits (439440) never roll it.

- Count: §Count of the 2026-11-25 to 2026-11-27 reports

Holy Strike rolls the totem at a white swing's chance with a two-hander, and never with Shieldsworn (1328544), whose
Holy Strike strikes with the shield. Shield Slam and Shield Bash never roll it.

- Count: §Count of the 2026-11-25 to 2026-11-27 reports

A melee ability that lands and deals no damage rolls the totem: Sunder Armor, Disarm, Rend, Kidney Shot, Expose Armor,
Rupture, Garrote and Cheap Shot.

- Count: §Count of the 2026-11-14 to 2026-12-02 reports

Measured and left for logs after the deploy:

- The Windfury Totem hit ignores armor in every log.
- The 100 ms cooldown is not seen.
- The Windfury Totem hit gives no Maelstrom Weapon stack.
- Windfury Weapon and Totem hits use a Flurry charge after a crit.
- The logs of ranks 1 and 2 add no attack power.

## Count of the 2026-11-25 to 2026-11-27 reports

- Sources: public reports on forever.warcraftlogs.com, zone 3000: the paladin, shaman, warrior and rogue streams of the
  918 reports listed under §Reports, starting from 2026-11-25 02:00 to 2026-11-27 13:49 UTC
- Game build: 1.60.1.71037 to 1.60.1.71139 by report date (71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25
  02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC), in reports starting after hotfix push 114399 (2026-11-25 about
  01:15 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-11-27
- Pull request: #1287

The logs carry no Windfury Totem aura. Count a hit as under the totem when the same player logs another Windfury Totem
hit (8516, 10608 or 10610). That hit must log within 10 s of the counted hit.

A parent is one of these:

- a landed main-hand white swing of a player with no off-hand weapon
- a cast melee ability
- a Judgement cast
- a Retaliation hit (20240)

Count a parent as standing alone when the player logs none of these:

- another melee hit, melee cast or Judgement in the 150 ms before it
- a Windfury Totem hit in the 110 ms before it
- a white swing, melee cast or extra attack in the 110 ms after it

Do not count spells, damage shields and periodic damage against the parent.

A Seal of Command hit, a Windfury Weapon hit and Judgement of Command's damage log about 33 ms after the hit that sets
them off. A Windfury Totem hit logs with the same lag after its own parent. Give such a triggered hit that logs up to 75
ms after the parent to the parent, with one exception. A Windfury Totem hit can log at or after the parent and before
the triggered hit. If the triggered hit logs 12 ms or more after that Windfury Totem hit, give it to that hit and not to
the parent. If a triggered hit logs 75 to 110 ms after the parent and no Windfury Totem hit takes it, leave the unit
out. Require the parent and its triggered hits to land, and leave out a unit with a killing blow.

Count a unit when a Windfury Totem hit lands on one of its targets. That hit must log up to 110 ms after the parent.
Count a run logged in two reports once, and count players by name.

The totem's 100 ms cooldown lets a unit bring one Windfury Totem hit. When the swing procs the totem, the seal or
Windfury Weapon hit after the swing cannot.

In a triggered hit's row, keep a unit with no Windfury Totem hit before the hit's time plus 20 ms. Count a Windfury
Totem hit 20 ms or more after the triggered hit in the row.

Plain white swings have a median lag of 30 ms. At that lag, the same split finds such a late hit on 0.4% of paladins'
swings and 0.6% of shamans'.

The 20 ms split also drops the totem hits that log under 20 ms after the seal hit. On a white swing, 8% to 12% of the
totem hits log that early. So the Seal of Command row reads a little low. Split at 12 ms, that row reads 360 of 2,007
(17.9%).

A white swing and its seal hit together bring a Windfury Totem hit on 777 of 2,424 (32.1%). One roll on each at the
white chance would give 34.3%.

The paladins' white swings move with the 12 ms rule, since a seal hit given to a Windfury Totem hit leaves its swing
plain. At 8, 12 and 20 ms the white swings read 19.9%, 19.1% and 17.8%. These put the Seal of Command ratio between 0.85
and 0.95 and the Judgement of Command ratio between 0.96 and 1.08.

Units that stood alone under the totem:

- Seal of Command: 2,424 of 6,005 white swings that set off a seal hit.
- Windfury Weapon: 11,122 of 24,564 swings with two Windfury Weapon hits.
- Judgement of Command: 3,471 of 8,419 Judgements.
- Retaliation: 262 of 1,005 hits.

Most of the others had no other Windfury Totem hit within 10 s, another melee hit beside them, or an avoided parent or
seal hit. Compare each ratio's row with the same runs' lone main-hand white swings. Bootstrap over runs with 2,000
draws.

| Hit                                                               | Players | Windfury Totem hit       | Same runs' white swings  | Ratio             |
| ----------------------------------------------------------------- | ------: | ------------------------ | ------------------------ | ----------------- |
| Main-hand white swing, paladins                                   |     128 | 1,746 of 9,118 (19.1%)   |                          |                   |
| Main-hand white swing, shamans                                    |     416 | 12,392 of 65,743 (18.8%) |                          |                   |
| Main-hand white swing, warriors                                   |     157 | 7,123 of 41,338 (17.2%)  |                          |                   |
| Stormstrike                                                       |     386 | 4,248 of 22,728 (18.7%)  | 12,197 of 64,827 (18.8%) | 0.99 [0.96, 1.02] |
| Sinister Strike                                                   |     153 | 5,392 of 30,518 (17.7%)  |                          |                   |
| Windfury Weapon, two hits after a white swing                     |     375 | 0 of 9,060               | 11,717 of 62,076 (18.9%) | 0                 |
| Windfury Weapon, one hit after a white swing                      |     311 | 0 of 1,197               | 10,599 of 56,137 (18.9%) | 0                 |
| Windfury Weapon, two hits after Stormstrike                       |     353 | 0 of 2,950               | 11,540 of 61,160 (18.9%) | 0                 |
| Seal of Command hit after a white swing                           |      53 | 335 of 1,982 (16.9%)     | 1,116 of 5,891 (18.9%)   | 0.89 [0.79, 1.00] |
| Judgement of Command                                              |      53 | 667 of 3,471 (19.2%)     | 1,116 of 5,891 (18.9%)   | 1.01 [0.93, 1.10] |
| Judgement under another seal                                      |     125 | 10 of 7,445 (0.1%)       | 1,618 of 8,366 (19.3%)   | 0.01 [0.00, 0.01] |
| Retaliation                                                       |      34 | 41 of 262 (15.6%)        | 1,156 of 6,569 (17.6%)   | 0.95 [0.65, 1.27] |
| Holy Strike, two-hander, no Shieldsworn                           |      58 | 722 of 3,779 (19.1%)     | 1,174 of 6,240 (18.8%)   | 1.02 [0.94, 1.10] |
| Holy Strike, one-hander and shield, Shieldsworn                   |      67 | 0 of 6,484               | 550 of 2,784 (19.8%)     | 0                 |
| Holy Strike, one-hander and shield, no Shieldsworn                |       8 | 30 of 247 (12.1%)        | 62 of 335 (18.5%)        | 0.66 [0.45, 0.87] |
| Holy Strike, one-hander and another off-hand item, no Shieldsworn |       2 | 2 of 23 (8.7%)           | 13 of 71 (18.3%)         | 0.47 [0.00, 0.83] |
| Shield Slam                                                       |     114 | 0 of 10,331              | 5,715 of 33,252 (17.2%)  | 0                 |
| Shield Bash                                                       |     119 | 0 of 915                 | 5,976 of 34,605 (17.3%)  | 0                 |

Take Retaliation's ratio over the 25 runs with no off-hand weapon, whose hits read 36 of 215 (16.7%). A Judgement under
another seal brings no melee hit, and its 0.1% shows that the Judgement cast itself does not roll the totem.

Read a Holy Strike's main hand, off hand and talents from the paladin's last combatant info before the hit. If none
comes before, read them from the run's first. A two-hander is an item of InventoryType 17 and a shield an item of class
4 and subclass 6. Shieldsworn is TraitNodeEntry 137873 in its talent tree.

Every Holy Strike unit had its gear and talents read.

- One paladin with Shieldsworn whose combatant info shows no main hand read 0 of 16, and no paladin with a two-hander
  had Shieldsworn.
- The 8 paladins with a one-hander and a shield but no Shieldsworn read below the white chance on few hits.

Count Shield Slam and Shield Bash as cast melee abilities under the same rule.

### Reports

18rGgL2wPx7qmdFJ, 19gRNjmfHVhxMqQk, 1A9qN3vFnLPM4akZ, 1BHFaLjkpGNX2Q74, 1CjmyXK6z4YBhGrb, 1cMJgKPz4L9mjCDR,
1GK2P4gNxLAFJb9T, 1GVFdqKt6NazhyZn, 1hQbfAN8LXymT4cG, 1KFxYa6Ctp32dZrH, 1kQpTgr2f6dJa4FA, 1KYLnP3wNVTmRAjF,
1Lc9A3GxD6bZnT7P, 1LRZdgNKnjt84236, 1Nb4CBvQVWHq2h6R, 1QbjvkBdPAHRW42f, 1qNVZ8XF2TC4g67R, 1RgcD46CxQNkqMbh,
1rhpJzxCRLAXnMga, 1Rmp8VQkdhTKqM2a, 1t7Ggnmz3rkwqQ6h, 1tYndm9JyBRZKxvw, 1VDma8QZ4cJFjYhR, 1vGK43CRbZNrWJ2k,
1vJq7MCTrf9Z4XFL, 1VRbCQD4MkKtY97G, 1vw7Rxz8HbBamgCZ, 1XC4jKvcAyZktzTH, 1xQzTJaPd92LMHXn, 1xvcXyZ8q2KhrjtP,
1yDnJQ7X4ktzhfvw, 1ZqQRvG8jH93LzWa, 26JmqG843RnadNvc, 26RK9CBMPd3hHLm1, 2a6km9Ht7r3Xq1g8, 2brBcn9RdvCXJ8N7,
2ctkbP6XFzvrV1Hp, 2fRCLAGyD9BJhgaw, 2gw3GJC8H9Wac7VN, 2hcGL8FdDgK9xbrn, 2kABqFyMrcTt4Vw6, 2kFMRmJ1LvGan9Hp,
2mqWBQ1ZnFdMw6Lk, 2NdqPDAnRkcYKymT, 2pGV3JHtvhzLQwby, 2Q7GvzJNyALBRYmK, 2QDX1L8qd9wV6Bcm, 2R7ALKgqnrtDw1bM,
2wb6MrfNa8WDpmYR, 2XpcKbnHDmM7BGLj, 2xPZ93r67nvyjzNJ, 2ydNQvFJDRn4rqc6, 2YpGW13f9PVqRCFz, 2ZpCcwFGyhR1jYxW,
34VCpxDkA67yXMRh, 36ZDbcGTn1HXVJAF, 38rbjAPwy1hak6GT, 39jmzGHYTCqphDAV, 3bGgymXALvdPQkjT, 3bzCJLdDhwKmYa8j,
3cabDLxwK71Gzq2Q, 3cwpNvMJ2DRzKQn4, 3DZMWgRJVCXFc4r8, 3f6byPxGr7FTAn1k, 3GDkvFaVHyPwZBbT, 3HkyDRzP2pFKAwZY,
3JyHpQNTWYqd8hLg, 3mWqMXnLwvRH1krA, 3Njb6aykp4DL9TxK, 3Qfc9mXPrC4LvAYa, 3QJHTph6ZmvBaWqg, 3vGFKk7DWYbmhHNB,
3vgQX9MBpTxWqdJA, 3y6mrbMA4WTzCKQB, 47n1kLKWxF2QJcVy, 49v2KV6RbYA8rkX7, 4D8vwPGafYM2JXtT, 4fqgchKGL89T1dtJ,
4GqQdz8Wk3ghfVpb, 4kJxQBqRwjMnNbFC, 4LkmF7bhjyvfHNGp, 4MwRLFYpW1dhXZJ7, 4N7JG1rdVQRCaYwn, 4NPTQjzHdJXV2k3C,
4nYCTV3gLw1a6fDz, 4QCz7P8habckWf2w, 4rxZTmvWzyVaFYnw, 4wVWJHQqMRaCYdPB, 4ywX6fzdQWAK2rjx, 61YHpkvAn87C2XTQ,
63Wz12wtpkV4Tm89, 64QdwCYnxRWfyzhK, 64VvCJkHRPNnTr7x, 67pYFZWdhKj3czNH, 68wpP3ZCkbmfcRgh, 6A1gqzVhZ4NQrfXJ,
6AQy17cKmDxqRLj8, 6CcyNAM8VPYTRDHZ, 6FL3JWrZpM1nazG8, 6fWhPwtyRFjCKdGr, 6gbwpYXzM4Wm7nr3, 6MLZVgQzKdJcnGw3,
6QTwFvjXVNg4bxdR, 6wLYJAzn34qGHRDQ, 6WnAcHKD71rm8FNg, 6WrQNGAH3JRtjBvp, 6YGCTMrthm1djgVz, 6YwfLnGqcKW49AQz,
6YZpvDf7xPtaHGdC, 6zxMaXpqJZthrQVP, 72PvpmHhQMGDcNK8, 7a1nyY2bDcrBWjFJ, 7bJ2HDncV16ZkMwN, 7dBrzHDjR38Mg4yA,
7dgQ1JGLAwNMc6rn, 7dNzya3RJFgK6qtv, 7FXNhzmxGRPCDArk, 7gmBVrb8Yw2njLva, 7kKrXdhgtRQADfCv, 7rTZvjNdnphB69Fw,
7Wg6Atvb2z9FPTak, 81JNf39X6TarqbnY, 82HPJWp9QYkt7Rd1, 8DzXpa6kv1TdtwyF, 8FKtkJ6ZQvMAdChx, 8FWjnvVz6Dx4kYqy,
8hvJVgGTfp2MdALR, 8jcZ3mKQdPnFrv6W, 8LgnGkDpc1XmVdPz, 8mPrCJhQBxFATzDw, 8nHNJDbjCtxqfy46, 8QMBWLjvZ3xAnC7f,
8tr4HgTRwPJnAvVp, 8vXQDZKGARW9n6gH, 8wRgnQyar4NCtZF2, 8XtTB1zQfNWvgRmG, 92gmkCqZMFrNX8aJ, 9bk4hDg2LJCYGMqw,
9CgtkpAYqGjxP34Q, 9dYmKrpxnv4bXPLq, 9fgQdMHVxmrz4KCp, 9FK16WdHhx7MJRkj, 9hG6LZgBVPf81yqn, 9hxF4JqcMmRt6N7g,
9K8tJGrwBM3ZyVAC, 9nTMVRb7NHZk8wpK, 9PRCFnY1cLqm84bt, 9r6KyXLntwx2TjQD, 9TQGam1zPXkv6FNc, 9Xrhva3DYRgTp1fn,
9XWgdaHKfhAZGqx7, A1f6Nz7wvqTPyWR2, a32fzrNFmdv8ncHW, a36XDh1PGn7AZRBQ, A4Q7Ffk8d2bywYJK, A6HQvyX2zdpqZGRK,
a7BhrgyQtXKvD3fw, a7VDZcCkGArwj9Nn, a7zTgY89RApX3vdh, A8Qt2rwkBD1H6VbW, A92c1CMH4t3qDphr, aAMF31kZcCg9mhtw,
aAXP2rwx386LWR4g, abmkXCpq1ctzvdVQ, acRTKYNVf8jqBp6r, AdGw8Zz2hBPmJrap, AGFnytWBwrVaPYxm, AH6TBtyNLVafD2bq,
AHkpwbv6Kz7j1Rmn, ahNJZDpnk2AjcHq4, AKFCNbJxXcgG9HqB, aL7VmXZxPdgcBtjG, am18k4AHTdGfPY6p, AMJNPry1zcfbhp9Y,
AMz3V19cYJDPRGxd, Ap49agwB2DjCqTKX, Ap7PtJqWG98XdcRD, ApkFaxd9VJ2WKHC1, ARbzxJvc4H1Y2TVj, aT3KAB2Gxmg1nbW6,
AWvBhzGQwrC2q8Dd, ax8YgMTZpWn134fJ, AXrWD4zHC3Bw7Rx9, aYMtqpDLfwjHJNgF, B1wqgdmvzbnj6yGX, B3HmPAFCX62nzTZJ,
B6PGrjxaJZhzRcH3, b7A2GwV6LX1py8an, bBjLknhNdRY4PVKJ, bcA4thgFNvTp7fJ8, BCTaLXZkrdv4H9Q3, bDrqLVtKRgvdyWCn,
bFBk93mWvrMYTzP1, BG4N36RXby1dZWQw, bgA1jqYmzZy7prnt, bjgRvLyph2tY1Hk3, BJKCH3pRvYwfLQA1, bJmqdK9G1fpHrMtL,
bKyhC8ZqN3PL4rta, bKzRWptqfvBNYVgn, bNfrjh3dkPDBc6QC, BpG7tJacMmQvnADX, bPNtwrC3hqWZnHaL, BpPK1dqgHmabYhzX,
BPvHnWzkm3RphtM8, bQNMKCm83tPgjXYV, BQZN8dxGX1VMntA2, brpW7tczP6BhXCJm, brPZjRMJNWgqDfGh, BrqpdcJZWn87kzKQ,
bt74WwCDTVPkj1g9, BTGkdCFrYaMXcK6j, BTMtXjph7ALdmY4a, Bv1wAbztjpXh93Kf, BVTqDhyLKJ3fC247, BWcP4pDq3xAkKF2r,
bwHFvLP4WjpnZdV9, BX9WctQ6nhvpNwAz, bXBgzWNVT96xjKaG, bzJnKNda4hqAx2VQ, c16JYkpwMqXG27Lb, C1YgTGH72yqZXBKQ,
C2wBnYjh8FNz49tH, c6jzx4GN8RWJV2rF, caACJQLHpMW63wFK, caGNfvjQ28ARWrgw, CbmhaRgpvDHNX4fA, cDqA68wHMpG9XtvQ,
cf9LwRYktpgvZdH8, CKkPraJXn8VZTWwD, Ckx26f7qRHKVZtQc, cmjTnH2apGryXR1Z, cnVLJ6zjaGKmvAQW, CP43azxGMYVA9Kch,
cpj81zXkNTVvfaYb, cptnZx9XyvQTKrgH, CqghDQa4Wck6xn9R, CqyAYjZfgTXt6c17, Ct8h3bmqHwaMJNFV, CTN4P9mnJQKWGF23,
ctZHRaw6fjQzNpW7, Cwd6R7z9DZaNk1Fy, cwHmTyG2hjPJZCFd, CwPmfHnpGatLbrgF, CwRq8LgZbADvXcHK, CWzTr4MJ3kaLFv6Q,
CX1G7TdwM2j6RHc3, CXxJY7qTBQj6zrb8, Cyg6XrwkNBRhKVvD, CyKNVFw4gT8Abcjf, CZgyWr1B367LkmfR, d6gATYKrjCR92Ltb,
D7v8drx9f2tzPX1Y, D9AFj8XdBmWVyghk, DbCx3kVZd4rhHctY, DbF8vdNBqjm7xk4w, dcQWwRZJY3kypXvx, DF8QypnPhWAVd9cH,
DfMFk4WnxwYQ9Jjy, dfMxt9wB7TyDg64F, dg62VP3TLzFMH1yb, DGa2nzvKcRwJ6CQZ, dgxVz1N6JjLk87Hm, DH46zMyNxbfvRB3d,
DHqLyQkBJmKvTd8A, djQRFhNTXcH8GK9v, djZxw6JQNvF3p9tb, DK4mrkH2P3A8hdBC, dK7FnxNGvyDBwL3Y, dmjNkCawBR43YZQ9,
dnkGNPmLfKzQtDb6, dP7TQfaVDvYy6ZhM, dpbM1J6LFmyY4cqj, DPnkL97rzKWxGZbc, Drq36h4GjkyZc1YR, dtCm3xkDnZ69GAzy,
dvPRYpkgNZGLBtbx, DVYJvWrBtQ1TzPyb, dw2W31zrBtJK9kn4, DW7pwNrqbmThAXJc, DxT2ZgWXR6pFdJnm, DxtGXzKBj4RYhbWA,
DYNjAwqfV9G12hyW, F3APZwzBxKrD1QV4, F4tPJ1naGrxXw32Z, F8mqnzKNrWxt49aw, f9TXacGhzMwHJtWQ, fa79v4MjVc1HQpBq,
FAbJagHQBP9YwrdM, fbavzRhPHBd7GW48, FBTAPRnfg6Gmj9bX, FBzKJ8QpdtP6yY4V, fC7DRtA3rHc9PWmX, fdxgt3kT4Gcbwa9B,
FgaL1JfRMrCKVXhn, FgBDkdGTRjyb8taY, FGKkA3RHhqTyJz8L, fGN4YpAdHJgVTy8D, fgxYymPZAk8hjpX2, fHbWMNakvtpV8yhg,
FjJCKPm2TB68Gqaz, fKdVnWAbtYXFmJZQ, FkpnHTtVXzxLfJgc, fn7Vbc8FvzT2AqyD, fNB1YKqMvkmnw49L, fNbDYhwtGmqvnWZg,
fqjQ3tPhpvdB67NR, fraG7Rvw1MyzCcdB, frQPY8HN4zqv7pna, FRwzvMCcZd6m8p4P, fVaQLr7wXTDZRdHn, fWJCNTz48aYgtpMn,
fWThRQkH1V8Fycjw, fXdhgm3Hj6NQWRa9, FxTLZ3q1CRKnhkMw, fYKd9Zjagvh6zcT2, FYtx9NDJwpgn8jPZ, FYTxWjmBCpv7a1h6,
g6ZRhL7TwK1BJWxb, G7fZJ8PNbYmKzkB6, G91hAB8gPKqFRwvy, gAYRWV4bkDHyM6Z1, GbNJaQjMq2gFKYrv, GBXThc4QZmWaxwNb,
gDXAZR81HxqPcMaw, gf6vF3aMTKPVyNYR, GfaZ4ARcmFjpMtb2, GgBQFDAdZV69L1vn, Gh6TaJX7DpHPW84r, ghq3Cy6Pr217HQGA,
GJVpXkRPWjd8F4L6, gk4XQKb8hvM2FVrR, GkbhZnVD7T4r1tBM, GKjtXQ4aVknfxNCR, GkWJbPMFmd1vDy8K, gkztZmYr97bL641Q,
gN3byVCW8GYPjchp, Gp4FkNwgRtQm9Jav, gpd9AcbwzXrN3BGY, gQayhdcrk4XVKHZf, gQbyHxYXPahG6rL4, GQTDFpJ37ghxkdjC,
Gqvf8dNR3mpJQg2b, gt2k1FTHwybp948h, gt3w2nyX1R6NaCd4, gvnAQwDWXt1b7Nqm, GvPtQwrZ3f2jdHnJ, gW4kh8mjV6v1xdDc,
gwfJ2jaXtz9nRp3q, GWP2pX7JwAkY6xdH, GyWbXnY4rKQmvdF1, gZD846abxYNmL9dt, H1XMrcwL8dqFQ3NB, h2FHr9mngGdYNwf8,
h2mDpLbQjRkFcyqY, h2pKkLqx73vJrgGy, H38bqGc41KVfnXDR, h4a6NWFz2xCgyRQ7, h4LygMta2rx6NFjH, H4NKJ8b712tZTYzj,
h4T7f1xyYnrjMatW, H8tmqxfYnA3rNDzP, h9f6AZtxCaKRG4k7, HAwYkyW7cGRdzJKC, hbc3TVJG4qWxCzwH, hbqPWQ2CAMywdYBT,
HCnw9LXh3xyMk842, HDa7AFZhcQjyxkNb, HdZVFxP8BNrA9LKm, HfCQy8v7zjp4YFM3, Hfr4C7dw8QK6P9qa, HgfPRCaVm2JjwkLA,
HGjkhPAZB94rF3RN, hH29am4pkJ6GTLC1, HJ2n9hwpKtmC7N4M, hjGbJ79AtwMCRYLr, HJnCwTkYBN4yaMtG, hJNLkZ96njQgyFbR,
hLy4ZmQJcGAxbHjT, Hm1BFhJy9NVgQXzr, hq6L4vDAgjyR13Gz, Hr9dPBa2WTwDgkCp, hrkQg64MB8PVnFLa, hRWn4VzYav8N2XMr,
hTJGqvQm62fA1c8M, HTL64xpkqPQFaBnK, HtNp13TyrPJgjwcv, hV623wCTDXrGY7kb, HVKcGB9kQRwr6jgF, HVzCdpgaNfKPmG94,
hwLAavdWX92T67bm, hWXY6AnGP2zZKfBF, HYgxLwn9ZfqyVBN7, hyXtBKnTzDrL1RJ7, hZ4XjLwdYK3GBWgV, j1KxzPDvwZt97gQy,
j1T2JWFaAzDnVPpx, j2cdX4Bvbma7k3DF, J2hyFK3rLQAgXBx4, J3NdQnyhvjGk9T4M, j47kzBXZnqAHrt26, J4dfDTPhZbYwNRWV,
J6WraQRyLD9THGkb, J9yXDz6WPxRQV1Z2, JaL3VbPpkRDdgfCZ, JBCPWw1DYVtKZyMT, jC3rgDMNtaRvF28d, JcAMRkvXnYpjyt2P,
JCKxQ1PgBdv3T4z9, jF9NngV7G2fAmrX6, JG89gCcma1Lbxrfn, jGdntFWfrzT4qNcA, JGH2KWTyazZ3Bn74, jGMnwg2qJKaRvbZd,
JhaxcCP6QXnNVBGf, jhFx2XRzg9t7bnqN, jJd4Ry37YFkHhTN1, jJNwTZXPn7d3xpzQ, JKHvn8ZpcQkMWwm3, jMcNFPGb4km7DWHq,
jMgBAW6JrbYZGdaF, jN2KfPkWyQtmY794, jNrTt1R4H2VAxa3m, JqznAcxDtY4TrGH8, Jt1xkrfwFH2dc9AB, jTK9rntWqzRGBkPY,
jv83CX6APKrwHtD1, JVYnx24MLvbfCXWD, jwPLKRCxz8D9v7q3, JY1mwhjcVDzfvQHk, jZKRVvhCXWwMcATb, jztPrG261ZqFbwL9,
k247tzK3MBV1Gqdj, k2WAQzCg4D31jHY7, K6tZDmGCzM8b9Wgk, k7KraJTRmyGDBgWX, K8jT21tXBbDzqfNY, k9VyMhnXLHBWdv4p,
KAHJGVdzn9CTLPDW, KBnjRA8TXQxJwNtk, kbtPNGaFfWDVvAqX, kdTc4CyXAHfwJ8MY, kgWaLCVTJMmKRfG8, kGwp4jfcRqWdA8V7,
kGzKj9yWx8gLMPFT, kHDxMqYTjzaVp196, KJBFpdr24f8DACPh, kJrnY93jX8cTpRgM, KkgF1hCnZG4f6pyb, KL9mjTYDkwMztf8r,
KLRbwZfpmJPT4dCA, Kmbk3XVJf19djZ8B, KP4yDdYrnVkzJCvj, KPdB143Mbq298kWX, kpjG8qZXVTYr6fzv, Kpw8VjAGfJgtDaqn,
KqjwWn3L4VGxrcgT, KR3QD1XWnkPvg7tp, kRmTQvP8Wd3KGaA7, kT1PNbfgAKvY84rz, kTFQG2LWAB6txwDH, KtkDR4XrTMhPFbBp,
kTKH1qFZYJhWvXVQ, KTPmpLFv2arCZQM1, ktQb4zJmVBTn8XFM, KTqcZFW4GBfDQdxn, kW2VAcCKXaQgj6nB, KwjmXy3CfMxzqJrQ,
Kx6vZYQbq4MhRV9r, kYRJ7hzQMZKb1F9V, KZAyNqgzHQ8VwtdB, KZC69BgP8Gjbxn7r, L2zQFx8RqcrGd91b, L9fAZv6Yy3gCaXjP,
L9Z46YzTVbKAa1Cw, La4CvGzTY9N2fMXF, La8TxdBfD4Gp1wKC, LF7bMxdTH13ZYaGp, LfPwjtc6NBRQhyKv, Lfrc1D4GtANzRyH6,
LGP7TNy2fgmXptac, LhvnPw6gN3kK8dxr, LJbYRmraZNPjkwTQ, LKnyVGdWXqZtj7wJ, LQB7y8YWvNhJpKVP, LQBb2mVrX6C7Zwcq,
LRfcBDvChK4dFmQa, LTd7z9pbrXRByA8m, LTghjaBXmkQxRKp4, LTNFDrMnqYCtzXJK, LvTjMrFwB2GZWxcq, LwNngyc6DQJKPt3G,
LwVQz8aXFHmgdZND, LyKAJnGMhRFqCH8f, LYWtXNDA416fbZyQ, M1HxD9BRqactTQKn, m1Zg8Xyc3qNKw2J9, m6LZPyz7BV2cfa9F,
M76NBqrJ8CYRPZwT, M96QwW3h2kLzbp1A, Ma4bGNvcFmPKLRYD, MAJ6TzxHPZFbC3Vk, MbwfjqT1ZcgQ492m, mC4grGRVQt7bWzaq,
mcfzXADwbdrpha9g, MDPTNtc39qbgJwxL, mdqwXZT98yF24fhG, mdW4tkwpqQbcATFj, mdwkArzCj27X41DZ, mjkGQfyqPYHNbVT8,
MKjXLWxn7t2maqd9, mkP4ZBTpfjAhHqVR, mn4rDtPhMbBjRFCv, MnFDbWt6VRPq7Cd9, mNTMK4J9PQcjCR6L, mqAC9Mxb2jKaXLW3,
mQAvYq6HaW2GJZKb, mQG9BbgMHTWhcfrw, mQxY8pRvq6GZykDj, mQY9Ky8hw1MxapZD, MraxCVPKNq3tXvy9, mRgyBZKjhvaF8Wtc,
mT3fzr2QXDkCWycv, MTYygR2FamzWrk9v, MTzwyCkcBmGF1qW4, mv7tLXGdKg6Pf9HJ, MWjq6dZQGNbPAmCR, mwr3TcJQ97zLxWyF,
MXrgYWNz9vAdfBcy, myLVgWMkDq2wFTZA, mYxwpkdVhRQ68Z14, mZMrJ7kG4gKnRNyh, mZXLCcMDA83pvwVy, N1mwtZPJH4vchkKD,
n2vGkQhMjbrVaf7X, n3QPKXJL4qVcDapz, n3rdXqkwCTpxc27j, N4MVKfbmGaxnyTwc, n7Ybfc6d1X43BQZ2, n8kQP29fLAg6ty3x,
N9XtnAMCPDgw2WKH, nA4tQp92bPKXTcWj, nagpM3v4PfNH2Krq, NaGRxz46BDw29ZCF, nB2FZ9X6GD4J7zA1, nBcADKwtLzZ6Xvf1,
ndfDtLVYvQkjA18W, nDfhwqybRFTAzWCg, ndWpkT7XhyGjgCtx, Nf1mCKp67RbV4aYv, nFGP9hgRZqYX4VWJ, NFq9Zy82RbzfLtTw,
NGDTVLr7vzQjnCYt, ngXG7k6ARBfty24Z, NgxjrYwAtDTnzKJM, nhAK9qwZ8j1CJcaG, NHhZcBYyCgPwbRta, NHKMJPBav21byfmY,
NHZDRvWa4Ktp8fdA, NJ2xDHnCAR8BXLMt, NJ7wY8nf1adxQP3k, Njp4xLmPQK2abHAr, nJyj798KC4vpBTPf, nKjFJq8WpYbrVkQT,
nmpJaTF61zPqWckG, NnzKjcv4MJ8pW1QZ, nP9qA6CvcZmzJVkM, nPb8aYB7KjQtpVNh, nqNJVadK4vRh6pLW, nqXHTh4WCaA8vw92,
nRawyr8fVmPg1z2K, NrnDjX89MqWzh4Bt, ntBPr23FkhfHc6AC, ntPxHFD7LrMhVTK8, nTz1vgfdJYW8XpKF, nvHWCVTxYyALmQtd,
NVzjvGHw4AYKCdy2, nwMgXYbWhqdtrGF2, NwqCWrRgmDB4aFbY, nYMWx3Jh9d1CFbKf, Nz3fQhYbLBRZnWF7, NZ8jY4wW6vTAcPCJ,
NZDRnm2c7VMtwxhf, nzYCARkVHK7wM4P1, P2r6JnBhkmdZfL4z, p2th9FBbA1vQWqPf, p3dCwMJ2tYfm8bhq, P61trNbgY2vDJc4Q,
p6jkqdCntWQrX9h3, p8Y6VTazjFfQMBZb, PBaV3yjb29QpKFxf, PBLXNA3MhxYWmTKp, pcbBrJWZxyH1va7D, pdLgB6R7qTmZXYDH,
pFv7kyr3RLNAQHCX, pgQfMcDWZhKGrq76, Pgw4CcbvtJLqh17Q, PHM8D1pNhFwKm2dL, phRP9VznDNWY7vB6, pjq4DwNbrTzJChgy,
Pk6V914wLHJpxA7f, pKQn3VGdH6krt7Nj, pLNKn1JQxYFvCWrM, pmtHqLd9ywK6BJPg, pn6B8K7C4xRyDQbV, Ppq9r7AQD1aG43zy,
PpTRzwqQxWC6vXd1, pQDbG9TtKfzdAPHX, pqTJFQv98mLjzNVg, pqZbQ7J2aHWjz3tx, PQzCL76fmZF1TyN9, PR1XaHMzYL6m47Gq,
prC4b1DB9TncPJXa, PRhNpFfdYD6AZqGk, pVzJm3PND6jYx7Cn, pXzM3KnQmjWHFyJq, py4fDaKRVrwLgMJA, PyjdHqGZ319xFvMf,
PZtg3RQp7qWmc2aC, q67Y8Pb9WKNzAyh3, Q6HafNPz8WkKRDtg, Q7fn64cVCFWZvrdj, q7T9JnbPApvNmBxF, q7YR82HNtj9PaAXp,
Q8dNpFKABzqmYgnJ, Qa6fLVj3qtmwZyWh, qBtGhkcNrmTWvfY1, QC9dD3haHPWAFwzB, QCfgHym3rT1dnXvp, qcN8ZYVRbvG4k7AK,
QdCD1HXv29Vfx8N4, Qdwvq8zpRZxMmyaC, qGh6RTyPrtdZcvDX, QhPGwD64B3nJRvZd, Qj2Jrt3c7gNYdXbZ, qKD4paBTGwCc8t2P,
QLk9CJjcFvV8a36A, qm9TLQKfh4XkxdtW, QNBp3PgVdCWZhcG9, qNW6chZ3xKJyzDpQ, Qp2a1dPzyYw9C6Bn, qPKr1A2w437Fn8ZL,
qQJPwYDvVcmWnh4z, QqLkgPf3Z4dznBtr, qRyrht1JXwjaNWp2, qTNVfgKrcaR2BH6h, qw39PXhgQfFvKRHW, QXGDnWtCRzmbHw4r,
qxjKRJhQTLfg8X1w, Qyq2NwYhkXgbTJ1B, R1cQHJbrNgTXhMFm, r2cPbQ8qypm4dwYC, R36GwPnbWzFDh8YA, R3G9jD8JpxMP2dqH,
R6DZNJLYhac9GkQp, R7h2av1qtVcnA6yF, RaTywm7xj13rBMdZ, rbmVLyJXATf6BPxv, rbx3kfZMXF9c2pvB, RBxaY4J8Kqn2dVDb,
RCPAY8dVcQLyTb6J, RcvBQDwjqyGK8ba2, rD1FxXbjfHqR2hZy, rdMX6KAbzaC79mjq, rfRN4ztawMmX8g7J, rgjPnt9fdb2LV43C,
RGXVBz8Lgmxnh76p, Rh8bJQwLvfxXNj32, RJ8x1nWpcFkT63V2, RjKZgWQXzCDy96fB, rJR39MYVP2dFnKGv, RKVW1aHYvmMpJZqw,
rMCmp4hHbNaxdQTZ, rnKfzhvWQ9CM3x87, rpC2djgBFnNX3k6z, rQ7Wh2GRMZnCYgzJ, RQLP96W41TZpMDxc, rqmgD9cvdXVC3wMN,
rRDf7FH86CK4Mc9W, rtPp1Bd6L8yQZCNh, rV3PvW4Ybd968Hhq, rvPn71AMTwajKNdG, RwVxTazcb4dt7GN2, RX21f3PrDtFq8K4v,
rxZLXvgAYFwWh4D6, RY9qdZmKhWr7JXnx, RYa1QjNTnCqWc8kb, RYABNJ4qGpFjXk9n, rYj7BxLKmAN8t2fv, RYmXFtrWGa2Qbxyz,
t1mVavq6F7jWDpLM, T1NGrjkVRcFA2HQW, t1pnrqdgKGYmA7Mz, t3b8rm9h7CNXag26, T42XR7LZx1vKwBqQ, T6j83ZBPkmzxJVXa,
t6NvxDXjVhKWHkRp, T8WbQNzjkqx2YP79, T9VhaMAGKLjnHQ4b, T9YDXyFLHhCftMnc, TaJpz3RWgPMyB4h1, tAngrYpMmx42KBjZ,
Tb7wK1X9Lz8MnaV3, TbdGtk4H3aMgcDwn, TC7kgcFh1bvwPKYW, tcAPa8XG3QY1DpMz, tCRTq1FWGLXnJVma, Tcv1zL8HdDyxFWqf,
TDqycrZkLVK3vXw8, Tf6adXnCFzRmGgAh, tFGQwdAYDWTp68LZ, tGf8H61Wpzwv3jA9, tGg7R29Qmd8YHMqc, TgjQGW4NHzaDFZmb,
thc8yrNbjHD9dJLP, ThHx7jwtbZY2pNK4, THjb3hmF6qKZLpwN, THkMBbWLvrPa9q6h, tjYabThxXgGmVJ8H, tLa8PHcGpWX9qxMV,
Tm6wPkdGKzF8xaqh, tMYCh2nbDJXjAykw, tnf4ZhzKMk3FNyRW, TNPtDdW9XrZjxFaq, TPXWz9HmxZj8wnKq, tpZ1Aj7zh6cDnGBx,
tQ1ymLaFbAT8c6KV, TRBpca3wfFJAVyQh, TrJXW6BRgLQaDjn3, tTZcGgJLv1df9hby, tWvzCryG1XKLMpwc, TWZ9D82QyNqMhgFr,
txRAf4Kjp7NHJWhk, tZwRWx6J2gD1qBNF, v1Ga73m8Fnqkyx2d, v1t3WLM7gzYmfHJT, V276MGyQBN8JmYrP, V36ydB94tQmvxPaM,
v3CytbF9wfBXdQhZ, V3FnJHrq7NWyDfx2, V4dBhLwD3YZpgPJk, V4WTrpqvBwRMNZtL, V7rWM1fCGc9jHQKt, vA8kjaYKXCDTPxdy,
vAkRP7hp3xXH1fWq, vBkH8W6NVg17DnPX, Vcd7F2xqHwnMZhLP, vfAP76JnZwgVLpd1, vfV4T9WyNFB1HwQb, VGqvRAaDPXFkwbzm,
vHP3bF8CdVBfYZwN, VhT4dYJjwm1XHFRg, VHTZCA9z6M4rNfgR, VJZyDdk4LQg3bPKp, vK8kQF4gMAWt6c1T, VLq9A17KpQBnv3Fj,
vm9Vt4wHhBL2D3Cb, VmgqPWGND3RztJBc, VMkc4b1T7DwYjC6t, vmqdPN69LgWZ1yQw, vmRgWLTFK1CxjGM2, vmX8qtd2LFG4cHgW,
VN8TY69DyhmW4pLx, Vp2xH9YWZ3Tb86rv, vQKhT6YyVq7kPNmH, VQM7q9dCzDmhWA3j, VRKz7YTvABqFcWX9, vrqjdpaDx8QLwgcZ,
vRYfZ3h24XJQpyGt, vtA1KJRnNWBgp9Lq, vTBYZ8k1CXgM3VtJ, VtjgHC1n9f3ZmW2F, vVh6Dy9LCbrW3mct, vVj7Q4LkDwNxHXn2,
VwF9LbCxQmMpZaNJ, VwfMGTD1KP7CWQBr, VxmZhtaJFPwQTfRg, VY1qcrJ4HxjCFnfX, vY2k8VxA471rWLjX, VYf8TzJgjxM2Zwqr,
vYFKph7G9L4bWDyZ, vzHdwR2nB4qNjXLg, VZqWMdBmg3pnbtFr, w7H4tRrqjDpg9VvG, W94a1YzLCMXdJ3wZ, W9Rv3VrqAY62K7ga,
WAgc1Ch3jdGt6JbP, wAH74nCtJZFdMNr9, WAHXMYLjdQ4Nv2xf, waT1V3RrycKLP6CY, wBL8JWmnbtr3zyNa, wDTdZRQNKa4X1c3y,
WdxKGFrAmHcLbTBY, wFgnz9tGRTMYK4Pr, wfWDyFRcMdr2jZ7K, WfY689gwPvGyNtHr, WGKcXaN34n1hMPyT, wHcgYtWPzXmNrZTd,
WkQXqbMK7JjV4ABd, wKtCv9d1Lzk2QrVm, wKZgQHdqz8Wp9FMa, WLgVXBRP8KM69Z7G, WLvzD7AYxw9pR6Vr, wM6tJNAgXHK1mZ2r,
wrkKXTMR7pxWzC4G, WTpxnRAydvmMb6DB, WTYPgCvH48XF23fM, wvtyBRzc7mXfbZV6, WX9qwgrB3xGph7mJ, WYrJFb6MZpt72dRC,
wyZgjpLPqcCWHVmG, Wz4YvgcTZt8yjCNV, x4G6DvR9HQhW2nYZ, X4xcankWvgM1GAzK, X4zaQZw1FPDjNHyC, x7dRtMnpGYVDZQHC,
X96kLyACvDbWfJqp, xaJmwfck4bKqpQrG, XAW6m2pbxtGL3QrR, XcTV8fMgm92aKwqt, XDbgChj31NzFTJwR, XDY1cNxLC4vGpftV,
xhBFVY8LZA9DpgHt, xHjzcvR6KVXn3t9d, Xj6hP8qyw4nmCKc7, xj8XdJcQWH7TwDkB, Xjrg4J9MCLPkpBfn, xkYm63jJQhgqyf1p,
XL36yGDtFp4YBRV1, xmYdkaAbr4X1JRQq, xN26JmjYhwz49Ca3, XndKhRQ81aYtBqGW, XNPvcDn98f1wGZJa, xNw6X1RBnr2kVZ47,
xPj3D9Hw2GkQmWLt, xPWjkgD2HYZKCpzN, XQDYTCwN8JkqgVWa, XqTtb8M2gAf7RGdw, xR16gKqWMv4FbAnt, XRYvWL9fC3qTnpKz,
XRzCJ1KMaZxjtpB3, XvJVwyMxprtjzPLB, XvPLakqVDhdt4F7M, XyAJzNWLYK6vZcgG, XYNpk9wZQTb3BfJF, XYpdqWNbcZ7aHhVg,
xYvZt3LdKCwz8H7T, Xyz6phDgHdfc8KCt, xznpgQ7JbtAGaHm6, y2fb4Y6ghqmXKxcz, Y4dPFkq3xjQwmL8R, y62Q7NJjgZHLpxcW,
y8wCFmfk3BvLZjqR, YAbdXFc2TQ7jkrDg, yAgGcH2tF4XfNvhw, YaW7d3tnvFPyLbmD, YD9Gh6VKA1WgtNMx, yF2wVqRMbd7gjBDY,
YFkDQLjn13b8vyfr, YfW8dGc74x63Mrjv, yfxNhYX2pDJMdBTP, YgAGf9NZxmQ3MdWr, ygMx8vwVLzj4rRNp, yhpYZxwTJfFAgC8P,
yJGtAfPRqWLDdvna, yjJAP3hBWcKg8aNQ, YJk2gqQRyHtmCG67, yjQ4JrR9bXZ1aWPk, yK8MgAbJphD3z9Zk, yKFR1zWm8LHv3Tgt,
YmGZw9yJkbBxXcKq, YMprktJnGA1RCNW2, YNbjCvB14zAWymtT, YNnaVyMCJXRFHQpT, ynvk3mNGg9pqtjKz, YpVFKRBXZ8vndDct,
yq82bthCPpmTfLcA, yQZW3YLGMmhkX7NH, YTfZ8ygqFncjWtPJ, YtjTJFCAbKyv2d7n, YVdTCW4Z3GA9t6La, yW4DYmfQzHwXtRV1,
Yw4fn7CPrtgcBQ9h, ywbmc8BFrWtxCgqD, YwcQahFjZqmA7y3d, yWVHtaqpD2rLjxTG, YZ1wNWbFA9H68Xrp, yZWrfAav7TD8Lwx2,
YZxmRPDtBkNw7b94, Z1AWhFKDjPGmNnYM, Z1bGFxm7Pnq2Mdh3, Z37dqJGBnwQF1t9y, Z64krt8GfAJDhdYm, z9nW86RpNLYZH2PC,
zb4Bm2r9cGLDPjgM, ZcBjLGJwQrNxMgt8, ZfQ2BP7xMvw346DV, ZHdpTjJ8B6N1x3Yk, zHPkAQRn1Mh3Z7j4, zJgM3rTtmLkKxyd4,
zKH31dGVpQ9gYZrm, zKTvB4djaJLt7MDm, ZMgK1d7ky8vfJTP4, ZMtvFrkjgb1acdf6, ZmVhnP6jxtCz7Qq8, zp62Nc3GRYfVPtJA,
ZQWcD47Bz1nFtrvm, ZR7TAdcnfkgDz3b6, Zr8AN2fKMWdFCg3R, ZrYG8vXWTC6F4yQh, Zt4Rqa6zLWXbFB2m, ZT9CQVvwqmR1AFfL,
ztGLgnRx3MwrdPDX, zvamNJhAKbWxjqyr, zy3r8qhGAH2BRp41, zyF7WfbwGVCg68cH, zZ3nJWaCgydYb21N, ZzaRQvxNjYWHdG4w.

## Count of the 2026-11-14 to 2026-12-02 reports

- Sources: public reports on forever.warcraftlogs.com, zone 3000: the druid, paladin, rogue, shaman and warrior melee
  streams of 13,359 reports starting from 2026-11-14 00:03 to 2026-12-02 10:30 UTC; the report codes are too many to
  list here
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC in the US, 71037 from
  2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US, 71139 from 2026-11-25 19:14 UTC); 7,950 reports
  start before 2026-11-25 19:14 UTC and 5,409 from it. The hotfix each player ran is not recorded.
- Date: 2026-11-14 to 2026-12-02
- Pull request: #1383

A parent is one of the player's own events:

- A landed main-hand white swing of a player whose gear shows no off-hand weapon.
- The landed hit of a melee ability that deals damage.
- The cast of a melee ability that deals none.

Count a cast as landed when its target logs no miss, dodge, parry, immune or resist of it. Look within 60 ms of the
cast. Split these casts by whether a debuff event on that target logs within 150 ms after the cast. The event is an
apply, a new stack or a refresh of the same spell. No counted cast of these abilities logged damage of its own within 60
ms.

A parent stands alone when none of these falls near it:

- another cast or non-periodic hit of the player from 150 ms before it to 110 ms after it
- a Windfury Totem hit in the 110 ms before it

In the first item, do not count Windfury Totem hits and the parent's own events.

Count a parent as under the totem when the player logs another Windfury Totem hit (8516, 10608, 10610 or 27621). That
hit must log within 10 s of the parent. Take the other hit from outside the 110 ms after the parent. A parent procs when
a Windfury Totem hit of the player logs up to 110 ms after the parent.

Count a player once in each report for the players columns. Count a run logged in two reports in both.

These rates sit below those of §Count of the 2026-11-25 to 2026-11-27 reports, the rogues' most. Leave out a parent with
a poison, seal or weapon imbue hit in the 110 ms after it. That includes the one its Windfury Totem hit sets off. So set
each row against its own class's reference from this count: the white swing for warriors, Sinister Strike for rogues.

| Parent                                   | Before 71139 (2026-11-25 19:14 UTC) | Players | From 71139                | Players |
| ---------------------------------------- | ----------------------------------- | ------: | ------------------------- | ------: |
| Warrior, white swing, no off-hand weapon | 58,221 of 346,376 (16.8%)           |   1,497 | 33,931 of 202,815 (16.7%) |     864 |
| Warrior, Sunder Armor, debuff logged     | 14,377 of 87,109 (16.5%)            |   1,683 | 7,471 of 43,690 (17.1%)   |     879 |
| Warrior, Sunder Armor, no debuff logged  | 345 of 1,938 (17.8%)                |     339 | 182 of 1,090 (16.7%)      |     171 |
| Warrior, Disarm, debuff logged           | 162 of 986 (16.4%)                  |     363 | 99 of 506 (19.6%)         |     195 |
| Warrior, Rend, debuff logged             | 3,895 of 25,110 (15.5%)             |   1,326 | 2,244 of 13,339 (16.8%)   |     693 |
| Warrior, Shield Slam                     |                                     |         | 4 of 51,896 (0.0%)        |     665 |
| Rogue, Sinister Strike                   | 29,551 of 205,283 (14.4%)           |   1,589 | 19,475 of 135,913 (14.3%) |   1,076 |
| Rogue, Kidney Shot, debuff logged        | 513 of 3,630 (14.1%)                |     960 | 338 of 2,381 (14.2%)      |     694 |
| Rogue, Expose Armor, debuff logged       | 103 of 620 (16.6%)                  |     162 | 73 of 523 (14.0%)         |     145 |
| Rogue, Rupture, debuff logged            | 638 of 4,620 (13.8%)                |     519 | 405 of 3,106 (13.0%)      |     361 |
| Rogue, Garrote, debuff logged            | 211 of 1,628 (13.0%)                |     163 | 144 of 1,080 (13.3%)      |     108 |
| Rogue, Garrote, no debuff logged         | 124 of 1,122 (11.1%)                |     414 | 98 of 897 (10.9%)         |     336 |
| Rogue, Cheap Shot, no debuff logged      | 213 of 1,898 (11.2%)                |     568 | 181 of 1,411 (12.8%)      |     425 |

Shield Slam never rolls the totem. Its 4 of 51,896 is how often a Windfury Totem hit that another hit set off lands in a
lone parent's 110 ms. Take it in the table from 71139 on.

Garrote and Cheap Shot, the openers, read below Sinister Strike. An opener counts as under the totem by a Windfury Totem
hit up to 10 s after it. So one cast before the totem reached the player counts too.

Casts with no debuff logged and no avoided hit bring none:

- Rend: 0 of 32.
- Kidney Shot: 0 of 6.
- Rupture: 0 of 2.
- Disarm: 0 of 1.

A Cheap Shot with its debuff logged brings none of 3.

Sunder Armor landings roll none of Bolt's Charged Eyeball and Cursed Murloc Eye. Their masks pair spell and melee bits,
and the two need damage (EV-0226). Windfury Totem's trigger needs none.

## Count of the 2026-12-01 to 2026-12-20 reports

- Sources: public reports on forever.warcraftlogs.com, zones 3000 to 3006: the warrior streams of 3,909 reports starting
  from 2026-12-01 00:00 to 2026-12-20 03:58 UTC; the report codes are too many to list here
- Game build: not recorded
- Date: 2026-12-01 to 2026-12-20
- Pull request: #1741

Run the method of §Count of the 2026-11-14 to 2026-12-02 reports, with these changes:

- A parent is the landed hit of one of the warrior's main-hand specials below.
- A parent stands alone when no other cast or non-periodic hit of the player logs from 150 ms before it to 110 ms after
  it. Leave out Windfury Totem hits and the parent's own ability. A weapon proc hit in that window leaves the parent out
  too.

| Parent                 | Procs                     | Players |
| ---------------------- | ------------------------- | ------: |
| Warrior, Hamstring     | 2,885 of 17,275 (16.7%)   |     926 |
| Warrior, Mortal Strike | 3,285 of 19,664 (16.7%)   |     246 |
| Warrior, Bloodthirst   | 19,993 of 115,974 (17.2%) |   1,402 |
| Warrior, Overpower     | 3,222 of 18,701 (17.2%)   |     972 |
| Warrior, Slam          | 46 of 268 (17.2%)         |      76 |
| Warrior, Heroic Strike | 54,970 of 302,970 (18.1%) |   3,065 |

- Hamstring: 16.7% [16.2, 17.3], the same as Mortal Strike's 16.7% [16.2, 17.2] and within a point of Bloodthirst and
  Overpower. It is no exception like Shield Slam.
