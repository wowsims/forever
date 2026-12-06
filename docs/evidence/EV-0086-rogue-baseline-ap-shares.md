# EV-0086: Rogue attack power shares for Eviscerate, Garrote, Rupture and the poisons

- Claim: each share is its base share, 0.029 of attack power a combo point for Eviscerate, 0.0291 for Garrote, the
  sim's table for Rupture, 0.0089 for each Deadly Poison tick and stack and 0.0100 for Instant Poison, times the raise
  build 1.60.1.71309 gave its spell's base damage: 1.113, 1.185, 1.175, 4/3 and 1.205. Measured on Eviscerate rank 8,
  Garrote, Rupture, Deadly Poison IV and Instant Poison VI; the sim takes the same share and raise for every rank.
- Sources: in-game tests; nothing else recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #140, whose body reads "Includes all talents and spells and default APL"
- Later count: Deadly Poison, §Count of the 2026-11-24 log
- Later count: the raise of every share, §Count of the 2026-12-04 to 2026-12-05 reports
- Later count: the Eviscerate, Garrote, Rupture, Deadly Poison and Instant Poison shares, §Count of the 2026-11-26 to
  2026-12-05 reports
- Later count: the Eviscerate, Garrote, Rupture, Deadly Poison and Instant Poison shares in build 1.60.1.71309,
  §Count of the 2026-12-05 log

The Rupture table is marked as estimated from in-game tests.

## Eviscerate, Garrote and Instant Poison

- Count: §Count of the 2026-12-04 to 2026-12-05 reports
- Count: §Count of the 2026-11-26 to 2026-12-05 reports
- Count: §Count of the 2026-12-05 log

## Rupture

- Count: §Count of the 2026-12-04 to 2026-12-05 reports
- Count: §Count of the 2026-11-26 to 2026-12-05 reports
- Count: §Count of the 2026-12-05 log

## Deadly Poison

- Count: §Count of the 2026-11-24 log
- Count: §Count of the 2026-12-04 to 2026-12-05 reports
- Count: §Count of the 2026-11-26 to 2026-12-05 reports
- Count: §Count of the 2026-12-05 log

## Count of the 2026-11-24 log

- Sources: combat log `WoWCombatLog-112426_191754`, one level 60 rogue, three Scholomance runs
- Game build: 1.60.1.71091; the hotfix push and whether the player relogged after it not recorded
- Date: 2026-11-24 19:17 to 23:25 UTC−5 (2026-11-25 00:17 to 04:25 UTC)
- Pull request: #1219

The talent sets are EV-0192's. The third run's combat set takes Venom and Improved Poisons 4/5, and the others neither.
Each Deadly Poison IV tick (18 a stack in build 1.60.1.71091) is read by its base amount, before crit, with the stacks
from its aura events, outside Venom's buff and leaving out ticks partly resisted, absorbed or killing. The attack power
is the character sheet's: the logged attack power less floor(14 × the main hand's average damage ÷ its normalization
speed), the average holding the sharpening stone's 8 while the stone is on. This log ran on the one-hand speed 2.6: a
stone put on the bare sword raises the logged attack power by 43, and one wearing off lowers it by 43. The offset is 667
for this sword with the stone and 624 without. The per-stack amount is the slope of the ticks over 1 to 5 stacks.

| Part                 | Ticks | Sheet attack power, mean | Per stack | Formula, 18 + 0.0089 × attack power | Read / formula |
| -------------------- | ----- | ------------------------ | --------- | ----------------------------------- | -------------- |
| First run, combat    | 471   | 868                      | 26.09     | 25.73                               | 1.014          |
| Second run, subtlety | 305   | 797                      | 25.38     | 25.09                               | 1.011          |
| Third run, combat    | 58    | 810                      | 25.23     | 25.21                               | 1.001          |
| Third run, subtlety  | 121   | 785                      | 25.74     | 24.99                               | 1.030          |

