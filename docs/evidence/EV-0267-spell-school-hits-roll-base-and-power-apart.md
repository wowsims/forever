# EV-0267: Spell-school hits and heals roll their base and their power apart

- Claim: a spell-school hit or a heal whose effect states a variance rolls its base and the spell power or healing
  power it adds independently, which fits better than one roll of the whole amount or a roll of the base alone on
  every row. The base rolls evenly over base points ± |base points| × variance / 2 and rounds to the nearest whole
  number, so an end inside that spread comes up for its share of it, and the per-level gain is added after; shield
  spike damage and energizes roll their amount the same way (§Count of the 2026-10-14 to 2026-12-05 reports). The power
  part rolls by ±variance/2 on most rows and reads wider on six (§Open). An effect with variance 0 does not roll. Ice Lance is the exception whose spell power part does not roll. Oath of Light's flat add to Holy
  Light, Flash of Light and Holy Shock does not roll and takes the caster's healing multiplier; on a lower rank of
  Flash of Light or Holy Light it is clamp((spell level + 32 − caster level) / 20, 0, 1) of the add.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the casters' hits in the end-game dungeon runs of
  EV-0255's reports from 2026-12-01 16:30 to 2026-12-03 04:50 UTC, with each hit's spell power from its own cast; the
  paladins' hits of EV-0266's reports; level 60 paladins' Judgement of Fury hits in the reports from 2026-11-14 to
  2026-12-04, counted in the review of #1423. Combat log of one level 60 mage on 2026-12-05, 14:58 to 20:42 local time.
- Game build: the corpus pairs 1.60.1.71139 by report date, the hotfix push not recorded; the paladins' pairs
  1.60.1.71139 and 1.60.1.71309; the Judgement of Fury floor count 1.60.1.70938 to 1.60.1.71139; the mage's log
  1.60.1.71309
- Date: 2026-11-14 to 2026-12-05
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
healing power, so a heal takes β from its group's mean at a healing multiplier of 1.00. On a β of 0.8 or more, B and
C read alike. The pooled k and ρ, Judgement of Righteousness and Judgement of Fury (EV-0262) come from the first count,
which reads the roll width over the level-60 base, and the other damage rows from the second, which reads it over
BasePoints. The first count's wider base leaves less of each pair's spread to the power part, so it reads the pooled
k at 0.975 with Frostbolt in it, while the second reads Frostbolt's own row at 1.44, mage drift included.

## Damage

| Spell                      |    β |  Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                    |
| -------------------------- | ---: | -----: | ---------: | ----: | ----: | ----: | ------------------------- |
| Searing Pain               | 0.40 |  8,017 |        200 | 0.725 | 1.838 | 1.008 | 1.02 [0.97, 1.07] (2.33)  |
| Wrath                      | 0.45 |  9,269 |        352 | 0.706 | 1.675 | 1.001 | 1.00 [0.96, 1.04] (2.57)  |
| Shadow Bolt                | 0.43 |  3,038 |        334 | 0.754 | 1.735 | 1.054 | 1.18 [1.10, 1.26] (2.51)  |
| Starfire                   | 0.63 |  6,591 |        235 | 0.721 | 1.146 | 0.987 | 0.90 [0.79, 1.02] (4.37)  |
| Lightning Bolt             | 0.65 |  7,152 |        434 | 0.734 | 1.081 | 0.973 | 0.72 [0.55, 0.85] (4.97)  |
| Mind Blast                 | 0.78 |  5,020 |        276 | 0.805 | 1.041 | 1.001 | 1.01 [0.53, 1.48] (8.11)  |
| Frostbolt                  | 0.63 | 23,862 |        463 | 0.760 | 1.248 | 1.060 | 1.44 [1.35, 1.53] (4.40)  |
| Arcane Explosion           | 0.85 | 40,768 |        330 | 0.861 | 1.054 | 1.029 | 2.44 [2.08, 2.88] (11.70) |
| Moonfire, direct           | 0.78 |  1,072 |        215 | 0.767 | 1.132 | 0.996 | 1.00 [0.50, 1.47] (5.47)  |
| Chain Lightning, first     | 0.72 |    851 |         95 | 0.786 | 1.111 | 1.031 | 1.46 [0.93, 1.99] (6.27)  |
| Incinerate                 | 0.47 |  1,545 |         50 | 0.746 | 1.615 | 1.047 | 1.17 [1.05, 1.29] (2.68)  |
| Frostfire Bolt             | 0.52 |    342 |         31 | 0.754 | 1.452 | 1.061 | 1.27 [0.95, 1.65] (3.11)  |
| Smite                      | 0.33 |    167 |         22 | 0.797 | 2.995 | 0.962 | 0.85 [0.35, 1.34] (1.91)  |
| Holy Fire, wide            | 0.32 |    698 |         33 | 0.817 | 1.931 | 1.103 | 1.32 [1.04, 1.62] (2.20)  |
| Soul Fire, wide            | 0.51 |    191 |         38 | 0.748 | 1.490 | 1.063 | 1.27 [0.83, 1.70] (3.08)  |
| Conflagrate, wide          | 0.67 |    398 |         55 | 0.789 | 1.190 | 1.059 | 1.58 [0.74, 2.38] (4.89)  |
| Scorch                     | 0.59 |  1,271 |        112 | 0.857 | 1.489 | 1.205 | 2.32 [1.94, 2.73] (3.83)  |
| Holy Nova                  | 0.89 |  3,449 |         91 | 0.897 | 1.105 | 1.058 | 2.38 [1.41, 3.65] (5.43)  |
| Shadowburn, wide           | 0.66 |    502 |         56 | 0.813 | 1.276 | 1.111 | 2.00 [1.23, 2.59] (4.71)  |
| Shadow Word: Death, wide   | 0.76 |    898 |        122 | 0.928 | 1.235 | 1.178 | 5.27 [4.28, 6.38] (7.75)  |
| Judgement of Righteousness | 0.68 |    371 |         58 | 0.740 | 1.092 | 0.980 | 0.80 [0.34, 1.23] (4.88)  |

