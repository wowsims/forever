# EV-0293: Proc rates of the raid weapons of build 71346

- Claim: each weapon below procs at the rate its section gives, priced on each landed hit's weapon base speed. A rate
  is measured where 5 or more wearers of more than one class give it, a lone-unit rate agrees and its 95% interval is
  within 10% of it either side, except in a section that names a later count, which takes that count's test. Every
  other rate is observed. Dreampiercer's logs give no rate.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the reports each section lists. Each
  count takes the stream of every wearer of its weapon in the report index on 2026-12-11 17:49 UTC.
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-11
- Pull request: #1536
- Later count: Hexcalibur, §Count of the 2026-11-24 to 2026-12-14 reports
- Later count: Eskhandar's Right Claw, §Count of the 2026-12-11 to 2026-12-14 reports

## Method

1. Run EV-0136 §Method as the sweep analyzer runs it (`analyze.py` version 21), with the two changes below.
2. Count a proc that kills its target with the hit that rolled it. Version 21 leaves it out with that hit.
3. Count paladins. On Wyr'raendor, the Rotcleaver and Abysswalker Greathammer, the only weapons paladins share with
   other classes, their chance per hit reads within 3% of the others'.
4. Leave out feral druids' swings, which roll on the paw's speed.

The scripts and results are in `requests/forever-raid-ppm-census-1211` in the log parser's folder.

## Vis'kag the Bloodletter (17075)

- Proc: weapon proc 1305394 (Fatal Wound)
- Rate: 0.95 PPM, measured

2,948 procs on 71,767 rolling hits, 33 wearers, 43 runs: all hits 0.94 [0.90, 0.99]. Measured: two lone-unit rates
agree, 33 wearers of three classes. One-hand white 0.83 [0.78, 1.24] (under 5 wearers: the interval is about the
per-wearer range), 60 procs on 1,659 lone units, 3 wearers. Dual-wield white 0.77 [0.67, 0.86], 511 procs on 15,205 lone
units, 30 wearers. Specials 1.01 [0.90, 1.11], 383 procs on 8,710 lone units, 28 wearers. Direct: window [-10, 100] ms,
median 0 ms. Reports from 2026-12-09 to 2026-12-11.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Warrior |      17 | 1,708 | 40,278 |
| Rogue   |      14 | 1,093 | 27,876 |
| Hunter  |       2 |   147 |  3,613 |

Reports: 1aDTAnKBgHrM8ck7; 3QKV2YJDMXhaN7Hv; 3rmLbAfRBzvaXyNT; 6H7PVXnzK9yd43Yb; 6a2AYNPjMvtQ8GxH; 89RY3taFH6CbTXN4;
8c93VvCwMrkjDTFy; 9tpDMrKPkfQGLFcn; AC91t6pYQWqVxPvd; AxWXrcRPZFpdT2jn; DcGLCYwhQ6r4Ptm1; F2arLJX4vxQDyCMR;
FVRx8AZQLmMGcqwg; GWmBJ3L9ADYMcvZp; GxtP2YcDNgRZ8BLv; HLz4vT16hpNB2Gk3; HMwfxcB1bqzYQ9Fd; HR7zTb6QDqCxFfYg;
J1pK6ZARvbmHXWak; JtpWNz71jxAMqhdD; MGfAn7jvXgTKDQPw; Mw9ghRfXF18rqjWN; TAk496yCNtQGYd28; VBQMFGy6JL2cm3hv;
Wqn42ZkHaMyJvGfj; Xt1zL9jgPm4aMhc6; cHBYQgMrGDVPk9F4; cdhpN4mB7X1g2Wka; g6Jk7qHhpFrGtCf3; hA2aBrzYxFHCWMqc;
hqGgkfwYcQ7AXjvd; j13LtpKDHCcxWrAG; jAtaVryKJXgz2vc6; mNznbvtW1RPL23rg; mdtTH3MWJCLarkfq; nVrXBJKTD9WdcAya;
qhLcQmHwtaTWk7Fx; r21jDBzhcA8XgyKk; rTQNyYFa4VcLBvjC; tGxwDKXcd86hyHaM; vqQHwzjLDGcK9xBJ; yh3mgdxG9DWTzprH;
zHPBJqQLgWnm8t91.

