# EV-0297: Soulrip Staff and Prism of Duality procs

- Claim: Soulrip Staff 278229's Soulrip 1307315 and Prism of Duality 278304's 1308128 each roll once for each enemy a
  harmful spell the wearer casts lands on, priced in procs per minute on the cast time of the cast behind the hit, at
  least 1.5 s. The rates are 2 for Soulrip Staff and 2.6 for Prism of Duality, both measured. Soulrip Staff also
  rolls once for each enemy in the area as Rain of Fire or Blizzard is cast, and Hellfire rolls nothing. An area
  channel rolls no Prism of Duality proc. Prism of Duality casts Nature 1308131 or Arcane 1308132, one in two each.
  Its 3 times as much reaches night elves, living and undead. Soulrip's reaches only the undead, and its drain moves
  98 mana from a target that has mana to the wearer.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), every wearer in the 8,515 reports a scan
  of the report index reached by 2026-12-12 23:47 UTC, listed with the fights each wearer had the item on under
  §Reports; 38 reports and 27 wearers of the staff, 29 reports and 25 wearers of the trinket. The index serves the
  newest 2,500 reports of a zone, so zones 3001 to 3003 are not complete
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-12
- Pull request: #1548
- Later count: Soulrip Staff's and Prism of Duality's rates, §Count of the 2026-12-01 to 2026-12-19 reports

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

## Soulrip Staff (278229)

- Count: §Count of the 2026-12-01 to 2026-12-19 reports for the rate
- Proc: trigger 1307315 casts Soulrip 1307288
- Rate: 2 PPM, measured

§Count of the 2026-12-01 to 2026-12-19 reports gives the rate. The tables and findings below come from this file's first
count, on its runs of one landing.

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

- Count: §Count of the 2026-12-01 to 2026-12-19 reports for the rate
- Proc: trigger 1308128 casts Nature 1308131 or Arcane 1308132
- Rate: 2.6 PPM, measured

§Count of the 2026-12-01 to 2026-12-19 reports gives the rate. The tables and findings below come from this file's first
count, on its runs of one landing.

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
- Soulrip Staff: 2 a minute on 1 s for each enemy, as EV-0115 prices these casts, gives 13.2 procs on the 396 enemies
  of Rain of Fire and 4.7 on the 141 of Blizzard. One roll a cast on 1.5 s gives 4.6 and 1.6.
- Prism of Duality: 2.6 a minute on 1 s for each enemy gives 44 procs on the 1,009 enemies.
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

## Cast-time check

- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006 and zone 3000), every wearer whose stream
  the log store held on 2026-12-16: 91 reports for Soulrip Staff and 76 for Prism of Duality, listed below
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC, and 1.60.1.71427, which they listed
  from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix each player ran is not recorded. The window
  spans the 16 December class tuning (push 115073), and this check does not split it
- Date: 2026-12-09 to 2026-12-16
- Pull request: #1641

This check is a second count, and it shares no code with the first. `castppm.py` in
`requests/forever-raid-ppm-rounds-1216` in the log parser's folder runs it.

1. Take only the fights whose CombatantInfo lists the item.
2. Count as a roll each direct landing on an enemy by a single-target spell the wearer cast. Its cast logs within
   3.5 s before it. Leave out ticks, misses, resists and immunes, channels and area spells, melee swings and wand
   Shoot.
3. Price each roll on the median time from its ability's begincast to its cast for that wearer, at least 1.5 s.
4. Count a proc when it lands on a roll's target 0 to 1.3 s after the roll. Both items' procs are missiles.
5. Divide the procs by the summed prices over 60. Take the interval from 2,000 draws that resample the players.

§Cast-time floor fits these rolls.

