# EV-0321: Proc rates of four spell procs on cast time

- Claim: Spire of Hakkar, Farraki Kris, Galgann's Firehammer and Depleted Eye of Influence each roll their proc on each
  enemy a harmful spell the wearer casts lands on, priced in procs per minute on the cast time of the cast behind the
  landing, at least 1.5 s; the rates are 1.85, 1.75 and 2 measured and 0.9 observed, in that order.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of the count's seven items; 294 reports for these four, 641 for the count. Each section names its 10 reports
  with the most proc events
- Game build: 1.60.1.71139 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-12-01 to 2026-12-19
- Pull request: #1720
- Later count: Galgann's Firehammer, §Count of the 2026-11-05 to 2026-12-20 reports

The count covers seven items. Energetic Rod's home is EV-0239, and Soulrip Staff's and Prism of Duality's EV-0297. The
game files state no rate for any of them: each trigger's `ProcChance` reads 100, no procs per minute row exists, and
each hears harmful spells the wearer deals (`ProcTypeMask` 0x10000).

## Method

Take every wearer stream on disk whose gear snapshot shows the item, every class, in the fights whose gear lists it.
Keep one copy of a player logged in two reports that start within 2 minutes of each other.

1. Count as a roll each landing on an enemy of an ability the wearer cast in the 3 s before it: direct damage, or an
   aura apply or refresh. Ticks, misses, dodges, parries, immunes and full resists roll nothing.
2. Take a landing with no cast of its own in the 3 s before it (an area pulse, Ignite, a spell fired as a proc) as no
   roll. Its lone units show whether it rolls. Read it as no roll where it gives under half the procs a 1.5 s roll
   predicts, or where under 5 are predicted.
3. Join the proc spell's events within 50 ms on one target into one proc. For a leech, take the debuff's applies and
   refreshes alone as its events, since its heals on the wearer log with no tick flag
   (`--marks applydebuff,refreshdebuff`).
4. Credit each proc to the latest uncredited roll in the window before it. The window is [-20, 100] ms for a proc that
   lands with its hit, and [-20, 1800] ms for the missiles of Soulrip Staff and Prism of Duality. A roll inside the
   proc's cooldown after a credited roll is no trial.
5. Fit on casters alone: mages, warlocks, priests, and druids and shamans whose weapon hits are under 5% of their rolls.
   Price each roll at the longer of its logged cast time and 1.5 s. The cast time runs from the cast's begincast to its
   cast event, 0 for an instant or a channel.
6. Fit procs per minute on that price, and a flat chance per roll beside it, by Poisson likelihood. Take each interval
   from 2,000 draws that resample the wearers.
7. Take a lone unit as a roll with no other landing of the wearer within the window either side. Fit the lone casters'
   units the same way.

Call a rate measured where the lone casters' interval overlaps the casters' interval, 5 or more casters of more than one
class give it, and the casters' interval lies within 10% of it either side. Round the casters' fit to the nearest 0.05
at full precision.

The scripts and results are in `requests/forever-nonfinal-1219/analysis/spells-taken` in the log parser's folder.
`spell_runs.py` and `spellrolls.py` extract each item's rolls into `runs/rolls_<item>.pkl`. `spellfit.py` fits them, and
`run_all.sh` holds each item's settings. `spellfit.py <item> --window -20,1800 --tag _w1800` wrote Soulrip Staff's (with `--icd 1000`) and Prism of
Duality's fits to `out/<item>_w1800.json`, and `out/<item>.json` holds every other fit.

## Spire of Hakkar (item 10844, trigger 1299948): 1.85, measured

2,304 procs on 46,693 rolls of 77 casters (druids, mages, priests, shamans and warlocks): 1.865 [1.770, 1.963] procs per
minute on cast time.

- Rate: on cast time, which the lone casters agree with.
- Lone casters: 1.837 [1.625, 2.033], 878 procs on 18,145 lone units, 77 wearers.
- Flat chance: 4.93% [4.67, 5.20] a roll. Cast time fits better, by 13.0 [2.5, 23.7] in log-likelihood.
- All wearers: 1.864 [1.772, 1.964], 2,308 procs on 46,798 rolls, 80 wearers, with the hybrids.
- Window: [-20, 100] ms. After a lone landing the proc logs a median 23 ms later, 98th percentile 41 ms (30 procs).
- Landings with no cast of their own, lone units: Bane of Havoc 1 of 612, Retribution Aura 0 of 401, Hellfire Effect 0
  of 234, Ignite 0 of 227, Lightning Bolt 0 of 210 and Blizzard 0 of 183.
