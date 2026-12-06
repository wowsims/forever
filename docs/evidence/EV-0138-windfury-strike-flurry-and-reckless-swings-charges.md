# EV-0138: Windfury Totem hits, Flurry and Reckless Swings charges after push 114115

- Claim: a Heroic Strike or Cleave spends one warrior Flurry charge and one Reckless Swings charge per cast, landed or
  not and on one target or two; Whirlwind, Bloodthirst and Hamstring spend no Reckless Swings charge; a Windfury Totem
  hit spends no Flurry charge, starts or refreshes Flurry on a crit, spends Reckless Swings and Gore Drinker
  charges, rolls Unbridled Wrath at the white swing's rate, and grants the rage of a main-hand white hit.
- Sources: combat log, a level 60 dual-wield Fury warrior (Flurry, Unbridled Wrath, Reckless Swings, Gore Drinker) and a
  level 60 Protection warrior with none of those talents, an Upper Blackrock Spire group with Windfury Totem rank 3
  (hit 10610), 2026-11-16 21:30 to 21:56 UTC
- Game build: 1.60.1.70938, hotfixes up to push 114115, relogged
- Date: 2026-11-16
- Pull request: #1069

## Method

Unbridled Wrath's energize, Reckless Swings' stack removal and energize, and Gore Drinker's stack removal log 16 to 25
ms after the hit that causes them. Credit each to the warrior's latest own hit within the 60 ms before it.

A Flurry charge a Heroic Strike or Cleave spends logs in the cast's ms, before its damage lines. A charge a white swing
spends logs 0 to 47 ms after it (median 17).

Count a cast as clean when no white swing, Windfury hit or Flurry refresh falls in its window.

Read rage from the warrior's own resource fields on the lines just before and after a Windfury hit. Use only pairs with
no other swing, ability, energize or damage taken between them.

All counts are the Fury warrior's, except the Windfury hit rage, which counts both.

## Flurry

Clean casts with Flurry up, by the charges each spent:

| Cast                     | Casts | Charges spent |
| ------------------------ | ----: | ------------- |
| Cleave, 2 targets landed |    22 | 1 each        |
| Cleave, 1 of 2 landed    |     3 | 1 each        |
| Cleave, 1 target         |     2 | 1 each        |
| Heroic Strike, landed    |     8 | 1 each        |
| Heroic Strike, dodged    |     1 | 1             |

One more Cleave seems to spend 2. A white swing 26 ms before that Cleave spent the second.

Of 74 Windfury hits while Flurry was up, 68 have no charge removal after them. 4 have one that a white swing, Heroic
Strike or Cleave explains. The other 2, and one more like them, are dodged or parried Windfury hits that share their ms
with a Flurry refresh and removal pair.

That pair occurs 50 times in the log. Each follows a crit by 16 to 60 ms (Whirlwind 24, white 16, Cleave 4, Bloodthirst
2, other 4). A white swing or Whirlwind sits 16 to 17 ms before each of the three Windfury hits.

Every Windfury hit crit applied or refreshed Flurry, 22 of 22:

- With Flurry down, 8 applied Flurry (7 clean).
- With Flurry up, 14 refreshed Flurry (5 clean, 9 with another crit nearby).

The 79 Windfury hits that did not crit gave none.

Not settled: the same refresh and removal pair follows Whirlwind crits (24 cases), so Whirlwind may spend a Flurry
charge on a crit.

A Heroic Strike or Cleave that crits spends its charge in the cast's ms, before its damage lines. The crit then sets
Flurry to 3 charges, so the cast ends with 3. Count clean casts with no other own hit within 70 ms either side:

| Cast                | Flurry before | Flurry lines after the cast | Casts |
| ------------------- | ------------: | --------------------------- | ----: |
| Cleave, crit        |             0 | applied                     |     2 |
| Cleave, crit        |             1 | removed, applied            |     1 |
| Cleave, crit        |             2 | removed to 1, set to 3      |     5 |
| Cleave, crit        |             3 | removed to 2, set to 3      |     2 |
| Heroic Strike, crit |             2 | removed to 1, set to 3      |     1 |

## Reckless Swings

The log holds 141 Reckless Swings energizes, each with a stack removal (143 removals).

| Cast while it was up | Casts | Stacks spent per cast   |
| -------------------- | ----: | ----------------------- |
| Cleave               |    19 | 1, on 1 or 2 targets    |
| Heroic Strike        |     3 | 1                       |
| Whirlwind            |    12 | 0, on 1, 3 or 4 targets |
| Bloodthirst          |    11 | 0                       |
| Hamstring            |     6 | 0                       |

- Landed white swings spent a stack 106 of 106 times while Reckless Swings was up.
- Missed white swings spent 0 of 22.
- Windfury hits spent 14, credited to 13 Windfury hits, so one is credited to the wrong hit.
- Whirlwind's 78 hit lines while Reckless Swings was up spent none.

## Unbridled Wrath and Gore Drinker

| Landed hit    | Unbridled Wrath | Gore Drinker stack spent, while up |
| ------------- | --------------- | ---------------------------------- |
| White swing   | 276/469 = 58.8% | 150/193 = 78%                      |
| Windfury hit  | 61/103 = 59.2%  | 9/17 = 53%                         |
| Heroic Strike | 14/20 = 70.0%   | 6/10 = 60%                         |
| Cleave        | 111/165 = 67.3% | 38/58 = 66%                        |
| Whirlwind     | 2/425 = 0.5%    | 26/161 = 16%                       |

## Windfury hit rage

Fifteen Windfury hits have a clean rage reading. All fifteen gained rage, each the amount the same warrior's main-hand
white hits give:

| Warrior    | Windfury hit    | Windfury hit crit |
| ---------- | --------------- | ----------------- |
| Protection | 9.3 to 9.4 (10) | none clean        |
| Fury       | 9.6 to 9.7 (3)  | 19.3 to 19.4 (2)  |

The logs EV-0136 counted, up to 2026-11-16, show the Windfury hit granting no rage.
