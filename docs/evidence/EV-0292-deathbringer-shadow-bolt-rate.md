# EV-0292: Deathbringer's Shadow Bolt rate with a 2.90-second main hand

- Claim: Deathbringer (17068) produced 480 Shadow Bolt outcomes per 4,974 candidate main-hand hits that left the target alive, equivalent to 1.99659 base PPM.
- Sources: Two local advanced combat logs from one level 60 dual-wield Fury warrior on the China PvP realms.
- Game build: 1.60.1.71346, confirmed by local launcher records. Both runs took place after the 2026-12-09 22:26 UTC
  hotfix push 114916. The exact server push and whether the player relogged after it were not recorded.
- Date: 2026-12-10 and 2026-12-11, UTC+8.
- Pull request: #1531.

## Count

| Sample                       | Shadow Bolt hits | Shadow Bolt misses | All candidate hits | Direct killing blows | Candidate hits leaving the target alive | Outcomes per surviving hit | Base PPM |
| ---------------------------- | ---------------: | -----------------: | -----------------: | -------------------: | --------------------------------------: | -------------------------: | -------: |
| Barrow Deeps, December 11    |              287 |                  6 |              3,201 |                   31 |                                   3,170 |                      9.24% |  1.91232 |
| Blackrock Spire, December 10 |              187 |                  0 |              1,862 |                   58 |                                   1,804 |                     10.37% |  2.14466 |
| Both                         |              474 |                  6 |              5,063 |                   89 |                                   4,974 |                      9.65% |  1.99659 |

## Method

Count the wearer's events against creature targets. Count each `SPELL_DAMAGE` or `SPELL_MISSED` for Shadow Bolt (1305398) as one proc outcome. Keep separate outcomes with the same timestamp. Count each enemy's landed hit for a multi-target attack.

Count `SWING_DAMAGE` for white hits and `SPELL_DAMAGE` for the abilities below. Skip the duplicate `SWING_DAMAGE_LANDED`, off-hand Whirlwind (462891), other damage procs, periodic damage and missed attacks. Remove attacks with non-negative overkill from the opportunities. Keep a Shadow Bolt that deals the killing blow itself. Each run had one such bolt.

| Candidate hit                | Spell ID | Barrow Deeps before removing killing blows | Blackrock Spire before removing killing blows |
| ---------------------------- | -------: | -----------------------------------------: | --------------------------------------------: |
| Inferred main-hand white hit |          |                                        796 |                                           479 |
| Main-hand Whirlwind          |     1680 |                                        593 |                                           496 |
| Windfury Totem hit           |    10610 |                                        428 |                                           120 |
| Cleave                       |    20569 |                                        355 |                                           331 |
| Bloodthirst                  |    23894 |                                        318 |                                           171 |
| Heroic Strike                |    11567 |                                        276 |                                            38 |
| Execute                      |    20647 |                                        233 |                                           129 |
| Overpower                    |    11585 |                                        140 |                                            51 |
| Hamstring                    |     7373 |                                         41 |                                            17 |
| Victory Rush                 |   402927 |                                         15 |                                            24 |
| Pummel                       |     6554 |                                          6 |                                             6 |

Landed white hits in these logs have no hand flag. Divide the swing's base damage by the source attack power in its advanced block. Count the swing for the main hand if the ratio exceeds 0.16. With the event name at column zero, those fields are columns 29 and 13. In Barrow Deeps, all 160 white hits within 0.30 seconds of Heroic Strike or Cleave landing fell below the cutoff. Both abilities replace a main-hand swing.

Use the 57 Barrow Deeps segments in the combat review: 11 boss attempts and 46 trash fights. The selection excludes a 4.473-second reset. Combat time totals 4,029.739 seconds. All 12 boss-start gear snapshots, including the reset, show Deathbringer and the 2.80-second Persuader (22384) in the off hand.

For Blackrock Spire, count from zone entry at 18:18:51 to zone exit at 19:30:21. All nine boss-start snapshots show the same weapons. The first and last snapshots are at 18:26:29 and 19:27:05. Use the snapshot-to-snapshot subset below only as a check on this run.

## Findings

- Deathbringer: Multiply the pooled outcome fraction by 60 / 2.90. The fit is 1.99659 base PPM, or **2.00** rounded to the nearest 0.05.
- Direct killing blows: Keeping all 5,063 candidates gives 1.96149 base PPM. One PPM predicts 240 outcomes over 4,974 surviving hits. Two PPM predicts 481.
- Sampling uncertainty: The pooled 95% Wilson interval is 8.86% to 10.50% per surviving hit, or 1.83 to 2.17 base PPM. It treats hits as independent. In Barrow Deeps, resampling whole fights within boss and trash groups gives 1.70 to 2.15 base PPM (20,000 bootstrap samples).
- Hand assignment: Moving the cutoff from 0.15 to 0.17 gives 3,190 to 3,161 surviving candidates in Barrow Deeps and 1,818 to 1,794 in Blackrock Spire.
- Gear changes: The logs record equipment at boss starts. The interval between Blackrock Spire's first and last snapshots gives 151 outcomes per 1,512 surviving candidates, or 2.07 base PPM.
- Trigger rules: The count includes Windfury Totem hits and attacks during haste buffs. The logs do not link each bolt to its triggering hit. They cannot settle each ability's eligibility or isolate an unhasted white-swing rate.
- Scope: Both runs involve one warrior and one main-hand weapon speed. A fixed per-hit chance gives the same fit at that speed. Other classes and off-hand use remain untested.