## Wyr'raendor, the Rotcleaver (278217)

- Proc: weapon proc 1306622 (Rotcleaver), which also hits the target's nearest ally
- Rate: 2 PPM, measured

9,570 procs on 84,401 rolling hits, 69 wearers, 96 runs: all hits 2.00 [1.97, 2.03]. Measured: the lone-unit rate
agrees, 69 wearers of four classes. One-hand white 2.02 [1.88, 2.15], 1,498 procs on 13,089 lone units, 67 wearers.
Specials 2.21 [1.26, 3.17], 12 procs on 96 lone units, 7 wearers. Direct: window [-10, 100] ms, median 0 ms. Reports
from 2026-12-09 to 2026-12-11.

Rotcleaver hits two targets: 13,730 damage events make 9,570 procs, as the second hit lands within 50 ms of the first.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Shaman  |      39 | 5,988 | 53,306 |
| Paladin |      26 | 3,527 | 30,641 |
| Warrior |       3 |    44 |    340 |
| Hunter  |       1 |    11 |    114 |

Reports: 1RDf9KgqmZp7jPVT; 1Tr8AwhfH6DK9Y7V; 2F6pvnjHcmf37yTX; 4X3WkpcRvh6rZN1m; 62YQZtFrjmDqf7dR; 6CtkZmRrGa79dKJ1;
7AXtH49JTkyZr3B6; 7T8Kb4RPa6QFHmkX; 8RZQBrvwnDMAX1dP; 8dftKa9GWrvHR3Ty; 9DqxMNpj8KaXBF7V; 9vFdGaLZ2my6Kbjf;
A4tZP6MLWfxDqCBT; BnrDdQtaN4bp7LGj; CqtrJ96jgfAw1WbN; CvKyzrh178MnTNaL; D7N6aMw14PmgWbyJ; DAFaNkhx6Rb1BHdw;
DWYHyVqmhb7XvjtN; Dgb9VtPhHZ7j32B6; FCtwVk1YTmcfrhQp; FHrJzL2NPkVgmbw9; FbpQgdnY9NB3P8Hw; Fmxdfn7QcPGX6LHM;
GBy2RdvFxtpKLhwT; GZ3TMH41at7wCzDF; HNJb4j7Dg1nvzX8t; HfCbjgc7z63pkm1K; Hz7K3J9GbPhwMqmL; JfdVcPzRYgTQBav8;
JtjFxmH37gRvpwAM; K2nYDPtr6XFMGd8w; KQtwyrTYJRHzxF9M; KmzMDPpNt6QxJwbC; L3fh9Qb2xYZkNvmT; LbKhJr8AfpVtQNWa;
LjZQJDBtaK713fN4; LzyC8d6rVmhXG91B; MWRhK8GH1ynQP73a; MbQFXzDLTH8rcW7q; Nfx3JWTgrvw4cHmq; NhAzd8acDm7rgYpv;
P23JYGmVhajzqrXA; PCjLa7mXprFKVWJN; PKG1QBXtmr6k2WgD; PTMVLwX6bgkZ9jJK; PaQKhtpmr1ARk84f; PbCY9dNMTAk6R41H;
Q8d32LGzfyR4kgHw; QMWJY8CtFwz9Vayp; QWykMtDZpxXTcK9R; R8NcYdgJZxGTXPH4; RA29Vdrxzf7yNBat; TMxwQknKXAbyRWgZ;
TZrhzwPKmdQypb8v; TdDAVBt6c1Cwv3Pj; TgKxyBJnY68wFQt7; VGr1qAcaP46wb2BQ; WdZMv2ktDBPXQfnL; WrvXTCHVL3yGK1xA;
WxvXmnFc4rqHACBh; XWmZRFH2NMK4aQ6Y; YQZBF7MpW3PAa82K; YVA4xBXhrc2JMpka; Yxm3PMyTz8dJWvZh; a3pdKmq2tcrY9MGR;
at6GY9mVXj7RMZhH; c8b7C9PmAKTBzXyN; cT7XtnwZrmvL9D8W; chV1N3trYHgbTqwD; dL2zHXfDh84QjxCV; dMGJqQmCVb8A4fka;
dqvxmWkXfHgFPtyD; f9jZCyhYQgMLkav2; fj8qbFyKn4P3RhcW; gYXf1jmc4WLqzyHA; gmZ68yFKacnRzd2k; h46jbpQVA7LfqrwD;
hjJHKBbWx6GwMk7g; jKRD16XJB43Zz7C9; jTGWxZhNmCwVLz83; jtJVX9rcWn3GAb7w; m4ZfLBkwJXtrd3Qb; pKDAmkXzZhfa6jLN;
q4zVYtfbGCx81ncN; r4waVDM89m1QvWtT; rH3ZJYK6NQbCtL1D; rgGXkcn9fTRK3LaP; rhamF4XvwCdKVAf7; t7r8FYa4c2Tvzdkb;
tzXpRf3cxQYL2ab7; wjf1LvM3KaAyBgD9; xgqZCnKNbRQ8kfP4; xhYLvbN8A1CnFft7; xyRmDMGpAZ6C9t23; y7zwF9TbN6MZ81xR.

