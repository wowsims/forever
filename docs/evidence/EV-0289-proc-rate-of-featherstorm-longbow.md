# EV-0289: Proc rate of Featherstorm Longbow

- Claim: Featherstorm Longbow (item 278219) casts Storm Shot 1306765 at 1.95 procs per minute. The rate is priced on
  the weapon's 2.9 s base speed for each landed ranged hit. It is observed: every wearer is a hunter, and Storm Shot's
  travel leaves no lone-unit rate to check it. Serpent Sting and Volley do not roll it.
- Later count: the rate, §Count of the 2026-12-09 to 2026-12-16 reports
- Later count: Storm Shot's hit table, crits and damage, §Count of the 2026-12-09 to 2026-12-19 reports
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3002, Hyjal Summit), the fights in which each wearer's
  CombatantInfo shows the bow: 1ajKJVNQpPBTWZqD 34, 35, 45, 46, 48, 50; 9m4tBba6j3AcdvVh 100, 101, 108-124;
  CDv7RLb9cK6h4TyQ 59-61, 69-73, 75; tPYh4ZXHWrqxyL6G 88-95, 97-104
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded.
- Date: 2026-12-09 22:43 to 2026-12-10 01:53 UTC, by report start
- Pull request: #1519

## What rolls

- Serpent Sting does not roll it. A Serpent Sting cast with no shot within 1.5 s either side is followed by a Storm Shot
  within 1.5 s 12 times in 510 (2.4%). That is far under the 9.4% chance a shot has in the count below.
- Volley does not roll it. None of the 59 procs without a shot 0.15 to 1.3 s before them has a Volley wave in that
  window.

## Count of the 2026-12-09 to 2026-12-16 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the wearers EV-0293 takes: 58 reports,
  listed below
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix
  each player ran is not recorded. The window spans the 16 December class tuning (push 115073), split below
- Date: 2026-12-09 to 2026-12-16
- Pull request: #1641

The count is EV-0293 §Method. It counts each Multi-Shot target as one roll.

7,824 procs on 83,427 rolling hits, 46 hunters, 59 runs: all hits 1.940 [1.903, 1.972]. Lone Auto Shots read 1.75
[1.49, 2.02] (277 procs on 3,284 lone units). Specials read 1.88 [1.71, 2.03] (541 procs on 5,953). Neither checks the
rate. Storm Shot is a missile: it lands a median 682 ms after its shot, 98th percentile 1,364 ms. Its travel window of
[-20, 1,374] ms passes the 400 ms a lone-unit rate needs. The reports before 2026-12-16 read 1.93 (5,162 procs, 40
runs), the later ones 1.95 (2,662 procs, 19 runs).

Reports: 1LpMH8mrCNwx67AK; 1ajKJVNQpPBTWZqD; 3bp9TfNdyXrhL824; 49kPrmfnNVgFjxZd; 729mwqpxXnP3N4j1; 7apCj8VgkJvPQDM1;
8DnCRgmqkbYH2tvX; A319mPCZaFjqfXVd; AGm2Q3BnJPdkf8TD; Bw6TbAvXq9c3M8gy; CDv7RLb9cK6h4TyQ; D7N6aMw14PmgWbyJ;
Dgktb1j8mXTnNK2P; Fhkwxgnp4BdRPGKC; FwfP2WaGkgXhxrY1; HBL62jKynv43t9Fg; JrFkw7XbPzNAYdT1; MbX9PnaVgBd1W4YL;
MfQ9dGHjD1hPRnpz; Nq4WytD8TaXnRzrY; PdA7t2nK4kMZ9HLr; R84MZHmLvpdGVPJX; Rjt8AMrFTVmNXhGf; V8cKhpHXLkCF1jBG;
W4XQYdrGp168zCNq; WQKxLTJnjDVwAg29; X4fDQVPCWyrzagxt; X7GDHxMRvJkajYyh; XAHxcJzv1dKakPGY; Xgtc9TVKLp3Wy8MD;
YBKvxW7Z3pmnJaCL; YnFwDMAaqPBJZhrX; ZDpAjt97LFgaNnYJ; af2xApqPVDgK6cz7; b8M2gytCzfXd769N; cQ4Nzh2PyFpag6k7;
cZy7wqhrQkB1DPbR; crV6kjhGKqwNf4pJ; dNxjJLTG2z4gBvD1; gm3GzAvVJRLtc4fk; gnbwatk9mDQKNAyY; hDTjwkFya4Qgdz1G;
hF3nMZTARpGJ1248; kDqjrRQHpyTvbwAh; kGFMpLTQfNHrj6D9; kcB1HgRvzL8hGA2V; n2xwCHqTMXAt7vbf; n6VhFaRtjcD9kPg7;
q4jnCtvbwpMaP6hK; qXNfFkLwjBpPT7Zg; qxnMYA8dQPfZG3NL; vHdNXWhPLbBz3pnZ; vKYgm6QXMNwGD1yd; vZrfdzcgwP17yTW2;
w6jMvP4zkTCfpcgH; y7HcqvPAKQWdaRbN; zJygh2fZ7TpAP63b; zbMrHcJjg8VLFCQ3.

