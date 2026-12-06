# EV-0245: Health per Stamina for players and pets, and the base health a health cost reads

- Claim: a level 60 player's maximum health is the class base health plus 1 for each of the first 20 Stamina points
  and 15 for each point after; a hunter's or warlock's pet has the same maximum health at the same owner Stamina
  before and after the change to 15; and a cost stated as a share of base health (Bloodrage's 20%) reads the class
  base health alone, with no Stamina's health in it.
- Sources: 206 reports of the Warcraft Logs index, with 28 warriors' own events in 26 of them; examples
  rcWnM14fBCVRgxYm (warrior 5), vp93GB14gVYJNQax (warrior 1), 1wKfP9nDaWBj7yGM and gHDJCKbvYdGnhLyN (one hunter pet),
  xfPYDpTkC397bZnH (succubus), Lcr8kwGRqZVfYhnK (imp). Scripts and outputs are in the research folder's
  `forever-logs/requests/forever-stamina15-1202/` (`players.py`, `fit.py`, `switch.py`, `pets.py`, `pets_summary.py`,
  `bloodrage.py`).
- Game build: 1.60.1.71139; the server changed the health per Stamina on 2026-12-01 at about 21:40 UTC, which running
  sessions took without a relog
- Date: 2026-11-29 to 2026-12-01
- Pull request: #1342

## Players

Each player's maximum health is read from its first own cast with resources within 15 s of the report's first
CombatantInfo. The Stamina is the one that CombatantInfo logs. A player is counted once per report, so a character in two
reports counts twice. Only level 60 players count (talent points plus 9), and Warchief's Blessing's 300 health comes
off where the player has it. The health per Stamina point beyond the first 20 is
k = (maximum health − class base health − 20) / (Stamina − 20). The class base health is the one the sim's
`ClassBaseStats` holds. A player counts as exactly at a rate when k is within 0.05 of it. The rest fit neither rate. The
count after the change takes 59 reports from 21:59 to 23:22 UTC on 2026-12-01, Stamina 91 to 480 among the players at
exactly 15:

| Class   | Players | k = 15 | k = 10 |
| ------- | ------: | -----: | -----: |
| Warrior |      40 |     28 |      0 |
| Paladin |      45 |     35 |      0 |
| Hunter  |      35 |     16 |      0 |
| Rogue   |      30 |     26 |      0 |
| Priest  |      37 |     31 |      0 |
| Shaman  |      36 |     20 |      0 |
| Mage    |      19 |     14 |      0 |
| Warlock |      25 |     18 |      0 |
| Druid   |      35 |     11 |      0 |
| All     |     302 |    199 |      0 |

A line fitted per class through the players within 0.25 of 15 has the intercept class base + 20 − 300 in every class.
So the first 20 points give 1 each.

The change is dated by the same count over 51 reports from 2026-11-29 23:44 to 2026-12-01 21:16 UTC, before it. That
count finds 210 of 297 players at exactly 10 and none at 15, in every class. Players whose first CombatantInfo falls
between 21:20 and 21:59 UTC on 2026-12-01 are left out of both counts. Counted by hour over every report with druids
left out, no player has k above 12.5 up to the 20:00 UTC hour on 2026-12-01. That hour holds 49 players. In
the 21:00 hour 38 of 64 players have k above 12.5, and in the 22:00 hour 222 of 223 do. In rcWnM14fBCVRgxYm the
warrior's maximum health rises from 7128 to 9638, a gain of 2510, between 21:39:45 and 21:40:30 UTC. No minute is
missing from its events between 21:25 and 21:59 UTC.

## Pets

A pet's maximum health is read from its first own cast with resources, beside its owner's logged Stamina. Pets read
before the change are those up to 21:30 UTC on 2026-12-01, and after it those from 21:55. A succubus is a warlock pet
that casts Lash of Pain. An imp is a warlock pet that casts Firebolt. A hunter pet is a pet with over 1,500 health.

| Pet        | Before: n | Fit before                   | After: n | After against the fit before |
| ---------- | --------: | ---------------------------- | -------: | ---------------------------- |
| Succubus   |        10 | 2020 + 2.302 × owner Stamina |        3 | residuals 0, 0, 0            |
| Imp        |         5 | 1040 + 2.300 × owner Stamina |        4 | residuals 0, 0, 0, 0         |
| Hunter pet |        22 | 4237 − 0.128 × owner Stamina |       19 | median ratio 0.981           |

One hunter pet under one owner reads 4152 maximum health at 20:34 UTC (1wKfP9nDaWBj7yGM) and at 22:49 UTC
(gHDJCKbvYdGnhLyN), at owner Stamina 305 both times.

## Bloodrage's health cost

Bloodrage 2687 costs 20% of base health. A cast logs the warrior's health before the cost. So the cost is the cast's
health less the health on the warrior's next own event with resources within 1 s. Casts before 21:36 UTC on 2026-12-01
count as before and casts from 21:50 as after. The candidates are:

- 20% of the warrior class base health 1689: 337.8.
- 20% of the class base plus the base Stamina's health (109 to 113 Stamina by race):
    - 519.8 to 527.8 at 10 a point.
    - 608.8 to 620.8 at 15.

| Period | Casts | Warriors | Exactly 338 | Of them from full health | 515 to 530 | 605 to 625 |
| ------ | ----: | -------: | ----------: | -----------------------: | ---------: | ---------: |
| Before |   233 |       12 |         131 |                       71 |          2 |          3 |
| After  |   403 |       17 |         239 |                      119 |          3 |          1 |

A drop also holds any other health change before that next event. Reckless Swings, the other cost the sim takes as a
share of base health, was not counted.
