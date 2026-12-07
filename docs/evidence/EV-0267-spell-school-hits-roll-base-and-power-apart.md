# EV-0267: Spell-school hits and heals roll their base and their power apart

- Claim: a spell-school hit or a heal whose effect states a variance rolls its base and the spell power or healing
  power it adds independently, which fits better than one roll of the whole amount or a roll of the base alone on
  every row. The base rolls evenly over base points ± |base points| × variance / 2 and rounds to the nearest whole
  number, so an end inside that spread comes up for its share of it, and the per-level gain is added after; shield
  spike damage and energizes roll their amount the same way (§Count of the 2026-10-14 to 2026-12-05 reports). The
  power part rolls by about ±variance/2: on hits under 2.5 s apart the highest ranks of the main nukes read 0.87 to
  1.09 of it and pool to 1.00, and most wider reads come from hits further apart (§By the time between hits). Scorch and
  Healing Wave read wider at every gap (§Open). An effect with variance 0 does not roll. Ice
  Lance is the exception whose spell power part does not roll. Oath of Light's flat add to Holy Light, Flash of Light
  and Holy Shock does not roll and takes the caster's healing multiplier; on a lower rank of Flash of Light or Holy
  Light it is clamp((spell level + 32 − caster level) / 20, 0, 1) of the add.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the casters' and healers' hits and heals in the
  end-game dungeon runs from 2026-12-01 22:00 to 2026-12-04 22:47 UTC and from 2026-12-05 05:45 to 2026-12-06 20:40
  UTC, with each one's spell power from its own cast; the paladins' hits of EV-0266's reports; level 60 paladins'
  Judgement of Fury hits in the reports from 2026-11-14 to 2026-12-04, counted in the review of #1423. Combat log of
  one level 60 mage on 2026-12-05, 14:58 to 20:42 local time.
- Game build: the corpus pairs 1.60.1.71139 up to 2026-12-04 22:47 UTC and 1.60.1.71309 from 2026-12-05 05:45 UTC by
  report date, the hotfix push not recorded; the paladins' pairs 1.60.1.71139 and 1.60.1.71309; the Judgement of Fury
  floor count 1.60.1.70938 to 1.60.1.71139; the mage's log 1.60.1.71309
- Date: 2026-11-14 to 2026-12-06
- Pull request: #1423
- Later count: energizes, absorbs and shield spike damage, §Count of the 2026-10-14 to 2026-12-05 reports

## Method

The pair test takes consecutive hits of one spell by one character on one target, at one spell power and one set of
buffs, within 15 s; "wide" pairs any target within 60 s, for spells on a cooldown. Their relative difference
d = 2 (u1 − u2) / (u1 + u2) carries no multiplier. With β the base's share of the mean, 6 d² / v² averages 1 when the
whole amount rolls (A), β² when the base alone rolls (B) and β² + (1 − β)² when both roll apart (C). The tables give
the observed spread over each model's (sd/A, sd/B, sd/C, 1 for the true one) and k0, the rolled share of the power
part, which reads 0 for B, 1 for C and the bracketed value for A. Ranges are 95% over characters. Every row was run
again on its own pairs with A, B and C planted, and each read back as planted. A heal's logged spell power is not its
healing power, so a heal takes β from its group's mean (§Heals). On a β of 0.8 or more, B and
C read alike. The roll width is taken over BasePoints, and each hit reads the store of its build: between 71139 and
71309 only Holy Shock's heal bases and Oath of Light's add moved among the spells counted. A character's hits uploaded
in two reports count once. Judgement of Righteousness and Judgement of Fury (EV-0262) come from the first count, which
reads the roll width over the level-60 base.

## Damage

