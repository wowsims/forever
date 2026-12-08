# EV-0239: Energetic Rod proc rate on cast time

- Claim: Energetic Rod 18321's Demonic Energy 1302190 rolls once for each enemy a harmful spell the wearer casts lands
  on first, a debuff that deals no damage included, at 2 procs per minute on the cast time of the cast behind the
  landing, at least 1.5 s, with no ICD; periodic ticks, area pulses, melee hits, damage shields, auras and heals roll
  nothing. An area channel's cast landing on each enemy is priced on 1 s, as EV-0115 measures for Moonshadow Stave on
  Hurricane. The rate is observed: the spells that read apart from it are open.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every wearer stream of the item in the report index and
  its meta database as of 2026-11-30, listed with the fights each wearer had it on under §Reports; 59 reports, 38
  players (20 others: 9 shamans, 6 druids, 5 priests; 18 paladins)
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC in the US and the EU). Reports per build: 70888 1, 70938 9, 70959 12, 71037 16, 71091
  2, 71139 19. The hotfix each player ran is not recorded
- Date: 2026-11-11 to 2026-11-30
- Pull request: #1314

The proc is 1302191's energize, 48 mana to the wearer, logged 0 to 40 ms after the landing that rolled it. The game
files state no rate. The spell's ProcChance reads 100 with no procs per minute row. The tooltip reads "Chance on
landing a damaging spell to restore 48 mana to you."

## Method

A roll is a landing on an enemy by an ability the wearer casts: direct damage or a debuff apply or refresh. Count one
ability's landings on one target within 100 ms once. Leave out periodic ticks and hits logged as missed, dodged, parried
or immune. Leave out too the abilities the lone-unit pass below shows never rolling it. A cast's time runs from its
begincast to its cast event. An instant's and a channel's is 0. Price the chance on the longer of that time and 1.5 s.
Match each proc to the latest unmatched roll of the wearer in the 80 ms before it. Keep one copy of a player logged in
two reports starting within 2 minutes. Take each interval from 2,000 bootstrap draws over players.

Scripts and inputs are in `forever-energetic-rod-1130`. `rod3d.py` counts the rolls per landing into `rod_rolls2.json`,
`rod2.py` the lone units, `rod5b.py` the area casts, and `ppm_fit_out.txt` holds the fit.

## Rate

Players other than paladins, per landing:

| Model                                                | Fit                      | Log-likelihood |
| ---------------------------------------------------- | ------------------------ | -------------: |
| Procs per minute on cast time                        | 1.86 (95 %: 1.62–2.05)   |        −4025.3 |
| Flat chance per landing                              | 5.18 % (95 %: 4.53–5.85) |        −4047.1 |
| Procs per minute on the time since the previous roll | 1.08                     |        −5784.5 |

19,847 landings, 1,029 procs. The fit on cast time is 1.8589 a minute. Cast time beats the flat chance by 3.3 to 40.7
in log-likelihood (95 %). Pricing on the time since the previous roll fits far worse. Mind Blast, Devouring Plague and
Faerie Fire read low below. Leaving them out, the fit is 2.0002 a minute (95 %: 1.78–2.16) over 17,386 landings and 984
procs. That rounds to 2.0 at the nearest 0.05. The rate the sim takes is 2.0, the fit without the
three low spells, which sits inside the all-landings interval. The owner chose it.

Leave paladins out of the fit. Hammer of Justice and Judgement of Fury read as the other classes do:

- Hammer of Justice: 1.95.
- Judgement of Fury: 5.3 % a landing, 2.1 a minute on the 1.5 s floor.

Exorcism and Holy Wrath read apart (§Per spell), and Holy Strike, most of
their landings, almost never rolls it.

## Per spell

Take cast time as the median measured from each cast's start. An instant or a channel prices at 1.5 s.

| Spell                       | Cast time | Landings | Procs | Chance | Procs per minute |
| --------------------------- | --------- | -------: | ----: | -----: | ---------------: |
| Lightning Bolt              | 2.0 s     |    2,386 |   154 |  6.45% |             2.04 |
| Mind Flay                   | channel   |    2,381 |   124 |  5.21% |             2.08 |
| Wrath                       | 1.46 s    |    1,988 |   105 |  5.28% |             2.09 |
| Starfire                    | 2.43 s    |    1,802 |   140 |  7.77% |             1.94 |
| Moonfire                    | instant   |    1,788 |    82 |  4.59% |             1.83 |
| Shadow Word: Pain           | instant   |    1,637 |    91 |  5.56% |             2.22 |
| Chain Lightning             | 2.0 s     |    1,521 |    98 |  6.44% |             1.95 |
| Insect Swarm                | instant   |    1,388 |    53 |  3.82% |             1.53 |
| Devouring Plague            | instant   |    1,375 |    28 |  2.04% |             0.81 |
| Mind Blast                  | 1.5 s     |      678 |    13 |  1.92% |             0.75 |
| Shadow Word: Death          | instant   |      429 |    21 |  4.90% |             1.96 |
| Earth Shock                 | instant   |      411 |    37 |  9.00% |             3.60 |
| Faerie Fire                 | instant   |      408 |     4 |  0.98% |             0.39 |
| Flame Shock                 | instant   |      376 |    34 |  9.04% |             3.62 |
| Vampiric Embrace            | instant   |      244 |    12 |  4.92% |             1.97 |
| Holy Nova                   | instant   |      226 |    12 |  5.31% |             2.12 |
| Exorcism (paladin)          | instant   |      872 |    58 |  6.65% |             2.66 |
| Hammer of Justice (paladin) | instant   |      677 |    33 |  4.87% |             1.95 |
| Holy Wrath (paladin)        | 2.0 s     |      229 |     7 |  3.06% |             0.75 |
| Holy Strike (paladin)       | instant   |    8,682 |     5 |  0.06% |             0.02 |