The two large parts differ by 71 attack power and by 0.71 a stack, where a 0.0089 share a tick gives 0.63 and the same
share spread over the 4 ticks gives 0.16, so the share is per tick and no multiplier sits on top of it. The ticks read
0 to 3% over the formula, whose share comes from §Count of the 2026-11-26 to 2026-12-05 reports; this log alone gives
(26.09 − 18) / 868 = 0.0093 a tick. At one stack the ticks read 1.3 under the formula and at five on it (24.4 against
25.7 and 128.6 against 128.6 in the first run).

## Count of the 2026-12-04 to 2026-12-05 reports

- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 00:09 to 2026-12-05 08:01 UTC, 154 level 60 rogues; 234
  reports hold hits before the switch and these 42 after it: 3tXH8JBbWqx2Fw7p, 4qVRhMFzrgPJ8TCB, 6ftHXR1yFqnP9dMG,
  7Z9tYX1cCGJbB6yD, 7zLWNRMPTmnpVj8v, 8hfXrM6KzAJZgqQD, 9PhX8y6c3fHtMC7W, Av3XyY2ntC7MdDPg, FawhV1XRTm4Jgb7A,
  FdkL6m7rbwfzHRGp, Gf84XZwBD9Y7byNr, GkqFpyv8Kb2wNa6Z, H1gYVyZkKcQ7vtba, HKagX1LC3MbdFYrw, KBnyQzmbDqkcZAN8,
  KdR2CQp7Tcj1LMJh, KvwdHTjmzkcfAP6X, NnHpC1G6MkBmLq7T, QVGXyZ3Jjq9vTzLm, QgNmr798GBkjLRqf, RtPdYLKhcmBHf97G,
  VnZgNTAJCzrqwG3m, WBwYcJLyDbPVkgGQ, WkD9X7dnMTz3ZhKy, XjmatVh1RvJ3g2y6, YGZFV37KtMX9B1Hk, ZB8dwayHkT1CVPhf,
  azp7qcdm9xFhybtP, bjx1GLvgXr4czfyD, bqQPJz2v4CMtw6hy, dkvrchwpKMzCNR9m, f2DA1MZK7Gb3JgRr, gCAaMBxkcqjnmJzX,
  hYAjLkTZNgFtpV21, k9ma2ynXNpPjvQr8, mPKCjbByhkaAt4Wp, p32fnYt9Bcq6PKvh, vbLDFya3r2BCpTwx, wfm8QXdgk24JMxCz,
  wp6NnDj8v2MYQBAg, xFpDQCy8am2AM1kh, yRrNHZVhCb9PQn2A; and combat log `WoWCombatLog-120426_220151`, one level 60
  rogue, Blackrock Spire
- Game build: 1.60.1.71139, and 1.60.1.71309 from 2026-12-05 00:57 UTC, whose values reached each player between
  05:07 and 05:09 UTC; the rogue of
  the combat log took them on entering the instance again at 05:08 UTC, with no relog
- Date: 2026-12-04 to 2026-12-05; the combat log 2026-12-04 22:01 to 2026-12-05 00:43 UTC−5 (03:01 to 05:43 UTC)
- Pull request: #1415

The reports compare each rogue with themselves before and after the switch, at the same talent ranks. Each session (one
rogue's hits in a report with no 4-minute gap) is marked old or new by its own values, not by the clock, and the hits
from 05:06 to 05:12 UTC are left out. Only non-crit hits of rank 8 Eviscerate at 5 combo points, Garrote rank 6,
Rupture rank 6 at 5 combo points, Deadly Poison IV a stack and Instant Poison VI count, taken before armor, with no
partial resist, at level 60. The attack power is the sheet's: the logged attack power less floor(14 × the main hand's
average damage ÷ its normalization speed), the average holding the flat damage of the weapon's enchants and stone in the
rogue's combatant info, on the dagger speed 1.7 and the one-hand speed 2.4. Every stone step in the reports reads those
speeds (46 or 47 on a one-hand weapon, 65 or 66 on a dagger), save one rogue's at 03:03 UTC on 2026-12-04 (43, the
speed 2.6), whose hits up to 03:20 UTC take that speed; that rogue has no hits after the switch. After the switch some
rogues' Eviscerate kept Aggression's old 15% until a gap in their log, and those sessions count as they are; sessions
with the new 30% are divided by 1.30 / 1.15, since Aggression and Coup de Grace multiply.

