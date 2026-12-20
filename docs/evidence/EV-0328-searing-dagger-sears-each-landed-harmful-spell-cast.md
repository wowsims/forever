# EV-0328: Searing Dagger sears once for each landed harmful spell cast

- Claim: Searing Dagger 273003's trigger 1291568 casts Sear 1291570 once at the landing of each harmful spell cast with
  a damage component, once for an area cast, and not for a miss, a resist, a periodic tick, a channel pulse, a wand
  shot or a debuff with no damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com), every wearer stream on disk, 43 runs of 43 players in 43 reports
  listed with their fights under §Reports. The 29 caster runs (21 warlocks, 4 mages, 4 priests) log Sear
- Game build: 1.60.1.71139 to 1.60.1.71346 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them: 71139 in 15 reports, 71309 in 23 and 71346 in 5. The reports are other players', so the hotfix each
  player ran is not recorded
- Date: 2026-12-01 to 2026-12-14
- Pull request: not opened yet

The game files state ProcChance 100, no procs per minute, a 10 ms proc cooldown and the harmful-spell bit alone
(0x10000) as the proc mask. The tooltip reads "Harmful spell casts sear the target".

## Method

Group the wearer's events into units: the events of one ability on one target within 5 ms. Give each Sear to one unit
on its target from 10 ms before to 100 ms after it, once. Take a unit with no Sear first, then cast spells before
Touch of the Grave, then the nearest unit. Leave out the stretches where the stream's last combatantinfo does not list
the dagger. Give each share with a 95% interval that resamples the wearers. Use the Wilson interval for a row under 5
wearers. Count an area cast that hits two or more targets as one landing.

| Landing                                      | Sears / landings | Per landing [95%] | Wearers |
| -------------------------------------------- | ---------------: | ----------------- | ------: |
| Damage over time applied or refreshed        |    3,707 / 3,772 | 0.98 [0.96, 1.00] |      25 |
| Immolate, its hit and its damage over time   |    1,129 / 1,144 | 0.99 [0.98, 0.99] |      23 |
| Direct hit                                   |      981 / 1,069 | 0.92 [0.84, 0.96] |      23 |
| Direct hit of Shadow Bolt alone              |        691 / 727 | 0.95 [0.93, 0.97] |      14 |
| Direct hit of Searing Pain alone             |          15 / 48 | 0.31 [0.20, 0.45] |       4 |
| Area cast on 2 or more targets, per cast     |        359 / 392 | 0.92 [0.88, 0.94] |       4 |
| Arcane Missiles, per missile                 |        587 / 621 | 0.95 [0.92, 0.96] |       4 |
| Missed or resisted cast                      |          2 / 348 | 0.01 [0.00, 0.02] |      23 |
| Debuff with no damage (curses, Hex, Chilled) |          9 / 712 | 0.01 [0.00, 0.02] |      20 |
| Periodic tick                                |       2 / 20,753 | 0.00              |      26 |
| Blizzard or Rain of Fire pulse               |        1 / 2,119 | 0.00              |       6 |
| Wand shot                                    |        0 / 2,678 | 0.00              |      25 |

## Findings

- Searing Dagger: Sear logs at the landing of the spell. It logs 10 to 30 ms after a Shadow Bolt's damage, which is
  300 to 900 ms after its cast. It logs 0 to 30 ms after a damage over time is applied.
- Searing Dagger: a missed or resisted cast almost never procs it.
- Searing Dagger: a damage over time applied or refreshed procs it with no damage event. A debuff with no damage
  almost never does.
- Searing Dagger: an area cast procs it once, however many targets it hits. In 349 of 389 Arcane Explosion and
  Flamestrike casts on 2 to 5 targets, exactly one Sear logs.
- Searing Dagger: two casts that land within 10 ms give two Sears in 113 of 126 such pairs. So the 10 ms cooldown does
  not join two casts.
- Searing Dagger: each Arcane Missiles missile procs it, as a cast of its own.
- Searing Dagger: Searing Pain's direct hits proc it 15 times in 48. Nothing explains the shortfall.

## Reports

YvMQwGfNLdhyPB3x 1-2; JdPzGfF9DY8WKqH3 4; qNVcZGad3kyT7nJr 1,3-9; jya9TVzkCwX74L3x 1-2; QTg4NWJtmKG3wbFf 1,3-7; 3Z8qxRzPcnbdrM9A 1-2; 374rcxFbvy12jCMf 1-2; NgQ9X8wncPYf3rDz 323-331,333-336,338-343,345-348,350-355,357-360,362-367,369-372,374-379,381-384,386-391,393-396,398-403,405-408,410-415,417-420,422-427,429-432,434-439,441-444,446-451,453-456,458-463,465-468,470-475,477-480,482-487,489-493,495-500,502-506,508-514,516-528,530-542,544-556,558-563,566-571,573-578,580-585,587-592,595-600,602-607,609-614,616-621,624-629,631-636,638-643,645-650,652-669; Bdr6tJ2Pf7ZbFpjx 1-6; hjKf7at8p9gy2LcG 1-5; JCQcPqXgan3LBWAM 1-6; ZM24qDh9QKngcC3L 7; tPv7LGMXHJFrBh3T 1-23; P4G8WDYqRAjpQNv6 1-2; HcGMT3zBZQkma6qf 1-11; qWJ3Z1vC4VY7dazX 4; grQBAG9YbyD2qd6z 3-6; BD9vJzyPh2cLj3fV 1-4; bZrdWVTAfkXj2RvQ 1-8; 6HnNzj8Y9krMVJLp 1-2; DKMCPjNp23aQz78m 1-2; wkmtrj623BTPzAyC 2; rW3Y2q1QCz4RNZnf 2-5; b9AGDrhMvZaqVnY3 2-5,7-9; txVbAWv7YaqGmfyj 8; BCdf61g4Lm8T2Hvp 1-2; gGPBCK9RqXV2HQjT 4; Ya6FnHzbJh7vCRX9 1-5; T76y4QDvnAhrpHBb 1-7; 4xzhPwymgKWbt2fj 1-2,4; TXv1ZpMnaQgDyLNk 1-5,7-19; BjGCFWLxNngam7tq 1-3; 6H1wxjRFJknvTPgL 1-35; qnNxmgG4P2K6M8cr 1-2; TQr7G6fDCJMFbvWk 1-2; JzP2YN3KC9Tf8XL7 4-14; zpHGbZ89KrQP3tMJ 18-22; fp1LvdGKraNhXVyY 1; vn3zxrpVT6XR1mDM 1-3; P8XAdK6ZTr3qh2yn 1-2; gXFtBdQfVwxbW1Lm 3-6; ZQpPKLgDYcHnt89y 53-55; dQTRxHpg4qjkJKFD 77-85
