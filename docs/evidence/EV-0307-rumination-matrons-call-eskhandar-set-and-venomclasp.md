# EV-0307: Rumination, Matron's Call, Call of Eskhandar and Venomclasp Gauntlets in raid logs

- Claim: Rumination 278218 strikes again only after a white swing that misses, Matron's Call 278551 summons its whelp
  at 4.65 procs per minute on each target a healing spell lands on and on each cast of a helpful spell that heals
  nothing, priced on its cast time of at least 1.5 s, and the logs measure neither Call of Eskhandar 22648 nor
  Venomclasp Gauntlets 278938.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006 and zone 3000), with the reports each
  section lists. Matron's Call's rate takes one report a player, of the wearers whose stream the log store held on
  2026-12-25. Its whelp and the other items take every wearer whose stream the store held on 2026-12-16. Call of
  Eskhandar takes the gear of every player in the report index, 72,532 raid reports
- Game build: 1.60.1.71346 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  and §Count of the 2026-11-05 to 2026-12-24 reports date them. Matron's Call's rate has 71346 in 3 reports, 71427 in
  64, 71542 in 18 and 71619 in 1. Every other count ends on 71427. The reports are other players', so the hotfix each
  player ran is not recorded. The 16 December class tuning (push 115073) falls inside the window
- Date: 2026-12-09 to 2026-12-16. Matron's Call's rate: 2026-12-15 01:27 to 2026-12-24 04:11 UTC. Its whelp and
  Venomclasp Gauntlets: 2026-12-15 18:51 to 2026-12-16 04:52 UTC
- Pull request: #1641, #1822 for Matron's Call's rate, #1823 for Holy Shock and the helpful spells, and #PRNUM for
  Nature's Swiftness and Inner Focus

The scripts are in `requests/forever-raid-ppm-rounds-1216` in the log parser's folder, and those of Matron's Call's rate
in `requests/forever-five-procs-1225`. Each section names its own.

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
- Rate: 4.65 procs per minute

### Rate

`mat_census.py` lists the wearers, `mat_units.py` counts the rolls and `mat_fit.py` fits the rate.

1. Take the druids, paladins, priests and shamans who wear it, one report a player, and only the fights it is worn in.
2. Leave out everything before 2026-12-15 01:00 UTC. The item summoned nothing up to 2026-12-14 23:54 UTC, and the first
   summon logs at 2026-12-15 01:15 UTC.
3. Count as a roll each target a cast's direct heal or HoT lands on, 45 s or more after the last summon. A spell that
   heals a target at once and puts a HoT on it is one roll there. Leave out a HoT's ticks.
4. Count a landing only when the wearer's own cast of the same spell logs 0 to 3.5 s before it. Holy Shock's heal logs
   under another spell than its cast, so this leaves it out. Penance's heals count without the check.
5. Join the landings within 20 ms of each other into one batch. A batch procs when a summon logs 0 to 100 ms after its
   first landing.
6. Price each roll on the wearer's median time from begincast to cast of that spell, at least 1.5 s. That time holds the
   wearer's haste and talents.
7. Fit procs per minute on that price by maximum likelihood on the batches. Bootstrap the interval over wearers with 200
   draws.

| Wearers     | Batches |  Rolls | Procs | Wearers | PPM [95%]         |
| ----------- | ------: | -----: | ----: | ------: | ----------------- |
| Every class |  22,953 | 27,577 | 3,531 |      89 | 4.67 [4.51, 4.89] |
| Druid       |   8,252 | 10,333 | 1,330 |      32 | 4.66 [4.45, 4.94] |
| Paladin     |   5,445 |  5,445 |   676 |      12 | 4.97 [4.59, 5.43] |
| Priest      |   7,499 |  8,432 | 1,080 |      34 | 4.59 [4.31, 4.93] |
| Shaman      |   1,757 |  3,367 |   445 |      11 | 4.52 [4.23, 4.90] |

