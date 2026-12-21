# EV-0186: Proc rates of three weapons from the 2026-11-24 sweep

- Claim: each weapon below procs at the rate its section gives, priced on the weapon base speed of each hit that rolls
  it; Winter's Bite's and Ragehammer's rates are measured, and Whipfang's Skinsearer's observed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each weapon's section lists, from
  every wearer stream on disk for the three weapons; 25 reports in all for them, of the count's 36
- Game build: 1.60.1.70862 to 1.60.1.71037 by report date (70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11
  02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23
  UTC); 20 reports of the count start after hotfix push 114313 (2026-11-20 23:47 UTC), 13 of them for these weapons, and
  none start after 2026-11-24 01:00 UTC. The sim's database is 1.60.1.71037, push 114366; the hotfix each player ran is
  not recorded
- Date: 2026-11-06 to 2026-11-23
- Pull request: #1198
- Later count: Winter's Bite, §Count of the 2026-11-05 to 2026-12-08 reports
- Later count: Ragehammer, §Count of the 2026-11-24 to 2026-12-14 reports
- Later count: Whipfang's Skinsearer, §Count of the 2026-11-05 to 2026-12-21 reports

## Method

The count is EV-0183 §Method, run again by the automated sweep of 2026-11-24 14:50 over every wearer stream on disk. The
sweep covers four weapons: the three here and Hedgecutter, whose home is EV-0183. Analyzer version 19 differs from
version 18 only on melee-table strike procs and on Torturing Poker, and touches none of these weapons. Count paladins in
a rate by EV-0155's and EV-0156's rolls. Do so wherever their rate does not read apart from the other classes'. This
follows the owner ruling of 2026-11-23 and EV-0184. The sweep's counts leave paladins out and keep their lone white
swings of one-hand wearers as a check. The sweep cuts at 2026-11-24 01:00 UTC for the 2026-11-23 hotfix. Its note reads
"Fixed an issue where a few spells and abilities were causing more weapon procs than intended".

Scripts and inputs, in `forever-sweep-auto`: the run `runs/2026-11-24-1450`, whose `results.json` (`analyze.py` version
19, cache `cache_v18`) holds each weapon's count. Take the rate as each result's `all_hits`, matched on item and
`effect_spell`. Round it to the nearest 0.05 at full precision. The result's `ppm`, a lone-unit rate where one has
enough procs, sets no rate. Give a lone-unit rate from fewer than 5 wearers a Poisson interval on its procs.

## Ragehammer (item 10626, spell 12686): 2, measured

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

6,344 procs on 51,298 rolling hits, 60 wearers, 65 runs, in the main hand: all hits 2.005 [1.956, 2.051]. The rate is
all hits, which the one-hand white and specials rates agree with. It is measured: wearers of three classes give it, and
its interval lies within 2.5% of the read. The rate rests on the count's rules. With paladins out it reads 1.958, which rounds
to 1.95. Before the swap drop it reads 1.916. The procs run from 2026-11-25 to 2026-12-13.

- One-hand white: 1.960 [1.836, 2.079], 912 procs on 7,546 lone units, 57 wearers. Without paladins it reads 1.899
  [1.746, 2.065], 582 procs on 4,969 lone units, 35 wearers.
- Specials: 2.018 [1.886, 2.145], 577 procs on 4,637 lone units, 50 wearers.
- Paladins' lone units: one-hand white 2.077 [1.906, 2.217], 330 procs on 2,577 lone units, 22 wearers. Specials 2.110
  [1.941, 2.273], 333 procs on 2,559 lone units, 21 wearers.
- Paladins: in, since their read is not apart. Paladins alone read 2.037 [1.989, 2.083], 3,880 procs, and the other
  classes 1.958 [1.870, 2.040], 2,464 procs.
- Swapped stretches: dropping them (84 active minutes, 4.5% of hits, in 6 runs) moved the read from 1.916 to 2.005.
- Direct: window [-20, 100] ms, median 0 ms, 98th percentile 0 ms, 787 isolated hits.
- Left out: 23 runs of druids who cast a form or a feral ability.

