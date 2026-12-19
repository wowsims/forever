# EV-0300: Proc rate of Windreaper

- Claim: Windreaper (item 15853) applies Windreaper (20586) at 2 procs per minute, priced on the weapon base speed (2.3)
  of each hit that rolls it, with a missed or immune application counted as a proc, measured on 20 wearers of three
  classes.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 16 reports and fights §Findings lists, every report from
  2026-11-24 01:00 UTC on that shows a wearer
- Game build: 1.60.1.71139 to 1.60.1.71346 by report date (71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09
  00:58 UTC), in the EU and the US; the hotfix each player ran is not recorded
- Date: 2026-11-26 to 2026-12-13
- Pull request: #1573
- Later count: the rate, §Count of the 2026-11-05 to 2026-12-19 reports

No rate in game files. The spell's `ProcChance` column reads 101 and it has no `SpellProcsPerMinuteID`.

## Method

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on the axe with these additions:

- Count each `applydebuff` and `refreshdebuff` of Windreaper (20586) as one proc.
- Count each Windreaper damage line that is not a tick as one proc too. It deals 0 and is a missed or immune
  application.
- Credit the procs on [-10, 100] ms.

## Rate: 2, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

1,525 procs on 20,083 rolling hits, 20 wearers, 21 runs, in the main hand or the off hand: all hits 1.981 [1.839,
2.090]. The read sits just above 1.975, the edge between 1.95 and 2.

- Rate: all hits, which the specials rate agrees with.
- One-hand white swings: none. Every wearer holds a weapon in each hand.
- Specials: 2.193 [1.852, 2.532], 85 procs on 1,011 lone units, 6 wearers.
- Dual-wield white swings, which set no rate: 1.665 [1.464, 1.813], 437 procs on 6,846 lone units, 19 wearers.
- Two-roll abilities, priced as one roll: 1.88, 9 procs on 125 lone units, left out of the rate.
- Hands: 7 runs in the main hand and 14 in the off hand.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 350 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (20 active minutes, 3% of hits, in 2 runs) moved the read from 1.925 to 1.981.
- Game build: 1.60.1.70938 in 1 report, 71139 in 4, 71309 in 1, 71346 in 7, 71427 in 4 and 71542 in 4.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      12 |   994 | 13,236 | 1.96 |
| Rogue   |       7 |   531 |  6,844 | 2.02 |
| Shaman  |       1 |     0 |      3 | 0.00 |

21 reports from 2026-11-17 to 2026-12-19, with their fights: 3HkyDRzP2pFKAwZY 2; 4CrWmPVNyv7JcaFh 1-2; G8wyXrtW3mHLdfbQ
9-63; GCKdf6kaNQVPqTR7 3, 5; J9YqXkA4cvaTW31B 1-8; NFfadG7rbxzq2PYh 6-15, 17-28, 30-69; PGjgQbcTVxnLCBYr 30, 32-109;
QA3zxW9wy2BhYnZK 49-53; QHjMhAJ72d8m46fq 33-35; V6824mH3razxYbDT 25-38; WVGwJ4TxdCBpNRzv 4-5; Ykv46MK3L1rAgTNB 1-37;
dDKn8FpAcPfYLJmX 1-4, 6-42, 44-66; fZYFgDxmjwh2d73p 12-36, 38-51, 53-57, 59-62, 64-94; gTxC63XQGwy9t7VW 30-37;
gmdy7bGcptFwQR2n 18-22; pj3wVkNfBWHArLt1 49-57; pqJc6wxC4aMfRb31 1-17, 19-31; qmf7WMzFp6N34dVw 3-18; xdghzD4JV2kRwy9G
1-10, 12-21, 23-25, 27; xwpAzvH9rndb2PYt 5-7, 9.

## Findings

- Failed applications: over every report date, 37 of the 959 procs miss and 37 meet an immune target, 7.7% of the
  procs. Each deals 0. Leaving them out reads about 1.83, so the debuff rolls a spell hit and respects immunity on top
  of the 2.0 trigger rate.
- Refreshes: a refresh logs as `refreshdebuff`, so the count misses none.

The count of 2026-11-24 to 2026-12-14 reads these 16 reports, with their fights: 3HkyDRzP2pFKAwZY 1, 2; CLbwcFPzT2YAypZf
1, 2; Cf7QnFdBzpKy1vtb 28-35; G8wyXrtW3mHLdfbQ 1-19, 21-45, 48, 49; MmGvpd8PtVCYywD3 1-3; QHjMhAJ72d8m46fq 31, 33-35;
ZmDk7ChMqxTLK61R 7; gTxC63XQGwy9t7VW 27-29, 31, 32, 34; jdbxmztAwkfL7PcN 1-6; ndwbXK8McRg6haz4 1, 4; pKmt3rGYBvgJF98k 1;
pj3wVkNfBWHArLt1 47-49, 52-54, 56, 57; pqJc6wxC4aMfRb31 1-3; qmf7WMzFp6N34dVw 1-7, 9-14, 16-18; xdghzD4JV2kRwy9G 1;
xwpAzvH9rndb2PYt 5, 6.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3006), every report on disk whose gear
  snapshots show a wearer; 21 reports, of 6,874 for the whole count
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; §Rate gives the reports' builds. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-11-17 to 2026-12-19
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on the axe with §Method's two proc rules.