| Shortest price | Logged cast time, PPM | Log-likelihood | Game files cast time, PPM | Log-likelihood |
| -------------- | --------------------: | -------------: | ------------------------: | -------------: |
| 1 s            |                  5.25 |        -9240.8 |                      4.86 |        -9293.0 |
| 1.25 s         |                  5.01 |        -9198.1 |                      4.65 |        -9237.1 |
| 1.5 s          |                  4.67 |        -9182.0 |                      4.37 |        -9203.1 |
| 1.75 s         |                  4.18 |        -9194.3 |                      3.95 |        -9191.2 |
| 2 s            |                  3.90 |        -9213.6 |                      3.71 |        -9199.1 |
| 2.5 s          |                  3.22 |        -9248.3 |                      3.16 |        -9223.7 |

A flat chance per roll fits at 13.51%, with a log-likelihood of -9260.2.

Batches of one direct heal or one HoT application, for spells with 200 or more:

| Class   | Spell               |  Price | Procs | Batches | Chance |  PPM |
| ------- | ------------------- | -----: | ----: | ------: | -----: | ---: |
| Paladin | Flash of Light      | 1.50 s |   625 |   5,058 |  12.4% | 4.94 |
| Druid   | Rejuvenation        | 1.50 s |   527 |   4,738 |  11.1% | 4.45 |
| Priest  | Renew               | 1.50 s |   444 |   3,819 |  11.6% | 4.65 |
| Priest  | Flash Heal          | 1.50 s |   187 |   1,592 |  11.7% | 4.69 |
| Priest  | Greater Heal        | 2.50 s |   131 |     699 |  18.7% | 4.51 |
| Druid   | Swiftmend           | 1.50 s |    68 |     573 |  11.9% | 4.75 |
| Priest  | Penance             | 1.50 s |    67 |     536 |  12.5% | 5.00 |
| Paladin | Holy Light          | 1.50 s |    46 |     353 |  13.0% | 5.21 |
| Shaman  | Riptide             | 1.50 s |    38 |     311 |  12.2% | 4.89 |
| Shaman  | Healing Wave        | 2.13 s |    54 |     273 |  19.8% | 5.58 |
| Shaman  | Lesser Healing Wave | 1.50 s |    31 |     239 |  13.0% | 5.18 |

- Rate: 4.67 is rounded to 4.65.
- Model: the logged cast time with a 1.5 s floor fits best. On that floor it beats the game files' cast time in all of the
  200 draws. The count does not tell haste from talents, since the logged time holds both.

### What rolls

`mat_shape.py` compares the procs of each spell with one roll a target and with one roll an event. The expected procs
below take 4.65 PPM on the logged cast time.

| Spell             | Targets   | Procs | Batches | Expected, one roll a target |
| ----------------- | --------- | ----: | ------: | --------------------------: |
| Regrowth          | 1         |   355 |   2,131 |                         326 |
| Chain Heal        | 3         |   267 |     715 |                         288 |
| Prayer of Healing | 5 or more |   120 |     167 |                         125 |
| Wild Growth       | 4         |    62 |      98 |                          56 |

`penance_when.py` and `penance_first.py` split Penance's heal, cast 1316992 and bolt 1316991. They take events off
cooldown with no other heal within 200 ms. A launch counts only with no bolt landing within 200 ms, and a landing only
with no launch.

| Penance event | Procs | Events | Chance               |
| ------------- | ----: | -----: | -------------------- |
| First launch  |    22 |    204 | 10.8%                |
| Second launch |     0 |    118 | 0.0%                 |
| Third launch  |     0 |     90 | 0.0%                 |
| Each landing  |    47 |    384 | 12.2% [10.0%, 15.4%] |

- Regrowth: it heals and applies its HoT in one roll. Two rolls a cast expect 602 procs.
- Area heals: Chain Heal, Prayer of Healing and Wild Growth roll for each target.
- HoT applications: they roll. Rejuvenation, Renew and Riptide apply with no direct heal and read 4.45 to 4.89 PPM.
- Penance: the start of the channel rolls once, as a HoT's application does, and each bolt rolls as it lands. The launches
  of the later bolts roll nothing. 7 priests cast it.
- Heals with no cast of their own: they roll nothing. With no other landing within 200 ms, Lifebloom's Bloom procs on 4
  of 4,762 landings and Prayer of Mending's heals on 18 of 5,661.
- Holy Shock and Light's Vigil: left out of the rate by step 4, and counted under Holy Shock below.
- Helpful spells that heal nothing: their casts roll, as the table under Helpful spells shows.
- Cooldown: no two summons log 1 s to 45 s apart, and the game files state 45 s. Two reports log 35 summons twice, up to
  125 ms apart.
