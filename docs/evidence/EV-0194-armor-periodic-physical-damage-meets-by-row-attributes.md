# EV-0194: How much armor periodic physical damage meets, by the row's attributes

- Claim: The ticks of a spell that sets Attributes[6] 0x200000 ignore armor (Garrote, Rupture, Rip, Rake, Pounce Bleed
  and the warrior's Rend), and the ticks of a spell that sets neither bit meet the whole armor (Wound, Bigger Rock to
  the Face, Rock to the Face). A bleed in no class family that sets only Attributes[0] 0x40000 ignores armor, as the
  ticks of Devious Strike 1292029 and of the weapon Rends 13318, 14118, 16403, 17153, 17504, 18075, 18200, 18202,
  21949, 1300787 (Barman Shanker's) and 1320824 do, except Hameya's Slayer's Rend 16406 and Bloodmail 1299739, whose
  ticks meet a tenth of the target's armor; the game files do not tell these spells apart. Flesh Piercer's Rend 18078
  and Gutwrencher's Rend 1294426 are such bleeds, not counted, and follow the rule. The bleed mechanic alone does not
  decide it: the Rocks are bleeds and meet the whole armor. No name of either bit says this, so the rule is a
  correlation across these spells, measured where the white swings lose up to 0.6 of a hit.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the player streams on disk: for the weapons, every
  stream of a player wielding one, from 2,265 reports; for the class spells, 2,500 of the 13,241 report stream files,
  drawn at random (the sorted file list shuffled with Python's `random.seed(1)`), of which 999 reports hold ticks of
  the class spells. The reports are too many to list here
- Game build: 1.60.1.70862 to 1.60.1.71091 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-07 to 2026-11-25 03:31 UTC
- Pull request: #1214
- Later count: the item bleeds that set only Attributes[0] 0x40000 (the weapons' Rends, Bloodmail, Devious Strike),
  §Count of the 2026-11-25 to 2026-12-01 reports
- Later count: Wound 17407, §Count of the 2026-11-13 to 2026-12-05 reports

## Method

A periodic tick of the spell by the player counts when it is not a crit and has no overkill, absorb or block. Each such
tick is paired with the mean share the same player's normal white swings on the same target lost within 1.5 s of it. The
pairs are grouped by that share w to the nearest tenth. A tick's share lost is 1 minus its amount over its amount before
mitigation. A white-swing share w means armor A with A/K = x = w/(1 - w). So a tenth of the armor takes 0.1x/(1 + 0.1x)
off, and the whole armor takes w. Cells with fewer than 20 pairs are left out, and the tables stop at 0.6.

A tick's amount before mitigation already holds the player's damage bonuses. So a share lost below zero is a bonus no
armor took back: Garrote's and Rupture's talents. No cell of the class spells' table reaches what a tenth of the armor
takes.

## Ticks that ignore armor

Share each spell's ticks lose, by white-swing share. The two rows below are the warrior's Rend pairs' own. The other
spells' pairs differ from them by 2 points at most.

| Spell            |  Pairs | w 0.1 | w 0.2 | w 0.3 | w 0.4 | w 0.5 | w 0.6 |
| ---------------- | -----: | ----: | ----: | ----: | ----: | ----: | ----: |
| Rend (warrior's) | 27,702 | -0.8% | -2.0% | -1.0% | -0.1% |  3.7% |  2.6% |
| Rake             | 17,743 | -0.6% | -0.4% |  0.0% |  0.2% |  5.6% |  7.6% |
| Garrote          | 13,918 | -2.6% | -2.9% | -3.7% | -3.6% |  0.0% |  1.4% |
| Rupture          |  9,135 | -8.8% | -7.0% | -8.7% | -6.8% | -5.7% |  4.9% |
| Rip              |  6,891 | -1.4% | -1.1% | -0.2% |  0.1% |  2.3% |       |
| Pounce Bleed     |    318 |       | -0.1% | -0.2% | -0.4% |       |       |
| A tenth of armor |        |  1.3% |  2.8% |  4.1% |  5.9% |  8.4% | 11.8% |
| The whole armor  |        | 11.2% | 22.1% | 29.9% | 38.4% | 47.7% | 57.2% |

## Ticks that meet the whole armor

Each cell is the share the ticks lose, then the white-swing share, which is what the whole armor takes, in percent. The
white-swing share is worked back from the tenth the count printed to three places, so it holds to half a point.

| Spell (item)                                                  |   Pairs |       w 0.1 |       w 0.2 |       w 0.3 |       w 0.4 |       w 0.5 |       w 0.6 |
| ------------------------------------------------------------- | ------: | ----------: | ----------: | ----------: | ----------: | ----------: | ----------: |
| Bigger Rock to the Face 1306816 (Bigger Rock on Bigger Stick) | 114,576 | 11.0 / 14.0 | 21.7 / 21.7 | 31.5 / 32.0 | 37.0 / 37.7 | 47.6 / 47.8 | 58.4 / 57.2 |
| Rock to the Face 1309967 (Rock on Stick)                      |  51,746 |  7.0 / 13.2 | 17.5 / 21.1 | 28.2 / 32.0 | 32.4 / 37.2 | 46.1 / 47.8 | 62.2 / 57.7 |

## Attributes

| Spells                                           | Attributes[0] 0x40000 | Attributes[6] 0x200000 | Mechanic                 | Armor                         |
| ------------------------------------------------ | :-------------------: | :--------------------: | ------------------------ | ----------------------------- |
| Garrote, Rupture, Rip, Rend (warrior's)          |          set          |          set           | bleed                    | none                          |
| Pounce Bleed                                     |                       |          set           | bleed                    | none                          |
| Rake                                             |          set          |          set           | bleed, on the tick alone | none                          |
| The weapon Rends the Claim lists, Devious Strike |          set          |                        | bleed                    | none                          |
| Flesh Piercer's Rend, Gutwrencher's Rend         |          set          |                        | bleed                    | none by the rule, not counted |
| Hameya's Slayer's Rend, Bloodmail                |          set          |                        | bleed                    | a tenth                       |
| Wound                                            |                       |                        | none                     | the whole                     |
| Bigger Rock to the Face, Rock to the Face        |                       |                        | bleed                    | the whole                     |

No count here measures these spells:

- Flesh Piercer's Rend 18078, whose ticks are too small for a tenth of the armor to show
- Gutwrencher's Rend 1294426, in no report after 2026-11-21
- the hunter's Lacerate 24118 to 24120 and 1299332, in no report, which sets only Attributes[0] 0x40000 in a class
  family
- Loose Clearcutter Blade 1310167, which sets neither bit
- Death Mark and Lacerating Strikes, whose payouts already met armor and skip it

Flesh Piercer's Rend and Gutwrencher's Rend are both bleeds in no class family that set only Attributes[0] 0x40000.

## Count of the 2026-11-25 to 2026-12-01 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the player streams on disk of every player wielding or
  wearing one of the item bleeds, 496 reports with ticks, Flesh Piercer's Rend among them from 2026-11-25 22:01 to 2026-12-01 16:42 UTC, Barman
  Shanker's in ydbTrYDQv8kNnwmX, BGYFHzKfRLx346dh and RJjKz6Dq3CQnfayZ among them; and the damage events with the
  target's armor of one such player in each of 76 reports, ticks from 2026-12-01 01:00 to 23:22 UTC, Hameya's Slayer's
  in 38MpdLq6JkgNhAB7
- Game build: 1.60.1.71139 by report date, not checked against each report, after a change in game at about
  2026-11-25 22:01 UTC that reached players mid-session; the hotfix each player ran is not recorded
- Date: 2026-11-25 22:01 to 2026-12-01 23:22 UTC
- Pull request: #1343

The count starts at 2026-11-25 22:01 UTC. Six streams hold weapon Rend ticks across that time within one session.
In each, the last tick that loses a share of armor falls at 22:00:08 to 22:01:05. Every tick after it reads in full.

The streams pair each tick with its white-swing share w by §Method. Each row gives:

- the ticks and their reports
- the share of the ticks whose amount equals their amount before mitigation
- in each group of w with 20 pairs or more, the share the ticks lose, in percent
- then what a tenth of the armor takes at that w, in percent

| Spell (item)                                    |  Ticks | Reports | In full |      w 0.1 |      w 0.2 |      w 0.3 |      w 0.4 |      w 0.5 |       w 0.6 |
| ----------------------------------------------- | -----: | ------: | ------: | ---------: | ---------: | ---------: | ---------: | ---------: | ----------: |
| Rend 13318 (Blood Talon, Killmaim)              |  1,361 |      27 |   94.2% | -0.9 / 1.1 |  0.0 / 2.4 |  0.2 / 4.1 |  5.4 / 6.3 |            |             |
| Rend 14118 (Drakefang Butcher)                  |  1,265 |       7 |   96.8% |            | -0.2 / 2.4 | -0.3 / 4.1 | -0.1 / 6.3 |  0.0 / 9.1 |             |
| Rend 16403 (Bleeding Crescent, Silithid Ripper) |    348 |      17 |   89.7% |            | -0.1 / 2.4 |  0.6 / 4.1 |            |            |             |
| Rend 17153 (Kang the Decapitator)               |  3,554 |      65 |   93.6% | -0.7 / 1.1 | -0.1 / 2.4 | -0.2 / 4.1 | -0.1 / 6.3 |  0.9 / 9.1 |             |
| Rend 17504 (Bloodrazor)                         |  6,705 |      88 |   95.5% | -0.9 / 1.1 | -0.2 / 2.4 | -0.1 / 4.1 | -0.1 / 6.3 |  3.0 / 9.1 |             |
| Rend 18075 (Glutton's Cleaver)                  |  5,757 |      27 |   95.1% | -0.2 / 1.1 | -0.3 / 2.4 | -0.1 / 4.1 |  1.2 / 6.3 |  0.0 / 9.1 |  0.5 / 13.0 |
| Rend 18200 (Bloodspiller)                       |  1,728 |      21 |   91.4% |  0.0 / 1.1 | -0.2 / 2.4 |  0.4 / 4.1 |  3.0 / 6.3 |            |             |
| Rend 18202 (Bloodpike)                          |  1,001 |      24 |   97.0% |  0.0 / 1.1 | -0.3 / 2.4 |  0.2 / 4.1 |  0.6 / 6.3 |            |             |
| Rend 21949 (Gatorbite Axe)                      | 16,095 |      74 |   96.4% |  0.0 / 1.1 | -0.4 / 2.4 | -0.1 / 4.1 | -0.3 / 6.3 |  1.2 / 9.1 |             |
| Rend 1300787 (Barman Shanker)                   | 24,694 |      96 |   98.7% |  0.0 / 1.1 |  0.0 / 2.4 |  0.0 / 4.1 |  0.1 / 6.3 |  1.8 / 9.1 |  1.4 / 13.0 |
| Rend 1320824 (Gargoyle Shredder Talons)         |    533 |       8 |   94.7% |            | -0.6 / 2.4 |  0.0 / 4.1 |  0.7 / 6.3 |  6.7 / 9.1 |             |
| Devious Strike 1292029 (Defias Leather set)     |    139 |       2 |  100.0% |            |  0.0 / 2.4 |            |            |            |             |
| Rend 16406 (Hameya's Slayer)                    |  1,853 |      23 |   71.6% |  0.5 / 1.1 |  1.5 / 2.4 |  3.1 / 4.1 |  4.2 / 6.3 | 11.0 / 9.1 |             |
| Bloodmail 1299739 (Bloodmail Regalia set)       |  4,956 |      13 |   69.7% |  1.1 / 1.1 |  1.9 / 2.4 |  3.9 / 4.1 |  5.2 / 6.3 |  5.8 / 9.1 | 12.9 / 13.0 |

What the weapon Rends still lose falls on single mobs whose damage taken has a rule of its own. They are Twilight
Lieutenant, Scarlet Guardsman and Defender, Razorfen Defender, Quilguard Champion and Scholomance Acolyte. The same
players' other targets read none.

The streams with armor give each damage event the target's armor A. A tick counts when it is a normal hit with no
overkill, absorb or block on a target with armor. It tells the two apart when a tenth of the armor would change its
rounded amount. A tenth of the armor takes 0.1A / (0.1A + K) off, with K = 5,500 for a level-60 attacker. The same
files' white swings lose A / (A + K) to within a point at 2,000 to 3,999 armor. Each row gives:

- the ticks and their reports
- the ticks that tell the two apart
- how many of those read their amount before mitigation and how many a tenth's rounded amount
- the ticks' summed amount over their summed amount before mitigation
- then what a tenth leaves

| Spell (item)                                | Ticks | Reports | Tell apart | Read none | Read a tenth | Kept / a tenth's |
| ------------------------------------------- | ----: | ------: | ---------: | --------: | -----------: | ---------------: |
| Rend 14118 (Drakefang Butcher)              | 1,830 |       4 |      1,815 |     1,787 |            0 |    1.001 / 0.950 |
| Rend 17153 (Kang the Decapitator)           |   372 |       6 |        372 |       320 |            0 |    1.000 / 0.946 |
| Rend 17504 (Bloodrazor)                     |   618 |      13 |        582 |       572 |            0 |    0.997 / 0.954 |
| Rend 18075 (Glutton's Cleaver)              |   548 |       2 |         57 |        57 |            0 |    1.021 / 0.969 |
| Rend 21949 (Gatorbite Axe)                  | 2,237 |      10 |      2,211 |     2,049 |            0 |    1.005 / 0.954 |
| Rend 1300787 (Barman Shanker)               | 4,595 |      21 |      4,225 |     4,176 |            0 |    0.994 / 0.948 |
| Rend 1320824 (Gargoyle Shredder Talons)     |   104 |       2 |        104 |       104 |            0 |    1.000 / 0.942 |
| Devious Strike 1292029 (Defias Leather set) |   137 |       3 |          0 |           |              |    0.997 / 0.983 |
| Rend 16406 (Hameya's Slayer)                |    37 |       1 |          9 |         6 |            3 |    0.938 / 0.946 |
| Bloodmail 1299739 (Bloodmail Regalia set)   | 3,621 |      15 |        389 |       134 |          228 |    0.949 / 0.944 |

Of the weapon Rends' 9,366 ticks that tell the two apart, 9,065 read none of the armor and none a tenth. The other 301
read neither and fall on single mobs with damage taken of their own. Most fall on Zul'Farrak's trolls, above their
amount before mitigation. The rest fall on Twilight Lieutenant, Scarlet Guardsman and Defender, Razorfen Defender and
Scholomance Acolyte.
Hameya's Slayer's row is one report with 9 ticks that tell the two apart, too few to weigh against the first table.
By the target's armor, over every tick in the files with armor, Bloodmail's ticks keep:

- 0.962 against a tenth's 0.954 at 2,000 to 2,999
- 0.951 against 0.941 at 3,000 to 3,999
- 0.842 against 0.888 from 5,000 up

## Count of the 2026-11-13 to 2026-12-05 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the player streams of every player wielding The
  Blackrock Slicer on disk up to 2026-12-02, and 45 wielders' streams from 2026-12-03 to 2026-12-05, 15 a day drawn at
  random; 606 reports and 626 wielders in all. The reports are too many to list here
- Game build: 1.60.1.70862 to 1.60.1.71309 by report date, not checked against each report; the hotfix each player
  ran is not recorded
- Date: 2026-11-13 21:55 to 2026-12-05 07:27 UTC
- Pull request: #1417

The count runs §Method on Wound 17407's ticks and splits them at 2026-11-25 22:01 UTC. The weapon Rends stopped
meeting armor in game then (§Count of the 2026-11-25 to 2026-12-01 reports). Each cell is the share the ticks lose, then
the mean white-swing share of the same pairs, in percent. That mean is what the whole armor takes.

| Spell (item), ticks                                  |  Pairs |       w 0.1 |       w 0.2 |       w 0.3 |       w 0.4 |       w 0.5 |       w 0.6 |
| ---------------------------------------------------- | -----: | ----------: | ----------: | ----------: | ----------: | ----------: | ----------: |
| Wound 17407 (The Blackrock Slicer), to 11-25 22:00   | 33,645 | 10.9 / 12.4 | 20.7 / 23.1 | 32.3 / 33.2 | 37.9 / 38.9 | 47.9 / 49.0 | 55.9 / 56.6 |
| Wound 17407 (The Blackrock Slicer), from 11-25 22:01 | 59,860 |  8.5 / 12.3 | 20.0 / 21.9 | 31.3 / 32.3 | 37.3 / 38.2 | 48.0 / 48.8 | 56.8 / 57.2 |

Wound meets the whole armor on both sides of that time. Every day up to 2026-12-05, its ticks at w 0.25 to 0.45
lose within 3 points of their mean white-swing share of 34 to 39%. A tenth of the armor would take about 5% there.
