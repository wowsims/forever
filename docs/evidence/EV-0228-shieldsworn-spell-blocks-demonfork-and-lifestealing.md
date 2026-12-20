# EV-0228: Shieldsworn's spell block, and the rates of Demonfork and Lifestealing

- Claim: while Shieldsworn's spell block 1328551 is up, a Protection paladin blocks the magic spells he takes at his
  melee block chance, and the block takes the block value off; a blocked spell deals Holy Shield's damage and gives
  Reckoning and Shield Specialization's mana. Demonfork 12621 casts its drain 16603 at 3.85 procs per minute, priced on
  the weapon's base speed of each hit that rolls it. Enchant Weapon - Lifestealing 1898 casts Life Steal 20004 at 4
  procs per minute, priced on the weapon's base speed with Seal of Fury's hits rolling it.
- Sources: one combat log of a group, logged with advanced combat logging: a level 60 Protection paladin with
  Shieldsworn, Holy Shield, Redoubt 5/5, Reckoning 5/5 and Shield Specialization 2/2, in Seal of Fury, wearing Demonfork
  (2.8 s) with Lifestealing in the main hand and a shield
- Game build: 1.60.1.71091 up to the log's gap at 2026-11-25 19:11 UTC, 1.60.1.71139 from its restart at 20:16 UTC,
  after hotfix push 114399, relogged
- Date: 2026-11-25 14:33 to 2026-11-26 03:51 UTC
- Pull request: #1280
- Later count: Demonfork, §Count of the 2026-11-05 to 2026-12-20 reports

One log and one wearer of each item. No count of public reports (Warcraft Logs) has checked the spell block or
Lifestealing yet. §Demonfork (12621) counts Demonfork in public reports.

## Shieldsworn's spell block

A magic spell is a creature spell taken whose row has the magic defense type. It is blocked when it logs as a full block
or as a hit with a blocked amount. Sort each by whether 1328551, Holy Shield 1239570 and Redoubt's block buff were up at
it. Set each against the paladin's melee swings taken in the same states.

| Spell block | Holy Shield | Redoubt | Spells blocked                | Melee swings blocked |
| ----------- | ----------- | ------- | ----------------------------- | -------------------- |
| up          | down        | down    | 12 / 179, 6.7% [3.9, 11.4]    | 7.8%                 |
| up          | down        | up      | 105 / 335, 31.3% [26.6, 36.5] | 36.4%                |
| up          | up          | down    | 75 / 222, 33.8% [27.9, 40.2]  | 38.0%                |
| up          | up          | up      | 94 / 165, 57.0% [49.3, 64.3]  | 61.4%                |
| down        | any         | any     | 3 / 274                       |                      |

A blocked spell's blocked amount reads 55 to 77 (median 75) on the 241 partly blocked spells. That is the paladin's
block value at the time. 48 more spells are fully blocked.

An earlier Scholomance log of another Shieldsworn paladin (2026-11-24, build and hotfix not recorded) read the same:

- 18.2% [13.0, 24.8] of spells blocked with the spell block up and Holy Shield down.
- 46.0% [39.2, 52.9] with both up.
- None of 94 without the spell block.

What a blocked spell gives:

| After a blocked spell                                 | Spells                        | After a blocked melee hit |
| ----------------------------------------------------- | ----------------------------- | ------------------------- |
| Holy Shield's damage within 60 ms, Holy Shield up     | 130 / 171, 76.0% [69.1, 81.8] | 97.8%                     |
| Reckoning, out of its 1.5 s cooldown                  | 58 / 199, 29.2% [23.3, 35.8]  | 39.9%                     |
| Shield Specialization's mana, out of its 3 s cooldown | 46 / 60, 76.7%                | 99.8%                     |
| Thorium Shield Spike                                  | 2 / 241                       | 4,380 / 4,434             |

Not settled: a blocked spell gives each of these less often than a blocked melee hit does. Holy Shield's damage follows
130 of 147 partly blocked spells and none of 24 fully blocked. The sim gives Holy Shield, Reckoning and Shield
Specialization every blocked spell, and the shield spikes none.

## Lifestealing

