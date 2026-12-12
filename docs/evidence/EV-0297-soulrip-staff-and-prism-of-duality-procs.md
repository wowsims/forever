# EV-0297: Soulrip Staff and Prism of Duality procs

- Claim: Soulrip Staff 278229's Soulrip 1307315 and Prism of Duality 278304's 1308128 each roll once for each enemy a
  harmful spell the wearer casts lands on, priced in procs per minute on the cast time of the cast behind the hit, at
  least 1.5 s. The fits are 1.9 for Soulrip Staff and 2.55 for Prism of Duality, both observed. Prism of Duality casts
  Nature 1308131 or Arcane 1308132, one in two each. Its 3 times as much reaches night elves, living and undead.
  Soulrip's reaches only the undead ones, and its drain moves 98 mana from a target that has mana to the wearer.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3003, 3005 and 3006), every wearer in the 1,154 reports
  a scan of the report index reached by 2026-12-12 17:30 UTC, listed with the fights each wearer had the item on under
  §Reports; 11 reports and 9 wearers of the staff, 7 reports and 7 wearers of the trinket
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-12
- Pull request: #1548

The game files state no rate for either item. Each trigger's `ProcChance` column reads 100, no procs per minute row
exists, and the tooltips read "Chance on harmful spell cast" and "Chance on harmful spellcast". Both triggers hear
harmful spells the wearer deals (`ProcTypeMask` 0x10000), as Kindling Stave's and Moonshadow Stave's do (EV-0219,
EV-0115).

## Method

A roll is a landing on an enemy by an ability the wearer casts: direct damage, or a debuff apply or refresh within 2.5 s
of its cast. Leave out periodic ticks, misses and resists, melee swings, wand Shoot, physical abilities and killing
blows.

Soulrip 1307288 and the Nature 1308131 are missiles, so a proc logs up to 1.2 s after the hit that rolled it. Group a
wearer's landings into runs. A new run starts after 1.3 s with no landing. Give each proc to the run it lands in or
within 1.3 s after. Keep a run only when the wearer logs something else on each of its targets 1.3 s or more after the
landing. The target then outlived the flight, and a proc on it could not be lost. Drop a run that holds a landing
with no cast of its own in the log, which is a spell fired as a proc. A run with two landings within 10 ms of each other
is an area run and stays out of the fit.

Price each roll on the median cast time of its ability across the wearers, at least 1.5 s. The fit is the procs over
the summed cast times. The interval resamples the wearers. Where several raid members logged one wearer, keep each
stretch of time once, from the report with the most procs. That dropped 7 reports whole and cut one to a single fight.

## Soulrip Staff (278229)

- Proc: trigger 1307315 casts Soulrip 1307288
- Rate: 1.9 PPM, observed

383 procs on 7,374 rolls in 6,050 runs, 9 wearers: 1.917 a minute [1.73, 2.06], which rounds to 1.9. Observed: the
interval reaches 10% under the fit, and 9 wearers are few.

| Model                         | Fit                | Log-likelihood |
| ----------------------------- | ------------------ | -------------: |
| Procs per minute on cast time | 1.917 [1.73, 2.06] |        −1396.2 |
| Flat chance per landing       | 5.19 %             |        −1400.6 |

| Class   | Wearers | Rolls | Procs | Procs per minute |
| ------- | ------: | ----: | ----: | ---------------: |
| Warlock |       4 | 5,078 |   243 |             1.88 |
| Mage    |       2 | 1,883 |   123 |             2.08 |
| Priest  |       2 |   308 |    15 |             1.95 |
| Druid   |       1 |   105 |     2 |             0.61 |

Runs of one landing, by the cast time the roll is priced on:

| Cast time        | Landings | Procs | Chance | Procs per minute |
| ---------------- | -------: | ----: | -----: | ---------------: |
| 1.5 s or instant |    3,970 |   193 | 4.86 % |             1.94 |
| 1.5 to 2.2 s     |      609 |    40 | 6.57 % |             2.36 |
| 2.2 to 2.8 s     |      521 |    42 | 8.06 % |             1.98 |
| Over 2.8 s       |       22 |     1 | 4.55 % |             0.93 |

Runs of one landing, by ability, for those with 80 or more:

