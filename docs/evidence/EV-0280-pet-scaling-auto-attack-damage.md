# EV-0280: Pet Scaling's -20% auto attack damage after the 2026-12-08 hotfix

- Claim: A hunter pet's swing takes the -20% `A_MOD_AUTOATTACK_DAMAGE` of Hunter Pet Scaling (415429, effect 19). A
  demon's swing does not yet take the same -20% of Warlock Pet Scaling (416189, effect 20). The owner ruled that
  every pet takes it, as the demons' miss is a bug that is being fixed. A Sayaad swings for 0.698 of 2 s of the level
  60 creature auto attack dps (72.54) plus its attack power, as before the hotfix.
- Sources: in-game character sheet and combat log of one level 60 warlock (14/1/36, Unholy Power 1/5) with the same
  Sayaad before and after the hotfix, in the Stockade; a second warlock's combat log (Unholy Power 5/5); Warcraft Logs,
  §Count of the hunter pets
- Game build: 1.60.1.71309, after the 2026-12-08 hotfix (push 114836); the demon was summoned again after the hotfix.
- Date: 2026-12-02 and 2026-12-08
- Pull request: #1477

## The Sayaad

Read the Sayaad's damage range off the pet sheet, and take the mean of its normal swings (no crits, no glancing
blows) from the combat log. Keep the warlock's attack power and spell damage the same in both readings.

| Reading                 | 2026-12-02 (before the hotfix) | 2026-12-08 (after the hotfix) |
| ----------------------- | -----------------------------: | ----------------------------: |
| Sheet damage range      |                     130 to 171 |                    133 to 174 |
| Mean normal swing (log) |                          149.2 |               154.3 (40 hits) |
| Sayaad attack power     |                            341 |                           341 |

- Sayaad: 0.698 × 72.54 × 2 + 341 / 14 × 2, times Unholy Power's 1.02, gives 153.0, against 154.3 in the log. With
  the -20% applied the same model gives 122.4.
- Lash of Pain: 65, 50 plus 0.429 of the warlock's 34 spell damage, the same after the hotfix.
- Second warlock: their demon's swings also fit the creature values as they stood before the hotfix.

## Count of the hunter pets

- Sources: Warcraft Logs; for each hunter, the latest report before the hotfix and one started after 18:45 UTC on
  2026-12-08 (all fights)
- Game build: 1.60.1.71309 for the reports after the hotfix; whether the players relogged is not recorded
- Date: 2026-12-02 to 2026-12-08, about 20:00 UTC

Take the mean normal hit of the pet's melee swing, before and after the hotfix, for the same hunter and the same pet.

| Before           | After            | Level | Hits after | Mean before | Mean after | After over before |
| ---------------- | ---------------- | ----- | ---------- | ----------- | ---------- | ----------------- |
| fpxBZ4AWJgN9cHDM | gy7BXKWp4CNfzMtG | <60   | 189        | 311.5       | 240.3      | 0.771             |
| z3ykDabrqtWKPxLF | bjGxMA6T3tKC7WJF | 60    | 20         | 235.4       | 188.6      | 0.801             |
| aYLdZyPKXfkNWqc1 | ZkYhJ9vp3yr8FHGx | 60    | 990        | 137.7       | 92.5       | 0.672             |

The first two keep their gear and swing speed. The third changed two items and its swing speed. A fourth hunter
(P9bZ8rW76D1YBxyH, a3nhky79LGdgz8m2) reads 1.431 and is left out, as it is not the same pet. Over all level 60 hunter
pets, the median of the owners' means is 120.8 after the hotfix (13 owners) and 139.2 on 2026-12-07 (80 owners),
0.868 of it. The hawks of the same hunters read 0.94 to 1.02, and a Sayaad in the same reports 1.002.
