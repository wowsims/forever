# EV-0170: Defias Enforcer's Garb's Defias Juggernaut is about 1 PPM on either hand with a 10 s cooldown

- Claim: The Defias Enforcer's Garb 5-piece bonus (1324684) gives Defias Juggernaut (1324683) at about 1.0 PPM per
  landed melee hit, priced on the speed of the weapon that hit (the paw in Cat or Bear Form), with the 10 s cooldown
  the game files state. Off-hand white swings proc it as well as the main hand, though the row names the main hand
  alone. A PPM fits better than a flat chance per hit. The row's base of 25 is not the chance. Every lone-unit count
  reads 0.93 to 1.14 and the sim takes the pooled 1.0; the all-hits counts read 1.13 to 1.16 and do not overlap the
  specials, so the rate is open between those numbers.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every fight with all 5 pieces worn in the 73 reports
  under Reports (rogue and druid wearers). 4ntRLypA6zd8YBQm, Wd2TpPj8GnCyM4bD, aAMfcnCKRpT49J27 and jn3dwzWPZ6r2ky1K
  log runs that those reports hold too, and count once. The hunter wearers' reports are a check only.
- Game build: 1.60.1.70888 to 1.60.1.71037 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-11 to 2026-11-20
- Pull request: #1146
- Later count: the 10 s cooldown, §Count of the 2026-12-07 to 2026-12-09 reports

## Method

44 rogues (all dual wielding), 7 druids (3 with Cat Form stretches) and 4 hunters (6 runs), with all 5 pieces worn per
fight's CombatantInfo. Count only events the wearer is the source of (pets left out). Count a run logged in several
reports once. Take two runs of one player whose damage events share over 30% of their seconds as one run. A proc is an
applybuff or refreshbuff of 1324683. The buff holds one stack and logs a refresh when it procs again while up (5,460
refreshes against 5,104 applies). It logs 0 to 70 ms after the hit that rolled it, mostly at 17, 33 or 50 ms. So credit
a hit with a proc from 20 ms before to 120 ms after it. Price druid swings on the paw: Cat Form 1.0 s, Bear Form 2.5 s.

- All hits (rogues and druids in Cat Form): landed white swings of both hands, each priced on its own hand's speed.
  Price melee specials on the main hand (leave out Swipe (Bear), Cleave and Maul). Price the landing of a melee debuff
  with no damage (Kidney Shot, Garrote and the like) on the main hand. Drop procs from 120 ms before to 20 ms after a
  trigger outside this table: 197 procs. The triggers are Distract, Slice and Dice, traps, Demoralizing Roar, Gouge,
  Blind and Expose Armor. Split hands by Otsu on log damage (crits halved). Where the split fails (close speeds or few
  swings), price the swing on the harmonic mean of the two speeds.
- Lone units: a hit with no other event of the wearer within 200 ms. Count white swings only where the damage split and
  a swing-timing split name the same hand.
- Shape: on all lone units, set a PPM model (chance = PPM × speed / 60) against one flat chance per hit by likelihood.
  Use a bootstrap over wearers for the comparison.
- Swap check: between two procs, sum the rolls due at 1.05 PPM. 33 of 8,964 such stretches of rogues had 5 or more due
  and no proc. That is fewer than chance alone gives (about 60, e^-5 of them). So no stretch is dropped as a swap.

## Rate

| Count                              |   Procs / rolls | PPM [95%, bootstrap over wearers] | Chance per roll | Wearers |
| ---------------------------------- | --------------: | --------------------------------- | --------------- | ------: |
| All hits (rogues, Cat Form druids) | 8,979 / 212,580 | 1.128 [1.110, 1.161]              | 4.22%           |      47 |
| Lone specials, all classes         |    730 / 16,601 | 1.027 [0.950, 1.072]              | 4.40%           |      51 |
| Lone specials, rogues              |    685 / 15,115 | 1.037 [0.965, 1.085]              | 4.53%           |      44 |
| Lone white, rogue off hand         |    380 / 11,758 | 1.054 [0.968, 1.254]              | 3.23%           |      36 |
| Lone white, rogue main hand        |     205 / 5,151 | 0.930 [0.751, 1.032]              | 3.98%           |      36 |
| Lone white, Cat Form (1.0 s)       |      57 / 3,052 | 1.121 [0.538, 1.825]              | 1.87%           |       3 |
| Lone white, Bear Form (2.5 s)      |      48 / 1,112 | 1.04                              | 4.32%           |       7 |
| Every lone unit pooled             |  1,490 / 40,827 | 1.000 [0.926, 1.064]              | 3.65%           |      51 |
| Hunters, lone white and specials   |     154 / 5,167 | 0.63 to 1.10 by kind              | 3.0%            |       4 |

