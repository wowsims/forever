# EV-0307: Rumination, Matron's Call, Call of Eskhandar and Venomclasp Gauntlets in raid logs

- Claim: Rumination 278218 strikes again only after a white swing that misses, Matron's Call 278551 summons its whelp
  at 3.75 procs per minute on each heal landing of a spell the wearer cast, priced on its cast time of at least 1.5 s,
  observed, and the logs measure neither Call of Eskhandar 22648 nor Venomclasp Gauntlets 278938.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006 and zone 3000), every wearer whose stream
  the log store held on 2026-12-16, with the reports each section lists. Call of Eskhandar takes the gear of every
  player in the report index, 72,532 raid reports
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC, and 1.60.1.71427, which they listed
  from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix each player ran is not recorded. The window
  spans the 16 December class tuning (push 115073). Venomclasp Gauntlets' reports all follow it, and Matron's Call's
  all but one
- Date: 2026-12-09 to 2026-12-16. Matron's Call and Venomclasp Gauntlets: 2026-12-15 18:51 to 2026-12-16 04:52 UTC
- Pull request: #1641

The scripts are in `requests/forever-raid-ppm-rounds-1216` in the log parser's folder. Each section names its own.

## Rumination (278218)

- Equip: 1306682, "Misses with Rumination have a 50% chance to strike again". The game files state a 50% chance and a
  6 s cooldown.
- Strikes: 1306683 on the main hand, 1306684 on the off hand

`rumination.py` takes every wearer's miss, dodge and parry, and counts a strike that logs on the same target from 5 ms
before to 150 ms after it.

1. Split the outcomes into white swings and abilities.
2. Call an outcome in the cooldown if it logs under 6 s after the wearer's last strike, and ready otherwise.
3. Take every fight of each report, with or without Rumination worn. So its shares compare outcomes but give no chance.

| Swing   | Outcome | Cooldown | Strikes | Outcomes | Share [95%]          |
| ------- | ------- | -------- | ------: | -------: | -------------------- |
| White   | Miss    | Ready    |     578 |    5,270 | 11.0% [10.2%, 11.8%] |
| White   | Miss    | In it    |       1 |      474 | 0.2% [0.0%, 1.2%]    |
| White   | Dodge   | Ready    |       0 |    1,513 | 0.0% [0.0%, 0.3%]    |
| White   | Dodge   | In it    |       0 |      130 | 0.0% [0.0%, 2.9%]    |
| White   | Parry   | Ready    |       2 |      487 | 0.4% [0.1%, 1.5%]    |
| White   | Parry   | In it    |       0 |       26 | 0.0% [0.0%, 12.9%]   |
| Ability | Miss    | Ready    |       3 |      517 | 0.6% [0.2%, 1.7%]    |
| Ability | Miss    | In it    |       3 |       50 | 6.0% [2.1%, 16.2%]   |
| Ability | Dodge   | Ready    |       1 |    1,025 | 0.1% [0.0%, 0.6%]    |
| Ability | Dodge   | In it    |       0 |       77 | 0.0% [0.0%, 4.8%]    |
| Ability | Parry   | Ready    |       2 |      400 | 0.5% [0.1%, 1.8%]    |
| Ability | Parry   | In it    |       0 |       28 | 0.0% [0.0%, 12.1%]   |

`rumination2.py` reads the chance on Rumination's own hand.

1. Take only the fights whose CombatantInfo lists Rumination.
2. Count the ready white misses. The log does not say which hand missed. So give Rumination's hand the share of the
   swings its speed gives it: the other weapon's speed over the sum of both speeds, or all of them with no other
   weapon.
3. Divide the strikes after a ready white miss by that estimate of the misses on Rumination's hand.

- White misses: a ready white miss strikes again, and nothing else does. Ability misses, dodges and parries with the
  cooldown ready strike again in under 1% of cases.
- Own hand: 388 strikes on an estimated 926 ready misses of Rumination's hand, 41.9% [38.7%, 45.1%] (normal interval).
  That is under the game files' 50%. The hand is estimated, not read, so the 50% stays.
- Cooldown: the shortest gap between two strikes is 6,026 ms, and 1 of 474 white misses in the cooldown strikes again.
- Wearers: 6 rogues and 5 warriors. One rogue wears two.

