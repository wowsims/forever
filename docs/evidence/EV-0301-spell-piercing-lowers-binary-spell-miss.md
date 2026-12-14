# EV-0301: Spell Piercing lowers the miss chance of binary spells

- Claim: each point of Spell Piercing beyond the target's resistance takes 0.17% off a binary spell's miss at every
  target level and for every caster class measured, and piercing leaves the miss of a spell that is not binary at the
  level-based miss less hit.
- Sources: the casters' own damage events in the Warcraft Logs reports of Forever's raids (Onyxia's Lair, Hyjal Summit,
  Barrow Deeps; 439 reports). The scripts are `pen_fit.py` and `fit_models.py` in `requests/forever-raid-mage-hit-1214`
  in the log parser's folder.
- Game build: not recorded. The raid reports run from 2026-12-10 00:25 to 2026-12-14 04:07 UTC.
- Date: 2026-12-10 to 2026-12-14
- Pull request: #1577
- Later count: the target level and the cap, §Count of the 2026-11-20 to 2026-12-14 reports

## Method

Take every caster with 51 talent points in the fight's combatantinfo. Count each non-tick damage event of the caster's
own class spells as one roll. A MISS (hitType 0) is a miss, a RESIST (14) and every landed outcome are not, and IMMUNE
(10) leaves the roll out. Take hit from the gear, aura 55 buffs while up (Eye of the Beast) and the hit talents.

Take penetration as the sum of the gear's Spell Piercing (stat 12, shirt and tabard left out) and Arcane Subtlety. Count
Arcane Subtlety as 8 at 1/2 and 15 at 2/2, from its resistance curve. The talent's 30 is threat and does not count. Enchants, random suffixes and items
that pierce one school only are not counted.

Call a spell binary by the sim's rule (EV-0142). Leave out casters the sim says never miss, those within 0.5% of the
level-based miss. Fit the extra hit by binomial likelihood of `max(0, base miss − hit − extra)` over every
(penetration, hit) cell. Leave out shamans: their single-effect spells already miss less than the sim says.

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
  15 best. The later count shows no cap.
    - Count: §Count of the 2026-11-20 to 2026-12-14 reports
- 83% × penetration / (penetration + 499), the sim's binary hit with a negative average resist kept, fits 54 points
  worse than the straight line.

## Count of the 2026-11-20 to 2026-12-14 reports

- Sources: a second count by hillerstorm with his own scripts, posted on #1577: 31,261 raid reports (2026-12-09 to
  2026-12-14) and 109,883 dungeon reports (2026-11-05 to 2026-12-11), of which the tables use those from 2026-11-20 on.
- Game build: not recorded.

Take casters with 51 talent points and known gear whose every gear snapshot in the report gives the same hit and
piercing. Take piercing from the report itself. Count mages', warlocks' and priests' own class spells. Leave out Rune of
Perfection wearers and damage logged with a buffed player as its source (Retribution Aura, Thorns, Fire Shield). Fit
each mob's base miss on single-effect spells, from casters without Eye of the Beast. The fits land on the sim's table:
4.8 to 5.1 on eight NPCs, 5.9 to 6.1 on eleven and 16.8 to 17.0 on seventeen raid bosses. Count NPCs that spawn at two
levels only for casters whose hit is under the lower level's base. None of these mobs resists the schools counted.

Slope k of `max(0, base miss − k × piercing − hit)` by binomial likelihood, on casters with piercing and hit under the
base. Intervals resample casters.

| Base miss | Casters | Binary rolls | k [95%]              | Single-effect k |
| --------: | ------: | -----------: | -------------------- | --------------: |
|        3% |     783 |        8,013 | 0.158 [0.144, 0.208] |     0.000–0.004 |
|        4% |   1,705 |       22,448 | 0.170 [0.160, 0.180] |     0.000–0.004 |
|        5% |   2,279 |       25,645 | 0.168 [0.160, 0.186] |     0.000–0.004 |
|        6% |   4,534 |       50,268 | 0.178 [0.154, 0.186] |     0.000–0.004 |
|       17% |  44,187 |    5,498,742 | 0.170 [0.168, 0.170] |     0.000–0.004 |

- One slope for every level fits 0.167 (0.172 without Eye of the Beast wearers). 1% of the base miss per point is 447
  log-likelihood behind it, all of it from the bases 3% to 6%.
- Rolls where the flat slope leaves no miss and 1% of the base miss per point leaves 0.3% or more: binary spells miss 0
  of 18,524 at bases 3% to 6%, where that shape expects 202.6. The same casters' single-effect spells miss 1.84%.
- Mages whose hit covers the rule's miss at level 63: binary spells miss 14 of 945,970, against 3.32% for their
  single-effect spells.
- Warlocks 0.164% [0.149, 0.179] and priests 0.156% [0.136, 0.178] per point at level 63, with 0.04% and 0.01% of extra
  hit at zero piercing.
- No cap: at 36 to 39 piercing mages' binary spells miss 1.28% [1.15, 1.41] on raid bosses, against 1.35 from the slope
  and about 2.8 with a cap at 28.
- Taking a caster's piercing as the value seen most often under the name drags
  the base 4% slope to 0.062. 7,508 of 31,527 mages show more than one piercing across their reports.
- Warlocks' binary spells miss more than base miss less hit at zero piercing on the base 6% mobs (2.64% against 1.95),
  which is unexplained.