The PPM model fits the lone units better than a flat chance. The log-likelihood is 55.3 higher (bootstrap 95% from 14.3
to 101.2). The chance per swing follows the speed. Cat Form's 1.0 s paw reads 1.87%, and Bear Form's 2.5 s paw reads
4.32%. Rogue specials read 1.9% on a 1.7 s main hand (5 of 265) and 4.4% on 2.7 s (330 of 7,432).

The off hand procs it. Lone off-hand white swings on 1.3 to 1.5 s off-hand weapons read 2.84% (55 of 1,935, 7 wearers),
1.2 PPM. The damage split is cleanest there. All lone off-hand swings read 1.05 PPM, the main hand 0.93.
A check with no hand labels: rogues' lone white swings proc 1,364 of 37,316 times (3.66%). The main hand takes 42% of
the swings (2.57 s against 1.84 s). So a main-hand-only proc would need 8.8% on main-hand swings, 2.05 PPM. That is
twice what main-hand specials read (1.04 PPM). Both hands at 1.04 PPM give 3.71%.

The all-hits count reads 10% above the lone units. Procs land beside rolls the table leaves out or may misprice:

- poison applications
- Blade Flurry's copied hits
- Windfury Totem hits
- harmful casts with no damage

Which of these roll is not settled. On rogues' lone units, these proc it:

- Distract: 111 of 1,145 times (a debuff on every mob in its area).
- Slice and Dice: 71 of 3,157.
- Kick: 24 of 366.

These do not proc it:

- Sap (0 of 181).
- Misses (5 of 17,306).
- Ticks (0 of 6,290).
- Spell hits such as Instant Poison (0 of 1,616).

## Reports

1GbLMCdmYgtXn2pB, 1HQ8vBNRDJjLyxCd, 2mL3ZCv9WKTQ18by, 3YHygp8nqx7DRkbT, 4VtCK6Qqr1MD2hpc, 6Bf9dRJMNXyFtD8n,
73xcRhZpPmNvC6fw, 74PAn1mMkWwYGcDd, 79QPzLcgZCKbJBkH, 7fz9Kk8rY6jyQAbL, 8qKTwcCyPgd4B3xZ, 9tjaL4MdpWx6rmhT,
ATMmnV2tC3ZPb6G8, BDFj9VNrfXhxwQT3, CFJKwbPfgA7Hha43, HDmZ4zdFK6xgPCT8, JHMxQaYWm8q7k9GZ, JavZtXcdp9WgLQ8x,
Kphk63jtr1wb9NyL, L4znYqVQRx3j6phB, LFk4QfzPtr9ZbBh1, LHTZ1cQVBxgAFY3R, LWZt9AV1qXdxaJv8, MAdN3c4XZVtH1bvF,
NarJRCMQth3qkXV1, NcxbzW4kJYQ7DGhj, QFqKVZgc6vAJfbrW, QGqj8mLPkN71DKzy, W3nLgjDvbPz46BdR, WP97jBRk24ynfYAJ,
YTn9F1x6jLqN2fdQ, Z3qdRnrYyXtkhLPM, aJgXTdrAbyLFpfm1, aZKTvVcCHLwhgXzM, b26xVgATjNwfDpYz, b3aG821WYQj9RVhK,
bBZXmynRjLkzwW6Q, bGjk9YQT8DgdKFPf, bZaY8JyWxpmwQDjB, cXf64Z1GR72MYnbF, dK9TAcBfjVmD2n1J, fM8Qchgt9dP4aNWL,
gBDMLv8J1K7nqkpd, gXhQJLaTxK94WfHr, h43GgypRxfbcznLD, h4q8kfT9GVmMczbB, h9nNL4WmZfjHzvB6, hamTvL4wFpx6nYNj,
hwrmtk6aA7zJ8N1Q, jTX2kZ1K7gzt3dcL, jrPWFdYfQNz3xG6C, kxt1vq6DGM7YPA8n, myBT4jMY7NJPnxfw, n4zkZb93PKQWx8aC,
nNmBkKp3J96FTGfg, pX4cj6KQv7JbWAC2, pc7drLMKbFJ1nhGv, pgN9QwMLYVfrqGbv, ptvYCVPymJXH21kR, q9K4Zv2mk3dnGaAP,
qL9HjmZWxGKwkMr2, rmKx9LgCkPfWvp7h, tJnq3MAB7ChKmrfF, tz7p9c2gw1NPJMkn, v1bPdgDtXypHncfN, vLGwZxXBaVcpMT7H,
x6MTjGBYanhpJf1k, xFhXRtJ4KDVHqvmW, xdFjKnGbC2caDhPJ, yLRATGz8NbQJdKP4, yPVkKpqtfJM27WFB, zhNBgjHxQX7anZTf,
zxLCmJbZA2pQhyHR

