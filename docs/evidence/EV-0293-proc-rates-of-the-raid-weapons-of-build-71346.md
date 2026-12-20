# EV-0293: Proc rates of the raid weapons of build 71346

- Claim: each weapon below procs at the rate its section gives, priced on each landed hit's weapon base speed, the one
  live when the hit's report began. A rate
  is measured where 5 or more wearers of more than one class give it, a lone-unit rate agrees and its 95% interval is
  within 10% of it either side. A weapon only one class is seen wielding needs no second class (owner ruling,
  2026-12-14). Every other rate is observed. Dreampiercer's logs give no rate.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the reports each section lists. Each
  count takes every wearer of its weapon whose stream the log store held on 2026-12-16. Two fetch rounds that day
  added the newest wearers of each weapon, one stream a player
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC, and 1.60.1.71427, which they listed
  from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix each player ran is not recorded. The window
  spans the 16 December class tuning (push 115073), and each section splits its read there. Wyr'raendor's and
  Hexcalibur's sections split at 71427 instead, which changed their weapon speeds
- Date: 2026-12-09 to 2026-12-16
- Pull request: #1641
- Later count: Eskhandar's Left Claw, §Count of the 2026-11-05 to 2026-12-19 reports
- Later count: Eskhandar's Right Claw, §Count of the 2026-11-05 to 2026-12-20 reports

## Method

1. Run EV-0136 §Method as the sweep analyzer runs it (`analyze.py` version 22). It counts a proc that kills its target
   with the hit that rolled it.
2. Count paladins. Where paladins share a weapon with other classes, its section gives the read without them too.
3. Leave out feral druids' swings, which roll on the paw's speed.
4. Split each read at 2026-12-16 00:00 UTC by report start. Give each period the all-hits rate times its procs over
   its expected procs, divided by the same ratio over all runs.
5. Price Wyr'raendor's and Hexcalibur's hits on the weapon speed live at each report's start. Hotfix push 114977, live
   with 1.60.1.71427 from 2026-12-14 18:41 UTC, moved Wyr'raendor from 3.4 to 3.7 s and Hexcalibur from 3.2 to 3.4 s.
   The analyzer prices every hit on the old speed. So reprice each run's all-hits rate, and split those two reads at 71427. Scale their lone-unit rates by the repriced all-hits rate over the analyzer's.

The scripts and results are in `requests/forever-raid-ppm-rounds-1216` in the log parser's folder (`analyze_pal.py`
counts paladins, `analyze.py` leaves them out, `periods.py` splits the reads, `reprice.py` reprices the two weapons).

## Vis'kag the Bloodletter (17075)

- Proc: weapon proc 1305394 (Fatal Wound)
- Rate: 0.95 PPM, measured

4,710 procs on 111,661 rolling hits, 54 wearers, 64 runs: all hits 0.970 [0.935, 1.007]. Measured: both lone-unit
rates agree, 54 wearers of three classes give it, and the interval lies within 4% of the read. One-hand white 0.87
[0.80, 1.13], 76 procs on 2,004 lone units, 5 wearers. Specials 1.02 [0.94, 1.10], 638 procs on 14,362 lone units, 49
wearers. Dual-wield white 0.80 [0.72, 0.87], 789 procs on 22,753 lone units, 49 wearers. Direct: window [-10, 100] ms,
median 0 ms. Reports from 2026-12-09 to 2026-12-16. Those before 2026-12-16 read 0.95 (3,313 procs, 47 runs), the
later ones 1.02 (1,397 procs, 17 runs).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Warrior |      28 | 2,455 | 57,903 |
| Rogue   |      24 | 2,108 | 50,144 |
| Hunter  |       2 |   147 |  3,613 |

