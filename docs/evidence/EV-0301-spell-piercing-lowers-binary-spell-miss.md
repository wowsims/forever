# EV-0301: Spell Piercing lowers the miss chance of binary spells

- Claim: each point of Spell Piercing beyond the target's resistance takes 1/6% (0.167%) off a binary spell's miss at
  every target level for mages, warlocks, priests and druids, the piercing under the 1% cut included, and piercing
  leaves the miss of a spell that is not binary at the level-based miss less hit. Shamans' binary spells gain from
  piercing too, at a slope the count cannot pin.
- Sources: the casters' own damage events in the Warcraft Logs reports of Forever's raids (Onyxia's Lair, Hyjal Summit,
  Barrow Deeps; 439 reports). The scripts are `pen_fit.py` and `fit_models.py` in `requests/forever-raid-mage-hit-1214`
  in the log parser's folder.
- Game build: not recorded. The raid reports run from 2026-12-10 00:25 to 2026-12-14 04:07 UTC.
- Date: 2026-12-10 to 2026-12-14
- Pull request: #1577
- Later counts: the target level and the cap, §Count of the 2026-11-20 to 2026-12-14 reports; druids, shamans, the
  1% cut, item procs and resisting targets, §Count of the caster store per fight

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
- Warlocks' binary spells miss more than base miss less hit at zero piercing on the base 6% mobs (2.64% against 1.95).
  The count per fight has too few rolls to confirm or reject it.
    - Count: §Count of the caster store per fight

## Count of the caster store per fight

- Sources: every 51-point caster in the log parser's caster store (`forever-index/pq/events/caster6`), 14,290 raid and
  dungeon reports from 2026-11-30 23:00 to 2026-12-14 04:07 UTC, duplicates left out. The scripts are
  `extract_fights.py`, `analyze.py` and the `dig_*.py` files in `requests/forever-binary-open-1215` in the log parser's
  folder.
- Game build: not recorded.

Take piercing and hit from the combatantinfo of the fight each roll falls in. Count spells on the magic hit table that
are in the sim's spell store, binary by the sim's rule. Leave out Rune of Perfection wearers, spells that land under
80% overall (a DoT-only spell logs its misses as direct hits and its landings as ticks only), and the 60 of 27,747
casters whose single-effect spells miss more than 3.1 standard deviations over their hit. Take NPC levels from the raw
logs, NPCs that spawn at one level only, and leave out NPC-school pairs that partially resist 1% or more of
single-effect damage, except in the resist count. Fit as in §Method on casters with hit under the base; intervals
resample casters. The table leaves out the cells with too few casters under the base: mages at 4% and 5%, warlocks
at 17%, priests and druids outside 6%.

| Class   | Base miss | Casters | Binary rolls | k [95%]              |
| ------- | --------: | ------: | -----------: | -------------------- |
| Mage    |        6% |     225 |        7,817 | 0.153 [0.141, 0.185] |
| Mage    |       17% |     868 |       27,518 | 0.170 [0.166, 0.177] |
| Warlock |        4% |     391 |        5,790 | 0.184 [0.157, 0.250] |
| Warlock |        5% |     493 |        4,500 | 0.173 [0.133, 0.245] |
| Warlock |        6% |   1,116 |       11,413 | 0.199 [0.166, 0.238] |
| Druid   |        6% |     553 |       16,723 | 0.174 [0.155, 0.219] |

Druids' binary rolls are Hurricane's.

- Mages' and warlocks' binary rolls together (priests' Shadow Word: Death adds few under the base), 77,570 from 4,173
  casters at every base, fit 0.165 [0.160, 0.177]. 1/6 fits 6 log-likelihood better than 0.17 here, and the raid boss
  slope of §Count of the 2026-11-20 to 2026-12-14 reports leaves 1/6 just outside. Rolls 0.6% or less from no miss
  under 1/6 miss 12 times of 5,297, against 14.7 with 0.17 and 16.9 with 1/6. The two differ by 0.05% of miss at 15
  piercing, and the sim takes 1/6.
- The 1% cut: up to 5 points of piercing beyond the resistance give a level 60 caster under 1% bonus damage. Binary
  spells at 1 to 5 piercing miss 769 times, against 872 with no extra hit and 780 with 0.17% per point. No extra hit
  below 6 piercing fits 17 log-likelihood worse than none cut off.
- Warlocks at zero piercing on the base 6% mobs: their binary spells miss 2.53% of 1,382 rolls (35 misses) against
  2.28 from base miss less hit (31.5) and about 43 at the excess of §Count of the 2026-11-20 to 2026-12-14 reports.
  Their single-effect spells miss 2.70% of 6,752 against 2.54.
- Shamans: their single-effect spells miss 0.45 points under base miss less hit on the bases 3% to 6% (66,301 rolls)
  and 1.25 under it on raid bosses, so a hit the count does not see. Earth Shock, most of their binary rolls, misses
  about half the level-based miss less hit already at zero piercing. With the 0.45 offset, no extra hit from piercing
  fits 19 log-likelihood worse than the best slope over the 30,517 binary rolls on the bases 3% to 6%, but the slope
  moves with the offset and the filters and is not pinned.
- Binary item procs: only the Ignition proc (1300782) has rolls enough, 2,656 from casters with piercing on most of
  them. It misses 30 times, against 32.2 with no extra hit and 29.5 with 0.17% per point, which tells the two apart by
  less than its noise.
- Piercing within a resistance: Ras Frostwhisper resists 36.9% of single-effect frost damage, about 148 resistance (EV-0352).
  Mages' binary frost spells at 10 piercing or more miss him 20 times of 8,026, against 17.9 with the piercing taken
  off the resistance only and 3.6 with 0.17% of miss off per point as well.
- The other 161 NPC-school pairs that partially resist 1% or more, on rolls picked where 499 × share / (1 − share) tops
  the piercing by 5 or more. EV-0352 puts the resistance lower, at 400 × share, so some of these rolls have less left.
  Count them again with it before relying on them: 2 misses of 17,756 at 10 piercing or more, against 10.7 and 0.9, and 15 of 7,315 at
  1 to 9, against 23.3 and 15.9. Their small shares may come from the target's level rather than a resistance.
