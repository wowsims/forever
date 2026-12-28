# EV-0339: Curse of Stalvan against the class attack power debuffs

- Claim: Curse of Stalvan (Stalvan's Reaper) never lands while Demoralizing Shout or Demoralizing Roar is on the enemy,
  and either one landing removes it within 50 ms. The attack power debuffs of Sul'thraze the Lasher, Howling Hide,
  Frightskull Shaft and Cursed Felblade land beside them and stay.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 26 reports with a wearer of Stalvan's Reaper, which EV-0136
  §Stalvan's Reaper (934) lists with their fights, and the reports the last table counts for six other weapons
- Game build: 1.60.1.70790 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-24 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-20 to 2026-12-23 for Stalvan's Reaper, 2026-11-05 to 2026-12-24 for the other weapons
- Pull request: #1819

Curse of Stalvan (13524) lowers attack power by 40 for 60 s, as an A_MOD_ATTACK_POWER effect in the game files. A
stronger debuff here is one with the same effect and a larger loss.

## Method

1. Take every debuff event from every player on enemies whose spell lowers attack power. Such a spell has an
   A_MOD_ATTACK_POWER effect with a negative amount in the game files.
2. Per enemy (unit and instance), take each debuff as up from its apply or refresh to its remove, for 60 s at most.
3. Count each wearer's landed white swings and melee specials (DefenseType 2), killing blows out, by the strongest such
   debuff on the enemy at the hit.
4. Count the wearer's proc applies and refreshes by the same state.
5. Count each other attack power debuff applied to an enemy that holds the proc's debuff, and whether the proc's debuff
   is removed within 50 ms.
6. Leave out a run whose report has no debuff data, and a run where 2 or fewer procs would be due at 1 PPM.

The hits are those of both hands, so the chance is not the weapon's chance on hit. Compare it between states only. The
ratio in the second table compares the states within each wearer (Mantel-Haenszel).

## Curse of Stalvan

25 wearers, 26 runs:

| Strongest debuff on the enemy |   Hits | Procs | Chance |
| ----------------------------- | -----: | ----: | -----: |
| None                          | 27,020 | 1,509 |  5.58% |
| Demoralizing Shout, -98       |  4,207 |     0 |     0% |
| Demoralizing Roar, -95        |  3,084 |     0 |     0% |
| Demoralizing Shout, -77       |  2,253 |     0 |     0% |
| Demoralizing Shout, -49       |    177 |     0 |     0% |
| Touch of Weakness, -85        |      2 |     0 |     0% |

- No landing: 0 procs on 9,723 hits under a stronger debuff, in 18 of the runs. At each wearer's own chance with no
  debuff, about 630 were due.
- Removal: Demoralizing Shout landed 59 times and Demoralizing Roar 29 times on an enemy that held the curse. The curse
  left within 50 ms all 88 times.
- Spread between wearers: with the blocked hits left in, the rate runs from 0.66 to 2.30 PPM by run. In the six lowest
  runs, 46% to 91% of the hits were blocked.
- Touch of Weakness: 2 hits are too few to read.
- Not seen: a weaker attack power debuff, and Hex of Weakness or Demoralizing Screech.

## Other weapons' attack power debuffs

The same count on six weapons. The ratio is the chance under a stronger debuff over the chance with none:

| Weapon (debuff, attack power)             | Nothing else         | Stronger debuff      | Ratio | Wearers / reports |
| ----------------------------------------- | -------------------- | -------------------- | ----: | ----------------- |
| Sul'thraze the Lasher (1294430, -180)     | 1,044/17,553 (5.95%) | 669/11,393 (5.87%)   |  0.99 | 16 / 16           |
| Howling Hide (Howler's Cry 1315767, -60)  | 1,539/34,861 (4.41%) | 1,214/32,656 (3.72%) |  0.80 | 27 / 34           |
| Frightskull Shaft (18633, -92)            | 7,413/48,048 (15.4%) | 4,522/27,580 (16.4%) |  1.11 | 40 / 45           |
| Cursed Felblade (Cripple 18381, -24)      | 2,839/43,575 (6.52%) | 899/14,474 (6.21%)   |  0.94 | 35 / 35           |
| Sword of Decay (Decayed Power 13528, -84) | 162/4,992 (3.25%)    | 3/415 (0.72%)        |  0.41 | 10 / 10           |
| Howling Blade (13490, -30)                | 75/5,462 (1.37%)     | 24/2,412 (1.00%)     |  1.32 | 5 / 5             |

- Sul'thraze the Lasher, Howling Hide, Frightskull Shaft and Cursed Felblade: their debuffs land under a stronger one.
  When another attack power debuff landed on an enemy that held theirs, theirs stayed 2,169 of 2,172 times.
- Sword of Decay: too thin to call, at 3 procs under a stronger debuff where about 7 were due.
- Howling Blade: too thin to call, at 24 procs under a stronger debuff. 365 of those hits were under Curse of Stalvan.
- Open: why Curse of Stalvan differs from the other weapons' debuffs is not known.

The script is `blocked.py` in `requests/forever-stalvan-1225` in the log parser's folder. Run it with an item id and the
debuff's spell id. `out_<item>.txt` holds each other weapon's output.