Soulrip Staff: 1KjQFypMtVJa7Dr6; 21qWgNwHvLXFrPCh; 36YcTDpMjQrvbBy4; 3G9H4JZPyvbX8gn6; 3W6TRVA8CGx1t72J; 49yBR6QDbnK1YZXv;
4G1K67gnJyHLD8qv; 4TKLgJy39WGhXcbf; 8J2KdwpHG47CFWD9; 8NcWbxGKvBJt4LAz; 8pm3r6JYHycwV1gN; 9BTVLpNn6c7PAgxz;
ADYjxJdPRnk6c7ap; ApwD2XNCzvW8VG3J; Atc6G8kh1YCyTmR9; B2P4yhWTVQKfx7ZX; BQj34NC1kcqPFMbK; BZmKvpaqyNw1T4Xt;
BbWn83rKTM4qkXvg; CRGyQPZv92hVd7fM; CzRwFWtpBdcjkyq3; DcJrHZ9MX6aCAYVb; Dt38dvrRCxb6y1gn; Dw61nxKFPkhpQbBH;
FKxkC6WwDAbjmqXc; FNdZQVBG9DJKaAzt; FQgtf8jTA6HcaNW4; FhgHZC9GyWKLA1P4; HbtjXZJnMgGmC2a1; JAyMagdVT8FDvm6f;
JQY4DZrCqTGH16Rf; KNDpYcgftFv6Aj7w; L2rJnBVR6ag1tA9b; MAxtbPRgJB6YHV1v; NBtw86cVTyCJdzqj; PKJGandD4ZzxgF6L;
PWdB3X1LAKyFzZGm; PhBHXjvd4pbL9GDC; QDfFLVXN9ca1nbJ6; QpqHh3BCMAk7Jfw8; R7Q2pJAhKkf6WNdC; RJzQWtFX8yCr6vTG;
Rd2qY49gc1JAPBVk; RgVhXwxNtbrnWG2Z; RpWZHGJDcNB2Yv8h; RtfY93Jq4k6pA7PF; T4j2CBWV7HPfcaxX; TNBW7P9nvQJYK8Xm;
Tj31JDBmngRNGXYb; TkdKvcHrXFfBD3zy; VRJHqCBTLtwZxb8g; Vz9AMgKkaYThdG7W; WD9bjNrGZd6Rxv7w; WPkDdcMTJbRhBgZj;
XFtmwfV98kGvJC3q; XWY7c3jkDLCnvrRJ; Yk9PjT6DgnMaLhJy; Z19C2pcWHyTKYhMx; ZW3Bp7C8VTvDqxkh; c2q89YkdaV6CZKDy;
cCk3XhjyHf78PZBx; cQm6bX2g7TwxCy1K; da6BkXHnycGQfFJx; gpG7nvhfyV1NRZKk; h7FdYyQgx9b1WamH; hLak2mjrxFGp78Vv;
hZD97tJ83mXfYpgT; jZJH9FnW62hCpcXz; p1kJh7dTMVgFrxyw; pBcyj7kFhVgf31rQ; pDg6Hfw8LrVNTaZ2; ptw9gVNmjxhzPyvY;
q1xYJwfArmWz4DLH; qF2r6Ldva9ZxNKjW; qcfZkdyQ9KzbvgpY; rkBT6mWpnJRMgZt7; tHTvfL2aBY1d4CKM; tgacL1RnmzXjCNGd;
tmNJkQP941Kwhz3W; v9ch3DB4y7QxXWbF; v9dPbG7rnYqVLK84; vAga6VZ49mkr7X3n; vPq8fzBb2D4Vcgjp; vXbjQqrKN28thPad;
vxqD7bYwMXhNHnpF; wJgRBD4Ptv28YHx6; xNMZAmKJLfBVQgW8; xfyQbq3GR2j6zJMF; zQjZMW4Jd7rDfv1p; zVwXTNBJZv1f2AHW;
zxVL2q198vBdnYy6.

