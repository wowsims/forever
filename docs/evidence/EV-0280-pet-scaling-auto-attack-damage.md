# EV-0280: Pet Scaling's auto attack damage

- Claim: A hunter pet's swing takes the `A_MOD_AUTOATTACK_DAMAGE` of Hunter Pet Scaling (415429, effect 19). A demon's
  swing takes that of Warlock Pet Scaling (416189, effect 20). Both rows state -17% since push 114916. The demons'
  count ran while the rows stated -20%. No swing has been counted at -17%.
- Sources: Warcraft Logs, §Count of the hunter pets and §Count of the demons
- Game build: 1.60.1.71309 and 1.60.1.71346, after the 2026-12-08 hotfix (push 114836)
- Date: 2026-12-02 to 2026-12-09
- Pull request: #1477, #1497

## Count of the hunter pets

- Sources: Warcraft Logs; for each hunter, the latest report before the 2026-12-08 hotfix and one started after
  18:45 UTC on 2026-12-08 (all fights)
- Game build: 1.60.1.71309 for the reports after the hotfix; whether the players relogged is not recorded
- Date: 2026-12-02 to 2026-12-08, about 20:00 UTC

Take the mean normal hit of the pet's melee swing, before and after the hotfix, for the same hunter and the same pet.
Keep only the pairs whose gear and swing speed stay the same. A hawk is not a pet and does not take the modifier, so
the same hunter's hawk shows whether the gear changed.

## Count of the demons

- Sources: Warcraft Logs; every report with a warlock's demon that started between 20:00 UTC on 2026-12-08 and
  00:42 UTC on 2026-12-09, level 60 owners only, against the reports of 2026-12-07
- Game build: 1.60.1.71309 or 1.60.1.71346, not recorded for each report; whether the players relogged is not recorded
- Date: 2026-12-09

Take the mean normal hit of the Sayaad's melee swing for each owner. For each hour a report started in, take the
median of the owners' means and divide it by the same median on 2026-12-07.

| Report start on 2026-12-08 (UTC) | Owners | Over 2026-12-07 |
| -------------------------------- | ------ | --------------- |
| 20:00 to 20:59                   | 22     | 0.801           |
| 21:00 to 21:59                   | 19     | 0.799           |
| 22:00 to 22:59                   | 18     | 0.791           |
| 23:00 to 23:59                   | 14     | 0.798           |

Seven owners also have a report of their own from 2026-12-02 to 2026-12-08. Their Sayaad reads 0.758 to 0.824 of it,
with a median of 0.793. The Felhunter has two owners an hour and no usable reading on 2026-12-07. No level 60
Voidwalker was found.