Reports: 1ZRw7NCKzc4fBnxF; 1aDTAnKBgHrM8ck7; 29VBKq4PwyTtnbMp; 3QKV2YJDMXhaN7Hv; 3rmLbAfRBzvaXyNT; 4dCWPVbtDLFGnfX1;
6H7PVXnzK9yd43Yb; 6a2AYNPjMvtQ8GxH; 89RY3taFH6CbTXN4; 8c93VvCwMrkjDTFy; 9tpDMrKPkfQGLFcn; AC91t6pYQWqVxPvd;
AxWXrcRPZFpdT2jn; BbWn83rKTM4qkXvg; DcGLCYwhQ6r4Ptm1; F2arLJX4vxQDyCMR; FVRx8AZQLmMGcqwg; GWmBJ3L9ADYMcvZp;
GxtP2YcDNgRZ8BLv; HLz4vT16hpNB2Gk3; HMwfxcB1bqzYQ9Fd; HR7zTb6QDqCxFfYg; J1pK6ZARvbmHXWak; JkbgaDmKcjdHhyfB;
JtpWNz71jxAMqhdD; MFnwx9q7hGjKXB36; MGfAn7jvXgTKDQPw; Mw9ghRfXF18rqjWN; NyhQbjxcJ3wkLm6C; QTLrWvzXaFxPDJy1;
RBF8f73btvK4mMkn; RQdN4brpk6L79KGt; TAk496yCNtQGYd28; VBQMFGy6JL2cm3hv; VHD8j1JYNzZymLMb; VZ4LpkFwHGd3nDzM;
Wqn42ZkHaMyJvGfj; XMbw82mFtBpRD6L3; Xt1zL9jgPm4aMhc6; bG1txknD2ZRjNXC6; cHBYQgMrGDVPk9F4; cdhpN4mB7X1g2Wka;
dnQrZtLDp2ByKhfx; dqPNKYWnyfJHga9h; g6Jk7qHhpFrGtCf3; hA2aBrzYxFHCWMqc; hqGgkfwYcQ7AXjvd; htWPL2qTYyagVcHz;
j13LtpKDHCcxWrAG; jAtaVryKJXgz2vc6; k1X9WRv3qJDwhTjY; mNznbvtW1RPL23rg; mdtTH3MWJCLarkfq; nVrXBJKTD9WdcAya;
pJZajCTPtgGLxH1k; qhLcQmHwtaTWk7Fx; r21jDBzhcA8XgyKk; rTQNyYFa4VcLBvjC; rpyXmzxqQ9tabN8W; tGxwDKXcd86hyHaM;
vqQHwzjLDGcK9xBJ; ybnRg9BPXGYh1DAp; yh3mgdxG9DWTzprH; zHPBJqQLgWnm8t91.

## Wyr'raendor, the Rotcleaver (278217)

- Proc: weapon proc 1306622 (Rotcleaver), which also hits the target's nearest ally
- Rate: 2 PPM, measured

13,624 procs on 117,964 rolling hits, 89 wearers, 116 runs: all hits 2.001 [1.975, 2.028], priced on 3.4 s before
71427 and 3.7 s from it. Measured: the one-hand white rate agrees, 89 wearers of four classes give it, and the interval
lies within 2% of the read. One-hand white 2.00 [1.89, 2.11], 2,084 procs on 18,063 lone units, 87 wearers. Specials
1.87 [1.38, 2.63], 24 procs on 222 lone units, 10 wearers. Direct: window [-10, 100] ms, median 0 ms. Without
paladins it reads 1.989 [1.957, 2.019] (8,627 procs, 53 wearers). Reports from 2026-12-09 to 2026-12-16. Those
before 71427 read 1.998 (10,563 procs, 96 runs), the later ones 2.013 (3,061 procs, 20 runs). Without paladins the two
read 1.982 and 2.022.

Rotcleaver hits two targets. The second hit lands within 50 ms of the first, so the two count as one proc.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Shaman  |      47 | 8,478 | 74,236 |
| Paladin |      36 | 4,997 | 42,543 |
| Warrior |       5 |   138 |  1,071 |
| Hunter  |       1 |    11 |    114 |

