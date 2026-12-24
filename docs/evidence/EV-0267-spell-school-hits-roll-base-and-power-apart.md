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
  end-game dungeon runs from 2026-12-01 22:00 to 2026-12-04 22:47 UTC, from 2026-12-05 05:45 to 2026-12-06 20:40 UTC
  and the 2,468 public runs of 2,500 fetched from 2026-12-09 08:24 to 2026-12-11 UTC, with each one's spell power from its own cast, and the 997 public runs of the 1,000 newest of these fetched again on
  2026-12-12 for Fire Nova, Flame Shock, Judgement of Command, Hammer of Wrath, Exorcism, Prayer of Healing and the
  warlock pets' Firebolt and Lash of Pain; the paladins' hits of EV-0266's reports; level 60 paladins'
  Judgement of Fury hits in the reports from 2026-11-14 to 2026-12-04, counted in the review of #1423. Combat log of
  one level 60 mage on 2026-12-05, 14:58 to 20:42 local time.
- Game build: the corpus pairs 1.60.1.71139 up to 2026-12-04 22:47 UTC, 1.60.1.71309 from 2026-12-05 05:45 UTC and
  1.60.1.71346 after the 2026-12-08 21:00 UTC hotfix by report date (the 2026-12-09 22:26 UTC push moved pets and tier
  sets only); the paladins' pairs 1.60.1.71139 and 1.60.1.71309; the Judgement of Fury
  floor count 1.60.1.70938 to 1.60.1.71139; the mage's log 1.60.1.71309
- Date: 2026-11-14 to 2026-12-12
- Pull request: #1423
- Later count: energizes, absorbs and shield spike damage, §Count of the 2026-10-14 to 2026-12-05 reports
- Later count: Healing Touch's and Regrowth's base in raids, §Count of the 2026-12-10 to 2026-12-13 raid reports

## Method

The pair test takes consecutive hits of one spell by one character on one target, at one spell power and one set of
buffs, within 15 s; "wide" pairs any target within 60 s, for spells on a cooldown. Their relative difference
d = 2 (u1 − u2) / (u1 + u2) carries no multiplier. With β the base's share of the mean, 6 d² / v² averages 1 when the
whole amount rolls (A), β² when the base alone rolls (B) and β² + (1 − β)² when both roll apart (C); a table's β is
the median over its pairs. The tables give
the observed spread over each model's (sd/A, sd/B, sd/C, 1 for the true one) and k0, the rolled share of the power
part, which reads 0 for B, 1 for C and the bracketed value for A. Ranges are 95% over characters. Every row was run
again on its own pairs with A, B and C planted, and each read back as planted. A heal's logged spell power is not its
healing power, so a heal takes β from its group's mean (§Heals). On a β of 0.8 or more, B and
C read alike. The roll width is taken over BasePoints, and each hit reads the store of its build: between 71139 and
71309 only Holy Shock's heal bases and Oath of Light's add moved among the spells counted, and between 71309 and 71346
none did. A character's hits uploaded
in two reports count once. Judgement of Righteousness and Judgement of Fury (EV-0262) come from the first count, which
reads the roll width over the level-60 base.

## Damage