Prism of Duality: 2ZAKmThfRkb1aBCd; 2yWxTHjXm9JPY4NL; 3hXa6K2WRYdPmA9t; 43BaKRM2gZJ8cTwp; 61xbmMvza2rFy8wK; 8BLJTG2hw1vkYDZq;
8cn9WtBjxPJdywaz; 92xM1m64vJfZrnyW; 9RdypbBkzFPvQJK4; 9mQr1d7kc3pNghjR; 9qCFAZcyPRaMLzpr; A1gMR6QP9XFrJGvY;
AYJGDj9M3Xyr4fHb; BGkZh43d2W8KJbCP; BVtAkLNYDZwQCc48; CAKtWMDcmq72HVaj; DaH2vZt3FbLJKWBn; FZdpGM8VAnaLfqHD;
Fhkwxgnp4BdRPGKC; GJXjR3ZdfLyMcVCx; HNfZ4cMW8B9YdGLP; JkxRa7yTcb62N4PX; KYkpGdmtFAjcTyWn; Kw9JaMfc6PWhr3Bk;
Ngqw7TmKz6AYVkXW; NhbrkJc87RLFXVDt; P4Qntwcyzk2X9fmg; PYwCLMcq8TgJr1D6; QV1f6NAky8KMX9ZG; QtBCqYXHGpcrwD1d;
QzqDT917tKZnpFBN; RmfT2DcY8tJXnC1Q; RqxWQK4F7nYwVhXM; T6cV2d8xXGMrWBCQ; TXGHCavbMBmqrZgD; VP3vWwkTMYGdKCay;
VyFt4anPAZ6QxcBG; WMBGCcr8P9417QNg; WTLhx4GdwCFzctNj; XLfZQNMjTqdWG1ka; YLAzxMaP1nC2TvjH; YQMd79ZbDxvNprR4;
YW4ayTjqCR1rAGvH; YmrDkTGQ7hz9NbyP; aCrnF2NjyQp1mvcH; b8MAP4q9KDg1VXJj; bNABhTc7Pp16xg2C; bjFcBLW2wgXDyxHP;
dZkLybTCA7zgtKfj; dhGTZLx48r9cpjzt; drCBXDzZG6R8bftc; g6RjzfaKGxdYwW3F; gm3GzAvVJRLtc4fk; gmw7RDh2LjPJZ1r8;
hZtYdQWy1D6k7w4L; hmAPHV2NCDZ7brMg; j3G8PXqCbadK1Vgk; j3PLYkmXTH6yfhz1; jRktz1m4JTPwC2Fb; nPbJ2GVvQg1rZHaM;
nmAC18YKMkxDQFrz; nwQPhHtv4Z8gVxaF; pQbjyd68Hcm4aBA9; pZaVBAb4jd912kJm; qarmR9JQhXdHfCTt; qckp28KxvbjN3FRr;
qmPRATDGgN7V4jL1; v7H9B4WfPDTw2zKA; v7b6jwn8yzJkAg9C; vHFX4Mn2pdx3V1kr; wHYAqjPdXzgG86hW; xgMKtPbBYCAw7QZj;
y4tD3jdRbpGMxQvc; yDbzTN9r4jhfZMp7; yRF4hAgXaKWZbx9B; zxdDTWtCfApkKPnJ.

## Cast-time floor

`castfloor.py` in the same folder takes the rolls and procs of §Cast-time check and finds the shortest cast time a roll
is priced on.

1. Price each roll at R times the larger of its cast time and the floor, over 60. Take the cast time from the game
   files, and in a second run from the wearer's logged median.
2. Give a proc to the last roll on its target 0 to 1.3 s before it.
3. Fit R by maximum likelihood for each floor.

|  Floor | Soulrip Staff, game files | Prism of Duality, game files | Soulrip Staff, logged | Prism of Duality, logged |
| -----: | ------------------------- | ---------------------------- | --------------------- | ------------------------ |
|  1.0 s | 1.82, -6400.8             | 2.29, -10372.7               | 2.41, -6295.5         | 3.10, -10138.7           |
|  1.5 s | 1.74, -6325.8             | 2.15, -10199.7               | 2.22, -6212.9         | 2.81, -9997.2            |
| 1.75 s | 1.64, -6291.4             | 2.02, -10140.1               | 2.01, -6203.7         | 2.53, -9985.0            |
|  2.0 s | 1.55, -6269.9             | 1.91, -10103.5               | 1.83, -6203.6         | 2.30, -9988.6            |

Each cell gives the fitted procs per minute and the log-likelihood. Soulrip Staff holds 1,683 procs on 25,818 rolls,
Prism of Duality 2,892 on 35,597.

- Floor: a floor of 1.5 s fits far better than 1 s on harmful spells, on either cast time.
- Longer floors: 1.75 and 2 s fit slightly better only because the rolls with a 6 s cast in the game files proc far
  below any cast-time rate. Soulrip Staff procs on 40 of 1,039 (3.8%) where 15.5% is expected, and Prism of Duality on
  162 of 2,139 (7.6%) where 19.1% is expected.
- Moonshadow Stave and Kindling Stave: 79 and 54 procs, too few to tell the floors apart.

## Count of the 2026-12-01 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of either item; 302 reports for them, of 641 for the count
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each part gives its reports' builds. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-12-09 to 2026-12-18
- Pull request: #1720

The count is EV-0321 §Method, run on these items with a [-20, 1800] ms window and Soulrip Staff's 1 s cooldown.

### Soulrip Staff (278229): 2, measured

7,714 procs on 150,682 rolls of 115 casters (druids, mages, priests, shamans and warlocks): 1.978 [1.935, 2.021] procs
per minute on cast time.

- Rate: on cast time, which the lone casters agree with.
- Lone casters: 1.839 [1.595, 2.113], 262 procs on 5,344 lone units, 108 wearers.
- Flat chance: 5.12% [5.01, 5.23] a roll. Cast time fits better, by 46.5 [13.4, 87.7] in log-likelihood.
- All wearers: 1.981 [1.934, 2.028], 7,761 procs on 151,401 rolls, 117 wearers, with the hybrids.
- Window: [-20, 1800] ms. After a lone landing the proc logs a median 559 ms later, 98th percentile 1,767 ms (65 procs).
  Cooldown: 1,000 ms.
