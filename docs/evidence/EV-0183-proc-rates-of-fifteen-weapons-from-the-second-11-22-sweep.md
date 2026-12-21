# EV-0183: Proc rates of fifteen weapons from the second 2026-11-22 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Electrified Dagger's, Flesh Piercer's, Frightskull Shaft's, Gargoyle Shredder Talons', Glacial Blade's,
  Hedgecutter's, Mug O' Hurt's, Runic Darkblade's, Searing Needle's, The Unstoppable Force's and Venom Web Fang's rates
  are measured, and the others observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the 15 weapons; 193 reports in all for them, of the count's 3,714
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 748 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 55 of them for these weapons.
  The sim's database is 1.60.1.71037, push 114332; the hotfix each player ran is not recorded
- Date: 2026-11-06 to 2026-11-22
- Pull request: #1180
- Later count: Glacial Blade, §Count of the 2026-11-13 to 2026-12-02 reports
- Later count: Hedgecutter, §Count of the 2026-11-24 to 2026-12-14 reports
- Later count: Darkmist Dirk, Searing Needle, The Unstoppable Force and Venom Web Fang, §Count of the 2026-11-08 to
  2026-12-18 reports
- Later count: Electrified Dagger, Flesh Piercer, Frightskull Shaft and Gargoyle Shredder Talons, §Count of the
  2026-11-05 to 2026-12-19 reports
- Later count: Runic Darkblade, §Count of the 2026-11-05 to 2026-12-20 reports
- Later count: Bloodpike, §Count of the 2026-11-05 to 2026-12-21 reports

## Method

Run EV-0153's Method again over every wearer stream on disk for the 94 items it rates. These are the items here and
those of EV-0120, EV-0121, EV-0125, EV-0131, EV-0133, EV-0136, EV-0146, EV-0150, EV-0153, EV-0157, EV-0177 and EV-0178.
Leave out the same classes and forms. Use the same intervals, lone-unit checks, swap drop, credit windows and calls of
measured or observed.

- Mutilate: each strike rolls its own hand once (EV-0155). Count each Mutilate from hotfix push 114313 (2026-11-20 23:47
  UTC) as those rolls. Leave out the Mutilates before it with their procs, as with the two-roll abilities.
- Shank: it rolls the off-hand weapon once (EV-0155). Count each Shank from 2026-11-20 as an off-hand roll.
- Lone-unit rate: if it has fewer than 5 wearers, give it a Poisson interval on its procs.

Rolls and procs follow EV-0155 with these rules.