| Spell                      |    β |   Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                    |
| -------------------------- | ---: | ------: | ---------: | ----: | ----: | ----: | ------------------------- |
| Searing Pain               | 0.40 |  36,339 |        897 | 0.728 | 1.853 | 1.010 | 1.03 [1.01, 1.06] (2.33)  |
| Wrath                      | 0.42 |  48,390 |      1,567 | 0.733 | 1.961 | 0.993 | 0.98 [0.96, 1.00] (2.26)  |
| Shadow Bolt                | 0.42 |  21,958 |      1,749 | 0.862 | 3.123 | 1.011 | 1.10 [1.07, 1.13] (2.00)  |
| Starfire                   | 0.63 |  31,573 |      1,018 | 0.722 | 1.155 | 0.992 | 0.94 [0.88, 1.00] (4.36)  |
| Lightning Bolt             | 0.65 |  47,362 |      1,976 | 0.745 | 1.163 | 0.987 | 0.90 [0.84, 0.95] (4.06)  |
| Mind Blast                 | 0.79 |  21,836 |      1,081 | 0.811 | 1.044 | 1.005 | 1.12 [0.91, 1.35] (8.29)  |
| Frostbolt                  | 0.63 | 104,511 |      1,960 | 0.785 | 1.370 | 1.061 | 1.37 [1.34, 1.41] (3.53)  |
| Arcane Explosion           | 0.85 | 362,040 |      2,703 | 0.864 | 1.054 | 1.029 | 2.48 [2.31, 2.66] (11.57) |
| Moonfire, direct           | 0.79 |   4,804 |      1,067 | 0.774 | 1.077 | 0.990 | 0.80 [0.30, 1.22] (6.59)  |
| Chain Lightning, first     | 0.72 |   5,253 |        521 | 0.762 | 1.074 | 0.998 | 0.97 [0.72, 1.23] (6.30)  |
| Incinerate                 | 0.48 |   5,336 |        173 | 0.764 | 1.614 | 1.074 | 1.28 [1.19, 1.35] (2.75)  |
| Frostfire Bolt             | 0.53 |   1,675 |        242 | 0.783 | 1.472 | 1.101 | 1.48 [1.33, 1.63] (3.23)  |
| Fireball                   | 0.44 |   3,093 |        367 | 0.902 | 2.831 | 1.077 | 1.26 [1.18, 1.35] (1.82)  |
| Smite                      | 0.52 |   1,115 |        204 | 0.806 | 2.179 | 1.032 | 1.18 [0.96, 1.42] (2.40)  |
| Holy Fire, wide            | 0.35 |   2,390 |        209 | 0.803 | 1.804 | 1.094 | 1.31 [1.15, 1.45] (2.33)  |
| Soul Fire, wide            | 0.52 |   1,250 |        292 | 0.737 | 1.437 | 1.048 | 1.21 [1.07, 1.38] (3.18)  |
| Conflagrate, wide          | 0.66 |   1,715 |        192 | 0.766 | 1.171 | 1.033 | 1.29 [1.01, 1.60] (4.68)  |
| Scorch                     | 0.58 |   6,686 |        515 | 0.849 | 1.492 | 1.189 | 2.15 [2.02, 2.30] (3.68)  |
| Holy Nova                  | 0.89 |  30,315 |        794 | 0.915 | 1.116 | 1.075 | 3.03 [2.61, 3.51] (5.95)  |
| Shadowburn, wide           | 0.65 |   1,858 |        207 | 0.805 | 1.278 | 1.106 | 1.91 [1.56, 2.26] (4.61)  |
| Shadow Word: Death, wide   | 0.77 |  10,005 |      1,182 | 0.871 | 1.153 | 1.101 | 3.43 [3.04, 3.79] (7.86)  |
| Judgement of Righteousness | 0.68 |     371 |         58 | 0.740 | 1.092 | 0.980 | 0.80 [0.34, 1.23] (4.88)  |

The runs up to 2026-12-03 04:50 UTC whose casts the earlier count fetched give its rows unchanged, and the 71309 runs
alone agree with the table: Shadow Bolt 1.09 [1.05, 1.13], Incinerate 1.40 [1.21, 1.56], Wrath 0.98 [0.95, 1.01].

Pooled over Searing Pain, Wrath, Shadow Bolt, Starfire, Frostbolt, Lightning Bolt and Mind Blast, the fit 6 d² / v² − β²
= k (1 − β)² + 2 ρ β (1 − β) reads k 1.005 [0.984, 1.027] and ρ −0.009 [−0.023, 0.004] on pairs under 2.5 s apart
(147,029 pairs, 4,987 characters; Mind Blast has none): C is 1 and 0, A 1 and 1. Within 15 s it reads k 0.983 [0.961,
1.004] and ρ 0.063 [0.051, 0.076] (311,969 pairs), the drift below added. Judgement of Fury reads C with a roll a little
narrower than stated (EV-0262).