The combat log reads each hit's amount before armor and crit, divided by the talents that multiply it (Coup de Grace,
Opportunity and Serrated Blades), at the attack power of the rogue's last cast: a
straight line for Rupture at each combo point count, Garrote and Instant Poison, read at 1750 logged attack power, and
Eviscerate's mean, at a mean of 1739 logged attack power before and 1754 after. The weapon's part of the logged attack
power holds across the switch: the stone put on at 04:04 UTC raises it by 47, the one-hand speed 2.4, and the logged
attack power less the combatant info's strength and agility reads 1358 at four snapshots on each side.

If only the base had risen and the share had stayed, each ratio would read the "share kept" column. For the reports it
puts the sim's base share on both bases; for the combat log it puts the attack power part read before the switch on the
new base: (new base + old part) / (old base + old part).

| Spell, reports                     | Rogues | After / before, 95% range | Share kept | Base raise |
| ---------------------------------- | ------ | ------------------------- | ---------- | ---------- |
| Eviscerate                         | 16     | 1.116, 1.105 to 1.127     | 1.100      | 1.113      |
| Eviscerate, Aggression's new value | 8      | 1.118, 1.110 to 1.130     | 1.094      | 1.113      |
| Instant Poison                     | 39     | 1.203, 1.196 to 1.209     | 1.184      | 1.205      |
| Deadly Poison, a stack             | 25     | 1.335, 1.313 to 1.357     | 1.228      | 4/3        |
| Garrote                            | 18     | 1.191, 1.174 to 1.209     | 1.139      | 1.185      |
| Rupture, 5 combo points            | 3      | 1.136, 1.074 to 1.175     | 1.116      | 1.175      |

| Spell, combat log          | Hits before / after | After / before | Share kept | Base raise |
| -------------------------- | ------------------- | -------------- | ---------- | ---------- |
| Eviscerate, 5 combo points | 71 / 32             | 1.112          | 1.095      | 1.113      |
| Instant Poison             | 737 / 208           | 1.209          | 1.185      | 1.205      |
| Garrote                    | 885 / 430           | 1.187          | 1.140      | 1.185      |
| Rupture, 3 combo points    | 44 / 65 casts       | 1.173          | 1.107      | 1.174      |
| Rupture, 4 combo points    | 57 / 17 casts       | 1.175          | 1.113      | 1.174      |
| Rupture, 5 combo points    | 33 / 11 casts       | 1.174          | 1.115      | 1.175      |

Every ratio fits the base raise and none the kept share, save the three rogues of Rupture in the reports, which the
combat log's 227 casts settle. The Rupture ticks above the base, divided by Serrated Blades, read the same from 3 to 5
combo points, 29 to 31 before and 35 to 36 after. The count reads the raise alone, not the base shares.

## Count of the 2026-11-26 to 2026-12-05 reports

- Sources: Warcraft Logs reports of zone 3000 from 2026-11-26 00:42 to 2026-12-05 10:44 UTC, 829 reports read and 808
  with rogue hits, every fight of each rogue; the table counts each fit's rogues, reports and hits; and combat log
  `WoWCombatLog-120426_220151` of §Count of the 2026-12-04 to 2026-12-05 reports
- Game build: 1.60.1.71139, and 1.60.1.71309 from 2026-12-05 00:57 UTC; before and after the switch as the method
  marks each session
- Date: 2026-11-26 to 2026-12-05
- Pull request: #1415, read again in #1431