- A debuff-only landing (Sunder Armor, Rend's landing, Cheap Shot, a sting) rolls a weapon proc once. It rolls an equip
  proc only where its own lone landings proc at half the white chance or more.
- Sap and Death Mark landings roll nothing.
- Shield Slam and Shield Bash roll equip procs, never weapon procs.
- Count a proc that lands on two targets as two procs.
- Leave out hits within the window of a killing blow or a two-roll ability, with the procs in that window. The window
  is 800 ms for a missile proc.
- A missile strike that lands late rolls its weapon again. The sim adds that chain itself, so leave its chain procs out
  of all hits.
- Do not let a missile proc's own side effects break a lone unit.
- Label the white swings of a dual wielder with two weapons of one speed by damage size, not timing.
- Give melee- and ranged-delivered units each their own travel window. Each lone-unit rate names the window it read on.
  A rate on a window past 400 ms checks nothing.
- Start a missile's window at -20 ms. A delayed window holds only if the longer isolation steps leave it where it is.
- Isolate the lone units of a single-target proc that lands on its hit's target on that target alone.
- Take the rate of an item that rolls on weapon hits and spells from the weapon hits. Take its spell side from casters.
  Price each spell hit on its cast time, 1.5 s at least.

Scripts and inputs are in `forever-sweep-auto`. The run `runs/2026-11-22-2335-v18` holds every item's count in its
`results.json` (`analyze.py` version 18, cache `cache_v18`), rerun on the wearer streams of the 2026-11-22 23:35 sweep.
Take the rate from each result's `all_hits`, matched on item and `effect_spell`. Round it to the nearest 0.05 at full
precision. The result's `ppm` is a lone-unit rate where one has enough procs. It sets no rate.

## Rates

Rate is the override row's rate. The one-hand white and specials columns give the read and, in parentheses, the procs.

| Weapon                    |   Item | Rate | Call     | All hits [95%]    |   Procs / hits | Wearers | One-hand white | Specials  |
| ------------------------- | -----: | ---: | -------- | ----------------- | -------------: | ------: | -------------- | --------- |
| Mug O' Hurt               |   4090 | 2.15 | measured | 2.13 [2.01, 2.23] |    590 / 9,774 |       9 | 1.90 (80)      | 1.72 (21) |
| Naraxis' Fang             |   4449 |  2.1 | observed | 2.11 [2.02, 2.31] |    357 / 6,337 |       8 | 2.68 (2)       | 3.07 (19) |
| Needletooth's Needletooth | 282703 |    4 | observed | 3.98 [3.86, 4.18] | 1,353 / 12,012 |      10 | -              | 2.76 (21) |

## Bloodpike (item 13057, spell 18202): 1, observed

- Count: §Count of the 2026-11-05 to 2026-12-21 reports

240 procs on 4,399 rolling hits, 22 wearers, 25 runs, in the main hand: all hits 1.001 [0.902, 1.114].

- Rate: all hits, which the one-hand white rate agrees with. The specials stay under 50 procs.
- Observed: the interval is wider than 10% of the rate.
- One-hand white: 1.008 [0.759, 1.237], 94 procs on 1,711 lone units, 22 wearers.
- Specials: 0.763 [0.488, 1.001], 41 procs on 986 lone units, 20 wearers. Raptor Strike gives 39 of the procs.
- Two-roll abilities, priced as one roll: 1.223, 6 procs on 90 lone units (Execute 2 on 27 and Mongoose Bite 4 on
  63), left out of the rate.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 134 isolated hits.
- Swapped stretches: dropping them (24.9 active minutes, 9% of hits, in 3 runs) moved the read from 0.936 to 1.001.
- Left out: 78 of 103 runs in Cat or Bear Form.
- The paladin check, which sets no rate: lone white swings 1.154, 24 procs on 390 lone units, 3 wearers.
- Game build: 1.60.1.70938 in 3 reports, 70959 in 4, 71037 in 8, 71037 or 71091 in 1, 71139 in 5, 71309 in 2, 71427
  in 1 and 71542 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Hunter  |      21 |   200 | 3,586 | 1.02 |
| Warrior |       1 |    40 |   813 | 0.90 |

25 reports from 2026-11-13 to 2026-12-19, with their fights: 3HFWCJzxwqVAgMmB 1; 3r8ZXdgWCvVMtkwb 1-8;
7bNJG81AzXhaxdTc 14-21; B3pPdXHwrJkbKzhx 1-2; BCfabHPZ2YkqK7c8 1-2; Bwap3YNFLc86ZHCg 1-5; CXn6aTz1Hgx4tkPG 15, 17-18,
20-21, 23-35; CwkatMgqyGzK3FLv 21-26; GHw4ZrQRTk9BczXF 6-14, 16-51; KdZVh9AqXkLM18jx 1-13; NxmwqXVA7JkpP8Qn 1-4;
RmCxT61qwpKZaYQc 6-8; Tby1rLwFvkgRtxpn 15-27, 29-35; V9JAWndgCaZTDv4F 1-11; WDc1bfawq3RvZCB2 1; XjZ7yKaMLrnFNcHY 1-2;
ZgcfKY3LRAQm2Xta 1, 3; aDhRj9cFYQLn6Kzk 1; c8adJBf73bYKzGky 1; dpK1xXT8PLFzZBct 7-23, 25-71; g4MWpRqdYJLnX3kH 1-4;
jNqbdBJ1v7fmPLkR 1-2; qkgNm36a8vA42JfT 14, 16-18; w1Mrf9TACycaXhvY 1-13; wdRgBVHMYcvX94fr 1-17.

## Darkmist Dirk (item 285102, spell 1317583): 4.05, observed

- Count: §Count of the 2026-11-08 to 2026-12-18 reports

1,081 procs on 10,058 rolling hits, 13 wearers, 13 runs, in the main hand or the off hand: all hits 4.030 [3.795, 4.340].
The read sits just above 4.025, the edge between 4 and 4.05.

- Observed: no lone-unit rate checks the rate, each from under 5 wearers.
- One-hand white: 4.56 [3.65, 5.62], 87 procs on 716 lone units, 1 wearer (a Poisson interval: under 5 wearers).
- Specials: 3.78 [2.96, 4.76], 72 procs on 714 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 3.758 [3.284, 4.232], 358 procs on 3,572 lone units, 11 wearers.
- Hands: 3 runs in the main hand, 9 in the off hand and 1 in both.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 352 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: none.
- Dates: no report starts after 2026-12-14 18:41 UTC.
- Game build: 1.60.1.70938 in 3 reports, 70959 in 2, 71037 in 1, 71139 in 4, 71309 in 2 and 71346 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       8 |   796 | 7,677 | 3.89 |
| Warrior |       2 |   252 | 2,059 | 4.59 |
| Hunter  |       3 |    33 |   322 | 3.84 |

13 reports from 2026-11-13 to 2026-12-09, with their fights: 73pkfGybJAXmgQaz 2-20; CdKnkb71VFDgLt2R 1-9, 11, 13-18,
20-23; Chy34q6gjxraNYMw 1-13; H2vxLqnkmWAY6TKD 1, 4-7, 9-37, 39, 41, 43-55, 57-63; NvrDh4t3a1zcyfBd 1-11, 13-14;
R8LnATFfcY4KZmv1 1-7; W6zPpYJAyqaNXGkZ 10-12; gyAGh1VjcqTLnJf7 1-7, 9-17, 19-23, 25-33, 35-37, 39-41, 43-51, 53-55,
57-59, 61-69, 71-73, 75-77, 79-87, 89-91, 93-96, 98-106, 108, 110, 112-113, 115-118, 120-128, 130, 132, 134-135,
137-140, 142-150, 152, 154, 156-157, 159; hf1pF42aPHMv9kLX 15-20, 22, 24-36; m6JcKDxyVanQj3CY 1-7; m9PR7jgA6xDwnt8J
1-2, 5-8, 10; r1tJ39Xp7M8byN64 7-8, 10-11; wL9nrZqGN71QTcKk 1-6.

## Electrified Dagger (item 19100, spell 23592): 1.3, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

7,076 procs on 177,455 rolling hits, 121 wearers, 124 runs, in the main hand or the off hand: all hits 1.317 [1.290,
1.342]. The read sits just under 1.325, the edge between 1.3 and 1.35.

- Rate: all hits, which the specials rate agrees with.
- Classes: 2 warriors give 0.6% of the rolling hits, and rogues give the rest.
- One-hand white swings: 1.881 [0.860, 3.570], 9 procs on 158 lone units, 1 wearer (a Poisson interval: under 5
  wearers), under 50 procs.
- Specials: 1.316 [1.003, 1.631], 94 procs on 2,359 lone units, 41 wearers.
- Dual-wield white swings, which set no rate: 1.269 [1.201, 1.340], 1,569 procs on 40,819 lone units, 116 wearers.
- Hands: 44 runs in the main hand and 80 in the off hand.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 887 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (78 active minutes, 1% of hits, in 8 runs) moved the read from 1.314 to 1.317.
- Game build: 1.60.1.71139 in 26 reports, 71346 in 52, 71427 in 29 and 71542 in 3.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |     119 | 7,042 | 176,454 | 1.32 |
| Warrior |       2 |    34 |   1,000 | 1.12 |

110 reports from 2026-11-28 to 2026-12-18. The 10 with the most procs, with their fights: qat2YG61KH4BcJNy 9-23, 25,
27-45, 47-96, 98-126, 128-145; pgZFzjLMGH2Pwk7y 1-34, 36-80, 82-100, 102-110, 112-122, 124; BrvJkaLAKQ64zmPn 2-28,
30-31, 33-46, 48, 50-100, 102, 104-105, 107-131, 133-232, 234-236; qDf8a3LXpTJPcnk7 1-26, 28-36, 38-58, 60-84;
AnYFt6gvPdfr9GXN 4-77; XqCdpgKz973ABHym 1, 3-21, 23-51, 53-59, 61-62, 64-136; dbvxCjzHY8X7TmqF 2-23, 25-43, 45-46,
48-69, 71-72, 74-88; Kj9pbc7nZMwJ6zm8 1-7, 10, 12-29; RQvkaLFr2NJ9G6A1 8-42, 44, 46-84, 86-94, 96-97, 100-103;
VX6jAMyL7p9NqcKG 22-40, 42-75.

## Flesh Piercer (item 3336, spell 18078): 0.95, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

1,049 procs on 32,084 rolling hits, 54 wearers, 55 runs, in the main hand or the off hand: all hits 0.954 [0.891,
1.016].

- Rate: all hits, which the specials rate agrees with.
- One-hand white swings: 1.488 [0.792, 2.545], 13 procs on 255 lone units, 2 wearers (a Poisson interval: under 5
  wearers), under 50 procs.
- Specials: 0.889 [0.635, 1.155], 97 procs on 3,186 lone units, 27 wearers.
- Dual-wield white swings, which set no rate: 0.897 [0.817, 0.987], 490 procs on 15,954 lone units, 50 wearers.
- Hands: 28 runs in the main hand, 24 in the off hand and 3 in both.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 459 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (122 active minutes, 10% of hits, in 7 runs) moved the read from 0.880 to 0.954.
- Game build: 1.60.1.70862 in 2 reports, 70862 or 70888 in 1 (between the US and the EU dates), 70938 in 7, 70959 in 5,
  71037 in 8, 71037 or 71091 in 2 (between the US and the EU dates), 71091 in 3, 71139 in 13, 71309 in 10, 71346 in 3
  and 71427 in 1.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      46 |   998 | 30,898 | 0.94 |
| Warrior |       2 |    36 |    826 | 1.27 |
| Hunter  |       5 |     9 |    215 | 1.22 |
| Shaman  |       1 |     6 |    145 | 1.21 |

55 reports from 2026-11-07 to 2026-12-17. The 10 with the most procs, with their fights: qg8hFPkMNXKWV12m 1-4;
bGB7KqtYjPpNTkdh 1-4; 2yC3K1gBkHbaYPmw 1-2, 4-7; GfCpHTjgh2VKc8nP 1-17; 2YQW6GkZNpw7g1Ba 1-4; b6QHjXT2GF7A1YPr 1-8;
x4hVmK9AH817JPbW 1-15; 1grJhFB7DP6Nd2Wj 1-8; 3Na8kgvXcAKftB4G 1-15; B8APxj1fHGLRpz7k 1, 3.

## Frightskull Shaft (item 14531, spell 18633): 3, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

13,718 procs on 80,545 rolling hits, 83 wearers, 84 runs, in the main hand: all hits 3.006 [2.958, 3.052].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 2.956 [2.872, 3.037], 3,376 procs on 20,152 lone units, 82 wearers.
- Specials: 3.027 [2.723, 3.207], 247 procs on 1,440 lone units, 16 wearers.
- Two-roll abilities, priced as one roll: 3.22, 35 procs on 192 lone units, left out of the rate.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 2,986 isolated hits.
- Paladins: left out of the rate.
- Left out: 21 of 105 runs in Cat or Bear Form.
- Swapped stretches: dropping them (62 active minutes, 2% of hits, in 6 runs) moved the read from 2.947 to 3.006.
- Game build: 1.60.1.70938 in 2 reports, 70959 in 1, 71037 in 3, 71139 in 18, 71309 in 8, 71346 in 24, 71427 in 19 and
  71542 in 9.

| Class   | Wearers |  Procs |   Hits |  PPM |
| ------- | ------: | -----: | -----: | ---: |
| Shaman  |      76 | 11,662 | 69,056 | 2.98 |
| Warrior |       7 |  2,056 | 11,489 | 3.16 |

84 reports from 2026-11-15 to 2026-12-19. The 10 with the most procs, with their fights: GJ62D7YhjdAWtKFx 9-17, 19-41,
43-88, 92; 8DCNygzfL2tbPvRx 6-7, 9-15, 17-23, 25-41, 43-56, 58-64; GzvDm2PwkFLXBbcq 14-39; bHtJqTWwnAZGD3KV 2, 4-22,
24-34, 36-58; VJagC8KWvxz3tDZN 21-86; RHV7waD6bJq8y9pv 1-37; wgQCrqTbZhFf6Ldc 1-5, 7-23, 25-41; 86gHNbLMkJa71T9h 1-25,
27-55; NYTbnHQjMgvF4xXk 2-21, 23-39, 41-73; jLTg9tW4bAfrYwDc 6-7, 9-16.

## Gargoyle Shredder Talons (item 13399, spell 1320824): 2, measured

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

6,111 procs on 101,134 rolling hits, 119 wearers, 120 runs, in the main hand or the off hand: all hits 2.008 [1.955,
2.059].

- Rate: all hits, which the lone Shank rate agrees with.
- Lone Shank: 1.935 [1.739, 2.131], 477 procs on 8,191 lone units, 73 wearers.
- One-hand white swings: none. Every wearer holds a weapon in each hand.
- Dual-wield white swings, which set no rate: 1.837 [1.767, 1.906], 3,173 procs on 57,399 lone units, 116 wearers.
- Hands: 120 runs in the off hand.
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 2,167 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (37 active minutes, 1% of hits, in 4 runs) moved the read from 2.001 to 2.008.
- Game build: 1.60.1.70938 in 1 report, 71037 in 3, 71091 in 1, 71139 in 20, 71309 in 8, 71346 in 36, 71427 in 37 and
  71542 in 12.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      73 | 4,388 | 73,886 | 1.97 |
| Warrior |      23 | 1,283 | 20,754 | 2.05 |
| Hunter  |      23 |   440 |  6,494 | 2.25 |

118 reports from 2026-11-16 to 2026-12-19. The 10 with the most procs, with their fights: NdpRBnk3TGc1y9xf 16-38, 40-67,
69-86; 8tnqgNCRTpakb1Mh 1-3, 5-21, 23, 26-75; k7ZFLbP2QBn4cG96 4-15, 17-22, 24-29, 31-36; kZRTWLqH8vtMV6Pa 8-26, 28-82;
DV6hqvn1yWZ8m4aH 9-22, 24-55, 57-70, 72-77, 79-89; xfKX9k3YtZQ2Cw8D 1-9, 11-42, 44-54; PFnAty7fxJjZTha6 6-45, 47-65;
W9Gp4BgwtfKaJcRm 7-85; 3Z4Dfv1jtzVnPakH 1-34, 36-44; Lx8kvt97T4FwHmbj 5-42.

## Glacial Blade (item 19099, spell 18398): 1.35, measured

- Count: §Count of the 2026-11-13 to 2026-12-02 reports

4,892 procs on 119,953 rolling hits, 93 wearers, 114 runs, in the main hand or the off hand: all hits 1.35 [1.31, 1.39].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white: 1.18 [0.93, 1.46], 81 procs on 2,277 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 1.31 [1.24, 1.38], 1,165 procs on 29,390 lone units, 84 wearers.
- Specials: 1.29 [1.06, 1.58], 164 procs on 4,191 lone units, 33 wearers.
- Two-roll abilities, priced as one roll: 0.00, 0 procs on 31 lone units (Execute), left out of the rate.
- No paladin wears it in the count.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 920 isolated hits. Lone units are isolated on the
  hit's own target.
- Swapped stretches: dropping them (103 active minutes, 3% of hits, in 9 runs, one of them dropped whole) moved the read
  from 1.32 to 1.36. With the chance rise of the drop taken back out, the read is 1.35.
- 6 runs logged in two reports count once.
- Reports from 2026-11-20 to 2026-12-02.

Across the 2026-11-23 hotfix, which sets no rate:

- The reports before 2026-11-24 01:00 UTC read 1.28 [1.21, 1.36], 607 procs, 12 wearers.
- The reports from then on read 1.36 [1.32, 1.40], 4,285 procs, 82 wearers.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |      83 | 4,451 | 108,880 | 1.35 |
| Warrior |       9 |   440 |  11,069 | 1.32 |
| Hunter  |       1 |     0 |       4 | 0.00 |

Reports and fights: 1HtGWYxpBvLXydaw 1-2; 2NVBZ6fwyQFJYthC 1-3; 2mNDdPRQjHZvwt6K 5-6; 2wyBNkmTADHcJFf6 3;
31nFRtzc4A9Tybwh 1; 439wqZz6dnTAgDyJ 1-4; 49v2KV6RbYA8rkX7 2, 4; 6BzTgadv2VMDRKH7 1-2; 6Dbd2zT8AHZNhJwr 3-4;
6ydDMG7FZhWjXxPr 1; 8PYgTyFdqmxf6Npv 1-2; 9MCgdywjfYt2pVJn 1-4; 9zL6N3jrKfZaqJD1 1-4; A1H6bwZWLPjMpNYm 1-2;
AcP9Y3qbw2G7fxgn 1-3; B8Md6DvZNXkbrxC1 1-2; BktCDhG4XAmf3Pc7 1-5, 8-12; C7DFYMH8nwpRqPth 1; CWQ8BRa2t6pDydwY 20-22;
DWZHa2PNkYqbLGpQ 1; F4zwRVaZpr6mKgQc 7; FnMWb9KQC13ZDwLv 2-8; GD26JWT9QRqhCyFg 3-36; GJLchrYxzgRQ93MF 1-5;
GRQ9cDT2xmpPaHzK 2-5; HGbYNn6XFMmaZPgx 1-3; HKh7ZG9vrY8FcRfa 4-5; HVqarzn6jBwXYN3v 1; HbCqgVf3Dkpm1ry2 5;
HfAcRBLNbtGK38rq 1-2; JAcHMBm7Xt1vag3j 2-4; JCkKnYB2PQh61Db8 1-2; KAjPhVFZrYaDfq2W 1, 3-6; Ktd8vn3HhLT4cAmM 1;
LzT73X4Mqgn9FPN2 1-2; MFg6jz4KQkbmaYJX 1; PVX7qTpJNLFyArd2 2-4; Q7JZbBmVHFj3zMLk 2, 4; Qr9RPBnZ2dVWY7pw 1-3;
QyW7KdMHbxADLwnv 1-2; R2FpPWLDb13f98VB 3; RBP41J3k2vKy8CaM 2; RC4bGXn28WZ1H3Kr 4; RPdNzZTGQcJMH9f7 5-6; RdMYJLbFvzK8km9h
5-6; RkZ1wFxgmQLJ8fvy 3-7; TdGFLx8npvJ6fZKM 4; TkXnmhpJR1jPV9cG 1-6; V7DWX8FN1J2kvRQK 2-3; VQM7q9dCzDmhWA3j 1-2;
VQZh2N6wTPJkYn8v 1-3; Vk876p1hMNjA4gCK 1-17; VzKp4DjZ6cqRNQkX 2; W16FpcK83xBkrgNq 3; W4PdRBZpkfNDV23X 2-3;
WFAyXmN4TtfxbaLR 2; WJHMX1mVatPKwf6T 154 fights from 1 to 174; X7Jv2KRA3DcTmfF4 2-3; XHAarkKdWGC3Zn1R 2-6;
XQjazqWFL182ZykP 1-12; XY9QH8jG72tgP1TJ 1-2; Xjrt9FRMWqJyKdpa 2-3; YD9Gh6VKA1WgtNMx 2; YrDvyxK1HjqCwFV4 6;
YtvMJ8fQLAqwXWra 1-3; ZDvdaAgXzhypRKtn 1; ZvNxQYCmXg7npKf6 1-3; bNp6yMgPWw1mV2aX 1-2; bmNLMA1QdaPDkCp4 1-9;
bmxj4gKAywLMpBhr 2821 fights from 1 to 3219; c4F6GCHrLbvPVQg8 2, 4; cLHNq8zD4db91JpF 3; ctHj1NARQ6BWMJ8X 1-2;
dh86yzDVk2wJTHXM 1; dqnamBZYFTMx3XPy 1-3; fWZ8gmKwYv2jBMnr 2-8; gFRVPzcQxkh1Npqd 3; h4a6NWFz2xCgyRQ7 1; hJ8Yq14BgCf7XbvN
3; hLRqVrzvF8ptTwA2 2; hY9Qc1wBaj2ANtmF 1-3; hb7PLBVW1GJaQdmX 1; jTK9rntWqzRGBkPY 2-3; jfgX7Rx9pbqKrWBz 1-4;
jyFc8YnZ6hdVkQCp 1; jyp9FPAWMBtN62Dv 1-2; k2TZKYWwvpx6BGhc 2-3; k3g24nmcWFZNvHx1 1; m4fkcgFvj9zaAWBp 1-3;
mHvPfB1k9Y3QWKdq 39, 41-104; mRYLVDZz8q1MPa2g 1; mhayJtWNcDjBTGrY 2; mqAC9Mxb2jKaXLW3 2, 4-5; n4q6fxmaLKB8wcXJ 1-2;
nDqyGgFr2BQWLXad 4-7; ncQpF6X9KbN7JhGM 2-3; nvDPTXybqd7LZKhg 2-3; pDhHwcLdBXWNxr8k 1; pqTJFQv98mLjzNVg 1-3;
pzqmvw9ArhNPF4gT 1-3; qab9ZtVfnGh7FkcL 4-36; qp46TzYx1NdJZPKt 4; rPGWNVBTzfc1x3h6 1; rTR6CfPzNqvk4wG8 1-5;
vQGbV31mYyzN4Xhq 1-2, 4-5; vwdFz2YXJHbxCQqn 1; wkrzY3mDh7RGfMc2 54; wyxgXLcZz4qNTJBr 1-10; x4vVKBRGNzWahw6Q 1;
yDwBXH4grxq316kv 1-7; ytAkVpZLQWFDf72z 2-4; z1dafpqhmA8LgTB7 1; zFadBfPncVwqt2YJ 1; zFgthGWvPMJ6aDLc 1-5.

## Hedgecutter (item 18498, spell 1302344): 2.05, measured

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

10,106 procs on 155,964.3 rolling hits, 92 wearers, 133 runs, in the main hand or the off hand: all hits 2.046 [2.007,
2.090].

- Rate: all hits, which the one-hand white and specials rates agree with.
- The rate rests on the point estimate. The interval's low end, 2.007, sits under 2.025, the edge between 2.0 and 2.05.
  The read before the swap drop is 2.025.
- Paladins count. They read 1.998 [1.952, 2.062], 3,982 procs, 21 wearers. The other classes read 2.079 [2.027,
  2.128], 6,124 procs, 71 wearers. The two overlap.
- Hands: 85 runs in the main hand and 48 in the off hand. The white swings of 67 dual-wield runs are split between the
  hands, 63 runs by damage and 4 by the weapons' speeds.
- One-hand white: 2.068 [1.920, 2.193], 1,159 procs on 17,700 lone units, 50 wearers. Without paladins it reads 2.076
  [1.928, 2.204], 1,083 procs on 16,475 lone units, 29 wearers.
- Dual-wield white, which sets no rate: 1.995 [1.880, 2.091], 1,339 procs on 21,192 lone units, 45 wearers.
- Specials: 2.094 [1.971, 2.216], 702 procs on 10,589 lone units, 57 wearers.
- Paladins' lone units: one-hand white 1.959 [1.633, 2.373], 76 procs on 1,225, and specials 2.007 [1.657, 2.380], 145
  procs on 2,282.
- Two-roll abilities, priced as one roll: 0.89, 4 procs on 142 lone units, left out of the rate.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,324 isolated hits.
- Swapped stretches: dropping them (35.9 active minutes, 1% of hits, in 3 runs) moved the read from 2.025 to 2.046.
- Players who proc it with no gear showing the weapon add 6 wearers. With them the read is 2.044 [2.004, 2.090],
  10,208 procs on 157,683 rolling hits.
- Reports from 2026-11-25 to 2026-12-14, 133 in all: 4 on build 71091, 42 on 71139, 25 on 71309 and 62 on 71346.

| Class   | Wearers | Procs |     Hits |   PPM |
| ------- | ------: | ----: | -------: | ----: |
| Warrior |      56 | 5,318 | 80,693.4 | 2.081 |
| Paladin |      21 | 3,982 |   62,929 | 1.998 |
| Rogue   |       9 |   684 | 10,538.9 | 2.050 |
| Hunter  |       6 |   122 |    1,803 | 2.137 |

Reports and fights, the 10 with the most procs: 2pC7rFNZxzqjJQhn 4-10; 9r4YhwAQZ2XnxMaT 1, 3-16; Ghf3TV6HBAmXqbDd
17-18, 20-22; GranT8cX72h931ZB 1-2; LH3zgJhNfcmW647T 3-6; Lv8Zjt6MJDYPAVzh 27-28, 39-46, 48-54, 56-71, 73-82, 84;
WRkGA1dtJf7ZwbB9 1-3, 5-14, 16-21, 23-26, 28, 30-35, 37-39, 43-52, 54-58; ftv9zFkVRJwNdnb8 1-15, 17-52;
mqCBhRNDF4YXjPzW 1-12; zM3kmrqyGpxZ4h9f 1, 3-4.

## Mug O' Hurt (item 4090, spell 13496): 2.15, measured

590 procs on 9,774 rolling hits, 9 wearers, 10 runs, in the main hand or the off hand: all hits 2.13 [2.01, 2.23].

- Rate: all hits, which the one-hand white rate agrees with.
- One-hand white: 1.90 [1.51, 2.36], 80 procs on 1,486 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 2.04 [1.85, 2.19], 136 procs on 2,350 lone units, 7 wearers.
- Specials: 1.72 [1.06, 2.62], 21 procs on 432 lone units, 2 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-11, 100] ms, median 0 ms, 98th percentile 1 ms, 147 isolated hits.
- Swapped stretches: dropping them (16 active minutes, 3% of hits, in 2 runs) moved the read from 2.06 to 2.13.
- Reports from 2026-11-15 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       3 |   299 | 4,851 | 2.18 |
| Rogue   |       6 |   291 | 4,923 | 2.09 |

