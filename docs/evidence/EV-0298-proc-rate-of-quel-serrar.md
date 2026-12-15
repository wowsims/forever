# EV-0298: Proc rate of Quel'Serrar

- Claim: Quel'Serrar 18348 puts Sanctuary 22850 on the wearer at 2 PPM, measured, rolled by main-hand hits and priced
  on each landed hit's weapon base speed. The buff is up 30.8% of the time on Hyjal Summit boss fights and 36.7% on
  Barrow Deeps ones.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006: Hyjal Summit, Barrow Deeps and Onyxia's
  Lair), the reports under §Reports: 536 for the rate and 725 for the uptime. Each count takes the stream of every
  wearer of Quel'Serrar in its reports
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The 2026-12-11 hotfix push falls inside
  the window and leaves Quel'Serrar and Sanctuary as they were. The reports are other players', so the hotfix each
  player ran is not recorded
- Date: 2026-12-09 21:37 UTC to 2026-12-13 17:40 UTC
- Pull request: #1560

No rate in game files. Sanctuary has no proc row.

## Method

1. Run EV-0136 §Method as the sweep analyzer runs it (`analyze.py` version 22).
2. Leave paladins out of the rate, as the analyzer does. Keep the lone white swings of one-hand paladins as a check.
3. Drop the procs that land from 20 ms before to 50 ms after a hit the count leaves out. Drop the hits beside them too.
4. Drop the stretches with no proc where several were due, where the sword was swapped away. Take the swap drop's chance
   rise back out.

The scripts and results are in `requests/forever-quelserrar-1213` in the log parser's folder (`procs_raid.json`,
`uptime.py`).

## Rate

- Proc: weapon proc 22850 (Sanctuary), a buff on the wearer
- Rate: 2 PPM, measured

759 streams hold a wearer. The logs hold 48,571 applybuff and 27,864 refreshbuff events of Sanctuary, 76,435 procs.
Step 3 drops 255 of them with 782 hits. 76,180 procs on 1,143,709 rolling hits, 375 wearers, 548 runs, 35,246 minutes:
all hits 1.998 [1.982, 2.013], a chance per hit of 6.66%. Direct: window [-20, 100] ms, median 0 ms.

| Rate                 | PPM   | Interval       |  Procs | Hits or lone units | Wearers |
| -------------------- | ----- | -------------- | -----: | -----------------: | ------: |
| All hits             | 1.998 | [1.982, 2.013] | 76,180 |          1,143,709 |     375 |
| One-hand white       | 1.937 | [1.906, 1.967] | 16,885 |            261,496 |     363 |
| Specials             | 1.972 | [1.936, 2.008] | 11,466 |            174,454 |     375 |
| Paladin white, check | 2.215 | [1.943, 2.481] |    151 |              2,045 |      37 |
| Dual-wield white     | 1.496 | [1.231, 1.779] |    332 |              6,656 |      19 |

| Class   | Wearers |  Procs |      Hits |
| ------- | ------: | -----: | --------: |
| Warrior |     375 | 76,180 | 1,143,709 |

- Rate: the specials rate's interval overlaps the all-hits interval, so the rate is all hits rounded to the nearest
  0.05, 2 PPM.
- Measured: the specials rate checks it, and 375 warriors give it with an interval within 10% of it either side. Only
  warriors and paladins can wear the sword. The analyzer leaves paladins out, and their white rate overlaps the rate.
- One-hand white: it reads 3% under all hits, and its interval stops 0.015 short of the all-hits interval.
- Dual-wield white: it reads low by its hand labels, so it is no check.
- Trigger profile, as a share of the white chance: Heroic Strike 1.02, Revenge 1.04, Sunder Armor's landing 0.93 and
  Rend's landing 0.99. Shield Slam, Thorns, Rend's ticks and Deep Wound roll nothing.
- Swap drop: 4 runs, 36 active minutes, a factor of 1.0001.

## Buff uptime

`uptime.py` reads Sanctuary's uptime on boss fights in the same logs. Count a fight when the wearer's CombatantInfo for
it lists Quel'Serrar. Leave out pulls under 10 s. Take the buff's time inside the fight over the fight's time, pooled
over fights. Count a buff up at the pull from the pull. The count holds 740 wearer-reports.

| Raid         | Fights | Wearer-reports | Uptime | Uptime on kills |
| ------------ | -----: | -------------: | -----: | --------------: |
| Hyjal Summit |  6,663 |            431 |  30.8% |           35.6% |
| Barrow Deeps |  2,497 |            307 |  36.7% |           38.3% |