| Class   | Wearers | Procs |   Hits |   PPM |
| ------- | ------: | ----: | -----: | ----: |
| Paladin |      22 | 3,880 | 30,890 | 2.037 |
| Shaman  |      34 | 1,863 | 15,417 | 1.960 |
| Warrior |       4 |   601 |  4,991 | 1.953 |

Reports and fights, the 10 of 63 reports with the most procs: jn1K9aBYvyGdzbFH 1, 11-18, 20-43; mQLp4znwcr2WAFX1 1-2;
mTFdWhRYrQxPzn1k 1-4, 7-13, 15-18, 21, 24-29; KXqrGfZbHVwQd61Y 1-2; cV1M38YgxdWHPLmw 1-12; zyZhY7Pkr3j8bWwt 1-3;
cyNajHX9qRLk28BT 1; 1Bd2QkFaqDGP8bVw 1-4, 6-21, 23-38; 4pGC3dnJ7DrxMKB8 1; FTc2vH7rVRjzdPmh 1, 3-9.

## Whipfang's Skinsearer (item 284386, spell 1316039): 1, observed

- Count: §Count of the 2026-11-05 to 2026-12-21 reports

294 procs on 10,366 rolling hits, 28 wearers, 29 runs, in the main hand or the off hand: all hits 0.982 [0.881, 1.091].

- Rate: all hits, which the one-hand white rate agrees with. The specials stay under 50 procs.
- Observed: the interval is wider than 10% of the rate.
- One-hand white: 0.975 [0.742, 1.258], 59 procs on 2,095 lone units, 4 wearers (a Poisson interval: under 5 wearers).
- Dual-wield white, which sets no rate: 0.882 [0.706, 1.068], 83 procs on 3,257 lone units, 22 wearers.
- Specials: 0.997 [0.785, 1.240], 33 procs on 1,145 lone units, 16 wearers. Sinister Strike gives 11 of the procs and
  Rend's landing 10.
- Direct: window [4, 100] ms, median 33 ms, 98th percentile 50 ms, 135 isolated hits.
- Swapped stretches: dropping them (22.9 active minutes, 7% of hits, in 3 runs) moved the read from 0.936 to 0.982.
- Paladins: left out of the rate.
- Game build: 1.60.1.70790 in 1 report, 70938 in 6, 70959 in 2, 71037 in 4, 71139 in 7, 71309 in 5, 71346 in 3 and
  71542 in 1.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |      15 |   161 | 5,352 | 1.04 |
| Warrior |       5 |   114 | 4,366 | 0.90 |
| Hunter  |       8 |    19 |   649 | 1.01 |

29 reports from 2026-11-06 to 2026-12-19, with their fights: 2mNyRawv7fGMDYVx 1-3; 6PRxYdB9GCXAW4vL 7;
72gPMatGLpwd93jW 1; BxwQZPMADJf3bYF9 1-3; Cr4Y2BKd9tmRQVZD 3, 5-6, 8; CvYHJKF7w6AhVM9m 1-11; DwHmGXFp2cjykJxf 1-9;
FxMDvJdhywCt2HTA 1-2; GjALz238dhn4vDYH 22-26; HjPpLZkTBmdMVWD6 1-2; M4THD3Qq9dBpbKvg 1-2; MY3f8DRHk1XWtmwx 1, 3;
QNH9RXxhVTpD7wFf 1, 3-17; RFQqDT3L7ZMGjbmJ 1; Rwk7j9M81zgvBGtQ 1; WhwcvTCZFPDxanyr 22-65; WqDPy8KT7MnRtxpX 1;
XzWAfBQnpPqdhxZm 1-4; ZVkWt4Fh9McBGy3x 1; cAkNaDYhWrQ6vmMC 28-30; hAGwPapbQFyVjKWk 1, 3-6; hRH9zJ3BqTGMW4k2 1-3;
hcPvrAHMG69VJxBQ 1-2; qcTAWb78ynQRFJZ4 1; rcG1wFyYfDhQJRn7 1-7; tWxjaL7yAKfkYGRF 1-2; v6PMp1afhwLBAkVn 10;
yPwYXVdkJb6Km14z 1-6; yqjrvnhW8YNVdg4A 1-19, 21.

