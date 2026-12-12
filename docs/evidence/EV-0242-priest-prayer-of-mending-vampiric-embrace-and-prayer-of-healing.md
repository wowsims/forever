# EV-0242: Priest Prayer of Mending, Vampiric Embrace and Prayer of Healing in the logs

- Claim: Prayer of Mending's heal takes Twin Disciplines on top of Spiritual Healing; a recast removes the running
  chain's charges from their holder; the first heal lands a median 0.87 s after the cast and each later one 1.55 s after
  the one before; Vampiric Embrace heals off every Shadow spell the priest deals damage with, racials and item procs
  included, and off no wand Shoot, a Shadow wand's included; and Prayer of Healing heals every party member and party
  pet, past five targets.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every priest stream on disk in the report index and its
  meta database as of 2026-11-30: 832 priest streams in 810 reports
- Game build: one report on 2026-10-14, whose build is not recorded, and 809 from 2026-11-07 on 1.60.1.70862 to
  1.60.1.71139 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from
  2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21
  UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC). The hotfix each player ran is not
  recorded
- Date: 2026-10-14 to 2026-11-30
- Pull request: #1326

## Method

Each priest stream holds the priest's own events and the events on the priest. A report can log one event twice, so
count exact repeats once. Read talents from each fight's combatant info. Pets are the report's actors of type Pet.
Scripts and outputs are in `forever-healing-502-1201`, each script with its `.out` file:

- `coeff.py`: the heal modifiers.
- `pom_gap.py`, `pom_chain.py` and `pom2.py`: Prayer of Mending's timing and recasts.
- `ve2.py`: Vampiric Embrace.
- `poh.py`: Prayer of Healing.

For the wand split under §Vampiric Embrace, run `ve2.py`'s pass for Shoot alone. Read each fight's equipped wand.

## Prayer of Mending's heal modifiers

The game logs the heal as 401863, 1313379 and 1313381 for ranks 1 to 3, under class flags of their own. The flag is
word 3 bit 0x200000, which Twin Disciplines names and Spiritual Healing does not. The cast 1240827 carries word 1 bit
0x20 and word 2 bit 0x400, which Spiritual Healing names.

For each priest at level 60 in each report, take an implied +healing from the median normal heal on players. The formula
is `(median / multiplier − the rank's base) / 0.429`. In a column of two talents, add their percents into one
multiplier. The sim multiplies them, which takes under 10 off each reading. For the same priest, subtract the implied
+healing of Flash Heal rank 7 (or Greater Heal rank 4) in the table. So a multiplier that fits reads near 0. Every
priest here has Twin Disciplines and Spiritual Healing.

| Heal (priest-reports) | Spiritual Healing and Twin Disciplines | Spiritual Healing alone | Twin Disciplines alone | Neither |
| --------------------- | -------------------------------------: | ----------------------: | ---------------------: | ------: |
| Rank 3 (100)          |                        +10 (−8 to +25) |        +75 (+57 to +93) |    +147 (+128 to +167) |    +226 |
| Rank 2 (10)           |                         +7 (−6 to +14) |        +62 (+49 to +71) |    +123 (+109 to +132) |    +190 |

The ranges are the quartiles. As a check, Prayer of Healing rank 4, which only Spiritual Healing names, reads +12 (−18
to +27) over 89 priest-reports with Spiritual Healing alone.

## Prayer of Mending's timing and recasts

| Delay                           |  Heals |   Median | Quartiles       |
| ------------------------------- | -----: | -------: | --------------- |
| From the cast to the first heal | 20,666 |   866 ms | 363 to 1,954 ms |
| From one heal to the next       | 59,149 | 1,551 ms | 657 to 3,141 ms |

A heal lands when the holder takes damage, so the delays spread wide. The medians are what the sim takes. Over 21,803
chains, 10,681 used all 5 charges and 1,137 healed nothing before the next cast. Casts in one fight
are at least 9.9 s apart.

At each cast, the priest's Prayer of Mending aura still up on a target other than the new one:

| What the old aura did next                    | Casts |
| --------------------------------------------- | ----: |
| Removed within 50 ms of the cast, no heal     | 6,144 |
| Removed within 50 ms of the cast, with a heal |    89 |
| Applied again                                 |   795 |
| Removed later, with or without a heal         |    43 |
| No further event                              | 1,670 |

Another 1,387 casts landed on the target that held the aura, and 12,982 found no aura up. The tooltip reads "only one
target at a time per caster".

## Vampiric Embrace

A trigger is a priest damage event on a target that carries the priest's Vampiric Embrace debuff 15286. No other
priest damage falls within 100 ms either side of it. A trigger heals when a self heal 15290 lands 0 to 40 ms after it.

| Ability                          | School     | Triggers | Self heals | Self heal / damage |
| -------------------------------- | ---------- | -------: | ---------: | -----------------: |
| Mind Flay                        | Shadow     |   51,297 |     51,027 |               0.20 |
| Shadow Word: Pain                | Shadow     |   30,929 |     30,684 |               0.20 |
| Devouring Plague                 | Shadow     |   22,083 |     21,884 |               0.20 |
| Mind Blast                       | Shadow     |    6,748 |      6,660 |               0.20 |
| Shadow Word: Death               | Shadow     |    2,052 |      2,026 |               0.20 |
| Touch of the Grave 1260198       | Shadow     |      864 |        854 |               0.20 |
| Blood Sacrifice 1294645          | Shadow     |       71 |         71 |               0.20 |
| Shadowguard                      | Shadow     |       68 |         65 |               0.20 |
| Mana Burn                        | Shadow     |       55 |         53 |               0.20 |
| Touch of Weakness                | Shadow     |       28 |         28 |               0.20 |
| Engulfing Shadows 27860          | Shadow     |        7 |          7 |               0.20 |
| Starshards                       | Arcane     |    1,695 |          0 |                    |
| Shoot (wand)                     | the wand's |      775 |          0 |                    |
| Retribution Aura                 | Holy       |      402 |          0 |                    |
| Ignition 1300782                 | Fire       |      195 |          0 |                    |
| Blood Siphon 1299943             | Physical   |      142 |          0 |                    |
| Fire Shield                      | Fire       |       49 |          0 |                    |
| Melee                            | Physical   |       48 |          0 |                    |
| Cloud of Chained Essence 1300240 | Nature     |       42 |          0 |                    |
| Thorns                           | Nature     |       39 |          0 |                    |

Grounded Electroshock 1315996 (Nature) is followed by a self heal 2 times in 2, at 0.79 of its damage, so another
trigger healed. By the equipped wand's damage school, Shoot heals:

- 0 of 304 times from a Shadow wand.
- 0 of 277 from a Nature wand.
- 0 of 65 from a Fire wand.
- 0 of 47 from an Arcane wand.
- 0 of 13 from a Frost wand.
- 0 of 1 from a Physical wand.
- 0 of 68 with no wand recorded.

## Prayer of Healing

A cast's targets are its heals 0 to 50 ms after it. Over 3,140 casts:

| Targets |   1 |   2 |   3 |   4 |     5 |   6 |   7 |   8 |
| ------- | --: | --: | --: | --: | ----: | --: | --: | --: |
| Casts   |   9 |  11 |  37 | 181 | 1,859 | 925 | 117 |   1 |

Of the 16,538 heals, 1,212 landed on pets and 15,326 on players.