| Class   | Hyjal Summit | Barrow Deeps |
| ------- | -----------: | -----------: |
| Warrior |        30.3% |        35.6% |
| Paladin |        36.9% |        45.4% |

- Onyxia's Lair: 7 fights of 4 wearer-reports, too few for an uptime.

## Reports

The rate count reads these 536 reports:

1HGZYcQhz84CF26n; 1LZcNtvkhdX3qxVr; 1MFv8hrNqcTYRp4V; 1MkFPT8pAcHwtJDj; 1QrbRXNAzxWP2LB3; 1R7cdrJXMKbBAYWw;
1VDrXg43n6djRaqy; 1bRPfz9pA8dcWmCa; 1mXZhTQRbt2GqMgd; 1vYA734PTnjh9x2J; 1wtjKhqMdWV8Brnc; 24bFZcV68KNQHBWP;
291XYrR3VNATnZy4; 2JN1VFMmZnDQWLHy; 2Q69MHVwavzdh1J7; 2TXPp9vqytzFCD1G; 2YwTgxBhPmNCJ68f; 2kYfrG9QdvKn3hjy;
2nP4R6VJBNrDLcY8; 2pmdDF9kRNLAZfBG; 2tP89ZcThDa7dNgp; 37nDBajTFmtbg9yA; 38vfYXWk1QHRgAqL; 3Nhy69XCBG87FLpm;
3RVL19CPq8ZpWTx7; 3YTM9RnLjJCgXthB; 3ZBaXM4cNGwDxjYA; 3ZnHTWmAv9GJwyaf; 3dzR6tVFKNaHYPWX; 3nX92gNrtkZM4bWf;
3qjLrRgHYQV94ThJ; 47DQkTR826gjMaAd; 49QMPcHpF7wK1DaT; 49aNfmDvMrhdYFC7; 4Bdf9FkPWpm7zqQ6; 4BfD73TGac92mgAY;
4QgWLYyr7HjxvzKm; 4RdfnpZc2V96gMhL; 4g2dQjPTh9yKAaWN; 4qWJzpnBd7HcwM1Z; 4xPAgwcT83WN6nLp; 67F2HMtpGAX8Z3WQ;
69MrwjLm1ZNBdv4F; 6FPMfh3kqg7R1nyx; 6Jtqr1LWYTCAXjkf; 6Pj7gc3FyQh8BnZA; 6Tx29YhmLGtw7dCb; 6VQbgmB1xFXyRMnP;
6a2AYNPjMvtQ8GxH; 6fkcBqMt3FPAr2wJ; 6gbyXTFnrWCh2H71; 6gmXrH1xvwaNd7cQ; 6q8hdTkbVPNM4AnX; 7Ahz8DMFrPNpqBRt;
7D2QvkXTntg1R8xN; 7NXFRj2BcArtPdkJ; 7PRrwVbT43HnJjha; 7azHtchRnwYPpFXM; 7cP1gXYVxNvQF8nj; 7f3z8YCphBPRWnwa;
7gNvF8xQVbLMHaf3; 7nm9rGtdCzRTAqXw; 84WvrATKk7RBgpXY; 8DQmq1fpLt9rP3TR; 8NKJcMm4z2AC71Xr; 8QZgNcCLYPmz2AV9;
8YCXJx3HdRQNFZk7; 8YDFRzQ4cBZWMvXx; 8m6wGNf2c9b3FDM1; 8qKHWg6RcrCNLytB; 8rCn9jhqk3pAW1Rb; 8rdbjTRxLy3BCaFH;
8wYzkv9XVn4jJ3qm; 8yJbpK2qrfQcgTk6; 9Aw2zaM1QXLBVfyj; 9CG1cHLN748bz6nM; 9LGhcJQFYnyCqjgW; 9NTgQhqbf7JtGpWL;
9PQVFH3qnLZCbwvd; 9RdypbBkzFPvQJK4; 9RyFHX1rxqfMmjkT; 9THRPnFVvbp6YrMw; 9aXdNZfQApBYrRCF; 9anqpTCyrJGw6YkW;
9nDrkmLNbRgMZBJF; 9nGC1m3RBTfrLDq4; 9qWNBTHYVCLKP2cR; 9qc7hjMXfJ2WHVDb; 9wytQdjYRnNf3DpA; A1vpPjk9aNVdZH4f;
A2MHyhC3v1bnYFtD; A6zKPmkMhvDgwFXN; A8Q1JyqpLhDwfrzC; AJ3CDjan4YRN1zBk; ALBNcFr1tfn7M2T8; AjgtBpFxdhCLrDH1;
ApTt2myLDhCGgv3r; AphvgYmzwBcnQJGH; Atwc7fF3BqM2jVGR; AxWXrcRPZFpdT2jn; Aydk42FRG8g7LbvH; B128gRyGtkLQDAW4;
B4yJnPtmp2w7FaVL; B72ckHC1AnThQXzf; BHKVrZ4PhmW1wAbj; BLAYfz4cQgmMNFkD; BhnrPjbpF8fCQkAD; Bj2JqaWKgDYQM17L;
BrvJkaLAKQ64zmPn; Bwq8L6jJh9xHQgRZ; CBPQjxNfVWHTh7nD; CBTAYh2XkH3Pt7zM; CRHQ8D9FAgrKjmfV; Ca3PbArfcHKXtp1J;
CaqLBDwRZmH1f39t; CdrWALmNTJjb4h96; Ck73JLgmQ2HzXWjF; Ck7cj24p8JPMrhmV; Cr1Z8mVgaqAMfv3F; Cv1nMNZcTV9BGjra;
D1rkAYc8WNtwvgXK; D4a1zHmJWdcLYnG8; D7nXmBAH8vQpGaL1; D872dTq91VFYCynL; DJyLHa6AvdNGWRxK; DLjx6vyTaczJKHMq;
Dcgb9pxmfWnvqN7B; DnkrwC4qGMxz1XLj; DpfrAzCdgxWnv16Z; DvpHmacFrzjRq9fB; F1Q9MaJBGYW3w4KT; F2AazGxwT74phkMD;
F2DZ3zy87m9fpXWC; F7CTmAn3qg1abphv; F9zdtJ2cvfNgVPjm; FKJCm7hnxWQzTybr; FPWbZQJpMjRrDNB3; FRrhgkYzBJXKc1M7;
FZVdtYRq31gQjGWK; FdWxDPLq3vnYMgAG; FfmxcXyvrw6CGABk; FgRZ1f93VbzYcrKW; Fhkwxgnp4BdRPGKC; Fpn2QgCMfcZJT8AL;
FvbWmdaQyNcBMRnw; FyWdkctwvMbqAXKg; G8tMpgQKkmLrn4CR; GDLcJ3Vmgx2dBkKW; GHVAYJg9vz8bwkXa; GLzP1pxYdtD6jvNc;
GVPgLq8fjF621zMD; GVqZd4kC8QtBWPzA; GXNjFwMYpzbrHa31; GpT9zXFQv6qV24Bb; GwzKPjJk3hQWqpZc; HAtazfhB28nMbVZF;
HF27NLjDP4q9YdCb; HQ9hfTagqG3nkYAR; HV3JDKYqGz2rvxc9; Hbm8QhzqBCdDyWkJ; HhTcwjM3mBQ7fqW4; Hkg2CA6Qz4dVLMm9;
HpFTt2DVa8jd9fxP; HqZgR1npctadzVA2; J2dtmDfVyLCrcBvw; J7Ffkc3aXb4RAwjz; J8mDdnKrcARPHzTB; JBLgRQ4NKzPxWpyv;
JHhfYDyTn6jXMkKa; JMv7qYN8R2rF4Ljt; JPCnTdHtMXaWjgby; JfPy6hQ2bFg4WVn8; K6BtDzq1rX7y8ncQ; KC2bRpDkLThWJ6MV;
KVPv7w3M6aqrypz4; Kc2kCpZqDLax1yWX; Kcj3mLDChVYHkQv9; KtX9VHJ2NQZmRMdr; Kv7tCDANRjHGwpfx; KyGFbvz9jTndHtZ6;
L1Y6cgdHJFTjvwRC; L2cHCX9NYFtBDvn7; L6KPzFAtHNrXkCqM; L8XHz26Z1VBhwTWC; LBnZdCxTV1kcF9Np; LCfVY87JA9nKczyb;
LFJtRCNAgDzjaX1n; LHh7DN2B3gWpm1Xz; LHptawW81N94YTDm; LKChvDGwZTBb7J1W; LPHY8vjaVZhTC6Rf; LTp4k7VFxctj6y3R;
LWTbCVgxDF1jRmvc; LXqZnMJKvtDrCFA1; LdAZXW8JBnC9Dv6a; LdGkF1b26jhKpJqR; LhdzHRxQTqrMafj7; LxwcnPTf2CdF3QbX;
LznPtK2rZabDv7kq; M724Qv8P1pXFJnLZ; MAVm3zQZRhPa6jgw; MBay19Y4mqLfCpjT; ML1NGVkrWRhgJ4xX; MXPRz2JZCHbykNTY;
MbjJHVRtDN7qf96p; MdaZVRQhHX2Jpjxv; Mp1CH3vXPZQR96at; MpFKgXBwP7j1RnQN; MthvrxGYcJZ1bCdy; N2pjW7XkfgGP16zJ;
N4PFHb1y9D8pxc7k; NA3hQqRxGvfrKCPz; NB41qcMndVaAgZv3; NFXHGr1RqbB26MJC; NHaV6zMXchwmTgqA; NLVCfJd74bgBmr9Z;
NP7HkafvtmKGw8ng; NVjGn6q8fWpPBwz1; NfqVQRXtkhyCvjM4; Nfx3JWTgrvw4cHmq; NmqMDzFc7aTCjQWb; NntPDaTyH3A2G9Yw;
NpnTwjqc1Pyh6XgJ; NrgfXc7jHzYVtZ6L; NzRqrfmgb1vh4yX9; P1kpDAFnTWcxzbY2; PG8TvMhnQbANRzHX; PQADnXa2zt1dKMkR;
PZ7p1RNdFX4nQhxA; PbYMBAtQ2Ga6gyVw; PmApxyQWh9M2gHnj; PnAKBGtC6aWDQxb2; PnXvjBKAcWQ7MG8m; Q7FgWfw6KkjzMbd1;
Qc1Kh86G7Zdy9rgt; QdcvkXh3z926mAWp; QfJ6v79dhACpnZgH; QhtXJM86CwdG94yZ; QpbgxCY2DGJn1Pkh; QtAWxc4wXa7b39CH;
Qwnf86NdGbhjkPL3; RL1Wjp8txQchTD7P; RZF8LVHBbK7jqWtv; Rb9ayMJ2qLvNcXfB; RbhMp2zcAaCF1fNj; Rg8CGJ1LdAnfW9r2;
RhDn4wcky6NgbFC8; Rq6zrKWbYmvgynAL; RqABkML6mvNtrpb3; RqJxpC6kM4329KjG; RqMNvZkzWt73ra29; RtayYpVmkGZJjA89;
TGN43rVQf62k9PgJ; TPX6mpqQHAyKjtcR; TXtZLJH86qCjfQN3; TgKfRqBpJWZGMQXc; TgaDv7KpzNw2kQd4; TpdnK1fvb3PVcgqQ;
Ttr7hjq8ZnCkPKa2; VNcKD6MjJW1pd7Lq; VhAwrcWQPG3z19R7; VhcYWTz7LrJR9fbd; VmTQdkJbZfYj9BNG; W4qtDyNjB3AK2xGp;
W6BAPNLXm8xfqcgw; WBDhtL1AJPkVYNq3; WBX36v2RZDA8JG4r; WPgrmRL14H8TdYKC; WQMC8zRZNYcGABxd; WRH2DfBKmNVcatF8;
WYGyKhkartbNAHvB; WZrGa9fc231gnCtJ; Wh7yLRQ8rJzax9Tw; WjdRA3PaHYnMmyrp; Wrm18cRB6nLMDGfb; WtpDGZCb873RjQF6;
Wv1Cwjr8QHhtqMnG; X2z1vMQxGKHqJBWV; X4VnNvyHDZRfQaxc; X6mnP3hYLr9Z7jNw; XD8GBRn3jMVC2q4g; XDtVN2zp3k6HbFWY;
XHwd4gTJ7hKRDf1Q; XKWGfhBH4LaFCAbq; XR4GTMr3n8WVYvfk; XWbCJA9whpLcD87r; XcyrVnA6YG7k2gfz; XjW6tnhwMy3aF9vA;
Y4QNdhbMA731afKH; Y7LAaRqpdN6kDB31; YH6TgBnDA1pybkQN; YWzCTR4nhd8pcqyw; YZm7Gz1vfcHrdpXN; YydvnWpDQBAPRTVj;
Z1dny7WaNV38kcxG; ZCH8axd3LqABNvc4; ZDFwMhp3dmfKHGAz; ZDvgtPXCH3c7BrW8; ZbrX62tVpdgzLQGh; Zdb4xDK2yL6YBT9z;
ZnDypG3XwBaFR8WH; Znv8jqrdHx7gT1bw; Zq61bkXCP3jFrKfm; ZvbhwzC3LxdjQ7q2; ZxqgLTCbArK9w84h; ZzV3Rp17w68yAMgX;
a2vKR31bpQcnqFy9; a3bAV1FPtqT6NMQn; a4FcRW7hZATjCJ1P; aBXMPyx37brQtz84; aKVvwbL4mZtRrHT6; aQJw1CmvDrGMYx7t;
aQg9XdYnTLtjNBJm; aTW7NBALZP192DQf; aWZm6v1n2XDBJFRp; adFGpRK8Yz79VkwA; aqRnrYhzLGMVQKJy; ar7p369bXHgT2vMW;
bACPfjd4nQrg3DGx; bG1txknD2ZRjNXC6; bHmKdQVcfp2XPYA6; bKDgQfd98wVY2qXM; bKkVXyPRtNLG67HZ; bMnp3aywD8JQdxR7;
bRkXjBdNaGcmJQzf; bXr3B27PvcNxpRqV; bp6Z9tXmTNPrBKwd; bzBqMKjWc8DQLNfa; bzMdCALTW9vptRXq; c7RJNaGT3zy6w1Xj;
caNqWGdmz32fKnyg; ctvkGaXw6pVmACzM; dBtLWkAgxbDX1QFw; dZ9AxTmcDwaGpKn8; dhC94mgW23njbN1Z; dhFVLpA64ZjnyGgP;
dphB9kjK4PAyDM7a; dtQDHB1MfAmxvnGL; dzFVYMTW9bq1Jfnw; f1Znw3qhd2MKjgD9; f3B2VFrK68mDapvH; f7GRQzHXyw4aFqDZ;
fDZRAg7XJvFQqVz3; fFdLGw3cCXpb6m48; fVGwdn7Kar6hCjDx; fWadnDBLk94xCg8T; fWphFqnw1caZJH7V; fd7K38WwkJF2VRm1;
fkPKLWBQ9YxwmHtV; ftcdMmrFaWpQTY7j; fw1yMTYbxAh32GXZ; fzZJ7MCAPF69Nhya; g26rMaTRZcnH9K8X; g8kjRwHqVz6GdQC4;
g9zTWhMa1DYkFbpd; gB1vhkZ98rbPLDMt; gBLyjdJWxtc7k6nZ; gCLfA1p7rk2Zj9cF; gGw8xq24KH31nj7Q; gMzdFtYB4yWnDArJ;
gV1GvLFb4dRKaYqn; gVwnhv9CBWZxT7jN; gZACatkmbP8fN4rx; gbR24dLKJWzD7Twv; gbtFdjBqhxGwYvRQ; gdxMvNZ2XwWhpc37;
gm3GzAvVJRLtc4fk; gm8ZtqdJbrLhT3YF; gvZ17cJVB3bm9KW4; gwz8xdmVvBL9fFJK; gzb6TtARrv2yjcnP; h8xFWGYNRcpVk9gL;
hF3nMZTARpGJ1248; hFf7V1mqGx9bNcPZ; hW3wHYbPfngq4Q6V; haRBt7JDdKzZN2CH; hdCAr1bD8tWPfkK2; hxcp1RvZYQa9nbr8;
hxw9A1zyXNDdbmMG; hzf742w81FWPZ9an; j17kADZHRfmpYWny; jFQaPkmVLpwtvB4g; jFrqxCgk2dVvy6GN; jGmQwB3fyMD7nYhX;
jLW3zrY9yvfHFK1d; jMFrHGT2vNawLq7D; jNmXWhrZMVy8CG14; jQRCHnrwfgM3ayXA; jRKhVk76wZt1gz3b; jXYrdxHv23V4RPGy;
jaNYPWM61QVXkdxy; jaYrPbLRp3BQ78xV; jhFWDr2mQydJ6ALC; jhPzgLFcZKrwDC2k; jmhBr7RA1cNaqYFM; jn6RyNJAYmCGXcz4;
jnLMJwxWZN2mYkqV; jxGT6rcL1RJPq7k2; k17rVPhH2BabjRcT; kCFpKBqHbNLAtPzg; kFzPNRLDXTwm9Y27; kHp6PnxafKq1RLJb;
kKQp7TYMgd8RmLG6; kLhTaX2BRpr98ZDC; kTpGtq6X1aQjd7CJ; ktQDAm8wRXfLYG7Z; kvxWm4L1bXTV8zZH; kxGCLX1KyjpBDVaY;
kyzfTAJRhcD7G26p; m6drDjWxTG8zaLFZ; mJVwcQfNH9BrxgDp; mK362nqVAXBp7bfh; mKj3cL2BvtTkDW4g; mMgYy3HGJh248AqR;
mNdbnczvF8DVaT7Z; mRX7gdQb4HJCWDYZ; mRfd9Ma4ZgYWnhDT; mYtFKhjdTkbwQ8vD; mcKdAG9taXVvHRLy; mwaRTPWFgfGLDzZY;
mxcH48wB7ykKfp3V; my4DbNpCrgz8a6jT; mywpPTz9CLtMQXDK; n32TzRHaP6QF8AgK; n7xh6AB3cRQymHJV; nAFK8TdDhcLCQ1yJ;
nCaTGbhPB9gv36F7; nH9x8VqdCjmpMJWT; nHVyqKJGYfM1NbFz; nLXCd1m8bQ9Pwt7D; nTN4DPJpbG9rRMCm; nXRqp3gmGQA7Wdky;
nYfGh62rKRXAHFZW; ngvMB6y2HPfZzcwx; pF1qvPJyDLxZ6cnz; pTvxQwcAaqdKRVn4; pcA84nFVXB7ka6Kz; q63nYZWdzTp7GVPj;
q9KZyrQHpfj6G4B8; qChmW3Mj1n9XAPvt; qH8TyC9kLYw4t2BW; qK14wRhP76jVFYyJ; qPNr1ZvaLm3zhn4C; qTCpGv6BNJ21ndA4;
qXMbkJCmDAtTwpBc; qY8VbFK3GrRxJnL9; qZjgT7ANK8CFMdpw; qbKF8vCdThAZ1pL4; qdL83jyRBcf1YFkQ; qgXjkP8mYRGKNBbW;
qkXYVpFW4vJrjxCz; qt78YVxjPHNCKrXg; r2H1Z8Wn6gRw4FNX; r3qjxfahpb2mYLD6; rBkg1Wqpxb39Ym7d; rFDQLc8jBbg6w4tM;
rK9RfxwXjFcHy182; rKbzcpZgYV2P3FvA; rQmhFazGkMfgAL3P; rXVvqZR6gL2YcWKt; rXzVyYag9DhZcd4C; rfA31XzWdgpyqT9B;
rfjxWJMkh7azN8Vm; rhkMxpm81ygGtP6a; rtpgvLkXT1Ph2CfR; rvkY97zfC8Q4pw6a; rwcMAxh2Gq1z9FJQ; rxNFDt7J2KayZ6vC;
t37P2YyfkTJXr8hC; tCTX9v1aZ2Aq6Yzd; tG4WPX9VN378C2rh; tPbAgkh9L3qT1YD6; tV3g7XGJkZRAvLm1; tWYqFpPDm9VzbrJ8;
tWykxmvNnQYpDrgB; tY3T8XMzQjpRx2yK; tYVBqwGAJ4f9FPyk; tbQzhy9FcDgdA8qw; tvdcjX4w6M9aCG8T; tyrW4wL31k7ZJfqj;
v4tKBhcR7CVPWynk; v7tNCVDrJ8mBP2zq; vBahXzJpRHxFTWGq; vQCtLcPZTd4jAgDa; vTzdfjQPXyqYDgCc; vdDCbJXGaKmVBMrq;
vnfQjb3mVyJLBaNz; vrQ2JpXKyHbfwLtg; wDfV1z3NMxrHj92p; wHYf1h7qba8C6PVK; wHqCGfmMznxJYAbP; wQANaWdVB37k9h1v;
wQLC6myWHpGZjdRX; wQc4x7f6WLm1hrT3; wTP1MhQC4mcvfrVH; x2R1BMV6cLkHG3TX; x6hMrgdGJLbWZwcD; xAaW7JnhyGPTZ1Kp;
xPAZ1YLBKRnvTQak; xQn4gXFGrpJV1awh; xRqcVGLMb3XHydaC; xWF142TjaRncr9vK; xWNQPcKbjTaMLp86; xZQJYtm81cB3TdvW;
xfkwT19bWyDNdBr2; xft1LMV3B8nPyhcR; xgVtY2cKFrkMW4mR; xq3v2mgFzQyn416J; xyHtkgwpZ97YRrJF; xz9KAVMY2yC7DPav;
y26a17nBAQ84PMqp; yCcrfxAbd2mhDW6t; yCfJZ8Pr73waWFzc; yGNA982fdZKqnRaT; yJ63RH7pBwf8NLG9; yLQ9JvWpMG4mTwzH;
yNYDQxdF16qfkCbT; yW1vthAzkPn7aY9q; yXz3vFkfAxd9qM2h; yd4MXn1J6xLHV7cG; yd6PGwbYmxB8nrzX; ydPaCJb6k8zNRpTH;
ymWzxT1dkjHFYLAG; yrzHwqNZvYJcdBfV; yxzqPtKb7c9B4FpJ; yzcH6AT2F8nvtmMb; z67vWRabMP43qCNL; z6Qkmfd2MRqJ73nv;
zCkyTXhJLQKn36ma; zFZXpbCxJmDt1RWr; zZGJnk12FRXpxBLP; zat93fpTmQkFbdhx; zd7ADjGY3nmqg1Fh; zmJpx6D8cfCvPrB2;
znADG3647ZTVxgqY; zraYvwDd1KCBgj63.

