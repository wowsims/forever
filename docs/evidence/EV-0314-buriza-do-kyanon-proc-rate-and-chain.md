# EV-0314: Proc rate and chain of Buriza-Do Kyanon

- Claim: Buriza-Do Kyanon (item 278957) casts Buriza-Do Spike 1309005 at about 3.25 procs per minute, priced on the
  gun's 3.1 s base speed for each landed ranged hit, and each proc strikes up to 3 times, each time on an enemy other
  than the one it struck last.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3003), the stream of every wearer in the report
  index on 2026-12-17 21:00 UTC, the fights in which the wearer's CombatantInfo shows the gun: HMvzcmYNTPhtZRfW
  55-82; 2GDQyCPLdgWtA1Yj 72-86, 88-95; QJyd3CkY9WtrKhz7 60; m8hwrbpKMcg49Jvj 1; akhgGywzCPYv92KX 26;
  wYkMbn4xX7CKGgJR 99; kQCvaJq2w43tNWZ8 73; DdQ3Vm9N8Y4gMcyZ 74. Five more reports log the same runs a second time
  and were not counted.
- Game build: 1.60.1.71427. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-16 21:59 to 2026-12-17 13:18 UTC, by report start
- Pull request: #1674

## Method

1. Run EV-0136 §Method as the sweep analyzer runs it (`analyze.py` version 22), with the two changes below.
2. Count no roll for Serpent Sting, Concussive Shot or Scorpid Sting landings.
3. Count one proc for each chain. Join a damage event of 1309005 to the open chain if all of these hold:
    - the chain's last strike is at most 300 ms before it
    - the chain has fewer than 3 strikes
    - the chain's last strike hit another enemy

    Join its aura events to the latest chain within 300 ms.

4. As a check that holds no chain, count landed Auto Shot, Multi-Shot, Arcane Shot and Aimed Shot hits. Count only
   those whose wearer hit no other enemy for 3 s either side. Count the strikes of 1309005 in the same stretches.

The scripts and results are in `requests/forever-buriza-1217` in the log parser's folder.

## Rate

| Count                                   | Procs | Rolls | Wearers | PPM               |
| --------------------------------------- | ----: | ----: | ------: | ----------------- |
| Single-target stretches, the sim's rate |   161 |   952 |       7 | 3.27 [3.04, 4.67] |
| All hits, one proc a chain (300 ms)     |   344 | 1,795 |       7 | 3.71 [3.45, 4.71] |
| All hits, one proc a chain (200 ms)     |   359 | 1,795 |       7 | 3.87              |
| All hits, one proc a chain (400 ms)     |   333 | 1,795 |       7 | 3.59              |

- Rate: observed. Every wearer is a hunter, one player gives 214 of the 344 all-hits procs, and the intervals span more
  than 10% either side. The owner chose the single-target rate, rounded to 3.25.
- All hits: a chain's strikes log up to about 300 ms apart, so the count moves with the join window. The analyzer's
  own 50 ms join reads 481 procs, 5.19 PPM, as it counts a chain's later strikes as procs.
- No lone-unit rate checks it. The proc lands a median 35 ms after its shot, 98th percentile 570 ms, past the 400 ms
  window a lone-unit rate allows.

## What rolls

- Serpent Sting does not roll it. A Serpent Sting cast with no shot within 1.5 s either side is followed by a proc
  within 1.5 s 5 times in 261 (1.9%). A shot procs it 16.9% of the time.
- Volley does not roll it. None of 89 Volley casts with no shot within 1.5 s either side is followed by a proc within
  1.5 s.

## Chain

Each proc's strikes in order, grouped at a 300 ms gap, with each enemy named by the order it was first struck:

| Targets in order | Procs |
| ---------------- | ----: |
| A                |   199 |
| A, B, C          |    72 |
| A, B, A          |    31 |
| A, B             |    12 |
| A, A             |     7 |
| Longer groups    |    16 |

- One enemy: a proc strikes once. A group of A, A counts as two procs, as a chain never strikes the enemy it struck
  last.
- Two enemies: the chain returns to the first enemy, A, B, A.
- Three or more enemies: the chain strikes three different enemies, A, B, C.
- A, B: no third strike is logged. The cause was not checked.
- Longer groups count as two or more chains.
