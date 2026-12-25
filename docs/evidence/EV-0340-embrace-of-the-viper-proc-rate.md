# EV-0340: Proc rate of the Embrace of the Viper 5-piece

- Claim: The Embrace of the Viper 5-piece bonus (1291807, Dream Venom 1291806) procs at 0.95 per minute on landed white
  swings alone, priced on the base speed of the wearer's weapon or, in a druid form, of the paw.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000, 3002 and 3003), the 130 reports under Reports, every
  fight with five pieces worn
- Game build: 1.60.1.70862 to 1.60.1.71619 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  and §Count of the 2026-11-05 to 2026-12-24 reports date them. The reports are other players', so the hotfix each
  player ran is not recorded
- Date: 2026-11-08 to 2026-12-23
- Pull request: #1821

The game files give 1291807 the melee swing flag, no rate and no cooldown. Dream Venom stuns the target for 1 s.

## Method

1. Take up to 60 druids, 30 shamans, 30 hunters and 30 rogues from the report index, the players with the most fights in
   the bonus first. Take one run a player. Events were at hand for 59 druids, 25 shamans, 24 hunters and 22 rogues.
2. Count as a roll a landed white swing with no other landed melee hit of the wearer within 150 ms before or after it.
   Leave out killing blows.
3. Count as a proc an apply, a refresh or a damage line of 1291806 on the same target, from 30 ms before the swing to
   100 ms after it. An enemy immune to the stun logs a damage line, so immunity hides no proc.
4. Price each swing on the main hand's base speed. Price a druid's on 1.0 s in Cat Form and 2.5 s in Bear Form.
5. Divide the procs by the sum of speed over 60. Bootstrap the interval over wearers with 2,000 draws.

A dual wielder's off-hand swings are priced on the main hand's speed too, since the count does not split the hands.

## Rate

| Wearers               | Swings | Procs | Wearers | PPM [95%]            |
| --------------------- | -----: | ----: | ------: | -------------------- |
| Every wearer          | 59,629 | 1,647 |     128 | 0.964 [0.905, 1.026] |
| Without dual wielders | 45,980 | 1,217 |      99 | 0.965 [0.896, 1.041] |
| Druid, Cat Form       | 28,927 |   471 |      55 | 0.98 [0.88, 1.11]    |
| Druid, Bear Form      |  9,354 |   373 |      41 | 0.96 [0.84, 1.06]    |
| Druid, no form        |    720 |    34 |      24 | 1.08 [0.52, 1.43]    |
| Shaman                |  6,300 |   307 |      25 | 0.93 [0.79, 1.08]    |
| Hunter                |    679 |    32 |      16 | 1.13 [0.76, 1.37]    |
| Rogue, dual wielding  | 12,943 |   405 |      22 | 0.96 [0.86, 1.07]    |
| Hunter, dual wielding |    706 |    25 |       7 | 0.98 [0.53, 1.63]    |

- Rate: 0.964 is rounded to 0.95.
- Model: procs per minute fit better than one flat chance per swing, by 153.5 in log-likelihood. The chance per swing
  runs from 1.63% on the 1.0 s cat paw to 4.87% on the shamans' 3.13 s mean speed.
- Melee abilities: they roll nothing, 0 procs on 19,835 lone hits.
- Windfury hits: too few to call, 2 procs on 30 lone hits.
- Immune enemies: 264 procs log as an immune damage line.
- Procs beside no swing: 6 of 2,099 proc events lie beside no landed melee hit of the wearer.

The scripts are `embrace.py` and `embrace_all.py` in `requests/forever-five-procs-1225` in the log parser's folder.

