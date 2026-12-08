# EV-0280: A demon's swing does not take Warlock Pet Scaling's -20% auto attack damage

- Claim: The -20% `A_MOD_AUTOATTACK_DAMAGE` on Warlock Pet Scaling (416189, effect 20) does not reach a demon's
  swing. A Sayaad swings for 0.698 of 2 s of the level 60 creature auto attack dps (72.54) plus its attack power,
  as before the hotfix.
- Sources: in-game character sheet and combat log of one level 60 warlock (14/1/36, Unholy Power 1/5) with the same
  Sayaad before and after the hotfix, in the Stockade; a second warlock's combat log (Unholy Power 5/5).
- Game build: 1.60.1.71309, after the 2026-12-08 hotfix (push 114836); the demon was summoned again after the hotfix.
- Date: 2026-12-02 and 2026-12-08
- Pull request: #1477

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