- Landings with no cast of their own, lone units: Ignite 2 of 1,149. None reads as a roll: each gives under half the
  procs a 1.5 s roll predicts, or under 5 are predicted.
- Short window: the proc is a missile, and a [-20, 1300] ms window cuts the tail of its delays. On that window the
  casters read 1.936 [1.892, 1.978] on 7,545 procs and the lone casters 1.988 [1.874, 2.100] on 1,236.
- Game build: 1.60.1.71346 in 93 reports, 71427 in 64 and 71542 in 6.

| Class         | Wearers |  Rolls | Procs |  PPM |
| ------------- | ------: | -----: | ----: | ---: |
| Mage          |      30 | 58,571 | 3,014 | 1.93 |
| Warlock       |      46 | 53,214 | 2,711 | 2.02 |
| Priest        |      24 | 27,327 | 1,327 | 1.94 |
| Druid         |      11 |  8,810 |   512 | 2.19 |
| Shaman        |       4 |  2,760 |   150 | 1.91 |
| Hybrid shaman |       1 |    595 |    38 | 2.55 |
| Hybrid druid  |       1 |    124 |     9 | 2.68 |

163 reports from 2026-12-09 to 2026-12-18. The 10 with the most proc events: a6k4YMAbqCxjB71w; bFKnkPg2JQA7qfR3;
TNBW7P9nvQJYK8Xm; mXVCwJxrA9RYk7fn; Vw9Wvnx7ZYTFGMRJ; 41dRjBQ2m8KhJw6L; ctjHVYxQDhzN4Z7v; BbWn83rKTM4qkXvg;
vPq8fzBb2D4Vcgjp; FKxkC6WwDAbjmqXc.

### Prism of Duality (278304): 2.6, measured

8,850 procs on 127,058 rolls of 90 casters (druids, mages, priests, shamans and warlocks): 2.614 [2.534, 2.698] procs
per minute on cast time.

- Rate: on cast time, which the lone casters agree with.
- Lone casters: 2.554 [2.164, 2.942], 427 procs on 6,062 lone units, 85 wearers.
- Flat chance: 6.97% [6.71, 7.22] a roll. Cast time fits better, by 93.7 [39.0, 160.5] in log-likelihood.
- All wearers: 2.617 [2.536, 2.704], 8,966 procs on 128,673 rolls, 99 wearers, with the hybrids, hunters and paladins.
- Window: [-20, 1800] ms. After a lone landing the proc logs a median 332 ms later, 98th percentile 1,117 ms (60 procs).
- Landings with no cast of their own, lone units: Ignite 0 of 1,191. None reads as a roll: each gives under half the
  procs a 1.5 s roll predicts, or under 5 are predicted.
- Short window: the Nature 1308131 is a missile. On a [-20, 1300] ms window the casters read 2.589 [2.512, 2.667] on
  8,763 procs and the lone casters 2.496 [2.278, 2.704] on 957.
- Weapon side: wearers with one weapon roll nothing on their melee landings, 2 procs on 8,517 landings.
- Game build: 1.60.1.71346 in 75 reports, 71427 in 65 and 71542 in 9.

| Class         | Wearers |  Rolls | Procs |  PPM |
| ------------- | ------: | -----: | ----: | ---: |
| Mage          |      39 | 74,089 | 5,011 | 2.53 |
| Warlock       |      17 | 16,025 | 1,121 | 2.75 |
| Shaman        |      13 | 15,802 | 1,313 | 2.93 |
| Priest        |      11 | 13,583 |   816 | 2.40 |
| Druid         |      10 |  7,559 |   589 | 2.84 |
| Hybrid shaman |       7 |  1,390 |   102 | 2.93 |
| Paladin       |       1 |    192 |    14 | 2.48 |
| Hunter        |       1 |     33 |     0 | 0.00 |

149 reports from 2026-12-09 to 2026-12-18. The 10 with the most proc events: CTBDqVxGXQLN4Ada; 41dRjBQ2m8KhJw6L;
nwhDXT9cQF7R2Vap; 43BaKRM2gZJ8cTwp; GyPr8HWZXzcCLktR; 2ZAKmThfRkb1aBCd; P4Qntwcyzk2X9fmg; vHFX4Mn2pdx3V1kr;
hMFLZrbwyKRD3jvA; kFtPaG1jQny7Bghv.
