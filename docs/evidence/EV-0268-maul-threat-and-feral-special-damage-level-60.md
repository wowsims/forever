# EV-0268: Maul's threat and the Claw, Maul, Primal Bite, Shred and Ravage damage, druid level 60

- Claim: Maul Rank 7 threatens for about 1.2 times its damage with no flat part beyond 4, on top of the form's
  multiplier; Claw, Maul, Primal Bite Rank 3, Shred and Ravage deal the weapon damage, flat bonus and multipliers
  below, and of these five, Claw, Maul and Shred take Savage Fury.
- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: #1426

## Method

EV-0002, EV-0034, EV-0036 and EV-0038 in their §Count of the 2026-12-05 logs, and EV-0040 and EV-0210, read the same
log with this method.

Threat comes from ThreatLog windows aligned to the combat log, the addon's time less 0.25 s. A window holds one
ability's hits or ticks, or white swings alone, and fits when the threat it adds is within 1 of the model. A threat
multiplier is on the damage, on top of the form's. The druid wears no other threat aura, and only spell 21178
carries a threat modifier. The windows were checked against threat the sim already models:

| Control                                         | Multiplier          | Windows | Fit |
| ----------------------------------------------- | ------------------- | ------: | --: |
| Swipe Rank 5 (9908)                             | 1.7510              |      15 |   9 |
| Cat Form, white swings only                     | 0.7105              |     142 | 124 |
| Dire Bear Form, white swings only               | 2.151               |       9 |   7 |
| Dire Bear Form, white swings, Thorns and others | 2.151               |      48 |  37 |
| Faerie Fire 9907 in Dire Bear Form              | 258 = 2 × 60 × 2.15 |      14 |   4 |

Damage is fitted with the attack power from the log less the form's offset, plus Seal of the Dawn's 78 against undead.
The multipliers are Naturalist 1.10 (NAT), Savage Fury 1.10 (SF), Rend and Tear 1.15 (RT) and Genesis 1.10 (G).
A special crits for 2.2 times a hit, a white swing and a Windfury Totem hit for 2.0. Targets are level 60 or below.
The log floors each damage while threat follows the whole amount, so a reading sits a little above its multiplier, and
each damage model is floored to the logged base.

## Maul's threat

| Reading                    | Measured                                                                                              |
| -------------------------- | ----------------------------------------------------------------------------------------------------- |
| Maul Rank 7 (9881), threat | 1.2011 [1.2004, 1.2023] over 36 windows; 15 fit, 27 allowing the log's floored damage; 1.75 fits none |
| Maul's flat threat         | none found: the best flat part on a grid is 0 to +4, within the log's floored damage                  |

## Damage

Paw is the form's weapon damage and AP the attack power as above. Shred and Ravage have few hits.

| Spell                        | Model                                        | Fit                                                          |
| ---------------------------- | -------------------------------------------- | ------------------------------------------------------------ |
| Claw 9850                    | 1.40 × (paw + AP / 14 + 115) × NAT × SF × RT | 218 of 218; flat bonus [114.90, 115.47)                      |
| Maul 9881                    | (paw + 2.5 × AP / 14 + 128) × NAT × SF × RT  | 159 of 160; flat bonus [127.5, 128.75]; without SF 52 of 160 |
| Primal Bite Rank 3 (1238070) | (paw + 2.5 × AP / 14 + 77) × NAT × RT        | 85 of 85; with SF 32 of 85                                   |
| Shred 9830                   | 2.0 × (paw + AP / 14 + 80) × NAT × SF × RT   | 8 of 8                                                       |
| Ravage 9867                  | 4.35 × (paw + AP / 14 + 98) × NAT × RT       | 5 of 5; with SF 0 of 5                                       |

## Open

Some Dire Bear Form windows read about 11 above the model and rarely below, mostly windows with a special between 20:40
and 20:50. The cause is not found, and the excess does not let Maul at 1.75, Lacerate at 10/3 or Primal Bite at 3
fit.

Against the level 61 Stratholme mobs every hit reads its base 2 lower; Baron Rivendare at level 62 reads normal.
