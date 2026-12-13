# EV-0297: Soulrip Staff and Prism of Duality procs

- Claim: Soulrip Staff 278229's Soulrip 1307315 and Prism of Duality 278304's 1308128 each roll once for each enemy a
  harmful spell the wearer casts lands on, priced in procs per minute on the cast time of the cast behind the hit, at
  least 1.5 s. The rates are 2.1 for Soulrip Staff and 2.8 for Prism of Duality, both observed. Soulrip Staff also
  rolls once for each enemy in the area as Rain of Fire or Blizzard is cast, and Hellfire rolls nothing. An area
  channel rolls no Prism of Duality proc. Prism of Duality casts Nature 1308131 or Arcane 1308132, one in two each.
  Its 3 times as much reaches night elves, living and undead. Soulrip's reaches only the undead, and its drain moves
  98 mana from a target that has mana to the wearer.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), every wearer in the 8,515 reports a scan
  of the report index reached by 2026-12-12 23:47 UTC, listed with the fights each wearer had the item on under
  §Reports; 38 reports and 27 wearers of the staff, 29 reports and 25 wearers of the trinket. The index serves the
  newest 2,500 reports of a zone, so zones 3001 to 3003 are not complete. The sweep analyzer's count under §Sweep
  analyzer took its own list of the same zones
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
blows. For Prism of Duality also leave out the five debuffs under §What does not roll.

Soulrip 1307288 and the Nature 1308131 are missiles, so a proc logs up to 1.2 s after the hit that rolled it. Group a
wearer's landings into runs. A new run starts after 1.3 s with no landing. Give each proc to the run it lands in or
within 1.3 s after. Keep a run only when the wearer logs something else on each of its targets 1.3 s or more after the
landing. The target then outlived the flight, and a proc on it could not be lost. Drop a run that holds a landing
with no cast of its own in the log, which is a spell fired as a proc. A run with two landings within 10 ms of each other
is an area run and stays out of the fit.

Price each roll on the median cast time of its ability across the wearers, at least 1.5 s. The fit is the procs over
the summed cast times. The interval resamples the wearers. Where several raid members logged one wearer, keep each
stretch of time once, from the report with the most procs. That dropped 32 copies of a wearer whole and cut 13.

## Sweep analyzer

A second count ran the spell side of the sweep analyzer (EV-0136 §Method) on every caster wearer its list of zones
3001 to 3006 holds from 2026-12-09. It prices each spell hit on each target on the hit's own logged cast time, at
least 1.5 s, and resamples the players.

|                           | Soulrip Staff      | Prism of Duality   |
| ------------------------- | ------------------ | ------------------ |
| Players, runs             | 39, 47             | 22, 29             |
| Procs on rolls            | 2,369 on 43,927    | 2,709 on 37,122    |
| All hits                  | 2.095 [2.02, 2.18] | 2.825 [2.74, 2.93] |
| Lone spell hits           | 2.03 [1.79, 2.24]  | 2.71 [2.40, 3.03]  |
| Short window              | 2.07 [1.77, 2.37]  | 2.80 [2.32, 3.25]  |
| Cast time over flat, logL | +5.1 [+0.6, +11.2] | +8.6 [+1.6, +15.6] |

The short window is the drain on targets with mana for Soulrip Staff, which logs 0 to 24 ms after its hit, and twice
the instant Arcane 1308132 for Prism of Duality.

## Soulrip Staff (278229)

- Proc: trigger 1307315 casts Soulrip 1307288
- Rate: 2.1 PPM, observed

The sweep analyzer reads 2.095 a minute [2.02, 2.18] on 39 players, which rounds to 2.1. This file's count reads
1.913 [1.81, 2.03] on 1,103 procs, 21,920 rolls, 18,334 runs and 27 wearers, and 1.96 [1.83, 2.11] on its 15,786
runs of one landing (812 procs). Observed: the two counts differ by 9%, and the proc travels, so no count has a short
window around every roll.

| Model                         | Fit                | Log-likelihood |
| ----------------------------- | ------------------ | -------------: |
| Procs per minute on cast time | 1.913 [1.81, 2.03] |        −4094.2 |
| Flat chance per landing       | 5.03 %             |        −4103.2 |