| Spell                      |    β |   Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                         |
| -------------------------- | ---: | ------: | ---------: | ----: | ----: | ----: | ------------------------------ |
| Searing Pain               | 0.40 |  44,871 |      1,120 | 0.730 | 1.864 | 1.012 | 1.04 [1.01, 1.06] (2.32)       |
| Wrath                      | 0.42 |  61,950 |      2,116 | 0.736 | 1.989 | 0.994 | 0.98 [0.97, 1.00] (2.24)       |
| Shadow Bolt                | 0.42 |  27,075 |      2,261 | 0.863 | 3.118 | 1.013 | 1.10 [1.07, 1.13] (2.00)       |
| Starfire                   | 0.62 |  40,622 |      1,392 | 0.722 | 1.163 | 0.993 | 0.95 [0.90, 1.00] (4.29)       |
| Lightning Bolt             | 0.64 |  63,875 |      2,697 | 0.745 | 1.166 | 0.990 | 0.93 [0.88, 0.97] (4.09)       |
| Mind Blast                 | 0.78 |  27,951 |      1,486 | 0.810 | 1.046 | 1.005 | 1.14 [0.94, 1.33] (8.13)       |
| Frostbolt                  | 0.62 | 130,401 |      2,531 | 0.785 | 1.384 | 1.059 | 1.35 [1.32, 1.38] (3.45)       |
| Arcane Explosion           | 0.85 | 482,722 |      3,565 | 0.862 | 1.056 | 1.029 | 2.42 [2.29, 2.54] (11.24)      |
| Moonfire, direct           | 0.78 |   6,187 |      1,439 | 0.773 | 1.085 | 0.989 | 0.80 [0.45, 1.07] (6.24)       |
| Chain Lightning, first     | 0.72 |   7,533 |        718 | 0.762 | 1.082 | 1.003 | 1.04 [0.84, 1.22] (6.18)       |
| Incinerate                 | 0.47 |   7,223 |        217 | 0.767 | 1.619 | 1.078 | 1.29 [1.22, 1.36] (2.75)       |
| Frostfire Bolt             | 0.53 |   2,220 |        316 | 0.783 | 1.485 | 1.102 | 1.48 [1.35, 1.62] (3.18)       |
| Fireball                   | 0.20 |   4,587 |        520 | 0.905 | 2.949 | 1.076 | 1.24 [1.18, 1.32] (1.77)       |
| Smite                      | 0.50 |   1,454 |        263 | 0.804 | 2.186 | 1.031 | 1.20 [1.03, 1.39] (2.38)       |
| Holy Fire, wide            | 0.34 |   2,889 |        263 | 0.815 | 1.873 | 1.104 | 1.34 [1.19, 1.45] (2.26)       |
| Soul Fire, wide            | 0.52 |   1,570 |        373 | 0.738 | 1.445 | 1.048 | 1.21 [1.05, 1.35] (3.15)       |
| Conflagrate, wide          | 0.66 |   2,141 |        242 | 0.759 | 1.164 | 1.024 | 1.21 [0.94, 1.48] (4.63)       |
| Scorch                     | 0.58 |   9,481 |        691 | 0.849 | 1.494 | 1.189 | 2.14 [1.99, 2.27] (3.65)       |
| Holy Nova                  | 0.89 |  40,324 |      1,037 | 0.918 | 1.125 | 1.081 | 3.10 [2.71, 3.54] (5.83)       |
| Shadowburn, wide           | 0.65 |   2,327 |        263 | 0.809 | 1.292 | 1.114 | 1.94 [1.65, 2.27] (4.55)       |
| Shadow Word: Death, wide   | 0.76 |  13,089 |      1,596 | 0.857 | 1.140 | 1.087 | 2.99 [2.65, 3.30] (7.68)       |
| Judgement of Righteousness | 0.68 |     371 |         58 | 0.740 | 1.092 | 0.980 | 0.80 [0.34, 1.23] (4.88)       |
| Firebolt (warlock pet)     | 0.44 |   7,634 |         99 | 0.717 | 1.442 | 0.998 | 0.99 [0.94, 1.05] (2.80)       |
| Fire Nova, wide            | 0.93 |  22,971 |        516 | 0.896 | 0.997 | 0.992 | −0.61 [−2.15, 0.83] (22.08)    |
| Holy Wrath, wide           | 0.95 |  27,032 |      1,902 | 0.937 | 0.983 | 0.982 | −10.74 [−14.58, −6.49] (32.53) |

The runs up to 2026-12-03 04:50 UTC whose casts the earlier count fetched give its rows unchanged, and the 71346 runs
alone agree with the table: Shadow Bolt 1.12 [1.07, 1.19], Incinerate 1.33 [1.20, 1.49], Wrath 0.99 [0.96, 1.02],
Frostbolt 1.28 [1.23, 1.32]. Shadow Word: Death reads narrower on them, 1.76 [1.30, 2.22] over 463 characters. Fireball's
β fell from 0.44 to 0.20 because its pairs split between rank 1 (β about 0.14) and rank 11 (about 0.58), and rank 1
now holds 49% of them.

Pooled over Searing Pain, Wrath, Shadow Bolt, Starfire, Frostbolt, Lightning Bolt and Mind Blast, the fit 6 d² / v² − β²
= k (1 − β)² + 2 ρ β (1 − β) reads k 1.006 [0.984, 1.024] and ρ −0.009 [−0.020, 0.002] on pairs under 2.5 s apart
(187,625 pairs, 6,537 characters; Mind Blast has none): C is 1 and 0, A 1 and 1. The 71346 runs alone read k 1.009
[0.970, 1.046] and ρ −0.010 [−0.036, 0.013] (40,596 pairs). Within 15 s it reads k 0.988 [0.968, 1.008] and ρ 0.060
[0.050, 0.070] (396,745 pairs), the drift below added. Judgement of Fury reads C (EV-0262).