## Count of the 2026-12-09 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3005), the fights in which a wearer's
  CombatantInfo shows the bow: 117 reports, 108 hunters, listed below
- Game build: 1.60.1.71346 (44 reports), 1.60.1.71427 from 2026-12-14 18:41 UTC (62) and 1.60.1.71542 from 2026-12-18
  00:58 UTC (11), by report start. The reports are other players', so the hotfix each player ran is not recorded. The
  window spans the 16 December class tuning, split below
- Date: reports starting 2026-12-09 22:43 to 2026-12-19 01:54 UTC
- Pull request: #1728

In these reports Storm Shot rolls no miss and crits for 200% at the class base spell crit alone, with damage multipliers
and no attack or spell power. The game files gave it no defense type then. With the hotfixes up to push 115235 on build
1.60.1.71542 they state magic, so the sim rolls it on the magic hit table. No count covers that yet.

Take every wearer run with an event stream in the store, all of them hunters. Keep the fights in which the wearer wears
the bow. Count a cross-upload duplicate once: the same hunter, spell, amount, unmitigated amount and hit type within 5 s
of absolute time. Where two reports of one hunter still overlap in time, drop the hunter's events in the one with fewer
Storm Shots. `checks.py` lists these pairs, and `final_counts.py` drops the overlapping reports it lists. Count a
partial resist as a landed hit. Both scripts are in `requests/forever-featherstorm-1220` of the log parser's folder.

Hit table:

- Storm Shot: 16,916 events, no miss and no full resist. 24 are immune and 1 evaded.
- Storm Shot's partial resists: 65 (0.38%), from 11 hunters. 50 land on Chromatic Elite Guard, Chromatic Whelp,
  Chromatic Dragonspawn, The Unforgiven, Gyth and the Nightmare dragonkin of the Sunken Temple. The logs name no target
  for 15.
- Arcane Shot of the same hunters: 87 partial resists in 25,039 (0.35%), from 10 hunters. 42 land on the first five of those
  targets and 7 on other Stratholme and Blackrock Spire mobs. The logs name no target for 38.
- Control: Flame Lash 27655, a Fire proc on the magic table, misses 464 of 9,329 (4.97%) for the same hunters in the
  same fights.

Crit chance: 614 crits in 16,891 landed hits, 3.64% (Wilson [3.36, 3.93], bootstrap over the 108 hunters [3.34,
3.93]).

- Before 2026-12-16 the rate reads 3.53% (210 in 5,951, 44 hunters), and from then 3.69% (404 in 10,940, 66 hunters).
- Fit per hunter with each run's Intellect: a constant 3.6% gives a log-likelihood of -2,637.9. 3.6% plus the hunter's
  spell crit per Intellect gives -2,791.7, predicting 1,139 crits for the 614 seen. Intellect alone gives -2,645.6.
- The class base spell crit of a hunter is 3.6% (`ExtraClassBaseStats`). EV-0324 holds the same rule for other
  classes.

Crit size: a crit against the median hit of the same hunter on the same target within 30 s reads 2.002 (p10 1.989, p90
2.015, 197 crits, all of hunters with Mortal Shots). Auto Shot of the same hunters reads 2.299.

Damage: over the 43 runs with 150 or more hits, each run's spread (98th less 2nd percentile) grows with its median at
0.447 per point. A flat attack or spell power term would keep the spread fixed. A multiplier scales it, so Storm Shot
takes damage multipliers and no power.

