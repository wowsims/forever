# EV-0292: Deathbringer's Shadow Bolt rate

- Claim: Deathbringer (item 17068) casts Shadow Bolt (1305398) at 2 procs per minute, priced on the weapon base speed
  (2.9) of each hit that rolls it, with every bolt outcome a proc, a miss included, observed on 78 wearers of four
  classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com, the raids of zones 3001 to 3003), 144 reports with a wearer from
  2026-11-24 01:00 UTC on, all of them raids, in the EU, the US, Korea and Taiwan; the ten with the most procs are
  Vxqr7Zw8dR9mH6Xk, yp2acd37PCLjkMrB, Aa129f7QwzVWLMHm, K8RQDqC9xwk1yJBT, NGKCtjYMcmBw3xH9, VH3W7m1vxtD69X2K,
  j1yf3FGJTMgAZ2kv, 1jB8QqmLxgwR3fyv, 4v7yA3DrLPhBbjzR and 8LC7cPxDH9B3fbQK
- Game build: 1.60.1.71346 in every report, from 2026-12-10 to 2026-12-14, so every proc is after hotfix push 114916
  (2026-12-09 22:26 UTC); the hotfix each player ran is not recorded
- Date: 2026-12-10 to 2026-12-14
- Pull request: #1573

## Method

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on the axe with these additions:

- Count every Shadow Bolt (1305398) line of the wearer as one proc, whatever its outcome: a hit, a crit, a partial
  resist, a miss or an immune target.
- Split Whirlwind by spell id: 1680 rolls the main hand and 462891 the off hand. About 14% of off-hand lines log 1 to
  4 ms off the main-hand line, so grouping the two hands' hits by millisecond miscounts the rolls.
- In place of the missile rule, leave out only the killed target's procs, from 20 ms before the kill to 50 ms after.
  Leave out a two-roll ability's procs on its own target up to 800 ms after it. Keep the hits. A killing hit's bolt
  logs on the dead target 2 times in 2,221 kills.
- Credit each proc on [-20, 693], the window read at 1,000 ms isolation.

## Rate

| Read                | Wearers |  Procs | Rolling hits | PPM [95%]                      |
| ------------------- | ------: | -----: | -----------: | ------------------------------ |
| All hits (Rate)     |      78 | 20,176 |      210,951 | 1.979 [1.950, 2.008]           |
| Without the paladin |      77 | 19,786 |      207,138 | 1.976 [1.948, 2.005]           |
| Rogues              |      32 |  8,502 |       86,363 | 2.037 [1.998, 2.079]           |
| Warriors            |      37 | 10,039 |      106,487 | 1.951 [1.913, 1.987]           |
| Hunters             |       8 |  1,245 |       14,289 | 1.803 [1.730, 1.894]           |
| The paladin         |       1 |    390 |        3,813 | 2.116 [1.911, 2.337] (Poisson) |

| Lone unit        | Window     | Wearers | Procs | Units | PPM [95%]            |
| ---------------- | ---------- | ------: | ----: | ----: | -------------------- |
| Specials         | [-20, 693] |      74 |   328 | 3,546 | 1.914 [1.747, 2.076] |
| Dual-wield white | [-20, 693] |      71 |   179 | 1,956 | 1.893 [1.615, 2.215] |
| One-hand white   | [-20, 693] |       7 |    19 |   360 | 1.092 [0.472, 1.630] |

## Findings

- Deathbringer: all hits read 1.979 [1.950, 2.008], which rounds to 2.0. The read sits 0.004 over the 1.975 edge.
- Reruns: under other rules the read crosses that edge. The shared script's rules, with Whirlwind's hits grouped by
  millisecond and procs dropped on every target near a kill, read 1.958 [1.927, 1.987] on 76 wearers. With Whirlwind
  grouped and hits dropped with their procs, the read is 1.967 [1.938, 1.996]. With the 800 ms before each kill also
  left out, it is 1.970 [1.941, 1.998].
- Rounding: the rate stays 2.0 because splitting Whirlwind by spell id and allowing for bolts lost to deaths both raise
  the read. The 800 ms before a kill reads 1.26 PPM, so bolts are lost with dying targets.
- Swap drop: before it, the read is 1.969, which rounds to 1.95. The drop takes out 16.1 active minutes, 0.5% of the
  hits, in 2 runs.
- Credit window: Shadow Bolt is a missile. Its median delay after a lone hit is 205 ms. Read off lone hits, the window
  is [-20, 474] at 500 ms isolation and [-20, 693] at 1,000 ms.
- Status: the rate is observed because the window ends past 400 ms. 78 wearers of four classes give it, and the
  interval lies within 2% of the read.
- Lone units: only on the 693 ms window do the specials overlap all hits. On the 474 ms window the specials read 1.78
  to 1.79 and dual-wield white 1.60. On a forced 400 ms window the specials read 1.670 [1.573, 1.761] on 811 procs.
  Those windows cut off the bolt's flight, and 3,391 procs have no rolling hit within 400 ms.
- One-hand white: 19 procs, under the 50 a lone check needs.
- Bolt outcomes: of the wearers' 29,079 Shadow Bolt lines, 1,108 miss, 4 meet an immune target and 18 are partly
  resisted.
- Rogues and warriors: their reads are apart, 2.037 against 1.951. With Whirlwind's hits grouped by millisecond the gap
  was 2.04 against 1.90. The cause is not settled, and the pooled rate follows the class mix.
- Blade Flurry: its 510 lone hits bring no proc where about 48 were due, so it does not explain the class gap.
- Bosses and trash: trash reads 2.00 and bosses 1.95, and the class gap holds in both. Bolts lost to deaths do not
  explain it.
- Hunters: without them the rate reads about 1.99.
- The paladin: one wearer, counted from 2026-11-25 01:15 UTC, reads 2.116 [1.911, 2.337] on 390 procs. That overlaps
  the other classes' 1.976 [1.948, 2.005], so the paladin is in.
- Wearers: 37 warriors in 70 runs, 32 rogues in 60, 8 hunters in 10 and 1 paladin in 4, so 144 runs in 144 reports.
  141 runs hold the axe in the main hand and 3 in the off hand.
