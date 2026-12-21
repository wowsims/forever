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
- Later count: the rate and the outcome shares, §Count of the 2026-12-01 to 2026-12-18 reports

## Method

The wearers are 4 paladins, all with the item's 3.1 s two-hander in the main hand. Count a wearer only between their
first and last proc. Leave those two procs out, since two wearers swapped the weapon in and out. The run in
YgNvCqfjP9GwXWyx is from before the 2026-11-13 hotfix that stopped a paladin's Judgements rolling weapon procs. That run
holds 2 of the procs counted.

- Lone white swings: landed white swings with no other rolling hit of the wearer from 100 ms before to 600 ms after.
  Leave out killing blows. A proc is a Waning Moon at the swing (5 ms before to 30 ms after) or a Waxing Moon within 600
  ms of it. This count needs no roll table.
- All hits: every landed roll. Count a white swing, a seal's strike, Holy Strike and a Windfury Totem hit as one roll
  each. Count Judgement of Command as two. That this proc hears the same rolls is not measured. The count checks the
  rate and sets nothing.

## The two outcomes

Over the 1,539 procs of §Count of the 2026-12-01 to 2026-12-18 reports, Waxing Moon is 790 and Waning Moon 749, a
Waxing Moon share of 0.513 [0.488, 0.538]. In this file's first count, the pairs in log order read Waxing then Waxing
58, Waxing then Waning 62, Waning then Waxing 62 and Waning then Waning 41.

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

Run §Method again on every wearer, with two changes:

- All hits: count every landed white swing and melee special (a spell with DefenseType 2), each as one roll, killing
  blows in. Judgement of Command counts once.
- Interval: resample the wearers (2,000 draws).

The wearers are 9 warriors, 3 hunters and 4 paladins. The rate leaves the paladins out, as the sweep analyzer does
(EV-0136 §Method).

| Count                   | Wearers |  Procs / rolls | Chance [95%]         | PPM at 3.1 s      |
| ----------------------- | ------: | -------------: | -------------------- | ----------------- |
| All hits, no paladins   |      12 |    889 / 8,728 | 10.19% [9.05, 11.42] | 1.97 [1.75, 2.21] |
| Lone white, no paladins |      12 |    226 / 2,381 | 9.49% [7.94, 11.07]  | 1.84 [1.54, 2.14] |
| All hits, paladins in   |      16 | 1,507 / 15,703 | 9.60% [8.74, 10.93]  | 1.86 [1.69, 2.12] |
| Lone white, paladins in |      16 |    356 / 3,950 | 9.01% [8.01, 10.27]  | 1.74 [1.55, 1.99] |

- Rate: 1.95 from all hits without paladins, 1.971 at full precision, which the lone white swings agree with.
- Observed: the all-hits interval is wider than 10% of the rate.
- Per minute: every wearer swings the same 3.1 s weapon, so a rate per minute and a flat chance per hit cannot be told
  apart. Read the spell's ProcChance of 100 with no rate as procs per minute, as EV-0144 measured for such spells.
- Paladins: their all hits read 8.86% (618 of 6,975 rolls), 1.71 a minute, and their lone white swings 8.29% (130 of
  1,569). Warriors read 9.89% (692 of 6,994) and hunters 11.36% (197 of 1,734).

The script is `claymore.py` in `requests/forever-nonfinal-1219/analysis/chance` in the log parser's folder, and its
output `out_280080.txt`.
