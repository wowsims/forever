# EV-0280: Pet Scaling's auto attack damage

- Claim: A hunter pet's swing and a demon's swing take the `A_MOD_AUTOATTACK_DAMAGE` of Hunter Pet Scaling (415429)
  and Warlock Pet Scaling (416189), -17% since push 114916.
- Sources: Warcraft Logs, §Count of the hunter pets and §Count of the demons
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date; each count states its own
- Date: 2026-12-01 to 2026-12-09
- Pull request: #1477, #1497

Both counts read the -20% the two spells stated before push 114916. No swing has been counted at -17%.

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

- Sources: Warcraft Logs; for each level 60 warlock and period, the reports fetched for them: the longest (up to 4 h)
  that shows max rank Firebolt or Lash of Pain, for at most 535 warlocks a period picked at random, and the reports
  of earlier counts. The earlier period is the reports that ran between 21:45 UTC on 2026-12-01 and 18:30 UTC on
  2026-12-08. The later period is the reports started from 20:00 UTC on 2026-12-08 to 15:47 UTC on 2026-12-09
- Game build: 1.60.1.71139, 1.60.1.71309 from 2026-12-05 00:57 UTC, and 1.60.1.71346, not recorded for each report;
  whether the players relogged is not recorded
- Date: 2026-12-01 to 2026-12-09
- Pull request: #1497

For each owner and period, keep the report with the most Sayaad melee hits, and for Lash of Pain the one with the
most Lash of Pain hits. Take the mean normal hit before armor in that report. Leave out a report with fewer than 20
such hits. Take the median of the owners' means in each period.

| Reports                              | Owners | Hits   | Median of the owners' means |
| ------------------------------------ | ------ | ------ | --------------------------- |
| 2026-12-01 21:45 to 2026-12-08 18:30 | 212    | 89,454 | 173.1                       |
| From 2026-12-08 20:00                | 204    | 73,445 | 137.85                      |

- Sayaad: the later median is 0.796 of the earlier one.
- Sayaad, same owner: 17 owners have a report in both periods. Their later mean reads 0.726 to 0.888 of the earlier
  one, median 0.795.
- Lash of Pain, the control: its median reads 131.85 in the earlier period (174 owners) and 131.0 in the later one
  (159 owners).