## Count of the 2026-12-07 to 2026-12-09 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every rogue run with all 5 pieces worn in the reports
  this section lists at its end
- Game build: 1.60.1.71309, before and after the server hotfix of 2026-12-08 at about 20:40 UTC, then 1.60.1.71346
  from about 01:00 UTC on 2026-12-09, by report date. Which build each player ran and whether they relogged is not
  recorded
- Date: 2026-12-07 00:23 to 2026-12-09 05:43 UTC
- Pull request: #1492

Run the all-hits count of §Method on rogue wearers, with these changes:

- Price Shank and Mutilate's off-hand strike on the off hand.
- Leave procs near Distract, Slice and Dice, Gouge, Blind and Expose Armor out of the rates. Let them start the
  cooldown.
- Join buff events within 50 ms of each other into one proc.
- Drop a stretch with no proc where 15 or more procs are due at 1.1 PPM. Two stretches were dropped.

Split the count by the UTC time of each event. Take events before 20:30 on 2026-12-08 as the control. Take events from
21:00 on as after the hotfix, and split them again at 01:00 on 2026-12-09. Leave 20:30 to 21:00 out of the rates.

Measure each gap from one proc of a wearer to the next. Bin each rolling hit by the time since the wearer's last proc.
Bin each proc by its gap less the 30 ms log delay. Divide a bin's procs by its weapon time, the sum of speed / 60 over
its hits. For the rate, take hits 10 s or more after a proc, or before the first. For lone units, take the hits 10.2 s
or more after a proc, or before the first. Keep those with no other event of the wearer within 200 ms. Take the 95%
interval from 2,000 bootstrap draws over wearers. Replay each wearer's own rolling hits 400 times at a fixed PPM, with
and without a 10 s cooldown. Take the 95% band of a replay's procs from 1,000 replays.

13 players wore all 5 pieces in reports that end after 21:00. Of them, 9 rogues have events from 21:00 on, in 9
reports. They log 511 procs on 18,789 rolling hits. The control is 46 rogue runs in 45 reports, with 3,628 procs on
89,363 rolling hits. Three of these runs are in reports that end after 21:00, and only their events before 20:30
count.

Rate in PPM on all rolling hits, by the time since the wearer's previous proc:

| Time since proc | 0-10 s | 10-12 s | 12-15 s | 15-20 s | 20-30 s | 30-60 s | 60 s or more |
| --------------- | -----: | ------: | ------: | ------: | ------: | ------: | -----------: |
| Before 20:30    |   1.20 |    0.94 |    1.23 |    1.28 |    1.11 |    1.10 |         1.23 |
| 21:00 to 01:00  |      0 |    0.95 |    1.16 |    0.90 |    1.20 |    1.28 |         1.04 |
| After 01:00     |      0 |    1.58 |    1.13 |    1.78 |    1.54 |    0.94 |         1.20 |

Rate in PPM [95%, bootstrap over wearers]:

| Count                          | Before 20:30                                  | From 21:00                                 |
| ------------------------------ | --------------------------------------------- | ------------------------------------------ |
| Hits 10 s or more after a proc | 1.164 [1.123, 1.208], 2,265 procs, 46 wearers | 1.158 [1.087, 1.240], 509 procs, 9 wearers |
| Lone units                     | 0.990 [0.890, 1.090], 406 procs               | 1.140 [0.913, 1.471], 109 procs            |

Each wearer's rolling hits from 21:00 on, replayed. Procs with the 95% band, then gaps by length:

| Model                           |          Procs | Gaps under 10 s | 10-10.5 s | 10.5-11 s | 11-12 s |
| ------------------------------- | -------------: | --------------: | --------: | --------: | ------: |
| Logged                          |            511 |               0 |         5 |         7 |      25 |
| PPM 1.00, no cooldown           |            640 |             203 |       6.5 |       6.6 |    11.6 |
| PPM 0.80, no cooldown, fitted   |            514 |             137 |       4.5 |       4.7 |     8.5 |
| PPM 1.00, 10 s cooldown         | 460 [432, 490] |               0 |       7.4 |       7.5 |    13.6 |
| PPM 1.13, 10 s cooldown         | 501 [471, 533] |               0 |       9.3 |       9.1 |    16.4 |
| PPM 1.17, 10 s cooldown, fitted |            514 |               0 |       9.8 |       9.7 |    17.6 |