- Summons: of all 6,548, 5,309 log within 100 ms after a direct heal landing or HoT application of the wearer, 255
  within 1 s after one, 50 after a HoT tick alone and 934 with none of these.

#### Holy Shock

Holy Shock's cast 20930 and its heal 25903 are two spells in the game files. `holy_shock.py` and `holy_shock_fit.py` take
each heal off cooldown with no other heal of the paladin within 200 ms but Light's Vigil's, which a Holy Shock on its
target sets off for the whole party. The expected chances take 4.65 PPM at 1.5 s, 11.6% a roll.

| Heals of one cast            | Procs | Casts | Chance | One roll | Holy Shock twice, each Vigil heal once |
| ---------------------------- | ----: | ----: | -----: | -------: | -------------------------------------: |
| Holy Shock alone             |   107 |   458 |  23.4% |    11.6% |                                  21.9% |
| Holy Shock and 4 Vigil heals |    12 |    24 |  50.0% |    11.6% |                                  52.4% |
| Holy Shock and 5 Vigil heals |    58 |    90 |  64.4% |    11.6% |                                  57.9% |
| Holy Shock and 6 Vigil heals |    11 |    16 |  68.8% |    11.6% |                                  62.8% |

- Rolls: fitted over 594 casts, Holy Shock's heal takes 2.15 rolls [1.75, 2.45] and each Vigil heal 1.25 [0.5, 1.8]. 12
  paladins cast it, and the intervals resample them.
- Second roll: the cast of a helpful spell rolls, as below, so the cast is taken as the second roll. The log does not show
  it, since the summon logs with or after the heal in all 106 procs it holds both for.
- Holy Shock's damage: 0 procs on 20 casts.

#### Helpful spells

`cast_ids.py` takes every cast of the wearers off cooldown with no heal, HoT application or other cast within 200 ms, and
`cast_kinds.py` sorts the spells by their row in the game files. Penance, Holy Shock and Prayer of Mending are left out.

| Spells                                             | Procs | Casts | Wearers | PPM [95%]         |
| -------------------------------------------------- | ----: | ----: | ------: | ----------------- |
| Helpful, heals nothing                             |   552 | 5,113 |      87 | 4.30 [3.95, 4.76] |
| Names an enemy                                     |     0 | 2,415 |         | 0                 |
| Consecration and Hurricane                         |    22 |   178 |       5 |                   |
| Summons a totem or a creature                      |     0 |   253 |      12 | 0                 |
| Suppress Caster Procs (Water Shield, Snowball)     |     0 |   269 |      12 | 0                 |
| Ability attribute (Cat Form, Will of the Forsaken) |     0 |   116 |      23 | 0                 |

| Helpful spell      | Procs | Casts |   PPM |
| ------------------ | ----: | ----: | ----: |
| Power Word: Shield |   190 | 1,953 |  3.89 |
| Cleanse            |    45 |   485 |  3.71 |
| Dispel Magic       |    22 |   245 |  3.59 |
| Restore Mana       |    24 |   215 |  4.47 |
| Remove Curse       |    23 |   200 |  4.60 |
| Seal of Wisdom     |    11 |   128 |  3.44 |
| Light's Vigil      |    24 |   102 |  9.39 |
| Innervate          |     4 |    64 |  2.50 |
| Dark Rune          |    24 |    68 | 14.12 |

- Rate: `helpful_fit.py` reads heals that log alone at 4.66 PPM [4.45, 4.88] on 2,136 procs by the same method, and heals
  and helpful spells together at 4.60 [4.42, 4.78]. Both hold the 4.65 the item keeps.
- Light's Vigil's own cast and Dark Rune read above one roll, on 24 procs each. The count does not say why.
- Consecration and Hurricane: they strike enemies on the ground they target and roll at the cast. One paladin gives all
  of Consecration's. The sim leaves both out.
- Restore Mana and Dark Rune: mana potions and runes roll. The sim leaves out every potion and rune.
- On-use items: they roll, 19 procs on 160 casts. The sim leaves them out.
- Nature's Swiftness and Inner Focus: they roll, 13 procs on 139 casts: the druid's Nature's Swiftness 5 on 67, Inner
  Focus 6 on 61 and the shaman's Nature's Swiftness 2 on 11.
