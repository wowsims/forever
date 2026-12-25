# EV-0314: Proc rate, hit table and chain of Buriza-Do Kyanon

- Claim: Buriza-Do Kyanon (item 278957) casts Buriza-Do Spike 1309005 at about 3.0 procs per minute, priced on the
  gun's 3.1 s base speed for each landed shot, each enemy a Multi-Shot hits, each Summon Hawk cast and each Serpent
  Sting landing, and each spike misses as a spell does against the target's level less the wearer's ranged hit, crits
  at the wearer's ranged crit chance for 1.5 times a hit, and strikes up to 3 times, each time on an enemy other than
  the one it struck last.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and the open world), the streams of these
  wearers, in the fights whose CombatantInfo shows the gun or, with no CombatantInfo, the whole report:
    - the report index on 2026-12-17 21:00 UTC: HMvzcmYNTPhtZRfW 55-82; 2GDQyCPLdgWtA1Yj 72-86, 88-95;
      QJyd3CkY9WtrKhz7 60; m8hwrbpKMcg49Jvj 1; akhgGywzCPYv92KX 26; wYkMbn4xX7CKGgJR 99; kQCvaJq2w43tNWZ8 73;
      DdQ3Vm9N8Y4gMcyZ 74
    - the reports in ToxicKevinFerm's review of #1674 (the review runs): PwZMW78fQRV9Ft4q actor 66,
      rHhkR8fpwKYXn2bM actor 14, n96QxjYaMAd47wq2 actor 1, DAcBaYz43jwt8Jmb actor 8, TrwNPBYh82gDyZM9 actor 72,
      yAtB6ZC2zqmdrD1K actor 13
    - vMDCX32w1byP9RdB actor 3, the whole report: Blasted Lands, no CombatantInfo, and 1309005 shows. Most of it is
      one Servant of Grol (7669), a quest NPC that stays at 1 HP.
    - More reports log the same runs a second time and were not counted.
- Game build: 1.60.1.71427 before 2026-12-18 00:58 UTC, 1.60.1.71542 after it. The later build covers
  n96QxjYaMAd47wq2, DAcBaYz43jwt8Jmb, TrwNPBYh82gDyZM9, yAtB6ZC2zqmdrD1K and vMDCX32w1byP9RdB. The reports are
  other players', so the hotfix each player ran is not recorded
- Date: 2026-12-16 21:59 to 2026-12-19 06:11 UTC, by report start
- Pull request: #1674 (the count), #1711 (vMDCX32w1byP9RdB)
- Later count: the rate, the spike's timing and what rolls it besides shots, Serpent Sting and Volley, §Count of the
  2026-12-16 to 2026-12-21 reports

## Method

1. Take the wearer's own events in the fights whose CombatantInfo shows the gun. If a report has no CombatantInfo,
   take the whole report.
2. Count as triggers the landed Auto Shot, Multi-Shot, Arcane Shot, Aimed Shot and Sniper Shot hits and every Serpent
   Sting landing (its applydebuff or refreshdebuff).
3. Join a strike of 1309005 to a chain when it logs at most 300 ms after the chain's last strike.
4. Hit table: split the strikes by the target's level. Damage events fetched with includeResources carry the level, but
   that fetch holds no misses, so take every strike from the stream and give each target the level of its landed hits.

The scripts and results are in `requests/forever-buriza-1217` in the log parser's folder: `rolls.py` and
`kevin_new.py` (what rolls), `levels.py` (step 4) and `ev.py` (chain, crit size). `add_1219.py` repeats the counts of
`ev.py`, `kevin_new.py` and `levels.py` on vMDCX32w1byP9RdB.

## Rate

- Count: §Count of the 2026-12-16 to 2026-12-21 reports

## What rolls

- Serpent Sting rolls it when it lands. Around the 291 landings with no shot on that target within 1.5 s, 41 strikes
  on that target log in the 250 ms before the landing, and 37 in the other eleven 250 ms bins from 1.5 s before to
  1.5 s after it.
