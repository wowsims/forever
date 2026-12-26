# EV-0341: Proc rate of the Rotmender's Raiment 5-piece

- Claim: The Rotmender's Raiment 5-piece bonus (1321587, Rotmending 1321586) procs at 1.6 per minute on each cast of a
  healing spell, priced on the spell's cast time in the game files, at least 1.5 s, and on each heal bolt of Penance as
  it lands, priced on 1.5 s.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), the 159 reports under Reports, every fight with
  five pieces worn. 143 of them hold a cast the fit counts. Penance rests on the 72 reports §Penance lists
- Game build: 1.60.1.70790 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  and §Count of the 2026-11-05 to 2026-12-24 reports date them. The reports are other players', so the hotfix each
  player ran is not recorded
- Date: 2026-11-05 to 2026-12-23
- Pull request: #1821, and #1822 for Penance

The game files give 1321587 a 2 s cooldown and no rate. Rotmending heals 40 every 3 s for 15 s.

## Method

1. Take up to 50 priests, 35 druids, 30 shamans, 30 paladins, 10 mages and 5 warlocks from the report index, the players
   with the most fights in the bonus first. Take one run a player.
2. Count as a roll a cast of a single-target healing spell with no other healing cast of the wearer within 300 ms. Leave
   out a cast under 2 s after the last proc.
3. Leave out Penance, Swiftmend, Lay on Hands, the area heals, leeches, bandages, food, potions and healthstones.
4. Count as a proc an apply or refresh of 1321586, from 30 ms before the cast to 150 ms after it.
5. Price each cast on the spell's cast time in the game files, at least 1.5 s.
6. Fit the rate as the procs over the sum of that time over 60. Bootstrap the interval over wearers with 2,000 draws.

The game files' cast time leaves out haste and talents. The logged cast time, from begincast to cast, holds both.

## Rate

| Wearers     |  Casts | Procs | Wearers | PPM [95%]            |
| ----------- | -----: | ----: | ------: | -------------------- |
| Every class | 36,544 | 1,914 |     144 | 1.621 [1.539, 1.704] |
| Priest      | 11,457 |   660 |      49 | 1.72 [1.59, 1.85]    |
| Druid       |  9,686 |   450 |      35 | 1.56 [1.35, 1.78]    |
| Shaman      |  8,331 |   450 |      30 | 1.51 [1.40, 1.61]    |
| Paladin     |  7,070 |   354 |      30 | 1.68 [1.50, 1.87]    |

| Model                                                | Fit                  | Log-likelihood |
| ---------------------------------------------------- | -------------------- | -------------: |
| Procs per minute, game files cast time, at least 1 s | 1.761 [1.672, 1.852] |        -7464.4 |
| The same, at least 1.25 s                            | 1.688 [1.604, 1.773] |        -7440.0 |
| The same, at least 1.5 s                             | 1.621 [1.539, 1.704] |        -7432.0 |
| The same, at least 1.75 s                            | 1.507 [1.428, 1.585] |        -7436.8 |
| The same, at least 2 s                               | 1.407 [1.332, 1.485] |        -7450.7 |
| Procs per minute, logged cast time, at least 1.5 s   | 1.720 [1.632, 1.812] |        -7438.9 |
| Flat chance per cast                                 | 5.2% [4.9%, 5.6%]    |        -7508.0 |

The 12 spells with the most casts, by the cast time in the game files:

| Class   | Spell               | Cast time | Procs | Casts |  PPM |
| ------- | ------------------- | --------: | ----: | ----: | ---: |
| Druid   | Rejuvenation        |   instant |   235 | 5,934 | 1.58 |
| Priest  | Renew               |   instant |   221 | 5,166 | 1.71 |
| Paladin | Flash of Light      |     1.5 s |   214 | 5,050 | 1.70 |
| Priest  | Lesser Heal         |     2.5 s |   207 | 2,978 | 1.67 |
| Druid   | Regrowth            |     2.0 s |   139 | 2,573 | 1.62 |
| Shaman  | Healing Wave        |     3.0 s |   189 | 2,556 | 1.48 |
| Paladin | Holy Light          |     2.5 s |   140 | 2,020 | 1.66 |
| Priest  | Heal                |     3.0 s |   168 | 1,840 | 1.83 |
| Shaman  | Healing Surge       |     1.5 s |    75 | 1,748 | 1.72 |
| Priest  | Flash Heal          |     1.5 s |    55 | 1,301 | 1.69 |
| Shaman  | Healing Wave        |     2.5 s |    80 | 1,293 | 1.48 |
| Shaman  | Lesser Healing Wave |     1.5 s |    37 | 1,142 | 1.30 |

