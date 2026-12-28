# EV-0040: Lacerate's hits grow with the stacks after the cast and its bleed takes no attack power

- Claim: a Rank 5 Lacerate's hit deals 20% of the weapon damage for each stack after the cast, so a first Lacerate
  hits for 20%, and its bleed ticks for 15 a stack with no attack power. The hit deals the cast rank's $s2 percent,
  not the weapon percent the hit spell 414647 states.
- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: #1426

The method is EV-0268 §Method.

| Reading                                        | Model                                                           | Fit                                                                                                                                                   |
| ---------------------------------------------- | --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Lacerate's hit 414647                          | 0.20 × (paw + 2.5 × AP / 14) × stacks after the cast × NAT × RT | 70 of 71; the free share fits [0.199, 0.200]; 0.10 fits none; the stacks before the cast fit 3 of 71                                                  |
| Lacerate's hit cast with 5 stacks up           | 0.20 × (paw + 2.5 × AP / 14) × 5 × NAT × RT                     | 1 of the 71; it fits 5 stacks and not 6                                                                                                               |
| Lacerate Rank 5 (1235827) ticks, 1 to 5 stacks | 15 × stacks × NAT × RT × G                                      | 126 of 126; 12 a stack fits none; any attack power share within [−0.00006, 0.00010) a stack fits; no armor: every non-crit tick logs its whole amount |

## Rank 1 at level 27: the rank's percent lands, not the hit's

- Sources: an in-game test of a druid in Bear Form, Lacerate Rank 1, against a level 27 target, in two runs at log
  attack power 439 and 482; 21 casts, 15 landed
- Game build: not recorded
- Date: not recorded
- Pull request: #885

Rank 1's effect 2 ($s2) stated 10 in the game files of the time, and the hit spell 414647 stated 20% weapon damage.
Over each run, the hits' total before armor divided by the total stacks after the cast is 7.80 and 8.57 a stack. Ten
percent of the bear's weapon damage at the log's attack power (attack power / 14 × 2.5 × 0.1) predicts 7.84 and 8.61.
Twenty percent predicts twice that. Single hits fall at 0.87 to 1.07 of the 10% prediction, inside the paw's 20% roll.
