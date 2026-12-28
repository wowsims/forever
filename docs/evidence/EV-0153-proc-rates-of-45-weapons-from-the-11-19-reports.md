# EV-0153: Proc rates of 9 weapons from the Warcraft Logs reports up to 2026-11-19

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it. Angerforge's Battle Axe, Archeus, Blade of the Basilisk, Diabolic Skiver, Plaguefang, Silent Fang, Wraith Scythe
  and Wyvern Tailspike are measured, and Bleeding Crescent observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every indexed wearer of the weapons; 2,155 reports in all
- Game build: 1.60.1.70790 to 1.60.1.70959 by report date; the sim's database is 1.60.1.70959, push 114196; the hotfix
  each player ran is not recorded
- Date: 2026-11-05 to 2026-11-19
- Pull request: #1108
- Later count: Wraith Scythe, §Count of the 2026-11-12 to 2026-11-29 reports
- Later count: Diabolic Skiver, §Count of the 2026-11-05 to 2026-12-08 reports
- Later count: Blade of the Basilisk, Silent Fang and Wyvern Tailspike, §Count of the 2026-11-05 to 2026-12-19 reports
- Later count: Archeus, §Count of the 2026-11-05 to 2026-12-20 reports

## Method

A proc is an event of the item's proc spell: a damage event, or an apply, refresh or stack of its aura. Count events of
one proc within 50 ms once. Count them separately when the same spell, target and kind repeat (two procs that landed
together). Count a proc that grants a damage shield once per apply or refresh of the shield. Key a target on its NPC id
and its instance together, so two mobs of one NPC id stay apart.

The rolling hits are the ones the class census (EV-0155) finds rolling a weapon proc, each on its own hand's weapon:

- landed white swings.
- every other landed hit on the melee table the wearer casts, on the main hand:
    - the specials the census reads (Sinister Strike, Eviscerate, Hemorrhage, Kick, Revenge, Cleave, Heroic Strike,
      Overpower, Slam, Hamstring, Stormstrike, Raptor Strike, Wing Clip).
    - those it reads on thin samples or does not settle (Backstab, Mortal Strike, Bloodthirst, Gouge, Riposte, a
      two-hander's Whirlwind).
- every landing of a melee-table ability that logs a debuff and no damage, on the main hand. These are Sunder Armor,
  Rend, Rupture, Cheap Shot, Kidney Shot, Expose Armor, Disarm and Concussion Blow.
- Windfury Weapon and Windfury Totem hits, once each.
- a hunter's Multi-Shot, Arcane Shot, Aimed Shot and Summon Hawk hits, and the landings of Serpent Sting, Concussive
  Shot and Scorpid Sting. All of these roll the ranged weapon.
- a dual wielder's Whirlwind, once per hand. Each target takes both weapons' hits at one millisecond. The larger hit
  rolls the main-hand weapon and the smaller the off-hand weapon.
- the strike chain (EV-0145): the first landed melee-table strike of a weapon proc within 30 ms after a main-hand white
  swing is one more roll. A magic proc adds none, and neither does a strike with its own cooldown.

The following roll nothing:

- Sap, Death Mark, Shield Slam, Shield Bash, Thunder Clap and Volley.
- Periodic ticks, damage shields, Deep Wounds, Sweeping Strikes hits, poisons, imbue strikes, pets and spells.

Leave out Shank hits.

Leave out Execute and Judgement of Command, which the count takes as two rolls. Leave out Mongoose Bite and Mocking
Blow, whose few hits do not settle whether they roll once or twice. Count the hits of all four as no roll. Drop every
proc from 20 ms before one of them to 50 ms after it.

A proc that lands on the target logs almost never on a killing blow. Over the 45 weapons #1108 counted, 3.7% of the
white swings that leave the target alive are followed by a proc. For the killing ones the share is 0.7%. A proc that
buffs the wearer logs as usual. For a proc that lands on the target, take a killing blow (a hit with overkill) as no
roll. Drop such a proc from 20 ms before a killing blow to 50 ms after it. Take a killing blow as no lone unit either.
Some reports list one stretch of the log under several fight ids. The stretch's events come several times over. In a run
whose white swings repeat, to the millisecond and the point, keep each event once.

Leave paladins out of every rate, since their rolls are not settled. They read above the other classes on some weapons
and below them on others (owner ruling, 2026-11-19). Leave out druids in Cat, Bear or Dire Bear Form, since they swing
the paw and not the weapon. Count a run logged in two reports once. Drop a stretch of activity with no proc where
several were due, as the item swapped away. The drop covers the hits and the lone units alike.

Take the all-hits rate as the procs over the sum of each rolling hit's weapon base speed over 60. Take its interval from
2,000 bootstrap draws of whole wearers. Under 5 wearers, add a Poisson interval. Hits split between the hands are
fractional, so the class rows are rounded. A class row counts every wearer of the class, those with no rolling hit
included. A section's wearers count those with a rolling hit.

Three rates over lone units check it. A lone unit is a hit with no other event of the wearer within the proc's window
before or after it. An event is any ability, tick, debuff or heal, on any target. Count a proc in that window once.

- One-hand white: lone landed white swings of wearers with nothing in the off hand. Dual wielders' lone swings are split
  between the hands by timing and damage. About 10% get the wrong hand, so the dual-wield white rate reads low and is
  listed but never compared. For a ranged weapon, lone Auto Shots take the place of white swings.
- Specials: the specials the census reads, listed above, and Rend's landing, on the main hand. Multi-Shot, Arcane Shot,
  Aimed Shot and Serpent Sting's landing on a ranged weapon. The other melee hits, Sunder Armor and Windfury hits are
  not in it.
- Two-roll abilities, priced as one roll: a true double roll reads about twice the white rate. This checks the roll
  table and sets no rate.

A direct proc logs within about [-10, 100] ms of its hit. A proc spell whose game files row has a missile speed lands
after its flight. Take its window as the 2nd to 98th percentile of the delay after isolated hits, plus 10 ms.

Take the rate over all hits, rounded to 0.05, as the rate. This holds where the one-hand white rate or the specials rate
agrees with it. Each of those rates needs 50 or more procs. Two rates agree when their intervals overlap. Where they
disagree, the rate is open. No weapon in this file is.

Three cases take the rate over all hits as it stands:

- a stacking debuff refreshed at full stacks, which often logs nothing.
- a proc whose travel window passes 400 ms or reaches past the isolation, which has no usable lone unit.
- a weapon whose lone-unit rates stay under 50 procs.

Such a rate is observed, unless a separate count checks it (Spellsever Crossbow and Bow of Searing Arrows, from #1108's
review). A rate is measured when both hold:

- a lone-unit rate checks it.
- 5 or more wearers of more than one class give it with an interval within 10% of the read either side.

Otherwise it is observed.

Scripts and inputs, in `forever-ppm-review-1108/final-1119-v12`: `analyze.py` for the rates, `MEASUREMENT.md` for the
method, and `targets_final.json` for each weapon's rate and call.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon                  |   Item | Rate | Call     | All hits [95%]    |   Procs / hits | Wearers | One-hand white | Specials   |
| ----------------------- | -----: | ---: | -------- | ----------------- | -------------: | ------: | -------------- | ---------- |
| Angerforge's Battle Axe |  11816 |    2 | measured | 2.01 [1.93, 2.10] | 1,068 / 12,283 |      14 | 1.70 (298)     | 2.25 (27)  |
| Bleeding Crescent       |   6738 |    1 | observed | 0.99 [0.90, 1.09] |   482 / 12,205 |      31 | 0.95 (69)      | 0.87 (50)  |
| Plaguefang              | 279876 |    2 | measured | 1.98 [1.87, 2.11] | 2,944 / 42,419 |      55 | 1.99 (560)     | 1.98 (324) |

## Angerforge's Battle Axe (item 11816, spell 1300783): 2, measured

1,068 procs on 12,283 rolling hits, 14 wearers, 14 runs, in the main hand: all hits 2.01 [1.93, 2.10]. The rate is all
hits, which the one-hand white rate agrees with. One-hand white: 1.70 [1.41, 2.00], 298 procs on 4,035 lone units, 14
wearers. Specials: 2.25 [2.24, 2.56], 27 procs on 277 lone units, 2 wearers. Two-roll abilities, priced as one roll:
0.00, 0 procs on 2 lone units. Direct: window [-10, 100] ms, median 0 ms, 98th percentile 0 ms, 257 isolated hits.
Reports from 2026-11-10 to 2026-11-19.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Shaman  |      13 |   965 | 11,204 | 1.99 |
| Warrior |       1 |   103 |  1,079 | 2.20 |

Reports and fights: 1GBhzTR8CZwcJfFV 20-32, 35, 37-38, 40-51, 53-63, 65-66, 68-82, 84-88, 90-99; 4rfgMCY9qjyvQhHD 1;
8CbGckB9gavMh6QW 1, 3-6; AfJ6DYbh9dmkgHZL 1-2; CYbmtxQ1THrG248Z 1-2; GWL9jZvR4rpaKftb 1-4, 6-8, 10, 12-13;
HZpdWaVtA8TM6bqX 1; Kfk36GzDwnPVbHaN 1-18; cgmhtvNdTGCn7f6L 73-84; dnDg7j9kRw6WtbML 55-61, 63-69; jKQDqkwmx46ZLBFg
17-24; jr7TAd93qLPxWzhp 1-2; zmDY4LVX7N8vh9aR 1-3; znBQHJTxXapkRLt3 1-11.

## Archeus (item 2000, spell 18091): 1, measured

- Count: §Count of the 2026-11-05 to 2026-12-20 reports

789 procs on 14,130 rolling hits, 80 wearers, 80 runs, in the main hand: all hits 0.999 [0.917, 1.075].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 0.933 [0.850, 1.038], 296 procs on 5,675 lone units, 79 wearers.
- Specials: 0.972 [0.783, 1.135], 208 procs on 3,827 lone units, 71 wearers.
- Two-roll abilities, priced as one roll: 0.861, 23 procs on 478 lone units, left out of the rate.
- Classes: warriors read 1.005 [0.893, 1.097] (589 procs, 16 wearers) and hunters 0.982 [0.854, 1.117] (200 procs, 64
  wearers).
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 504 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (70 active minutes, 14% of hits, in 5 runs) moved the read from 0.878 to 1.015, and
  taking the chance rise back out (1.016) to 0.999.
- Game build: 1.60.1.70862 or 70888 in 1 report, 70938 in 20, 70959 in 12, 71037 in 17, 71139 in 24, 71309 in 5 and
  71346 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      16 |   589 | 10,487 | 1.00 |
| Hunter  |      64 |   200 |  3,643 | 0.98 |

80 reports from 2026-11-10 to 2026-12-11. The 10 with the most procs, with their fights: zJ39TWtLDdHwncgf 1, 3-16;
pm4WAJPRLBdwbxnz 1-7; b186j7df4hKxNPkV 1-18; rCtWwA2JPQZ3pfY8 1-5; KBZyYLg1WTqm6Chw 1-14; FfAC3tWBxbp2HV9j 1-3;
xbvpjkzYJ7hqGw4Z 1-6; 2qk4MYw7cr8KGFtm 1-8; 1Lx9kRqGFZ3twHbD 1-5; cmkPxfqF1Zw8jCvB 1-3.

## Blade of the Basilisk (item 8223, spell 10351): 1.1, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

431 procs on 12,247 rolling hits, 11 wearers, 12 runs, in the main hand or the off hand: all hits 1.096 [0.996, 1.199].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 0.928 [0.735, 1.087], 86 procs on 2,888 lone units, 9 wearers.
- Specials: 1.005 [0.803, 1.259], 55 procs on 1,704 lone units, 10 wearers.
- Dual-wield white swings, which set no rate: 0.722 [0.453, 1.093], 22 procs on 949 lone units, 2 wearers (a Poisson
  interval: under 5 wearers), under 50 procs.
- Hands: 11 runs in the main hand and 1 in the off hand.
- Direct: window [-16, 100] ms, median 0 ms, 98th percentile 0 ms, 137 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (39 active minutes, 8% of hits, in 4 runs) moved the read from 1.018 to 1.096.
- Game build: 1.60.1.70938 in 2 reports, 70959 in 3, 71037 in 2, 71139 in 2, 71346 in 1 and 71427 in 2.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       9 |   347 | 9,714 | 1.11 |
| Rogue   |       2 |    84 | 2,533 | 1.03 |

12 reports from 2026-11-16 to 2026-12-17, with their fights: 6qbB7QxdKz4tDTXM 15-18, 20-24; 7fgdkyv1njDKa8Gc 6-11;
7rRDJLM2KTjHWzPZ 1-31; 8kFbLv24Dz9QYrdc 1-12; C6dXGrD9hazg1bwB 10-14; YkrwcDz69Byq1X73 5-6; g6AxZFQ1GYkrWhqd 3-4;
hYHBQ9ZJX3vFAnkj 7-14; qa1tKFnvZ98hwj6x 1-6; vYmFJGLbwPWNcdxA 1-15, 17-25; xH8TDPQKb6mYragf 1-2; zHxM4BKraht1DjkT 1-4.

## Bleeding Crescent (item 6738, spell 16403): 1, observed

482 procs on 12,205 rolling hits, 31 wearers, 32 runs, in the main hand: all hits 0.99 [0.90, 1.09]. The rate is all
hits, which the one-hand white rate and the specials rate agree with. Observed: its interval reaches further than 10%
from the read. One-hand white: 0.95 [0.79, 1.16], 69 procs on 1,817 lone units, 10 wearers. Dual-wield white: 0.76
[0.53, 1.11], 62 procs on 2,041 lone units, 18 wearers. Specials: 0.87 [0.57, 1.13], 50 procs on 1,445 lone units, 22
wearers. Two-roll abilities, priced as one roll: 2.10, 11 procs on 131 lone units. Direct: window [-11, 100] ms, median
0 ms, 98th percentile 0 ms, 166 isolated hits. Dropping the swapped stretches (99 active minutes, 21% of hits, in 5
runs) moved the read from 0.78 to 0.99. Reports from 2026-11-13 to 2026-11-18.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |      11 |   280 | 7,598 | 0.92 |
| Rogue   |       3 |   117 | 2,209 | 1.32 |
| Shaman  |       3 |    46 | 1,265 | 0.91 |
| Hunter  |      15 |    39 | 1,133 | 0.86 |

Reports and fights: 1WC3Bnw4A7RKpLDj 1-4; 1rdmQ9wptPWHfNG6 1-4, 6, 8-9, 11-23; 37gGDYxn4ZKLbMV1 1-7; 8KwxgLPtkpD7h2Ry
4-5, 8-32; 9CGYv1Jp24aWyhf8 1-2; 9mZgR7wqPxWMat6L 8-13; AwkvX3Tt1jqLhMVc 1, 3; B3vtVgmqMTHDAxNY 1-10; CLbmK261T3d9gAR4
1-6; CNWJgkfyAhjB3vRt 1-11; FbNk9QwxY7nG618P 1-19; H4NThcMa2dfR8gGr 1-2; NgAWV9MGwvbFLBC1 1; NwKVWqHfgk1jLvAG 1-5;
P8Znjv1fgBD2CAVY 6-12; QDVfcwHpjZRzL94q 1-6, 8-13; RPnVYQcG9xTJh1ar 1-4; WnvfNJK8dQG9xPMY 1-2; XgZdn3D9KR8cfLNY 1-10;
YhCcTtxfGJR82M7Q 1-11; ZAWJk6BdKhr9nC8T 1-6; ZyGV2gN1w6jc7zM9 1, 3-5, 7-18; f2zK39XdhnNqZJgR 1-2, 5; fjb2rRngTPa48WA9
1-4; h92ZHrfm3RFQtYvT 1-8; jC4HdxZGVNLz1Yvm 1-2, 4-6; jGrv6B1hNMDJPc3W 7-10; kmBptFTG68Dcq3jx 9-10; mQ4MqkD1nbaBXLdy 2,
4-6; npbfVjrQdDLhtRWY 20-22; pKn8wBZcQ62PyJH7 12-24; tD7Rm3GBjdqPzhwC 16-17.

## Diabolic Skiver (item 9475, spell 18206): 1.85, measured

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

1,566 procs on 17,309 rolling hits, 53 wearers, 57 runs, in the main hand: all hits 1.87 [1.71, 2.02]. The rate is all
hits, which the one-hand white and specials rates agree with. One-hand white: 1.83 [1.61, 2.05], 595 procs on 6,735 lone
units, 53 wearers. Specials: 1.90 [1.65, 2.14], 257 procs on 2,801 lone units, 37 wearers. Two-roll abilities, priced as
one roll: 1.61, 23 procs on 295 lone units, left out of the rate. The paladin check sets no rate. It reads lone white
swings 2.34 [2.06, 2.65], 238 procs on 2,108 lone units, 18 wearers. That is apart from all hits. Direct: window [-11,
100] ms, median 0 ms, 98th percentile 1 ms, 842 isolated hits. Lone units are isolated on the hit's own target. Dropping
the swapped stretches (48 active minutes, 8% of hits, in 3 runs) moved the read from 1.71 to 1.87. 3 runs logged in two
reports count once. Left out: 119 of 177 runs in Cat or Bear Form. Reports from 2026-11-10 to 2026-12-02.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |       8 | 1,019 | 11,173 | 1.89 |
| Hunter  |      45 |   547 |  6,136 | 1.84 |

Reports and fights: 1dXDVmCn82Ky69rZ 1-3; 1javmtD7nfNHYJZM 1-15; 26dz1ZtycBv7rn9g 1-3; 2zXhygVYpkrMZGxT 12-15;
3HRN4JXQaDqGFAKp 1-2; 4PF3YTaV1MrgnzNK 1-10; 4ky7qHGcVFP3QTaL 1; 7gWZKLnBmty1cT3J 1; 8D3YctJBwmCGjakT 1-8;
8fxrKnvF9B37t6Aw 1-24; 94fVcDCNBLztXh1k 1-12; 9m7XbQA4dHhxMVkn 1-11; 9pJCQk8gz1byGr64 1-15; DzXw7yf3t9LVAnNk 1-2;
FRwzvMCcZd6m8p4P 1-15; FTX6zYQCLktJ1g9r 1-10; FvqNn8XAhHD6M4pY 1-10, 13; GTFBw8tgWL6vjdaR 1; Gkaw4bQFJjhCxn8f 1-3;
HGn9XrYNPvwKtC1m 1-5; HJFN3LKMXkWm7rab 1-32; LhRbKv1WV4FC27HQ 1-7; Mt3FbRQNLyWrdpJP 1; NR1k2zLFqKt7GXAD 6;
NjrRBTmgdyAWn8bf 1-9; NwqCWrRgmDB4aFbY 1-8; Q8tqzB9DK163ZTNV 1-9; RXDCK9PtZy3Jp2QA 1-3; TC2VgjLz1JH6BGfR 1-4;
TN6KZ7QaGPW4ykbJ 1-2; V6aLwv1zd3GZXg7W 1-13; VLmAcpbQxWf1CtaR 2-17; VTnJXm73prykCDWc 1-11; X47TDyBdAh2nQ6LK 1-10;
YHXAcJxWG89pMFgf 1-9; Ywhyq2aV1NFz7mHd 1-13; ZAdpVTaCwmr76MJW 1-9, 11; aL29td7vjrZMQwPH 1-2; aLDvFhA1nGtXMqK2 1-38;
bhyYq9HXd4xvAwtJ 1-13, 15; bzJdhZG4XVgAk3wn 1-2; gdhm4pQF1Xtv7N3R 1-2; gvnAQwDWXt1b7Nqm 1-5; j3F9NHxqtagPYGkJ 1-9;
jQrA6XgfY24wxLzD 1-3, 5-6; jZtdhVaHckGN72L9 1-11; jkxqbcFanJ98Nz7D 1-9; nVDpbhPLgY7NtZJ6 1-13; pGBPWgMrL9KkQZRm 1-2;
qcxrZQG46pzKRbfC 1; rDJL7nqX1VZHm9zk 1-8; tk86znZXxMCdwBKb 18-23, 25-27; tyh7xz2Z4wCX6KWA 1-8, 10-18; xjZknJqzfC82b3VA
1-9; xwrkGVNA2Z7Hq4fW 1; yVcJHz7DjAWKdv8T 1-10; zTbHr3BPvKxRCMZg 9-20.

## Plaguefang (item 279876, spell 1309315): 2, measured

2,944 procs on 42,419 rolling hits, 55 wearers, 63 runs, in the main hand or the off hand: all hits 1.98 [1.87, 2.11].
The rate is all hits, which the one-hand white rate and the specials rate agree with. One-hand white: 1.99 [1.82, 2.13],
560 procs on 8,058 lone units, 14 wearers. Dual-wield white: 1.70 [1.55, 1.82], 942 procs on 15,817 lone units, 40
wearers. Specials: 1.98 [1.69, 2.23], 324 procs on 4,674 lone units, 23 wearers. Two-roll abilities, priced as one roll:
0.00, 0 procs on 1 lone unit. Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,317 isolated hits.
Reports from 2026-11-05 to 2026-11-19.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      29 | 1,348 | 20,892 | 1.84 |
| Warrior |      19 | 1,530 | 20,519 | 2.13 |
| Hunter  |       7 |    66 |  1,008 | 1.87 |

Reports and fights: 149bNrXGaKgQL38P 1, 3; 1Hgm9RqadvcjJh2w 1; 1HpaBdm9fFXDjYPy 1-4; 1XCND7YQJ86Ax32q 1, 3, 5;
1ZJVMgcYWTyRQh2w 1-3; 3tPjXKNACMHcn9b7 1-2; 4ChPnBrVK2fJLMaX 4; 4hNWVC2Kzj8RxpZL 1, 3-4; 6TQkbpNXgGZwYat4 1-3;
6tANqvfKQP1Fkdzg 1-2; 7DKRq39nf4yvFWLG 9-14; 7NbYtg6T2pjr1yL8 1-2; 8mBLvfVzCn4tWyTM 1-3; A4NykGFTwmXKj73Y 1-2;
ARBxdp9znVDMTwJ4 1-4; AZLYpdc6r7P2CMRm 1-5; AgFRCzn6X2KDdtMr 1-11, 13-18; BgCQ6Xzp3Nh2HWkP 1, 4; Bxk8b1hKMz6vt9Vd 1;
CJZhDp9FxwRMaWYy 1-2; CdXV4pYTKPwAqBmN 1-5; CfhkbPBKAZFRGp9g 2-3; FcC4vd2DkRqyMrVT 1-2; GAK2BMH8Wt3k9JFj 1-5;
HPRbL3N7p6wFhrqk 1-3; HqQTwzArBZpPN1y3 1-12; JDH7bFz23Qakdgnh 1, 3; KAvPryL1zCdtWTxV 2, 4; KWZaQjqPLJ7Ry8Gd 1-2;
KYD67nVqZT4jxWyN 1-6; L7QHtkhacypgd3D1 1-2; MzwcDrG3fdFBRy6a 3-5; PqjRDCnyaHt13QJb 1-2, 4-5, 7-8, 10-11;
Qb7TJqYkKtgyz1ah 1; RB47hLrMjdDG8Z6a 1; Rp4QCr31TVmgyqnz 1-2; TH63PWxNv9gRarCY 1-2; TnbVQWRJ7r26CqpK 1, 3;
W8YC9TA6bcXwLRMk 1-6; Z4GKmBf1HXdtkYDL 1-5; a8cL9vKhNmkQfBGd 1-3; aVyXCj1NpnRTFKxt 1-2, 4; afNcyKHdtY2qjPCp 1-4, 6;
bcATfGPv3DX1Jnxy 1-2; d7DFtXL2jfNa8Bw4 1-5; dzTmC6F7xwLPJrq9 5-17; fTpYLw71QVR2qky8 2-13; gKmcRvAdBYqrDnbt 1-3;
jKfkzadV3BLp1cbr 3; kLB1K4faPvhmGzqV 1-5; m2FqGpwzr9cQf7PK 1; n6DtHVNKp1wgymFL 1-2; nWxftVpvMycmw2FL 1-4;
q8DXKyGLJFb1CwVp 10-13; qtcFwCBmkXz7JMH8 21-22; rKXWhHqLza39gkmA 1-2; tm2FQVrcZzfB97v8 1-2; vYQqkXLm43RJZGy7 1-3;
x9vCJk6RYqFLhWGa 2-5; xXtbFrdR4qKAQVB1 7-8; yLKXxQgrPWTnmdZA 1-3; yMNq3krVBAHxG68w 1-3; yTDCtLmVK4kq7gQ8 1-5.

## Silent Fang (item 13953, spell 1293654): 1.45, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

6,701 procs on 172,493 rolling hits, 135 wearers, 139 runs, in the main hand: all hits 1.450 [1.417, 1.483].

- Rate: all hits, which the one-hand white and specials rates agree with.
- Other items: Fight Club also carries the proc spell, so only players whose gear shows Silent Fang count.
- One-hand white swings: 1.436 [1.374, 1.500], 1,681 procs on 43,695 lone units, 92 wearers.
- Specials: 1.469 [1.402, 1.535], 1,257 procs on 31,926 lone units, 128 wearers.
- Dual-wield white swings, which set no rate: 1.369 [1.224, 1.514], 444 procs on 12,102 lone units, 42 wearers.
- Two-roll abilities, priced as one roll: 1.78, 23 procs on 483 lone units, left out of the rate.
- Direct: window [-18, 100] ms, median 0 ms, 98th percentile 1 ms, 2,580 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (280 active minutes, 5% of hits, in 22 runs) moved the read from 1.379 to 1.450.
- Game build: 1.60.1.70959 in 2 reports, 71037 in 4, 71091 in 1, 71139 in 33, 71309 in 12, 71346 in 48, 71427 in 28 and
  71542 in 11.

| Class   | Wearers | Procs |    Hits |   PPM |
| ------- | ------: | ----: | ------: | ----: |
| Warrior |     110 | 5,794 | 149,128 |  1.45 |
| Rogue   |      14 |   750 |  19,283 |  1.45 |
| Hunter  |      10 |   156 |   4,080 |  1.43 |
| Mage    |       1 |     1 |       1 | 37.31 |

139 reports from 2026-11-17 to 2026-12-19. The 10 with the most procs, with their fights: QAXBzp4PNYG3D21k 11-24;
3cp7tfDdKaJMQNPy 7-53; WMfb9raKXAkhg2mt 8-77; VawLGKFNyh1YTJrA 1-26, 28-58; VGKRtv1bfhNxXjzp 1-44, 48-49, 51-58, 60,
62-66, 68-81; VHTZCA9z6M4rNfgR 4-11, 13-26, 29-46, 48, 50-52, 54-62, 65-78; M1T37vKgcNqCzL2h 16-31, 33-39, 41-48, 50-79,
81-85; vTKbr76hCAJa82pn 5-38, 40-64; Mfmr1A6FVbw9vq4B 3-35, 37-75; 2HVm7y6tGdqcJKTp 1-26.

## Wraith Scythe (item 11920, spell 16414): 3.8, measured

- Count: §Count of the 2026-11-12 to 2026-11-29 reports

7,421 procs on 53,513 rolling hits, 30 wearers, 33 runs, in the main hand: all hits 3.78 [3.66, 3.91]. The rate is all
hits, which the one-hand white and specials rates agree with. One-hand white: 3.48 [3.25, 3.71], 956 procs on 7,497 lone
units, 14 wearers. Dual-wield white, which sets no rate: 3.19 [2.89, 3.43], 654 procs on 5,598 lone units, 16 wearers.
Specials: 3.87 [3.61, 4.12], 751 procs on 5,292 lone units, 29 wearers. Two-roll abilities, priced as one roll: 4.19, 72
procs on 469 lone units. By ability, that is Execute 72 on 468 and Mongoose Bite 0 on 1. Leave these out of the rate.
The paladin check sets no rate. It reads lone white swings 4.26 [3.69, 5.05], 143 procs on 916 lone units, 12 wearers,
not apart from all hits. Paladins in at that rate, on as many hits per lone unit as the other wearers', read 3.83.
Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,555 isolated hits. Dropping the swapped stretches (88
active minutes, 4% of hits, in 4 runs) moved the read from 3.63 to 3.78. One run logged in two reports counts once.
Reports from 2026-11-14 to 2026-11-28.

Across the 2026-11-23 hotfix, which sets no rate: the reports before 2026-11-24 01:00 UTC read 3.69 [3.49, 3.87], 2,621
procs, 15 wearers. The reports from then on 3.83 [3.71, 3.99], 4,800 procs, 15 wearers.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      22 | 5,918 | 42,545 | 3.79 |
| Rogue   |       6 | 1,340 |  9,795 | 3.73 |
| Hunter  |       2 |   163 |  1,174 | 3.79 |

Reports and fights: 6dLVNKn81FrzQmyD 35-37; 7rZ3cMdWXHwK2vn6 1-15; B6JLrnWKF9htyjv2 1; ChAHD6rfYm23KJFd 3;
DF8QypnPhWAVd9cH 2-3; DZjKqdLXkBztYJTC 1; GMHRf1kwvPmqp4ab 1-2; JChQqKVgLWykANRr 9-46; JmFMkvr9XtNQYL4j 1-2;
L2h4GAwaZPJFMrgk 1-2; MXRYKVfwg78qNCLJ 1; PtKXrwfj8zBHm2Gy 7-8; PtmYHjkDrqhdR9MA 1-6, 9-10; QJkv3RGLCyNBzYxD 6-7;
RBgAd2cK4LxmFtap 1-9; RBpWJ7zM9N3TDGQc 1; Ta4fLJj32kWzmXgw 1-29; TaCQNVZFp4MX67Yw 4-5; WT3Jd6tHr78YZD91 4;
XPgHryZdABkRDhwV 3; XYpdqWNbcZ7aHhVg 4-5; YdDVQRfKq6kCTc2Z 2-3; YfKdMX7t9vxVjwgA 1-2; YnVFyQq3w28mr41R 1;
ZQtv6AqYmdJFWwhy 7-8; ZbgJqNa4R9pfTr6n 1; cyHkNqh36TZWg4Vd 1-3, 5-6; h4gWnT3HLBbYzMcK 1; nGVxArJhwYQZF3KW 8-48, 51-53;
p1VPMyG8jgR6Ymc7 1-4; tyknhgYAVvDjbJHN 1; zfY7WknARLxtXhJ8 3-4; zxtbh1BmNVC8W2FH 10-14, 16-21.

## Wyvern Tailspike (item 5752, spell 16400): 2.05, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

1,893 procs on 30,779 rolling hits, 69 wearers, 70 runs, in the main hand or the off hand: all hits 2.040 [1.944,
2.130].

- Rate: all hits, which the specials rate agrees with.
- Other items: Naraxis' Fang also carries the proc spell, so only players whose gear shows Wyvern Tailspike count.
- One-hand white swings: 2.283 [1.547, 3.038], 36 procs on 523 lone units, 5 wearers, under 50 procs.
- Specials: 2.212 [1.908, 2.506], 167 procs on 2,504 lone units, 31 wearers.
- Dual-wield white swings, which set no rate: 1.879 [1.775, 1.992], 783 procs on 13,821 lone units, 57 wearers.
- Hands: 32 runs in the main hand, 33 in the off hand and 5 in both.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 692 isolated hits.
- Paladins: left out of the rate.
- Duplicates: 1 run logged in two reports counts once.
- Swapped stretches: dropping them (75 active minutes, 6% of hits, in 4 runs) moved the read from 1.934 to 2.040.
- Game build: 1.60.1.70862 in 1 report, 70938 in 15, 70959 in 6, 71037 in 12, 71091 in 1, 71139 in 13, 71309 in 10,
  71346 in 10 and 71427 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      40 | 1,751 | 28,430 | 2.04 |
| Hunter  |      26 |    93 |  1,647 | 1.87 |
| Shaman  |       2 |    47 |    661 | 2.36 |
| Warlock |       1 |     2 |     41 | 1.62 |

69 reports from 2026-11-10 to 2026-12-15. The 10 with the most procs, with their fights: DMYyPqt27cGjL1K8 1-4;
yCj4Y7qFPxwhpgHN 1-2; VgxMRN1Qcr2vdz4a 1-2; zCJWZmRH6c9G8QYP 1; ZJBADCMXWvPHKdhY 7-10, 12; aKhbHZCJ2rgnBvz9 50-56,
58-74; K8gw7AGHCq4YJdbv 1-2; 8129XG6zfMVJrvmg 1-3; qAf86p1jvnHcyR2J 1-3; 7YcB9haxNGD463Cj 4-5.

## Count of the 2026-11-06 to 2026-11-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for its weapon; those sections are in EV-0126, EV-0132 and EV-0136
- Game build: 1.60.1.70790 to 1.60.1.71037 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC). The sim's database is 1.60.1.71037, push 114326; the hotfix each player ran is not
  recorded
