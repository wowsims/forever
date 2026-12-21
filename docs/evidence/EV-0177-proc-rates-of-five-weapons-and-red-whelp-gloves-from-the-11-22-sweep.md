# EV-0177: Proc rates of five weapons and Red Whelp Gloves from the 2026-11-22 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; every rate is observed but Hurd Smasher's and The Lobotomizer's, which later counts measure. Red Whelp Gloves cast
  Firebolt on 10% of landed melee swings and damaging melee specials, the chance their row states.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each item's section lists, from
  every wearer stream on disk for the six items; 51 reports in all
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 21 reports start after hotfix push 114313 (2026-11-20 23:47 UTC). The sim's database is 1.60.1.71037, push
  114330; the hotfix each player ran is not recorded
- Date: 2026-11-09 to 2026-11-22
- Pull request: #1168
- Later count: Hurd Smasher and Siegebreaker's Blaster, §Count of the 2026-11-06 to 2026-11-22 reports
- Later count: The Lobotomizer, §Count of the 2026-11-19 to 2026-12-01 reports
- Later count: Shimmering Platinum Warhammer, §Count of the 2026-11-05 to 2026-12-08 reports
- Later count: Hookfang Shanker, §Count of the 2026-11-05 to 2026-12-19 reports

## Method

The automated sweep of 2026-11-22 ran EV-0153's Method again over every wearer stream on disk, with the same:

- rolling hits
- classes and forms left out
- intervals
- lone-unit checks
- swap drop
- credit windows
- calls of measured or observed

Each Mutilate strike rolls its own hand once (EV-0155). Take each Mutilate from hotfix push 114313 (2026-11-20 23:47
UTC) as those rolls. Leave out the ones before it with their procs, as with the two-roll abilities. Count no two runs of
one player that overlap in time.