- Volley does not roll it. None of 44 Volley casts with no shot within 1.5 s either side has a strike within 1.5 s.

## Hit table

Strikes of 1309005 and the same wearers' shots, by target level, in the 8 runs `levels.py` reads (the six review runs,
2GDQyCPLdgWtA1Yj and HMvzcmYNTPhtZRfW):

| Target level | Spike strikes | Spike misses | Spike crits of landed |  Shots | Shot misses | Shot crits of landed |
| ------------ | ------------: | -----------: | --------------------: | -----: | ----------: | -------------------: |
| 63           |         2,508 |   209 (8.3%) |                 24.2% | 10,722 |   12 (0.1%) |                25.9% |
| 60 to 62     |         3,826 |            0 |                 24.6% |  8,399 |           0 |                25.8% |

- Below level 60: vMDCX32w1byP9RdB's 303 strikes on enemies of level 45 to 54 miss none. Its other 4 strikes hit a
  player twice and a level 60 enemy twice, which was immune.
- Misses: the spell table's level miss, 17% against level 63 and 6% against level 62, less a hunter's 9% ranged hit,
  reads 8% and 0. The ranged table would miss as the shots do.
- Crits: the spike crits about as often as the shots, far above a hunter's spell crit.
- Crit size: a crit deals 1.50 times a hit (mean 94.3 against 63.0, 3,029 hits and 978 crits). The count leaves out
  vMDCX32w1byP9RdB, whose Servant of Grol takes 1 damage from a hit and from most crits.

## Chain

Each proc's strikes in order, grouped at a 300 ms gap, with each enemy named by the order it was first struck:

| Targets in order | Procs |
| ---------------- | ----: |
| A                | 1,925 |
| A, B, C          |   378 |
| A, B, A          |   266 |
| A, B             |   117 |
| A, A             |    47 |
| Longer groups    |    72 |

- One enemy: a proc strikes once. A group of A, A counts as two procs, as a chain never strikes the enemy it struck
  last.
- Two enemies: the chain returns to the first enemy, A, B, A.
- Three or more enemies: the chain strikes three different enemies, A, B, C.
- A, B: a missed return strike logs late and starts a group of its own. Count: §Count of the 2026-12-16 to
  2026-12-21 reports
- Longer groups count as two or more chains.

## Count of the 2026-12-16 to 2026-12-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3005), the reports of the 2026-12-21 12:16
  UTC sweep whose gear snapshots show a wearer of the gun; 95 reports, of 113 with 18 that log the same runs a second
  time
- Game build: 1.60.1.71427 and 1.60.1.71542 from 2026-12-18 00:58 UTC, by each report's start. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: 2026-12-16 21:59 to 2026-12-21 06:49 UTC, by report start and end
- Pull request: #1755

Run the sweep analyzer, `analyze.py` version 29, on the gun. Count each run's events in these steps:

1. Take the wearer's own events in the stretches whose gear snapshots show the gun.
2. Count as rolling hits the landed Auto Shots and shots and every Serpent Sting landing. A Multi-Shot counts once for
   each enemy it hits. Leave out Volley and the abilities this section's §What rolls names.
3. Move each missed strike of 1309005 earlier by the median landed delay less the median miss delay, from isolated
   rolling hits.
4. Join a strike to a chain when it logs at most the jump gap after the chain's last strike. Read the gap off the
   strikes. Count each chain as one proc.
5. All hits: divide the chains by the rolling hits, priced on the 3.1 s base speed.
6. Lone Auto Shots: take the Auto Shots with no other rolling hit within 300 ms. Count those with a chain start from
   115 ms before the shot to 100 ms after it.
7. Specials: count the lone shots and Serpent Sting landings in the same window.

Count the single-enemy stretches on the same streams as version 28 extracted them, with its chains
(`../2026-12-21-v28-chain/278957.pkl`):