Variance-0 rows show no roll: Immolate's direct hit 72% of 3,763 pairs within 1 point, Hellfire Effect 98.9% of
152,663, Seal of Fury 98.0% of 43,440, Holy Shield 94.8% of 19,224; within 15 s, Flame Shock's direct hit 412 of 424
pairs and the warlock pet's Lash of Pain 816 of 817.

## By the time between hits

Hits of one character drift apart with the time between them, every buff fixed and not with mana or health. Split by
the time between the pair's hits, one rank each (a rank with 100 pairs or more in the bin; "–" has fewer):

| Spell, rank       | Pairs, 0 to 2.5 s |  sd/C | k0                | k0, 2.5 to 5 s | Pairs, 5 to 15 s |  sd/C |   k0 |
| ----------------- | ----------------: | ----: | ----------------- | -------------: | ---------------: | ----: | ---: |
| Frostbolt 10      |            45,522 | 1.010 | 1.07 [1.02, 1.12] |           1.49 |           18,846 | 1.179 | 2.41 |
| Scorch 7          |             5,194 | 1.086 | 1.51 [1.40, 1.61] |           2.52 |            1,303 | 1.472 | 4.33 |
| Fireball 11       |                 – |       |                   |           1.50 |              718 | 1.165 | 2.13 |
| Fireball 1        |             1,496 | 1.035 | 1.07 [1.01, 1.14] |           1.32 |              262 | 1.155 | 1.34 |
| Shadow Bolt 9     |             6,968 | 1.016 | 1.05 [0.99, 1.10] |           1.14 |            5,335 | 1.109 | 1.37 |
| Incinerate 3      |             4,081 | 1.023 | 1.09 [1.00, 1.15] |           1.59 |              728 | 1.200 | 1.81 |
| Frostfire Bolt 3  |               450 | 1.048 | 1.22 [0.92, 1.55] |           1.46 |              447 | 1.167 | 1.85 |
| Searing Pain 6    |            22,503 | 1.001 | 1.00 [0.98, 1.03] |           1.03 |            9,436 | 1.049 | 1.15 |
| Wrath 8           |            33,945 | 0.989 | 0.97 [0.95, 0.99] |           0.98 |            9,201 | 1.001 | 1.00 |
| Starfire 6        |            17,619 | 0.988 | 0.92 [0.86, 1.00] |           0.97 |            6,913 | 0.999 | 0.99 |
| Lightning Bolt 10 |            31,998 | 0.984 | 0.87 [0.80, 0.93] |           0.95 |           14,034 | 1.009 | 1.13 |

The drift shows on the mage and warlock spells and on the priest's heals and Chain Heal (§Heals), and not on Wrath,
Starfire, Lightning Bolt, Lesser Healing Wave or Flash of Light. Scorch under 2.5 s reads
between its 5 to 15 s pairs and C. Fireball 11, Holy Fire and Soul Fire hold no pairs under 2.5 s apart. The drift lifts
Frostbolt, Scorch, Shadow Bolt and Incinerate above C over 15 s, and Shadowburn (a third of its pairs dropped) and
Shadow Word: Death read wide over 60 s. The corpus has Fire Blast, Pyroblast and Arcane Wrath pairs only 5 s or more
apart; there they read like A (Fire Blast 19,167 pairs, 1,870 characters, sd/A 1.009), but C with a same-gap Frostbolt
pair's drift added, run through Fire Blast's own pairs, reads sd/A 0.99 to 1.03, so those pairs cannot tell C from A.

## Heals

A heal's β is taken from its group's mean at the caster's own healing multiplier, from the talents in the run's
CombatantInfo: Purification, Spiritual Healing, Gift of Nature and Healing Light at their store curves.