- Emerald Weakness and Astral Weakness: two debuffs the wearer takes, 39 procs on 279 casts, count as helpful here.
  Without them the helpful spells read 4.23 PPM [3.85, 4.70].
- Resurrections: 7 procs on 33 casts, in no row of the table. Rebirth has 0 on 24.
- Prayer of Mending: its cast event procs on 32 of 1,807, or 1.8%. The log writes one for each jump too and does not tell
  them apart, so no roll is taken for the cast.

Reports: 1LjFagy7YMcZX9TV; 1cf2aHFmCZQzWRDA; 2WBq9FNaCG6TZQDn; 2rnHpak1TtR73CZ9; 31FtadQrkfVRXJbB; 3x1B2HtPTJ4nKYcV; 4v6Pf9mkdHytVxjX;
6DBYpjzPFHbQmKXA; 6GVrTAXaPjCKDFZ9; 6cyB9h8G7XFxTKzn; 6nvxaPBwMhzALGcy; AFLkpaPy9J8QrXcw; AKJqj4c2GW9vZNCb; ANjvBQM6dT32WzHG;
AQHdfKJn9rzFc3DP; ARzXmQjxgKByVnJ8; CAYcprNaLqjT3MRy; CTBDqVxGXQLN4Ada; CpfXGYTmAN2nH6J1; D2MGJPNrt63cY1F7; Dn6G1V8HgpYTjQ72;
FTpW8Y3ygdnCjm6z; FpGdMc7Q2X8zWTB3; G1aXkdvBxNRfHw4t; HnmLa7C236YRTZvF; JkxRa7yTcb62N4PX; K1traCm2vTPAQZdM; K3acXR6D1MLQBpG2;
KrQRzDc6jWZw2aqN; KvjPmZ2zW7LxYTQr; Kzqr9WBT7yVXAhkN; L3zRM9a7pmwyVKBT; LDWcft93P2Vhp14F; M1PW7g2BYjn4Amqd; MbX9PnaVgBd1W4YL;
MwGDLdAPmqc1QnB6; MyDadN43Btcv27n9; Nb2Bhmnr4tkzFpVf; P7Jnf1cWVjH9QTwy; PgTRHwv2CpM6jh3n; RDNfjhJ1CcB4npKw; TFadq97kQw4ztD8h;
TJWDMKGrAQNxyvdY; Tmf6a4xnyF2HXrKp; TxHj8tkfq2GzKpd6; VY1Lxv4wyfXAQR9F; VzkFATa9mqjXL7Cw; WMmFrNgwpjHhdacn; WQvZ8qtmcKz7JdpF;
XP4WhaFGrLC13wf8; XcF18mVMnwRYtvHf; XqCdpgKz973ABHym; Y42vry7TwN6ZaDLH; YKa6XPQfvj48VJzx; Z4QaJgHykWCtqBVb; ZHJvdMCk6fm9GYDn;
a1n2QjZ6JWfB9Apm; aGcfXkYqhBQdAgNV; aQ8MZkG3XJRfC69t; c8QJAGKjaWgFf1PV; cJYFTQWMhL4xjNGk; cKVWRjaPMAkxp6qw; d1W7RBkTG4vwHP6y;
dV9zwj7TgBPfXMJ8; fQ9VYPW4nRCMwK6h; g9cdrG7K28BACwP1; gJzjqpYMGFA4kmC2; grVfvQPNj4mtpw7a; hFn12pvkVCy6wNgY; hW6qZC84XAyt1a29;
jbmRhL2TGYzpAyqC; nhPdHwZDpzV3bLrT; pMam4gA3HWY17Bjz; pWHvTFPM7rtBzxCD; rxZXC7JQca4VftTy; tJ3wYFmz19rCxHkB; tQwj24LGVz6TR1Bd;
trcRXzvf2ZGxVFYj; v9FhZAd1QHN6BWMD; vLznNCGW8YjaPqwH; w2W6mnqCkJ8GB7zH; xM4TfBhWHYVCrZpm; xj7NmWvJ36g91RyC; xkQv39PbMDc2YGFT;
yCrxLahAbMV73qpf; yRDK2GwdNp1CWJvh.

### Onyxia Whelpling

This count rests on 30 wearers' reports, listed under it.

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