- Rate: 1.621 is rounded to 1.6.
- Target: each of the 1,914 procs landed on the target of its cast.
- Regrowth: it reads as one roll a cast, though it heals at once and over time.
- Cooldown: 0 procs on 481 casts in the 2 s after a proc. The shortest gap between two procs is 2,017 ms. Leave out two
  reports whose log holds events twice, which show 11 shorter gaps.
- Ticks: Rotmending heals 40 a tick and 60 on a critical tick.

## Heals outside the fit

- Prayer of Healing: 38 procs on 444 targets of 85 casts, at most one a cast. Per target that is 1.73 PPM on the logged
  cast time. It rolls for each target.
- Chain Heal: 20 procs on 413 targets of 146 casts, 1.20 PPM per target on the logged cast time.

For the other spells, count each event of the wearer with no other spell's cast or direct heal within 300 ms, 2 s or
more after the last proc. Credit a proc as step 4 does.

| Event                         | Procs | Events | Wearers |
| ----------------------------- | ----: | -----: | ------: |
| Holy Shock, each heal         |    10 |    181 |       6 |
| Swiftmend, each cast          |     2 |    153 |       8 |
| Lay on Hands, each cast       |     0 |     10 |       9 |
| Power Word: Shield, each cast |     0 |  2,682 |      49 |
| Prayer of Mending, each heal  |     0 |    321 |       1 |
| Holy Nova, each heal          |     0 |    354 |       5 |
| Renew, each tick              |     7 | 23,831 |      49 |
| Rejuvenation, each tick       |     7 | 19,050 |      35 |

- Holy Shock: its heals roll. Light's Vigil's party heals, which it sets off, log for none of the 6 paladins. The sim
  rolls them as it rolls Holy Shock's.
- Power Word: Shield, Prayer of Mending's heals and Holy Nova's heals roll nothing. The Prayer of Mending count rests on
  one wearer.
- A heal over time's ticks roll nothing: 14 procs lie beside 42,881 of them.
- Swiftmend and Lay on Hands: too few to call.

The scripts for the fit are `rot.py`, then `rot_base.py`, in `requests/forever-five-procs-1225` in the log parser's
folder. `rot_fit.py` reads the logged cast time and the area heals.

## Penance

Penance's heal is a channel, and each of its bolts lands after its flight. `penance.py` counts each heal of a bolt with no
other heal of the wearer within 300 ms, 2 s or more after the last proc. `penance_first.py` counts each bolt's launch with
no landing within 200 ms.

| Event                       | Procs | Events | Chance               |
| --------------------------- | ----: | -----: | -------------------- |
| Each bolt as it lands       |   276 |  5,830 | 4.73% [4.12%, 5.31%] |
| Cast, no heal within 300 ms |     0 |  3,548 | 0.0%                 |
| First bolt's launch         |     0 |  1,762 | 0.0%                 |
| Second bolt's launch        |     0 |  1,624 | 0.0%                 |
| Third bolt's launch         |     0 |  1,501 | 0.0%                 |

- Roll: each bolt rolls as it lands. The start of the channel and the launches roll nothing.
- Rate: priced on 1.5 s, a bolt reads 1.89 PPM [1.65, 2.13], slightly above the 1.6 the bonus keeps. The interval holds
  the 1.72 the priests read in the main fit, which is 4.3% a bolt.
- Price: priced on the channel's 2 s, a bolt would proc 5.33% of the time at 1.6 PPM and 5.7% at 1.72. Both lie above
  the interval, so a bolt is priced on 1.5 s.
- Wearers: 56 priests, in reports that start 2026-11-13 17:55 to 2026-12-19 04:28 UTC.