## Eskhandar's Left Claw (18202)

- Proc: weapon proc 22639 (Eskhandar's Rake)
- Rate: 2.1 PPM, observed

4,076 procs on 78,078 rolling hits, 52 wearers, 68 runs: all hits 2.08 [2.01, 2.16]. Observed: every wearer holds it in
the off hand, so no one-hand or specials rate checks it. The dual-wield white rate reads low by its hand labels.
Dual-wield white 1.92 [1.83, 2.02], 2,197 procs on 45,588 lone units, 52 wearers. Direct: window [-11, 100] ms, median 0
ms. Reports from 2026-12-09 to 2026-12-11.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Rogue   |      28 | 2,297 | 45,370 |
| Warrior |      15 | 1,372 | 24,593 |
| Hunter  |       9 |   407 |  8,115 |

Reports: 2AMad7F9zJrh6TV1; 2whxZ6WbLy1DaA9t; 2ynvNqLPp9BDMgVb; 36YcTDpMjQrvbBy4; 3Cw6b2fLzNZHqrDR; 3TmBYd9WfFzgXRD6;
3YTM9RnLjJCgXthB; 4DmfxaACqpnMTR7d; 7AXtH49JTkyZr3B6; 7YC26kmjDHpzygn8; 7YKmX8Q6qnL1d93Z; 8kAD9bvz4QnT6x3p;
AmtfGKWDBPNXavx7; BNH7tgLw9bv3xXAK; CFV23aWMRrxPX86z; CNPvaLn8Y49hV7MG; CZF47KRafdzDWTV1; D9NtLr6MfkHw7cPx;
JAyMagdVT8FDvm6f; Jc28rQDgzdZAWkxy; Jx4TtZ1Lfa7VjXDw; KTPW6BxQm8JMVCqZ; L6rpVbD78vJXNB1Q; LJVM1wpCQamzd7jA;
Lf2dHYWp4km3GR1J; LzWhdjHqkBamPR38; N98Tdz4AaD6B7PrC; PGDZrfm3XQbkNjcH; Q7FgWfw6KkjzMbd1; QGxnNPpWYM3t7DcR;
QRWGh6YH2wgp9vjc; Rf9HJA7MX6mxgajy; T2jNKpAPWZQMYmb1; TdDAVBt6c1Cwv3Pj; WHCVva4kAGq6z9XN; X3gWjNRbzxBtYwJF;
X67mywPJ3r9ZTFaD; XN1WMvKxytBgRHpG; Xnf9PkrFyM4K7Vbv; XrANH2k3xCgVzdZW; YRQyaAZMNw4Tz9Jv; Z1QnLkj97RD8wdCm;
aZHMdbKvj2f9XyQc; abB74g23MD9NFhkW; bJKzN2AmTfLBd1X7; bga6zLJkKAP3mGqp; bjTq62YpdBf7JAxn; bndrAYFpVJa78gcX;
dFk3JgazTqcNPfrH; dN7Qqk6C8GFhHTYB; djg6MCnxVcrmz4y7; gVLrZnX4ty7wm3HJ; jT9dMDzcKFX3mVRq; jTbB8thdWf3mPQR6;
mZfKBpqb6QjcAwk8; mzyW91jakHt3wXfV; nN2xGva1RWHrgVyp; nYM6HZpWrLQq9zKT; ntbcHPTWMQF1p8x9; pRYDcwNByH4vXh3T;
qF2r6Ldva9ZxNKjW; qdQP4KvTFnyg67DY; rPwYhLWqvmt8BacM; raTfLZkJ7KWC1H8A; rqDR3wM2cQhVk4Gm; w6QkN7LRFJCG3c8y;
x2DkFG3b6aQwnZtM; xPzyNFp23L97cGrt.

## Eskhandar's Right Claw (18203)

- Count: §Count of the 2026-12-11 to 2026-12-14 reports
- Proc: weapon proc 22640 (Eskhandar's Rage)
- Rate: 1.5 PPM, measured

569 procs on 15,284 rolling hits, 6 wearers, 9 runs: all hits 1.49 [1.35, 1.63]. Measured: 6 wearers of two classes, the
one-hand white and specials rates agree, and the interval lies within 9.7% of the read. The per-hit interval is
[1.37, 1.61] and the wearers' bootstrap is [1.35, 1.63]. The wearers' own rates read from 0.93 to 1.83. One-hand white
1.51 [1.22, 1.97] (under 5 wearers: the interval is about the per-wearer range), 77 procs on 2,040 lone units, 4
wearers. Dual-wield white 1.37 no interval, 32 procs on 936 lone units, 2 wearers. Specials 1.33 [1.25, 1.58], 82 procs
on 2,466 lone units, 6 wearers. Sunder Armor and Rend casts 1.52 no interval, 32 procs on 840 lone casts, 4 wearers. The
off hand's 812 lone white hits logged no proc.
Direct: window [-20, 100] ms, median 0 ms, 6 procs outside it. Reports from 2026-12-11 to 2026-12-14.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Warrior |       4 |   406 | 10,631 |
| Rogue   |       2 |   163 |  4,653 |

The count takes the boss fights and the 114 other fights that lie between two boss fights with the claw on. Two other
ways to pick the fights read the same rate:

- Boss fights alone: 433 procs on 11,366 hits, 1.52 [1.38, 1.73].
- With every other fight that logs the buff as well: 657 procs on 17,240 hits, 1.52 [1.41, 1.68]. A fight picked for
  its procs reads high, so this one does not set the rate.

Reports: 9czTW6Ytq34M8hVn; DnpyCNzB3jxmQK7d; MD3XkchBpwRLjgv1; pgZm4RbCjtc7rdw3; qCXvZjFaBVPR4M2T; r8w3cJzR7DtKjhkb;
vh3MmZz6PDfwNBWt; wt9qaXZhYKGBkpWT; y6rNfZCYahAVpBPG.

## Yjn'raathma, Sword of the Still Wind (278224)

- Proc: weapon proc 1306933, a missile (30 yd/s)
- Rate: 2.05 PPM, observed

2,316 procs on 26,244 rolling hits, 5 wearers, 11 runs: all hits 2.04 [1.96, 2.10]. Observed: its travel window passes
400 ms, so no lone-unit rate checks it. One-hand white 1.61 no interval, 17 procs on 244 lone units, 1 wearer.
Dual-wield white 0.96 [0.42, 2.77] (under 5 wearers: the interval is about the per-wearer range), 4 procs on 96 lone
units, 4 wearers. Specials 2.19 [0.00, 2.56] (under 5 wearers: the interval is about the per-wearer range), 39 procs on
410 lone units, 3 wearers. Travel: the proc lands a median 136 ms after its hit, 98th percentile 622 ms. Window [-20,
632] ms. Reports from 2026-12-09 to 2026-12-11.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Rogue   |       3 | 1,566 | 17,454 |
| Warrior |       2 |   750 |  8,790 |

Reports: 36YcTDpMjQrvbBy4; 86rhfTNnBgFGRJdv; G3zXZY1p2H8TF4Lq; LVn1CpzAJcBZqGwj; N6GrHCvnqBQ4PKfW; PnzBbcYa2Wpj47NR;
RJzQWtFX8yCr6vTG; p8DN93YVLxAfzrKv; qF2r6Ldva9ZxNKjW; wh2Akb4ayPgFrnQR; ymdwhV4ZQH6XckzA.

## Secare'alas, Edge of Shattering Skies (278461)

- Proc: weapon proc 1307696 (Skyshatter)
- Rate: 3.1 PPM, observed

171 procs on 2,079 rolling hits, 1 wearer, 1 run: all hits 3.08 with no interval (one wearer). Observed: one wearer. No
lone-unit rate applies. Reports of 2026-12-09.

| Class | Wearers | Procs |  Hits |
| ----- | ------: | ----: | ----: |
| Rogue |       1 |   171 | 2,079 |

Reports: r6KTLdhcAPHMYGaw.

## Hexcalibur (278661)

- Count: §Count of the 2026-11-24 to 2026-12-14 reports
- Proc: weapon proc 1308843, a buff on the wearer
- Rate: 2 PPM, measured

30,485 procs on 283,249 rolling hits, 192 wearers, 362 runs: all hits 2.018 [1.991, 2.045]. Measured on paladins alone,
since no other class is seen wielding it (owner ruling, 2026-12-14). Both lone-unit rates agree, and the interval lies
within 1.4% of the read. One-hand white 1.953 [1.832, 2.082], 968 procs on 9,294 lone units, 179 wearers. Specials,
which are Holy Strike, 2.001 [1.922, 2.082], 1,697 procs on 15,905 lone units, 188 wearers. Direct: window [-20, 100]
ms, median 0 ms, 98th percentile 0 ms, 939 isolated hits. Dropping the swapped stretches (143 active minutes, 2.7% of
hits, in 14 runs) moved the read from 1.963 to 2.018. Each of those stretches had 17 to 218 procs due and logged none.
Procs from 2026-12-10 to 2026-12-14.

| Class   | Wearers |  Procs |    Hits |
| ------- | ------: | -----: | ------: |
| Paladin |     192 | 30,485 | 283,249 |

Reports, the 10 of 358 with the most procs: ZQmYjA7DzrFBMnNR; 2NTMXW1mrvtHc9Kx; rPGHQb6wDpz7g2cv; 9tFybAvMTP468qzV;
k18QnRYMd7ztB4FP; L4f7HwqCAF3TKzrd; NYRTznjhXg1trxyG; 2pmdDF9kRNLAZfBG; pNjMBTJw9vnFxQPc; rKbzcpZgYV2P3FvA.

## Dreampiercer (278202)

- Proc: weapon proc 16908 (Dispel Magic)
- Rate: none

No Dispel Magic event of its druid wearers is a landed hit. Of their damage events 371 read as a miss, 25 as immune and
2 as another kind, beside 68 dispel events. Counted on those events it reads 0.12 PPM [0.10, 0.16] on 30 wearers who are
not feral druids (164 procs on 26,569 hits). On feral druids' paw swings it reads 0.06 to 0.09. Both are far under every
other weapon of these raids. That fits logs that hold only the procs that missed or removed a buff, so they give no
rate.

Reports: 1FykYfPtRpAjLNwH; 1pj2HF87TfzQBayc; 2z1xbFgaBNJMmq6G; 3zPfYr4CaK1cRjhF; 4NYqJ7LRjAKcm2yk; 6dzxnVX8bFaqhjGZ;
6rzDFxhRfCY4y7Gt; 6tvaVNxw1QYfTAdk; 9Y2kvG3pWzbx1C6H; CBPQjxNfVWHTh7nD; CWdQt7DJfYzAmv2a; Dgb9VtPhHZ7j32B6;
GZ3TMH41at7wCzDF; HT3XFCmtPjnxp7yZ; HYKPQ3R67nzTFg8C; J6zGgAwBq7MxPV4Y; JQX3fV94qanBKkFN; LX2TPVMnKjCBcYtR;
McmTGLWg6ZhRBdjx; NKbFLRaAhtVQjp3W; Nfx3JWTgrvw4cHmq; P3TXpyCgRLWJZq68; PbCY9dNMTAk6R41H; TAvVHaPhgXbmZdGD;
V9JcQwzrY7fMdTXt; YXTy8qQfBcv1NMzW; abB74g23MD9NFhkW; bP2JYjWpkXBdHG4h; bX3PQMDZNAqc72ap; jQ7H1tgZX9PdRD2q;
kpNFKw6h4yZGWTRC; nQ79aP2zfTtq8cMY; ndcVkMGwmARy37TD; ptwBX79vrD13mPf8; q186nNbrhFTQvcpZ; qFwn1Zmc9d76jTRH;
qgmb6FX8ZArdp1PK; vbD4yPLxNXnQM3Vk; y63KT2NRbJqYFtD7.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), every report from 2026-11-24 01:00 UTC on that shows a wearer of
  Hexcalibur; 358 reports in all, and Hexcalibur's section lists the 10 with the most procs
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC; the hotfix each player ran is not
  recorded
- Date: 2026-12-10 to 2026-12-14
- Pull request: #1573

Run EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports on Hexcalibur.

## Count of the 2026-12-11 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the reports Eskhandar's Right Claw's section lists. They are the
  reports found to show a wearer of the claw and the other reports of those six wearers, found by character
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC until they listed 1.60.1.71427 on
  2026-12-14 18:41 UTC. Report MD3XkchBpwRLjgv1 began ten minutes after that, and which build it ran is not recorded.
  The hotfix each player ran is not recorded
- Date: 2026-12-11 to 2026-12-14
- Pull request: #1590

Run EV-0136 §Method with these changes:

- Take a boss fight only if the wearer's gear for it lists the claw in the main hand. The reports list gear for boss
  fights alone.
- Take another fight only if the boss fights before and after it both list the claw. Leave it out if only one does, or
  if no boss fight lies on one side.
- Count a Sunder Armor or Rend cast as a hit. Neither logs damage, and each landing rolls the main-hand weapon once
  (EV-0155). A cast logs whether or not it lands. So give each cast the landed share of the run's own abilities.
- If a dual wielder's white hits form two clusters by damage before armor, label the higher one the main hand. If they
  form one cluster, give the main hand the weapon speeds' share of the landed white hits.
- Leave out Mutilate's off-hand hit.
- If two reports log one fight, count it once, from the report with the more procs.
- A lone unit is a hit or cast with no other hit or cast of the wearer within 150 ms. Credit it a proc logged from 20 ms
  before it to 100 ms after it.
- Take the bootstrap interval from every one of the 46,656 ways to draw six whole wearers from the six.

The test for a measured rate is the header's.