Reports and fights: Bmw1jxaLbfzRF2WP 1-3; JwCKxjf984AZ2QdM 1-19; Lz2fJ1CtaPgAk49W 1; Vxvw2gM8Cz4TAZFK 14-35, 37-38,
40-41; ZRtnF29rMkgVydmJ 1; g7LxM62qdYmVJhDA 1-16; krA2h3ZCfBXMmT4F 1-8, 10; n8qwgXyvNbFhJxrK 1-5; rp72ZYxmG68tMJ3Q 1;
wRWZtcVCk3QJKDa6 1, 3.

## Naraxis' Fang (item 4449, spell 16400): 2.1, observed

357 procs on 6,337 rolling hits, 8 wearers, 10 runs, in the main hand or the off hand: all hits 2.11 [2.02, 2.31].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate.
- One-hand white: 2.68 [0.32, 9.68], 2 procs on 28 lone units, 1 wearer (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 2.12 [1.89, 2.32], 165 procs on 2,920 lone units, 7 wearers.
- Specials: 3.07 [1.85, 4.80], 19 procs on 232 lone units, 3 wearers (a Poisson interval: under 5 wearers).
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 0 ms, 124 isolated hits.
- Reports from 2026-11-13 to 2026-11-22.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Rogue  |       6 |   352 | 6,265 | 2.11 |
| Hunter |       2 |     5 |    71 | 2.63 |

Reports and fights: 2m7hJVxgNdM8DTyb 1-3; 7A3kJP2ncwj89hVx 1; 9DpJ4jLhmMrqNK38 1-3; KbhdJBtAm3McFpZr 1-8;
NDHgq2hvyaTMfBm7 1-15; NFZkg9qWJhxTDPBM 1-12; abmBWK2ZRrVvtXch 1-6; akfrAm74NYHVqKgP 1; bPqj8zkJN3YatpwD 1-2;
ydb2wTpBFPgfWrCm 1-3.

## Needletooth's Needletooth (item 282703, spell 1314305): 4, observed

1,353 procs on 12,012 rolling hits, 10 wearers, 15 runs, in the main hand or the off hand: all hits 3.98 [3.86, 4.18].
Neither the one-hand white swings nor the specials reach 50 procs, so no lone-unit rate checks the all-hits rate.

- Observed: no lone-unit rate checks the rate. Every wearer is a rogue.
- One-hand white: none.
- Dual-wield white, which sets no rate: 3.38 [2.95, 3.71], 252 procs on 2,633 lone units, 10 wearers.
- Specials: 2.76 [1.46, 3.73], 21 procs on 269 lone units, 6 wearers.
- Travel time: the proc lands a median 141 ms after its hit, 98th percentile 263 ms, window [-20, 273] ms (244 isolated
  hits).
- Swapped stretches: dropping them (20 active minutes, 6% of hits, in 1 run) moved the read from 3.73 to 3.98.
- All hits leave out 47 chain procs, a late Puncture's second roll, which the sim adds itself. With them all hits read
  4.11 [3.93, 4.47], and the main-hand runs 4.47.
- The 59 procs within 800 ms after a killing blow or a two-roll ability are left out with the hits beside them.
  Mutilate before push 114313 is among those abilities.
- Reports from 2026-11-13 to 2026-11-22.

| Class | Wearers | Procs |   Hits |  PPM |
| ----- | ------: | ----: | -----: | ---: |
| Rogue |      10 | 1,353 | 12,012 | 3.98 |

Reports and fights: 6q3DL8zbTahFMYwR 1; 6wTrKxAH49QhkMyg 1-10; 9dr8fLZc7PkH6KNw 1; Atbk8RdhcYHZK2Lx 1-2, 4-7;
BAKxn2GMyVhdXFN9 1; C9tYRWgh3yrvZqQT 1-3, 5-13; CwXy1rQ6pHj2FfbW 1-10; DGxVHRvhb4tpgwf8 1-19; JqGf1CNAZhm4bMrW 1;
MQN29wtPzWYkKm6h 1-4; Ncg28vrtLzkDBw93 1-10; YTtFk7y8b6d92Gw4 1-5; haDR7cLrFYPZK1QT 1-14; pqR7YdvjkwXZyhC1 1;
vPwpdrLM7tn3f4Wh 1.

## Runic Darkblade (item 3822, spell 16409): 1.95, measured

- Count: §Count of the 2026-11-05 to 2026-12-20 reports

542 procs on 5,023 rolling hits, 36 wearers, 36 runs, in the main hand: all hits 1.962 [1.806, 2.060].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white swings: 2.016 [1.757, 2.191], 164 procs on 1,479 lone units, 34 wearers.
- Specials: 1.812 [1.543, 2.007], 89 procs on 893 lone units, 24 wearers. Rend's landing gives 37 of the procs and
  Cleave 25.
- Two-roll abilities, priced as one roll: 1.445, 12 procs on 151 lone units (Execute 12 on 139, Mocking Blow 0 on 3
  and Mongoose Bite 0 on 9), left out of the rate.
- Classes: warriors read 2.022 [1.915, 2.103] (474 procs, 7 wearers) and hunters 1.625 [1.302, 2.007] (68 procs, 29
  wearers).
- Dates: the reports that start before 2026-11-25 01:15 UTC read 1.991 [1.839, 2.089], 505 procs, 22 wearers. Those
  after it read 1.633 [1.184, 2.052], 37 procs, 14 wearers.
- Travel time: the proc lands a median 167 ms after its hit, 98th percentile 328 ms, window [-20, 338] ms (263 isolated
  hits).
- Swapped stretches: dropping them (33 active minutes, 10% of hits, in 2 runs) moved the read from 1.758 to 1.962.
- Paladins: left out of the rate.
- Game build: 1.60.1.70862 or 70888 in 1 report, 70938 in 9, 70959 in 5, 71037 in 7, 71037 or 71091 in 1, 71139 in 11
  and 71309 in 2.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       7 |   474 | 4,262 | 2.02 |
| Hunter  |      29 |    68 |   761 | 1.62 |

36 reports from 2026-11-10 to 2026-12-06. The 10 with the most procs, with their fights: 1bxfCJMQhwnra8yF 1-2;
h8gm2HFjGaZN4kKQ 1; 3dMfARP4TwmaHnjk 14-22; gqZDft46RKC2NLF7 11-12; 3v9FwBgj2GdzZC1p 1-8; gBqYT9Da3KkpXHQj 1-4;
3vVtMWRcg9H4FTPw 1-19; KWQnv9mYdxT4cXyH 1, 3-4; 2HgfvqCThWZa83JF 4-20; CH2dG7zJjqtRWTLr 1, 3-12.

## Searing Needle (item 12531, spell 16454): 2.95, measured

- Count: §Count of the 2026-11-08 to 2026-12-18 reports

6,403 procs on 72,542 rolling hits, 79 wearers, 80 runs, in the main hand or the off hand: all hits 2.942 [2.851,
3.057].

- Rate: all hits, which the specials rate agrees with.
- Specials: 2.894 [2.271, 3.344], 184 procs on 2,119 lone units, 29 wearers.
- One-hand white: 3.00 [2.45, 3.63], 104 procs on 1,157 lone units, 2 wearers (a Poisson interval: under 5 wearers), too
  few wearers to check the rate.
- Dual-wield white, which sets no rate: 2.712 [2.575, 2.851], 1,802 procs on 22,150 lone units, 73 wearers.
- Hands: 32 runs in the main hand and 48 in the off hand.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 1,442 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (72 active minutes, 3% of hits, in 5 runs) moved the read from 2.845 to 2.942.
- Dates: the reports that start before 2026-12-14 18:41 UTC read 2.963 [2.867, 3.075], 6,082 procs, 74 wearers. Those
  after it read 2.594 [2.332, 3.129], 321 procs, 5 wearers. The two overlap.
- Game build: 1.60.1.70938 in 3 reports, 70959 in 6, 71037 in 9, 71091 in 1, 71139 in 26, 71309 in 17, 71346 in 12
  and 71427 in 6.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      67 | 5,744 | 64,985 | 2.95 |
| Warrior |       4 |   484 |  5,535 | 2.91 |
| Hunter  |       6 |   142 |  1,708 | 2.77 |
| Shaman  |       2 |    33 |    314 | 3.50 |

80 reports from 2026-11-15 to 2026-12-18. The 10 with the most procs, with their fights: KQtwyrTYJRHzxF9M 10-25,
27-84; DMVP2JLzFbfyWhpC 1-13; awxYr4ZMBvq9ghTR 1-4, 6-28; QWJjrb4xgnatGpkV 1-5; GZxDpHnRMJ2YdyqW 1-17;
aqLBg1ZGn89CQxTD 7-61, 64-68; 6QjhpZ8rvzAWCbck 1-12; TQhW86YFKHPm1Afq 1; J9wxQmAB2G7TZFcn 9-24; WY9pdzxBfHjbZM3R 1-14.

## The Unstoppable Force (item 19323, spell 23454): 1, measured

- Count: §Count of the 2026-11-08 to 2026-12-18 reports

10,442 procs on 174,466 rolling hits, 115 wearers, 127 runs, in the main hand: all hits 0.997 [0.974, 1.017].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white: 0.960 [0.919, 1.004], 2,586 procs on 44,845 lone units, 115 wearers.
- Specials: 0.972 [0.841, 1.125], 182 procs on 3,117 lone units, 23 wearers.
- Two-roll abilities, priced as one roll: 1.00, 41 procs on 686 lone units, left out of the rate.
- Direct: window [-13, 100] ms, median 0 ms, 98th percentile 1 ms, 2,296 isolated hits.
- Paladins: left out of the rate.
- Left out: 27 of 154 runs in Cat or Bear Form.
- Swapped stretches: dropping them (63 active minutes, 1% of hits, in 8 runs) moved the read from 0.986 to 0.997.
- Dates: the reports that start before 2026-12-14 18:41 UTC read 0.997 [0.975, 1.018], 10,046 procs, 110 wearers. Those
  after it read 0.984 [0.907, 1.076], 396 procs, 6 wearers. The two overlap.
- Game build: 1.60.1.71139 in 43 reports, 71309 in 6, 71346 in 72 and 71427 in 6.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Shaman  |     100 | 9,132 | 152,172 | 1.00 |
| Warrior |      15 | 1,310 |  22,294 | 0.98 |

127 reports from 2026-11-30 to 2026-12-17. The 10 with the most procs, with their fights: D2A6MpCP73aBYrwF 2-76;
jxhKtaMVncyPrqFf 1, 3-27, 29-35; DvhgCrkVJTBNbjwZ 12-25, 27-114; zWcDypMRbCZr3JqT 1, 3-35; F6xzGf7yYnDXhkrP 18-26,
28-33; 73wQDtZ6y89cqRPY 1-2, 4-56, 58-82, 84-108; XQjazqWFL182ZykP 1-12; KJ3c7bhXzmY9tWxw 1-12, 14-44, 46-72;
kdgZLHTjybGntPaB 1-11; ZqLW6zDFJbdtr4YA 2-10.

## Venom Web Fang (item 899, spell 18077): 1, measured

- Count: §Count of the 2026-11-08 to 2026-12-18 reports

974 procs on 37,532 rolling hits, 63 wearers, 63 runs, in the main hand or the off hand: all hits 1.013 [0.952, 1.075].

- Rate: all hits, which the specials rate agrees with.
- Specials: 0.868 [0.688, 1.054], 82 procs on 3,687 lone units, 35 wearers.
- One-hand white: 0.851 [0.650, 1.067], 43 procs on 1,973 lone units, 7 wearers, under 50 procs.
- Dual-wield white, which sets no rate: 1.071 [0.994, 1.149], 575 procs on 20,962 lone units, 56 wearers.
- Hands: 30 runs in the main hand, 27 in the off hand and 6 in both.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 475 isolated hits.
- Paladins: left out of the rate.
- Left out: 1 of 64 runs in Cat or Bear Form.
- Swapped stretches: dropping them (126 active minutes, 8% of hits, in 8 runs) moved the read from 0.960 to 1.013.
- Dates: no report starts after 2026-12-14 18:41 UTC.
- Game build: 1.60.1.70862 in 1 report, 70938 in 6, 70959 in 7, 71037 in 10, 71037 or 71091 in 3 (between the US and
  the EU dates), 71139 in 22, 71309 in 10 and 71346 in 4.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Rogue   |      51 |   904 | 34,517 | 1.02 |
| Warrior |       3 |    60 |  2,593 | 0.90 |
| Hunter  |       8 |    10 |    397 | 0.98 |
| Druid   |       1 |     0 |     26 | 0.00 |

63 reports from 2026-11-08 to 2026-12-14. The 10 with the most procs, with their fights: Y6zTh1WVjCwHQPkF 1-8;
cCtPywWMnYZL8RNx 90-98, 100-144; dFamp7jv6fGWJkAR 1-5, 7-10, 12-19; jJk4mv8Acfdt3BMr 1; b1ZxqrmHWn48MYQ9 1-3;
2acq1mKhtkNBLCJH 1-4; LrDNmf1bgjkJy9cZ 1-6; jtyLDpHcr2VFYqCM 1-3; fCwjBZzcTqhMDGkF 1-4; 9nKGxYHVDhvApL83 3-4.

## Count of the 2026-11-13 to 2026-12-02 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Glacial Blade section lists,
  from every wearer stream on disk for it; 311 reports in all for the count, 114 of them for Glacial Blade
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date (70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in
  the US and the EU); 243 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 112 of them for
  Glacial Blade, and 187 after 2026-11-24 01:00 UTC, 100 of them for Glacial Blade. The sim's item database is
  1.60.1.71139, push 114510; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-12-02
- Pull request: #1345

The count is EV-0247 §Method, run on this weapon.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, dungeons and the raids of zones 3001 to 3003), the 133 reports from
  2026-11-24 01:00 UTC on that show a Hedgecutter wearer; the Hedgecutter section gives the reports with the most procs
