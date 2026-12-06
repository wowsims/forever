# EV-0178: Proc rate of Blackhand Doomsaw

- Claim: Blackhand Doomsaw (item 12583) casts Fatal Wound (16549) at 1 PPM, priced on the weapon base speed (3.5) of
  each hit that rolls it. A feral druid's white swings read the same rate when each is priced on the paw's speed (Cat
  Form 1.0, Bear and Dire Bear Form 2.5).
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000): the 858 reports listed under §Reports, which start
  between 2026-11-15 21:57 and 2026-12-05 21:30 UTC; fights not listed
- Game build: 1.60.1.70938 to 1.60.1.71309 by report date and region (70959 from 2026-11-17 15:19 UTC in the US and
  2026-11-18 02:04 UTC in the EU, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and
  2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57
  UTC; KR and CN took 70959 on 2026-11-18 at 20:06 and 21:17 UTC and 71139 on 2026-11-25 at 20:48 and 21:33 UTC,
  with no 71091); 711 reports start after hotfix push 114399 (2026-11-25 01:15 UTC). The sim's item database is
  1.60.1.71309, push 114715; the hotfix each player ran is not recorded
- Date: 2026-11-15 to 2026-12-05
- Pull request: #1430

## Method

The count takes every player whose gear snapshot shows the polearm or who logs Fatal Wound, in reports from
2026-11-14 on. It keeps each player's own events. A run with fewer than 3 procs is left out, and a fight another
report of the same character holds is counted there alone.

A unit is the wearer's landed melee-table damage lines at one millisecond on one target. They are white swings and every
spell whose DefenseType is melee. Periodic damage and Fatal Wound are left out. A proc is any Fatal Wound damage line,
missed, dodged and parried ones included. It goes to the unit on its target at its millisecond or up to 2 ms before.
Failing that, it goes to the next unit on that target within 30 ms (1,231 procs). Inside the counted stretches 264 procs
have no unit. Only units strictly between the first and last proc of a stretch count. A stretch ends at a snapshot that
shows another main hand or after 150 units with no proc. Since the form's
attacks never roll and 150-unit runs with no proc are common for them, a druid's stretch ends at snapshots alone.
Killing blows are left out: they bring 145
procs on 18,430 units, and for the druids 7 on 4,231.

A unit holds one roll per melee-table hit. Judgement of Command holds two until hotfix push 114399 (2026-11-25 01:15
UTC) and one after it (EV-0155). Execute holds two until hotfix push 114313 (EV-0155), which the count takes at
2026-11-20 23:52 UTC, the time the push was exported. Shield Slam, Shield Bash, Thunder Clap
and Shank hold none. A Rend or Sunder Armor landing logs no damage and is not counted as a roll, which reads warriors a
little high. A Fatal Wound a main-hand white swing casts rolls the polearm once more (R-0040). The sim makes that
roll itself, so the rate leaves out the second proc of such a swing (687 of 36,023 procs). PPM is the procs over each
roll's 3.5 s over 60. The intervals are bootstraps over wearer runs.

## Rates

| Class          | Runs | Characters |  Procs |   Rolls | PPM [95%]            | PPM with second procs [95%] |
| -------------- | ---: | ---------: | -----: | ------: | -------------------- | --------------------------- |
| Paladin        |  600 |        448 | 31,469 | 544,652 | 0.990 [0.979, 1.002] | 1.010 [0.998, 1.021]        |
| Warrior        |   61 |         47 |  2,843 |  46,946 | 1.038 [0.990, 1.089] | 1.059 [1.008, 1.110]        |
| Hunter         |   66 |         57 |  1,024 |  17,499 | 1.003 [0.925, 1.092] | 1.021 [0.942, 1.108]        |
| All but druids |  727 |        552 | 35,336 | 609,097 | 0.995 [0.983, 1.005] | 1.014 [1.002, 1.025]        |

Lone white swings, with no other melee-table hit of the wearer within 100 ms, agree. A swing with any proc counts
once:

| Class          | Swings | Swings with a proc | Chance |  PPM |
| -------------- | -----: | -----------------: | -----: | ---: |
| Paladin        | 71,674 |              4,419 |  6.17% | 1.06 |
| Warrior        | 14,285 |                867 |  6.07% | 1.04 |
| Hunter         |  4,143 |                249 |  6.01% | 1.03 |
| All but druids | 90,102 |              5,535 |  6.14% | 1.05 |

The specials most units hold read close to a white swing's chance per unit:

- Holy Strike 5.9%
- a seal's hit 5.7% to 5.8%
- a Windfury Totem hit 5.9%
- Whirlwind 5.9%
- Cleave 6.1%
- Bloodthirst 6.2%
- Raptor Strike 5.7%

Mortal Strike reads 5.3% and Strider Kick 4.8%.

Counted with second procs in, as the 1.014 above, the rate holds by region: EU 1.01 on 374 runs and US 1.01 on 332. CN
and KR hold 21 runs. The rate holds over time as well: 1.04 for runs from 2026-11-15 to 11-19, 1.02 from 11-20 to 11-30
and 1.01 from 12-01 to 12-05.

The druids, 161 runs of 121 characters, priced on the paw's speed:

| Form                    | Lone white swings | Procs | Chance |    PPM on the paw | PPM on the weapon |
| ----------------------- | ----------------: | ----: | -----: | ----------------: | ----------------: |
| Cat Form                |            66,208 | 1,090 |  1.65% |              0.99 |              0.28 |
| Bear and Dire Bear Form |            17,704 |   720 |  4.07% |              0.98 |              0.70 |
| Both                    |            83,912 | 1,810 |  2.16% | 0.98 [0.94, 1.02] |                   |

The form's attacks bring 2 procs on 121,513 units (R-0056), and the Windfury Totem hits of a druid in a form none on
17,455. A white swing's Fatal Wound brings no second proc for a druid in a form.

## Reports

12RcD6Vf3aHB9JNG, 17tkGC3naHzD2X8h, 1DwJ8VkHM3RTNB6Q, 1g4ZTcRadp9YAVvz, 1hbJTBk4jCQNwMVq, 1hDZnFTMRYKkrz2X,
1Kn7qmzVA8jtMHyk, 1m2CnYKxVhJW8XGc, 1NCDTjpxMgr4cRwY, 1R92avWYCnAjtZbJ, 1T6P3BpJ2HnGdbxY, 1TzQmqNr3jFpMyK8,
1VTFbjgZwfQdkANW, 1W8vmwczLZBQhD4G, 1wqGR9V6QN8hckxF, 1Y6VjHNr9bpz73Qd, 1YkWXzJcv7MdDq3r, 1YNQGtxavZV8bn3f,
1zhcfqKQbapynNA6, 23FzCdQxganjHMGZ, 26Z8c9jHfzdhQgRN, 2cF6kTBYHf1ZNCAj, 2gqnHkrxvLcp3tYG, 2gw3GJC8H9Wac7VN,
2hRNXFZM1pLx8CHq, 2jJ1L8FPHzTB4fKG, 2Jk3cbTDhMW69QtP, 2kDTm9GWnACj1p7t, 2MmZyjb8PHGwxhqC, 2mNDdPRQjHZvwt6K,
2nAzYX4cy9GTFqkK, 2P96AtzDLQZKT3GN, 2QPxchpTdVHqJf6w, 2rxNB3LFPjqHwGQv, 2TvqNHmpnGhrBk7b, 2z3Zm8tcC1pjVvhy,
2ztdfwHnv4PgYAxh, 32jcraACMpBvTYHP, 38jQv6aLARwFNVXd, 39rPJyCc4djxkAXb, 3FtWxHcqnK1rNQwV, 3HaPg2Yktxrnb7NL,
3ja9yZnqT48LM1YX, 3mGrjYyJPxAD4FBn, 3mqXrtK8g6fJL7BC, 3nD1Bhczq42xVdtW, 3QrPdy82YazAVgMN, 3r4pzgfc172HvbwC,
3rtAL6CvpcTPgQZy, 3yfbHhapCW6RLVYX, 4328NbJWX1BKhTFq, 496axHmkqbV3wjnX, 4cA7dB1LRTJnCQVx, 4fahP7pcTmqNHBXG,
4FHCz2cbdn38DYKr, 4FNwTcbVtfaAB27z, 4FwxGn3j8WcKNLg2, 4gWymdJG9Brnp8xF, 4H9D7CjTRbML2Fcg, 4HZTp3WYcdxD1bQV,
4j6JbWqcmp8LaytZ, 4JNzCyHMGVxZknPa, 4jqtPBGdypmCMWhc, 4jrFMfy8PXaH12nt, 4mkVPX8WzADQaZRf, 4PAYhdwHDVr9bZCJ,
4zm7jA93wWyLKkGc, 61CKw2QP4Z8cAnpt, 637nhk9AaB1xzjGc, 64GmPaCgH7zwrDRn, 69ZyGfMYwvmBTznK, 6bc8TJd7rCkamNKG,
6BtxZXDKrfJd8gnh, 6dnFTaPV9QCzyRbB, 6DRN7agfxnVQZXWT, 6h3Q4wmNpgyzbrHT, 6H7VRTZYDwtnG2NP, 6hRXTC1Wg2bp8xmA,
6Kn4aAz7f2DjRqbk, 6kTt4ncRAg9x7mvD, 6L3jhqvrw2WAZ84g, 6mBnMWTLgkzyqGf3, 6q4A7VnkwDd9vNYX, 6ry8gpXHawbvZ2Fx,
6vhQD7WCbVy938wH, 6VPh1gayXBA4RHcG, 6WwaxM19bkXqJTpc, 6X9NgbRChJYmprA7, 6xygv7QnbRjLXGVf, 6yLwZ4KGzFBqhCQg,
71jyqFprKfH8nRkm, 71L8TmXy6DpbMr92, 71nbzXNW2aFBrQjw, 74zpA3Ch2T8QnG9M, 76hTbFxMqBNzKH24, 782JNDc1pgGRZxVC,
78kwbPL1yH3xVCMK, 78MYBgDFxvpyjRam, 7AWNrDmwPjTn3gyJ, 7bvJTpFxcVhkGRYN, 7dBrzHDjR38Mg4yA, 7f6qBaR8MbXGL19p,
7H198VZvJGRgQq6a, 7h4xYAr9pZFcXaVm, 7hLKyjGNqxRfrWY6, 7Jw9aGVA8CchtgNy, 7kgR1WtDBXJbdAYF, 7Lgq8kzNfW9JVPc4,
7nAr1hKHwJ6vZGTF, 7nZAbHw4TfyL1rD9, 7pQ9wR1JLfaxPHBr, 7QLC2Rrh4z39TmcY, 7qrQ4FZRknzXWfH3, 7QvmzH6KGwcDFaTL,
7rkQwV9K1GM4JXLA, 7w6K9CaDzPVdxhgy, 7wr2JMx9A38H4hZt, 7Y31FpnaJtXVcmB4, 7yPA4rnQztYL3CB8, 81cYvNPrCW9qB6kH,
82aGWzBbKRJrjN7c, 82WRcgHhkavZzxJ7, 8cBbjVH69X1C2agf, 8dcMnBVhKTDCGRP9, 8HawDdt9yCNxvhFk, 8k9bcMyLK7CXNaHB,
8KmgtfrVTJb7RLWy, 8nafFyTwpvHVAc2G, 8qjDvN1PzB4Y2yf6, 8t9LzG7F3QqyAcgK, 8Tn671aFXJrjhdvL, 8tNg9VWFMkDznQRx,
8VjNDt6mKxgGF7nH, 8vKV7bBZa9y6qTCP, 8wjpdW61BmYgTv2X, 8WYnVahjH9R7XZkc, 8yCajALPGZcmDq2F, 8yqDYcv32bd1pFxW,
8zfGr1RNLwap6Wqc, 92qRKyxBd1J8tHaY, 96YQR8ZxVkBF3aMr, 9ADW2vHLyXw7pQ8t, 9crtnYdDARx2BqMk, 9g3DPZVfnWBAJ2CG,
9g3hCanRmWzXFyw6, 9h6HbYzgvPcBnafF, 9H7Kza2hmZCP4p1g, 9j27v6GPTN8DFcxA, 9NjwrKLxdAcb7M6v, 9NQXGh628BKTgpAD,
9Q8YfxX7nHtdCWLT, 9V6D3RtBHQ1ZjTv2, 9WPZcwgqMKCbv6Th, A2GQnyktwCM6xd8T, a2NVpHngqMfmQ4AF, A3a4jf1yYXHvC8MN,
A6WaqDfKRzvkh1FY, a73mQp9hDvyGwYbr, a7cXW4hbkzP1VJmF, A8xPn4NY7pKF3jGQ, a8XqgZtcxWvkQ1VT, A9Q6kdxFvCKqTXHJ,
aANYDh3c8J1ypqFw, AB9mrk6C8vathbVH, AbaKqhVJ3WFRfYr9, acn9XWy4zbrVwLm3, AFZWTajkhBg62px7, agVy7TWq96M3JzHv,
AHJYqmyvQTNK14xn, ahz8L1ARWxBdDFCP, aJKNb3ntYF1h2TZM, AjqRkyrFd6twC4Yp, AKYqQ4Xx16PHypmz, Am4VcfHgjrPLFWYv,
AM8XrYJLjcD3hzgG, aMryPbnjXBGhYcRx, An7WXazDBV82Yxj1, anYF9XhcBftrJT7V, APdxy2JfRpQCY9bt, aPGvZfLnd3r4A1YV,
APMHcT7wXdVn8FfL, ApPcfKtbNYh9HLXd, ApPFMBmJR93KLr4w, ApxWdzF9Z4MRy37q, AqGKgBhXzVpmaYCQ, aqMwdKQBpZP7DA9C,
aQx9KTfVGJRA3jr6, ARMrB9JYb2D1TLZC, aVbK9JLAN2jghHQD, AvPMtryXhGL8KQ2k, AVq2n8apK4yMhZgY, aVRjFpT61ZAfMWHB,
aXZvLw3C4Mgck2Vf, aYT96qnWZkJ481th, az18LcyMnDd7mbXt, Az6kw92XB3CMjZbL, aZKTvVcCHLwhgXzM, B1cDXkYC2A6maTR9,
B2hbtw86fjTgdAPy, b3F4gYNqRXMDHvWB, b43N6LhGa1FjXcfw, b7W3VGcC8jktQwvT, B7ZdkvgFyPxpYh9W, B8YhdtQbP7pGLnqM,
b91q4xdLJYHKFtzm, bDwRk7Hmn1YJBVch, BFm724ahJxPNZDVv, BfpcnbLdkRMj8DQ1, BFQqx7zAtMmG2aCk, BFydDYPVnKX9WrMx,
BG1kbMwfP2jr3Jn9, BH6j3kCvtGnP9ypa, BHANCFPa2zXxYhgG, bhKfQj26zVmXA7Ta, BKA72CY9j1z6GrV8, BkQaqA8hbJ1nDXrN,
bKXf73a8Gpz2r9Bj, bLRDAwaGHQjk6XNr, bmNLMA1QdaPDkCp4, bMzRkjZyQa1wvHCK, bNkxmzvY4MqCA9Z3, bNWCzVhM6ryjQKtF,
bPxwBfaK2QJ8yzkD, BR2PhY3kGMgnjpFy, brC71n3mqfxQychP, brndt6yTpB4a1WLP, BwPCt4pW1X29vfQ8, BZ8Q1mHKCFJ7YTL6,
bzm28LPDGNVgQMKA, c2aD8mZyqWjQMJz3, C2wBnYjh8FNz49tH, C63APp1bwTy8g2Lc, C8pq4D79KGdvxNmR, cB3pMyxdFgTzRGZn,
CD1WAKJ6qzykFBcf, CDBYzKdjhtaMvRyZ, CDLX1pG8hwzNnH2A, cDqA68wHMpG9XtvQ, cDQFxX9b7rLMKT4t, cDWrgznQY8MZTHdx,
CDXBcPJF3GVh841q, CfDNqFp3B6ckZJPj, cGJgNwZrPn1yTXxf, CGyKpYWkTgBRa9Lr, ChaYqWQVZ2TDd81P, CHqw96kbVmMBfYtR,
CJBxmMy4q1DfVFH2, cKy18wzj3CBZtkN2, cL34ngQxzJGFqCDN, cL4k9YFQHtKGy7XC, Cn7WthHNB32Kk1qY, CNbvahwPYDL786Aq,
CpPArxJgh7VBz23L, CPRrk2XLqK7Qmzvt, CPZbN7c9m8dfvkAn, ct9mkWY3LAqPV6Z8, CTZt8hNHjrfMFcnY, cxP4dRgwnrNF371Z,
cZ9B6Ay3RDTWgq4K, czvCarjPbmVTKgM1, czwJayNn8RMj3mHr, d1n2g89fvVwtKkjT, d3pkvLRG6Xxqth1y, dbwYPRNg49Tnfzrt,
DcLMrgYCxfdA4pV6, DCLTGpKFrByH26MN, dDPKXpwfvg6jYbR2, DfW3wkMc9pRTmn6a, DgBQ9T7mAqZyfKX2, dgxVz1N6JjLk87Hm,
DgyHTGhA7pv3c9j1, dhxq9RTWzH8AKYPt, dhyVYnDZk9Fbr1Wp, dK9TAcBfjVmD2n1J, DMKTfAYNhH9tBzvV, dmZVf1a436N7qXFz,
dQhp3qBR1DYNtZLC, DrRyN6X8cfZwHQpn, drYNBpZP9tMqaJv3, dT937NXVwCcagZbB, dtqaDCLhXYb6BM1r, DVaTQ69bAdgR7ZF4,
DVT6QR9LJAdzYjfq, Dvx93yCVRdt4HpPf, DWNfnvmJVZqz3kHB, dWQ9gnB43vhNfjXL, DxtGXzKBj4RYhbWA, dy2ckNAGj1V8mznB,
DyCTVw2vH7qRWL3G, dyMbYxJ9DcvzRLAw, F24npWZRxtv8hD76, f2yQKXVPn9GM6vtw, f4d17rCkXY8JFagG, F4hAzynfL9G7TYBj,
F62aPpcNrxbLJYDG, f62ma3MAjYG9vXCZ, f6HGnWcxNgk7MZJa, f6Q2vmDkJ7YhAy9H, F9N7bqf2pDVw4cQC, FaftjB7bh8QDApCr,
Fb4KMWBYVcR3yxhz, fC7DRtA3rHc9PWmX, fFLqRBygmYJKPvzn, fGN4YpAdHJgVTy8D, FH6jLBmJTbNWwzrt, fh7tXKrzyw12dLW4,
fj3y1RPpCztZQVY9, fKzCAB8gQb7ZkqYD, fMBa8pz9tn2jFNg1, FmqDf9VR7r1x648t, fMWGrVYBd68yQcqN, FndPgtwL4CJxj6p8,
FnJqWC7tP3HMdjz9, fPG9nVCA7wjtQ1yc, frHJT1YPvBQ4tc8z, Ftcp73mGVJCdWPkY, Ftq8MzvYK2gWQZxA, FvjWRMV2HA7gyx4p,
fVna1J7pmhYwtNvc, FW4fr3C7QhwApyYP, Fw9hrWMc7tQ6yV3v, fwLdpTX23mjq1DZr, fwWBJ41mC3t9cTHj, FXQ9akvH4Ng1z3Th,
fYHBqdnpPtLhry6K, FZhPQAWg43XMqHyR, g3fcQMTzr68WYqdV, G3MKhXHCWgkdZ6vF, g4nRXmhyTA29Hw1M, g62PyVtcFDXnHLxG,
g7zVt3dhpTPAXBJF, G8Mh4Q2ABLrVzH1w, gCNJvmhb3MKj9WFc, gCt3XbAMRkNpxYdK, GdCbcR3KtaYxqn4D, GDnwKd1tvVZLxqpA,
GDqXVwJa7r3P8bmA, GFfNJbdwChtvLzqX, gFGN3tBAJxvazmhd, GFNJX9DZwhR28mQ3, GFVPBz7Cym4cJ8hp, gGhcATf1L6mPHZ8v,
GhrqkVf4NKXBdL7w, Gj27QmD6rVKBwbRq, GjHhn9dbmPtxc1BR, gJNxkpR8LyrP2hwF, gKN1zGFtq3r8hcbR, GkqFpyv8Kb2wNa6Z,
GMLNk6xvgTqpabrC, gN31xyYdMPCb8GJc, gNHA97Yt4JqMvm6L, GnjD4gZfcd1F8RVh, GnZdPBVXFW6kwp78, gNzr1nRhPbQ4qVXM,
GPTtQkqnAVBr7pw4, GQ4p2fmTPCcW8Ky6, Gqvf8dNR3mpJQg2b, GRATFpytvL61qZWw, gT3zDPraq8KMxH6b, GWd6KzRDNgc387yt,
GwMYn4PRcrkqTBbv, GxDzk8r3aFtdwLTc, GXR7nt6ZCL4DQzxP, GXw2BAjbtRHv9Fr6, gXZHKQnk12CBmfRV, gy2KTk3qJMLbHXVW,
gyFRwvtkazMBdWYH, h3mRxQcfMbBVt89Y, H4k8ZBDzVaRXd3T9, h4yqpx39vN1TQ7YJ, h8tc9MLG74T1BPdA, H9MpJckPLYbXRv37,
hA4LT9ZnbqM68GD7, ha7AYHt9rLTMvfFN, hBKnXjF3L6tDAcvp, HCK46wgRmJr7zBN3, hFd38mrtGvzTXMWV, hG3dj612xbXZRAaY,
HGVTJpB9qm26W4zx, hJ3kQY1mqt7XBNCj, HJ8r6FgBTbQMwtDy, HJkzwYgdxhQ34fDM, hjpq7VCPQzcgdYZw, HKQzFdBZ2kpWcgmy,
HKwtjpbALTzWaNBV, HkynYAjBCvN19rmh, hLRqVrzvF8ptTwA2, hmXAr6DjCt83aPpn, hNkB4JFnTfrwARdW, HpdFhbwKXTvxBWPz,
HpQPwbTYDKaA18tg, HRCk1GPjxgKDTdMW, hv7ZxDGRLXBQWVMn, hw2DgmGaQpKByqj1, HWby8VAvm7tnDjBM, hxqR7CjFrHtk6cnT,
hY2GrW6xRd34JPpm, HzKL2XB3rx1hk8Wy, hZVMQ7AJaL4fTYz8, J3THAt8zWkpN9R7L, J4PYjh9NvTRQBp8n, J6Mnd1VkjZwxrYGA,
J6qfcLWjKMth17br, J8fwpHgqjcQ4WPZA, j937NYLVwQcTtpfD, j9qtfJTAzvKnYdMm, JbGTYWDxQyvFk9N6, JbHCXLnM9wghty8A,
jCkcADmzrXQLd71Y, JcpFxn723qf4yBA8, jDBYKVmtfbZr7P68, jdvXm43wAL8MYpca, JdxXfFZNz8rYy1AV, JfqapXjZ9rCH1cK6,
JFvtwZkq6yA1TzCB, JgB6aLGxz39Dytvk, JGBFMyQNn8ZHL9zY, jJz6ZWxD41XcpvNH, jK4Yb7VRvxD3nFW6, JK81BmXTpNkrjgba,
jKzM438agGtbyHcX, JnkdpAr39YvWBTa8, JpHCRVZtchT1x2Wd, JpwtWXkmdBqvANCQ, Jq21D87aXtKyjNTw, JQHpvWzPwX9k4dKD,
JqznAcxDtY4TrGH8, JrDfdxnGHQNACT7y, jtaZhVdgXr2QPx9w, jTdFgPZb6B7Gzvqa, JtnfPKMb32DAV49H, JxnR8fHb6V9TQ4Cz,
jXVbPczrCHL8vfhk, jY6wPQN47fDy8cVT, jYbkKrGZA38LnThz, jYtqJKMfayLTdvgn, jYWACFJaDXRKxb1B, jZkWrX81Jz9MTaBY,
k3ZGwNbF9W7DgzLQ, k4gvnqN2Xpbat36G, K69R4GZ3xdnwcMFf, KBnjRA8TXQxJwNtk, KgPGMcJqBHY38d9w, khDMcPK1TJ42xzYj,
kjJCxz6h7aLBKfQ2, kJRpf43XHACwNhqY, KkRW7Am81LaJqHYz, kLpT2N3Vz7cBfDwn, kmbZgcJHFtDw34Pf, kmZPV2v8LQ46twMg,
kpcYMmqaJjL6WwnD, KR1Ph2MDk8m9Af6d, kRMhXwadx8tFZvqV, KRXVP4rYtjFzpMBq, krybD6pn23qctVAv, kt9HZcYf43mMjXW8,
KtR6w1QnPvfCN84a, kV81JwAarj6gY7pn, kxC9TLqGdY1mQVA4, kxt1vq6DGM7YPA8n, KyawgJ8TmkxRhbZc, KZAyNqgzHQ8VwtdB,
Kzy1Z3AhWFwrpqRJ, L3pPYkmJGrvqcybQ, L9BdJqGgZFpkCtnr, LAh3NCrBgH8Gcdfk, LFJ4WwtvaHbBjQhq, LhAaZY4HfWtbgG3d,
LhaGmHfR7qbn9v4C, LjmCNTDwKPcvgpqb, LKktJjvMzgbQTqNR, LMmGXcFdt4zbQxAK, LNVzc3MbyhKw7q92, LrcWPH41CJ7VhvX3,
LZv7AmNgPd4ap1rG, m16pJCGQFBD4Ly7j, m4fkcgFvj9zaAWBp, M4LgdfA8vQ3NhyqH, M7kjDhzcr3RNgXQx, m9F3fKYNWPg7qB4v,
Mat1z4wbnRgAxDh9, Mat7RTAWr3Xfcjqp, MazXZJYPrAkG7vWm, mbjxFVgaq8nh4k69, MCB3nY4cvQmH69pF, McPJtT2gBm6pxDjn,
mDByMK461vJF7TrN, mDKjYkQFfcyNtWrG, mDxMLHV8q1j3Whfw, MfJDzA8LnkVN3GqP, MH9gFnGK1bvaYhNA, mhNfGLY3CkT6Z9bw,
mhW4rCXzjKJDHbNv, mjhQZBXfTAHcFPqL, mjQp2JkY3HM9ZRfA, mKNJYdvTyBLaA4Qh, mkP4ZBTpfjAhHqVR, MNnYRQjXHVdaLbtf,
MnTCWQGNrJdP9fmv, mtJna3Hf7GwhZjYL, MTmj1KVza9nCHcWr, Mtpn21bD4ArgcxjL, mTwrbLYpzkVMWv2D, MXFDrHQ2CjLpkY8a,
mY9aApqQ6NdHjGLW, Mz4yrBZ8bKcgJmPx, mzXtw8arjCRgGxJv, n1p3ytJBQbjaN9cR, n2bA8c43VzPmCwfk, N2pQK9chjkWf3b7T,
n4kayrQwfPxp6b1A, N67yqQpKTg9Md84v, N7hTxqrzCkmWY1gL, n8AgkrJfmtYXFQ1H, n9awTXMDjrB4ygLm, nbatAMrzZKH8vQT4,
nbBZJrjywtCPHcQY, ncdXamx3jNw9AD1T, ncM6GfvZ2h4qzPYt, nd2bVhTqKGCQNkfg, nDa2VdRQ8Yxcqfj7, NDcvBqy3rgkdVCfA,
nDHhLGTCVcx1gfXa, nDNvjYcgQ3pRXtPz, NfMZPk89hpJRtAgY, NgzQZpXd9FbxMaV1, Nh4tMRBXDzQJp3Gm, nHWYrfA1MjPmKdhT,
nJhyt3PkFzB9Gx7K, NjZwCacyHB7rfJm9, nKHFA8mk4TZCLD2x, NKyZkjGcpAM8JY2F, NKz6C9wYV1Mjgvdb, Npv8zkYC1MZJwDVq,
nq8c6Gk347ZNzVfL, nqPL19kyGD83ZhBc, NQVnjtZX1ckgTbf7, nR97VvC3yAcaXZTg, nrTbFPwmpv1cL4Wt, ntbqrC936FmWB1dx,
ntZ8vdyQ4LPa1xY9, nvbzXLF2QmgDHxCt, nVZhm8vgDHQtRzfX, Nw9j6KycazgHvtD7, NwPBL3nM9gcHfyF7, nXfhgM3aJT4tjY1k,
NYdK7PXkT2MQ3q9m, nYh4N1AWZBxzmG9d, p32fnYt9Bcq6PKvh, p3dCwMJ2tYfm8bhq, P4jATVwLaKgrXfJx, p6349J2g8XcBtPm1,
P6k3XNxnvc4tZAR9, P7QhmapMYjGcyB6z, p8d9Hrc2L6ZmWn7t, PA4Jvb1H3jz9YKyM, pAgcQ3MwGkfP8vVL, pAhD82KJgH6dqc7n,
paMc8xngYChmvftb, PC1M9hHgNxzn7VjF, pC6FnbhXmaJdtjL1, PcVYjZJa3m6CL1v2, pDhHwcLdBXWNxr8k, Pdnrzty4VfjW1HG9,
pFzcaYP8njGVANvD, pGM1db2ag6AtVX4f, pHCb6ydhWLQrMY1j, phDrLBTt2Z4RWm9a, phfdCg46cQNJaZtG, PHJ6rjz2QxYVv7Zw,
pJ1mbjNd492c3qyZ, PJG2YgprqBXa4MZm, pJq9cYC8MV4rW17K, pk1Y3B4nCTVN6Lcg, PkVG6NDnLRFqhMzp, PLrJTqnFAwYG4CDj,
pnfcgM6kjrD89QHR, PNjwV6zfAByh9mZQ, Pnq4T9bkRJFHG7vc, pqGnM8tKz4JvQ3YV, pqxm14QnyLk9tCGK, pRa81k6gPFtVbB9d,
PrkmRY4gWJtvTf6D, pT4jnLAvtM91QBb6, PtKXrwfj8zBHm2Gy, PVX7qTpJNLFyArd2, PWzkYdMm9qxw3gaC, PYCAznJcphRH3ZM4,
PynAwZ7YCc3kBmvD, Pzvb46fFxp9jwWZa, q2bxNazPX6dv9yGY, q2dabCBK7FnMxRkp, Q2rgWXwYVTaftqzN, q7nMQA463mtarbB9,
q8L1MfK9hpVBFytG, Q8MdV9a7bKYPhCAp, qab9ZtVfnGh7FkcL, QavK9nf8b1cBGjYd, QDhJnx9CctRbAwNX, qFC3t8JdwkNn1vYH,
qh3xav1GfZNwpFtB, qJAghDxCvbW987Yd, QKN1aZjzqCgxFAct, QkwRyB7X8gLWhn2q, QLBJv8h9DwFnNgK4, QLFH9byANq2WhYk1,
qLMkzwp97H8rAJWQ, QmbxcT8KPajn7ZFp, QmX8yngwPpGTdRrB, QNFnvbZAkqBDYW39, Qp3qXMCgbW9dw7hY, qRCPZGKWHkgYB4tT,
qrGMFz316ZDWA9kj, Qtj97n2pNDqrAaHK, qVBL618hT7d9pknZ, QvG1tR2YzmPLFAaM, QvNJ2dKzqfn1cPHV, qWHMmpw21XBLVt4G,
QwpTdtmLyRcZCDW2, QwXMNymDghz9bJaY, QXamf2TH1q43Arjw, QY6bMZGP2q3LK8mD, Qyv4tLfDkH9jJhA7, QZbWgf41FJHNhRYt,
QZgJAd63VRBMXWCc, qzHCcm6jXGgQLrWn, QZkjK37ypAFHa2Pq, r4tJg3fYcBKnQkPx, R6aLAPN83fB9mMkv, r6CQ9FY2JxAkLXBM,
RABdLz96X7ZgckJM, rBAmTfdb96yqRx4t, RC7Vy928mnpYFwBt, Rc9HtxwAN1Y3Bkh6, RD3hx4gYcBVMaZFz, RdMYJLbFvzK8km9h,
RDxWJ7r2K9LAC1kZ, rDZaHjczhQ2Cy6qM, Rf9cQPzGv83gaFyD, rGf6KALR4vC3MtFw, RGgLNQ3ADY6fq8Mm, rh1XwnDd8z9TWLtH,
rJdwQD86tNckGX9H, Rjk3Xv8JyhZPrfAM, rKBgwNft3cY4bW1H, RkcnV4bwgJaNHBft, rKGJ6dY2vk9pXtW3, rkKCDy7fdqQ1NLVW,
RkqGcKZ9TBv1NgpA, RkyHTWncAat8M6Zg, rLJPCy8tRTqzaDZN, RLk1QcayxPgb3T2d, rnhVFc9Tt4g3fXjY, rnV2WjQ9hLJ6azm7,
rpA43xahdwC7ZN8z, RTAdWht3C2wvy4xK, rvAcQwfL23jVgWFG, rvbHQmA7cgBX8TGa, RvYr4MHtyT72Q3qW, RxdKqYzg9VjB3XwD,
rYj7BxLKmAN8t2fv, rYpaW2G9MH4qynvB, RyXLPnhzMAYHw9B1, RZwqdka1W4JDrCfL, T19MJj3HDRPdLA64, t1CRPhcVwfKN9raJ,
t2hXRgcLaf3pwdDJ, T6tYHnwNvbdp2m7X, t6W7jrPpNqD2fk3M, t6wn3PF8XrjGQ7gd, t7mDkLy2G6fVhXHJ, t8B63ak9DA2ZY7vr,
T9Vjh2FWfNAxXb1J, tDkCbXGH1ngP39vm, tdyQ1vaM6xmkzXYV, tgaYT2Cpfr9NMPJB, TH7GjnhCdMDRqczm, THgawv2y7bPV4dZr,
tJ8Rq3XfAD1jQgYz, tjHYfXqy7Bz19KVr, tkTvFZhp31yQ9D2A, TKZNyxAtq6D19fwV, TmNx83ngMvXpykwt, tpgAXh6aLnFDKyQ9,
tpW8nLFbacVTABCv, tQ9jr6APygWd1L4k, TRn3gPfqD6Bj2FXz, TtDYrV9kChJqMKf2, TvLPhwkmqWKZr2AJ, tVp9WDTQn6hFkrZv,
TvWJPRpFyGhqB9zM, TwNk3JqdHVLxFcBa, TXwZBQHj1Y2LPM4C, TyGawFf7MhLnB3Dv, TYGm1DnAFf7WcHM2, tyjFrVZRcnCPk63T,
tYQMjGH3qgXBwv26, TYX6aByQ1bqFk2fm, TzfxcjCVdQ8tnpZW, v23ytJHDz6QkbXnN, v7XmLt3qxFQkYbJ9, v8BdjYqma7P1gNG9,
VbaCAHzWFrMgfkBc, vc3myqk7DJdBjn14, vcZxzL3hbVrYQnpt, VDxNAzYb6Jcw1qjT, Vg6qjdH3Gf2a79JX, VgBWfkwJrLCNMRv6,
VGmdBLtTfAxz8pnC, VL7Yxg3ZmJkNFM1j, vNMCcDFRjh72tZTp, vp93GB14gVYJNQax, vQFjHfZ1KMghy7tG, vQGbV31mYyzN4Xhq,
VqmQjrhvNZknWGdR, vrR2afzM4yQZbL9N, VT4pwPGxKFZmnkfa, VTafqzkwRJmhbZWc, VTB967vQFXAwtbjM, vtDBTm7b98zwM3nj,
VtpDBMrf6hZbFw9P, vVBqNj67hfpJQ2T1, vWBfgVtLJCdYqXbZ, VxjzpqCY8JGHnA19, VyBmbpW9qMNFd2ac, vYrnGf3QgF7kpxtb,
w2F1fVA9cY3djhNJ, W2kNYDGyhKxz7vf8, w6hDtmpQdaZTJMXY, W6pCXMFP9J2DcQRB, W7QqxkjMARJdCnvL, w9N3p1gnQhP4H2JG,
w9RjQkMvhJrfaH2d, WBvdHtJ7G1qVbTaL, wcT9JjDmYzg76PK1, wda7m3n9LJDAjMBq, WDjgQMkfTXJ8vcC7, wdXFP7BM2xGLZWg3,
wfh8vtX7arQ6g29R, WfKv2TphtRrzNA3d, WFMjbyKYzvfNkPhH, WFmwBZxpdMP2JLAj, wfPqRDzW1ayK6HM4, WGKcXaN34n1hMPyT,
WGRAcbVnTgk8LN7h, WGtvxLfzjnkcJpH3, wHmXNdRz2kvBLb9h, wJ3H472RrGhN8ABk, WL6YGZK4qaTkHbcm, wMxhncHFfLkKQv9t,
Wn8wHhaxy31MLzjp, wnjFG4kN2xXv8fz6, WNmb3yAqrvTDQphx, wNy3t2bqLWRFgkM7, wP6V78JFTHrMDbKq, wpg1mrMPc4t7vxRb,
WRpHKnaMgVrDkLqQ, wTD1VcXZtCbH34Jj, wTvMFXZx9yaBR8JA, wWx6tKXPV23fdqn4, WYBQGDLxvb6nRFTZ, wzA38X2kvLFcnrHq,
WZkG6wpYh3TjKJvg, WZrzcJxNVKBC6Ab8, x16ZtzydnaYmCkVr, x1wvzrg3MpBt4fjk, x2hWbBrvLHdKgCyP, X3tQ6qwVdFxyA4WL,
x6h24RZfAkVNDjJG, X6VrMfNZxqnDJ7WC, X8PH2CG1hMkcfxYJ, XbazTGgLjZyvMQm3, XbDfcTpMyZ986arw, XbHBw7A24dThMQxa,
xBZcYjap3nXztR2F, Xc7mC6hgPy1pt3GQ, XCTZ9FWagmB6vdyM, xDBVz8F6vj7X21pq, xdjLk6znJ8Ng1B9c, XHqp9yYDZvgV4wcT,
xjtqWaPJQDpZR9Hf, XK9QyYx4NAVh273b, xkLvaDFz8KV23CJP, Xp61YycFwbKHAZq3, XpC817HtY4PcZGTV, XpwgAG8YPMhzbn41,
xR16gKqWMv4FbAnt, xtbnAJVKXMYhzaC8, xvg7YH3hK6LCVMBN, XvRNKBGf378Vacp1, Xvt13yTM2rFRVwdP, xWB2mHnZbRCra63z,
XWkD7jTn2fyZpPv6, xyA2v8mWYCKJB7gT, XytmY8TQFjpC7fKP, y3tm1dxf8XPCFknr, Y42hyZvzr6qW9Hwf, y6aWjAxnRqPG4tcf,
Y7R6Z8Fb9VwxrpNq, YabqrnBWdgQLpx3t, YAk2ydNt4z79VfLm, YbrmaPvqAKztFQ8V, ybrZWq943vHfhXTz, ydLCDbGparfHAM12,
yDwBXH4grxq316kv, Yf6JAcmdW3pGx7VM, YFcHyxv1d2Zt9qVj, yFGd8L4r7ZNh9wav, yGzPnhqZN4tkjfm9, YhDat8k7npKbqW3X,
Yhy8KN7CHbcJmFr6, YMw7cWRHvy4xVpht, yPxGAFbw26Q7gLT1, yQvYhctCkJMg8DdW, yqXMrpYj9xdt8cWJ, YrDvyxK1HjqCwFV4,
yrHTvVLhCKaQF9Xw, yTazAKXYtPhpN2mZ, yTF7wAJ8DXRW6YnZ, yTqmg6khB9XpN1CA, YtZzcQ6vd12Ma7FK, YVxDf3TwPBQ1tZpg,
YWaHPLrdqTcmRAMF, ywct6GHBWXV812qf, yZ9wdnk2WVjDYpmG, z3w9VHgAp1txZQXa, Z4LjYkqKpmdn1Cgt, z4qjrcA9QY6pV3ZR,
z8gZrc6B94h7bdPa, Z9jtCdpMNHA1vKFG, z9pAaFx8NXVDZtvj, Zb8dRw134fQDHA7g, ZBaKD4MbRdW81tkn, zBj2ATprPX4QZfvG,
ZDWyQGqFBvagT7kA, zfPkQy4hRL2Y7x1J, ZfXrLy2MdY6kzah8, ZgR2MNWG1arfDdzn, ZHxRqrPFtJWmM41B, zjaQqv82RX7bCrAB,
zJfL3tb9DKMn1NQ2, zJgM3rTtmLkKxyd4, ZMgK1d7ky8vfJTP4, zMVxkb4J8AnWqFTm, zn1jaKJkCfR8hrM9, ZnxDPaAbGmkvVBwK,
zPLj2CMbKTq3vRVW, zQn9bHaJrqgCZjcF, Zt4Rqa6zLWXbFB2m, ZtmLFqCnr9MABpcx, zv7w9h8aGWr3kJQg, zwaZDPp9AJG3nvgM,
ZwNjKAzPnD3VdBgp, ZXB7Fx86RLPfcYt9, ZXG3yBdbYcMhHAV1, zY9gApRPwVfj1MT3, zYHV73MLDyFNvZKr, ZzdqPgaTbxFvLXM2
