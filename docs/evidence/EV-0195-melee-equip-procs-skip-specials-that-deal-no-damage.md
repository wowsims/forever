# EV-0195: Melee equip procs skip landed specials that deal no damage

- Claim: Iceblade Hacker's every-hit 1298414 never answers a landed main-hand special that deals no damage, and the
  rolled equip procs of Hand of Justice 15600 and Ironfoe 1301046 and the every-hit procs of Force Imbued Gauntlets
  1302248, which names either hand, and Dreadfrost Saber 1294939 answer one at a quarter or less of their share on a
  damaging special.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the warrior wearer streams on disk for each item, in
  the fights whose gear lists the item: Force Imbued Gauntlets 21 reports, Ironfoe 27, Hand of Justice 542, the reports
  and fights §Reports lists
- Game build: 1.60.1.70862 to 1.60.1.71091 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-10 to 2026-11-24
- Pull request: #1226
- Later count: Iceblade Hacker, §Count of the 2026-12-08 to 2026-12-09 reports
- Later count: Force Imbued Gauntlets' share of landed hits with its damage, §Count of the 2026-11-13 to 2026-12-19
  reports
- Later count: Dreadfrost Saber, §Count of the 2026-12-08 to 2026-12-19 reports

## Method

Take each warrior wearer's own events in the fights whose gear lists the item. A trigger is a landed event:

- A damaging special's damage event with a hit, crit, block, blocked crit or glance.
- For a special that deals no damage, the debuff it puts up (applied, stacked or refreshed).

The debuffs are Sunder Armor, Rend, Concussion Blow and Disarm, with Taunt as the control. Count a trigger as answered
when the item's event follows on the same target inside the window:

- Force Imbued Gauntlets' damage: −80 to 500 ms.
- An extra attack: −80 to 80 ms.

Take the same window 1 s later as the background. Wide windows catch the proc of a white swing near the trigger, which
is why Taunt reads above its background on Force Imbued Gauntlets.

## Counts

Answered share, then background, in percent. The number in brackets is the triggers counted.

| Trigger               | Force Imbued Gauntlets | Ironfoe              | Hand of Justice       |
| --------------------- | ---------------------- | -------------------- | --------------------- |
| Sunder Armor          | 32.9 / 18.9 (4,621)    | 0.65 / 0.13 (1,545)  | 0.19 / 0.08 (37,550)  |
| Rend, applied         | 40.0 / 18.3 (120)      | 0.90 / 0 (222)       | 0.31 / 0.04 (4,815)   |
| Concussion Blow       | 29.7 / 27.9 (226)      | 0 / 0 (57)           | 0.05 / 0.05 (1,964)   |
| Disarm                | 33.3 / 44.4 (9)        | 0 / 0 (12)           | 0.80 / 0 (251)        |
| Taunt (hears nothing) | 32.3 / 22.9 (961)      | 0.33 / 0 (303)       | 0.17 / 0.09 (9,528)   |
| Revenge               | 94.7 / 16.0 (2,556)    | 5.28 / 0.40 (757)    | 1.41 / 0.09 (33,834)  |
| Shield Slam           | 93.7 / 15.5 (3,347)    | 4.96 / 0.41 (987)    | 1.30 / 0.07 (38,363)  |
| Heroic Strike         | 96.6 / 14.1 (446)      | 5.89 / 0.11 (950)    | 1.95 / 0.10 (17,509)  |
| Main-hand white swing | 95.7 / 11.2 (10,833)   | 11.5 / 0.53 (23,581) | 3.07 / 0.15 (446,104) |

- Ironfoe and Hand of Justice: a special that deals no damage is answered at a quarter or less of their share on a
  damaging special. Hand of Justice's Disarm on 251 triggers is the exception.
- Ironfoe and Hand of Justice: each is both rolled and an extra attack, so these counts do not tell which of the two
  keeps it off.
- Force Imbued Gauntlets: it reads 14 points above its background on Sunder Armor, 22 on Rend's 120, 9 on Taunt and 79
  on Revenge. The Sunder Armor and Rend readings are the white swings its wide window catches, not a proc of its own.

## Reports

Report codes and fights, from the fights whose gear lists the item.