Variance-0 rows show no roll: Immolate's direct hit 72% of 3,763 pairs within 1 point, Hellfire Effect 98.9% of
152,663, Seal of Fury 98.0% of 43,440, Holy Shield 94.8% of 19,224.

## By the time between hits

Hits of one character drift apart with the time between them, every buff fixed and not with mana or health. Split by
the time between the pair's hits, one rank each (a rank with 100 pairs or more in the bin; "–" has fewer):

| Spell, rank       | Pairs, 0 to 2.5 s |  sd/C | k0                | k0, 2.5 to 5 s | Pairs, 5 to 15 s |  sd/C |   k0 |
| ----------------- | ----------------: | ----: | ----------------- | -------------: | ---------------: | ----: | ---: |
| Frostbolt 10      |            36,187 | 1.011 | 1.08 [1.04, 1.13] |           1.51 |           15,138 | 1.182 | 2.46 |
| Scorch 7          |             3,607 | 1.085 | 1.51 [1.37, 1.66] |           2.45 |              899 | 1.501 | 4.66 |
| Fireball 11       |                 – |       |                   |           1.63 |              507 | 1.174 | 2.20 |
| Fireball 1        |               931 | 1.037 | 1.08 [0.99, 1.16] |           1.15 |              169 | 1.224 | 1.51 |
| Shadow Bolt 9     |             5,491 | 1.013 | 1.04 [0.98, 1.10] |           1.13 |            4,246 | 1.111 | 1.38 |
| Incinerate 3      |             2,924 | 1.023 | 1.09 [1.00, 1.20] |           1.52 |              590 | 1.178 | 1.71 |
| Frostfire Bolt 3  |               313 | 1.074 | 1.37 [0.96, 1.76] |           1.41 |              355 | 1.183 | 1.94 |
| Searing Pain 6    |            17,997 | 1.000 | 1.00 [0.97, 1.03] |           1.03 |            7,801 | 1.043 | 1.13 |
| Wrath 8           |            26,843 | 0.989 | 0.97 [0.94, 0.99] |           0.99 |            7,116 | 0.999 | 1.00 |
| Starfire 6        |            13,667 | 0.983 | 0.88 [0.80, 0.96] |           0.98 |            5,202 | 0.998 | 0.98 |
| Lightning Bolt 10 |            23,376 | 0.984 | 0.87 [0.79, 0.94] |           0.88 |           10,376 | 1.000 | 1.00 |

The drift shows on the mage and warlock spells and on the priest's heals and Chain Heal (§Heals), and not on Wrath,
Starfire, Lightning Bolt, Lesser Healing Wave or Flash of Light. Scorch under 2.5 s reads
between its 5 to 15 s pairs and C. Fireball 11, Holy Fire and Soul Fire hold no pairs under 2.5 s apart. The drift lifts
Frostbolt, Scorch, Shadow Bolt and Incinerate above C over 15 s, and Shadowburn (a third of its pairs dropped) and
Shadow Word: Death read wide over 60 s. The corpus has Fire Blast, Pyroblast and Arcane Wrath pairs only 5 s or more
apart; there they read like A (Fire Blast 14,552 pairs, 1,410 characters, sd/A 1.009), but C with a same-gap Frostbolt
pair's drift added, run through Fire Blast's own pairs, reads sd/A 0.99 to 1.03, so those pairs cannot tell C from A.

## Heals

A heal's β is taken from its group's mean at the caster's own healing multiplier, from the talents in the run's
CombatantInfo: Purification, Spiritual Healing, Gift of Nature and Healing Light at their store curves.

