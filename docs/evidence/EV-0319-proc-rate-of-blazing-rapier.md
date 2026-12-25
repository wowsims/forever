# EV-0319: Proc rate of Blazing Rapier

- Claim: Blazing Rapier (item 12777) applies Blaze (16898) at 1 proc per minute, priced on the weapon base speed of each
  hit that rolls it, with a missed or immune application counted as a proc, measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer; 64 reports, of 6,874 for the whole count; §Rate lists the 10 with the most procs
- Game build: 1.60.1.70959 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; §Rate gives the reports' builds. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-11-19 to 2026-12-19
- Pull request: #1720

No rate in game files. The spell has no proc row.

## Method

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on this weapon with these additions:

- Count each `applydebuff` and `refreshdebuff` of Blaze (16898) as one proc.
- Count each Blaze damage line that is not a tick as one proc too. Blaze deals its damage only in ticks, so such a line
  deals 0 and is a missed or immune application.

## Rate

2,143 procs on 53,435 rolling hits, 61 wearers, 64 runs, in the main hand or the off hand: all hits 0.984 [0.946,
1.018]. The read sits just above 0.975, the edge between 0.95 and 1.

- Rate: all hits, which the specials rate agrees with.
- One-hand white swings: 0.888 [0.517, 1.421], 17 procs on 470 lone units, 2 wearers (a Poisson interval: under 5
  wearers), under 50 procs.
- Specials: 0.904 [0.788, 1.055], 146 procs on 3,961 lone units, 24 wearers.
- Dual-wield white swings, which set no rate: 0.857 [0.778, 0.934], 558 procs on 15,970 lone units, 52 wearers.
- Two-roll abilities, priced as one roll: 1.16, 16 procs on 337 lone units, left out of the rate.
- Hands: 19 runs in the main hand, 40 in the off hand and 5 in both.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 634 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (82 active minutes, 5% of hits, in 7 runs) moved the read from 0.957 to 0.984.
- Game build: 1.60.1.70959 in 1 report, 71037 in 1, 71091 in 1, 71139 in 14, 71309 in 12, 71346 in 17, 71427 in 13 and
  71542 in 5.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      31 |   951 | 24,323 | 0.96 |
| Warrior |      14 |   847 | 20,644 | 1.01 |
| Hunter  |      16 |   345 |  8,467 | 1.00 |

64 reports from 2026-11-19 to 2026-12-19. The 10 with the most procs, with their fights: XmjCGAFWLqydz8w6 1-3;
gTN79YqQWaKrZh3X 1-27, 29-74, 76-86; 1KbdVTWDwa7qQpxM 1-60; H3NcWMDqRgpFmvrt 1-11; b9pr1QCxBD4W82vh 1-16, 18-23, 25-26,
28-36; NYX3KrCkPfha1G2M 1-12; kQRqNbnf1pBZCy94 24-32, 34-53; XjM8Qf1h2Nwn4L9Y 1-6, 8-21, 23; 6289a7Wcz4GtkVL3 17-40, 42;
6a28KBgxDtVh4vdA 1.
