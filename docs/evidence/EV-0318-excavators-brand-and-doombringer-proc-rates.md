# EV-0318: Proc rates of Excavator's Brand and Doombringer

- Claim: Excavator's Brand procs Fireball 13438 at 2 per minute and Doombringer procs Shadow Bolt 18211 at 0.95 per
  minute, each priced on the weapon base speed of each hit that rolls it; Excavator's Brand's rate is measured and
  Doombringer's observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), every report on disk whose gear snapshots show
  a wearer of either weapon; 51 reports, of 700 for the whole count; each section lists its reports and fights
- Game build: 1.60.1.70959 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-08 to 2026-12-18 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-18 to 2026-12-18
- Pull request: #1705

## Method

The count is EV-0136 §Count of the 2026-11-08 to 2026-12-18 reports, run on these weapons.

## Excavator's Brand (item 9386, spell 13438): 2, measured

1,123 procs on 12,949 rolling hits, 22 wearers, 22 runs, in the main hand or the off hand: all hits 2.001 [1.880,
2.126].

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white: 2.067 [1.850, 2.274], 154 procs on 1,719 lone units, 11 wearers, on [-20, 261] ms.
- Specials: 1.964 [1.670, 2.211], 174 procs on 2,044 lone units, 16 wearers, on the same window.
- Dual-wield white, which sets no rate: 2.077 [1.659, 2.612], 80 procs on 889 lone units, 11 wearers.
- Hands: 19 runs in the main hand and 3 in the off hand.
- Travel time: the Fireball lands a median 105 ms after its hit, 98th percentile 251 ms, window [-20, 261] ms at 400 ms
  isolation (369 isolated hits).
- Paladins: left out of the rate.
- Swapped stretches: none.
- Dates: no report starts after 2026-12-14 18:41 UTC.
- Game build: 1.60.1.70959 in 3 reports, 71037 in 3, 71091 in 1, 71139 in 10, 71309 in 3 and 71346 in 2.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |      13 |   698 | 8,142 | 1.98 |
| Rogue   |       7 |   339 | 3,787 | 2.07 |
| Shaman  |       2 |    86 | 1,020 | 1.95 |

22 reports from 2026-11-18 to 2026-12-11, with their fights: 3waL1vnMRGCqQKpx 11-13; 41mPNTRvncCKbjYz 1-3;
7a61xpP8kGLzJAw2 1-11; GdgFc97RbhA4VDPn 1-2; Hq9vBfMXRzkhyQJ7 1-5; M8nKdjGQJgVBD9tv 1, 3-9; NvJfMc3phDYn61C2 1-2;
R8ytPb6Bv9CkcazD 1-2; WZP7aQjGp238cwtz 1-4; WdxKGFrAmHcLbTBY 3-6; YB6nXTxA7VMQkz1C 1-17, 19-29, 31-37;
cyTj8ZLAQwtvDNaG 1-14; czgKmt8H3NJC7Gxa 1-6; dtCm3xkDnZ69GAzy 1-13; haHcQwBDzK2MqJCn 2-5; jDZkf6m3KRaAJQn8 1-8;
mjvP31a9TcNK26MV 6-8; mqtYTbQf2VGprDcA 1-2; qrDX6KBnNbM1hTCW 1-3; t2941DmF3HVvJZrN 1-5, 7-9, 11; vjpWLgaD4M92YX1G
1-12; zXkBgrQ9PDLKy6YW 1-20.

## Doombringer (item 13053, spell 18211): 0.95, observed

1,462 procs on 32,832 rolling hits, 29 wearers, 29 runs, in the main hand: all hits 0.950 [0.914, 0.992].

- Observed: the window that covers the Shadow Bolt's travel ends past 400 ms, so no lone-unit rate checks the all-hits
  rate.
- Travel time: a landed bolt logs a median 184 ms after its hit, 98th percentile 534 ms. Read off landed outcomes, the
  window is [-20, 544] ms at 1,000 ms isolation (178 isolated hits). At each shorter isolation the 98th percentile is
  over 70% of it.
- Missed bolts: of 1,589 proc events, 65 miss and 1 hits an immune target. Read off every outcome, the window is [-20,
  594] ms at 1,000 ms isolation.
- One-hand white: 0.932 [0.780, 1.049], 162 procs on 3,706 lone units, 29 wearers, on the landed-outcome window [-20,
  544] ms.
- Specials: 0.980 [0.788, 1.173], 89 procs on 1,937 lone units, 28 wearers, on the same window.
- Two-roll abilities, priced as one roll: 1.13, 20 procs on 379 lone units, left out of the rate.
- Paladins: left out of the rate.
- Other items: Ebon Hand and Nightblade also carry the proc spell, so only players whose gear shows Doombringer count.
- Swapped stretches: dropping them (22 active minutes, 2% of hits, in 3 runs) moved the read from 0.934 to 0.950.
- Dates: the reports that start before 2026-12-14 18:41 UTC read 0.966 [0.912, 1.024], 769 procs, 16 wearers. Those
  after it read 0.935 [0.894, 0.993], 693 procs, 13 wearers. The two overlap.
- Game build: 1.60.1.70959 in 1 report, 71139 in 4, 71309 in 1, 71346 in 10, 71427 in 11 and 71542 in 2.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      19 | 1,277 | 28,907 | 0.94 |
| Hunter  |      10 |   185 |  3,925 | 1.01 |

29 reports from 2026-11-20 to 2026-12-18, with their fights: 6k1nXTzDgfpY8KP7 3-9; 7GcvpTqJ8YVDzCWZ 4-7, 9-12;
9pYRg8XLfhcxnWyJ 1-2; AHBqXJ1hdfxCDwnG 9-13; AY62aT1fNFrQcqHD 23-24; D3vkz9d1pMqYrwtF 8-43; DgHTLc96qCkxfJ1F 58-60;
FLK2p6Xvny1jYMfz 15-28; Hrh7CFZdtjBQk21G 5-72, 74-82; JgMzKGCQarPd73Lt 1-48; LD2qgZRnWAXwyGzT 1-36, 39-40, 43-49;
LpqvWfkdznXF329P 21-22; QcWmTatBP19RNgxJ 1-4; VnMcDXyvgQ6RCm4q 38; Y92jTpJWaBzFmxtH 1-11; cBvWNnTyC8pVzD3h 1-66,
68-88; f2yQKXVPn9GM6vtw 2-4; fzK6X3Ag7YPD9xcF 1-13, 15-23, 25, 27-41, 43-65; gahZtWYP1MF6cxDz 44; hCWBxZmY9Ayrkv4K
2-5; j8kxwHcKJWRDtvTV 12, 14-17; m2Ydt8FWrDRKAGvL 52-57, 59-74, 76-89, 91-92; m8tV1N6TxXWfnJrc 26-57, 59-71, 73-80;
qD7B8FRNA2Vkzv4J 82-83; rdKXMyLHcTq3FN2v 1-37, 39-55; vf8LRrY9cyZCKBTx 45, 47-52, 54-56, 58-82, 84-93, 95-96, 98-102,
105-112; wNQKB1dVMjrWDbkJ 8-9, 11-55; xK27hCgwfzZ13k6X 1-13; zNpLHqFaXTK4Z3dr 4-17.
