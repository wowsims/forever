# EV-0209: Proc rate of Shell Launcher Shotgun from the 2026-11-24 sweep

- Claim: Shell Launcher Shotgun (item 13146) casts Flaming Shell 29647 at 3.95 procs per minute, priced on the weapon
  base speed of each ranged hit that rolls it. The rate is observed: no lone-unit rate checks it, and every wearer is a
  hunter but one.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3005), every report on disk whose gear
  snapshots show a wearer; 133 reports, of 6,874 for the whole count; §Shell Launcher Shotgun lists the 10 with the most
  procs
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; §Shell Launcher Shotgun gives the reports' builds. The reports are other players', so the hotfix each
  player ran is not recorded
- Date: 2026-11-13 to 2026-12-19
- Pull request: #1231 for the method, #1720 for this count

## Method

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on this weapon. Take the rate as the result's
`all_hits`, matched on item and `effect_spell`, rounded to the nearest 0.05 at full precision. Read the window off the
landed procs as well (`landed_window.py` in `requests/forever-nonfinal-1219/analysis/missiles-b` in the log parser's
folder), as the owner ruled on 2026-12-14 for a missile whose failed outcomes log late.

## Shell Launcher Shotgun (item 13146, spell 29647): 3.95, observed

22,115 procs on 146,712 rolling hits, 128 wearers, 133 runs, in the ranged slot: all hits 3.932 [3.882, 3.982]. The read
sits just above 3.925, the edge between 3.9 and 3.95.

- Observed: every wearer is a hunter but one warrior, whose 2 procs come from 12 of the hits. The proc's travel window
  passes 400 ms, so no lone-unit rate checks the rate. The lone Auto Shots and the specials read under the all-hits
  interval.
- Lone Auto Shots, which set no rate: 3.550 [3.381, 3.719], 2,100 procs on 15,430 lone units, 126 wearers.
- Specials, which set no rate: 3.714 [3.519, 3.901], 1,388 procs on 9,748 lone units, 127 wearers.
- Travel time: the proc lands a median 636 ms after its hit, 98th percentile 1,329 ms, window [-20, 1339] ms at 2,000 ms
  isolation (1,723 isolated hits). Read off the landed procs, the window is [-20, 1298] ms. On it the lone Auto Shots
  read 3.533 [3.369, 3.702] (2,243 procs) and the specials 3.697 [3.511, 3.894] (1,410 procs). Of those specials,
  Multi-Shot gives 3.744 (985 procs on 6,864), Serpent Sting's landing 3.568 (341 on 2,493) and Arcane Shot 3.586 (73 on
  531).
- Paladins: left out of the rate.
- Swapped stretches: dropping them (20 active minutes, under 1% of hits, in 3 runs) moved the read from 3.916 to 3.932.
- Game build: 1.60.1.70938 in 1 report, 70959 in 1, 71037 in 2, 71091 in 1, 71139 in 20, 71309 in 7, 71346 in 55, 71427
  in 40 and 71542 in 6.

| Class   | Wearers |  Procs |    Hits |  PPM |
| ------- | ------: | -----: | ------: | ---: |
| Hunter  |     127 | 22,113 | 146,700 | 3.93 |
| Warrior |       1 |      2 |      12 | 4.35 |

133 reports from 2026-11-13 to 2026-12-19. The 10 with the most procs, with their fights: qaQACzMpNDPdfWZB 1-70, 72;
4gWLzfpVDjRkKQ3q 11-24, 26-40, 42-56, 58-95, 97-119, 121-123; PrW7VRX3xfvY86t9 1-13, 15-32, 34, 37-53; 1hbCj3fPXNvdgk6M
1, 3-18, 20-47, 49-50, 52-69, 71; kC8rG9qbL4htyVxZ 10-18, 20-65, 67-77, 79-89, 91; PBnfXt8H4Kk1VMa3 6-18, 20-38, 40-77,
79-80; PzntMJAyf1HqZv8p 1, 3-35, 37-45; G1B7gMRTXrDxNzmq 1-27, 29-66; AKbPMhVkza73pFLy 6-45; jW9tAgrfRx6daw47 6, 8-62.
