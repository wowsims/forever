# EV-0040: Lacerate's hits grow with the stacks after the cast and its bleed takes no attack power

- Claim: a Rank 5 Lacerate's hit deals 20% of the weapon damage for each stack after the cast, so a first Lacerate
  hits for 20%, and its bleed ticks for 15 a stack with no attack power.
- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: not recorded

The method is EV-0268 §Method.

| Reading                                        | Model                                            | Fit                                                                                              |
| ---------------------------------------------- | ------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| Lacerate's hit 414647                          | 0.20 × weapon × stacks after the cast × NAT × RT | 70 of 71; the free share fits [0.199, 0.200]; 0.10 fits none; the stacks before the cast fit 3   |
| Lacerate Rank 5 (1235827) ticks, 1 to 5 stacks | 15 × stacks × NAT × RT × G                       | 126 of 126; 12 a stack fits none; any attack power share within [−0.00006, 0.00010) a stack fits |
