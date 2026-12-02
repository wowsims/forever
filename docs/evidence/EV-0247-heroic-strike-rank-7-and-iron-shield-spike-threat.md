# EV-0247: Heroic Strike Rank 7's flat threat and Iron Shield Spike's threat

- Claim: Heroic Strike Rank 7 (11566) adds 120 threat over its damage, 2.5 a spell level at spell level 48, times the
  stance, and an Iron Shield Spike hit (9784) makes its damage as threat, times the stance and Defiance.
- Sources: 20 combat logs, WoWCombatLog-112126_131011 to WoWCombatLog-120226_112814, with the ThreatLog
  (ThreatLog_20261121-131253_20261202-122144) and StatLedger of one protection warrior at levels 47 to 54, alone and in
  groups, Defiance 3 and Bastion 5 throughout
- Game build: 1.60.1.71037 on 2026-11-21 and 2026-11-22, 1.60.1.71139 from the 2026-11-25 20:23 login; each session on
  the newest hotfix of its day, relogged at least daily (pushes 114309 to 114405 in that window); no reading moves at a
  build or hotfix change
- Date: 2026-11-21 to 2026-12-02
- Pull request: not recorded

The method is EV-0043's, run per log as EV-0174 describes: each ThreatLog change on the target is paired with the
player's own combat log events since the previous one, each event times the stance at that moment, in Defensive Stance
with Defiance 3 (2.16). Clean windows hold one kind of action besides white swings and known rules, on one mob. Each
log's clock offset against the ThreatLog is fitted from windows of rules already measured (white swings, Rend, Thunder
Clap, Revenge, item Shadow Bolt, damage shields), which hold none of the readings below. The solo fit takes 393 fights
and 4,607 windows, the party fit 974 fights and 9,774. The fit's clean windows hold no rage, and an Iron Shield Spike
hit always comes with Shield Specialization's rage on the same block, so the spike is read from its own windows: one
mob, no event near an edge, and every other term a measured rule or rage.

| Reading                                            | Measured                                                                                                                                                                                                                                                                                                                        |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Heroic Strike Rank 7 (11566), threat over damage   | clean one mob +119.997 [119.92, 120.08] (n 19), 2+ mobs +119.99 (n 3); every window by log +119.82 to +120.07 (n 75), party +119.35 to +120.26 (n 124); +120.07 on the last 1.60.1.71037 log, +119.93 on the first 71139 log; +119.84 inside the split stretches of EV-0174 and +119.93 outside them, party +119.69 and +119.93 |
| Iron Shield Spike (9784), threat a point of damage | 47 of 57 windows within 1 of 2.16 x damage (median 2.133), 1 at 0 x, none at 1 x or 1.8 x; party 85 of 103 (median 2.167), 2 at 1 x, none at 0 x or 1.8 x; threat before the stance less the damage, by level and log, -0.24 to +0.19 (n 63), party -0.51 to +0.41 (n 112)                                                      |

Heroic Strike Rank 7 was cast from level 48 on; 2.5 x 48 is 120. Iron Shield Spike hits from 2026-11-28 on (2,726).