| Spell                   |    β |  Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                     |
| ----------------------- | ---: | -----: | ---------: | ----: | ----: | ----: | -------------------------- |
| Chain Heal, first       | 0.53 | 21,497 |      1,203 | 0.712 | 1.390 | 1.012 | 1.06 [1.02, 1.09] (3.20)   |
| Flash of Light, no Oath | 0.61 | 28,911 |        747 | 0.721 | 1.208 | 1.004 | 1.03 [0.98, 1.07] (4.03)   |
| Healing Wave            | 0.62 | 11,892 |      1,021 | 0.787 | 1.312 | 1.102 | 1.76 [1.64, 1.87] (4.31)   |
| Lesser Healing Wave     | 0.82 | 12,781 |        944 | 0.822 | 1.010 | 0.983 | 0.32 [−0.10, 0.74] (9.51)  |
| Flash Heal              | 0.79 | 12,575 |      1,227 | 0.813 | 1.048 | 1.010 | 1.25 [0.85, 1.66] (8.54)   |
| Heal                    | 0.74 |  9,215 |      1,000 | 0.792 | 1.083 | 1.024 | 1.46 [1.20, 1.73] (7.24)   |
| Lesser Heal             | 0.83 |  1,726 |        171 | 0.817 | 1.075 | 1.024 | 1.50 [0.70, 2.34] (8.01)   |
| Greater Heal            | 0.80 |  7,162 |      1,203 | 0.819 | 1.054 | 1.013 | 1.33 [0.87, 1.77] (8.09)   |
| Holy Light, no Oath     | 0.81 |    652 |        211 | 0.835 | 1.042 | 1.013 | 1.51 [−0.22, 3.40] (9.90)  |
| Holy Shock, no Oath     | 0.65 |    219 |        126 | 0.726 | 1.111 | 0.974 | 0.79 [0.11, 1.48] (4.45)   |
| Regrowth, direct        | 0.89 |    464 |        258 | 0.885 | 1.003 | 0.995 | 0.14 [−7.25, 7.79] (16.85) |
| Healing Touch           | 0.86 |  1,843 |        233 | 0.831 | 1.028 | 1.006 | 1.48 [0.20, 2.82] (12.39)  |

No heal reads A, and every heal but Healing Wave reads C within 3% of its spread. Chain Heal, Flash of Light and Holy
Shock tell C from B; on the others, whose β is 0.74 or more, B and C read alike. Taken at a multiplier of 1.00 instead,
every heal but Chain Heal, Flash of Light and Holy Shock reads wider than C, k0 1.7 to 2.8, from too small a β. On pairs
under 2.5 s apart Flash Heal, Heal, Greater Heal and Chain Heal read sd/C 0.94 to 0.98, against 1.01 to 1.02 within
15 s; Lesser Healing Wave and Flash of Light do not move. Healing Wave reads wider at both multipliers and under 2.5 s
(sd/C 1.068, k0 1.41 [1.04, 1.71]), and its pairs that follow three of the caster's Healing Waves on the target within
15 s read the same (567 pairs, sd/C 1.104).

## Oath of Light's add

On the ally holding the paladin's Oath of Light, the median difference over the paladin's heals on other targets
within one character, spell power and buff set reads 128.0 on Flash of Light rank 6 (634 keys, 157 characters), 436.8
on Holy Light rank 8 (114 keys) and 257.0 on Holy Shock rank 4 (109 keys): 1.113 [1.109, 1.117], 1.092 [1.072, 1.112]
and 1.117 [1.113, 1.122] times the row's 115, 400 and 230 before build 71309, the caster's healing multiplier. A lower
rank reads clamp((spell level + 32 − caster level) / 20, 0, 1) of it at level 60, times the same multiplier: over the
row, Flash of Light rank 4 reads 0.780 against 0.7 × 1.12 = 0.784, rank 3 0.339 against 0.336, and Holy Light rank 6
0.539 against 0.560. The caster-level term rests on 7 keys of 2 characters at levels 58 and 59; Holy Shock's lower
ranks are not measured.

Within one key, the mean (u1 − u2)² on the Oath ally over the other targets reads 0.980 [0.920, 1.053] on Flash of
Light (198 keys, 102 characters): 1.000 for an add that does not roll, 1.090 for one rolled on its own by the heal's
variance, 1.553 and 1.413 for one riding the base's or the power's roll. With the add taken out, Flash of Light reads
sd/C 1.045 (10,069 pairs) and pairs across targets stop dropping (34% to 2%).