## Winter's Bite (item 10623, spell 13439): 3, measured

- Count: §Count of the 2026-11-05 to 2026-12-08 reports

978 procs on 9,355 rolling hits, 10 wearers, 16 runs, in the main hand: all hits 2.99 [2.74, 3.18]. The rate is all
hits, which the one-hand white and specials rates agree with. One-hand white: 3.13 [2.45, 3.94], 73 procs on 666 lone
units, 4 wearers (a Poisson interval: under 5 wearers). Dual-wield white, which sets no rate: 2.52 [2.16, 2.70], 163
procs on 1,846 lone units, 6 wearers. Specials: 2.66 [2.43, 3.03], 85 procs on 913 lone units, 10 wearers. Two-roll
abilities, priced as one roll: 1.38, 3 procs on 62 lone units, left out of the rate. The paladin check sets no rate. It
reads lone white swings 2.81 [2.05, 4.66], 25 procs on 254 lone units, 5 wearers. That is not apart from all hits.
Travel time: the proc lands a median 103 ms after its hit, 98th percentile 250 ms, window [-20, 260] ms (193 isolated
hits). Lone units are isolated on the hit's own target. Dropping the swapped stretches (40 active minutes, 11% of hits,
in 3 runs) moved the read from 2.67 to 2.99. Reports from 2026-11-19 to 2026-12-01.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Warrior |       7 |   634 | 5,930 | 3.05 |
| Hunter  |       2 |   244 | 2,266 | 3.08 |
| Rogue   |       1 |   100 | 1,158 | 2.47 |

Reports and fights: 3b6cFDHGVxPQmY1M 1-5; 6rBtPT2AZaFv3J4H 1-9; 6zHgax7vFKqLrdmZ 1-2, 4, 6-8; 7q6NKLWFTtjVv4Xw 1;
CZ1RadYTjgxW4wnJ 2; G7atjZ3v6KVcgQAJ 32-36; Km8h41BaHvqWZPQF 1-3; M7fnK21qrx3FBhGZ 1-2; PnGVKYJvkrxAtf8X 7-9, 11-13;
V7hx4A186zjtDg23 1-16; WJh8kcgXT2CnfNPz 1-10, 12; XRaybqFnGfpk6HVv 1-14; bH46WKfh9Q1kG3B2 1; pHwxR3Bm7PWbhL2d 1-2;
tBk9vLmJgqwX84ar 1-7; vL6N1dRqFymVnGHz 1.

## Count of the 2026-11-05 to 2026-12-08 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights each section naming this count
  lists, from every wearer stream on disk for the count's 34 items; 4,282 reports in all for the count, 32 of them for
  these weapons
- Game build: 1.60.1.70790 to 1.60.1.71309 by report date (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11
  UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC,
  71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19 UTC in the EU, 71139
  from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC); the hotfix each player ran is not
  recorded
- Date: 2026-11-05 to 2026-12-08
- Pull request: #1543

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on these weapons.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), every report from 2026-11-24 01:00 UTC on that shows a wearer of
  Ragehammer; 63 reports in all, and Ragehammer's section lists the 10 with the most procs
- Game build: 1.60.1.71091 to 1.60.1.71346 by report date (71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25
  02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC, 71346 from
  2026-12-09 00:58 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-12-13
- Pull request: #1573

Run EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports on Ragehammer.

## Count of the 2026-11-05 to 2026-12-21 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 and 3003), every report on disk whose gear
  snapshots show a wearer of Whipfang's Skinsearer; 29 reports for it
- Game build: 1.60.1.70790 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-21 reports
  dates them; its section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-11-06 to 2026-12-19
- Pull request: not yet opened

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-21 reports, run on Whipfang's Skinsearer.