The uptime count reads 725 reports: 509 of the list above and these 216:

1AkLKc6xGCV7MhDP; 1BY7HkRDbmgwK6FN; 1BdxV3jMLaJ2vrh8; 1Z6aTxpnmPkCByrM; 26cq1fFHWpDL4GJx; 29KvfnDNgQx1bjaG;
2gKkM4C839ZYpnGv; 361gjvYkGDyaRqtC; 3GcdBja6vgp7KR8m; 3ZGCaBYg8VjNyvr1; 3wzFZJLqAk9YDCNT; 3xWA8CRNKLpgrmcq;
4ARtPxW2KCMBdcgp; 4ZrKG6TgLdC8Jhqk; 4gTk3vL2PYdwCqBr; 4x3YfB7HCWK1tpqn; 67NJmGtqYv8k9abR; 7AawF2rJhkztBq4m;
7Q6C3drRa9zpvJZ1; 7TNwnCabX26L9BAV; 7cR9xrGLqw21JW6A; 7tzxkwhVjrCyJW12; 83CMKjDAaqpnWtQV; 8CdZ3QLHbT9grXqV;
8G3ab6cmQrXYfPKd; 8mFVA4bDQL92wH6T; 8wg4DFJmMPGh37kr; 91XL8gyNCmdVRfBp; 9DCc1LY7TW4KnyFP; 9Qh4ykBPYTF7CDAq;
9VCGQq37H4bZctRJ; 9nPW8fBckTHKQFYy; 9pq36DG2yjnMdHJh; 9wYTjbPav1nhNmzx; ALy6RdhbCaXmW8jJ; AMx7DfrPWhXQdkwL;
AVTZgwy1GdkJqWP3; AfQkvYraNgZm93X2; Az236ckWqwFyn4gL; BT2kCnDFtdHycAfK; BXPdkW3GLyf4bHVh; BtHm381R9hkqMgTx;
C6abxZrVKBmL4dv9; CDbKY32p1nRytFmL; Cf1BtR4Ah9PQmFDd; ChdGqaF9XDWBxRmH; CqbjKYHgMdyzN1V3; DKPc2MgH3twrQ7Y1;
DN7WzfHthRQJFkZ4; DWKtAMjGmw1xfJk6; DY4dbNyHk8QXBnzK; Dj1Yr6ApcGtyWxVR; Dp9aMvxGQ342qrH6; DpCTYJar6bWKm7HP;
FKxkC6WwDAbjmqXc; FNdZQVBG9DJKaAzt; FPgkRYGyDK6J8wqm; FmzYyd7A2BMWk18N; FvPCrwRbZcDxYT9a; G3Q4vK1ZBgFxPhrz;
G4Bq81vFRDNc7Jwp; G4YHbj1yDZCpMtVW; G8rTYFVD2Z7PQKnh; GBPbxtH7rDvAVzqL; GZr3gatfBhbQwvz8; Gyqxj1grL2NbmzPk;
HPr7fbXJTvpLdwct; HT3XFCmtPjnxp7yZ; HacPf8jZXrFCkgbh; Hd2Q18bqNpnhAPmM; HrKvzRLncbdGQk19; J1hzHcrZTAmgB8Dw;
J69fLAB4yDQPTWY3; JTtyGqLfa8QrbDHh; JywbkjpCN7AxmzaM; K7jzbRFpNq3xTD2w; K9B673ncP18phdZq; KNPDhBRtJY27M3bQ;
KP9RFac84AL1Yfr3; KbYAWPgmCGLX1kdF; KynjmXL1Cq3tzDW8; LCvRBWQXwjpVax3G; LKM2Ja7F8jpArG3R; LYBT2jbmz68p7aFV;
Lwa9QrKxTJG2vB6C; M1wWfhmNdbqVA8jp; M67CTRz94nfKY2Gc; MC2kdmJby91qwhKr; MLq4zTfKNjaWChYm; MgVHbcQ7yvpznB1X;
MrCK7adxWypgFfRN; MvpyL2CqWQnN8TKB; NFhtAX92wanqzpJb; NJFgxdhqRYtPk6jC; NcB8DYQCTZva9Ff7; NzWrF1xj7v3GkHaf;
PKy3NQ8d9WZCfVh7; PkN2j4pKB9YMvnzR; PrzqCcpFZBaWvh91; Q6t7kjXJ8vr9TZBW; QKq78f2Xk9Yn41Wt; QThVAnNdRyf2tYkB;
QXMqAbz1YLhxdZfG; Qam7zwDjpNh82xWZ; QazgqTXpvtZVFYMD; QvT8c9CBZGPVDm4K; RKNnWkgqAfLwxHmp; RLmgx3KzQp8NbjYG;
Rh3aDHGywcMB74kb; RjzGC9MZDnTx2FNt; RrW6gfMyNG9XVzQ8; RwA6zbhTZgV9HF7x; T8hMngkYBJG1qbRr; TLxnvdfHghy9q6rD;
TmLAxcdYZyGghrn6; V6yWG2PJXFjtfN1v; VhycQH3qwFf2C9YK; VmACTqnBxgwk2Ptc; W1Dqya7xM4KG9fXr; W3xahLZBTdf61ryP;
WADkN6Cra8MnYQjF; Wkt7qNwD1fdRTvxh; XDHJxTw3k7yLz1hP; XqckprH4fGnmaNwM; XzN3CHkcabTQLjW2; Y84VqrtmGyA2Ww9Q;
YA9JLxfaXKGCtkd1; YThHdz7PNZ9yGM8F; YZMQCfp8dH2LXG6K; Yv7JxwZA8LkMhcpD; Z6FpVWg9Bn1CJdzw; ZCGQKWc9NDb6df8V;
Zf1yHQzBjmWdVNR8; ZmNjXAGVMhY9J4g7; ZtLAzfVPRmw4Mk62; aG8BtLx24VFjCbKd; aRWTxJPn2vCp4mMc; aZTr4Qf1tByPMcGg;
an3x4bj7LHNRBX2Y; ar1Zd7WtHpQ4VR2m; axV7RN89pBk43wXd; bPyKNZ7RTLvf426V; bh7nHNBpcL3tqjCw; bk2Yt3HGvRDjB1KN;
brKkw6LP2HdxMB14; bzqtDYxVd2MGKHPW; c9rajbPDqKx2HtFT; cL8YMHfDNwbg9G1F; cva8pb4XxwHgMnK3; cz4hZGkbPFvgBn1w;
dGzKrt13PjnAf97k; dWGa1VDPgK8x9Twh; dvL3T7bcwBHD1nxy; dxAYzvwRB9yJ64GM; f34RCckNaxBhy1TL; f3hjPNHwkBqJ7L9M;
fDxF3tzwWTh7Hjbk; fM8h3VLNKP4TkcpJ; fNkYdnhtqWyDBPbL; fWbB6n7wYR3QHN9D; fcFCrAaPHWkx8vGD; fqBHxLT9M6rGZnjh;
fw6zZq9Vhvm8T42g; fwaRL4Yhyc8rXj6H; fzLqH2xcBrFdRQhM; g396dLPTMnqYZwKA; gNQjRZtkVT6y3LzF; gTJXjZYLxH3d1pFv;
gjL43GH7da1TXcP2; hLak2mjrxFGp78Vv; hZD97tJ83mXfYpgT; hZb9YkQtcgqXxT3z; hxVKWr2Cnmk9DYj6; jXTGJ9FyvkC4NghR;
jknBdb82aJ1Qtvxf; jpP7Lad6wAm3KqVW; kJtnhmqL8rARvFHy; kLdTNa7QwGFH9J2v; kNPpKQcBFYjTJ7q3; kanVptv7T4x3XcHC;
kxVMJqnmjHt4dzYB; kyTYRC4bGpqxvL72; m1akYdxvw3J2X8yT; mXrBQ1L7yMAnPbZc; mbJpa4d19whVT7Q8; mfcAxPnh9RLVtMJ4;
npbXF9AyLN7CfkV1; p2B8DwM3gjyhcQtz; p3vzjxYyB6PXtWT4; pAVZbJzGr1jqQdRw; pHvrCK6dJwVX7BAD; prChMK69HgzFZdwa;
qJbWQZ7Dk4zHygYn; qRQXDNTBYk1JP24W; qvJb9tWxMVNjwmkf; qwpDJaMcrhGV47gL; qz6c4QMvXkZnhLNj; rCDY7zLxAvtgKGNR;
rCfALBJpDvb62RGk; rnxXvYPC9TBy1Qf8; tX2CjnF3NvZkLGxY; vNnR8chM1YDtWfzP; vzT3wP14CfgjqyXV; w3bkJQT896v7CzXA;
wCGfN4YFMagDJx67; wCkq3MJbdz2WKmyH; wDq4rP7XmWYKh8Ff; wQ3zRx4FjdPvTB1n; wZDX1ynNJ6mb3dPT; xJ6CNwcFMP2a3b9t;
xQDh9mbkTrFfjtqg; xW7JpvHFnVTX8fZM; xy9671qXabtB8W3F; yLzKVBp8CJrbmjN7; yRwZqGcH74g6Xx2m; zXphJfxdk1qnZabT.