| Class   | Wearers |  Rolls | Procs | Procs per minute |
| ------- | ------: | -----: | ----: | ---------------: |
| Warlock |      15 | 14,416 |   719 |             1.98 |
| Mage    |       6 |  4,542 |   259 |             1.88 |
| Priest  |       5 |  2,857 |   123 |             1.72 |
| Druid   |       1 |    105 |     2 |             0.61 |

Runs of one landing, by the cast time the roll is priced on:

| Cast time        | Landings | Procs | Chance | Procs per minute |
| ---------------- | -------: | ----: | -----: | ---------------: |
| 1.5 s or instant |   12,229 |   586 | 4.79 % |             1.92 |
| 1.5 to 2.2 s     |    2,497 |   143 | 5.73 % |             2.22 |
| 2.2 to 2.8 s     |    1,026 |    81 | 7.89 % |             1.90 |
| Over 2.8 s       |       34 |     2 | 5.88 % |             1.21 |

Runs of one landing, by ability, for those with 200 or more:

| Ability               | Cast time | Landings | Procs | Chance |
| --------------------- | --------- | -------: | ----: | -----: |
| Wrack                 | instant   |    3,002 |   137 | 4.56 % |
| Corruption            | instant   |    2,378 |   129 | 5.42 % |
| Bane of Agony         | instant   |    1,911 |    98 | 5.13 % |
| Searing Pain          | 1.50 s    |    1,250 |    71 | 5.68 % |
| Siphon Life           | instant   |    1,197 |    55 | 4.59 % |
| Frostbolt             | 2.50 s    |      955 |    73 | 7.64 % |
| Shadow Word: Pain     | instant   |      808 |    30 | 3.71 % |
| Mind Flay             | channel   |      776 |    34 | 4.38 % |
| Arcane Blast          | 1.50 s    |      434 |    22 | 5.07 % |
| Curse of the Elements | instant   |      380 |    15 | 3.95 % |
| Immolate              | 1.50 s    |      364 |    24 | 6.59 % |
| Curse of Recklessness | instant   |      263 |    12 | 4.56 % |
| Devouring Plague      | instant   |      223 |     7 | 3.14 % |
| Incinerate            | 2.00 s    |      223 |    16 | 7.17 % |
| Drain Soul            | channel   |      206 |    11 | 5.34 % |
| Shadow Bolt           | instant   |      204 |     2 | 0.98 % |

- Soulrip Staff: the proc logs 298 to 957 ms after a lone landing (10th to 90th percentile of 836, median 646 ms), the
  flight of a missile at the row's speed of 35.
- Soulrip Staff: two pairs of a wearer's procs log 16 and 865 ms apart, and every other pair 1,005 ms or more, the
  row's 1 s cooldown. The proc travels, so two rolls a second apart can log closer.
- Soulrip Staff: of 1,454 procs, 56 miss or are resisted and 181 crit.
- Soulrip Staff: a non-crit hit reads 82 to 141 before mitigation. The row's 98 at a variance of 0.33 gives 82 to
  114, so the lowest hits hold no spell power. What raises the hits above 114 is not broken down.
- Soulrip Staff: Forlorn Sentinel 260451, Doomed Naturalist 260455 and 14 kinds of Stratholme undead take 3 times as
  much (257 to 363 on 25 hits). The 61 other creatures hit 4 or more times take the base damage. Among them are the
  living night elves Tracker Stillwind 250074 (178 hits), Baelin Ashleaf 250084, Druid of the Talon 270764, Elder
  Minderel 253861, Sylvestris Dusksong 257638, Huntress Aelandra 254160 and Huntress Sylandris 254161.
- Soulrip Staff: 233 of 1,402 procs log a `leech` of 98 mana from the target to the wearer. The others hit targets with
  no mana. This count takes each wearer's Soulrip hits once, with the fights the fit leaves out.
- Soulrip Staff: an instant Shadow Bolt reads 2 procs on 204 lone landings. The gap is not explained.

## Prism of Duality (278304)

- Proc: trigger 1308128 casts Nature 1308131 or Arcane 1308132
- Rate: 2.8 PPM, observed