Mind Flay, Insect Swarm, Shadow Word: Pain and Vampiric Embrace roll on the landing that applies them, which deals no
damage. Chain Lightning and Holy Nova roll once for each target. Several procs land in one millisecond on a spell that
hits several targets, so the proc has no ICD. The paladins' Judgement of Fury rolls it at 5.3 % a landing (374 of
7,068).

Open: Earth Shock and Flame Shock read 9.0 % as instants, and Exorcism 2.66 a minute. Devouring Plague, Mind Blast,
Holy Wrath and Faerie Fire read low. None of them is explained.

## What never rolls

Lone events, with no other wearer event within 300 ms, procs counted 0 to 80 ms after:

| Event               | Procs / events |
| ------------------- | -------------: |
| Periodic ticks      |      0 / 7,121 |
| Hurricane pulses    |        0 / 765 |
| Consecration pulses |      0 / 4,752 |
| Melee hits          |        0 / 437 |

Damage shields and auras (Retribution Aura, Thorns, Holy Shield, Fire Shield), heals, heal ticks, buffs and totems
roll nothing either. The lone-unit pass saw about half of each wearer's events, so these counts are lower bounds.

Per cast, area casts read high: Hurricane 17.8 % (145 of 828) and Consecration 14.4 % (775 of 5,569), whatever the
number of targets hit. This is open.

The automated sweep of 2026-11-29 (analyzer version 19) read 12.03 % per cast spell hit on 14 wearers and marked the
read unreliable. It divides by damage hits alone, while debuff landings roll too.

## Reports

Code and fights, by report start:

cvRTFb1qhGBKNkCD/25-26, NXMZV9xjvWpB7GtP/20,23,25,28,33,122, 1ZyhaVDdFtTYWMcC/10, 1qXbZ6VdJkzxjWa3/1,
7ChZtckBQRfp3KAD/1,8, zpvfR1gAaKmbWTMy/1, 6ZvCkBM3DXYPLQft/1, 3mwdt9jJF6Tyb1q2/1,4,20, JM7zNDKTxPfm2LV9/1,11,
zM4Dd8QKwBATnJR9/1,5,18,31,33, 1Wc4yTf2MQPxwXDa/1-2, MKcWmXHjLQwTDafg/1, rmKx9LgCkPfWvp7h/1, 6WHkyaXGPYd7mTD1/1,
Tt4hqPDwMdBWYbZv/1, dAG4yD6aXF7x9c2t/1, fjPTxNBrbkJ6v3Q1/14, bGTptRMWJyg4N7HQ/1-2, JQrpCnRxygXP4KL7/1,
gD8G37jCFJdcL4Xq/1, DfTMrcFAzq9ayQKt/3, tdyQ1vaM6xmkzXYV/1, My3gjJD78LW9mpn1/2,6, Bzn2YKa87JWLhZC3/1,
FHwByWtYngL3dDVp/1,24,32, RNyMWjq6PK9kFx7n/1, NWDCd6xf9AXK17yv/8, 1TFWH4Yy38KhXMwx/6, ZpdxJYwBA4c82kRV/2,
AXFftcGqrC1MQLNY/6,18,24,30,32, CmZh47GDdxbMPRqg/3,6, WvPMC9tjbhNJVfGK/1, aMZY9nWkmKByVTAv/1,
dPYjVg2Mw7ftmp6X/1,5-6,10,12,16,18,20,24,26,29,33,36,39,43,46,49,53,57,63,67,71,79,83,87, fxqc8bZrgyBDdCWQ/2,
bdmJVrhK126gwfBa/11-13,20,22-23,32,35-37,43, rhKbtwNGmfvBjY1a/1, jrzv4GRTAdfa9ZnH/1, P1F2ztqnjNBk8fM3/1,
3cabDLxwK71Gzq2Q/2,4,6,8-9,12,14, JVtR7d4TGKbHZpDW/1, Zt4Rqa6zLWXbFB2m/1, V4dBhLwD3YZpgPJk/11,16, qQ7JPHMX83GmaDLb/1,
RjKZgWQXzCDy96fB/4,13,18, jhFx2XRzg9t7bnqN/1, WT8YRBAVQw3dPqny/1, CgXZva489G1HVtFz/2, zHtQycNGmXfrT2Lj/2,
h87tzkpH3ZgxGWFJ/2, bd3tB1H8JQmrVL6z/2, yMY2rXFwz7xaG9fT/1, mhayJtWNcDjBTGrY/2, K69r1BQNYgdpvFaA/1,
BNqap3DvXVn7jczb/2,6, Cpw8vMH4YzAGNJ3F/2, v2ZN96JqYj1DynTf/1, 9Ym4dWatnApTJDPb/1, TmW13yRJV8vFn9hd/2
