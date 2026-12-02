# EV-0204: Revenge Rank 5 makes 2.25 times its damage as threat, and Piercing Howl makes none

- Claim: Revenge's threat on Rank 5 is 2.25 times its damage, as on Ranks 3 and 4 (EV-0048), and a Piercing Howl makes no
  threat.
- Sources: the addon's threat log and combat logs of a Protection warrior at levels 45 to 59 (6,110 clean windows of the
  20,528 label-matched, over 1,561 fights); report codes not recorded
- Game build: 1.60.1.70862 to 1.60.1.70938 (70888 from 2026-11-10 12:44 and 70938 from 2026-11-13 17:09 in the log's
  own clock); the hotfix the player ran is not recorded
- Date: 2026-11-09 to 2026-11-13
- Pull request: #1232
- Later count: Revenge Rank 5, §Count of the 2026-11-21 to 2026-12-02 logs

A window is the threat the addon logged around one ability, matched to the combat log's damage; the counts are clean
windows, and the stance's 2.16 in Defensive Stance is divided out of the threat.

| Reading               | Measured                                       |
| --------------------- | ---------------------------------------------- |
| Piercing Howl, threat | 0.00 over 4 windows (learned 2026-11-11 08:10) |

Revenge Rank 6 (25288) is not measured.

## Count of the 2026-11-21 to 2026-12-02 logs

- Sources: combat logs, ThreatLog and StatLedger of one protection warrior at levels 47 to 54, alone and in groups,
  Defiance 3 and Bastion 5; EV-0247 lists the logs
- Game build: 1.60.1.71037 on 2026-11-21 and 2026-11-22, 1.60.1.71139 from the 2026-11-25 20:23 login; each session on
  the newest hotfix of its day, relogged at least daily (pushes 114309 to 114405 in that window); no reading moves at a
  build or hotfix change
- Date: 2026-11-21 to 2026-12-02
- Pull request: not recorded

The method is EV-0247's. Revenge Rank 5 was cast from level 54 on, in groups only.

| Reading                            | Measured                                                                                                                     |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Revenge Rank 5, threat over damage | party one mob 2.250 [2.250, 2.250] (n 4), 2+ mobs 2.249 (n 1); 2.250 on each of the three logs that cast it; none cast alone |
