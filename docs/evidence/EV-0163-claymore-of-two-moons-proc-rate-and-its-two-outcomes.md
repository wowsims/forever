# EV-0163: Claymore of Two Moons' proc rate and its two outcomes

- Claim: Claymore of Two Moons procs at about 1.95 PPM on landed melee hits, observed, and each proc casts Waxing Moon or
  puts up Waning Moon, one in two each, never both.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every report with a wearer: JZDFdhkvn3NP6xLm 3,
  Lpr76Vd3DbKWZqnh 3, YVWgj6ra27PvmNnx 1 and 3, YgNvCqfjP9GwXWyx 6; 9fRTQzPJXtrKgckV 1 logs the same run as
  JZDFdhkvn3NP6xLm 3 and counts once
- Game build: 1.60.1.70938 (YgNvCqfjP9GwXWyx and YVWgj6ra27PvmNnx, US; Lpr76Vd3DbKWZqnh, EU) and 1.60.1.70959
  (JZDFdhkvn3NP6xLm, US), by report date and region; the hotfix each player ran is not recorded. Hotfix push 17057296
  added the item with build 1.60.1.70862 on 2026-11-09, and no later push touches its rows or the rows of 1309550,
  1319378 and 1319382 (Raidbots' DBCache files from 2026-11-12 to 2026-11-20); those rows are the same on every build
  from 1.60.1.70862 to 1.60.1.70959
- Date: 2026-11-13 to 2026-11-18
- Pull request: #1137
- Later count: the outcome share, §Count of the 2026-12-01 to 2026-12-18 reports
- Later count: the rate, §Count of the 2026-11-05 to 2026-12-24 reports

## Method

The wearers are 4 paladins, all with the item's 3.1 s two-hander in the main hand. Count a wearer only between their
first and last proc. Leave those two procs out, since two wearers swapped the weapon in and out. The run in
YgNvCqfjP9GwXWyx is from before the 2026-11-13 hotfix that stopped a paladin's Judgements rolling weapon procs. That run
holds 2 of the procs counted.

Count each Waxing Moon damage line and each Waning Moon apply or refresh as one proc. Credit a Waning Moon to a hit from
5 ms before it to 30 ms after, and a Waxing Moon to a hit up to 600 ms before it.

## The two outcomes

Over the 1,539 procs of §Count of the 2026-12-01 to 2026-12-18 reports, Waxing Moon is 790 and Waning Moon 749, a
Waxing Moon share of 0.513 [0.488, 0.538]. In this file's first count, the pairs in log order read Waxing then Waxing
58, Waxing then Waning 62, Waning then Waxing 62 and Waning then Waning 41.

The runs of §Count of the 2026-11-05 to 2026-12-24 reports log 1,862 Waxing Moon damage events, and 1,420 applies and
566 refreshes of Waning Moon. That is a Waxing Moon share of 0.484 [0.468, 0.500], low by about what the killing blows
below take from it.

Each proc picks on its own, with no alternation. No hit brings both. A killing blow logs no Waxing Moon (0 on 86 killing
hits, 2 Waning Moons). That reads Waxing Moon about 1 to 3% low against Waning Moon.

- Waning Moon refreshes and never stacks (17 refreshes), and fades 10.0 s after its last application or refresh (86 of
  88). Waning Moon logs 16 to 17 ms after a white swing, beside a seal's strike or a Windfury Totem hit.
- Waxing Moon lands 50 to 250 ms after its hit, the flight of a missile. Its damage is 189 before mitigation on nearly
  every hit, with no spell power. It crits for 1.5 times (29 of 122), is partly resisted on 18 and missed none. The crit
  chance it rolls is not settled at this count.

## Count of the 2026-12-01 to 2026-12-18 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer: 16 wearers in 16 reports, 7CrAZ1GtMcRKypHh, 8tnqgNCRTpakb1Mh, 96m2FaAfwJtQPdHg, CkvnVjWY94xmM36L,
  DPmTCQLF86ZzwxvA, DrLxPngF8hT6qywN, LRgjrKTNwyqhZBpd, MF1LnbGjCPt67dzH, Tca8GFP6h2B3npQz, VCj3KYDGHdqapmWM,
  X9M2Nx4ybQwAnJ13, bVjkd67xa3zZytFD, qPv1ZgmrHXLxM9QV, r8TYBnh6D7PfJcj9, w2RN4fgKdQLbaAJn and wZxmB4qdQa3AzJY1, each
  wearer's fights whose gear lists the item
- Game build: 1.60.1.71139 in 6 reports, 71346 in 3, 71427 in 6 and 71542 in 1, by report start as EV-0136 §Count of the
  2026-11-05 to 2026-12-19 reports dates them. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-12-01 to 2026-12-18
- Pull request: #1720

Run §Method again on every wearer: 9 warriors, 3 hunters and 4 paladins. This count gives the outcome share alone.

The script is `claymore.py` in `requests/forever-nonfinal-1219/analysis/chance` in the log parser's folder, and its
output `out_280080.txt`.

## Count of the 2026-11-05 to 2026-12-24 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer; 36 reports with a rolling hit, from 2026-11-20 to 2026-12-23. The 10 with the most procs, with their fights:
  wCaXVvWF1DqtYLgy 2-6; DYMqVj8a6Ax2HnkX 15-26, 28-42, 44-62; dkPLQwNx4f32mFgt 7-9, 11-17, 19-37; 3YhVz1Zv8mcC47G9
  1-22, 24-32, 34-46; QvdgGVWck9ZnTJrY 1-43, 45-53; pAFjn3PN7whqTVdx 6-15, 17-21, 23-41; 31Nw8p6rXq2QtAGP 1, 3-9, 11-22;
  kLg1CXND694rJdM7 1-10; XK3GdYTwt1CPpF4j 1-5; DPmTCQLF86ZzwxvA 1-34
- Game build: 1.60.1.70959 in 1 report, 71037 in 1, 71139 in 11, 71309 in 1, 71346 in 8, 71427 in 7, 71542 in 6 and
  71619 in 1, by report start as EV-0320 §Count of the 2026-11-05 to 2026-12-24 reports dates them. The reports are
  other players', so the hotfix each player ran is not recorded
- Date: 2026-11-20 to 2026-12-23
- Pull request: #1817

Run EV-0320 §Count of the 2026-11-05 to 2026-12-24 reports on the weapon with `analyze.py` version 31. The game files'
aura 1309550 names neither outcome spell, so name Waxing Moon 1319378 and Waning Moon 1319382 as the proc's marks.
Version 31 does (`SCRIPTED_PROCS`). Without them the count finds no proc. Leave paladins out of the rate.

3,525 procs on 34,897 rolling hits, 28 wearers, 36 runs: all hits 1.955 [1.867, 2.030], a chance of 10.10% [9.64, 10.49]
a hit.

| Lone unit                  | Wearers | Procs | Units |         PPM [95%] |
| -------------------------- | ------: | ----: | ----: | ----------------: |
| One-hand white             |      28 |   198 | 1,707 | 2.25 [1.95, 2.57] |
| Specials                   |      26 |    57 |   697 | 1.60 [1.26, 2.03] |
| One-hand white of paladins |      34 |   225 | 2,210 | 1.97 [1.65, 2.22] |

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      24 | 3,181 | 31,716 | 1.94 |
| Hunter  |       4 |   344 |  3,181 | 2.09 |

- Rate: 1.95, from all hits.
- Observed: the proc's travel window ends at 821 ms, past the 400 ms limit for a lone-unit check. The one-hand white
  and specials reads are on that window. The paladins' read is on its own, which ends at 771 ms.
- Travel time: a proc logs a median 32 ms after its hit, 98th percentile 811 ms, window [-20, 821] ms at 1,300 ms
  isolation (139 isolated hits). Waxing Moon's flight takes 50 to 250 ms (§The two outcomes). The cause of the later
  procs was not looked for.
- Debuff-only landings roll nothing: 1 proc on 439 lone landings, where 51 were due.
- Two-roll abilities, left out of the rate: 29 procs on 311 lone units, 28 of them on 306 Executes.
- Per minute: every wearer swings the same 3.1 s weapon, so a rate per minute and a flat chance per hit cannot be told
  apart. Read the spell's ProcChance of 100 with no rate as procs per minute, as EV-0144 measured for such spells.
- Swapped stretches: dropping them (22 active minutes, 1.3% of hits, in 3 runs) moved the read from 1.930 to 1.955. One
  of the runs is dropped whole.
- Other runs left out: 4 that a second report logs too, and one with no rolling hit.

The scripts are in `requests/forever-sweep-auto` in the log parser's folder. `runs/2026-12-25-v31-check/clay.json` holds
the count, and its `runs_detail` lists each run's report, actor and fights.
