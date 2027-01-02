# EV-0355: What is made of a hit's damage loses the health the target's level adds

- Claim: a copy, a burn or bleed, a shield and a leech's heal made of a hit on a raid creature above level 60 are lower
  than the hit's damage says by a level 60 creature's health over one of the target's level (0.971 at level 61, 0.943
  at 62, 0.916 at 63), while Vampiric Embrace heals its full share.
- Sources: Warcraft Logs (forever.warcraftlogs.com, the raid zones), every fight of the 37 reports under Reports, from
  the damage and heal events of 236 players in them
- Game build: 1.60.1.71619 by report date; the hotfix each player ran is not recorded
- Date: 2026-12-22 to 2026-12-30
- Pull request: #1881

## Method

Take the creature's level from the damage event. Pair each payout with the one hit it is made of:

- A heal: the player's one damage event on a creature within 50 ms, of the same spell.
- A copy: the player's one other hit on another target in the 60 ms before it. For Blade Flurry, take the first
  target's armor out of the hit and put the second's in.
- An Ignite tick: half of 40% of the crit, on a target with no burn of the mage's.
- A Lacerating Strikes tick: a seventh of 40% of the Mongoose Bite before it, on a target with no bleed of the hunter's.
- Seal of Fury's shield: the seal's hit within 60 ms before the shield's buff event, which logs its size.

Leave out hits and payouts with a resist, an absorb, a block or an overkill. The share is the payout over its source
times the spell's own share (15% for Bane of Havoc, 125% for Touch of the Grave, 20% for Vampiric Embrace). Read a
copy's and a tick's payout before the damage its own target takes more or less (unmitigatedAmount). The 192 players
whose talents the reports state are all level 60.

## Numbers

The median share, with the pairs in brackets. The factor row is health at level 60 over health at the level, from
ExpectedStat in the game files. The last columns are Onyxian Whelps, whose factor starts from level 53. The Vampiric
Embrace row takes the priests who heal 20%.

| Payout                  | Players | Level 60    | Level 61      | Level 62      | Level 63       | Whelp, 56   | Whelp, 57   |
| ----------------------- | ------- | ----------- | ------------- | ------------- | -------------- | ----------- | ----------- |
| Factor                  |         | 1.000       | 0.971         | 0.943         | 0.916          | 0.883       | 0.849       |
| Ignite tick             | 31      | 1.000 (241) | 0.958 (1,310) | 0.943 (597)   | 0.916 (2,427)  | 0.883 (24)  | 0.850 (29)  |
| Lacerating Strikes tick | 17      | 1.017 (19)  | 0.904 (337)   | 0.957 (203)   | 0.924 (945)    | 0.885 (15)  | 0.891 (10)  |
| Blade Flurry copy       | 15      | 1.000 (49)  | 0.967 (778)   | 0.931 (189)   | 0.913 (341)    | 0.884 (111) | 0.846 (50)  |
| Bane of Havoc copy      | 8       | 1.000 (116) | 0.918 (583)   | 0.941 (358)   | 0.914 (871)    | -           | -           |
| Siphon Life heal        | 38      | 1.000 (339) | 0.975 (5,346) | 0.938 (3,291) | 0.912 (23,643) | 0.881 (151) | 0.844 (279) |
| Drain Life heal         | 32      | 0.925 (22)  | 0.974 (95)    | 0.941 (71)    | 0.913 (399)    | -           | 0.845 (9)   |
| Death Coil heal         | 31      | 1.000 (13)  | 0.971 (22)    | 0.942 (25)    | 0.916 (111)    | -           | -           |
| Devouring Plague heal   | 24      | 1.000 (76)  | 0.972 (1,574) | 0.941 (922)   | 0.915 (5,512)  | -           | -           |
| Touch of the Grave heal | 105     | 0.999 (111) | 0.973 (2,424) | 0.942 (1,345) | 0.915 (4,113)  | 0.882 (44)  | 0.847 (43)  |
| Demonfork heal          | 8       | 1.000 (340) | 1.000 (464)   | 0.900 (194)   | 0.909 (2,110)  | 0.800 (70)  | 0.800 (124) |
| Blood Siphon heal       | 1       | -           | 1.000 (13)    | -             | 0.893 (94)     | -           | 0.821 (10)  |
| Vampiric Embrace heal   | 14      | 1.000 (69)  | 1.002 (1,146) | 1.000 (1,339) | 1.000 (9,979)  | -           | -           |

- Sweeping Strikes' copy: the same factor, counted in EV-0182.
- Seal of Fury's shield (21 paladins): the seal's hit times the factor, rounded down. That holds for 6,105 of 6,106
  shields at level 63 and 1,721 of 1,723 at 62. At level 61, 4,211 of 4,217 are within 1. At level 60 the shield is
  the hit (329 of 330).