- Game build: 1.60.1.71091 to 1.60.1.71346 by report date (71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309
  from 2026-12-05 00:57 UTC, 71346 from 2026-12-09 00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-12-14
- Pull request: #1573

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on this weapon.

## Count of the 2026-11-08 to 2026-12-18 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), every report on disk whose gear snapshots show
  a wearer of these weapons; 283 reports for them, 700 for the whole count
- Game build: 1.60.1.70862 to 1.60.1.71427 by report start, as EV-0136 §Count of the 2026-11-08 to 2026-12-18 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-08 to 2026-12-18
- Pull request: #1705

The count is EV-0136 §Count of the 2026-11-08 to 2026-12-18 reports, run on these weapons.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003, 3005 and 3006), every report on disk whose gear
  snapshots show a wearer of these weapons; 364 reports for them, 6,874 for the whole count
- Game build: 1.60.1.70862 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-07 to 2026-12-19
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on these weapons, with its lone Shank check.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk whose gear snapshots show
  a wearer of Runic Darkblade; 36 reports for it
- Game build: 1.60.1.70862 to 1.60.1.71309 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; its section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-10 to 2026-12-06
- Pull request: #1730

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on Runic Darkblade.

## Count of the 2026-11-05 to 2026-12-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 and 3001), every report on disk whose gear
  snapshots show a wearer of Bloodpike; 25 reports for it
- Game build: 1.60.1.70938 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-21 reports
  dates them; its section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-13 to 2026-12-19
- Pull request: not yet opened

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-21 reports, run on Bloodpike.