- Cooldown: from 21:00 on, 0 of 502 gaps are under 10 s. Before 20:30, 1,318 of 3,582 are (37%), the shortest 57 ms.
- Cooldown: a model with no cooldown expects 203 gaps under 10 s at PPM 1.0. Its fit, PPM 0.80, still expects 137.
- Cooldown length: the shortest gap of any wearer is 10,036 ms from 21:00 to 01:00 and 10,203 ms after 01:00. Gaps of
  10 to 12 s number 37 against 35 at PPM 1.13 with a 10 s cooldown, so nothing points to a longer one.
- Cooldown share: at PPM 1.0 the cooldown takes away about 28% of a rogue's procs.
- Hotfix time: the last gap under 10 s ends at 20:39:34 UTC. After it, zL8vCGmnRbX1FtjW logs 19 gaps of 10.8 s or more
  up to 20:56. AYq2THgzpwNLnW3v logs none under 10 s from 20:46 on.
- Rate: hits 10 s or more after a proc read 1.16 both before 20:30 and from 21:00 on. The base rate did not move with
  the hotfix.
- Rate: PPM 1.0 with the cooldown expects 460 procs against 511 logged. Before 20:30, PPM 1.0 with no cooldown expects
  3,039 against 3,628. This is the excess of the all-hits row under §Rate.
- Rate: the lone units from 21:00 on cannot tell 1.0 from about 1.15. The Claim leaves the rate open for that reason.
- Swap check: from 21:00 on, 1 of 511 stretches after a proc has 5 or more procs due at 1.1 PPM and none logged.
  Chance alone gives about 3.4.
- Druids and warriors: none wore the set from 21:00 on, so the paw and Execute were not counted with the cooldown.

Reports from 21:00 on: 1mzGbxZwD76RQcV9, 4JLZMCymj3kX67zA, 6mP8D1TQjraKJbGA, 91a8kyFDQ3d7YCT6, 9pxKq1gv6r4fcTV3,
AYq2THgzpwNLnW3v, DM7RCd2fbgcxJQwK, XZw6x3kRfY4MDVdm, dKh9amcZ6jHkCQfT.

Reports before 20:30: 1AdLY98xgNtK4Cr2, 29X4jqPdYtyVamFD, 2nF4z9dCftWVQyNB, 62rF3zfRDLYgk1QT, 6NbHYAxTjg4Bz3F8,
6cRawWyNMG743Fkn, 7HqdfBnRrpcZ39QT, 7MjfHKJqNCbxZpL4, 7PTDCrZxkm291QbA, 7cqYMn1QyLJz9G3Z, 7qxVwBhpryC9YkKT,
8V74Lf1yDKCpdZac, 8qYtVTQphxwrbzja, GLCwFc9ayVBjNpn8, HW1v6CKAa2j9rBzf, HYBNzxWh9yVD4P8n, MgrbmZT9QtAKhvHq,
N68Xb2GczLpTPQgY, NHv79kAXxa4VJYRp, NaL6nDf1FApQkhrc, QzjKk9VfrNA8MhmD, WBmX7bTLyYjJaRrz, YchZ3wHvDFyJTAtb,
ZVvYbHQATjkBxJtc, akQzWhtmC4vV1BDR, bmk8MpjrtYH19NVC, cNaXA4V8FLpy9wPz, cYWnBwGh1jyPpr7v, ckC9zvj8VG3mgZLf,
dfCYAW9VMkQGLbPc, dqQP89xJZ2C3AM7y, fPHF8gCh4NkD7Wqy, gqt8rxhYQ7bMvy3H, hXLDdKNZa3JGAWH2, hmDyP1X6tHCJxcT9,
kzrY3vQ4yAFdpJD7, nDY4wzkmCMLjKXPG, nzY7DctT3rqBJL6F, pzvXZcy4M6g9J28P, qArFhNHD2LCynvc4, qkvKA3aHY9b2ZdnR,
v9xrTX3gbmYMwaNk, xRNmzBv8pjgJPt3D, xrHj8ABb2CGMJvKq, zL8vCGmnRbX1FtjW.
