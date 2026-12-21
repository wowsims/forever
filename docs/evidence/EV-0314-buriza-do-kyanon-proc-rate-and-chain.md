# EV-0314: Proc rate, hit table and chain of Buriza-Do Kyanon

- Claim: Buriza-Do Kyanon (item 278957) casts Buriza-Do Spike 1309005 at about 3.0 procs per minute, priced on the
  gun's 3.1 s base speed for each landed shot and each Serpent Sting landing, and each spike misses as a spell does
  against the target's level less the wearer's ranged hit, crits at the wearer's ranged crit chance for 1.5 times a
  hit, and strikes up to 3 times, each time on an enemy other than the one it struck last.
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

## Method

1. Take the wearer's own events in the fights whose CombatantInfo shows the gun. If a report has no CombatantInfo,
   take the whole report.
2. Count as triggers the landed Auto Shot, Multi-Shot, Arcane Shot, Aimed Shot and Sniper Shot hits and every Serpent
   Sting landing (its applydebuff or refreshdebuff).
3. Single-target count: keep the triggers whose wearer hit no other enemy for 3 s either side, and count the strikes of
   1309005 in the same stretches. A lone enemy takes one strike a proc. The interval is the binomial one.
4. Join a strike of 1309005 to a chain when it logs at most 300 ms after the chain's last strike.
5. Trigger match: a trigger procced when a chain's first strike lands on its target from 450 ms before it to 500 ms
   after it.
6. Hit table: split the strikes by the target's level. Damage events fetched with includeResources carry the level, but
   that fetch holds no misses, so take every strike from the stream and give each target the level of its landed hits.

The scripts and results are in `requests/forever-buriza-1217` in the log parser's folder: `single2.py` (step 3),
`overlap.py` (step 5), `rolls.py` and `kevin_new.py` (what rolls), `levels.py` (step 6) and `ev.py` (chain, timing,
crit size). `add_1219.py` repeats the counts of `single2.py`, `ev.py`, `kevin_new.py` and `levels.py` on
vMDCX32w1byP9RdB.

## Rate

| Count                                               | Procs | Triggers | PPM               |
| --------------------------------------------------- | ----: | -------: | ----------------- |
| Single-target stretches, every trigger              | 1,497 |   10,247 | 2.83 [2.70, 2.96] |
| Chains matched to a trigger, each once, review runs | 1,973 |   12,986 | 2.94              |
| Every chain over every trigger, review runs         | 2,229 |   12,986 | 3.32              |

- Rate: observed. Every wearer is a hunter and the counts disagree by more than their intervals. The owner chose 3.0,
  between the single-target count and the trigger match.
- Trigger match: 676 chains match two triggers or more, so counting matched triggers instead of chains reads 3.97.
- Every chain: 256 chains match no trigger.
- No lone-unit rate checks it. The spike logs a median 61 ms before the damage event of the shot that rolled it (2,407
  chains in the review runs), so a lone-unit window holds the proc and not its shot. vMDCX32w1byP9RdB reads a median
  of 0 ms (243 chains). The cause was not checked.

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
- A, B: no third strike is logged. The cause was not checked.
- Longer groups count as two or more chains.