Pooled over Searing Pain, Wrath, Shadow Bolt, Starfire, Frostbolt, Lightning Bolt and Mind Blast (62,949 pairs, 1,963
characters), the fit 6 d² / v² − β² = k (1 − β)² + 2 ρ β (1 − β) reads k 0.975 [0.915, 1.039] and ρ 0.028
[−0.003, 0.058]: C is 1 and 0, A 1 and 1. Judgement of Fury reads C with a roll a little narrower than stated
(EV-0262).

Mage hits drift apart with the time between them, every buff fixed and not with mana or health: Frostbolt's sd/C is
1.00 from 0 to 2.5 s and 1.36 from 15 to 30 s, while Wrath and Searing Pain stay flat. That drift lifts Frostbolt and
Scorch above C over 15 s, and Shadowburn (a third of its pairs dropped) and Shadow Word: Death read wide over 60 s. The
corpus has Fire Blast, Pyroblast and Arcane Wrath pairs only 5 s or more apart; there they read like A (Fire Blast
2,087 pairs, 246 characters, sd/A 1.002), but C with a same-gap Frostbolt pair's drift added, run through Fire Blast's
own pairs, reads sd/A 0.99 to 1.03, so those pairs cannot tell C from A.

Variance-0 rows show no roll: Immolate's direct hit 72% of 3,763 pairs within 1 point, Hellfire Effect 98.9% of
152,663, Seal of Fury 98.0% of 43,440, Holy Shield 94.8% of 19,224.

## Heals

| Spell                     |    β | Pairs | Characters |  sd/A |  sd/B |  sd/C | k0 (A)                    |
| ------------------------- | ---: | ----: | ---------: | ----: | ----: | ----: | ------------------------- |
| Chain Heal, first         | 0.47 | 4,841 |        222 | 0.708 | 1.540 | 1.006 | 1.02 [0.95, 1.10] (2.79)  |
| Flash of Light, no Oath   | 0.49 | 5,934 |        169 | 0.716 | 1.352 | 1.013 | 1.06 [1.00, 1.13] (3.30)  |
| Healing Wave              | 0.57 | 1,705 |        162 | 0.784 | 1.442 | 1.113 | 1.66 [1.47, 1.86] (3.62)  |
| Lesser Healing Wave       | 0.75 | 1,978 |        171 | 0.817 | 1.098 | 1.037 | 1.68 [1.15, 2.21] (6.74)  |
| Flash Heal                | 0.72 | 1,878 |        158 | 0.813 | 1.140 | 1.060 | 1.90 [1.38, 2.37] (6.15)  |
| Heal                      | 0.67 | 1,075 |        103 | 0.808 | 1.208 | 1.092 | 2.04 [1.59, 2.44] (5.48)  |
| Lesser Heal               | 0.63 |   703 |         67 | 0.793 | 1.207 | 1.062 | 1.53 [0.88, 2.07] (4.74)  |
| Greater Heal              | 0.72 |   600 |        106 | 0.784 | 1.089 | 1.016 | 1.26 [0.49, 2.19] (6.28)  |
| Holy Light, no Oath       | 0.64 |   116 |         35 | 0.826 | 1.137 | 1.069 | 2.19 [−0.21, 4.61] (6.82) |
| Holy Shock, no Oath, wide | 0.53 |   199 |         46 | 0.761 | 1.295 | 1.053 | 1.32 [0.74, 1.82] (3.71)  |
| Regrowth, direct, wide    | 0.81 | 1,042 |        125 | 0.915 | 1.135 | 1.105 | 5.28 [2.93, 8.22] (9.64)  |
| Healing Touch, wide       | 0.82 |   312 |         25 | 0.815 | 1.078 | 1.033 | 2.40 [−0.41, 4.94] (8.74) |

No heal reads A; Regrowth, over 60 s, sits between C and A. Chain Heal and Flash of Light read C, and Healing Wave
rules out B; on the others B and C read alike. Holy Shock's pairs take its row from before build 71309, whose heal base
that build raised 20%.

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
293 in steps of 5. So the base rolls whole points, 28 ± 2.33 rounding to 26 to 30, and the rest, whose fraction is the 0.6 and which
holds the spell power part, does not roll; under C, 5 or fewer values come up 0.19% of the time.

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
amount rolled once (A), the base and the power part each rolled by ±variance/2 (C), a triangular roll, and the base alone (B).
Rounding the amount instead of flooring it leaves A, C and the triangular roll within 2.0 of these.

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

## Open

- The power part reads wider than ±variance/2 on Shadow Bolt (k0 1.18 [1.10, 1.26]), Incinerate (1.17
  [1.05, 1.29]), Healing Wave (1.66 [1.47, 1.86]), Lesser Healing Wave (1.68 [1.15, 2.21]), Flash Heal (1.90
  [1.38, 2.37]) and Heal (2.04 [1.59, 2.44]), none a mage spell. The sim rolls the stated width.
- Fire Blast's spread sits about 12% below C's in the mage's log.
- Instant Poison's attack power share is about 14 of its 120 points, too little for a pair test to tell its roll; the
  sim keeps one roll of the whole hit.