1. Keep the rolling hits whose wearer's own events, from 3 s before to 3 s after, all land on one enemy.
2. Count the chains whose first strike falls in those stretches and lands on that enemy.

The scripts and results are in `requests/forever-sweep-auto/runs/2026-12-21-v29-buriza` in the log parser's folder:

- `abx.py` extracts the runs again (`x278957.pkl`). `final.py` runs version 29 on them and writes `v29.278957.json`.
  Its `runs_detail` lists each run's report, actor and fights, and marks the runs left out.
- `probe1.py` counts the single-enemy stretches, and `probe6.py` splits their chains by the first strike's enemy.
- `probe2.py` counts Multi-Shot, `probe5.py` Summon Hawk and Volley, and `probe3.py` the other abilities.

### Rate

| Count                          |  Procs | Rolling hits | PPM               |
| ------------------------------ | -----: | -----------: | ----------------- |
| All hits                       | 18,717 |      115,689 | 3.13 [3.09, 3.17] |
| Lone Auto Shots                |  5,784 |       36,452 | 3.07 [3.00, 3.14] |
| Specials                       |  3,622 |       23,870 | 2.94 [2.84, 3.03] |
| Single-enemy stretches, chains | 12,781 |       82,444 | 3.00 [2.95, 3.05] |

- Wearers: 83 give all hits and the specials, 82 the lone Auto Shots.
- Rate: observed. Every wearer with a counted hit is a hunter. Two warriors and a rogue wear the gun with no counted
  hit. The owner keeps 3.0 (2026-12-21).
- Lone Auto Shots: the rate agrees with all hits.
- Specials: Serpent Sting reads 2.98 [2.85, 3.11] (1,535 procs), Arcane Shot 2.92 [2.75, 3.07] (1,269), Aimed Shot
  2.86 [2.67, 3.06] (674) and Multi-Shot 2.97 [2.56, 3.41] (144). Multi-Shot's and Aimed Shot's chains start before the
  window does, so the specials read low.
- Window: on Auto Shots 2 s from every other rolling hit, with no Summon Hawk or Sniper Shot near, 0.159 of them proc
  in the window. 0.167 proc within 600 ms either side and 0.169 within 1,500 ms, so the window misses about 5% of procs.
- Single-enemy stretches: with the chains whose first strike lands on another enemy, the count reads 3.07 (13,063
  chains).
- Single-enemy stretches decided by the spike's own strikes too: 10,328 strikes on 74,954 rolling hits read 2.67 [2.62,
  2.71]. A chain that jumps to a second enemy marks its stretch as two enemies. A stretch beside a second enemy passes
  only when it holds no proc.

### Timing

- Shots and Serpent Sting: a chain starts a median 62 ms before the hit that rolled it. The window runs from 115 ms
  before the hit to 100 ms after it.
- Multi-Shot: its chains start 100 to 400 ms before its damage.
- Summon Hawk: its chain starts at the cast, about 900 ms before the damage.
- Misses: a missed strike logs 350 to 800 ms after the shot, and a landed strike before it. The analyzer moves each
  missed strike 480 ms earlier, a shift read off 580 misses. Before the shift, 482 of 26,420 chains were a missed
  strike split off its chain. 131 of them were a missed return to A after A, B.
- Chain: the jump gap reads 470 ms over 5,997 jumps.

### What rolls

- Multi-Shot: it rolls once for each enemy it hits. Isolated casts on 1, 2 and 3 enemies give 0.20, 0.40 and 0.52
  chains a cast, against 0.165 for an Auto Shot. 211 of 216 chains on 3 enemies have 3 strikes, so the chains do not
  merge.
- Summon Hawk: it rolls once a cast, 0.166 chains a cast.
- Raptor Strike, Wing Clip, traps, Hunter's Mark and sting ticks: they roll nothing, 0 to 0.011 chains an isolated
  event.