Force Imbued Gauntlets: 2DC7xQNm9wHJnVF4 6; 4f2ygdYCzFAvqc6K 6, 10, 13; 9JZtRr8xj46N3fng 1, 3; 9nX7rz3h2bvPJBaH 1;
B1WXm7QGV4hdHLbK 32; Bg6fnXdYLqHtRhwp 1; DH3dT6tYLKmMrNz8 6; Fhdty4J8jrDV7cbn 1, 3; HmF9nyBdrvAL1wKt 1, 24;
JmTh2g1fbrqZaRwH 1; MB1yTdQ9xmRXPaK8 1, 11; RJXQC67jbzATWdx1 1; Tmbn84VwC13A7kDr 39; W3DMV9g1FxbkAjaP 1;
aZKTvVcCHLwhgXzM 6; bMVJtkRrhZpYfa8d 2; f36RaB12wyDcTCGY 1; h4gWnT3HLBbYzMcK 1; k1taHbwL76Cnxv4m 4;
m6htAf2g7FvD3WVj 1, 3, 5, 7, 9, 11, 13, 15, 17; rYgfPHhG4DKxZF3p 1.

Ironfoe: 1MA3qWLGa8v2hdXP 3, 41, 42; 6fxJHmdyR8DTLhBt 3, 17, 23, 25, 35, 37, 40, 44; BFtRGWmNv8JV1Tbq 2;
DTMvbWAqcHGPn8xg 11, 14, 18, 26, 29, 31, 40, 43; F27ZvazHdY4RjVAQ 1; FCfzwGJ2NqBZtYcb 1; FLtpV1h8GTz6rgAc 1;
Hn8yXmQgGJdZawL3 1; KLRwMraFATG1XnWZ 1; PqK7NWmpYF1zA4fT 155; Yvtw3nWdD7Tz2pxh 1, 5; Z6Xm92K3zgfrqM84 1, 6;
aFtMHKAG1vjTCwcq 4, 15, 21, 26, 28, 34; apMdm4GJH32L1DVC 1; c486my2FLjHPbDX7 22;
c9yNWjx1PdfgFrmX 8, 12, 16, 21, 31, 34, 36, 42, 44; daTq1vcjC3QBntb8 4, 21, 27, 35, 37; fprTQwWyDJK7gamC 3;
gT3zDPraq8KMxH6b 1, 5; gdBnpzCGaJ2THt3y 1; gmfpNjd3zBwkr64b 2; n7dy3G4VmhZrzF6R 7; nXZWfk1jK83YATyP 4;
tvCnHVb9xhpAT2XK 1; v8L6NkQTzMV2mWq3 5; vT1rMa2cNGXLfqp7 9, 12; vYjL3q712CyTGkQh 1, 15.

Hand of Justice: 542 reports, too many to list; every warrior wearer stream on disk with the item in the fight's gear,
16GhDNRmVn8KWjBT and 1AJgnPFRhjQtacVW among them.

## Count of the 2026-12-08 to 2026-12-09 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the streams on disk of 438 warriors with Iceblade
  Hacker 13952 in the main hand, in 418 reports from 2026-12-08 00:00 to 2026-12-09 05:00 UTC, too many to list
- Game build: 1.60.1.71309 and 1.60.1.71346 by report date, after the hotfix of 2026-12-08 at about 21:00 UTC; whether
  each player relogged is not recorded
- Date: casts from 2026-12-08 21:00 UTC to 2026-12-09 05:00 UTC
- Pull request: #1486

Take each wearer's own events in the fights whose gear puts the item in the main hand. Take every cast of the warrior
that has a target, from 2026-12-08 21:00 UTC on. Leave a cast out if either of these holds:

- Another hit of the warrior lands on that target within 300 ms of it.
- Its own hit is a killing blow.

Sort the rest by the cast's own hit. A miss, dodge or parry within 50 ms of the cast is avoided. Otherwise the cast
deals damage or deals none. Count the 1298414 damage events on the same target 300 to 560 ms after the cast. The window
fits the Frost damage's 0.4 s travel. Take the same window 1 s later as the background.

Casts by the number of Frost damage events in the window, then the share with one or more and the background share.