Reports: 1RDf9KgqmZp7jPVT; 1Tr8AwhfH6DK9Y7V; 2F6pvnjHcmf37yTX; 3PQ4AvCDXdfw2xpy; 4X3WkpcRvh6rZN1m; 62YQZtFrjmDqf7dR;
6CtkZmRrGa79dKJ1; 7AXtH49JTkyZr3B6; 7T8Kb4RPa6QFHmkX; 8RZQBrvwnDMAX1dP; 8dftKa9GWrvHR3Ty; 9DqxMNpj8KaXBF7V;
9vFdGaLZ2my6Kbjf; B1LctaY2mh7kgTPF; BJDj93gMAGHpqaQF; BnrDdQtaN4bp7LGj; C3nL2j4kK6cT8bQ7; CqtrJ96jgfAw1WbN;
CvKyzrh178MnTNaL; D7N6aMw14PmgWbyJ; DAFaNkhx6Rb1BHdw; DWYHyVqmhb7XvjtN; Dgb9VtPhHZ7j32B6; FCtwVk1YTmcfrhQp;
FHrJzL2NPkVgmbw9; FbpQgdnY9NB3P8Hw; Fmxdfn7QcPGX6LHM; GBy2RdvFxtpKLhwT; GZ3TMH41at7wCzDF; HNJb4j7Dg1nvzX8t;
HZLY1a96fxy38tPM; HfCbjgc7z63pkm1K; Hz7K3J9GbPhwMqmL; JfdVcPzRYgTQBav8; JtjFxmH37gRvpwAM; K2nYDPtr6XFMGd8w;
KQtwyrTYJRHzxF9M; KmzMDPpNt6QxJwbC; L3fh9Qb2xYZkNvmT; LbKhJr8AfpVtQNWa; LjZQJDBtaK713fN4; LzyC8d6rVmhXG91B;
MWRhK8GH1ynQP73a; MbQFXzDLTH8rcW7q; MbX9PnaVgBd1W4YL; Nfx3JWTgrvw4cHmq; NhAzd8acDm7rgYpv; P23JYGmVhajzqrXA;
PCjLa7mXprFKVWJN; PKG1QBXtmr6k2WgD; PTMVLwX6bgkZ9jJK; PZg78AmBNabc6CjJ; PaQKhtpmr1ARk84f; PbCY9dNMTAk6R41H;
Q8d32LGzfyR4kgHw; QMWJY8CtFwz9Vayp; QWykMtDZpxXTcK9R; QxLRgT3JMAKpkFrc; R8NcYdgJZxGTXPH4; RA29Vdrxzf7yNBat;
T2JcDQFqMmjprkXH; TMxwQknKXAbyRWgZ; TZrhzwPKmdQypb8v; TdDAVBt6c1Cwv3Pj; TgKxyBJnY68wFQt7; VGr1qAcaP46wb2BQ;
Vz9AMgKkaYThdG7W; WdZMv2ktDBPXQfnL; WrvXTCHVL3yGK1xA; WxvXmnFc4rqHACBh; X9cQktYhgrnbGJBy; XN2cpRVrbdJwkYKB;
XWmZRFH2NMK4aQ6Y; XbyQHgxdmzZpG4q3; YQZBF7MpW3PAa82K; YVA4xBXhrc2JMpka; a3pdKmq2tcrY9MGR; aVfHY8dtGFqjQZNg;
at6GY9mVXj7RMZhH; c8b7C9PmAKTBzXyN; cT7XtnwZrmvL9D8W; chV1N3trYHgbTqwD; dL2zHXfDh84QjxCV; dMGJqQmCVb8A4fka;
dcXHZkTzPRYh3FaN; dqvxmWkXfHgFPtyD; f9jZCyhYQgMLkav2; fj8qbFyKn4P3RhcW; gYXf1jmc4WLqzyHA; gmZ68yFKacnRzd2k;
h46jbpQVA7LfqrwD; hjJHKBbWx6GwMk7g; hnv6qAcZ4TXGw1d8; jKRD16XJB43Zz7C9; jTGWxZhNmCwVLz83; jtJVX9rcWn3GAb7w;
m4ZfLBkwJXtrd3Qb; pKDAmkXzZhfa6jLN; pwXQ9KmjqYADzGZ3; q4zVYtfbGCx81ncN; qa9cPjyQKFHLvwkm; r4waVDM89m1QvWtT;
rH3ZJYK6NQbCtL1D; rTfPWJdjZyH6FQBX; rgGXkcn9fTRK3LaP; rhamF4XvwCdKVAf7; t7r8FYa4c2Tvzdkb; tzXpRf3cxQYL2ab7;
wjf1LvM3KaAyBgD9; xBGcDN2CFQTbj9Ah; xgqZCnKNbRQ8kfP4; xhYLvbN8A1CnFft7; xyRmDMGpAZ6C9t23; y6jdGzX3Zx8WHa17;
y7zwF9TbN6MZ81xR.