## Where the base roll ends

Judgement of Fury rank 7 before build 71309's values, 153 ± 6.70 (146.30 to 159.70) plus 7.38 at level 60, shows the
low end. The count takes level 60 paladins with no Improved Seals, Vengeance or Libram of Law, normal hits each inside
a 20 s window of 8 or more Seal of Fury hits that all show 35, so spell power is near zero: 3,793 hits of 107 paladins.
The amounts 155 to 166 hold about 272 hits each, 154 holds 182, 153 holds 37 from 24 paladins on 15 days, and 2 sit
lower. Base 146 lands on 153 and holds 0.2 of a whole number inside the spread.

| Base roll                                        | 153 | 154 |
| ------------------------------------------------ | --: | --: |
| Observed                                         |  37 | 182 |
| Even over the spread, rounded to the nearest     |  34 | 189 |
| Even over the spread, rounded up by its fraction |  41 | 186 |
| Whole numbers inside the spread, each as likely  |   0 | 169 |
| Tooltip's 146 to 160, each as likely             | 169 | 272 |

Rounding to the nearest is the rule taken; the count does not tell it from rounding up by the fraction. A rule of
whole numbers inside the spread would also move the roll's centre off the base points on a fractional base: Huge
Bomb's 20.6 ± 16.48 would centre on 21.0.

The mage's log holds 408 Arcane Explosion rank 6 hits (10202) at 267 spell power, all on one multiplier. Their sd,
5.60, matches C with base points 242 ± 9.57 rounded to the nearest, 233 to 251 with 232 and 252 at 0.07 of a share.
The 21 whole numbers 232 to 252 each as likely are rejected (sd 6.12, P 0.0001).

Explosive Trap rank 3's 229 ± 28 rounded to the nearest has the spread of a 56-wide roll and the 57 whole numbers 201
to 257 that of a 57-wide one; its count reads 56.9 with the ticks' 1.020 step taken out and 55.9 without (EV-0134), so
it does not decide.

Ice Lance shows the whole base points directly. In the mage's log all 46 rank 1 hits equal floor(M (j + 0.6)), j whole
from 54 to 58 and M 1, 1.25, 4 or 5. With Frigid Power and Fingers of Frost, 28 hits land on exactly 5 values, 273 to
293 in steps of 5. So the base rolls whole points, 28 ± 2.33 rounding to 26 to 30, and the rest, whose fraction is the
0.6 and which holds the spell power part, does not roll; under C, 5 or fewer values come up 0.19% of the time.
The 181 frozen hits of §Count of the 2026-11-29 to 2026-12-04 mage logs show it at 7 spell powers.

## Fire Blast in the mage's log

The log holds 70 Fire Blast rank 7 hits (10199) at 267 spell power with no talent, buff or debuff on Fire Blast; their
mean, 564.7 ± 3.0, matches the row's 567.0. Their sd is 24.77, against 27.16 for A, 21.74 for C and 21.03 for B,
10,000 plants each at 70 hits. A puts 9.6% of its hits on the outer 9 points of its range and the log none (P 0.002),
9 hits fall outside B's range, and the hits' sd is above B's at P 0.0003. C is 14 times as likely as A on every hit
and 42 times on non-crits. C's spread is about 12% below the log's (P 0.007), which no aura, target level or drift
explains.

## Count of the 2026-10-14 to 2026-12-05 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): shield spike hits and energize and absorb events of the
  indexed reports from 2026-11-07 to 2026-12-05, a few energizes from 2026-10-14; Manablade's from 208 more reports
- Game build: 1.60.1.70862 to 1.60.1.71309 by report date; the hotfix push each player ran is not recorded
- Date: 2026-10-14 to 2026-12-05
- Pull request: #1423

On a roll whose ends are whole numbers, rounding to the nearest gives each end half the share of a value between, and
whole numbers each as likely give it a full share. Shield spike damage is read on its unmitigated amount over each
character's stretches where every hit stays inside base ± side, since a character's own modifiers shift whole points
for part of a session. An energize's rolled amount is the logged gain plus its overflow.

