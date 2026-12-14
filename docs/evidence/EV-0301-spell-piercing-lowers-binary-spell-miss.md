# EV-0301: Spell Piercing lowers the miss chance of binary spells

- Claim: each point of Spell Piercing beyond the target's resistance takes 1% of the level-based miss off a binary
  spell's hit roll for every caster class measured, and piercing leaves the miss of a spell that is not binary at the
  level-based miss less hit.
- Sources: the casters' own damage events in the Warcraft Logs reports of Forever's raids (Onyxia's Lair, Hyjal Summit,
  Barrow Deeps; 439 reports), and the dungeon rolls of the spell miss study (`forever-spell-miss-1124`). The scripts are
  `pen_fit.py`, `fit_models.py`, `level_fit.py` and `level_shape.py` in `requests/forever-raid-mage-hit-1214` in the log
  parser's folder.
- Game build: not recorded. The raid reports run from 2026-12-10 00:25 to 2026-12-14 04:07 UTC; the dungeon rolls come
  from reports collected up to 2026-12-14.
- Date: the raid reports 2026-12-10 to 2026-12-14, the dungeon rolls up to 2026-12-14
- Pull request: #1577

## Method

Take every caster with 51 talent points in the fight's combatantinfo. Count each non-tick damage event of the caster's
own class spells as one roll. A MISS (hitType 0) is a miss, a RESIST (14) and every landed outcome are not, and IMMUNE
(10) leaves the roll out. Take hit from the gear, aura 55 buffs while up (Eye of the Beast) and the hit talents.

Take penetration as the sum of the gear's Spell Piercing (stat 12, shirt and tabard left out) and Arcane Subtlety. Count
Arcane Subtlety as 8 at 1/2 and 15 at 2/2, from its resistance curve. The talent's 30 is threat and does not count. Enchants, random suffixes and items
that pierce one school only are not counted. In the dungeon rolls, a caster's penetration is the one seen most often
under that name.

Call a spell binary by the sim's rule (EV-0142). Leave out casters the sim says never miss, those within 0.5% of the
level-based miss. Fit the extra hit by binomial likelihood of `max(0, base miss − hit − extra)` over every
(penetration, hit) cell. Leave out Gyth (10339) in the dungeons, whose resistance gives binary spells full resists.
Leave out shamans: their single-effect spells already miss less than the sim says.

## Raid bosses (level 63, base miss 17%)

Mages, 763 casters, 113,992 binary rolls (Frostbolt, Cone of Cold, Ice Lance, Arcane Wrath and their ranks) and
412,829 single-effect rolls as the control.

| Penetration | Mean | Binary rolls | Extra hit [95%]   | 0.17% × penetration | Single-effect rolls | Extra hit [95%]      |
| ----------- | ---: | -----------: | ----------------- | ------------------: | ------------------: | -------------------- |
| 0–3         |  1.4 |        2,723 | 1.25 [0.5, 1.85]  |                0.24 |               2,302 | −0.45 [−1.3, 0.35]   |
| 4–7         |  6.1 |        4,784 | 0.9 [0.55, 1.45]  |                1.03 |               3,151 | −0.3 [−1.05, 0.25]   |
| 8–11        |  9.3 |        3,838 | 1.85 [1.15, 2.4]  |                1.58 |               4,175 | −1.3 [−1.8, −1.1]    |
| 12–15       | 14.2 |        6,663 | 3.25 [3.0, 3.45]  |                2.41 |               9,645 | −0.15 [−0.45, −0.05] |
| 16–19       | 18.1 |       12,616 | 3.15 [2.9, 3.4]   |                3.08 |              49,082 | 0.0 [−0.05, 0.05]    |
| 20–23       | 21.6 |       24,909 | 3.8 [3.7, 3.85]   |                3.68 |             113,168 | −0.05 [−0.1, 0.15]   |
| 24–27       | 24.9 |       32,068 | 4.25 [4.15, 4.35] |                4.23 |             123,509 | −0.1 [−0.25, 0.0]    |
| 28–31       | 28.7 |       19,953 | 5.0 [4.95, 5.05]  |                4.89 |              82,572 | 0.15 [0.05, 0.3]     |
| 32–38       | 33.0 |        6,438 | 4.7 [4.55, 4.8]   |                5.62 |              25,225 | −0.25 [−0.4, −0.1]   |

Formulas for the mages' binary extra hit, by log-likelihood over every cell:

| Extra hit                                | Fitted         | Log-likelihood |
| ---------------------------------------- | -------------- | -------------: |
| k × min(penetration, cap)                | 0.172%, cap 28 |       −10651.5 |
| k × penetration                          | 0.174%         |       −10661.6 |
| 83% × penetration / (penetration + 499)  |                |       −10716.1 |
| 100% × penetration / (penetration + 499) |                |       −10774.6 |
| none                                     |                |       −13003.9 |

- Warlocks and priests, gear penetration only (mean 3.5): 19,868 binary rolls (Immolate, Shadow Word: Death,
  Incinerate) fit 0.160% per point. Their 70,687 single-effect rolls fit 0.010%.
- Warlocks and priests at 8 to 30 penetration: binary spells miss 6.02%, against 8.15% from the level-based miss less
  hit alone.
- The cap fit moves with the value assumed for Arcane Subtlety, about 13 above it at 10, 15, 20, 25 and 30. The logs fit
  15 best. The cap is likely uncounted penetration, so the sim takes none.
- 83% × penetration / (penetration + 499), the sim's binary hit with a negative average resist kept, fits 54 points
  worse than the straight line.

## Target level (dungeons)

Mages, binary rolls only, a free slope per level against shapes fitted to all four levels at once. A creature's level
comes from 311 local combat logs. The level 63 rolls are Lord Valthalak's alone, so they share no roll with the raid
bosses.

| Level | Base miss | Binary rolls | Mean penetration | Free slope (% hit per point) | 1% of base miss per point |
| ----- | --------: | -----------: | ---------------: | ---------------------------: | ------------------------: |
| 60    |        4% |        5,266 |             19.1 |                        0.062 |                     0.040 |
| 61    |        5% |        4,614 |             20.1 |                        0.056 |                     0.050 |
| 62    |        6% |       11,941 |             18.4 |                        0.098 |                     0.060 |
| 63    |       17% |       26,985 |             21.9 |                        0.166 |                     0.170 |

| Shape                                  | Fitted k | Log-likelihood |
| -------------------------------------- | -------: | -------------: |
| k × penetration                        |    0.132 |        −5483.5 |
| k × penetration × base hit / 83%       |    0.118 |        −5515.6 |
| k × penetration × base miss / 17%      |    0.170 |        −5412.0 |
| k × penetration × √(base miss / 17%)   |    0.164 |        −5401.9 |
| a free k per level (3 more parameters) |          |        −5384.9 |

- The base miss shape gives k 0.170 over all four levels. The free slope at level 63 in the dungeons (0.166) and on the
  raid bosses (0.174) both sit at 1% of the base miss per point.
- Level 61 sits on the base miss shape. Levels 60 and 62 run above it, by up to 0.7% of hit at 19 penetration. Casters
  there mostly sit at the hit cap, so the rolls are few.
- The square root shape fits 10 points better than the base miss shape. No game rule is known for it.
- Mages' single-effect spells fit −0.022 to 0.014 per point at every level.