| Cast                             |  Casts |      0 |      1 | 2 or more | One or more | Background |
| -------------------------------- | -----: | -----: | -----: | --------: | ----------: | ---------: |
| Sunder Armor 11597, no damage    | 14,432 | 14,418 |     12 |         2 |        0.00 |       0.13 |
| Rend 11574, no damage            |  1,137 |  1,136 |      1 |         0 |        0.00 |       0.12 |
| Concussion Blow 12809, no damage |    777 |    776 |      0 |         1 |        0.00 |       0.15 |
| Disarm 676, no damage            |    108 |    108 |      0 |         0 |        0.00 |       0.18 |
| Taunt 355, no damage             |  4,221 |  4,220 |      1 |         0 |        0.00 |       0.18 |
| Heroic Strike 11567, damage      |  4,745 |    340 |  4,403 |         2 |        0.93 |       0.07 |
| Revenge 11601, damage            | 16,058 |    850 | 15,077 |       131 |        0.95 |       0.12 |
| Shield Slam 23925, damage        | 19,412 |    957 | 18,281 |       174 |        0.95 |       0.11 |
| Cleave 20569, damage             | 16,178 |    616 | 15,548 |        14 |        0.96 |       0.08 |
| Bloodthirst 23894, damage        |    585 |     59 |    526 |         0 |        0.90 |       0.18 |
| Victory Rush 402927, damage      |    730 |     60 |    670 |         0 |        0.92 |       0.12 |
| Shield Bash 1672, damage         |  1,282 |     39 |  1,233 |        10 |        0.97 |       0.10 |

- Sunder Armor, Rend, Concussion Blow and Disarm: 16 of 16,454 casts that deal no damage show the Frost damage.
- Taunt: 1 of 4,221 casts shows it.
- Heroic Strike, Revenge, Shield Slam, Cleave, Bloodthirst, Victory Rush and Shield Bash: 0.90 to 0.97 of the casts
  that deal damage show it, almost always once.
- Execute: EV-0272 §Iceblade Hacker counts it.
- Warblade of Caer Darrow and rogue wearers were not counted.
- Dreadfrost Saber: §Count of the 2026-12-08 to 2026-12-19 reports counts it.

## Count of the 2026-11-13 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3006), every report on disk whose gear
  snapshots show a wearer of Force Imbued Gauntlets; 90 reports
- Game build: 1.60.1.71037 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-11-23 to 2026-12-19
- Pull request: #1720

Run EV-0322 §Method for hits the wearer deals on Force Imbued Gauntlets' every-hit 1302248, whose damage is 1302247. The
trigger states a `ProcChance` of 100 and no rate.

- White swings: 47,912 of 50,975 landed white swings (94.0% [92.8, 95.0]) have its damage, on 90 wearers.
- Every landed hit, either hand: 108,101 of 117,898 (91.7% [89.4, 93.6]).
- Targets: on 175 targets with 30 or more white swings at 90% or more, white swings read 98.4% (35,755 of 36,351). The
  low targets are elites and guards (Steelbark Ancient 58.1% of 313, Frost Elemental 83.2% of 476).
- Paladins: Seal of Fury's hits read 20.8% and Judgement of Fury's 3.6%.
- Wearers: 86 warriors and 4 paladins.

The scripts are `count.py` and `run_all.sh` in `requests/forever-nonfinal-1219/analysis/chance` in the log parser's
folder, and the output `out_18383.txt`.

## Count of the 2026-12-08 to 2026-12-19 reports

- Sources: as EV-0012 §Count of the 2026-12-08 to 2026-12-19 reports, 19 reports
- Game build: as EV-0012 §Count of the 2026-12-08 to 2026-12-19 reports. The reports are other players', so the hotfix
  each player ran is not recorded
- Date: 2026-12-08 to 2026-12-19
- Pull request: #1730

The count is EV-0012 §Count of the 2026-12-08 to 2026-12-19 reports, run on Dreadfrost Saber's proc 1294940. A landing
is the debuff the ability applies, stacks or refreshes. EV-0012 §Dreadfrost Saber (274603) gives the shares of the
landed main-hand hits that deal damage on the same units.

- Sunder Armor: 2.1% [1.5, 2.9], 29 of 1,363 landings, 8 warriors.
- Rend: 5.3% [2.2, 8.3], 10 of 188 landings, 8 warriors.
- Concussion Blow: 0 of 43 landings, 6 warriors.
- Cheap Shot: 0 of 50 landings, 5 rogues.
- Garrote: 0 of 24 landings, 4 rogues.