The run counts no Shank as a roll, though Shank rolls the off-hand weapon (EV-0155).

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-11-22-1122`. Its `results.json` (`analyze.py` version
12, cache `cache_v13`) holds the counts of the count's weapons in EV-0136 and EV-0175. Its cached records give Red Whelp
Gloves' lone units. Take the rate as each result's `all_hits`, matched on item and `effect_spell`.

## Hookfang Shanker (item 11635, spell 13526): 2, observed

- Count: §Count of the 2026-11-05 to 2026-12-19 reports

6,300 procs on 135,036 rolling hits, 81 wearers, 86 runs, in the main hand or the off hand: all hits 1.993 [1.951,
2.035].

- Observed: no lone-unit rate checks the rate. The one-hand white swings and the specials stay under 50 procs, on this
  window and on the window read off the landed procs ([-20, 445] ms) alike.
- One-hand white swings: 2.848 [1.594, 4.697], 15 procs on 225 lone units, 1 wearer (a Poisson interval: under 5
  wearers), under 50 procs.
- Specials: 2.869 [0.000, 3.430], 9 procs on 134 lone units, 6 wearers, under 50 procs.
- Dual-wield white swings, which set no rate: 1.959 [1.816, 2.108], 600 procs on 13,087 lone units, 80 wearers.
- Hands: 7 runs in the main hand and 79 in the off hand.
- Travel time: the proc lands a median 119 ms after its hit, 98th percentile 453 ms, window [-20, 463] ms at 650 ms
  isolation (305 isolated hits).
- Dates: the reports that start before 2026-12-14 18:41 UTC read 1.989 [1.945, 2.034], 5,415 procs, 64 wearers. Those
  after it read 2.017 [1.931, 2.115], 885 procs, 18 wearers.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (57 active minutes, 1% of hits, in 6 runs) moved the read from 1.980 to 1.993.
- Game build: 1.60.1.70959 in 2 reports, 71037 in 9, 71037 or 71091 in 1 (between the US and the EU dates), 71139 in 16,
  71309 in 9, 71346 in 30, 71427 in 17 and 71542 in 2.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |      61 | 5,459 | 117,328 | 1.99 |
| Hunter  |      12 |   459 |   9,160 | 2.14 |
| Warrior |       8 |   382 |   8,548 | 1.91 |

86 reports from 2026-11-18 to 2026-12-19. The 10 with the most procs, with their fights: Z8zMfCBNnbxLwX1y 1-37;
RQVnvFMGYdhx6ajg 2-6, 8-13; TZL2kPVmcHhnG8AJ 1-14; yLQG2gN8YrpW9ka4 2-35, 37-46, 48-87; JHF4zftRn3PaBbN1 1-9;
kLtWnrCc1y4T829A 1-6; Bz2NMjHnY7PD6ykX 1-15; j96M7fJ2yR4nY8TC 1-11; VGaQqycrvD6hx4Y1 1-4, 6-7; dxg3MLaThFk2WrHv 5-56.

## Hurd Smasher (item 13198, spell 17308): 2, measured

- Count: §Count of the 2026-11-06 to 2026-11-22 reports

577 procs on 9,669 rolling hits, 10 wearers, 10 runs, in the main hand or the off hand: all hits 1.99 [1.92, 2.06]. The
rate is all hits, which the one-hand white and specials rates agree with. One-hand white: 1.92 [1.50, 2.43], 70 procs on
1,214 lone units, 2 wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no rate: 1.94 [1.61,
2.16], 188 procs on 3,228 lone units, 8 wearers. Specials: 2.46 [1.90, 3.13], 65 procs on 881 lone units, 2 wearers (a
Poisson interval: under 5 wearers). Cleave gives 30 procs on 484 of them. Direct: window [-10, 100] ms, median 0 ms,
98th percentile 1 ms, 221 isolated hits. Dropping the swapped stretches (27 active minutes, 7% of hits, in 2 runs) moved
the read from 1.85 to 1.99. Reports from 2026-11-16 to 2026-11-22.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       7 |   377 | 6,237 | 2.01 |
| Warrior |       3 |   200 | 3,432 | 1.94 |

Reports and fights: 1TFWH4Yy38KhXMwx 6; 2ZLD7Jvwfa1n3xyM 1-2; ACJhv8TgVcbpRM3f 1-3; N8wyX9FR3TnPBpx2 1-8;
Tf1YmVratWLwcjkp 3-4; VqfFdmTwMzxrcH1N 1-2; daTq1vcjC3QBntb8 4-18, 20-27, 29-42; hqp4yWv6fY7c8PwV 2-3; q98JvNkWnKzyrwgM
1-6; qZTd9F3pkMLJcA6V 1-3.

## Shimmering Platinum Warhammer (item 15418, spell 19874): 2, observed

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

1,890 procs on 18,251 rolling hits, 14 wearers, 17 runs, in the main hand: all hits 2.00 [1.92, 2.09]. The rate is all
hits, which the one-hand white rate agrees with. The specials stay under 50 procs. Observed: every wearer is a shaman.
One-hand white: 1.83 [1.69, 2.04], 425 procs on 4,490 lone units, 14 wearers. Specials: 0.00, 0 procs on 3 lone units, 1
wearer. The paladin check sets no rate. It reads lone white swings 2.58 [1.33, 4.51], 12 procs on 90 lone units, 2
wearers (a Poisson interval: under 5 wearers). That is not apart from all hits. Travel time: the proc lands a median 111
ms after its hit, 98th percentile 236 ms, window [-20, 246] ms (377 isolated hits). Dropping the swapped stretches (22
active minutes, 3% of hits, in 2 runs) moved the read from 1.95 to 2.00. Left out: 8 of 25 runs in Cat or Bear Form.
Reports from 2026-11-18 to 2026-12-01.

| Class  | Wearers | Procs |   Hits |  PPM |
| ------ | ------: | ----: | -----: | ---: |
| Shaman |      14 | 1,890 | 18,251 | 2.00 |

Reports and fights: 1vT6wqbyQFm4a78N 1-7; 3vkqWrKyL84BPYwA 1-9; 68B7qNxMZLtRAh9j 1-2, 4-8; 6qtBhwN9grpafnDC 1-5, 7-45;
ARVPq7wnrdzpWQkH 9-18, 20-31, 33-39; DvrjQXqZ9HN8a74z 1-4; HQMZXtbBvW27jh64 1-5; KNtHCAPd97ZMTLBf 1-2; NxJLaKvfAtPnG9mV
1-17; WKkRPDJb8njrtQp1 1-2; XzhFxrWa4c8vYJC3 3-4; YxHVRfZraPTJBL4b 4-12; fj6BvAtPMmw91Rar 1, 3-11, 13-32;
jWfDCghpYJKy9G3N 1-18; qPgQcpGCx2Jw79VN 1-6; rvPn71AMTwajKNdG 1-9; ycMCt3n9ZqP2bhaH 1-2, 4-8.

## Siegebreaker's Blaster (item 282561, spell 1314040): 5.25, observed

- Count: §Count of the 2026-11-06 to 2026-11-22 reports

1,532 procs on 6,727 rolling hits, 7 wearers, 8 runs, in the ranged slot: all hits 5.26 [4.90, 5.76]. Its lone-unit
rates of 50 or more procs read on a travel window past 400 ms, so none checks the all-hits rate. Observed: no lone-unit
rate checks it. Every wearer is a hunter. Lone Auto Shots: 5.25 [4.87, 5.97], 488 procs on 2,147 lone units, 7 wearers.
Specials: 3.96 [2.68, 5.33], 30 procs on 175 lone units, 7 wearers. Travel time: the proc lands a median 70 ms after its
hit, 98th percentile 1656 ms, window [-20, 1666] ms (157 isolated hits). Dropping the swapped stretches (21 active
minutes, 8% of hits, in 2 runs) moved the read from 4.82 to 5.26. Reports from 2026-11-09 to 2026-11-22.

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Hunter |       7 | 1,532 | 6,727 | 5.26 |

Reports and fights: 1LK3bmTvrNXhWcwk 1-20; 8ZBqNXCjPa7hKWdG 2; d1pRGTnZVvcfa7qK 1-8; pGBPWgMrL9KkQZRm 1-2;
pQ32h46zWCF9wZGj 1-2; prCfHbFPmDAgqd3V 3-4, 6, 8; qfay2cPntA6brzWg 1-18; z2FDkRa8TbNBZmLc 1, 3-9.

## The Lobotomizer (item 19324, spell 1290950): 0.5, measured

- Count: §Count of the 2026-11-19 to 2026-12-01 reports

4,380 procs on 286,486 rolling hits, 198 wearers, 257 runs, in the main hand or the off hand: all hits 0.49 [0.48,
0.51]. The rate is all hits, which the one-hand white and specials rates agree with. One-hand white: 0.53 [0.45, 0.60],
67 procs on 4,105 lone units, 8 wearers. Dual-wield white, which sets no rate: 0.49 [0.45, 0.52], 1,030 procs on 68,546
lone units, 179 wearers. Specials: 0.49 [0.43, 0.57], 213 procs on 13,985 lone units, 151 wearers. Two-roll abilities,
priced as one roll: 0.00, 0 procs on 29 lone units (Execute 0 on 28 and Mocking Blow 0 on 1). The rate leaves them
out. No paladin wears it in the count. Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 865 isolated
hits. Lone units are isolated on the hit's own target. The swap drop (358 active minutes, 5% of hits, in 28 runs) moves
the read from 0.486 to 0.510. The read of procs drawn by chance on the same hits rises 3.1% under it. With that rise
taken back out, the read is 0.494. 11 runs logged in two reports count once. Reports from 2026-11-19 to 2026-12-01.

Across the 2026-11-23 hotfix, which sets no rate: the reports before 2026-11-24 01:00 UTC read 0.52 [0.46, 0.58], 341
procs, 12 wearers. The reports from then on 0.49 [0.48, 0.51], 4,039 procs, 191 wearers.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |     184 | 4,109 | 268,556 | 0.49 |
| Warrior |      12 |   254 |  17,126 | 0.48 |
| Hunter  |       2 |    17 |     804 | 0.68 |

Reports and fights: 19y3ApQMjLvhCG2r 1-2; 1HtGWYxpBvLXydaw 1-2; 1Tc274HafCPQNBqA 1; 1h9Dv2A7JwLrRGaF 1-5;
1nxwvVTJHN9aDqXt 1-2; 26RK9CBMPd3hHLm1 1, 3; 2JrnWcCGxQXdLAHt 2; 2RPhk6zxZyLjgn4B 1-3; 2x7ZjvdbRwFMWKTP 3-45;
31nFRtzc4A9Tybwh 1; 34JNTZ7DgF1GYqtQ 1; 3VHBZ4C9Jn8wFzPy 4; 3bfAxwkXgJ1mFcH4 1-2; 3gHx7hD6FAMPrpYf 15-71;
43p9W1B8QdyYCRvK 1-7; 4WXdCNJarGLj3B9z 1; 4fTNAPgVLnyrvQxM 1-2; 4mcYKw2VBHyn8fWZ 1; 4pTaqAKVZMm6nx1G 1-3;
4rTfkGxMwKWPAXng 1, 3; 6QJjgT371YCptaXf 13; 6QTwFvjXVNg4bxdR 2-4; 6RbXGyHh9fPkTp7W 4; 6RqzaWpYKx7XgjNr 1-6;
6hGK4Dkv8CyMmfLw 2-3; 6qayD9Rb7fMZtP8K 2-5; 7wYtPKB8hT1HNf39 2-6; 83zLZQ4mYRPVrWaw 1-2; 8GgDdyp2wYAZF4fV 1-8;
8LpqKPzDhA4GZcrC 12-13, 17-19, 21; 8Lza4qvAQKP3g9Hp 1; 8NwBX4RD1hQn6qfa 3; 8TQJcMxNa2jG7ZLf 2-8; 8VjNDt6mKxgGF7nH 1-2;
8XCALGtvVfMKZh6d 1-2, 4-6; 8bXxyzQ4hptCjHnR 2; 8nMB4xbNfdT97tR2 1-3; 8nXchCmaArg1y9FD 1-4; 912BDkC3xq6z8GHg 1-2;
94yFjnbBp7TfLkq8 2; 9FC2bGNPV3RTvDf1 1; 9JR2hvNX71aTbBp6 1; 9LckTdNztnCHqF26 1-2; 9MCgdywjfYt2pVJn 1-4; 9PQ6Ky82HG1MwD3A
1-6; 9gVMwA17R4XkCNBc 1-5; 9h2R8xcdXzy7MbwT 3; 9zwNFJMLKHyntP2m 5-7; A8Qt2rwkBD1H6VbW 1-4; ABxp3gYZTjzytnC1 1-3;
AHBqXJ1hdfxCDwnG 5; AMRxJXbnyvV1DCYK 1-5; ARnjT6hzfCKb1rQc 1-2, 4-9; AbCY8tfcJRP92p1W 1-7; AgFWnDmyNCpdqZha 3;
AhDfrGpHkwvjNXKb 1-3; AkvJ2z9d6XyMcDH7 1-2; B7ZdkvgFyPxpYh9W 6; BACYmQ13942MgZwk 2-3; BAGmWcnTxrM9jHFa 50-51;
BFQqx7zAtMmG2aCk 4; BTc4nMAGgxW12t8f 1-3; Bv1wAbztjpXh93Kf 1-4; C36Zp2qkFDHQAwR8 1-2; CWQ8BRa2t6pDydwY 20-22;
CWzTr4MJ3kaLFv6Q 2-4; CmkgW9JDyGRv1ZMz 3-11; CvcfrFdkTgzy9ZWX 3; DH46zMyNxbfvRB3d 1; DK4x1XMzapTVmZh9 2-5;
DWZHa2PNkYqbLGpQ 1; F6yAV7438vhWDGkf 1; FHfyD2Qcr4ZNKA3J 4; G3dqC8AQL2gp4zaj 1; GD26JWT9QRqhCyFg 3-36; GXR7nt6ZCL4DQzxP
1; Gg9W1x7TFHNLyVck 1; GvRkWXzyf2Y9cbxn 1; HAL7kQat2dr9XMfK 1-2; HVqarzn6jBwXYN3v 1; HYgxLwn9ZfqyVBN7 1;
JAcHMBm7Xt1vag3j 2-4; Jm2LgAWrMNw6V9pf 3-9; KWVaR8QxgXz6yMqY 3-34, 36-40; KZAyNqgzHQ8VwtdB 3-8; KZC69BgP8Gjbxn7r 1-13;
KnzxGmaRq7M38P2v 1; KpQ8vgAqxTmPy2hJ 1; Ktd8vn3HhLT4cAmM 1; L3QdKRPvaThZzWFc 1-4; LQzF3wMDGkr6jgTn 6-7; LTCRQrHmB3W9bDaG
2; La8TxdBfD4Gp1wKC 7; LhaGmHfR7qbn9v4C 3; LhvnPw6gN3kK8dxr 3-6; LkMa3vFjZgCJfph7 1, 3-20; LpFQTWXhVf6RNz7D 12-53;
LyKAJnGMhRFqCH8f 2; LzT73X4Mqgn9FPN2 1-2; M3wk9GqyWRnr1ZYc 1; MFg6jz4KQkbmaYJX 1; MWjq6dZQGNbPAmCR 1-4, 6-10, 12-15;
MczFaHhn4CNP6pRj 1-4; Mf3zQGxaBnmWCFhg 1-7; NBJ2GzLtpR14cvr3 12; NnxmWyAY9phDz6tP 1; NqzkyL6jhaZKJXwC 1;
PHpZRvkJBDhX7wQA 2; PVX7qTpJNLFyArd2 2-4; PXq9wmfjgcMaDGvR 4; PgRz3qDkQpc74mbf 1-2; PmJTZCYWf6Acaw47 2; QZkjK37ypAFHa2Pq
1-3; QnVK7qY6kN9GxtwA 1-3; QqLkgPf3Z4dznBtr 1-5; Qx47pDMPaJB3nFRm 2-4; R2FpPWLDb13f98VB 3; R41Yh3Kv9JZTDwcm 9;
RBP41J3k2vKy8CaM 2; RC8VgPGvfrAJczYD 1; RPdNzZTGQcJMH9f7 5-6; RQFBGJLVmbYynrTh 6; RWwyfVn3azYgK96d 2-3; RcYWCrhqHmM9T4dV
1; RcvBQDwjqyGK8ba2 2, 4-7; RfTKQrhNXbMaL63W 1-2; T3WLFkjMPtB6X2dw 2-5; TCx4XNwGDpfPq326 7; TGJ7Vx8Y6FLRdnbt 1-4;
TH9PRmwvgj73Dfca 2-6; TMajqgX4r2hJwH6Z 1; TjnzxkJmyN726RK4 3, 6-7; TktzwhnXxAjp49yq 2-4; VHTZCA9z6M4rNfgR 4-8;
VT4pwPGxKFZmnkfa 8-13; VZqWMdBmg3pnbtFr 1-2; VaXYWKZFt2NJpkb1 3; Vjq24knPLdX9GfBt 1-4; Vk876p1hMNjA4gCK 1-17;
W4PdRBZpkfNDV23X 2-3; WLgVXBRP8KM69Z7G 2; WqfyDhVHxT93Q7Pt 25-30; WwGf64vDBAq1PpXt 1-3; XG3Mr9xmyq2WYQPR 1-2;
XHAarkKdWGC3Zn1R 2-6; XMCPG2V3vcWBHxRN 2-5; XY9QH8jG72tgP1TJ 1-2; XYk1LZy3bPf87KJQ 1-3; XpZ7trV1BgkaJ9D3 1-2;
XtnMNDgBdG1Typ9c 1-2; YHTjxgkzbQ4GAFaX 3-6; YLrzygKNBV1c2F8C 1-4; YTCQDdyMa32p1k8x 12-13; YmTFGMK1dg7XBz32 1;
YrGxw1aAPf2pLctT 12; YtvMJ8fQLAqwXWra 1-3; YxycF8tWPjHRkfn3 5-12; ZVC27vNW9jTqkDwP 2-3; ZcBjLGJwQrNxMgt8 2-3;
ZfXrLy2MdY6kzah8 2-7; ZrYG8vXWTC6F4yQh 2-4; Zvz9BQn4AfbGqwRJ 1-2; a8Yb2TZygdRnzDFL 2-5; a9HbmCBgQ7hkGfwj 2-4;
aFJV3TvHpWLyP4rB 5; aVnHKfhJpqdZ7Gjv 290 fights from 58 to 385; aWP3MkfwDn6vK7Gt 1; athKdQ3FJnL2r1HW 1; bQGnKDRXYv8xMgh3
1-3; bWjmzYhN8HtTGdnk 1-2; bc9mN8zCjvtwaMrf 3-4; bjgRvLyph2tY1Hk3 1; btX6cNLzvB1M9kp3 3-26; c4F6GCHrLbvPVQg8 2, 4;
cMhywdvgt4NTLajZ 2-4; cqyxf1NPnC8WQJL9 1-2, 9, 12; dMDb1JH4VRP7kAXC 2; dh86yzDVk2wJTHXM 1; dhxq9RTWzH8AKYPt 4-11;
dqnamBZYFTMx3XPy 1-3; dw2W31zrBtJK9kn4 1-18; fNB1YKqMvkmnw49L 1-3; fZAmdFnq7MLV9Bt3 2; fzJc8PRMZVbpwrAT 1-3;
gCH7z2k6DnpjF4df 1-3; gHjaWn2pCzLrvB14 1; gLZ3CQrKAJvVXFY8 1; gMXbHq74Dtv9njcJ 3; gT3zDPraq8KMxH6b 1-5; hJ8Yq14BgCf7XbvN
3; hQNTVkCGpb9t4X7j 3; hWG1cD4L3JNrFZwM 1-15; hyWfBn9qJjLb2aFH 1-3; hzRQBntbYvV9dqr2 3; jVPD7rvhAtXx2bpF 2-10, 12-15;
jgHT432rKhv6Y9fQ 1; jyc42dzkJDxgNqaB 6-23; k3g24nmcWFZNvHx1 1; kNgBPvAdaCMWwqpc 2-3; kQ4NjPfKpv2zqGyF 2-3;
m4fkcgFvj9zaAWBp 1-3; mDtg7CTxPqhKzGvQ 1; mHvPfB1k9Y3QWKdq 39, 41-104; mQAvYq6HaW2GJZKb 1-3; mQWh8M4J1CpkgnjX 1-3;
mhayJtWNcDjBTGrY 2; mrwnNPGbaVW3A7yk 1-3; mvpgNjDRWKkXJ2tM 2; mxw7G9HPc28ZNX4d 3-16, 18-28, 30-39, 41-42, 44-45;
nL69GbNg2vTpXK4M 1-4; npBvN7gZVMKmW1Pq 2-5; nrpTgLQdcNKAqk1R 1; nzAr3cF9XCktBqGw 2-3; p6AKJqxtnh92PfvX 1-3;
pctHCx4hm3kfGbWX 3-6; pqTJFQv98mLjzNVg 1-3; prHna91xm6NyZbMt 4; q6xBh2K4jNmCRVd7 4-11, 13-15; qJhdzML6FBjrQPCb 7-8;
qZ2VtY6AdfrWHhJB 1; qpJzvA34aYmRZ8df 1-2; r1M24NvZapmhnJc9 1-4; rfPRHgt7wnXyWMvC 1-2; rpgCv2NVZjAwtQHz 1-8;
ryAbTchVNWtDLwna 2-7; tChTd6gaKBN1bXwr 4; tkDN8TXzRKHnA4VZ 1-3; txNajFT9hKv3WkHd 2-4; v1Ga73m8Fnqkyx2d 2-5;
vLTBCy38YXr4GmH7 2-3; vLqFydDAQkKpmjH4 2; vzCa1fTnX8Q9D3Hw 2-14; w8C4ZWQva3Fj9m7p 2-7; wAqP1FvVRgrTMWzZ 6-7;
wFC9WKxtBb1JXjAH 1; wTVaZ4XRmGM6dJrW 2-5; wZPjnb1RvGLhgp6C 1; wrkKXTMR7pxWzC4G 1-4; x4vVKBRGNzWahw6Q 1; xFWK7mn2AwBQJZd3
1-7; xXcBvdwFnz2LW1JP 1-3; xmwrNL4QWaKd8zjJ 1; xnkRf7VZY2wJPbBL 20-21; xzf7BrRYC4WvJGP8 13-14; yDH3QrcqALk97a4F 1-5;
yPvpYJzGwBMmN36L 1-2, 4-6; ytAkVpZLQWFDf72z 2-4; yvd6JgG3tkQDVw8b 1-4; zDqXtBfrVvHpZK8R 1-3, 5-8; zFadBfPncVwqt2YJ 1;
zJgM3rTtmLkKxyd4 4; zrm12tJ7wn4p6VNh 1-3; zyF7WfbwGVCg68cH 6-8, 10-38, 40-41.

## Red Whelp Gloves (item 7284, spell 9233): 10%, the row's chance

The row 9233 states a 10% chance on landed melee swings and melee specials of either hand, and casts Firebolt 9057.
The tooltip reads 5%. A lone unit is a landed hit with no other event of the wearer within 100 ms before or after it.
It has a proc when Firebolt logs from 6 to 100 ms after it. The intervals are per-hit Wilson intervals.

| Lone units                     | With a Firebolt / units | Share [95%]         | Wearers |
| ------------------------------ | ----------------------: | ------------------- | ------: |
| White swings, one hand         |             207 / 2,226 | 9.30% [8.16, 10.58] |       9 |
| White swings, dual wield       |             598 / 6,259 | 9.55% [8.85, 10.31] |       8 |
| Damaging melee specials        |             225 / 2,399 | 9.38% [8.28, 10.61] |      13 |
| All three                      |          1,030 / 10,884 | 9.46% [8.93, 10.03] |      16 |
| Sunder Armor and Rend landings |                 0 / 442 | 0.00% [0.00, 0.86]  |       4 |
| Ranged hits                    |               0 / 2,218 | 0.00% [0.00, 0.17]  |       8 |

The wearers are 5 rogues, 4 hunters, 4 warriors and 3 shamans. Paladins and 7 of 27 runs in Cat or Bear Form, whose paw
swings read 9.79% (575 / 5,874), are left out. Reports from 2026-11-15 to 2026-11-22.

Reports and fights: 192ZN3dKFymLACY8 1; 1B6kfNZzCb4GqpFH 1-2; 4ChPnBrVK2fJLMaX 4; 8Xxb9LDGHP7vcJfh 1-5; KBzML9kdHFCXVpQc
1-2; Mj1gA4rpDRQh9yJm 1-3; QD8ypCXWJcv9Y2B3 6-11; ZGtjkf7naDdXLhbP 1-2; dP4ahnBM2fx8t3Zk 1-6; dVYAgntWbDqwPJvr 1-9;
k6Jrj8BbDqG1apW3 1-2; mzTCH7rgQnB6jqkV 1-10; n23GhKYqmPdwyg7A 1-5; qNyQvka41YhVmdHR 1-4; r2BYfmZW1wkLDdNx 1-2;
t2jHDfcvLkK96bdV 1-9; tcBj1NqHbxM7AaZp 1-4; wPrMvF2qYa61TCGB 1; y4fHqpA8Qt2m3Vaj 1.

## Count of the 2026-11-06 to 2026-11-22 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for its weapon; 3,714 reports in all for the count, 28 of them for these
  weapons
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 748 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 16 of them for these weapons.
  The sim's database is 1.60.1.71037, push 114332; the hotfix each player ran is not recorded
- Date: 2026-11-06 to 2026-11-22
- Pull request: #1180

Run EV-0183 §Method on these weapons.

## Count of the 2026-11-19 to 2026-12-01 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights The Lobotomizer's section lists,
  from every wearer stream of the weapon: 253 reports; one more report that lists a wearer is private
- Game build: 1.60.1.70959 to 1.60.1.71139 by report date (71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21
  UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU); 252 reports
  of the count start after hotfix push 114313 (2026-11-20 23:47 UTC) and 236 after 2026-11-24 01:00 UTC. The sim's item
  database is 1.60.1.71139, push 114497; the hotfix each player ran is not recorded
- Date: 2026-11-19 to 2026-12-01
- Pull request: #1330

Run EV-0221 §Method on The Lobotomizer alone over the stream of every indexed wearer, with `analyze.py` version 20.
Version 20 is version 19 with one change to the swap drop. The drop removes a stretch of more than 300 s of activity
with no proc where 5 or more were due. Chance alone leaves such stretches where 5 procs take longer than that. So a low
rate reads high under it (EV-0136, Felstriker). Version 20 runs these steps:

- Draw procs by chance on the item's own rolling hits at the read before the drop, 200 times.
- Run the drop on each draw.
- Divide the dropped read by the median rise of those draws, never to below the read with no drop.

Give every rate priced on the remaining hits the same factor, on runs that lost no stretch as well. Those rates are the
lone-unit rates, the class rows and the split across the hotfix. On version 19 the count reads all hits 0.51 [0.50,
0.53], which rounds to the same rate.

With procs drawn at a known rate on Felstriker's rolling hits, the reads are:

- Version 19: 3.1% high with no stretch blanked, and 2.9% high with 5% of the hits blanked in stretches of 7 expected
  procs.
- Version 20: 0.2% high and 0.1% low in the same two cases.
- A drop at 10 expected procs instead of 5: level and 4.2% low in the same two cases.

No rule sees a blanked stretch of 3 expected procs.

Scripts and results, in `forever-felstriker-1201`:

- `fel.py` extracts the weapon's runs.
- `v20check.py` measures them with version 20 (`19324/results_v20.json`, while `19324/results.json` is version 19's).
- `planted.py` is the check with known rates (`planted.json`).

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights the Shimmering Platinum
  Warhammer section lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the
  count, 17 of them for Shimmering Platinum Warhammer
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on this weapon.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer of Hookfang Shanker; 86 reports for it, 6,874 for the whole count
- Game build: 1.60.1.70959 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-18 to 2026-12-19
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on Hookfang Shanker.