The sweep analyzer reads 2.825 a minute [2.74, 2.93] on 22 players, on the boundary of 2.8 and 2.85 and rounded down.
This file's count reads 2.666 [2.51, 2.85] on 1,389 procs, 19,067 rolls, 14,880 runs and 25 wearers, and 2.72
[2.50, 2.93] on its 11,771 runs of one landing (865 procs). Observed: the two counts differ by 6%, and the Nature
travels.

| Model                         | Fit                | Log-likelihood |
| ----------------------------- | ------------------ | -------------: |
| Procs per minute on cast time | 2.666 [2.51, 2.85] |        −4497.2 |
| Flat chance per landing       | 7.28 %             |        −4519.7 |

| Class   | Wearers | Rolls | Procs | Procs per minute |
| ------- | ------: | ----: | ----: | ---------------: |
| Mage    |       6 | 5,968 |   477 |             2.82 |
| Warlock |       5 | 5,652 |   362 |             2.54 |
| Priest  |       5 | 3,014 |   198 |             2.63 |
| Druid   |       4 | 2,792 |   231 |             2.74 |
| Shaman  |       5 | 1,641 |   121 |             2.45 |

Runs of one landing, by the cast time the roll is priced on:

| Cast time        | Landings | Procs |  Chance | Procs per minute |
| ---------------- | -------: | ----: | ------: | ---------------: |
| 1.5 s or instant |    8,405 |   588 |  7.00 % |             2.80 |
| 1.5 to 2.2 s     |    2,408 |   160 |  6.64 % |             2.38 |
| 2.2 to 2.8 s     |      842 |    97 | 11.52 % |             2.83 |
| Over 2.8 s       |      116 |    20 | 17.24 % |             3.17 |

Runs of one landing, by ability, for those with 200 or more:

| Ability           | Cast time | Landings | Procs |  Chance |
| ----------------- | --------- | -------: | ----: | ------: |
| Wrack             | instant   |    1,130 |    68 |  6.02 % |
| Corruption        | instant   |    1,086 |    76 |  7.00 % |
| Mind Flay         | channel   |      942 |    70 |  7.43 % |
| Lightning Bolt    | 2.00 s    |      916 |    78 |  8.52 % |
| Shadow Word: Pain | instant   |      848 |    55 |  6.49 % |
| Bane of Agony     | instant   |      837 |    63 |  7.53 % |
| Searing Pain      | 1.50 s    |      819 |    33 |  4.03 % |
| Starfire          | 2.43 s    |      668 |    76 | 11.38 % |
| Arcane Blast      | 1.49 s    |      634 |    42 |  6.62 % |
| Siphon Life       | instant   |      587 |    37 |  6.30 % |
| Wrath             | 1.46 s    |      403 |    20 |  4.96 % |
| Scorch            | 1.50 s    |      360 |    31 |  8.61 % |
| Insect Swarm      | instant   |      321 |    22 |  6.85 % |
| Fire Blast        | instant   |      291 |    33 | 11.34 % |
| Moonfire          | instant   |      277 |    16 |  5.78 % |
| Devouring Plague  | instant   |      259 |    19 |  7.34 % |
| Pyroblast         | 1.50 s    |      224 |    19 |  8.48 % |

- Prism of Duality: 1,064 of 2,203 procs are the Nature 1308131 and 1,139 the Arcane 1308132, one in two each (48 %,
  95 % interval 46 % to 50 %).
- Prism of Duality: the Arcane logs 8 to 42 ms after a lone landing (10th to 90th percentile of 468, median 26 ms).
  The Nature is a missile and logs 336 to 964 ms after (10th to 90th percentile of 424, median 606 ms).
- Prism of Duality: three pairs of a wearer's procs log in the same millisecond, a Nature in flight beside an Arcane.
- Prism of Duality: of 2,203 procs, 92 miss or are resisted and 310 crit.
- Prism of Duality: a non-crit hit of either spell reads 122 to 202 before mitigation on mages, warlocks, priests
  and shamans, and 150 to 222 on druids. The rows' 154 at a variance of 0.4 gives 123 to 185, so the lowest hits
  hold no spell power.