- Proc: Blood Siphon 1299943, a leech on the target.
- Game build: 1.60.1.71139 in 1 report, 71309 in 2, 71346 in 38, 71427 in 32 and 71542 in 8.

| Class         | Wearers |  Rolls | Procs |  PPM |
| ------------- | ------: | -----: | ----: | ---: |
| Priest        |      27 | 14,687 |   644 | 1.75 |
| Mage          |      20 | 14,637 |   712 | 1.74 |
| Warlock       |      19 | 10,785 |   570 | 2.02 |
| Druid         |       8 |  4,816 |   262 | 2.06 |
| Shaman        |       3 |  1,768 |   116 | 2.31 |
| Hybrid druid  |       2 |    103 |     4 | 1.31 |
| Hybrid shaman |       1 |      2 |     0 | 0.00 |

81 reports from 2026-12-02 to 2026-12-19. The 10 with the most proc events: WYhR1fMvKjJtzrZP; qDKvApnrMB1bRYd4;
D2Hk8QT9r3mcBpMn; FHygTrY6VnJQK8wt; jyFtYJd1N3cMBqG2; Y9yW2QXvkcMgxzbm; CTD8GZvQpytwM1RN; aXd1Cm79pJHbWZgw;
7f42kZNLqwCKgbj8; Jprhjmx6kgn2RbMq.

## Farraki Kris (item 274647, trigger 1294644): 1.75, measured

2,545 procs on 55,776 rolls of 81 casters (druids, mages, priests, shamans and warlocks): 1.734 [1.637, 1.836] procs per
minute on cast time.

- Rate: on cast time, which the lone casters agree with.
- Lone casters: 1.743 [1.572, 1.906], 1,042 procs on 22,671 lone units, 81 wearers.
- Flat chance: 4.56% [4.27, 4.86] a roll. Cast time fits better, by 27.8 [6.9, 50.3] in log-likelihood.
- All wearers: 1.733 [1.636, 1.830], 2,602 procs on 56,916 rolls, 82 wearers, with the hybrids.
- Window: [-20, 100] ms. After a lone landing the proc logs a median 25 ms later, 98th percentile 1,771 ms (45 procs).
- Landings with no cast of their own, lone units: Ignite 0 of 1,486, Retribution Aura 0 of 302, Lightning Bolt 0 of 300,
  Hurricane 0 of 164, Flamestrike 1 of 141 and Ancient Power 0 of 124.
- Proc: Blood Sacrifice 1294645, a leech on the target.
- Game build: 1.60.1.71139 in 1 report, 71309 in 5, 71346 in 40, 71427 in 31 and 71542 in 5.

| Class         | Wearers |  Rolls | Procs |  PPM |
| ------------- | ------: | -----: | ----: | ---: |
| Mage          |      28 | 27,227 | 1,346 | 1.82 |
| Priest        |      26 | 14,698 |   572 | 1.56 |
| Warlock       |      20 | 10,418 |   447 | 1.70 |
| Shaman        |       3 |  2,110 |   118 | 1.93 |
| Druid         |       4 |  1,323 |    62 | 1.70 |
| Hybrid shaman |       1 |  1,140 |    57 | 1.66 |

82 reports from 2026-12-01 to 2026-12-18. The 10 with the most proc events: f1GTrq7YVzPBRD8K; xfDdFZX4yQazLT3p;
Gt1dJBzkXr7hHPQ8; 8rP7AH6wbT9QFdgC; nNbBpYCPc1ZtjzRd; KtVTCLZ6qJHFD9cw; FG68CATV9rMLN1HZ; 8z1Fn7N9wY6Lrbjp;
FtxdkB6g8rbypAnJ; byLzYNhxJfQqcrA9.

## Galgann's Firehammer (item 9419, trigger 1293980): 2, measured

- Count: §Count of the 2026-11-05 to 2026-12-20 reports

1,820 procs on 34,682 rolls of 53 casters (druids, priests and shamans): 1.998 [1.918, 2.077] procs per minute on cast
time.

- Rate: on cast time, which the lone casters agree with. The flat chance fits as well, so the rate is priced on cast
  time as the other harmful-spell triggers are (EV-0219, EV-0239).
- Start: the rate holds from 2026-12-10 22:33 UTC on, and the count takes the runs from then. The rate changed at that
  time: the casters' runs before it read 1.578 on 281 procs.
- Lone casters: 2.043 [1.819, 2.227], 526 procs on 9,574 lone units, 53 wearers.
- Flat chance: 5.25% [4.97, 5.53] a roll. Neither fits clearly better: cast time leads the flat chance by 6.4 [-5.0,
  17.5] in log-likelihood.