`rumination_procs.py` asks whether a strike rolls weapon and equip procs. It lists the wearer's events within 60 ms
after each landed strike (546) and after each landed white swing with no other hit or cast of the wearer just before it
(31,895), each ability once a unit. White swings of both hands count, so a proc on one weapon reads under its own
hand's share there.

| Event after the unit     | After a white swing | After a strike |
| ------------------------ | ------------------: | -------------: |
| Instant Poison VI damage |                8.5% |     14.7% (80) |
| Windfury Totem damage    |                5.9% |     12.8% (70) |
| Judgement of Light heal  |                3.1% |      5.1% (28) |
| Flame Lash damage        |                4.1% |      4.9% (27) |
| Blade Flurry damage      |                2.0% |      2.4% (13) |
| Holy Strength heal       |                2.0% |       1.3% (7) |
| Deep Wound apply         |                1.1% |       1.1% (6) |
| Unbridled Wrath rage     |               16.3% |      1.8% (10) |

- Procs: a strike rolls weapon procs (Instant Poison, Crusader's Holy Strength), Windfury Totem and equip procs (Heart
  of Wyrmthalak's Flame Lash) like any landed melee hit. Unbridled Wrath, which hears white swings only, all but never
  follows one.

Reports: 4G1K67gnJyHLD8qv; 6MvgXZLQprycYwt7; 729mwqpxXnP3N4j1; H7cXq4mB6pKfQRVr; Jyfrtjdg7RnqKFYA; QRBNDWxVTnG3q4A6;
ZN6tQrLkm4RbJ7hv; mJZCV9xP1W6rwXf3; mx9fFpBZq6Ac4Nhg; pkCHQJcf8Zb7KY4x; tJ3wYFmz19rCxHkB.

## Matron's Call (278551)

- Equip: 1305732, "Healing spells have a chance to call forth an Onyxia Whelpling to protect you in battle for 15
  sec." The game files state no rate and a 45 s cooldown. The summon is 1305718.
- Rate: 3.75 procs per minute, observed

`matrons_ppm.py` fits the rate, run as `matrons_ppm.py base cast floor=1.5`.

1. Count as a roll each direct heal landing and each HoT application or refresh of the wearer, 45 s or more after the
   last summon. Leave out a HoT's ticks. A heal that lands at once and applies a HoT is two rolls.
2. Count a landing only when the wearer's own cast of the same spell logs 0 to 3.5 s before it. Holy Shock's heal logs
   under another spell than its cast, so this leaves it out.
3. Join the landings within 20 ms of each other into one batch. A batch procs when a summon logs 0 to 100 ms after its
   first landing.
4. Price each landing on its spell's cast time in the game files, at least 1.5 s.
5. Fit procs per minute on that price, and a flat chance per landing beside it, by maximum likelihood on the batches.

8,890 batches of 12,340 landings hold 1,383 procs, from 1,377 summons. A summon that follows two batches within 100 ms
counts for both.

| Model                                        | Fit    | Log-likelihood |
| -------------------------------------------- | ------ | -------------: |
| Procs per minute, cast time, at least 1 s    | 4.05   |        -3581.0 |
| Procs per minute, cast time, at least 1.25 s | 3.90   |        -3560.4 |
| Procs per minute, cast time, at least 1.5 s  | 3.75   |        -3552.1 |
| Procs per minute, cast time, at least 1.75 s | 3.49   |        -3537.1 |
| Procs per minute, cast time, at least 2 s    | 3.27   |        -3531.4 |
| Procs per minute, cast time, at least 2.5 s  | 2.81   |        -3544.8 |
| Flat chance per landing                      | 12.01% |        -3562.1 |
| Procs per minute per cast, at least 1.5 s    | 5.40   |        -3675.3 |
| Flat chance per cast                         | 15.56% |        -3842.7 |

| Class   | Procs | Expected at 3.75 |
| ------- | ----: | ---------------: |
| Druid   |   468 |              516 |
| Paladin |   323 |              244 |
| Priest  |   325 |              293 |
| Shaman  |   267 |              313 |

Batches of one landing, by spell and the cast time a landing is priced on, for spells with 40 or more:

| Class   | Spell               | Price | Procs | Batches | Chance | Expected at 3.75 |
| ------- | ------------------- | ----: | ----: | ------: | -----: | ---------------: |
| Druid   | Rejuvenation        | 1.5 s |   139 |   1,405 |   9.9% |             9.4% |
| Druid   | Rejuvenation        | 1.5 s |    11 |      93 |  11.8% |             9.4% |
| Druid   | Swiftmend           | 1.5 s |    28 |     238 |  11.8% |             9.4% |
| Paladin | Flash of Light      | 1.5 s |   304 |   2,419 |  12.6% |             9.4% |
| Paladin | Holy Light          | 2.5 s |    19 |     107 |  17.8% |            15.6% |
| Priest  | Renew               | 1.5 s |   110 |   1,023 |  10.8% |             9.4% |
| Priest  | Flash Heal          | 1.5 s |    40 |     386 |  10.4% |             9.4% |
| Priest  | Flash Heal          | 1.5 s |    44 |     336 |  13.1% |             9.4% |
| Priest  | Penance             | 1.5 s |    12 |     157 |   7.6% |             9.4% |
| Priest  | Greater Heal        | 3.0 s |    20 |     104 |  19.2% |            18.8% |
| Priest  | Heal                | 3.0 s |     7 |      61 |  11.5% |            18.8% |
| Shaman  | Riptide             | 1.5 s |    18 |     217 |   8.3% |             9.4% |
| Shaman  | Lesser Healing Wave | 1.5 s |    11 |      93 |  11.8% |             9.4% |

The two Rejuvenation and Flash Heal rows are two spell ids each.

- Model: procs per minute on the cast time fits better than a flat chance per landing, but only narrowly. Both fit far
  better than one roll per cast.
- Floor: like Soulrip Staff and Prism of Duality (EV-0297 §Cast-time floor), the fit leans to a floor of 1.75 to 2 s.
  The rate stays on the 1.5 s floor of the harmful-spell procs, and the floor is open.
- Rate: no interval was computed, so the rate is observed.
- Heals with no cast: they never proc. Lifebloom's Bloom procs on 6 of 1,737 landings, and Prayer of Mending's later
  heals on 10 of 2,109, where a count with them in expects about 6%. Counting them made a 1 s floor and a paladin
  excess look real.
- Paladins: their 323 procs stand against 244 expected, from their spell mix. Their Flash of Light reads 12.6%, as the
  other 1.5 s heals do: priests' Flash Heal 10.4% and 13.1%, shamans' Lesser Healing Wave 11.8% and druids' Swiftmend
  11.8%. Instant HoT applications read lower: Rejuvenation 9.9%, Renew 10.8%, Riptide 8.3%. So paladins count in the
  rate.
- Holy Shock: left out by step 2. A count with no cast check read it at 64 procs on 283 landings (22.6%).
- HoT applications: they roll. Rejuvenation, Renew and Riptide apply with no direct heal and proc at 8% to 11%.
- Cooldown: the shortest gap between two summons is 45.0 s, the game files' 45 s.
- Summons: of all 1,784, 1,510 log within 100 ms after a direct heal landing or HoT application of the wearer, 55
  within 1 s after one, 10 after a HoT tick alone and 209 with none of these within 1 s.

`matrons_call.py` reads what the whelp, the Onyxia Whelpling 269862, does in the 15.5 s after each of the 1,784
summons.

- Fireball 1305748: 3,776 casts and 3,448 damage events. Its cast takes a median 3,003 ms from begincast to cast (2nd
  to 98th percentile 2,968 to 3,021 ms).
- First cast: the first begincast logs a median 488 ms and a mean 1,535 ms after the summon, 89 to 1,498 ms between
  the 25th and 75th percentile, of 1,228 summons that log one.
- Between casts: the next begincast logs a median 245 ms after a cast, 231 to 1,041 ms between the 25th and 75th
  percentile, of 2,996. The waits under 6 s have a mean of 701 ms.
- Damage: a Fireball hit that does not crit reads a median 341 and a mean 334, 82 to 401 between the 2nd and 98th
  percentile, of 2,777, debuffs included. `whelp_fireball_debuffs.py` splits the hits by the debuffs on the target as
  each lands, from every warlock's and mage's applied debuffs in these reports (the `debuffs` fetch of
  `fetch_debuffs.mjs`). On a target with no Curse of the Elements and no Fire Vulnerability, 708 hits read a median 316
  (25th to 75th percentile 290 to 341). Under Curse of the Elements and no Fire Vulnerability, 1,909 hits read a median
  349 (323 to 375), 10% more. Fire Vulnerability's stacks move the median by under 2% (65 hits at 5 stacks under the
  curse, 355).