- Prism of Duality: these creatures take 3 times as much on every hit (368 to 667): Tracker Stillwind 250074 (238
  hits), Mave Whisperwind 250085 (163), Druid of the Talon 270764 (102), Elder Minderel 253861 (78), Huntress
  Sylandris 254161, Sylvestris Dusksong 257638, Huntress Aelandra 254160, Lady Starsong 250083, Elder Sendariel
  250082, Priestess of the Moon 263294, Blackthorne Huntress 256490, Blackthorne Ranger 265272 and 256506, Blackthorne
  Sentinel 265271, 270731 and 256481, and Forlorn Sentinel 260451.
- Prism of Duality and Soulrip Staff: Forlorn Sentinel 260451 and Doomed Naturalist 260455 take both items' factors.
- Prism of Duality: five creatures take 3 times as much on some hits and the base damage on the others: Baelin
  Ashleaf 250084 (14 and 99), Vaelorian 250081 (19 and 7), Druid of the Claw 256478 (4 and 16), Fragmented Soul 256819
  (6 and 7) and Doomed Naturalist 260455 (6 and 5). What changes between those hits is not known.
- Prism of Duality: the 52 other creatures hit 4 or more times take the base damage: Druid of the Claw 270765,
  furbolgs, spiders, giants, elementals, totems, Onyxia 10184 and her guards, and the bosses Kathris 250077, Nythus
  the Dreambound 250078, Ancient of Decay 250076, Basaltus 250080, Astraea 261790, Amethrax 259907 and Well of Sorrow 259866.

## Area channels

Counted on a wearer's casts with no other landing of theirs within 1.4 s either side, a proc within 1.4 s after the
cast. The enemies are those the channel damages in the 2.2 s after the cast.

| Item             | Channel      | Casts | Enemies | Procs |
| ---------------- | ------------ | ----: | ------: | ----: |
| Soulrip Staff    | Rain of Fire |    91 |     396 |    16 |
| Soulrip Staff    | Blizzard     |    32 |     141 |     7 |
| Soulrip Staff    | Hellfire     |   337 |   1,477 |     0 |
| Prism of Duality | Hurricane    |   100 |     510 |     0 |
| Prism of Duality | Hellfire     |    81 |     344 |     0 |
| Prism of Duality | Blizzard     |    17 |     103 |     0 |
| Prism of Duality | Rain of Fire |    13 |      52 |     0 |

- Soulrip Staff: the 23 procs log 219 to 967 ms after the cast, before the channel's first damage (1 s after a
  Blizzard cast, 1.6 to 2 s after a Rain of Fire cast). Four procs log in the 3 s before those casts.
- Soulrip Staff: 2.1 a minute on 1 s for each enemy, as EV-0115 prices these casts, gives 13.9 procs on the 396
  enemies of Rain of Fire and 4.9 on the 141 of Blizzard. One roll a cast on 1.5 s gives 4.8 and 1.7.
- Prism of Duality: 2.8 a minute on 1 s for each enemy gives 47 procs on the 1,009 enemies.
- Hellfire's cast lands on no enemy, and its Hellfire Effect hits are fired as procs (EV-0115).

## What does not roll

Counted on landings with no other damage landing of the wearer within 1.3 s, a proc within 1.3 s after:

- Melee swings: 1 of 543 for the two items together.
- Wand Shoot: 1 of 452.
- Missed and fully resisted spells: 20 of 2,904. A debuff the wearer applied in the same second can account for
  these.

Prism of Duality reads 0 procs on 496 lone landings of five debuffs: Vampiric Embrace 0 of 130, Curse of Weakness 0
of 126, Curse of the Elements 0 of 125, Bane of Doom 0 of 66 and Curse of Recklessness 0 of 49. Its other landings'
7 % gives 35. Soulrip Staff rolls on them: Vampiric Embrace 16 of 164, Curse of Weakness 8 of 103, Curse of the
Elements 15 of 380, Curse of Recklessness 12 of 263 and Bane of Doom 1 of 47.