- All wearers: 1.988 [1.908, 2.066], 1,982 procs on 37,815 rolls, 60 wearers, with the hybrids.
- Window: [-20, 100] ms. After a lone landing the proc logs a median 28 ms later, 98th percentile 65 ms (27 procs).
- Landings with no cast of their own, lone units: Lightning Bolt 0 of 1,808, Retribution Aura 0 of 107, Hurricane 0 of
  75 and Shadow Weaving 5 of 63.
- Proc: Firebolt 18083, 77 Fire damage, which lands with its hit.
- Game build: 1.60.1.71346 in 22 reports, 71427 in 29 and 71542 in 11.

| Class         | Wearers |  Rolls | Procs |  PPM |
| ------------- | ------: | -----: | ----: | ---: |
| Priest        |      32 | 21,516 | 1,029 | 1.91 |
| Shaman        |      18 | 12,599 |   758 | 2.12 |
| Hybrid shaman |       5 |  2,936 |   155 | 1.92 |
| Druid         |       3 |    567 |    33 | 2.27 |
| Hybrid druid  |       2 |    197 |     7 | 1.31 |

62 reports from 2026-12-10 to 2026-12-20, each run from 22:33 UTC on 2026-12-10. The 10 with the most proc events:
j2JLyQ9ZcFkGnBrC; HW2wZRygFAvLJP6z; xLrzCTcH3ZR8JnMV; Adv74xWcHZTfa2K6; Gdbj12pgFkvR6TfM; HQRC7MkPDAxXJYdG;
NFBDWt3fmCyJ4jwL; 4WgKcfHrV92BndkG; 6vb9Q2xCdmaTYF7y; 3MRWPv8yKBkbTxZH.

## Depleted Eye of Influence (item 275630, trigger 1297085): 0.9, observed

1,047 procs on 44,758 rolls of 75 casters (druids, mages, priests, shamans and warlocks): 0.905 [0.803, 1.006] procs per
minute on cast time.

- Observed: the lone casters agree, but the interval reaches 10.8% under the rate.
- Lone casters: 0.901 [0.750, 1.037], 388 procs on 16,799 lone units, 74 wearers.
- Flat chance: 2.34% [2.07, 2.61] a roll. Cast time fits better, by 14.5 [3.5, 26.6] in log-likelihood.
- All wearers: 0.910 [0.803, 1.012], 1,067 procs on 45,343 rolls, 82 wearers, with the hybrids.
- Window: [-20, 100] ms. After a lone landing the proc logs a median 23 ms later, 98th percentile 52 ms (11 procs).
- Landings with no cast of their own, lone units: Bane of Havoc 0 of 228, Retribution Aura 0 of 123, Hurricane 0 of 121,
  Blizzard 0 of 121, Ignite 0 of 119 and Hellfire Effect 0 of 118.
- Proc: Eye of Influence 1297082, an attack power debuff on the target.
- Game build: 1.60.1.71139 in 1 report, 71309 in 1, 71346 in 44, 71427 in 36 and 71542 in 5.

| Class        | Wearers |  Rolls | Procs |  PPM |
| ------------ | ------: | -----: | ----: | ---: |
| Priest       |      29 | 15,839 |   344 | 0.87 |
| Warlock      |      20 | 14,359 |   320 | 0.88 |
| Mage         |      16 |  6,954 |   202 | 1.07 |
| Druid        |       8 |  6,736 |   153 | 0.84 |
| Shaman       |       2 |    870 |    28 | 1.10 |
| Hybrid druid |       7 |    585 |    20 | 1.29 |

87 reports from 2026-12-02 to 2026-12-18. The 10 with the most proc events: gC4h7vfz3QVGFNj6; D63rQkRXaALmT2wz;
NdpRBnk3TGc1y9xf; JqnGVvc7KHNf3W8r; dB1qmL9z7bVCAYWw; TthDmPaXBW2H8xrv; LHh7DN2B3gWpm1Xz; Dn6G1V8HgpYTjQ72;
rvRJnxmDBQNAcWbZ; RwXtGCaWHPQmy98T.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of Galgann's Firehammer; 62 reports for its runs from 2026-12-10 22:33 UTC on
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-10 to 2026-12-20
- Pull request: not yet opened

Run §Method again on the wearer streams of EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports. Take only the runs
that start at 2026-12-10 22:33 UTC or later. The scripts are `spellrolls.py` and `spellfit.py` in
`requests/forever-stream-gap-1220/analysis/spells` in the log parser's folder. Run
`spellfit.py 9419 --since 2026-12-10T22:33:00 --tag _since1210`, which writes `out/9419_since1210.json`.
