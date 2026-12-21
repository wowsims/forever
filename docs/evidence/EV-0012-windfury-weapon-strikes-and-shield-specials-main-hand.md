# EV-0012: Windfury Weapon hits log as 439440, and Shield Slam and Shield Bash use the main hand's weapon procs

- Claim: each Windfury Weapon hit is logged under 439440, a main-hand ability, and never rolls Flametongue Totem;
  Dreadfrost Saber's equip proc answers only landed main-hand hits that deal damage, Shield Slam and Shield Bash among
  them, at the shares §Dreadfrost Saber (274603) gives.
- Sources: two raw combat logs of Enhancement shamans (2026-10-05 and 2026-10-07); report codes not recorded
- Game build: not recorded
- Date: 2026-10-05 and 2026-10-07
- Pull request: #937
- Later count: Dreadfrost Saber, §Count of the 2026-12-08 to 2026-12-19 reports

## Windfury Weapon hits

A swing that brought two Windfury Weapon hits shows one Flametongue Totem proc. So those hits never roll it. None of 46
Windfury Weapon hits glanced. Flametongue Totem's row hears swings alone. The rank's 16361 casts the hit by script. No
row links it to the imbue. The logs carry no other counts.

## Dreadfrost Saber (274603)

- Count: §Count of the 2026-12-08 to 2026-12-19 reports
- Proc: equip aura 1294939, which casts 1294940 (1 Frost damage) and states a `ProcChance` of 100
- Rule: every landed main-hand hit that deals damage rolls it, white swings, specials and Windfury Totem hits alike. The
  off hand never procs it, and neither does a landing that deals no damage (EV-0195).

The shares leave out the target instances that never take the proc.

- One-hand white swings: 81.6% [74.2, 88.4], 2,289 of 2,805, 9 wearers.
- Windfury Totem hits: 87.8% [82.4, 93.3], 459 of 523, 9 wearers.
- Dual wielders' main-hand white swings: 93.5%, 329 of 352, 2 wearers.
- Sinister Strike: 90.4% [86.1, 95.1], 2,017 of 2,231, 6 rogues.
- Heroic Strike: 86.9% [75.7, 96.6], 266 of 306, 6 warriors.
- Revenge: 83.8% [76.9, 89.2], 622 of 742, 9 warriors.
- Cleave: 80.7% [70.8, 89.3], 1,180 of 1,462, 7 warriors.
- Whirlwind's main-hand hit: 84.6%, 630 of 745, 4 warriors.
- Shield Slam: 87.4%, 90 of 103, 2 warriors.
- Shield Bash: 78.9%, 60 of 76, 9 warriors.
- Dual wielders' off-hand white swings: 5 of 452, 2 wearers.
- Shank, an off-hand hit: 6 of 666, 6 rogues.
- Whirlwind's off-hand hit 462891: 3 of 714, 3 warriors.
- Since: the server hotfix of 2026-12-08, live between 18:33 and 21:07 UTC. Hbfx1AYqMDLPXCQc, which ends at 17:59 UTC,
  is the last report whose debuff landings proc it. GN3Rr4Lnxv7jm2Fd, which ends at 18:33 UTC, is the last whose off
  hand procs it. 9yLZRf4v3QqN2ckd, from 21:07 UTC, is the first in which neither does.
- Targets that never take it: on some target instances no hit of the wearer procs it, and nothing is logged for it. In
  this count 78 such instances hold 512 of 11,104 main-hand units (4.6%). Every wearer stream from 2026-11-13 to
  2026-12-19, on both sides of the hotfix, gives 444 instances with 3,018 of 47,079 main-hand units (6.4%). The cause
  is open.
- Target instances that never take it, what was checked: the wearer's other procs land on them normally, and misses,
  immunes and resists of 1294940 do log. Wearer level, tanking, the hit's place on the target and class do not explain
  them. They gather on some creatures (Scarlet Defender, Myrmidon), and each such creature also has instances that
  proc.
- Proc spell 1294940: it differs from the procs of other every-hit equip items in two ways. It uses range index 11 (15
  yd), and it has no SpellLevels row. Those procs use 30 or 100 yd and carry one. No count has tested range.

## Count of the 2026-12-08 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3004), the wearer streams on disk of 19 Dreadfrost
  Saber wearers (12 warriors, 6 rogues, 1 hunter), one run each: 9yLZRf4v3QqN2ckd, M61rmCnb9Tg2A8VP, wt2bXxCzRTWKZvJd,
  hQHZtPf6xA2kjBMX, MdDj4vTAbgqfKhW8, nCM9ayqfJmRYhNL7, 3n7v8wjR2Na6hBty, 7gkp49X1PFwJrWAD, ck31F2jX8KfN97Td,
  HTA3DPGJtgmf4z71, 7YXv3wMBznPtDjrd, kBY1zx3M29RN4Zhr, MRvnLhcZHbGDYjAX, GmxnTKM2dg7fwC64, wjGL2kxgHP1c6V9B,
  f9kVPMnW6TGCcY3x, pFYN9tavV3JgP7C1, L4wpH2XMhZW76V3C and nvN3DarWQcLMZHdC
- Game build: 1.60.1.71309 in 2 reports, 71346 in 12, 71427 in 3 and 71542 in 2, by report start, as EV-0136 §Count of
  the 2026-11-05 to 2026-12-19 reports dates them. The reports are other players', so the hotfix each player ran is
  not recorded. Every counted event falls after the 2026-12-08 server hotfix
- Date: 2026-12-08 to 2026-12-19
- Pull request: #1730

Take every wearer stream on disk whose gear shows the Saber. Take a player once when two of their reports start within
2 minutes. Count only events from 2026-12-08 21:00 UTC on.

Take as a unit each landed melee event of the wearer:

- a white swing
- a hit of an ability with melee DefenseType
- the debuff such an ability lands
- a Windfury Totem hit

Count a proc as a 1294940 event of any outcome on the unit's target instance, from 10 ms before the unit to 100 ms
after it. Credit each proc to one unit, the nearest before it. Of two hits in the same millisecond, credit the main-hand
one. Count only active units:

- The wearer procs the Saber on some target within 20 s of the unit.
- No combatantinfo event in the stream shows another main-hand weapon.

Leave out units that overkill their target. Split dual wielders' white swings by hand on the unmitigated amount of
normal hits (Otsu's threshold), in runs where the two groups separate cleanly. Call a target instance a zero-proc
instance when it takes 4 or more active main-hand units and no proc. Leave those instances out of the shares. Give each
share a 95% interval from 2,000 draws over the wearers.

The scripts and results are in `requests/forever-disagree-1220` in the log parser's folder. `dread_units.py` and
`dread_feat.py` build the units, and `dread_period.py` and `dread_summary.py` count them (`dread_period.txt`,
`dread_summary.md`). `dread_hotfix.py` places the hotfix, and `dread_npc.py` lists the zero-proc instances by creature.