| Effect                       | Base ± side |      n |  Mean | Ends, observed | Ends, rounded | Ends, each as likely |
| ---------------------------- | ----------: | -----: | ----: | -------------: | ------------: | -------------------: |
| Mithril Shield Spike (9782)  |      18 ± 2 |  6,604 | 18.00 |      841 / 816 |     826 / 826 |        1,321 / 1,321 |
| Iron Shield Spike (9784)     |      10 ± 2 | 11,945 | 10.00 |  1,520 / 1,518 | 1,493 / 1,493 |        2,389 / 2,389 |
| Thorium Shield Spike (16624) |      25 ± 5 | 24,197 | 24.98 |  1,226 / 1,169 | 1,210 / 1,210 |        2,200 / 2,200 |
| Shield Spike (1308777)       |      25 ± 5 | 14,999 | 24.99 |      703 / 754 |     750 / 750 |        1,364 / 1,364 |
| Zealotry (1294666)           |     88 ± 22 |  5,861 |  87.8 |        57 / 68 |       67 / 67 |            130 / 130 |
| Restore Mana (11903)         |   800 ± 100 |  7,687 | 800.2 |        22 / 14 |       19 / 19 |              38 / 38 |

Over 24 energizes together, 30,793 events put 335 on their ends, against 325 for rounding and 600 for whole numbers
each as likely. Manablade's 40 ± 2.5 lands on 38 to 42 with no 43 in 623 events, where whole numbers 38 to 43 each as
likely would put about 104 on 43. Absorb shields log their full amount when applied: Shadow Protection's
2600 ± 650 (17548, 860 events) averages 2,610 and rank 3's 900 ± 225 (7242, 368) 902, both inside their
spread; their ends are too thin to read. The rage potions log whole rage, which cannot show the roll.

## Count of the 2026-11-30 to 2026-12-06 druid logs

- Sources: local combat logs of one level 60 druid, 2026-11-30 19:09 to 2026-12-06 09:35 (`WoWCombatLog-113026_190926`
  to `WoWCombatLog-120626_072032`), with the StatLedger addon file for spell power
- Game build: 1.60.1.71139 to the 2026-12-05 14:53 login, then 1.60.1.71309 after that relog; hotfix state not
  recorded. 547 of the 549 hits are on 71139 and 2 on 71309.
- Date: 2026-11-30 to 2026-12-06
- Pull request: #1423

The count takes the non-crit direct hits of Wrath rank 8, Starfire rank 6 and Moonfire rank 10 on targets whose damage
matched the plain rule, with no outside debuff, no resist and no absorb, and none under Revelation; spell power is the
ledger's. Each hit's log-likelihood is taken under four rolls of the amount, floor of the rolled amount: the whole
amount rolled once (A), the base and the power part each rolled by ±variance/2 (C), a triangular roll, and the base
alone (B). Rounding the amount instead of flooring it leaves A, C and the triangular roll within 2.0 of these.

| Spell         | Hits | A (whole) |        C | Triangular | B (base alone) |
| ------------- | ---: | --------: | -------: | ---------: | -------------: |
| Wrath         |  344 |  −1,234.8 | −1,171.4 |   −1,173.9 |       −2,491.1 |
| Starfire      |  180 |    −910.3 |   −879.7 |     −880.2 |       −1,153.4 |
| Moonfire, hit |   25 |     −91.3 |    −86.0 |      −85.7 |          −94.3 |
| All three     |  549 |  −2,236.4 | −2,137.1 |   −2,139.8 |       −3,738.9 |

C beats A on each spell (Wrath +63.4, Starfire +30.6, Moonfire +5.3). The triangular roll is 2.7 behind C over all
three, because the base's share of the hit, 0.34 to 0.74, is too narrow to tell the two shapes apart. With the power
part rolling ±k × variance/2, the likelihood over all three reads −3,738.9 at k 0, −2,498.0 at 0.5, −2,137.7 at 0.9,
−2,137.1 at 1.0 (the best), −2,145.4 at 1.1 and −2,212.6 at 1.5; by spell the best k is 1.0 on Wrath, 0.9 on
Starfire and 0.5 on Moonfire, whose likelihood moves 1.5 over the whole range from 0.25 to 1.5.