Take the rate as the procs over Σ(2.8 s ÷ 60) of the rolling hits. These are the paladin's landed main-hand white
swings, Holy Strikes, Windfury Totem hits and Seal of Fury's hits. Each is one roll, as the sim rolls a combat enchant
on Seal of Fury's hit. A proc is a Life Steal damage event. Keep killing blows, so this target-side proc reads a few
percent low. No lone-unit rate was counted. With Seal of Fury's hits left out of the rolls the rate reads 6.71 [6.32,
7.11].

| Item                     | Procs | Rolls (white, Seal of Fury, Holy Strike, Windfury) | PPM [95%]         | Rate |
| ------------------------ | ----: | -------------------------------------------------- | ----------------- | ---: |
| Lifestealing 1898, 20004 | 1,144 | 6,112 (2,706, 2,456, 787, 163)                     | 4.01 [3.78, 4.25] |    4 |

The rate comes from one paladin, so it is observed.

## Demonfork (12621)

- Count: §Count of the 2026-11-05 to 2026-12-20 reports
- Proc: weapon proc 16603, a drain
- Rate: 3.85 PPM, measured

31,772 procs on 175,923 rolling hits, 125 wearers, 132 runs, in the main hand: all hits 3.870 [3.823, 3.919].

- Rate: all hits, which the one-hand white and specials rates agree with.
- Classes: rogues read 3.956 [3.904, 4.011] (16,345 procs, 59 wearers) and warriors 3.774 [3.706, 3.851] (12,749
  procs, 52 wearers), with intervals that do not meet. Hunters read 3.826 [3.667, 3.995] (2,678 procs, 14 wearers). The
  rate is one for every class (owner ruling, 2026-12-20).
- Drain heals: the drain 16603 is a periodic leech. Its heals on the wearer, one a second while a drain runs, are no
  proc marks (owner ruling, 2026-12-19). The count leaves them out of the proc events.
- One-hand white swings: 3.859 [3.546, 4.135], 485 procs on 2,693 lone units, 10 wearers.
- Specials: 3.968 [3.865, 4.067], 4,656 procs on 25,142 lone units, 121 wearers.
- Dual-wield white swings, which set no rate: 3.186 [3.049, 3.340], 4,251 procs on 28,592 lone units, 115 wearers.
- Two-roll abilities, priced as one roll: 3.785, 441 procs on 2,497 lone units, left out of the rate.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 6,813 isolated hits.
- Dates: the reports that start before 2026-12-14 18:41 UTC read 3.892 [3.834, 3.950], 18,846 procs, 81 wearers. Those
  after it read 3.839 [3.762, 3.915], 12,926 procs, 46 wearers.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (89 active minutes, 2% of hits, in 8 runs) moved the read from 3.807 to 3.870.
- Game build: 1.60.1.70938 in 2 reports, 70959 in 2, 71037 in 6, 71037 or 71091 in 1 (between the US and the EU dates),
  71139 in 17, 71309 in 11, 71346 in 47, 71427 in 42 and 71542 in 4.

| Class   | Wearers |  Procs |   Hits |  PPM |
| ------- | ------: | -----: | -----: | ---: |
| Rogue   |      59 | 16,345 | 88,534 | 3.96 |
| Warrior |      52 | 12,749 | 72,389 | 3.77 |
| Hunter  |      14 |  2,678 | 15,000 | 3.83 |

132 reports from 2026-11-16 to 2026-12-19. The 10 with the most procs, with their fights: THCqRKwafgtvZ3nL 2-22;
hbL2mdXDctngp4x1 18-33, 35-75; mV1jdqLrayZbxCzB 1-2, 4-36, 39-65, 67-68, 70-74; qLHAyCQXv9bd8tmN 1, 3-5, 7-48, 50-62;
xd9njVq8A6cQwYFH 10-36, 38-69; vZ24gWk8NmhXnH7q 1-8, 10-39, 41-50; FfmxcXyvrw6CGABk 1-8, 10-56, 58-75, 77-83;
36yBrFnK1TC8PMdZ 6-19, 21-50, 52-60; KA9mGjR8NB7yxfdM 10-23, 25-86; gkrmGybhwZXaPfq1 7-45, 47-50, 52-74.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), every report on disk whose gear snapshots show
  a wearer of Demonfork; 132 reports for it
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; §Demonfork (12621) gives its reports' builds. The reports are other players', so the hotfix each player
  ran is not recorded
- Date: 2026-11-16 to 2026-12-19
- Pull request: not yet opened

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on Demonfork.