Reports: 1ajKJVNQpPBTWZqD; 1hKaJcjTf6wzRDWp; 1t3XKDw2BQnjd7Ly; 39kVKYM1NZPJrLAy; 3bp9TfNdyXrhL824; 3qCHM2yDB86Am9va;
41dRjBQ2m8KhJw6L; 49kPrmfnNVgFjxZd; 4fXg1W78GnRmMyTc; 6WD49CnVp7vfMx81; 6pxbdZraGzyTmnDj; 6zcxJ4Ghjfw7aZD1;
729mwqpxXnP3N4j1; 7apCj8VgkJvPQDM1; 8DnCRgmqkbYH2tvX; 8KwZVytrq1vmACH2; 8QbrMN4yHzwLtj3J; 9FxH1g7QTAbz8qw6;
A319mPCZaFjqfXVd; AGm2Q3BnJPdkf8TD; Av2DrbMgmwntYKW8; Bw6TbAvXq9c3M8gy; CDv7RLb9cK6h4TyQ; Ct6XVQH4N2bxAv7c;
D7N6aMw14PmgWbyJ; DBqhRcKpZQ1z3VTg; DXKRCbHx87Ty4nZA; Df3tT46mAznWQrwv; DfPndaTGtyZNgFCR; Dgktb1j8mXTnNK2P;
Dh6kV2Crnz1LbR3t; Fhkwxgnp4BdRPGKC; FwfP2WaGkgXhxrY1; GXmLYKJZ8aDzT7Q6; HBJ96wdWPQAaNkmL; KvTWk47nrxFQPcBR;
LAJ3N4rkKFhwDp8V; MbX9PnaVgBd1W4YL; MfQ9dGHjD1hPRnpz; Nq4WytD8TaXnRzrY; Pac9yzAQ2JCZMGTd; QWjGvVKNzDTf4PFd;
R84MZHmLvpdGVPJX; Rjt8AMrFTVmNXhGf; TV69Wn8aQXqJ2pwA; TamqkFzMvjYDxrHG; Tjmagt9Gx2B7q43k; TxHj8tkfq2GzKpd6;
V763vbT9yd1DzLBc; V8cKhpHXLkCF1jBG; VpyZJCWjg78H6Xk2; W4XQYdrGp168zCNq; WQKxLTJnjDVwAg29; WYLAgFqfp9NZXcy3;
X4fDQVPCWyrzagxt; X7GDHxMRvJkajYyh; X9GaVzgpCAZRQJvm; XAHxcJzv1dKakPGY; Xgtc9TVKLp3Wy8MD; Y42vry7TwN6ZaDLH;
Y9kx7q2nGD8PzMNF; YBKvxW7Z3pmnJaCL; YnFwDMAaqPBJZhrX; ZDpAjt97LFgaNnYJ; ZqVmbQAjMJCydxg1; aBgm7py1MPtKGHYV;
acPqnGMYyKvH6bpr; af2xApqPVDgK6cz7; apHAgFjGt1bZ4rXQ; b8M2gytCzfXd769N; bT6AZ89MBnGz37Pr; c18JK6v2PhMDHkGL;
c24NVCdQpMKFnZDa; cQ4Nzh2PyFpag6k7; crV6kjhGKqwNf4pJ; fd7BMVg3pHqmhQa1; fxrHFdpmLnVBCRgY; g3WmvGjNPbaQcAB9;
gC4h7vfz3QVGFNj6; gTJXjZYLxH3d1pFv; gYbMcZymT8BarXAV; gm3GzAvVJRLtc4fk; gnbwatk9mDQKNAyY; gyHvTrMtdBZzJ6LC;
hF3nMZTARpGJ1248; j7ngaYyXzr2L4h91; k2dwZ3Rxn1DWaghN; k3XLhwmPxfQGNFnJ; kDqjrRQHpyTvbwAh; kcB1HgRvzL8hGA2V;
mDcC61dgqbTYvyfN; mFbdNBfxZVjyGKrQ; mGKacfHC3V4WpNhR; mdNgcHt6M1RKFVT3; n2xwCHqTMXAt7vbf; n6VhFaRtjcD9kPg7;
nwhDXT9cQF7R2Vap; pmqd9YCQJ1V6jTxZ; q4jnCtvbwpMaP6hK; qWc6PDYvXGbCzpwH; qXNfFkLwjBpPT7Zg; qtn6hxzdH3MQTNka;
tPYh4ZXHWrqxyL6G; tc32ZTJyDGzCHQVK; vHdNXWhPLbBz3pnZ; vKYgm6QXMNwGD1yd; vPq6BxbQkcJg9ZFa; vZ4Xnjfz1Tr2mQ9x;
w2W6mnqCkJ8GB7zH; w6jMvP4zkTCfpcgH; y7HcqvPAKQWdaRbN; yFNq1ghA9wKD4fkc; ykFhNDVJMzjKP3AL; zJygh2fZ7TpAP63b;
zKBVNAHLrhbQm4dy; zYDQcBnXVGWwbN2j; zbMrHcJjg8VLFCQ3.