| Spell                   |    β |  Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                      |
| ----------------------- | ---: | -----: | ---------: | ----: | ----: | ----: | --------------------------- |
| Chain Heal, first       | 0.53 | 27,205 |      1,565 | 0.713 | 1.398 | 1.013 | 1.06 [1.02, 1.09] (3.17)    |
| Flash of Light, no Oath | 0.61 | 36,958 |        984 | 0.720 | 1.212 | 1.002 | 1.02 [0.98, 1.07] (3.99)    |
| Healing Wave            | 0.62 | 14,955 |      1,335 | 0.784 | 1.310 | 1.097 | 1.74 [1.64, 1.83] (4.28)    |
| Lesser Healing Wave     | 0.82 | 15,989 |      1,239 | 0.819 | 1.010 | 0.983 | 0.33 [−0.03, 0.63] (9.28)   |
| Flash Heal              | 0.79 | 15,743 |      1,609 | 0.815 | 1.051 | 1.012 | 1.30 [0.90, 1.61] (8.49)    |
| Heal                    | 0.74 | 11,311 |      1,275 | 0.796 | 1.092 | 1.031 | 1.59 [1.36, 1.83] (7.20)    |
| Lesser Heal             | 0.83 |  1,923 |        195 | 0.820 | 1.073 | 1.025 | 1.56 [0.61, 2.54] (8.27)    |
| Greater Heal            | 0.80 |  8,982 |      1,565 | 0.824 | 1.060 | 1.018 | 1.48 [1.07, 1.87] (8.07)    |
| Holy Light, no Oath     | 0.81 |    828 |        265 | 0.826 | 1.031 | 1.003 | 1.10 [−0.37, 2.77] (9.89)   |
| Holy Shock, no Oath     | 0.65 |    278 |        169 | 0.736 | 1.119 | 0.986 | 0.88 [0.23, 1.53] (4.53)    |
| Regrowth, direct        | 0.90 |    556 |        311 | 0.873 | 0.986 | 0.978 | −2.03 [−9.43, 4.28] (17.11) |
| Healing Touch           | 0.85 |  2,366 |        289 | 0.821 | 1.022 | 0.999 | 0.91 [−0.46, 2.18] (12.09)  |

No heal reads A, and every heal but Healing Wave reads C within 3.1% of its spread. Chain Heal, Flash of Light and Holy
Shock tell C from B; on the others, whose β is 0.74 or more, B and C read alike. Taken at a multiplier of 1.00 instead,
every heal but Chain Heal, Flash of Light and Holy Shock reads wider than C, k0 1.7 to 3.2, from too small a β. On pairs
under 2.5 s apart Flash Heal, Heal, Greater Heal and Chain Heal read sd/C 0.92 to 0.99, against 1.01 to 1.03 within
15 s; Lesser Healing Wave and Flash of Light do not move. Healing Wave reads wider at both multipliers and under 2.5 s
(sd/C 1.067, k0 1.39 [1.08, 1.65]), and its pairs that follow three of the caster's Healing Waves on the target within
15 s read the same (731 pairs, sd/C 1.102). Prayer of Healing, at the logged spell power, reads sd/A 0.897 on 662
pairs of 115 characters within 15 s and 0.812 on 4,858 pairs across targets: not A.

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
  reports from 2026-11-07 to 2026-12-05, a few energizes from 2026-10-14; Manablade's from 208 more reports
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

## Count of the 2026-12-10 to 2026-12-13 raid reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the 25 newest public reports of Hyjal Summit (zone 3002) and of
  Barrow Deeps (zone 3003) on 2026-12-13, every fight: 16n2ZYkvGxmRQPX3 1NFQAKLDfxBv3Jk6 1PwCqRdj94hc6Ygm
  2d8DKT6NfRByg3kr 3VzQNfknWax12G7p 8XxADQfphBTzLc2j AXaRkNT3VYgZPKWJ Cr2M9Tn4yHVDQjYB G9FcWAhq2R4ydBYV Nn1VJHRDYhpv6cBQ
  V6kLT4Gw8h2MpBQt VZ2yBpbMR4TxFYgJ X47qzxAKBJnM3mpT Y28aM4RGBVpwbXjW a2NFCzDnLZbm9hdy c1gmwB6MDV4AZ2RJ fCa8XQPKBzjHvAtk
  njhwz4NZKFgBRfk6 qMTA6NYyH2CfrXRQ rchFgKbnGdZ4PLB1 txLw29GvKfdRaT3N wphfacZCX9TJgz47 yGjc8tWqfp97HTCX ywktKjxFgqb39LC4
  (Hyjal), 4XYBFWw3mz1TG2vR 4an1xyJQRB2Xr8ph 4bNfgA8TXxK1GwrB BXZ1hkQjT9FgKwCR ChqV86G42RLtpDfT HrTRm2baWYnQ3LZd
  KwzXVLTfgjdAq4b8 Lq7tgz2jZQdrDWvN NVcGhDPzRTnfjbWx NpanzvbJRKGgxyV9 Nw4amB9zAfr2ndVb VrZcQMTGkwK8bRNA ZhJcwvxB8yPXga7f
  ad9bVNcfnLq8wht6 fkgq1RnXhCxa2G6P g6zmJYxMDPGndNvj gRrQ2vmdfM8LtC9G kNPdJg6yYVFh2CGQ nmtTqMPLDBYgdfp6 qNkPTdfKW6yhQJRB
  rLGZCwfQWzXycNxA t2PRJZa7g4jdXBkT tawjLzv8rAxF6bgd vPtW1B8fHyN9JmMj zWmty4M1d8ArJ7cC (Barrow Deeps)