- Casts a summon: 4 in 621 summons, 3 in 288, 2 in 169, 1 in 90 and none logged in 616. The 1,168 summons that cast
  average 3.23 Fireballs.
- Summons with no Fireball: `whelp_empty.py` and `whelp_positions.py` look at the 616 against the 1,168 that cast. All
  of both fall inside a fight. Of those with no Fireball, the whelp logs nothing at all in 88.5%. A third of them fall in
  a boss fight, against 87% of those with three Fireballs or more. Range does not part them: from the wearer's position
  (x and y on events with `includeResources`, the `levels` fetch of `fetch_positions.mjs`) to the nearest enemy a rogue
  or warrior of the raid hit within 3 s, the median is 15.9 yd with no Fireball (157 summons with both positions) and
  18.3 yd with Fireballs (667), and 3.2% and 6.0% are past Fireball's 40 yd. The wearer's own damage does part them: 5.0%
  of the summons with no Fireball follow damage the wearer dealt in the 10 s before, against 24.0% of those that cast.
  So a whelp mostly idles when its healer has not attacked an enemy; which target it takes is not in the log.
- Melee: 578 swings against the 3,776 Fireball casts.
- Deaths: no whelp death logs.
- Wearers: 10 druids, 9 priests, 6 paladins and 5 shamans.

