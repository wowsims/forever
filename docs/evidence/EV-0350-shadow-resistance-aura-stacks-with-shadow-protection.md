# EV-0350: Shadow Resistance Aura adds to Shadow Protection and Mark of the Wild

- Claim: the resistance of Shadow Resistance Aura (19896) adds to that of Shadow Protection (10958), Prayer of Shadow
  Protection (27683), Mark of the Wild (9885) and Gift of the Wild (21850), while Mark of the Wild adds nothing beside
  Shadow Protection.
- Sources: 152 Warcraft Logs raid reports of Forever, among them 9hwLJvC6XMNrpb8t, Vgm6qtJf2PCrAFBK, Bx8wfpm4dTa92Aky,
  GrHPq6aTwNDJm7Av, pAnR943TWhmXP8Hk, kCrTDX3cwVR9dzPB, X2Fb7TAR8nCHpctz and VqpCYmKy7nPGA9Qz
- Game build: 1.60.1.71542 (62 reports) and 1.60.1.71619 (90 reports), dated by each report's start and region. The hotfix
  each player ran is not recorded.
- Date: 2026-12-18 to 2026-12-30
- Pull request: #1865

Count the share of damage a player resists on partly resistible Shadow spells of raid enemies, and average it over the
hits. Count hits and ticks of 100 or more before the resist from these spells:

- Shadow Sphere (1292604)
- Haunt (1269554)
- Passion Nova (1293180)
- Singularity (1293991)
- Malady (1270427)
- Mistrot (1293928)
- Wicked Discharge (1292412)
- Rotting Spit (1263738)
- Umbral Venting (1271047)
- Tortured Mind (1289435)

Read a player's buffs off the aura list of the latest gear snapshot and the buff events after it. Leave out:

- mages, warlocks and priests
- players with Shadow resistance on an item, enchant or suffix
- players with any other Shadow resistance buff
- hits within 500 ms of a change of these buffs
- a fight another report also holds
- for the rows without Shadow Resistance Aura, reports that list any rank of it, since an aura already up when the log
  starts can be missing from it

The intervals are 95% from a bootstrap over the reports. Mark stands for Mark of the Wild or Gift of the Wild, and
Shadow Protection for the single buff or the prayer.

| Shadow resistance buffs up                      | Hits | Reports | Average resist (95% interval) |
| ----------------------------------------------- | ---- | ------- | ----------------------------- |
| none                                            | 256  | 18      | 4.9% [2.0, 6.9]               |
| Mark                                            | 1074 | 16      | 8.7% [7.9, 9.8]               |
| Shadow Protection                               | 325  | 9       | 13.5% [12.0, 14.9]            |
| Shadow Protection, Mark                         | 3289 | 27      | 14.7% [14.2, 15.3]            |
| Shadow Resistance Aura                          | 345  | 40      | 18.5% [15.7, 21.4]            |
| Shadow Resistance Aura, Mark                    | 2547 | 39      | 23.1% [21.9, 24.2]            |
| Shadow Resistance Aura, Shadow Protection       | 641  | 22      | 27.8% [26.6, 28.9]            |
| Shadow Resistance Aura, Shadow Protection, Mark | 6071 | 93      | 29.2% [28.5, 29.8]            |

- Shadow Resistance Aura and Shadow Protection: each gives 60, and together they resist about twice what Shadow Protection
  does alone.
- Shadow Resistance Aura and Mark of the Wild: together they resist more than either alone.
- Shadow Protection and Mark of the Wild: together they resist about what Shadow Protection does alone, with the aura or
  without it.
- One buff or none: a player with none of these buffs in the log still resists 4.9%, and Shadow Resistance Aura alone reads
  above Shadow Protection alone, though both give 60. Take these rows as rough, since a buff missing from the log raises
  them.