- Game build: 1.60.1.71346 by report date (2026-12-10 18:47 to 2026-12-13 23:45 UTC); the hotfix push each player ran
  is not recorded
- Date: 2026-12-10 to 2026-12-13
- Pull request: #1462

This count asks whether a druid's direct heal rolls its base at all, which §Heals does not test: with the base fixed
at its middle and only the healing power part rolled (D), a heal's spread is (1 − β) of C's or less.

Take the non-crit direct heals of Healing Touch ranks 8 and 10 (9758, 9889) and Regrowth rank 9 (9858) cast by a
druid, on their full amount (healed, overhealed and absorbed). Count a heal logged twice, once in each of two
overlapping fights 1 to 10 ms apart, once. Pair consecutive heals of one druid on one target 1 to 15 s apart. For each
pair, take the healing power part from the pair's mean at the Restoration direct multiplier of EV-0274, × 1.10, and
draw 200 pairs under C and under D from the spell's range and bonus variance. A pair whose mean is below the base's middle
at that multiplier draws none, as D and C then need a negative healing power; it stays in the log column.

| Heal               | Pairs | Druids | β (median) | Median gap, logs |     C |     D | Over 5%, logs |     C |    D | Past D's widest |
| ------------------ | ----: | -----: | ---------: | ---------------: | ----: | ----: | ------------: | ----: | ---: | --------------: |
| Healing Touch 10   |    43 |     17 |       0.81 |            5.04% | 4.06% | 0.71% |         53.5% | 40.8% | 0.0% |        24 of 43 |
| Healing Touch 8    |    27 |      3 |       0.69 |            3.95% | 3.81% | 1.33% |         33.3% | 36.9% | 0.7% |         9 of 27 |
| Regrowth 9, direct |    79 |     27 |       0.88 |            3.17% | 2.84% | 0.32% |         31.6% | 23.8% | 0.0% |        56 of 79 |

- Healing Touch and Regrowth: the base rolls. D's widest gap over every draw, 4.63% (Healing Touch 10), 5.71% (rank 8)
  and 1.91% (Regrowth), is passed by 89 of the 149 pairs. At a multiplier of 1.00 instead, which gives the healing
  power part a larger share, 72 of them still pass it.
- Healing Touch and Regrowth: C fits the median and the share over 5% on every row. Healing Touch 10 and Regrowth read
  a little wider than C on pairs this far apart, as §By the time between hits finds for other heals; the casts' 2 to 3
  s leave no pairs under 2.5 s.

## Open

- Judgement of Command, Hammer of Wrath, Exorcism and Holy Shock's damage read wider than A across targets (sd/A
  1.10, 1.09, 1.01 and 1.13; 6,107, 3,067, 2,118 and 6,051 pairs), while Holy Wrath reads B or C. Judgement of Command's
  hits at one spell power and damage buff set on one target split into a main group up to 1.19 times the lowest hit,
  about twice its stated width, and a group at 1.6 to 2.0 times it, as the doubling on a stunned target would give. The rest is
  not found. The sim rolls the stated width.

- Scorch 7 (k0 1.51 [1.40, 1.61] under 2.5 s) and Healing Wave (1.74 [1.64, 1.83]) read wider than C. No fire talent
  separates Scorch's extra spread. Nearly every shaman runs Healing Way, whose stacks on the target the logs here do not
  show. The sim rolls the stated width.
- Lightning Bolt 10 and Starfire 6 read a little narrower than C under 2.5 s (k0 0.87 and 0.92) and at C further apart.
- Frostfire Bolt, Fireball's highest rank, Holy Fire and Soul Fire have too few pairs under 2.5 s apart to tell their
  width from the drift.
- What drifts between a character's hits further apart is not found.
- C's spread sits about 12% below Fire Blast's in the mage's log.
- Healing Touch and Regrowth in one druid's own logs (EV-0274's sources): the non-crits put 3 heals just past the base's
  range plus the healing power part, against 9.8 under C. §Heals and the raid count read C.
- Instant Poison's attack power share is about 14 of its 120 points, too little for a pair test to tell its roll; the
  sim keeps one roll of the whole hit.