| Ability               | Cast time | Landings | Procs | Chance |
| --------------------- | --------- | -------: | ----: | -----: |
| Wrack                 | instant   |    1,031 |    49 | 4.75 % |
| Corruption            | instant   |      820 |    41 | 5.00 % |
| Bane of Agony         | instant   |      690 |    36 | 5.22 % |
| Siphon Life           | instant   |      493 |    27 | 5.48 % |
| Frostbolt             | 2.44 s    |      464 |    37 | 7.97 % |
| Searing Pain          | 1.51 s    |      313 |    19 | 6.07 % |
| Incinerate            | 2.00 s    |      203 |    14 | 6.90 % |
| Curse of the Elements | instant   |      153 |     6 | 3.92 % |
| Arcane Blast          | 1.46 s    |       98 |     7 | 7.14 % |
| Mind Flay             | channel   |       90 |     7 | 7.78 % |
| Immolate              | 1.51 s    |       89 |     7 | 7.87 % |
| Drain Soul            | channel   |       82 |     4 | 4.88 % |

- Soulrip Staff: the proc logs 350 to 966 ms after a lone landing (10th to 90th percentile of 279, median 646 ms), the
  flight of a missile at the row's speed of 35.
- Soulrip Staff: no two procs of a wearer are closer than 1,005 ms, the row's 1 s cooldown.
- Soulrip Staff: of 459 procs, 13 miss or are resisted and 51 crit.
- Soulrip Staff: a non-crit hit reads 82 to 135 before mitigation. The row's 98 at a variance of 0.33 gives 82 to
  114, so the lowest hits hold no spell power. What raises the hits above 114 is not broken down.
- Soulrip Staff: Forlorn Sentinel 260451 and Doomed Naturalist 260455 take 3 times as much (336 to 363 on 3 hits).
  The 24 other creatures hit 4 or more times take the base damage. Among them are the living night elves Tracker
  Stillwind 250074 (109 hits), Elder Minderel 253861, Huntress Aelandra 254160 and Huntress Sylandris 254161.
- Soulrip Staff: 92 of 462 procs log a `leech` of 98 mana from the target to the wearer. The others hit targets with no
  mana. This count takes every Soulrip hit in the reports, 3 more than the fights above hold.
- Soulrip Staff: an instant Shadow Bolt read 0 procs on 65 lone landings and Curse of Recklessness 0 on 43. The counts
  are small and the gap is not explained.

## Prism of Duality (278304)

- Proc: trigger 1308128 casts Nature 1308131 or Arcane 1308132
- Rate: 2.55 PPM, observed

308 procs on 4,541 rolls in 3,332 runs, 7 wearers: 2.535 a minute [2.27, 2.86], which rounds to 2.55. Observed: the
interval is wider than 10% either side.

| Model                         | Fit                | Log-likelihood |
| ----------------------------- | ------------------ | -------------: |
| Procs per minute on cast time | 2.535 [2.27, 2.86] |         −988.9 |
| Flat chance per landing       | 6.78 %             |         −997.7 |

| Class   | Wearers | Rolls | Procs | Procs per minute |
| ------- | ------: | ----: | ----: | ---------------: |
| Mage    |       2 | 1,794 |   132 |             2.56 |
| Warlock |       1 | 1,194 |    72 |             2.34 |
| Priest  |       2 |   885 |    53 |             2.40 |
| Shaman  |       2 |   668 |    51 |             2.97 |

Runs of one landing, by the cast time the roll is priced on:

| Cast time        | Landings | Procs |  Chance | Procs per minute |
| ---------------- | -------: | ----: | ------: | ---------------: |
| 1.5 s or instant |    1,703 |   113 |  6.64 % |             2.65 |
| 1.5 to 2.2 s     |      599 |    41 |  6.84 % |             2.66 |
| 2.2 to 2.8 s     |       83 |    11 | 13.25 % |             3.25 |
| Over 2.8 s       |       44 |    10 | 22.73 % |             4.24 |

Runs of one landing, by ability, for those with 70 or more:

| Ability           | Cast time | Landings | Procs |  Chance |
| ----------------- | --------- | -------: | ----: | ------: |
| Mind Flay         | channel   |      274 |    18 |  6.57 % |
| Searing Pain      | 1.50 s    |      265 |    14 |  5.28 % |
| Arcane Blast      | 1.48 s    |      252 |    21 |  8.33 % |
| Lightning Bolt    | 1.50 s    |      227 |    20 |  8.81 % |
| Shadow Word: Pain | instant   |      185 |    17 |  9.19 % |
| Wrack             | instant   |      141 |     6 |  4.26 % |
| Corruption        | instant   |      137 |     7 |  5.11 % |
| Flame Shock       | instant   |       92 |     5 |  5.43 % |
| Fire Blast        | instant   |       91 |     8 |  8.79 % |
| Bane of Agony     | instant   |       86 |     8 |  9.30 % |
| Pyroblast         | 1.48 s    |       78 |     2 |  2.56 % |
| Siphon Life       | instant   |       76 |     5 |  6.58 % |
| Frostbolt         | 2.46 s    |       72 |    10 | 13.89 % |

- Prism of Duality: 216 of 459 procs are the Nature 1308131 and 243 the Arcane 1308132, one in two each (47 %, 95 %
  interval 42 % to 52 %).
- Prism of Duality: the Arcane logs 15 to 41 ms after a lone landing (10th to 90th percentile of 89, median 27 ms).
  The Nature is a missile and logs 382 to 1,002 ms after (median 643 ms).
- Prism of Duality: the two closest procs of a wearer are 274 ms apart, above the row's 100 ms cooldown.
- Prism of Duality: of 459 procs, 22 miss or are resisted and 64 crit.
- Prism of Duality: a non-crit hit of either spell reads 122 to 191 before mitigation. The rows' 154 at a variance of
  0.4 gives 123 to 185, so the lowest hits hold no spell power.
- Prism of Duality: these creatures take 3 times as much (372 to 552): Tracker Stillwind 250074 (96 hits), Elder
  Minderel 253861, Druid of the Talon 270764, Huntress Sylandris 254161, Huntress Aelandra 254160, Blackthorne Sentinel
  270731, Sylvestris Dusksong 257638, Priestess of the Moon 263294, Forlorn Sentinel 260451 and Doomed Naturalist 260455.
- Prism of Duality and Soulrip Staff: Forlorn Sentinel 260451 and Doomed Naturalist 260455 take both items' factors.
- Prism of Duality: Vaelorian 250081 takes 3 times as much on 7 hits and the base damage on 2, and Fragmented Soul
  256819 on 3 and 1. What changes between those hits is not known.
- Prism of Duality: the 15 other creatures hit 4 or more times take the base damage: Druid of the Claw 270765,
  furbolgs, spiders, giants, elementals, totems and the bosses Kathris 250077, Ancient of Decay 250076, Basaltus
  250080, Astraea 261790, Amethrax 259907 and Well of Sorrow 259866. A Legashi satyr takes the base damage on 1 hit.
- Prism of Duality: Vampiric Embrace read 0 procs on 43 lone landings and Devouring Plague 1 on 68. The counts are
  small and the gap is not explained.

## What does not roll

Counted on landings with no other landing of the wearer within 1.3 s, a proc within 1.3 s after:

- Melee swings: 0 of 289 for the two items together.
- Wand Shoot: 0 of 210.
- Missed and fully resisted spells: 3 of 812. A debuff the wearer applied in the same second can account for the 3.

## Reports

Code and fights, by report start.

Soulrip Staff: gpG7nvhfyV1NRZKk/104-105,108,135, hLak2mjrxFGp78Vv/5, JQY4DZrCqTGH16Rf/22, FhgHZC9GyWKLA1P4/1-50,
9BTVLpNn6c7PAgxz/1-46, 1XjhPmgwt6xBkWMz/27-51, zkpnJyqd7M9YAB3m/54, hnvMr1JWLaHNXd4f/1-79, 1R3Dqgz7An8CjQwX/19-72,
yPTcJRXa6qHwjNhv/1-5, aqfWXhvFpBrzNQnj/1-25

Prism of Duality: A8GWBw3jmQ2HFf9k/9-30,33-40, 3hXa6K2WRYdPmA9t/68-72, BcJFLtzyfTn1dmW7/1-18, 1PXtg8Qf4wnaKTDF/62-77,
mG4Ay7RrPbaNL8pY/29-41, ngKmDvyAXC3k6raT/1-70, wWQrVADzpd3n4Y1B/1-28