Reports: 14X7xVGb3LFaPjvB; 19ANRxFqntvyKdJm; 1dH3QcrzyTt9CNkD; 2cbT8V3k6gaH1WMj; 2phNxMT8FngHRkwZ; 3MjmNdhHPX4TKafx;
3wXBtQxhgNT82MFc; 4xYBR6LkMcNpH872; 6Y9B1QKtwjgfMra7; 6cx1TWkhdnHNrAt7; 6r9Fzq4Gfa1Pjh2V; 743vgn8zKVJmPkrC;
76FtVvgzkc2xC4WB; 7AVm94PjRg6xrBFw; 7RjhNz6Qg4LGqYrW; 8FczyNZC1bdp6w3P; 8VMTLFzhWcnRGZQb; 8qACFaGbm1jn3PV9;
8zA7bMBFRmGhYZ3x; 96p7HdvtCbVBanAX; 9wP7fkqbLW4AHNnv; A2K8c1Phyg94DZbf; AFP2wZG3kWT6t4Xx; Bd9Pm8aFfkVWMnqb;
BvDt7RWakHgc4wp1; C8J2PmQbz9dwcKXH; CNf1c7QmdA6FZMJK; CdKnkb71VFDgLt2R; D1LkmwCyrfbcJN9z; D4jMGTC7Q1cVtF6p;
DhNR6d3HQqXvyFpP; FXhGAxKL9N7QdzHg; FkPXqjzmVgR64fd9; Hj3h8gGAndB19yr7; HyjgLJq9tRmxW3Th; J9Tbnfw4Pzapxr2g;
JGFcm9zq48CArhgk; JtGvgPTBpfFNq8X9; K1MLh6gtWmxHFwq7; KDWay3RCf4cbk7pB; KkfzAZgpTvn1XV6m; Ky8wY7p9bAcxTWvr;
LA3kbazN4dFjBwJT; LVNwKxc7YMBCAT1n; LctD1N7P8mXhT2GH; M63NDbmQGyKTtJfx; M7GNjvxP83qrYKzf; MNzvXkJnwjxtY3PB;
MfD1n7XFZrG4dcbH; MkjDrQbzCVT9vBhP; MnqyLr1cRhJQYNfw; MwcdtWQ18qbT9xyA; NFm1Tf2WHdnhrwYG; NKr43QZR1XVaJx2p;
NgdDT4G3Vmtrv7Ff; PdLaqgMzj1c4Kf7b; QcDJGMT19YWB3Cwk; QjmxdGWcvK3Rfhyq; RTxbq6WYAfVpLK4v; RdgDjVPzW9thfmr6;
TNcQgGBnj18kJvbx; TYtM81K3NJ2Qywp7; Twj1GZW2zarDcVMg; V3fQyM4znJHG8DxF; VAGa7hNLg2P4MZ1W; WLwvMRmTKkVh9bgH;
WnxHd3vA2B8hGjk1; X8j19xCpDN7HJAPM; XtdV8hZjnzD3Kak1; Y13Jc4ZGvQTFykbB; Y9BXLQMmCFd1xJpt; ZT9AytwPn2amCM6v;
adBwTcZPQyRN2t3r; ajRHpD6tXwg8kPmr; akPJ4AcBZQnb36f2; bv18twB3hK6xdqjk; c83rZaVbGyd4NxqA; cAdCm1NLGaQnXrHW;
cJQAK49T3RhVq6bg; cJdkvCtDjw7x6bM8; cT63fQ42DmBwHqCd; cm7P1AxbZD6H82jv; ctZNAd79YPWpMwhK; dXqW7ThpZyMtfgC8;
dkYKwMChZ97tXyNB; dyTRnv6MZQ7BKaGC; f13kJLXQzpxwgyZT; ft3QDzyFgH9Cqj7w; ftFPmYpnJNqadxy2; fy1cjWtGmhBJn2gv;
gGPBCK9RqXV2HQjT; gbx6Z2BncNzRrKj8; haB1nr76QjqL3KCA; hxCm1nBtF9MZXwWq; jKJPF16ZnWLkrR2d; jhxbw3fQ7vWX4tqr;
kKjwaXP6vgCzW1fn; kNhVJ9WF2LmXab4w; kWRKY7H6g2bnBcmN; km1HRDKtf7JVMP2r; mDqwQt3nWXzkpMCr; mFpKVxwJ1yh4YH9t;
mHnNgCXMwvBbaQpF; n9B3tZXjYqmV2RGp; ncA6Pj8MNqkpQwgR; ndTFAJVMCqW2LP67; pXt2jJKTq8RZPmGA; phMXPfRgx817F2Dt;
ptG4mzhLqrZj8Hfd; pxyvdRAQ4kZ2zLYa; q8kX7a2RhWcKHFN6; qLVpjytXZY6R1Jr2; qwDXKcNjAZ8H1dmC; rCtWwA2JPQZ3pfY8;
rY9Gv2CyzfZ7P1BV; rbxaknWH6TCB28jq; tH8kRGA3bph7V9vN; tm7TbJcgD4f9kZwA; tnXZDbYxavVh8WGw; tpmJV2jh7WLBK8DZ;
vGRdkypqAL42Bacn; vV3rCZJ87j1BaHM2; vqZ2Q3RpAaD7H4K8; wJtyv72HKfYCzPRg; wbmNGq93nM6kXxaA; xYkhL6pQbtWVzTKC;
yTVwhD6Ag4jkWKLZ; yhX7TfqckJgdFGrY; zFwNZC1V7GfTangW; zV7nkwpMb8m3dLBR.