- The level is that of the target the hit landed on. Copies of a hit on a level 63 creature that land on a level 60 one
  read 0.914 (EV-0182).
- Direct hits have no such factor (EV-0182).
- Demonfork and Blood Siphon heal 8 to 28 a tick, and the heal rounds down, so their medians move in steps. All 108
  Blood Siphon heals on which the factor takes 2 or more sit within 1 of it.
- Level 61: a payout that lands on a level 61 creature logs an unmitigatedAmount up to 2 below what the factor gives. So
  small ticks and copies read under it: Lacerating Strikes 7%, Bane of Havoc 5% and Ignite 1%. Where the amount is 2
  above the unmitigatedAmount, the amount is the source times the share and the factor, rounded down. That holds for all
  116 Lacerating Strikes ticks and 289 of 295 Bane of Havoc copies. A leech there heals 1 more than that (Siphon Life,
  5,212 of 5,346). What takes or adds the 1 or 2 is open.
- Council of Thorns: many heals in this fight are 15% lower, Vampiric Embrace's too (0.17 in place of 0.20). So this
  is a healing reduction on the player. It splits Drain Life at level 60 into 11 heals at 0.85 and 11 at 1.00.
- The Drain Life row holds Skullflame Shield's leech (18817, 52 heals) with the warlock's.
- The factor runs both ways from its base level. In Alterac Valley, creatures of level 55 read 1.23 (56 heals) and of
  level 59 1.03 (15 heals), against 1.21 and 1.03 from base 60. The sim has no target below level 60 and takes 1 there.
- Upper Blackrock Spire, a dungeon one of the reports holds, has base 53: 0.782 at level 59 (15 heals), 0.737 at 61 (7)
  and 0.719 at 62 (11). The table's level 61 and 62 columns hold those last 18.
- Skullforge Brand (17484) states its heal apart from its damage and is no payout.
- Death Mark's payout and Eye for an Eye were not counted here. EV-0192 finds Death Mark's payout exact in Upper
  Blackrock Spire, where the leeches here read 0.78 at level 59.
- In a dungeon the factor starts from the dungeon's level in place of 60 (EV-0022, on Seal of Fury's shield).

## What the payout's own target does to it

Compare a copy's or a tick's amount with its unmitigatedAmount while an aura is on its target:

- Ignite, reductions: 0.954 under Savage Guidance (5% less damage taken, 127 ticks) and 0.25 under Barkskin (75% less,
  58 ticks). The crit's damage holds the reduction already, so it counts twice.
- Ignite, increases: 1.000 on the 1,254 ticks with a normal fire hit on the same target within 3 s that reads 1.10 or
  more, from Curse of the Elements and Fire Vulnerability. The ticks under Stun (25% more) and Dreamless Waking (100%
  more) read none of it either (11 ticks).
- Bane of Havoc: 1.000 on 330 copies where the warlock's own hits read 1.10, and 0.963 under Savage Guidance (212
  copies of one warlock).
- Blade Flurry: 0.952 under Savage Guidance (35 copies of one rogue).
- Lacerating Strikes: 1.000 under Savage Guidance (85 ticks) and Barkskin (19 ticks), crits left out.

No enemy in the sim takes less damage from every school, so the sim leaves these reductions out.

## Reports

17LWYJmQqBdNzpRT, 17XB4JPnGQ8vAtpa, 1CZp8JBYmdvygL2Q, 1DTbmK7NXYxyPkWh, 1w9nfLT6gtbmk3YB, 2GVPK8JxcNHnrmZ6,
2x8QatV9MPbwn3GL, 38kpB4WMQbPZmL7F, 3cdPXGnAmrta9kCW, 3m2aQVYL79xtrRNG, 4HNwdJAf2BPxh7qt, 6V7hYrgxM9XWDG2y,
6XbTAcqJW23YD7RC, 6nCWgN8b9kFa1pTv, 78WBJzgthKkmRyTY, 7bxkGLXZrW2Kwc3N, 81JTHjNgzhPwKYGa, 9dhPzp3brXYRmktn,
ANpGfaCgTvD2K7mM, GMz1Z4mTAvr8Hq7R, K9jpcZ8qwLamxWNr, MWpRBGtNcajnVDJH, NW8KYfPQ1mvjAw3R, RV3NfGjAzdH71apJ,
VZatx2Q34rCjLwbW, a8GBkjHp1WhVydTx, bxL29NngBJXptTjC, f8dqNDnkAab6TQzY, fX3tRvgAGydambD4, fqwgKJQ1cn69dZLy,
gP3QvWtRDfz8wHVG, h4JC2RFwZK8dkXQB, kgJvXHKPZBzT3YxA, pmX79yq28x4v1rNt, q4N7LyWhrPT6k2cf, xRtYHgwKAJyWGdaq,
yjkPhLHBWgD7NAQ1.