Penance reports: 1Y37H8JVBhgtPAzC; 1aCghJRzBLcGAWKP; 2pfxhJg63LD8Fvqa; 3TQZ7CvwFXzcDRKh; 3rLdkAmcfqWZVBTa; 42cx1mkYJWqfvKGM; 6WL38zm9xqQGcyYR;
6bxR3caWhGLzdyN8; 8PwZaXLhfgjV1R6F; 8RbAjm92ykw1pdCG; 96DZMKGdf218kBNr; AkVyXfdFNbLmj9QC; CVnNXL8vRMQZkxr2; Cd9hmz87HxyDRP3k;
Dgv4qMXTx3jFrRfN; G91zymPLdn2tx8VC; GRjFB6df7w3Ac2vP; HfAmJgZDah7dB1Py; J78aGPV4f1A32cLk; JANLTPHZnmRVFaWB; JDwAjGY3vMLmFa1P;
JR4xwhVZ1jzngqyN; KRmvjYJgz3bVn7tA; LJbjTAQBD7Vc4WY1; NdPKb74fgYpw2zAh; PhRQyzMf8vWqpwm3; QMcT7NBCvHPAGKRY; Qa97cANpPyT1hzwG;
QwqMVWkFjhP7cxGC; RQ1km7zndpbWvyat; TNF861x2ZJBtymGX; W9BHQ4JxMkXpzLb1; XWa7JfFy9cdRwD6t; YTtFk7y8b6d92Gw4; ZtndFBMraKvcLfw9;
ZwHnYCc7QGyMbP1q; aCcKYHr6N783AjQq; aP1hXpRnrd4vzkQG; aqrTG6Vgn9QBWNLh; bBk4Prn6Y9FcfCyA; bGDjcp47q6NJKxdz; brNFd2cH9G8g1W6K;
btHDxFPjAgCyzLc7; cVp9DXMfz84FhxrJ; dWKbvycVrfpTjRk3; dyh216JfCtXqWmj4; fCzj6dGDh2PBtwAX; gRYdLT6at1QMyxjc; gmzrDqLNGP9M1cb8;
gt6nk9ZNW7yDqzPA; hxAtcC98nd1vYJ7G; ktDwYvTf6Kq9WAXN; kvbwhn9qdZ7pQyWL; nTqRAFKpXVJzdgjZ; nX3AJBRP6drQCw8z; naCtKF4L3qzpGPmf;
pGMDAc9Wv4V1m8qw; pRxGLFnr7K9dZWQT; pag24w7hnDQbmq1F; q6LZ9byYGpAVkTdB; qj3gKXHGCYxfLw7m; t69NQqgRzp47fwL1; t8wAFfMPdx1nmGBX;
tQBgTykjJaq2xbXh; tVFZybKHRWp8xMcf; tnPx369dqmLVbDkZ; v2DMKnzmQCb96Gyd; vtRzBNFnW6KH3pjT; x2PYGjF93qQzRtbc; xPVkmg2pr81cTWMC;
xQR2kYCavwbVFDN6; ykz7JFThPvatL2xX.

## Reports

The 159 reports of the main fit.

