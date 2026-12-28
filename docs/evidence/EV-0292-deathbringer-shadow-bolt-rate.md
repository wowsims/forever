# EV-0292: Deathbringer's Shadow Bolt rate

- Claim: Deathbringer (item 17068) casts Shadow Bolt (1305398) at 2 procs per minute, priced on the weapon base speed
  (2.9) of each hit that rolls it, with every bolt outcome a proc, a miss included, observed on 118 wearers of three
  classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3003, 3005 and 3006), 146 reports; §Reports names
  the 10 with the most procs
- Game build: 1.60.1.71346 in 47 reports, 71427 in 69 and 71542 in 30, by report start, as EV-0136 §Count of the
  2026-11-05 to 2026-12-19 reports dates them. The reports are other players', so the hotfix each player ran is not
  recorded. The window spans the 16 December class tuning (push 115073), and §Findings splits the read there
- Date: 2026-12-09 to 2026-12-21
- Pull request: #1765

## Method

The count is EV-0136 §Second count of the 2026-11-05 to 2026-12-21 reports, run on the axe. Count every Shadow Bolt
(1305398) damage line of the wearer as one proc, whatever its outcome: a hit, a crit, a partial resist or a miss. A miss
logs a median 378 ms before a landed bolt would (160 isolated misses against 1,878 landed bolts). Move each miss by that
before crediting it.

## Rate

| Read            | Wearers |  Procs | Rolling hits |            PPM [95%] |
| --------------- | ------: | -----: | -----------: | -------------------: |
| All hits (Rate) |     118 | 33,555 |      349,244 | 1.988 [1.957, 2.016] |
| Warriors        |      60 | 16,539 |      176,612 |                 1.94 |
| Rogues          |      52 | 16,279 |      164,590 |                 2.05 |
| Hunters         |       6 |    737 |        8,042 |                 1.90 |

| Lone unit        | Wearers | Procs | Units |            PPM [95%] |
| ---------------- | ------: | ----: | ----: | -------------------: |
| Specials         |      83 |   303 | 3,271 | 1.917 [1.700, 2.150] |
| One-hand white   |       9 |    60 |   580 | 2.140 [1.704, 2.664] |
| Dual-wield white |      94 |    37 |   497 | 1.540 [1.101, 2.010] |

## Findings

- Deathbringer: all hits read 1.988 [1.957, 2.016], which rounds to 2.
- Status: the rate is observed because the bolt's travel window ends past 400 ms, so no lone-unit rate checks it. The
  specials and one-hand white rates overlap it on that window. The interval lies within 2% of the read.
- Credit window: Shadow Bolt is a missile. It lands a median 213 ms after a lone hit, 98th percentile 1,112 ms (251
  isolated hits). The window is [-20, 1122] at 1,600 ms isolation.
- Procs: the counted runs hold 35,471 Shadow Bolt proc events. The count keeps 33,555 and drops 1,916 beside hits it
  leaves out.
- Bolt outcomes: the counted runs' whole streams, fights the count leaves out included, hold 37,816 Shadow Bolt lines.
  1,438 of them miss, 78 are partly resisted and 15 meet an immune target. Run `deathbringer_outcomes.py` from EV-0293's
  folder on this count's `results.json`.
- Specials: Cleave gives 261 of the 303 procs.
- Dual-wield white: it reads low by its hand labels, so it is no check.
- Hands split by damage: all hits read 2.017.
- Class tuning: the reports before 2026-12-16 read 1.95 (13,087 procs, 64 runs), the later ones 2.01 (20,468 procs, 82
  runs).
- Rogues and warriors: their reads are apart, 2.05 against 1.94. The cause is not settled, and the pooled rate follows
  the class mix.
- Wearers: 146 runs in 146 reports, 144 with the axe in the main hand and 2 in the off hand. Another 23 runs are logged
  by a second report too and count once. Paladins are left out of the rate.

## Reports

The 10 with the most procs, with their fights: fntCW1qhLD8yp4Xr 1, 3-37, 39-58; Qtp8MrHkdy2jfFPz 1-20, 22-30, 32-59,
61-67, 69-71, 73-89, 91-93, 95-100; LJVcWkdQzfmNDPgw 2-20, 22-61, 63-79, 81-83, 85-90; tNRY3aVfr2wKXmzP 15-54, 56-59,
61-73; PVGLgTH1naDXbA3Z 2-23, 25-53, 55, 57-58, 60-68, 70-77; A1yTfBbMQCXxhcVW 1-16, 18-49, 51, 53-64; p9cnvkNZT7yKbMdA
1-5, 7-11, 13-31, 33-42, 44-84, 86-88, 90-91, 93-100, 102; 3MY71NhH4pWBDqFg 1, 3-12, 14-46, 48-68, 71-76, 78-80, 82-91,
93-95; 3FKR2bPdNTgBhCvM 2-28; m8NhfyjpzrLF9DRv 1-44.
