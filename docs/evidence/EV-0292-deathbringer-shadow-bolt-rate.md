# EV-0292: Deathbringer's Shadow Bolt rate

- Claim: Deathbringer (item 17068) casts Shadow Bolt (1305398) at 1.95 procs per minute, priced on the weapon base
  speed (2.9) of each hit that rolls it, with every bolt outcome a proc, a miss included, observed on 41 wearers of
  four classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the 53 reports under §Reports. The count
  takes the wearers EV-0293 takes
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC, and 1.60.1.71427, which they listed
  from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix each player ran is not recorded. The window
  spans the 16 December class tuning (push 115073), and §Findings splits the read there
- Date: 2026-12-09 to 2026-12-16
- Pull request: #1641

## Method

Run EV-0293 §Method on the axe. Count every Shadow Bolt (1305398) damage line of the wearer as one proc, whatever its
outcome: a hit, a crit, a partial resist or a miss.

## Rate

| Read                | Wearers |  Procs | Rolling hits | PPM [95%]            |
| ------------------- | ------: | -----: | -----------: | -------------------- |
| All hits (Rate)     |      41 | 10,145 |      107,818 | 1.947 [1.893, 2.002] |
| Without the paladin |      40 | 10,058 |      106,969 | 1.945 [1.892, 2.004] |
| Warriors            |      22 |  6,342 |       68,939 | 1.903 [1.841, 1.981] |
| Rogues              |      16 |  3,363 |       34,278 | 2.030 [1.971, 2.116] |
| Hunters             |       2 |    353 |        3,751 | 1.947                |
| The paladin         |       1 |     87 |          849 | 2.120                |

| Lone unit        | Window     | Wearers | Procs | Units | PPM [95%]            |
| ---------------- | ---------- | ------: | ----: | ----: | -------------------- |
| Specials         | [-20, 682] |      35 |   241 | 2,500 | 1.994 [1.766, 2.269] |
| Dual-wield white | [-20, 682] |      36 |    67 | 1,074 | 1.291 [1.027, 1.529] |
| One-hand white   | [-20, 682] |       4 |    33 |   422 | 1.618 [0.552, 1.913] |

## Findings

- Deathbringer: all hits read 1.947 [1.893, 2.002], which rounds to 1.95.
- Status: the rate is observed because the bolt's travel window ends past 400 ms, so no lone-unit rate checks it. The
  specials rate overlaps it on that window. 41 wearers of four classes give it, and the interval lies within 3% of the
  read.
- Credit window: Shadow Bolt is a missile. It lands a median 207 ms after a lone hit, 98th percentile 672 ms. Read off
  lone hits, the window is [-20, 682] at 1,300 ms isolation.
- One-hand white: 33 procs on 4 wearers, under the 50 a lone check needs.
- Dual-wield white: it reads low by its hand labels, so it is no check.
- Class tuning: the reports before 2026-12-16 read 1.91 (6,094 procs, 35 runs), the later ones 2.00 (4,051 procs, 18
  runs).
- Rogues and warriors: their reads are apart, 2.030 against 1.903. The cause is not settled, and the pooled rate
  follows the class mix.
- Hunters and the paladin: under 5 wearers each, so their reads carry no interval.
- Procs: the counted runs hold 10,852 Shadow Bolt proc events. The count keeps 10,145 and drops 707 beside hits it
  leaves out.
- Bolt outcomes: the counted runs' whole streams, fights the count leaves out included, hold 11,554 Shadow Bolt lines.
  414 of them miss and 5 are partly resisted (`deathbringer_outcomes.py` in EV-0293's folder).
- Wearers: 22 warriors in 30 runs, 16 rogues in 19, 2 hunters in 2 and 1 paladin in 2, so 53 runs in 53 reports. 52
  runs hold the axe in the main hand and 1 in the off hand.

## Reports

Reports: 16Xnyqw7LNjPa2xt; 1XWvgNdmLrVTx2jP; 2FV6da7N1vMPh3fg; 3c248QG1RZf6HK9F; 3rmLbAfRBzvaXyNT; 49aNfmDvMrhdYFC7;
671QmtxgXdzZW38f; 7hy9wBjraHpAbDg4; 9zvBZa8VC13MHKbQ; AC91t6pYQWqVxPvd; Aa129f7QwzVWLMHm; CBPQjxNfVWHTh7nD;
F2njxb1Wg4fQY9mK; HqkmgjZRJFyQT71x; JMmdc3X8y6kFZCGV; KdcQkpPyn3fRzH9A; Km2Gx3B6h8WJVpR7; Lt47Tycr3dq6Z9Yv;
MvFda6A1pK8DP2GX; N3pgB1JCaZQ4RVqD; QGTzPBvXMmHxWwrZ; RvZ68gdj4KTDyQ2x; T2JcDQFqMmjprkXH; TkdKvcHrXFfBD3zy;
VYw8rPjWCDdX27Qt; WJ9B1MZz7Vn8KQkt; Xt1zL9jgPm4aMhc6; Xx6afKpHBPR8r4L9; YBKvxW7Z3pmnJaCL; YdHW9RwpVvzMLq1f;
ZgnT198Kk36GVxzq; aVfHY8dtGFqjQZNg; akd9CtYrHNwGFZq7; atyCRPNznB3Ff9XD; bzary2wKYVTPp9j1; dHt7fGQK1XwmCyJa;
fr1TZpLFPvR9WyQc; frvNDwPRdpJGmVXx; gy3dNHADV2FQ1waR; gzbQdyqkKW9NAcCX; kZdzAb9vyGwTn1L3; mF2Pd7VTnMGL6pRH;
mWbpvZq3yh2PDNJM; pjGdq7TYRwaMDygH; pyQCTVNqnvh4wZF6; t892QdHwLJA16RnP; tDgK2yRFqQmkbc43; v6YQN981kGjgMdrh;
xRFjWZqyVHJ64aGD; xTzMHhWL43BrwFvc; zP8YA72RfnJXCrHM; zYBHJnF9WX13P2cM; zxVL2q198vBdnYy6.