Prism of Duality rolls on a debuff that deals damage over time as it lands with no damage. On landings with no
damage landing and no other debuff of the wearer within 1.3 s: Corruption 84 of 2,040, Wrack 65 of 2,055, Bane of
Agony 59 of 1,525, Siphon Life 36 of 960 and Insect Swarm 26 of 577. Bane of Doom deals its damage in one tick a
minute later and reads 1 of 81 on that count, which decides nothing: Corruption's 4.1 % gives 3.

## Reports

Code and fights, by report start.

Soulrip Staff: gpG7nvhfyV1NRZKk/104-105,108,135, MAxtbPRgJB6YHV1v/1-27, 8m6wGNf2c9b3FDM1/5, JQY4DZrCqTGH16Rf/22,
FhgHZC9GyWKLA1P4/1-50, T4j2CBWV7HPfcaxX/67-75, xfyQbq3GR2j6zJMF/1-36, HbtjXZJnMgGmC2a1/1-10, VJqnAN1xamFj4yk3/1-188,
pmVk86RQzjMTNqtg/135-206, FKxkC6WwDAbjmqXc/1-39, R7Q2pJAhKkf6WNdC/1-3,40,45,53, ApwD2XNCzvW8VG3J/33-84,
XFtmwfV98kGvJC3q/1-49, vxqD7bYwMXhNHnpF/7, RpWZHGJDcNB2Yv8h/2, RgVhXwxNtbrnWG2Z/5, 7yrRhdNmJxTAqPD4/1-57,
9BTVLpNn6c7PAgxz/1-46, TxX37fjM9nvQkNPw/22,24-26,28, mKj3cL2BvtTkDW4g/81-88, 1XjhPmgwt6xBkWMz/27-51,
8L9P6Zt7XWdxAwbk/1-42, Ag3VrtJF6j8BTvCm/54, hnvMr1JWLaHNXd4f/1-79, 1R3Dqgz7An8CjQwX/19-72, pNrynt1JGYwWcbRX/38-51,
yPTcJRXa6qHwjNhv/1-5, aqfWXhvFpBrzNQnj/1-25, 4nhxy2JrmM1PYjFX/1-50, 89RG1p6zvWJNdk2X/1-39, H4YdfcAtvR7VF1Da/17,35,
TWpdGYygcK8kvzM3/1-28, 98n2wG7a1ZWdBfYx/1-6, 9QAXNrnMpvcy24JY/2-3,6-15,40-69, qGcM2gw7fbvhNZ4K/1-4,
FaZJdMPn6BVyKqHf/1-51, qM17xfGRX9YpVhar/1-10

Prism of Duality: A8GWBw3jmQ2HFf9k/9-30,33-40, 43BaKRM2gZJ8cTwp/1-202, 3hXa6K2WRYdPmA9t/68-72, 2yWxTHjXm9JPY4NL/3-40,
Kw9JaMfc6PWhr3Bk/1-3, dhGTZLx48r9cpjzt/13, nwQPhHtv4Z8gVxaF/1-102, BGkZh43d2W8KJbCP/1-42, my4DbNpCrgz8a6jT/1-39,
dZkLybTCA7zgtKfj/69, aCrnF2NjyQp1mvcH/15, QyZtJ2FRwap8Mh3v/16-17, 92xM1m64vJfZrnyW/1-15, BcJFLtzyfTn1dmW7/1-18,
NYRTznjhXg1trxyG/65-78, 9czTW6Ytq34M8hVn/1-45, jrYPx8NTDGbRw7tk/1-5, 1PXtg8Qf4wnaKTDF/62-77, mG4Ay7RrPbaNL8pY/29-41,
ngKmDvyAXC3k6raT/1-70, wWQrVADzpd3n4Y1B/1-28, 3J1cfDwXVr82Lbph/22-35, mgT7VjYhkG3CRzpy/11-20,36-54,
Xf9PdYmNTK4n12Aq/1-72, fvAmwXa1VFpdC8z7/30,32,41,43,47,49-50,53,55, CpZ3Vhw6mYGfgNJF/28-54, KwP96yGVrnZxtTjR/25-57,
RWcf2yAgm6K1d9Vr/1-5, 4bPtaG21VAXwY8CF/8-23
