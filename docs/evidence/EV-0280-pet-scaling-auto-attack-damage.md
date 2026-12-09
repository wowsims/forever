# EV-0280: Pet Scaling's auto attack damage

- Claim: A hunter pet's swing and a demon's swing take the `A_MOD_AUTOATTACK_DAMAGE` of Hunter Pet Scaling (415429)
  and Warlock Pet Scaling (416189), -17% since push 114916.
- Sources: Warcraft Logs, §Count of the hunter pets and §Count of the demons
- Game build: 1.60.1.71309 and 1.60.1.71346, after the 2026-12-08 hotfix (push 114836)
- Date: 2026-12-02 to 2026-12-09
- Pull request: #1477, #1497

Both counts ran while the two spells stated -20%. No swing has been counted at -17%.

## Count of the hunter pets

- Sources: Warcraft Logs; for each hunter, the latest report before the 2026-12-08 hotfix and one started after
  18:45 UTC on 2026-12-08 (all fights)
- Game build: 1.60.1.71309 for the reports after the hotfix; whether the players relogged is not recorded
- Date: 2026-12-02 to 2026-12-08, about 20:00 UTC
- Pull request: #1477

Take the mean normal hit before armor of the pet's melee swing, before and after the hotfix, for the same hunter and
the same pet. Leave out a hunter whose pet is not the same. Compare the gear and swing speed of each pair, and note
each pair where either changed. Read the same hunters' hawks the same way as a control. A hawk's own scaling spell
(1293586) states no auto attack damage.

## Count of the demons

- Sources: Warcraft Logs; every report with a warlock's demon that started between 20:00 UTC on 2026-12-08 and
  00:42 UTC on 2026-12-09, level 60 owners only, against 11 owners in reports of 2026-12-07 and each owner's own
  earlier report from 2026-12-02 to 2026-12-08
- Game build: 1.60.1.71309 or 1.60.1.71346, not recorded for each report; whether the players relogged is not recorded
- Date: 2026-12-02 to 2026-12-09
- Pull request: #1497

Take the mean normal hit before armor of the Sayaad's melee swing in each owner's report. Leave out a report with
fewer than 20 such hits. For each hour a report started in, take the median of these means. Divide it by the same
median on 2026-12-07. Leave out the hour from 00:00 on 2026-12-09, which has two owners.

| Report start on 2026-12-08 (UTC) | Reports | Over 2026-12-07 |
| -------------------------------- | ------- | --------------- |
| 20:00 to 20:59                   | 22      | 0.801           |
| 21:00 to 21:59                   | 19      | 0.799           |
| 22:00 to 22:59                   | 18      | 0.791           |
| 23:00 to 23:59                   | 14      | 0.798           |

- Sayaad, same owner: seven owners have an earlier report from 2026-12-02 to 2026-12-08. Their Sayaad's mean reads
  0.758 to 0.824 of the earlier one, median 0.793.
- Felhunter: two owners an hour, and one owner on 2026-12-07, too few for a ratio.
- Voidwalker: one to three owners an hour, and none on 2026-12-07.