## Eskhandar's Left Claw (18202)

- Count: §Count of the 2026-11-05 to 2026-12-19 reports
- Proc: weapon proc 22639 (Eskhandar's Rake)
- Rate: 2 PPM, measured

9,965 procs on 196,988 rolling hits, 129 wearers, 151 runs, in the main hand or the off hand: all hits 2.018 [1.972,
2.064]. The read sits just under 2.025, the edge between 2 and 2.05.

- Rate: all hits, which the lone Shank rate agrees with.
- Lone Shank: 1.996 [1.816, 2.175], 536 procs on 10,713 lone units, 75 wearers.
- One-hand white swings: none. Every wearer holds a weapon in each hand.
- Dual-wield white swings, which set no rate: 1.887 [1.825, 1.950], 5,397 procs on 114,086 lone units, 129 wearers.
- Hands: 152 runs in the off hand.
- Direct: window [-12, 100] ms, median 0 ms, 98th percentile 1 ms, 3,264 isolated hits.
- Paladins: left out of the rate.
- Duplicates: 28 runs logged in two reports count once.
- Swapped stretches: dropping them (32 active minutes, 1% of hits, in 4 runs) moved the read from 2.013 to 2.018. One of
  the 4 runs is dropped whole.
- Game build: 1.60.1.71346 in 89 reports, 71427 in 55 and 71542 in 6.

| Class   | Wearers | Procs |    Hits |  PPM |
| ------- | ------: | ----: | ------: | ---: |
| Rogue   |      75 | 6,444 | 129,705 | 1.98 |
| Warrior |      37 | 2,885 |  54,993 | 2.09 |
| Hunter  |      17 |   636 |  12,291 | 2.06 |

150 reports from 2026-12-09 to 2026-12-18. The 10 with the most procs, with their fights: jhk8bWRdfHLTMCQr 189-205,
207-261, 263-270, 272-284, 286-312, 314-353; XqCdpgKz973ABHym 1, 3-21, 23-51, 53-59, 61-62, 64-136; m9gRb8A2X6wVfrBP
12-73, 75-78; 4HazRMLTBPVbGd9Z 7-24, 26-43, 45-65; N98Tdz4AaD6B7PrC 3-24, 26-41, 45-47, 49-50, 52-58; RKFrhaVYP3Bv947D
131-166, 168-174, 176-182, 184-191; qF2r6Ldva9ZxNKjW 5-18; 8kAD9bvz4QnT6x3p 4-41, 43-49; DaqpxfZCXJQP19AM 2-25, 27-51,
53-68; ntbcHPTWMQF1p8x9 9-44, 46-47.

## Eskhandar's Right Claw (18203)

- Count: §Count of the 2026-11-05 to 2026-12-20 reports
- Proc: weapon proc 22640 (Eskhandar's Rage)
- Rate: 1.5 PPM, measured

3,327 procs on 87,468 rolling hits, 49 wearers, 60 runs, in the main hand: all hits 1.519 [1.467, 1.573].

- Rate: all hits, which the one-hand white and specials rates agree with. 49 wearers of three classes give it, and the
  interval lies within 4% of the read.
- One-hand white swings: 1.481 [1.377, 1.591], 628 procs on 16,931 lone units, 33 wearers.
- Specials: 1.536 [1.387, 1.728], 400 procs on 10,400 lone units, 48 wearers.
- Dual-wield white swings, which set no rate: 1.266 [0.957, 1.676], 111 procs on 3,500 lone units, 14 wearers.
- Landings that deal no damage: they roll it. Per lone unit, Sunder Armor landings read 0.96 of the one-hand white
  share (144 procs on 4,102), and Rend landings 0.84 (18 procs on 586).
- Direct: window [-20, 100] ms, median 0 ms, 98th percentile 0 ms, 841 isolated hits.
- Dates: the reports that start before 2026-12-16 00:00 UTC read 1.522 [1.461, 1.580], 2,963 procs, 36 wearers. Those
  after it read 1.494 [1.360, 1.605], 364 procs, 13 wearers.
- Duplicates: 23 runs logged in two reports count once.
- Swapped stretches: dropping them (23 active minutes, 1% of hits, in 3 runs) moved the read from 1.500 to 1.519.
- Game build: 1.60.1.71346 in 32 reports, 71427 in 24 and 71542 in 4.

| Class   | Wearers | Procs |   Hits |  PPM |
| ------- | ------: | ----: | -----: | ---: |
| Warrior |      39 | 2,846 | 73,787 | 1.54 |
| Rogue   |       6 |   325 |  8,994 | 1.44 |
| Hunter  |       4 |   156 |  4,688 | 1.33 |

60 reports from 2026-12-10 to 2026-12-19. The 10 with the most procs, with their fights: p36a2grdDjRhczTK 1-28, 30-36;
9czTW6Ytq34M8hVn 3-27, 29-32, 34-45; n4X8dBvRjWrAFQwc 6-47, 50-62, 64-72, 74; LvZWM34zBDfJtCFQ 6-42; BfXhHkLxaPJdVq9Z
6-30, 32-54; 1x7qZy46dD38TwQX 1-18; 4GJfd91nzWgZRHY7 1-19; nqxZ4abw8vYJd71R 6, 8-50; jvDrhRpCAW29qKft 40-55;
kmVPH2b9phKN3JX1 8-43, 45.

## Yjn'raathma, Sword of the Still Wind (278224)

- Proc: weapon proc 1306933, a missile (30 yd/s)
- Rate: 2 PPM, observed

5,940 procs on 68,868 rolling hits, 25 wearers, 31 runs: all hits 1.990 [1.929, 2.045]. Observed: its travel window
passes 400 ms, so no lone-unit rate checks it. The specials rate overlaps it on that window, and 25 wearers of three
classes give it with an interval within 4% of the read.
Specials 2.17 [1.87, 2.49], 116 procs on 1,235 lone units, 17 wearers. One-hand white 1.57 [1.49, 1.60] (under 5
wearers: the interval is about the per-wearer range), 23 procs on 339 lone units, 2 wearers. Dual-wield white 1.42
[1.04, 1.80], 36 procs on 586 lone units, 21 wearers. Travel: the proc lands a median 128 ms after its hit, 98th
percentile 617 ms. Window [-20, 627] ms, read at 1,000 ms isolation. Reports from 2026-12-09 to 2026-12-16. Those
before 2026-12-16 read 2.02 (4,076 procs, 19 runs), the later ones 1.94 (1,864 procs, 12 runs).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Rogue   |      13 | 3,702 | 41,747 |
| Warrior |      10 | 2,034 | 24,316 |
| Hunter  |       2 |   204 |  2,805 |

Reports: 36YcTDpMjQrvbBy4; 4dCWPVbtDLFGnfX1; 6yNB17dTjGHZ24hV; 86rhfTNnBgFGRJdv; BZvCn2pQt4wPFV8x; BxgdD2ytjHpzRYqc;
DjhJNzVxMWPaXvFm; FvwDrLjpAbRhKkW1; G3zXZY1p2H8TF4Lq; J43GvTDj2bxpkAFz; LVn1CpzAJcBZqGwj; MqXaVdkc3BL9wvnf;
N6GrHCvnqBQ4PKfW; PnzBbcYa2Wpj47NR; RJzQWtFX8yCr6vTG; WTYCV43vLQ2NbDAk; YBKvxW7Z3pmnJaCL; Z4AQ12Gh8RaygfqM;
cJ1gAH7ByhTK9nDt; dG8F3BvyLCjkq6xK; gRFKXQbqcBCWtkNJ; gfQT6w97yadvLNzZ; gtBqLfDbhH7jNn6x; mKpcyhVvTRwBAxXD;
p8DN93YVLxAfzrKv; qF2r6Ldva9ZxNKjW; qkD3vy1mpgnRYbPt; vAPtX9yZ2canT7QW; wh2Akb4ayPgFrnQR; x2FG6bAHnm4dQP7M;
ymdwhV4ZQH6XckzA.

## Secare'alas, Edge of Shattering Skies (278461)

- Proc: weapon proc 1307696 (Skyshatter)
- Rate: 2.9 PPM, measured

3,331 procs on 42,863 rolling hits, 20 wearers, 20 runs: all hits 2.914 [2.822, 3.007]. Measured: both lone-unit
rates agree, 20 wearers of two classes give it, and the interval lies within 4% of the read. One-hand white 3.13
[2.25, 3.58], 168 procs on 2,015 lone units, 5 wearers. Specials 2.70 [2.12, 3.25], 213 procs on 2,957 lone units, 10
wearers. Dual-wield white 2.93 [2.68, 3.16], 676 procs on 8,653 lone units, 15 wearers. Direct: window [-10, 100] ms,
median 0 ms. 11 runs hold it in the main hand and 9 in the off hand. Reports from 2026-12-09 to 2026-12-16. Those
before 2026-12-16 read 2.90 (3,124 procs, 16 runs), the later ones 3.14 (207 procs, 4 runs).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Rogue   |      15 | 2,732 | 34,830 |
| Warrior |       5 |   599 |  8,033 |

Reports: 2RWmArPbxVfNBYtz; 2yanHZdDhTFkr4Mf; 4Dt1CKhjXJYTA7pm; 4dCWPVbtDLFGnfX1; 6k73Fja9ARJBvhwQ; 7NJ3wZcxzrVdFmg9;
C7fMkvLXWnZN3QTa; CcYQBHm3xTjPrRbk; M1gJNvdYkX9nC64Z; MKv2dDzb96Qa1gyL; TcRzCgyt6q1HbPr4; VJWdXpAfBxhF1zQN;
YJ8xpXf9vhWPNyab; jdNPpHmXG8QnkaBz; kjP4gfLp2QdxFZwT; r6KTLdhcAPHMYGaw; rB47jqTNwFLdfA8V; wN92GQBH6Vdk8ZTn;
x2FG6bAHnm4dQP7M; xYCZ1XkLp2qPcj3W.

## Hexcalibur (278661)

- Proc: weapon proc 1308843, a buff on the wearer
- Rate: 2.1 PPM, measured

6,890 procs on 60,074 rolling hits, 38 wearers, 45 runs: all hits 2.090 [2.021, 2.169], priced on 3.2 s before 71427
and 3.4 s from it. Measured on paladins alone, since no other class is seen wielding it. The one-hand white rate
agrees, and the interval lies within 4% of the read. One-hand white 2.03 [1.74, 2.36], 213 procs on 1,911 lone units,
36 wearers. Direct: window [-20, 100] ms, median 0 ms. Reports from 2026-12-09 to 2026-12-16. Those before 71427 read
1.960 (3,351 procs, 25 runs), the later ones 2.229 (3,539 procs, 20 runs).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Paladin |      38 | 6,890 | 60,074 |

Reports: 3nV8LKmHMNrCAwPh; 4WHDZgb8vyk9p6mP; 68WtnTKJMdjNqpHA; 6gCFjYJ7K1xZw8hn; 8gRhdyGZYHKfLVBC; 8hgwRnYmzv3PLba9;
92Pmy1J7Qa6fdjvR; AFLkpaPy9J8QrXcw; AVTZgwy1GdkJqWP3; CNmdtLGBz9MjPyHc; ChdGqaF9XDWBxRmH; Hft2DPyCQvJBYkp9;
HhMzpGRmBF9wvr1k; KnzwRBGQjFAPZahg; L3HY2c4bzBtWpjVv; PpdnMLWGx18CqtjB; PtzTjYrwagmGqQh3; Q63JPrHjnmqaRbYc;
QHRfZFwK2xjq6GyD; Qam7zwDjpNh82xWZ; RCGyHxb7ZTXarBgV; TPpJ9mrMcHGzb4Qj; V6yWG2PJXFjtfN1v; Vz9AMgKkaYThdG7W;
VzYcqmvABdWJf43k; YnFwDMAaqPBJZhrX; ZC1LYnmqVv9MPKNA; ZdTAmcKBayvQ2Yw7; Ztc284mYaHJ1fypG; b1WxfVPN3GHDhm6Y;
dXnrcMRmAfCV7J8w; gNqBbMCJXpxd2z36; hxVKWr2Cnmk9DYj6; k2xQJaDR4FYrvbZK; mjwzXrHZ8NGBQ1Kg; np9Ja1mDd3rj6NKc;
pzq1raFVAcQ8yTvN; qK7VN1Fb3gcPC9DZ; rKbzcpZgYV2P3FvA; rPGHQb6wDpz7g2cv; xDkX16NLTnBpgMVH; xq1Fm9fPzphAK4g8;
yMjkGQBY1aKr4ngw; zJygh2fZ7TpAP63b; zWnbvFN9tA7BgZLC.

## Dreampiercer (278202)

- Proc: weapon proc 16908 (Dispel Magic)
- Rate: none

No Dispel Magic event of its wearers is a landed hit. The counted wearers' damage events read 215 times as a miss, 25
as immune and 4 as another kind, beside 31 dispel events. Counted on those events it reads 0.119 [0.097, 0.146] on 36
wearers who are not feral druids (183 procs on 30,738 hits). Without paladins it reads 0.09 [0.04, 0.14] (35 procs, 8
wearers). Feral druids' 130 runs log 339 misses, 22 immunes, 2 events of another kind and 66 dispels. Both reads are
far under every other weapon of these raids. That fits logs that hold only the procs that missed or removed a buff, so
they give no rate.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Paladin |      29 |   148 | 24,243 |
| Warrior |       7 |    35 |  6,495 |

Reports: 1FykYfPtRpAjLNwH; 1pj2HF87TfzQBayc; 2xzbFCWnc9pN4aZ6; 2z1xbFgaBNJMmq6G; 3zPfYr4CaK1cRjhF; 4NYqJ7LRjAKcm2yk;
6dzxnVX8bFaqhjGZ; 6rzDFxhRfCY4y7Gt; 6tvaVNxw1QYfTAdk; 7YXRAkDhHfGtprZQ; 8q3Z2w4rvRDWc6Hx; 9Y2kvG3pWzbx1C6H;
CBPQjxNfVWHTh7nD; CWdQt7DJfYzAmv2a; D1Rb3LYWzK6Z9prV; Dgb9VtPhHZ7j32B6; GZ3TMH41at7wCzDF; HT3XFCmtPjnxp7yZ;
HYKPQ3R67nzTFg8C; J6zGgAwBq7MxPV4Y; JQX3fV94qanBKkFN; LX2TPVMnKjCBcYtR; McmTGLWg6ZhRBdjx; NKbFLRaAhtVQjp3W;
Nfx3JWTgrvw4cHmq; P3TXpyCgRLWJZq68; PbCY9dNMTAk6R41H; TAvVHaPhgXbmZdGD; V9JcQwzrY7fMdTXt; YL1QhPdBJagnAxZT;
YXTy8qQfBcv1NMzW; abB74g23MD9NFhkW; bP2JYjWpkXBdHG4h; bX3PQMDZNAqc72ap; jB4cWbfn9L6wMdha; jQ7H1tgZX9PdRD2q;
kpNFKw6h4yZGWTRC; nQ79aP2zfTtq8cMY; ndcVkMGwmARy37TD; ptwBX79vrD13mPf8; q186nNbrhFTQvcpZ; qFwn1Zmc9d76jTRH;
qgmb6FX8ZArdp1PK; vbD4yPLxNXnQM3Vk; y63KT2NRbJqYFtD7.

## Count of the 2026-11-05 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3003), every report on disk whose gear snapshots show
  a wearer of Eskhandar's Left Claw; 150 reports for it, 6,874 for the whole count
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them; each section gives its reports' builds. The reports are other players', so the hotfix each player ran is
  not recorded
- Date: 2026-12-09 to 2026-12-18
- Pull request: #1720

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports, run on Eskhandar's Left Claw, with its lone Shank
check.

## Count of the 2026-11-05 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3003, 3005 and 3006), every report on disk whose gear
  snapshots show a wearer of Eskhandar's Right Claw; 60 reports for it
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports
  dates them; §Eskhandar's Right Claw (18203) gives its reports' builds. The reports are other players', so the hotfix
  each player ran is not recorded
- Date: 2026-12-10 to 2026-12-19
- Pull request: not yet opened

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-20 reports, run on Eskhandar's Right Claw.