Reports: 3x1B2HtPTJ4nKYcV; 6cyB9h8G7XFxTKzn; 6nvxaPBwMhzALGcy; AFLkpaPy9J8QrXcw; AQHdfKJn9rzFc3DP; CAYcprNaLqjT3MRy;
FpGdMc7Q2X8zWTB3; JkxRa7yTcb62N4PX; K1traCm2vTPAQZdM; KvjPmZ2zW7LxYTQr; Kzqr9WBT7yVXAhkN; L3zRM9a7pmwyVKBT;
LDWcft93P2Vhp14F; MbX9PnaVgBd1W4YL; MwGDLdAPmqc1QnB6; Nb2Bhmnr4tkzFpVf; RDNfjhJ1CcB4npKw; TJWDMKGrAQNxyvdY;
Z4QaJgHykWCtqBVb; a1n2QjZ6JWfB9Apm; cJYFTQWMhL4xjNGk; g9cdrG7K28BACwP1; hFn12pvkVCy6wNgY; hW6qZC84XAyt1a29;
pMam4gA3HWY17Bjz; tJ3wYFmz19rCxHkB; tQwj24LGVz6TR1Bd; v9FhZAd1QHN6BWMD; xj7NmWvJ36g91RyC; yCrxLahAbMV73qpf.

## Call of Eskhandar (22648)

- Set: Spirit of Eskhandar, its 4-piece bonus. The pieces are Eskhandar's Left Claw 18202, Eskhandar's Right Claw
  18203, Eskhandar's Pelt 18204 and Eskhandar's Collar 18205.

Count the pieces each player wears in each fight whose gear the report index holds. The reports list gear for boss
fights alone.

- No player wears all four pieces in a fight. 44 fights show three, 909 show two.
- Nothing measures the bonus.

## Venomclasp Gauntlets (278938)

- Equip: 1308911, "Your healing spells have a 7% chance to remove 1 Poison effect from the target". The game files
  state a 7% chance and a 0.1 s cooldown. The cleanse is Ritual Cleansing 1297369.

`venomclasp.py` counts the wearers' events of Ritual Cleansing beside their heal casts and direct heal landings.

- Cleanses: none logs, on 10,139 heal casts and 15,326 direct heal landings of 10 paladins.
- A cleanse shows only on a target that carries a poison. The wearer's stream does not hold the targets' debuffs, so
  the logs measure nothing.

Reports: 29qgLtp7Bk4MrXbH; 7yfAgRKxhVw268qv; JXYvFtzAcwVDbp9n; RDNfjhJ1CcB4npKw; a1n2QjZ6JWfB9Apm; cJyZw37zdQvg6p4A;
czJ2nXwYHWGqZj7P; drhWMfw17JVNHbty; k2vdrFjTpaMYnW7K; rCNRfAvK2xpBcwXt.