- Date: 2026-11-06 to 2026-11-21
- Pull request: #1156

Run §Method again on the hits EV-0155 finds rolling a weapon proc. This run covers every wearer stream on disk for these
weapons, with more wearers fetched on 2026-11-21. Leave out the same rolling hits, classes and forms. These are paladins
from every rate, druids in Cat or Bear Form, and the two-roll abilities with the procs around them. Take the intervals,
lone-unit checks, swap drop and credit windows from this file.

A rate is measured where both hold:

- a lone-unit rate of 50 or more procs (lone one-hand white swings or specials) overlaps the all-hits interval.
- 5 or more wearers of more than one class give an all-hits interval within 10% of the rate either side.

Round the all-hits rate to the nearest 0.05 for the rate. A lone-unit interval from under 5 wearers is a Poisson
interval.

Read each section by report date. Take the all-hits rate over the reports that start before 2026-11-18, from then to
push 114313, and after it.

Scripts and inputs, in `forever-notices-1121`:

- `results.json`, the counts of `forever-sweep-auto/analyze.py` (version 12, with the paladin check that sets no rate)
  run with `--items items.txt --census census_used.json`.
- `report.py`, the call per weapon (`rep_final.json`).
- `dates.py`, the report dates (`dates_final.json`).

## Count of the 2026-11-12 to 2026-11-29 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Wraith Scythe section lists,
  from every wearer stream on disk for it; 311 reports in all for the count, 33 of them for Wraith Scythe
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date (70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19
  UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU,
  71139 from 2026-11-25 19:14 UTC in the US and the EU); 217 reports of the count start after hotfix push 114313
  (2026-11-20 23:47 UTC), 25 of them for Wraith Scythe, and 120 after 2026-11-24 01:00 UTC, 16 of them for Wraith
  Scythe. The sim's item database is 1.60.1.71139, push 114448; the hotfix each player ran is not recorded
- Date: 2026-11-12 to 2026-11-29
- Pull request: #1302

On this weapon, run EV-0234 §Method.

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Diabolic Skiver section
  lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the count, 57 of them for
  Diabolic Skiver
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on this weapon.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3005), every report on disk whose gear
  snapshots show a wearer of these weapons; 220 reports for them, 6,874 for the whole count
- Game build: 1.60.1.70862 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-10 to 2026-12-19
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on these weapons.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of Archeus; 80 reports for it
- Game build: 1.60.1.70862 to 1.60.1.71346 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-10 to 2026-12-11
- Pull request: #1730

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on Archeus.