The sd of the hit's offset from the base's middle, over half the variance, by the base's share a:

| Spell         |     a | Hits |            sd |  C sd |  A sd |
| ------------- | ----: | ---: | ------------: | ----: | ----: |
| Wrath         | 0.343 |  276 | 0.412 ± 0.018 | 0.428 | 0.577 |
| Starfire      | 0.597 |  143 | 0.420 ± 0.025 | 0.416 | 0.577 |
| Moonfire, hit | 0.742 |   23 | 0.416 ± 0.063 | 0.454 | 0.577 |

## Count of the 2026-11-29 to 2026-12-04 mage logs

- Sources: local combat logs of one level 60 mage, 2026-11-29 13:34 to 2026-12-04 (`WoWCombatLog-112926_133418` to
  `WoWCombatLog-120426_093905`, 9 logs), each hit with the spell power of the mage's last cast
- Game build: 1.60.1.71139 by log date, the hotfix push not recorded
- Date: 2026-11-29 to 2026-12-04
- Pull request: #1423

Take every direct hit of the mage with no resist, on its unmitigated amount before the crit. Take its spell power from
the mage's last cast within 10 s, or for Ice Lance from its own cast within 3 s. For a spell with a cast, pair
consecutive hits on one target at one spell power and target level, under 2.5 s apart. For an area spell, pair two hits
of one cast on two targets of one level. Read k0 as §Method gives it. The logs hold one character, so take its range
from 2,000 resamples of the pairs.

- Ice Lance: a frozen hit takes ×4, the spell's 300% dummy. If only the whole base points roll, every frozen hit at one
  spell power leaves the same remainder mod 4. 174 of 181 frozen hits do, in 5 rank 6 groups at 251 to 339 spell power
  and 2 rank 1 groups at 251 and 267. C puts 31 to 45% of a group on its most common remainder. Each group's P under C
  is 0.002 or less.
- Arcane Explosion rank 6: 2,719 hits at 251 and 267 spell power, on targets of level 41 and 42, have a flat middle
  and a ramp about 3 points wide at each end. C's power roll, ±1.4 at 251 spell power, makes those ramps. On the
  histogram C beats B by 123 and 66 in log-likelihood, and A by 159 and 51. The pair test cannot tell B from C at
  β 0.87 (k0 −1.23 [−4.22, 1.82], A reads 16.0).
- Frostbolt rank 11: 100 pairs under 2.5 s read k0 1.00 [0.26, 1.86], where A reads 4.24. Pairs up to 15 s apart read
  14.5, the drift of §By the time between hits.
- Arcane Missiles rank 8 and Blizzard, both variance 0: 169 of 175 Arcane Missiles pairs under 2.5 s show one amount.
  339,723 of 339,759 pairs of Blizzard hits from one tick show one amount.
- Fire Blast rank 7: the logs hold 10 pairs within 15 s. Its 27 hits at 251 spell power, all on the spell's mean, have
  an sd of 24.3 ± 3.4, against 21.8 for C and 27.0 for A.
- Cone of Cold and Frost Nova: Cone of Cold's β of 0.91 leaves B and C alike. Frost Nova's side of 1 point is smaller
  than its rounding.

## Open

- Scorch 7 (k0 1.51 [1.37, 1.66] under 2.5 s) and Healing Wave (1.76 [1.64, 1.87]) read wider than C. No fire talent
  separates Scorch's extra spread. Nearly every shaman runs Healing Way, whose stacks on the target the logs here do not
  show. The sim rolls the stated width.
- Lightning Bolt 10 and Starfire 6 read a little narrower than C under 2.5 s (k0 0.87 and 0.88) and at C further apart.
- Frostfire Bolt, Fireball's highest rank, Holy Fire and Soul Fire have too few pairs under 2.5 s apart to tell their
  width from the drift.
- What drifts between a character's hits further apart is not found.
- Fire Blast's spread sits about 12% below C's in the mage's log.
- Instant Poison's attack power share is about 14 of its 120 points, too little for a pair test to tell its roll; the
  sim keeps one roll of the whole hit.