Only non-crit hits and ticks of level 60 rogues count, read before armor, with no resist, absorb, block or overkill,
against targets of level 55 to 60 and with no aura or hit buff that changes damage done; for Garrote and Rupture the
rogue has not cast Hemorrhage on the target before the hit. The logged amount before armor is the whole number under the
hit's exact amount: on a hit with no modifier the amount dealt reads it or one more, about half each (§Count of the
2026-12-05 log), so each hit is read half a point over it. Eviscerate is rank 8, the only rank in the reports. Hits
from 2026-12-03 12:00 to 2026-12-04 04:30 UTC, while the normalization speeds changed, are left out, and so are a
rogue's hits from their own sharpening or weight stone cast to the next fight's combatant info. The attack power is the
sheet's, as §Count of the 2026-12-04 to 2026-12-05 reports gives it, on the one-hand speed 2.6 and the dagger speed 1.8
up to 2026-12-03 12:00 UTC and 2.4 and 1.7 from 2026-12-04 04:30 UTC; a Garrote, Rupture or poison hit takes it from the
rogue's casts on both sides, each within 8 seconds, when they agree. A session (one rogue's hits in a report with no
4-minute gap) that ends before 2026-12-05 05:00 UTC counts before the switch; a later one is marked by its own values,
and a mixed or unscored session is left out. Each fit holds the base at the game files' value for the rank and build and
fits the share; the free fit takes base and share together, for Eviscerate with an intercept per rogue, weapon and
period and the per-point base free. Eviscerate divides each hit by its talents, which multiply the whole hit, the attack
power part included: Aggression's 30% against its 15%, both with Coup de Grace's 20%, reads a share ratio of 1.007
[0.962, 1.061] (73 and 42 rogues), where Aggression on the base alone would give 0.885, and no Coup de Grace or
Aggression against 20% and 15% reads 0.969 [0.925, 1.033] (5 and 183 rogues), where Coup de Grace on the base alone
would give 1.20. Garrote and the poisons take the hits with no talent on the spell, and the poisons' hits outside
Venom's buff. Rogues with a dagger in both hands read about 155 attack power under the sheet rule, and with a dagger
main hand and a one-hand off hand about 70. With a dagger main hand the log over-reports the rogue's attack power: 23
rogues who swap a one-hand main hand for a dagger read +179 [+109, +247] over the character sheet the combatant info
gives (strength, agility, item and aura attack power), and their spells −68 [−161, −4] under it; daggers with attack
power on the item read +232. Dagger sessions whose logged attack power reads no more over that sheet than the median
one-hand session read as the one-hand rogues do, so the table fits the rogues whose main hand is not a dagger. Ranges
are 95%, bootstrapped over rogues.

| Spell, a combo point or tick | Before the switch, rogues / reports / hits | Share before            | Share after             | Free fit before: base, share; game files' base |
| ---------------------------- | ------------------------------------------ | ----------------------- | ----------------------- | ---------------------------------------------- |
| Eviscerate, a combo point    | 191 / 396 / 30,775                         | 0.0290 [0.0286, 0.0295] | 0.0333 [0.0322, 0.0345] | 96 + 151.3 a point, 0.0287; 96 + 151           |
| Garrote                      | 130 / 248 / 8,743                          | 0.0291 [0.0283, 0.0299] | 0.0345 [0.0337, 0.0351] | 97.2, 0.0234; 92                               |
| Deadly Poison, a stack       | 85 / 176 / 31,320                          | 0.0089 [0.0087, 0.0091] | 0.0119 [0.0117, 0.0122] | 19.6, 0.0072; 18                               |
| Instant Poison               | 150 / 298 / 72,688                         | 0.0100 [0.0098, 0.0103] | 0.0118 [0.0115, 0.0121] | 89.2, 0.0087; 88                               |

The combat log's rogue, with a sword main hand and Coup de Grace but no Aggression, reads Eviscerate at 0.0316
[0.0294, 0.0339] a combo point before the switch (65 non-crit hits, sheet attack power 1026, the logged 1749 less 723)
and 0.0324 [0.0294, 0.0356] after it (21 hits), where 0.029 × 1.113 gives 0.0323. Before the switch its range lies
above the base share. These hits keep every buff, and their ranges are bootstrapped over hits.