Reports: 1P8pyChw796LQd3Z; 1Y37H8JVBhgtPAzC; 1rLADBkjn3hmdy6J; 1rWMaP8BGNTLmp2R; 2atcA49CBhLVTFJH; 2kFjvxn3MzRLQWTD;
3B79pT4QGZAFRD1k; 3CgVjryA6RkzTnmb; 3cPbkmjxq2NM8gyY; 3dmQKPCb7GartcXg; 3dxgh1AmFkYc2W7B; 3kYmbKyw2vPhB768;
3npdHy9Ag7rMTC6f; 4VFRWtJLM8k1qKbp; 4m8pPAYzqcR1QBKj; 4yVwmaLWqp2bZvJh; 68bpg2yfFR1zv9CZ; 6DYqj7B2WHxPcabQ;
6tANqvfKQP1Fkdzg; 6zAJqwtVHDMPxpGg; 7DPKVbd3qgjHtCYB; 7FyY4wABx8gNqQX2; 7NqcJQvyKpCd3YAt; 7daZpW3tJm8hVYXw;
86LCq1kzrHGcMmVQ; 8qLDazNg72WthCV4; 93nPvKwAB7z16gFf; 9gbGMZWLkrKPt2vY; 9znrw4xHPD13McQa; AK9cpFbv3LJQMBrg;
B1xchF3f6L2Mkga4; BK2zywvGhPZ3cjJT; BNaRCYD2948p6H3J; BphLNGmDv4zF7gVr; Bxk8b1hKMz6vt9Vd; C8dx1nq7KQmBZkrJ;
D28HJPTv4djYhxcC; DTZ9qMjxJ8PC3Ham; Dagn1fC64vQRwK9N; DhX8GHqxzLb69Vtp; DvfwA6RT9HBp3kgc; DxFjLrfc9M6tkZK8;
F2yT7rMDzdqBavk4; FRxmtWLHr3wvB8Q1; Fgy2bt81NL9CAzaR; G91zymPLdn2tx8VC; GL41f8BdTHCYKryF; Gp7BjzyZF1PLM8HW;
GyjxA9zNTLWHpbYK; H3zXRg6YKLvdWA1F; H4fy6JZcvnaLwGxA; H73mXM1zJLaxfDkh; HDK4tQw9B6ambJjW; HLyaPpCBNmcMt6Xf;
HR1dVgK78CvFGaDA; Ht32brpnxqwzcGdj; J94hYMHDdxV6t2z1; JNcWDYTxbKp61RQL; JTdhgpXytqNY3xQb; JpmZr2g3df9a4DVR;
K7FhJTvDL2BzHYgd; KMD2jX8hzkZtqyB1; KkfzAZgpTvn1XV6m; Kq2rJHBPWk8t9NX7; KrXFL8NHkfxCJmWG; LtA71BxbTdwFaMrV;
MVzcQWa8XDx4C7pT; N3f6dZ7hFX8nYCVJ; NMPHTp2FCxa9dgc6; NgdDT4G3Vmtrv7Ff; Nn16MQr7kB9X2Fj3; Nz64tGxh9qvpAPHD;
P3LzbYWq8m2wkCfg; PCHQvAVB7KJaFrLZ; PHDbNhTqgGmwcdCr; PMcaTQqDwJjXVLAf; PcrB8zvpyWnqL1X7; QMxm1ZwYjWcrpnT6;
QW6y2aNnTK3YBwzt; QWrJL2KB7vxn6cw3; RALCaFJhQgX6tWK4; RCayp6jMfnzNv8GF; RHz8LarKZj7n6MXN; RJ1nvMk7AxTYm6tb;
RfAakXNK7rPZ2CLB; RfNn9mCBLQrvh1da; RjPtJkznL4grBGqv; RrVGAvDLY9Z26qMt; TNR7MFyGdkK3mDcC; TNkgQJ48hF32LVMm;
Tcydf4mQFbnjWvDX; TdNkDGLxM6BQvCyh; TwML1maJHcVt4nr3; Wkah8KTyNFjfJnmp; XT4rBVZz91m7b2My; XTDNkFYKdtZyQ97B;
Y6zTh1WVjCwHQPkF; YrAL7ZTDqx81JthP; Zb9xmkjT4zVW3thJ; a4m9dw7RLQYkJMtX; aCcKYHr6N783AjQq; aHrFcyZX4CPb92zL;
afFqv9HnMXrPAgxW; bRFf8ZxywHtAhBJa; bv18twB3hK6xdqjk; cCLRN3XwmTdJDAa1; dfX4TbvmkBC9PKZA; dyh216JfCtXqWmj4;
dzTmC6F7xwLPJrq9; fjnQbYyTWAqXG94k; fjrtQBagXvnbM3G7; fxvaWYAhcCZJ4pVT; g2FRcWhZkMPmjNyv; g8TzkHCjWNJxdfGZ;
gJkrfBtbp7YM3PCd; gW6bV7QqfzcaMxK1; hDGrfzFbXZ2jwTP4; hHtT6v93zXjNxgLK; hKrL2gMQCNXZnRYB; jya9TVzkCwX74L3x;
k8pjw3zyGKH2XR4v; kK8GDVBhv7aRPH3q; kP9C1dm2WrVGn6Nt; ktDwYvTf6Kq9WAXN; kwGP1KafHMYDr4yT; ntHpB4gWzJfD1mkq;
pGxfZJW8aw6Dv21N; pXxWBRN3LQ4MD6ch; pbGJt71aCYcvFrLf; pn2mtRZNWhzVPygb; qCJT8zLpNK6VfxkW; qJNfkaCxZF3DzBh6;
r8g4KnvbadcLjAmJ; rRH4NM7KnZByz6tT; rjKRWgDNy8xPfZpd; rptgJLHGAMm8VX39; t69NQqgRzp47fwL1; tQYfJ87KBMLXqzG9;
tp1wADgahz93QJcW; tx3DLvjZk7RhKyPH; v3f2mPyqaWxFgNGt; vAtwHgbxLcWBf74P; vKGdpHx9P7agyhFj; vcD91AHx6hYjKtN8;
vdKDZnk4NPm62cfL; vhbqgHX4WdJaVN2A; vjh8G9aydTHJgXN7; w9khJAXpzqxGVmN6; wmkZqThCLjzHDQ1A; x2PYGjF93qQzRtbc;
x6RFYtdQNWJZc3hp; x9QacnXjHVvr2RMq; x9XrmYQGfb2WHN7a; xJNTDAWkLZnraw46; xVDJa1mCNfvb7g9A; y8PLB1VYqpnrb32G;
yGLAQ8RcmBb2ZtxT; yYMVFfBn1zQCdXZ3; zL83GN9T1JZVKag2.