After the switch the fits hold 122, 73, 44 and 82 rogues. Each share after holds its share before times the raise
inside its range: 1.148, 1.186, 1.337 and 1.180 against 1.113, 1.185, 4/3 and 1.205. Before the switch Rupture's
shares read 0.0094 [0.0092, 0.0106], 0.0180 [0.0173, 0.0201], 0.0276 [0.0259, 0.0304], 0.0297 [0.0255, 0.0368] and
0.0295 [0.0286, 0.0306] at 1 to 5 combo points, on 15, 16, 14, 9 and 23 rogues, each range holding the table's 0.01,
0.02, 0.03, 0.03 and 0.03.

## Count of the 2026-12-05 log

- Sources: combat log `WoWCombatLog-120526_154628`, one level 60 rogue, five Upper Blackrock Spire runs, two subtlety
  and three combat, with the StatLedger addon's character sheet record of the session
- Game build: 1.60.1.71309, on hotfix push 114715; whether the player relogged after it not recorded
- Date: 2026-12-05 15:46 to 20:06 UTC−5 (2026-12-05 20:46 to 2026-12-06 01:06 UTC)
- Pull request: #1431

The rogue wields a sword in the main hand and an axe in the off hand. The character sheet's attack power is the addon's
record (base plus positive less negative), and in combat the logged attack power less floor(14 × (the main hand's
average + the stone's 8) ÷ 2.4), 723 with the stone and 676 without; the two agree on 76% of the rogue's casts. The
third run is left out: its logged attack power reads about 130 over the sheet and its Deadly Poison ticks do not follow
it. The count takes non-crit hits and ticks with no resist, absorb or block on targets of level 60 and up, each read as
its amount before armor plus half a point, divided by the talents on it (Opportunity's 1.20 on subtlety Garrote,
Serrated Blades' 1.30 on Rupture, Aggression and Coup de Grace on Eviscerate) and taken outside Venom's buff; the base
is held at the game files' value. On hits with no modifier the amount dealt is the amount before armor or one more
(Garrote 28 and 24, Deadly Poison 235 and 317, Instant Poison 369 and 406), so the logged amount before armor is the
whole number under the exact one. Ranges are 95%, bootstrapped over casts for Garrote and Rupture, over application
chains for Deadly Poison and over hits for the rest.

| Spell                                | Hits (casts) | Share                   | Sim                     |
| ------------------------------------ | ------------ | ----------------------- | ----------------------- |
| Garrote, subtlety                    | 307 (81)     | 0.0352 [0.0349, 0.0354] | 0.0291 × 1.185 = 0.0345 |
| Garrote, combat, no talent           | 32 (7)       | 0.0346 [0.0338, 0.0353] | 0.0345                  |
| Rupture, 3 combo points              | 142 (31)     | 0.0351 [0.0348, 0.0355] | 0.03 × 1.175 = 0.0353   |
| Rupture, 4 combo points              | 167 (33)     | 0.0349 [0.0346, 0.0351] | 0.0353                  |
| Rupture, 5 combo points              | 82 (15)      | 0.0350 [0.0346, 0.0354] | 0.0353                  |
| Deadly Poison IV, a tick and a stack | 312 (111)    | 0.0121 [0.0120, 0.0122] | 0.0089 × 4/3 = 0.0119   |
| Instant Poison VI                    | 284          | 0.0116 [0.0107, 0.0126] | 0.0100 × 1.205 = 0.0121 |
| Eviscerate, a combo point            | 135          | 0.0339 [0.0320, 0.0363] | 0.029 × 1.113 = 0.0323  |

Garrote on subtlety and Deadly Poison read 2% over the sim and Rupture at 4 combo points 1% under it, each outside
its range; the other rows hold it. The log has no Rupture at 1 or 2 combo points. Deadly Poison reads the same at 1 to 5 stacks (0.0119 to 0.0121).
Eviscerate's fit takes Zeal's flat damage as a free term.
