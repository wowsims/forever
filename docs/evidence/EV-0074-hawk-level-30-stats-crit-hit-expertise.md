# EV-0074: A hawk's level 30 stats, its crit and hit from the tamed pet's, and no expertise from the owner

- Claim: at level 30 a hawk has 5% of the creature health and no armor or attack power of its own, and takes 80% of the
  owner's ranged attack power and 30% of the owner's armor; its crit is the tamed pet's, Ferocity included; its melee
  hit is the tamed pet's and takes misses, dodges and parries off its swings by the same share; the owner's expertise,
  which takes dodges off the tamed pet's swings, takes none off a hawk's.
- Sources: four level 30 combat logs (2862 hawk swings, owner ranged attack power 407 to 1023); report codes not
  recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #592, whose body is empty; the readings are in its commits 81651da664 and b89878e6f9
- Later count: the crit, §Count of the 2026-11-25 to 2026-11-26 reports
- Later count: the hit and the expertise, §Count of the 2026-11-24 to 2026-11-26 reports: dodged hawk swings

## Level 30

The readings come from 2862 hawk swings in four level 30 logs. A hawk has 5% of the creature health and no armor or
attack power of its own. A hawk takes 80% of the owner's ranged attack power and 30% of the owner's armor. A swing
before armor was 3.3 to 6.7 plus 0.0179 a point of the owner's ranged attack power. Every log gives the same line.

## Crit

- Count: §Count of the 2026-11-25 to 2026-11-26 reports

## Hit

1% hit took a hawk from 1 miss in 32 swings to none in 515 against a target 8 levels below it.

The owner's hit takes a hawk's misses, dodges and parries down by the same share. It takes as many points off a
hawk's swings in all as it takes misses off the tamed pet's swings. This holds while the tamed pet still misses.

- Count: §Count of the 2026-11-24 to 2026-11-26 reports: dodged hawk swings

## Expertise

The owner's expertise takes no dodges off a hawk's swings, where it takes its full amount off the tamed pet's.

- Count: §Count of the 2026-11-24 to 2026-11-26 reports: dodged hawk swings

## Count of the 2026-11-25 to 2026-11-26 reports

- Sources: public reports on forever.warcraftlogs.com, zone 3000, the 407 that start between 2026-11-25 20:03 and
  2026-11-26 09:40 UTC and hold a hunter the count keeps, listed under §Reports
- Game build: 1.60.1.71091 or 1.60.1.71139; the hotfix each player ran is not recorded
- Date: 2026-11-25 to 2026-11-26
- Pull request: #1287

Count a hunter in a report only where each of these lands 50 or more white hits:

- The tamed pet.
- The hawks.
- Auto Shot.

Take the crit share as crits over hits and crits, and leave out glancing and blocked hits. Read Ferocity's rank off the
hunter's talents and take the level as the talent points plus 9. Count a hunter in two reports that overlap in time
once. Start the count after the hotfix that raised a hawk's crit, which #1252 followed.

| Ferocity | Level    | Hunter logs | Tamed pet's crit | Hawks' crit      | Auto Shot's crit |
| -------- | -------- | ----------: | ---------------- | ---------------- | ---------------: |
| 0        | under 60 |          29 | 8.5% of 14,064   | 7.3% of 9,848    |             6.7% |
| 0        | 60       |           4 | 28.9% of 7,338   | 26.4% of 3,113   |            15.2% |
| 1        | under 60 |          18 | 10.6% of 7,793   | 9.6% of 5,664    |             7.6% |
| 2        | under 60 |          11 | 11.5% of 7,007   | 10.4% of 4,211   |             5.9% |
| 3        | under 60 |          20 | 15.8% of 7,807   | 14.2% of 7,468   |             7.3% |
| 4        | under 60 |          15 | 16.8% of 7,963   | 16.6% of 5,332   |             7.5% |
| 4        | 60       |           2 | 26.3% of 1,258   | 24.9% of 703     |            21.7% |
| 5        | under 60 |         237 | 23.8% of 208,214 | 22.8% of 119,911 |            10.4% |
| 5        | 60       |          90 | 28.9% of 109,840 | 27.7% of 47,051  |            16.0% |

The hawks read 0.2 to 2.5 points under the tamed pet at every Ferocity rank. In the two rows with the most hits they
read 1.0 and 1.2 under. So a hawk takes the tamed pet's crit with Ferocity whole. The count does not explain the point
that is left.

### Reports

12wA9hFLR7mYBNPX, 1A9qN3vFnLPM4akZ, 1AVrQKcBdLJmaF6N, 1G3NPXBkY7Vvx6jW, 1K7cr3fVaD4QRYHz, 1XC4jKvcAyZktzTH,
1XJvGy4K29CqxtQj, 1jAJ2pgtxkfLdhWq, 1nB9YbGvTAXLC7h3, 1qNVZ8XF2TC4g67R, 29MrYfxz8BdWqmhC, 2BkW8P6pL7JrztGZ,
2FVfCBXqNZgJnpjH, 2KD8HhRcfXJqYzpv, 2hBxGvrzXMnpJt4c, 2qpvPaVgtz7khRn3, 2rJxb1RpjYkmz7Pt, 3FGkBmMgWTQXZRxY,
3HJNrtwhxKynXm8z, 3MdKvpqbya8QYk4W, 3NCDjtpRFQbd9Avx, 3TNQMF8arDxj9vz1, 3bdmL1fQW2gkDCrw, 3bzCJLdDhwKmYa8j,
3dzYhpwMvVKHmX1F, 3jZvFa9pC8rLG6c2, 3nracqh2KjfWRQLg, 3qZtPxYMzNTDXvmh, 4AFt1c2VHhTRna9z, 4HQ1Ng9xkazLf8rq,
4QKanhBp38dfb1tL, 4bacBRLPdyQvWVn7, 4bqTjQhJrYA6kKWz, 4gqjzbCTP3nA2yD8, 4zkBMtWVxb6HLnZN, 63KpD7Qt1xLzBHJT,
64ntVcPZwXY7kvKb, 6Br3QtTMwk9JNg2X, 6BrpVZPh74cydqbM, 6KP7avMb1tZXfNH8, 6VD4zFYXx82qHyT7, 6Vmr89YJvHq7RzMf,
6ZHd4kRw932cYWNQ, 6f3d2nHhWMKGgJwZ, 6gbwpYXzM4Wm7nr3, 6qJMzH93PvkgmVNw, 7BMXw2afGkVW6Cd1, 7NyjFqJx3BngzWPR,
7tGFmN1zKv4knwQA, 7wqWbtGx96MXTa2V, 8AcW4yxtHkj9wXGb, 8FdVD7wgkJa9j6t4, 8Q7VFakGBjR1c3KH, 8W4rDm3YdcFk9QCa,
8ZvfLytrD7bWKARp, 8jZFPCGWvHQ26knA, 8jbtwJ7fnLRFBT6D, 8r31qnZNPADGCv72, 92BCG67FxpYdWyfQ, 93ZbFTJ4XGADnKMB,
9PY7nrxfzKXjDkVJ, 9bJHWn8LzhfxYCkR, 9ckn2Q1h6VjNfw7K, 9mQVf1WDyYJ7j3wr, 9nb8ArYjHpPmw3Qy, 9tZxB8WD2GzwhXQp,
A4Vw3PFdZRLhHybB, A92c1CMH4t3qDphr, AGFnytWBwrVaPYxm, AXcVCy812f9FGDNw, AYTwFzcqgG2Dm7K1, Aqg3P9fmpZrJ4CwN,
Av8mtj76rdLHqRgB, AvK3jpb1JBt2wyYQ, B32Krvw4P1fzD8ny, B7qR1kCm83TXNwvZ, BGH6gdY1zKyjpZMa, BGHKrvAgWTxnkRXd,
BHgXWV6NkM3bQF1q, Bvk12tMYTbAfHw7m, BzPp2M6aNvYtk19r, CFjgMAB2wVJHGX8N, CJH3YDmBK6pcgjVt, CNZ9JGFch2M3DbvX,
CT8QKw4ALXHRZmn3, CWq8ZHKawhRxmd2J, CfJXTA47Z293BaVv, ChbG2MpyJjDWPfV6, Cmf7VdNGWtM4a3J2, CwRq8LgZbADvXcHK,
DGa2nzvKcRwJ6CQZ, DJQryzw3gP9qHZNx, DYNjAwqfV9G12hyW, DmJcrQzhtqkLpRaY, DmyMJj2whV8knY9r, DqwAgZCvKRxpnBGY,
DvH9VxKZnagAPGL8, FAJ1Q3M7PcDLnTxH, FajwxThymGq98kLt, FcNAQLftpBW2rv6g, G4L8KgRm61qbnHty, G4ZpPYthm1gMKb9a,
GKjtXQ4aVknfxNCR, GLVNazXZdFA439Yq, GaKFhmvgVN4cCWQJ, GfaZ4ARcmFjpMtb2, GhDRyj9618bTdtn4, GmTKNL3VpC27PkfX,
Gv2FBjkLXPxK7YNq, Gz3Jn1xBHqWhMbwZ, H3PBcWNzjfC6KY7M, H7K31X4mQGCRVfnb, HBcC3an7vdfpbLTy, HGnjTM3NqDwh1CQf,
HNavVjYQmtyhGn8K, HW9hvx8J3NAdGYbt, HYFdBcTgjfnMRX4C, HtCdNDkPLhZf3g8a, J1KVMcjD3xgNX7Bk, JCfFta6br3Hw1vdM,
JMNmWt19q8QVvkpY, JTzgpPMqmr13BHRy, Ja28gyVqTrnAhmM1, JaFQcdYDj2pNvbLr, JfKBv1MgckRq76P3, JgRbDLF8vHfp729x,
JhCZx6RdXcT9L2yv, Jz14GmZkWaYdCPXr, KBnjRA8TXQxJwNtk, KH6hZQJz7YR4tNjm, KLRbwZfpmJPT4dCA, KMaJnmDyqGTVcv6H,
KdZVh9AqXkLM18jx, KkZB1VXfycWg28nx, KrNdChkVYp9GJ3aA, L1gGVavzmRA3BykK, L61BdtNT2CFWwaRG, L7Rx8HnrwWcFDfqB,
LDvyp24V6HgQZGmd, LTNFDrMnqYCtzXJK, LVvhpd136xZ8HWRT, La8TxdBfD4Gp1wKC, LkYjKP3HpcG7ZDVA, M7caPHFW2BJZjLRz,
MJ49zAcWhDa2Nnrw, MKn8Dp9zQhJtHWfG, MTa8XcZ9rH4gDYvn, MTgfk2YBLN9nV4R3, MYkpnHFaCLWvmh7V, MhZGjy4QXzaPpJWq,
N1ZgnHzx4JLbFPYw, N8hQafkMJx9tb7yF, NBJvV6WCg9ktZrHD, NRnK38v2WYAPayMm, NWTfzQnt3JXCGZ6v, NjnA7zPdmZhgCvyL,
P1Yz6t4kZLC98Wpw, P1aBqzJRcVZhCYQL, PHy143FknGgxL6AW, PWzFjKRGvQ4aJBAZ, Q43nKX78JvxRdh6r, Q4jVYqC2Bpd7FPNg,
QAB2W367jrpH8kYd, QAHG1vr3MPcV2y8b, QBdMrwfVtzZxqFYv, QHK6tcgXm9wFAk74, QkWrA3jRLmJD6aPp, R1cQHJbrNgTXhMFm,
R63P8NcWZxwt79Hv, R9C4DjrcmLBbgXWw, RACFcXrV8YD69j2K, RBqVt632hkyj9vaP, RFrtN71cmkTXM4jv, RJMK28P1nNLgcjxY,
RYABNJ4qGpFjXk9n, Rcp8j7r6hQtJbyNk, RgN81mBAXz2k3cGT, Rr91k3pbDtMnYVTG, RtWZ7d8XjCG1LKbV, RxjL14afKbdNh3tY,
RyfQmNZ7L98cnBpb, THCyNfR3JXj9vWcK, THkMBbWLvrPa9q6h, TNdmDnFgRHrtz4Jc, Tb7wK1X9Lz8MnaV3, TcKxbaz4A3WBZvH6,
TkY4CQ3h7WNJqtfA, TmBZwDgyXMC8GKPp, Tnc1bgGFpamJHD6r, Tv6aWwR4QVBnFPtp, V1nWCDhLQ6fpNw2F, V9k7jdXABJnCwfQZ,
VgQdNcXKa6B8LR4k, Vjx7dT9nXbRmkqQw, VpjMBqCdtYmWQ4HA, W1ACVjTzY7nHXy3R, W1F2q3XdN8H9LjVy, W4z82APj6qDwKchf,
WCTzNAKM2PgDdFJj, WGrXTRfcq3BMzPxk, WKbYMyPzqmkJTAGQ, WLD1jTrCgfVYFBvM, WLvzD7AYxw9pR6Vr, WYNtyXmCL1P4KBDZ,
WZLD8RYn6T9kh2mx, WZXgpDwmCfTv7Yk4, WdvB1JrXAkypxZhz, Whwg8QmTVK1JNXac, Wt2qbDgjPNafTZV9, X8Yb3PQHKMA97Bdt,
X941dcrn8tMLVkBf, XCB7wPzLkN9YnTmr, XD4FQ9HvWMbm1tBA, XLfvNcz8tKjD1yW7, XMPjtKTVnHkhb9ND, XbhTMQLfD6VJrYpx,
Xp3rhN4tKJkgFdPY, XyVKaMfxgZRp7rLm, Xz24LhYtvqDA6aPT, YDyr7FwtGkdgpA8V, YGdx8WZjRMhq6L7n, YJBd6QTy7xkDH19K,
YJrLKc1wDyTGkMjm, YLvhAk7wPj8bzX1J, Yfr6LwXkH9mJqN4A, YpBzGKLbAVq6Dr43, YxG3cZdArJ46HNXf, Z1PCKkAzH6QhmpyN,
Z2xy789wNfz4WFQD, Z64krt8GfAJDhdYm, Z7TVDw6p39GYLCj8, ZJvCD2X6M7yftYW1, ZKGcg2RbXDTnhCkj, ZLm2aGTkQbR7gpjd,
ZNd37MnxTQYGVbWq, ZYbm1LBP4HnfwQK6, ZcFaA1KDdnXxzRYB, Zp9hkgJfyjLWxAQq, ZqAnD4d6VHvGQN1x, Zr8AN2fKMWdFCg3R,
a1WCvFk7BXJ6DxM8, a8bVYw4zgT3NMpZG, aWtVg8wzv7bFyXHY, adPFLH1b8zqMWDZK, ang7zYdGNRtBh2AX, atqAH6WMjXm3YfQR,
ay7n6RDrXkmb2fYH, b9NdHQWfkC64B8yv, bBTt3RVzLPQCM1wK, bTRgBXGkyFd1D7An, bY2xt8ZrXGNcPvAf, bZYvAz8kPTmNVtKB,
bgGzTK8VDL7cCRHP, bqrQvcZ2FTxfn7Jp, c4wmyCQYZrxDNh3k, c6tkQTwJdZPb7aYR, c9vzf6LtjDaXbVN4, cC3YWwPrgVtp8Ddj,
cH3LJQ84q7WAdfgM, cTfkaBh9V4nFxmy7, cWb8VJ7fmGCZ2BL1, cb6hZm1kBwGWtgKa, cgaQrK6xF9yRPdD1, ch6jXq93FPDNvArH,
cphbT73dj8g6GAkz, cxkQ3K6tJpnhXZFf, d1hGCM2NLWpYQqbX, dQ7kXBZLzRDxrHbT, dxhpz1cFGwrVMC3A, f3nGB2Fqc9zgQaWD,
fBx6VJQ2PM7btGk1, fWTHCc7tQvLDA1xV, fWtmMyZgF3LjxRGQ, fXkwmh4bZGRg3zH8, fYpK9CJ27QN4AZWD, favQ8mbXkK9437cz,
fdZAkPjzyn19CHbL, fjrtQBagXvnbM3G7, g3LRZHbmVTDY18XM, g3dHRMAVT42XKqZp, g6ZRhL7TwK1BJWxb, gaHypcwQbCGRkdqV,
gcLXpAMJ2RDxWnBk, gmJ4dbnBNFA8rTMp, gvV8mTa2jxY3Hcnb, h2JqbQPZfGANzBd6, h2pKkLqx73vJrgGy, hL3KvFkVCtpRNfHw,
hTyBAVpZKLfqXQ7t, hWLT2CvqdQFp9PM8, hbw1zxZQnTAWvFyV, hfH1kBPwGCmy3VW8, hn8QGwB2FtHgRyAV, hnvD61cd79Q2GFBW,
htnX9jxB6wKCaLPq, j19bXkc2mT4dA8PR, j1KxzPDvwZt97gQy, j1p3k4acQBZWhznt, jH3JMLa2VwGN7YPy, jJd4Ry37YFkHhTN1,
jLgxrFZcVkCDaTHA, jMZw4HWfLyApRa8V, jPVq8WvDQa4JThLB, jZMD1mWncYwBkX9F, jZqGgBnVJ91aK3tY, jpnvDV3QFwC7gTcW,
jzLBZwqW2gNYhD8H, jztPrG261ZqFbwL9, k1j4wYvBAnZCHM9t, k3KJWf1dxhbqjMB2, k4rC39R1LZXcATNQ, k6YXFxHcv9DZNgwL,
kGzKj9yWx8gLMPFT, kM3jZcvARyzm8g2x, kW2VAcCKXaQgj6nB, kZXTfwhqCK7Q6PF3, kbhVApwc1gvYF7Gy, kbx2PYpK6qHjV79G,
kg7j4M9KJNPpHCqb, khjVy7fbxvYtz63a, m1GQWPaxnVAX4bg9, m7f83g6HndLMAakT, mC7qGbT26zkZHQaB, mMYKLQFGgvH6axrn,
md2chvkJRBgyQYPq, mrhWB6Mzg34wT1qH, nDyNz9BtcfVg2H8q, nHzc3m7h691VPGKv, nVfG8kqgDMrbXmwH, ngvNJjPTmLkdw98M,
nkNArLz9Q7FMwcKg, nmAGgfbYwTxcZ6B8, nmpJaTF61zPqWckG, p8XLhYkDTGfQFjAx, pGMDAc9Wv4V1m8qw, pVX934LNGKczMmZJ,
pgZM9rYdbH7kz6CN, pmtHqLd9ywK6BJPg, pn6B8K7C4xRyDQbV, prC4b1DB9TncPJXa, prh9jA6v37XP2cJK, q4khHdzQCGWV8cMK,
q68AFBTfRrJzjNYZ, qFdrMP2gVQaATnKC, qJxFhLga6mkAYNpw, qW3hcRgV8C4D7fAN, qfKwNhTtkzG1rZmb, qm9TLQKfh4XkxdtW,
qynGxgVrwmYhQ93c, rCbHBVYzFN6nDy7M, rDCbzvZnkPKAFJ36, rJf1AGxtBkPy9ZHD, rMCmp4hHbNaxdQTZ, rjMPpLXcgH31NCWa,
rqPpTAzV4Xc6NBtx, rtdGbMyCzjgR4Vwc, tJvhRTkQPNmgBM8c, tK1BbFh92rA6HXcv, tLfvwqZm8jcWBdaF, tbKqjNPy3nwBxap1,
tcAPa8XG3QY1DpMz, txHNb6dYVqwzjMJ8, tzN9JLRanpqFV8My, v6gbxMKjrP4FktT3, vA8kjaYKXCDTPxdy, vDfzy623whxAVnWY,
vXLHn8pqt4zrVK1b, va1fkYqjDAMbNBG4, vbXfBWDQk8jAPTr9, vfNVtYMa19647HJR, vfV4T9WyNFB1HwQb, vmJ16Kkq8zQ2ch7D,
wFgzpDZ6rxMT13Ry, wKYyhHrp8TZWFz9C, wKb3YyPNq4Q7CDVA, wV7bpgqaA1GLdRW4, wfdRa4DnPBpML976, wmQ3dpMzNPHaFgk9,
wyZgjpLPqcCWHVmG, wz46qKkG19hmBY8T, x6TJa7CXVmhZgd1W, x6V92tPXbK1jWvaL, xPJwXD2FQd613AWp, xXk8KAGhg3CF7RPL,
xmYdkaAbr4X1JRQq, y62Q7NJjgZHLpxcW, y6YpaBLZCdtTG43h, y8wCFmfk3BvLZjqR, yQZW3YLGMmhkX7NH, yV1M6C48b9czNZHW,
yZaNF3DG9bQRXph2, yaw819pZgLBxrGTz, ygtVvKPNGAQhBxq3, yhXdzvAYGjfwtgNa, yqCabnrPcQxDR8NZ, yqfkAMGzvpZ8XQF3,
yravfwPhCTXWFGJg, z7gjr82BtZCmLQvX, zATdNgKZC1kGDqtJ, zNMDVR1d3kfGCpw7, zQPHjYRkd9BDCZq6, zRTpHGjQXB6kKwb1,
zWFnYbDkx8dM3yLw, zXNTDmVdxPwLyKQY, zZ3nJWaCgydYb21N, zaNyk8w97ZvWtQcj, zkQvK71XcYpjtmV8

## Count of the 2026-11-24 to 2026-11-26 reports: dodged hawk swings

- Sources: public reports on forever.warcraftlogs.com, zone 3000, the 1,616 that start between 2026-11-24 04:01 and
  2026-11-26 09:40 UTC, outside 18:00 to 20:00 UTC on 2026-11-25, and hold a hunter whose hawks swing 50 or more
  times: the 407 under §Count of the 2026-11-25 to 2026-11-26 reports and the 1,209 under §Other reports. The 29 of
  them whose hunter has expertise and whose swings the second table counts are listed again under §Reports with
  expertise.
- Game build: 1.60.1.71091 or 1.60.1.71139 for the reports from 2026-11-25 20:03 UTC, not recorded for the earlier
  ones; the hotfix each player ran is not recorded
- Date: 2026-11-24 to 2026-11-26
- Pull request: #1287

Take a hunter's expertise as the expertise rating of the gear its combatantinfo lists, 10 rating to the point. Tuskblade
Halberd gives 2 points. Defias Enforcer's Mask, Spaulders of Containment and Relentless Scythe give 1 point each.
Distracting Dagger gives 0.5. No hunter talent or racial in the game files gives expertise. No aura in these reports'
combatantinfo does, and the Flask of Natural Precision shows on none. Enchants do not show. Take a hunter's hit as the
hit rating of the same gear, 10 rating to the point. Add a point a rank of Surefooted. With enchants unseen, the hit is
an estimate. Count every white swing of a hawk or the tamed pet: landed, missed, dodged or parried. Count it against its
target's game id and the target's level less the hunter's level. Read a target's level from raw logs, or fit it from
hawk and pet glancing. Take a hunter's level as its talent points plus 9. Set each swing against a baseline. Take as the
baseline what hawks or tamed pets of hunters without expertise see. Match it on the same target game id at the same
level difference. Use it only where those hold 50 or more swings. Count a hunter in two reports that overlap in time
once. Intervals are 95%, from a bootstrap over characters.

The first table holds hunters without expertise by their hit. The parentheses after a count give its share and, after
the semicolon, the share that hunters with no hit see on the same targets. The owner's hit takes a hawk's misses,
dodges and parries down by the same share. It takes as many points off them in all as it takes misses off the tamed
pet's swings. This holds while the tamed pet still misses. The tamed pet's dodges do not move with hit. With no hit,
hawks are dodged in 8,444 of 264,820 swings (3.19%). The tamed pet's share on the same targets is 3.85%. The count does
not explain that difference.

| Owner hit | Characters | Hawk swings | Hawk missed           | Hawk dodged          | Hawk parried         | Taken off the hawk, points | Tamed pet swings | Tamed pet missed      | Taken off the tamed pet, points | Tamed pet dodged      |
| --------- | ---------: | ----------: | --------------------- | -------------------- | -------------------- | -------------------------: | ---------------: | --------------------- | ------------------------------: | --------------------- |
| 0         |        679 |     267,917 | 10,332 (3.86%; 3.86%) | 8,538 (3.19%; 3.19%) | 1,715 (0.64%; 0.64%) |                       0.00 |          471,992 | 21,145 (4.48%; 4.48%) |                            0.00 | 17,838 (3.78%; 3.78%) |
| 1         |        255 |     100,301 | 3,012 (3.00%; 3.98%)  | 2,640 (2.63%; 3.33%) | 478 (0.48%; 0.63%)   |                       1.83 |          211,555 | 5,817 (2.75%; 4.62%)  |                            1.87 | 8,268 (3.91%; 3.77%)  |
| 2         |        123 |      27,345 | 554 (2.03%; 3.93%)    | 449 (1.64%; 3.17%)   | 89 (0.33%; 0.66%)    |                       3.77 |           85,348 | 951 (1.11%; 5.04%)    |                            3.92 | 3,392 (3.97%; 4.02%)  |
| 3         |         79 |      17,055 | 230 (1.35%; 3.74%)    | 173 (1.01%; 3.35%)   | 24 (0.14%; 0.48%)    |                       5.06 |           52,479 | 188 (0.36%; 4.74%)    |                            4.38 | 2,005 (3.82%; 4.16%)  |
| 4         |         69 |      14,486 | 91 (0.63%; 3.46%)     | 66 (0.46%; 3.23%)    | 12 (0.08%; 0.52%)    |                       6.04 |           46,615 | 74 (0.16%; 4.77%)     |                            4.62 | 1,781 (3.82%; 4.17%)  |
| 5         |         55 |      11,997 | 15 (0.13%; 3.56%)     | 9 (0.08%; 3.28%)     | 4 (0.03%; 0.45%)     |                       7.05 |           40,218 | 174 (0.43%; 5.33%)    |                            4.90 | 1,527 (3.80%; 4.22%)  |
| 6 or more |         74 |      16,351 | 4 (0.02%; 3.37%)      | 1 (0.01%; 3.21%)     | 6 (0.04%; 0.47%)     |                       6.98 |           51,591 | 113 (0.22%; 4.93%)    |                            4.71 | 1,805 (3.50%; 4.04%)  |

Take what hawks of owners without expertise see on a hawk's targets as its expected dodges. Multiply that by the hawk's
own misses over theirs. The tamed pet's take no such factor. Leave out a hawk report whose targets lead the baseline to
expect under 1 miss. Such a report has nothing to gauge its hit by, and 4 reports are left out of the hawk rows. Without
expertise (E0) is that expectation. Full expertise (E1) takes the owner's expertise off it on each target, down to 0.

| Owner expertise | Unit      | Hunter reports | Characters | Dodged                | Without expertise (E0) | Full expertise (E1) | Dodged less E0, points | Dodged less E1, points | Parried (E0) |
| --------------- | --------- | -------------: | ---------: | --------------------- | ---------------------- | ------------------- | ---------------------- | ---------------------- | ------------ |
| 0.5%            | hawk      |              9 |          8 | 3 of 3,191 (0.09%)    | 1.8 (0.06%)            | 0.1 (0.00%)         | +0.04 [+0.00, +0.11]   | +0.09 [+0.00, +0.28]   | 0 (0.3)      |
| 0.5%            | tamed pet |              9 |          8 | 184 of 5,236 (3.51%)  | 203.6 (3.89%)          | 177.5 (3.39%)       | -0.38 [-0.89, +0.17]   | +0.12 [-0.39, +0.67]   | 28 (34.8)    |
| 1%              | hawk      |              4 |          4 | 35 of 2,269 (1.54%)   | 23.4 (1.03%)           | 13.3 (0.59%)        | +0.51 [+0.01, +1.21]   | +0.96 [+0.18, +1.90]   | 7 (6.7)      |
| 1%              | tamed pet |              5 |          4 | 101 of 5,002 (2.02%)  | 151.3 (3.02%)          | 108.9 (2.18%)       | -1.01 [-1.85, -0.79]   | -0.16 [-0.85, +0.11]   | 17 (25.8)    |
| 2%              | hawk      |             12 |          9 | 77 of 5,352 (1.44%)   | 83.8 (1.57%)           | 29.6 (0.55%)        | -0.13 [-0.43, +0.39]   | +0.89 [+0.43, +1.88]   | 26 (20.7)    |
| 2%              | tamed pet |             15 |         11 | 353 of 13,394 (2.64%) | 585.9 (4.37%)          | 328.4 (2.45%)       | -1.74 [-2.22, -1.36]   | +0.18 [-0.27, +0.54]   | 69 (93.2)    |
| 1% or 2%        | hawk      |             16 |         13 | 112 of 7,621 (1.47%)  | 107.3 (1.41%)          | 42.9 (0.56%)        | +0.06 [-0.23, +0.56]   | +0.91 [+0.47, +1.66]   | 33 (27.4)    |
| 1% or 2%        | tamed pet |             20 |         15 | 454 of 18,396 (2.47%) | 737.2 (4.01%)          | 437.3 (2.38%)       | -1.54 [-1.99, -1.19]   | +0.09 [-0.27, +0.39]   | 86 (118.9)   |

The hawks of the 13 characters with 1% or 2% are dodged as often as those of owners without expertise. Full expertise
lies outside the interval. The tamed pets of the 15 characters with 1% or 2% are dodged as full expertise has it.
Parries read the same way, though they are few: 33 hawk parries against 27.4, 86 tamed pet parries against 118.9. The
owners with 0.5% have 5 to 8 points of hit, where no hawk is dodged, so they cannot tell. All 13 have reports that start
before 18:00 UTC on 2026-11-25. The 1 that also has reports after it reads 2 of 507 against 3.4 without expertise and
0.0 with expertise there. That is too few to tell alone.

### Reports with expertise

2FN4M7GHLWDmdkRJ, 4JP8jzWgyApchHmb, 6JaXLVncDKtxfrMb, 7yj8cPapMtZ3X69q, 9AKatWHpNxnkhBQC, AnTqJHWLhpYa4G9v,
CNajvMXWwY6T9tcP, DRf6gP9bac1nrMzH, Gzjq76nWaMBfx9vh, L2h4GAwaZPJFMrgk, LcqKfmCFNJjGRnPZ, M2Hj9kfNC86rLAWD,
MTzwyCkcBmGF1qW4, NjnA7zPdmZhgCvyL, QPzCWtgJBr3q17Td, VqwAHdP4XYm7cxBk, WtVcH2RBqGz3bgfd, XFCRKNTkDnAdz9MP,
XkM2vyJPhwQndtbp, bFBk93mWvrMYTzP1, bR36KWrN1AqhyvpV, c8R4bAnHpmFTzaG6, jPzTF2LmCQDwHcXp, mRjcDJ4fgCba2H18,
twN4W6cRgDyMA2vT, vbpkW6YzanfxgNd4, wz46qKkG19hmBY8T, xhBFVY8LZA9DpgHt, zkQvK71XcYpjtmV8

### Other reports

13zHb8c9LtRhkMYr, 143brQNJW9vz6ncj, 16kB9HrdYTtXcm8M, 16kchwqKn3rpyGMz, 17PDTrYNd6hvcMWg, 17gGPtDhKfzL89C4,
19WPpQBJb3nfTRh2, 1DdnC73rJYKXVzvc, 1GVFdqKt6NazhyZn, 1J6HX9z7BLhWTPMA, 1QtX8PLYyC4cdB3b, 1ZNDfQp87cxmMVq2,
1aADhF39HKtjvLwx, 1ajt23JZXRdcgVyQ, 1g63rzYm8JTt4LqQ, 1h6tv4PBXQgqb8Dw, 1mT69dzWca4xykXF, 1rzF8qV3jYwLAXZk,
1tgxMjW7yhPGXDrJ, 1vwRkT9ync86YZ4j, 1yxBqh9pwYv6Z7kH, 1z6tpWLjCBg8MTFa, 1zTMKHqktJ6bGQvx, 23nNBWJgmZKpA4Ck,
24LTrgF73KMJ9NVv, 26CcvraHL8NKxkqF, 26dz1ZtycBv7rn9g, 27LWXV3PAQabzw6C, 28cLVtZ6D7Wp4jmF, 29PYjXLhFrMkwBvD,
29tpHdVyKTgQAqCM, 2FN4M7GHLWDmdkRJ, 2JgkLqHbRDh1wtXm, 2NMx7HcKnXvtbDkd, 2NXchLjKqyQCanG8, 2NZxVQF3zjpkPLB8,
2NvXRk1Lm47F6DbC, 2QRMXhCaPJ4dApj7, 2RKPTqZ4WJVh3QAt, 2YQW6GkZNpw7g1Ba, 2YpGW13f9PVqRCFz, 2YtR97gGZPmqaBHv,
2ZhaprQgqczPAkHy, 2dj8w6TqphXNyZCt, 2k9AjTZHf1y6mJNv, 2mDYpZCHgvhk9XdB, 2mPXqzw6N7RAgTpG, 2pL8gMGfWzVd3cHZ,
2y3hwnxqzaW76cTt, 3JCMywHgWqaP87z1, 3JrnWCBMx1m8pgXh, 3KHXJL1CpwgqZWQB, 3LXKpR8kYbWactCm, 3PfGrC6NA8ptYZjL,
3R7TphvLFDMNzxrH, 3RK2hBcZy8k6LMWx, 3aPHmVhwnCMY2Ngf, 3b1f6jZpqQtmrT2C, 3fAV1BprGMx4kXJT, 3fRvYLmPjwFCaDky,
3n7hAckbzMDfvaWX, 3pfN2bLka4RyW6Dc, 3r24CX6L1yxpA78c, 3rwJ4aXb9m2Fnygd, 3w8VHcxzPmFQGv7C, 3yWzFn1CQ4PDtxLv,
43TnVJpmQZxHYdXt, 43ZxRjAHBzgpdrtF, 46awKGMCZbqxVmJL, 4Byjcaxb1g7ZMWFK, 4CktwWZQzG6AqhTx, 4Fq8nRp7fXCazhyY,
4GwBaXhPxVdqLtjN, 4HZTp3WYcdxD1bQV, 4JP8jzWgyApchHmb, 4MmPTkfjFHbYZKny, 4NZaJtr9GVhvpdxH, 4TZhpH7CM63GPDrJ,
4WXVMFKwdqBrL8p7, 4YGZN3Czv2T8JcbR, 4ZRYJtvPDkdVGWMx, 4cAnPtXrbLxavk93, 4fawTQ6MnpkK9B3G, 4m1jzNdphRqDZWMX,
4nNpQ8LTWJVmK9zC, 4v2Wx6ta8nMQFzpB, 4wVWJHQqMRaCYdPB, 4yVxncqDZfdGXM8W, 4zHq8dKPygvBxaCL, 61QxWrdDtkf2VJZm,
61dNrhntcbwVWqyY, 68Z9Ht1pbFLaGdgD, 69ZmyAbkw41x2Kgh, 69hDWN2Lw1xPBXF7, 6CPqABKWaGk49bjn, 6FA2NmXpbfYWkajq,
6G9qNRc7KL4bDYjQ, 6H1ydbrf2nCY8QWN, 6HdzpbjncYVx7Ffq, 6JaXLVncDKtxfrMb, 6KxL1Njb7P4AJyQZ, 6PN8t7yDdwrVncJb,
6PRwvxXMc4bnGz9Q, 6Vgt2mLdNh7vTQRG, 6WnAcHKD71rm8FNg, 6YGCTMrthm1djgVz, 6a84RyTFG2Q7npN3, 6dwcWm1rYyhgnTxf,
6fApkYK3PMQJdTHa, 6fdjQbzna8YLywgF, 6fw3xTRjMprabdhN, 6nr7GYJ1cHWfTRxy, 6rYg3mdkcabw2KBy, 6rmd1Bnjg4KkF8XR,
6wQamnYM7Bc8KR4H, 6ztrYKTA7BkvXCgx, 76kKwFvBtYT823Qp, 78TBqRZkfGwQxrPJ, 78xgjDvVTkBYz2fH, 79J1BfwazK8jY43Q,
7BjNP46kyZJd2hG3, 7FbKJtcDHWPpxQG8, 7LGDbNyk6R8MrZWh, 7NX9havmDktrcVGT, 7Pr68MAhqLnBNk3g, 7RxbGfy9ZrcdD3tk,
7c2y8kjZxzabAwdR, 7h86LGqYKzdj9QPD, 7jkM2FC4mwn8zRrB, 7jn42QKCY3bLDydW, 7tnrqBbYMTVcW1RG, 7xD3CJ4kyjBwdngz,
7yj8cPapMtZ3X69q, 81nxJWvgActT46Km, 82NRdGTAgfb14xmY, 83c4gF7nYJvdwByk, 87q4AYrhjnBw3ZtX, 8A2prcym7ajntZFb,
8ALbrqD9MNJwF1P4, 8CaBWVMKhNFXfbmv, 8Dya6pJdwj9qMtcV, 8GhFACrmbZv6fyzd, 8HDamCnBf2Kc3MxZ, 8MVahrkHcPmLBR74,
8PF2ZT9GRWVYAywM, 8QMBWLjvZ3xAnC7f, 8QkFGYPqcJyTdwzf, 8TW2HpKbMGYJdDxX, 8Tak1RDcrVLyHKnP, 8VAa4qdwZyjMN2kr,
8XZkMnWbvcQpDjPT, 8XtTB1zQfNWvgRmG, 8Z4qgMfGN2FzLCYb, 8d2L4QFgpYXMrKj7, 8dmh1jxGQyHMcwN2, 8gQFqm6wfdRV4XtY,
8gtaD6d2Gm47kTc3, 8kRDLfJCFnaNdV2B, 8vHpRDBJhAxrn6VY, 8z7PBgGwR9WvX2tj, 8z9GwAN7axkqdTrC, 91NQzDJrYFGXy2Rm,
93nfhdpPFB2X8cr7, 94YmdXPZgfqhK13R, 97xXdncrfZ3t8hGK, 9AKatWHpNxnkhBQC, 9CcVTJkxFrANnPdf, 9DLtnBWfJpaYjVKh,
9JZ6qkradbMAByjN, 9K8tJGrwBM3ZyVAC, 9LQCPY3tn61ajXJF, 9PwAGJbTdZr1Xz4D, 9QNk6TtypD2HPxZj, 9V7tp4qPLGWx8D1Q,
9d7BnNG38XYDqQCH, 9knWaYbv8QKT7jCq, 9mNyBYrkHApX2dRh, 9qQCR4xvmZytzDcN, 9vqtrApDJBj6ZTyP, 9xHhJVMvWzD4PYjt,
9yBtr2Y3AH8mbpdN, A4LDzfC89hbdNtr3, A6PC8rHwgN4jphDZ, A6pmrCYMfGjWK12z, AFZWTajkhBg62px7, AG8BtLMJDganhZqC,
AJBtbckDTwmMFdPX, AJzaxycBqKnvM2D9, AMR4zCvWQYpH2LFB, ANKpVkt8LQ43vz2F, ARbzxJvc4H1Y2TVj, AWDGXgM6cd34awb2,
AXjhYkfN13L6HCPv, AaRxtTMNJbVvyh31, AbhPvRrKZ82jFdcg, Ac7ndhK4HvYVTmXP, AcHqVj39zMG2tBvh, AfHD71RWv2Mbd9Zz,
AmzMx6tBPCRdyqpJ, AnTqJHWLhpYa4G9v, Avq7yTjNtmd8Yrnc, AwLpv269JFtdQhcf, Ay2R4jh6TDkC9p3M, AzDCQ8MpafrXWVR6,
B2j8HxWgy6NAm3Qn, B3rap42x8GWjgFZ9, B3v1cmKX9hxtrJLM, B9CZLRkJYP3Qw2mA, B9d7QRm42pnLNXTc, B9nXhmbLFVT6NCjK,
BAKLPM8GT2qztd7J, BCDr9ZV7kgdNxM38, BCardL9kAFtG3NwM, BDTza6mpvVgjKQLY, BDZmdb8TMVcQP12g, BG69VjWYA382NdTx,
BHT9zJALK4CqP7rv, BJj17KVyYpDw4dPN, BLMpQg83m92XaTvG, BPac4bJzHxwMvgD8, BPjH4AkCapq7VmZG, BPpaYJbLQwZq2hfr,
BPyrpNdvM4GDXAH2, BQfahkDvqRTGn2XN, BT3k4A1Rb9zryJvV, BWcP4pDq3xAkKF2r, BbV4qDF9RHnjaWYG, BcMb4CmNAGpnfgdr,
BcVCbXqD8HvWLxga, BfwCm8HJgA2kXvxr, BpK2gjbGrtxnkNdc, BrMn7X4LPwc2DgN6, BrWXvzy3nCFqthmA, BrhtDfcX3PgzHRxv,
BvAxnyHJbKj1874p, ByKpfCMF79xd2b6N, C1f6FrjMT2KHBkm4, C1gLQGwKhynD7vkj, C1pWrXFgBHPqd6f4, C43jYkc8LGAPqhrZ,
C63APp1bwTy8g2Lc, CG1dAgLxyqWVjKta, CK2TFNJZ8G3HygLw, CLwqX7f21jnTpYZy, CNajvMXWwY6T9tcP, CNyhVF39LKpzcbrf,
CTRf8tF4YbwgGkzx, CXW3DMnhb2Ad9FgQ, CXb3tygxTQaZMm7k, CZ1RadYTjgxW4wnJ, CjtYGNnKQpyZbzxa, CmHpf4W3N8wbakhz,
CtHVDFWTrRMjxZ69, CvAxPGwXVypL6QMb, CwPmfHnpGatLbrgF, CwqtQH2nPGfFNAcb, Cxfdk96mJQZTWjz1, D3TRK6rmpbqxXvGH,
D4fxcgARXZV9tNKW, D9Fkx617XvGNA4Yf, D9LK4Q8cgNjmXhCG, D9jxnFCmqgvZAfVz, DAmrHcGwxNtT9qnY, DBtbX3zxp4NGTwm2,
DJ7HvBZrFLXKnCjN, DKQtH6xRYPbJ1wmB, DLAGvQh8bd9MTmCj, DLF4frKdajQYCVc8, DMrbtFNGxX1LR6mn, DP4FCgVKYh7RHQ32,
DRf6gP9bac1nrMzH, DTd7XJrKnjqV6HmZ, DTfwaCBrRmcdxMh4, DVQXcBJP9vWH7FR2, DaJ61LFNw8P3bmR7, DaJMXvyBxp3qCf8W,
Dc4CGH1mJxNRd72p, Ddfw7KWQFJvHkaV6, DfKPt6rhYvCQFAy7, DjvYBNt4HwdZQfAm, Dk9nht8jaqMC7JBV, DmcLJ7NQ8zGbRVFH,
DnyTaZ4N92WmCGLc, DqW7Ar1zxXJbHZcM, DrnkVPwCpy8vFNbJ, DtHTGRxgLnJ8fYkz, DtjaPfmny8L7GRvp, F4qmDf1GrkAgxMRN,
F7BQakdCNvPgWpRt, F7p2MZCnTdYJ36Q1, F89ZYMnXG1cPbB6t, F8KBc4gCLY9Qw3J7, F8T63nxGPqBWt1cw, FDRCpv9WTk7VAJjL,
FDmH7AXdT3aqnbhf, FGnaHrCbkqfLypdw, FH6jLBmJTbNWwzrt, FVZK82xvm7q3XGfd, FYDWqNZ7GK96xHLT, FbyW6LKVB1wNY32H,
FjvWfpJDcm7ba3k2, FkHnDCK2NJrAjb3B, FkdD2nRKq69QfrbV, FmNHv1xgw6WKMVPG, FnJqWC7tP3HMdjz9, Fr2YcVMyWAgQv3XH,
FwDTMNvjC6gyhaqm, Fy47gNjCAGLdM86k, FzbJgLpdvxnXBGq6, G2KwjPhtgaJ7rQmM, G83C1HDXbq7R2KWA, G91hAB8gPKqFRwvy,
GAtck3yKP9xFHnLW, GBxPQhTArwWnpFYK, GCAqRN7XHZm29wxP, GJrNTjkzH7dcq4fQ, GJz2q1wFjC8ZTR9h, GLrQ4hatzpbYc2CW,
GMn3tFaTyJ6V2bZP, GPVFAqQCgcpTvdxD, GRPFkVj2bKhD4Npz, GVR9BLY8THFMv24d, GWXxnvcrPLwaKVyD, GXfwmjQPRbcV9v7p,
GXw2BAjbtRHv9Fr6, GgyA7z9tVMNqX43h, GhyWYt93w4L2b6Hk, GkbhZnVD7T4r1tBM, Gn1RNzBPYqcdFVbH, GwmQLT2PVpMcqgvR,
GwpmvQFBTynAxhDq, Gx8r3LpBXaFy7VD4, Gyq7vrzaNp86Df2J, Gzdg12cj6antLRHZ, Gzjq76nWaMBfx9vh, GzrJ1nqYX84WyRCM,
GztJ7b8NT9cZPWLC, H2JG1adpVmzgq6yR, H4KCbJNF9wT8dq21, HAC3kyNMaTKPm4wX, HFdPMCzAGqphb7jV, HJ2n9hwpKtmC7N4M,
HRBG1hLCXwApr9Zf, HVMdqQZGrnW4pxmb, HZXFfMrR9ctJ3Bgn, HZbkCW9Pw17yMzT8, Hb1f3NM4TFKrqkDG, HbCqgVf3Dkpm1ry2,
HbTcYLd4QqgAPh36, Hdm9vZVz1Np8PwAr, HgBCnFKprVhL3J2Y, HjYzK8qwZxbRBpd6, HkFTxfmrY8tzP2qw, Hw9rZARNh2Gqf8xC,
Hxjza9ABGhZKf4My, HyJgqWbdYctjM73L, J1wFgCmT4HpVLx3c, J1zXHRfCw384bAyG, J27rzKkLAndj4m6g, J2Vywad1BNWb4KgA,
J2XzcaVmTNPFGd9y, J2dADLbHkG7Ppa9z, J2jyApKTQ7Xk3N4P, J3frQz8PyHbLxw6B, J48FPgjRwGNqLy3k, J4qHyZdQwm8tCKBb,
J7v2ZfpQr3HqK1zN, JD6jhznFq28bBPRv, JFzM8qt3pDGvxmwa, JG89gCcma1Lbxrfn, JMwzaqFgBxPrC2tn, JPXn8H2QhG6L9Trj,
JPjRwmcXGfZvnK9r, JQz8Cw4Ma3vZpXtT, JXG249VN8YRkhHzn, JXtPHx4p12WyQqjm, JZ197wBCjHWchmAf, JZCvQkHmA9r7yVhL,
JZT2zp76A9HanMFm, JhC7mH1zGM32rB6R, JhaxcCP6QXnNVBGf, Jj3KHZW7wdFTyLgt, JjLdrQDkCxqF8gvH, JnzaRTgVGfH3qWCt,
Jv37CwLRtqm6zjZr, JxCtX3QvY2ALnNf4, JxPbXQzRB9Gv3Cjq, Jy9C2mKMZnLB6tk1, JyxTCZaVf2KznHw1, Jz3cCfWrmgLdRnxN,
KGrXTJq98zmcdhBW, KHVYpb7yDZLRJC2M, KJnv23ZtWfXraV81, KNQ9MZFtYp6hRVng, KPYX2t4Mz3HAx6pk, Kdw6P2fQYBnNcFaq,
Kf4Y9jW2xhCFryk1, KfPpNJYtbCQMrFkx, KfWjrqC8cMaFH6bn, KhXvpHayQCcRW71Y, KjNvCw6fPxJgDt4B, KktaH16Yrd9f7hWD,
Kp3qyhXcHwYWgm6z, KpDM8fWA2yNwgQrP, KpLxHzFV614XYDGq, KrjAT2DLwdBGk9V6, Kw7JNamdqC8xMAb1, KyJ3vAqY41pdCrFz,
L1BrnhFzCdZWYH3y, L2h4GAwaZPJFMrgk, L6qnrh7wFf289NGv, L8JK2cFz4mRN16Mx, LAH7KPWxNp34nd6a, LAf4bvXY6BmDJqkt,
LBZWap49jNFyD3VP, LBcP63bfFnmJzC9Y, LCJr8hR23BxjZ6PF, LJB18PkdZNTA3azr, LKVmPZX4R3jbDHFx, LQGDyagcxNkrqpVC,
LTGbja6krzZYxcg1, LYAyQpRDbCgXF9xj, LcqKfmCFNJjGRnPZ, LhKg3VCGYt92zaqy, LmrZtpCxaqTAfKc8, LqvHkmNapPJXWRQc,
LrbtHDgBCXRnFKdP, LtxQy6MJ4KXNRrzZ, M2Hj9kfNC86rLAWD, M2xpqBZDbLt1VKvr, M3gKB9xnqJmLvDtC, M8tKfdAqFXpcvDCm,
MCbR1kLH4mYJNcGw, MGtZfBRzaHhvJDC9, MHQFABkWN8Rzxrtq, MKJkp7CXc3hjRGmx, MNmd1RzDVcFb6xkv, MNzvXkJnwjxtY3PB,
MQ8PrYfmaD7J9t6F, MRVh1x63BK4zPwFZ, MTzwyCkcBmGF1qW4, MVwNc7b6HyTFm1rZ, MX7PnfKTzRwBHGa8, MXGNmqpctgACkZD8,
MYNnaPpDFAZVvzGr, MZK2BQvVXAwfyN9d, MaQTghpf31bX9Y4G, MbwfjqT1ZcgQ492m, McY9W3Zz1HpwvL86, McgvtXrBQL6jNAWF,
Mfdh8DmRBwxa2KFT, MmPtc9xH3D7gXChz, MpnjwDqF4hJ31P2a, MqBT8P6wL3mcDGxg, MyZGhvYbCJVtdj7H, N92qzDWBQJYARXP4,
NACdtFBw1QH39Dfj, NAK8CyqwtV2RbB97, NCfWgvjhqMk8R7td, NDcY1w6aQqKyWvg8, NFTnwYGgJbM8ZRka, NFm1Tf2WHdnhrwYG,
NFq9Zy82RbzfLtTw, NGDTVLr7vzQjnCYt, NGXkT3LAYm4DxJPq, NGzfyVaXFZc3xtwH, NHZDRvWa4Ktp8fdA, NHhZcBYyCgPwbRta,
NHzjDpZvLRyPt9hr, NKQ4CBnDjbAJy63c, NMJ9AGDhznxadwfg, NTL1cVBChqAHx4vr, NZDynjqWvFgz9f3c, NfG7B43hHLdVTkPx,
NhWyH4KLJcbVzgPR, NjA7nRMvt2y3BqdQ, NkY7HZAGX6Qvq8xd, NnMA6GgHfRwLJ98Q, NqvBaWc27tHKdjfr, NrDAmHaVgjZdY7T6,
NwqCWrRgmDB4aFbY, NxJpXWV7yqkHd1G9, NzH1DCfF8YXJALvW, P6H9XVGNQWtMdcr4, P6KL8RzqfCvTxX3G, P9RfgFWLJ3bjQHhZ,
PBJW1T8KhpnaZFRw, PC8Z43j1YQmhaVJw, PDj7Jt3AhaRw4W6q, PGwTjq6JxBWfD98Q, PH6KRGkfYDm91r82, PJy7LwBRathDVXfz,
PMmjwf2Br9AJkZKD, PR1XaHMzYL6m47Gq, PYCgfvK4dpqD9Mk1, PbhY8aBcKv6RXr4g, PcGVDq46J1FbL8vk, Pm4XbR8ydDBvCY73,
Pn4RWkHDq8MXKraA, PwMxN98vaLFjWHby, Pz4rb2d1mFx69v7q, Q3T7wfZAhr26Mnqm, Q3nymp2FX4rfL7vb, Q4qpAfNLdWx3KT6h,
Q6h4T1fRryqF8Cn3, Q6vckwxn4mXCPGAg, Q8tqzB9DK163ZTNV, QDMK4w2PvWbxVjJC, QFfw4GAP8qtHgRjc, QGPjwBHfbFL6nyZ8,
QGcM1FPRvCHdkYVL, QGxtkKrjYfvA1TBq, QHnW4rYxMkzcCq9y, QJ3jAKX79DGTbhgq, QJkv3RGLCyNBzYxD, QKLDrhb2Vwj4MkC8,
QL9W7CMvbzwYVGTR, QLk9CJjcFvV8a36A, QMTnWpj6Kzax3Cm4, QP9r8F3ndyhmCwJZ, QPzCWtgJBr3q17Td, QRNM9VLGZTqp6c8a,
QTHwmKtfPbqhcYVj, QWdNMpL2Xwzgh1GP, Qd8xgNMT2cZtrBq7, QdyR734wDxJaBW8m, QpKzamH9J7BjNdPL, Qq76RaHPVAMk4phG,
QqMxNpc82LzG3WXT, Qr2hVGLaFDydjxNC, QvdjHT6X2NMnKmyV, QwJFzfMABRYX9vkL, QwN1h9rZDfcqTWJY, R398jTNq12M6wvDg,
R3V6pyDLtAvd2qHm, R3XLkBfHzGDPhrmx, R3YVxqJp2NkaX7Bz, R6DjACTxt3vqJXm8, R8hPAGjkcVYfwgQv, R92pdBxqLDrnMV8C,
RAhnJ6t74HXVygML, RK4bDBcJ28Gnp6Tj, RLAqb9fQ3w2vXCr7, RNmDBpGcM1jfhZdQ, RYQGH6mT8xPc9FBf, RZbWkacFC13gHtd6,
RbQ72Ym4aq83X9MJ, RbxVCh8wZrtJFKga, Rd2bPqjXxkL6TapM, RdvQKfZM9nt41CaA, Rf3wzmWBt9TAvbX8, Rfkdb89YQNxyL62M,
RgX8kbhG1CdWmYKv, RjVpx4YM28XhWBm9, RpxGKXwN1gtP48hM, Rqp1DXhgybLrxtGZ, RtBZd9LqcJgn3vwh, RwFGQy976KtCmx4V,
RyL867vrzGqgThXA, RzvnaCVdghQk7Y2B, T2JvGfMAC1zk68nP, T2nvPcZ6xq47dMHk, T4hB9mwKvcnpQGVk, T6m8GbNxDZHp1jBz,
T7GQAWh1yx2CKj8H, T8Wc9zCrgkRvby3K, T8rtaWbkn2N4Cx6d, TA4nrPHMX8xp7dFc, TAQdzbkMDhKGyvrm, TB3XRpkHLaMhFrAW,
TD1MJxbVWcXrFnKL, TFnGD1jKZVmbQCrJ, THfCZKb2mxNPJnzw, TJcwZN8d2rqknGCg, TKDJLt2ABVFw8n9h, TRDZwrtHcN6AgX4x,
TVbQXzgCpt6RDqka, TWZ9D82QyNqMhgFr, TXKGYwW9kRMB8CqV, TY8hRktpNaCnDXM2, TZg9hjGzyfJcMxNR, TZn4aPMGzbKcmDFd,
TaCQNVZFp4MX67Yw, TbDa9VH7pZ8NXKA3, TbdGtk4H3aMgcDwn, TdZh3tDzaQ9Kx2VW, TgA7YqJrFZkWMmvy, Tn7YDLcxwgpHqP84,
TpLZk31bmaNFRDt7, TxQ4pqNmLGRDgKXj, V16TNpMCdKaHqZ2m, V1Q9zhrtcRvBm2wK, V2MNcYkm6Byv1d7Z, V2XH69NQtdJAw78K,
V2dyqMtxJYN38aRg, V4vAnTpmG3jLMQkq, V6W4btLwZp8NadnX, VAZjF39JMBGDPnYr, VBHKZ8xbdW6NAYvR, VC2bKmJvL4RNQza1,
VD7wThvAgdrxWpQj, VFrfX8vPQn7B321y, VFzG7jCZwHaRvybD, VL6aBjpbPy9F8KYf, VM1GdNQXJm2afZPw, VNtCQfkY3vTnG8K1,
VRG7J16mYn3vMCcZ, VTYj2PhHr9xvcACq, VYA6waQymrFjtP3q, VZnHBXAP1az2bkWp, Vb3mcTdfLQ6MN9HX, Vb8XG9nvw27DhHcY,
VgQNtqTJHmhwx21a, VmCQGMrF2kB7vHxP, VmJtC9wGWbDy8AFr, VmZALY9PKwHJ7fxq, VqwAHdP4XYm7cxBk, VtjgHC1n9f3ZmW2F,
VwF9LbCxQmMpZaNJ, VxmZhtaJFPwQTfRg, W6AkTfMNjYXxqra9, W6NMxX7BkTYQdr1v, WAB4dhGJgCNz321L, WCxJ8VLZXqRkYbrc,
WDranNfqPzJwmkVH, WFRDqfXQZtVACYcK, WGCcnkAavBjmw2Dh, WN8J2FCYbKq9jmL3, WP7gJFABkrhpbRGj, WPAkQtqd6KH8L2NB,
WQ9g2kCYMJhFqjVp, WRzkh9y4HtfGYTwF, WYJgaxLvyCRBXTA2, WYr63pKF4APD8nkv, WZfqKATdXMvFcbx8, WaG6AhfCxdzTLRpZ,
WcT1YD4NHKZmkPry, WdR6JhPmXq2tk3GA, WjHQmCKh8ap9rB2V, WkgQHdtn4x3ABFVZ, WmQbjcphYg6qZvDF, WnT8J3wjvpg2h196,
WpJQgY6cLnKNx2qX, WpL8cvaMrbgFRYyn, WtVcH2RBqGz3bgfd, WvkHYMPLg917jKwV, Ww7g2kXh3ZMYHLcd, Wz4YvgcTZt8yjCNV,
X24pmRvw7GnA8Qzb, X4BGM7zynhrA3Hwv, X6VrbmcFnw9P8qpt, X9GdFDqgJxazr31m, XAd6Z3GhHKN4vYqW, XCR9xc7JmtHy81p6,
XDLqNbxrgKCvYwfk, XF3aTZxCrpBjPhR9, XFCRKNTkDnAdz9MP, XHvDThQxgP1c829J, XJjmzZA7dqc9rvBQ, XLwky8ZdG1Bz2Tvb,
XRYvWL9fC3qTnpKz, XV3yWT9zcvdJja8A, XWJ1C2GYmtaVqyrD, XWhDF3CatTBJYcxj, XWhwbY3NjpJz8tAK, XZhLM2QdnH9V3Czy,
XbJKk1n8crD3aAtz, XcwB8ZDdGLHJYyW9, XhM43A9xnzmrjPbt, XkM2vyJPhwQndtbp, XpZnc87T2kJL3Cag, XtnBdpN6LVPbqJZC,
XwPJHVmAjQh3YTF2, XwWTF6ZLcQnYNxH3, Xzkh27LgRAdNvc13, Y2nqwpmRTPL8x37z, Y32CqK8rgWbHDpd1, Y3zmfgkp6wGCcQqJ,
YC7Qkfd2hJPx86VM, YCkgRyb6cAvDhM81, YFjHdNh9Z3ywxfTP, YG2nCvHpAJBxNcb9, YMjVRadCrfmPXJzW, YPrApqQVhn6kfczH,
YQCKJVP3d9GagMAf, YRqWr7z28TLghnmx, YTRKdawm7hrDjXJQ, YaVLn14PTZQX7bFz, Yc1aVk98XB2QzbpR, YdDVQRfKq6kCTc2Z,
YfW8dGc74x63Mrjv, YgHPabtNwdmVAc6M, YnaMQc3zqw8bPNxy, Yq67b1KDRtWngmQ9, YqCXBnpcfRFmhwJy, YzrgGknq3xd79yPM,
Z1AWhFKDjPGmNnYM, Z6K7m9FDbJCrBhpd, Z6MYXCnaGV9QKFDH, Z6X3pntfWrhq2Vma, Z7vQFh1nKNg8a3Lr, Z7z4qGpkng9KMyrm,
ZBnLK3ADYyFf9Ckj, ZCpVdXW13hYbjngD, ZFnQkRvXqGCf6DAB, ZGPfc7Y6rDzvQXmM, ZH1xr8R46jNpGXb7, ZHhbDAfgNPGw7jKn,
ZKFfkr1J4XaGP38Q, ZL1bPdN6TygG2zKp, ZPW7wr86jdk2pKJy, ZPWz7L8drBYkQXCw, ZQMAmzc6FfCbjrpJ, ZV9NHvY6Mf4tkGhD,
ZWGp4DAdXr16PBjn, ZXaAqtD1p9jPWMVB, ZdvNnqha3XM7zBPw, ZfDgNtF7YnaTjCdJ, ZhbcV8a73jWz96PL, ZnkAdLhXKGMNPDwR,
ZqL4rQbz1VkWYX2j, Zr83CpF2XTaRtJ7K, Zvc3bqLd7jXAW4Rt, ZxG8YFkayg6A9NVB, ZxGp3QN1qj4PX62c, a3LZYmrVyANc4DTj,
a3vtxczrn8ghHDVd, a4cHhqv8BFM3mKdb, a6DXxB1YgA328ftG, a9Z32rABdTN6Vmqf, aBJQKkgj127X9Z3y, aBV2FkWpH4XnR61N,
aCf6j3nHTZxYmLcG, aFftVY82H6PqNArD, aHCZcbXpN8Rdm9Kt, aP9JThc8pAY4B7fV, aQGfzxbvgPKTB3MJ, aXg1m3DqtvYybKGF,
aY4bHNyGD2Z3Xg8j, aYf4hdAQgHjxtnC2, ab9tnkPM3D2HvpVh, adKbP1CTxNfqAc2v, ahNJZDpnk2AjcHq4, anFYDgCwtr7LZWGX,
aqWfH4TmyhAGX37c, atdCmHQKjJqPvB8M, atk24BMr1PfjVJRc, b1R2hDP7ZTkJzMwN, b1kBgPqM73QcRF6C, b6GmRJQ1rAnpHh8F,
b7rdtnG4wJDc693M, b8pHRtyVLXmAwrWd, bChMzXKrvHVBnZPJ, bFBk93mWvrMYTzP1, bHVaWjXGP2kCJxpQ, bL24F8nQWhwJPc9D,
bMFdVnRhXyvHKW47, bQNMKCm83tPgjXYV, bR36KWrN1AqhyvpV, bRfPGLA3Qp4Dn6xa, bcMgXDyQR7m19fj2, bdKYyatF2DGZhfk6,
bdq9MakTpZ3K76fA, bfmh3jwygC4V9A68, bftwP8JyRvdXT19n, bg1kPamt46AzyWdC, bkgc1HqwAxaXmtnQ, bnzmB8K3GrZPQthL,
bpAFaRQj4BJ2CwZ3, bqP8cM3gk6XNxR2m, bt74WwCDTVPkj1g9, c793VDkw4BCGrf2N, c8R4bAnHpmFTzaG6, c8adJBf73bYKzGky,
c9NXwA7mMbCL1ZJD, cCARyJa9bgpBkZXK, cCDmAFGP1x7jkNKL, cFfNqR2wJjm7tHvB, cMLjfF9XTNbqWkmQ, cRg6KJwTLa3yV1xX,
cXL1Zp2FjNDnPdTH, cXaYBmqAPbgk4rH2, cabMkYdrz41GCT8V, caf26KzCBxGvAdgD, ckGLQWY7NRHzhbjT, cp3nKdhb8XqGT7VY,
cqwaR6bk2MPfNAWK, d2N14aZAX9mWCt7j, d2cyKAgjVBDraNvp, d69tmxLbpG7Wq3kh, d7A3wVGgLqa1CDN8, d9Ka62BVGpvRCAhF,
dGwhT9vRYBVLCJH4, dKnYzPTqv8JCM21t, dNGxDQ9jaqp1gnbc, dXRxaK8ZT2Mm9rDC, dXc9Gn6NVgphaYQW, dYCrJWv7cgAjLKbq,
dZ9XapFTVWH14MJ8, da2hzbTn6X9fHYKD, da73yLDGhgBAVX6Z, daNgYy48ZrRnJCX2, dcB4g8pFrv1H2DLz, djQRFhNTXcH8GK9v,
dkBPyvFAbQYzRqc1, dmaVyGQfhz6bnCNx, dqwP9NbFcL2CZXJv, dvkVnfJ7DgGKmqrp, dwChg23RHJFm7bV1, dzLtDay96pxgZCMq,
f1ZCycbAthJg7qBX, f23vQ89aRmVtNx4A, f3hvJkNWbpHPngQz, fA2BqFcawjW6KkNx, fD7VCt2WRJrhzybn, fKQNtXByhGbACmFL,
fM8JgtDNW3xdYayK, fWLgzMYPtQRdF3Nj, fZVgPA2XKcxYF64t, fZXLFGKakABCtqrg, fdDpH4wF1RrL8VGC, fjBLM6NzGkYvxKdA,
fjGpY94ZAMybKtdF, fkatGFW27xCwJDrT, fmwtzVdCMp2yZY67, fpgRbDCBT7vW1r4w, fr4dzjT3Dx2WkRZB, frBP81qtDQFc46TY,
fzLvGAVxP4my83tJ, g4xCKbBzFNA8GDrT, gAX7rnxD6qvdwKTY, gAfM4Hjb3968pmFc, gCH7z2k6DnpjF4df, gFp9AyntNQVqJMmc,
gHcdFvDMnTjAp468, gLTZdRbvCFAaNQVh, gM8fC2jDpFbZNPcY, gTxCDJHRPB87G3tK, gVjcH8wDMq16n4zv, gW3Lq6KYRfTaCAX7,
gZM2vjAfpdt3YwKk, gaQPAhN7zfcFd2XB, gfb16dDczW38TM2j, ghZWPwF4Vbx1HrGd, gjR8KW4cDGQvpPJa, gk4XQKb8hvM2FVrR,
gm1dVZJCztNTwq8Q, gpqyFGB3MXWcdjQK, grTNcG2M4jmZwy8P, graALD4PMWXdbZC3, gt3w2nyX1R6NaCd4, gvnAQwDWXt1b7Nqm,
gwQXbAF4pB3DVhHm, gwQnyGNH2tMAzP8a, gwvyFrZmfqcX92LM, gxYAHdKTR73Nqh1W, gxy3B74pZD9GYHbX, h1zBK8TXnVgw3PCm,
h3gnzVkjRWw78f41, h3nCT1KLgZwG6PcY, h4rz92nqtFLMJp1m, h8V4g9JqYZFHcjMX, h9txYKraHwfn26MB, hCcpAt8d964yVafP,
hDWa97P3NxGM6pzB, hFd38mrtGvzTXMWV, hJ4DjayTg9K3XcRd, hMApVk2nrZmH3N4t, hQzFcMv7ptPgTjJx, hRCgBNb9QaZ2D8Af,
hTXgqGVtp1abjC92, hYg1Jv7QpkVBD2wT, haNxTdBntGHXD2j3, haQj1VYvfZX47GHq, hcZpHXarFTGAf9WM, hfc6HbNWJ4FxV9zd,
hjfbJgMBPCTGmyrt, hknaKZb92zLWM673, hmACT7MGjPKNrbnF, hpd6BPmjGbQv8TyV, j2H9xm3QhyrRLCKt, j7x2dX9DCc16kw4H,
jAC8tVapJmvbLPrw, jCNKP1WwR2FY6AGL, jCz8xtHAa4L3MyvD, jFcBZDahNHV27p4g, jFgrJvkhQDVdc2Bn, jHy49qkFmcprXvAR,
jJhnP26mbF9vGZxk, jKzM438agGtbyHcX, jNR2Jyh6VdgYp1FD, jNbPpkr6v37hVXF1, jPzTF2LmCQDwHcXp, jRV4tPAG2Bp71Cd9,
jRk2FV36QcJvmx7H, jTb78k3JWMARC1V9, jWyFbGKxHfTX9P18, jZ4hyp1dNY9LK62x, jbVT9FcHn1kaJKwA, jbZzq27MhpwrWfdN,
jgLwDvQmCXb7fTHy, jnbzXMcZTFQPdVJN, jtPFL82np6Y41QAf, jvanrBGypzW63D8T, jxdcJwXWzqr7Va49, jydPD9gqtZNQKWXT,
jzMf7JGracYWmvDK, k1VPQZ6d9aW7MGXt, k1WNfhAnJrHMGwBY, k21c6dPT3zHr79qN, k4ZbWY7chrAMqfTx, k6qa2JPBHGvYdWnT,
k8jfHmG1dVYNvxwh, k9LDJdjqBHv4zb6y, kDJ4fpxHjYCbTvnK, kL1g29NH7MhXvBRQ, kLMPAKXnJvC7Q1zj, kLbc6g8YfXwxHtTC,
kNFDnMJXZcyrpLBd, kQH24ATyP9Cp8dtJ, kQRhVY3xvnbj2aNm, kQcq9hWxPMrRaF3y, kT1PNbfgAKvY84rz, kVhZJPtRaDwr3Y9G,
kXCv8JGrBKRj6QNg, kXtwmgzJ8hT4rK7d, kYGBvxfCXP8J1ANg, kbT4p9qygX6xJGAh, kcH9Mxhn6Kbmt2zD, kcdatQzxjNJRTPXM,
kpGFAabzQhXyd7vn, kpn9X4VGrdcvQyRj, ktXHy6ZJL4pMwBqA, kwpRYQATH43tvWfP, m1pLxnNYQ7zVP8Hh, m3GbaCBXw1dj6rQL,
m3X8pqB7AxkcKfVw, m4fkcgFvj9zaAWBp, m6HYbtBL3c8PF1ad, m6LZPyz7BV2cfa9F, m7Jpja86QvzX2DVG, mB3PXJdpxfrAVjZq,
mC4grGRVQt7bWzaq, mCw93pr2HaTYdVfA, mD46wk93VgWpPxrB, mDap4t6xdGZfPFhX, mDtg7CTxPqhKzGvQ, mJw73rM2Y84zcGCQ,
mKqy3j2hkYRabZCQ, mMRcHfA8gFZjnP1Y, mNDwAgTbxnX8MGLF, mNQpyJGVzdhrRgCX, mPCGV3ZRNy861cDf, mQxY8pRvq6GZykDj,
mRPDn6wkAvrhxa7V, mRjcDJ4fgCba2H18, mTCK7ZB2chLJzWvj, mTM1kZ7vJPDhH9Wq, mWJ3phR9B7f4xYZq, mbxGqzRJXVZtyMpd,
mdLfBQh968nV1CHv, mdqwXZT98yF24fhG, mgdXYh2kLfzaQvTj, mjFLvfkGr4yzN8tA, mkP4ZBTpfjAhHqVR, mtVK1Xp37RPwvzH8,
mv8PXLADQphy2YbM, mvLFADcnXq6PyB8R, myGVwL7f8jd6krZ3, mz62yw7Y4L1cRtX3, mzAyCcgKFrnvqGhL, n1bQY79hCWDKpLk8,
n1hNyVzBgqT3xQaC, n3FgrYxVCWZfpRdQ, n3cygZxBFVYPCtdK, nA1c4kyhBPDV3Tr8, nAZxV6PHfGpraBtv, nAcjYHva41tdq36F,
nCJWGX2zBj7qaypN, nM8ZvpbrDqNzFACd, nNxzBYpg2vmbtajP, nWJDzGbYyvFCr9fN, nWZzvyNgMLAmHFRb, nXkPaRgHQ8LGtAyC,
nagpM3v4PfNH2Krq, ncHLBQvGf1VK7WJP, ndH6bMf2zmGgxrZQ, ngpaHJAVwGTPLWNd, nhjRJ2zcZ9mYy8gt, nqY4PrcJ8CRD2bwG,
ntR1qMAWHwmJdNXb, nvA38fzJbMk7BqGP, nxGq1jY7T2pKF6WX, nz3qta71kXvKAFgm, nzYCARkVHK7wM4P1, p1MFJDHhPNt4cgZ6,
p294mh3PCQLqvT6a, p3PYnwN8RBtdbr97, p41chWQk73BbaPJF, p8DcvtT1YC6fwbmX, p8m2wKQLHhcRXTPa, p9vmyLhPgCf4tN6D,
pGCFgcnQ6DLYtAyN, pGcWbJ3mADyT6wYd, pGj3B7dnzKbDq6Qy, pGrxZ1mjHgFkRDbh, pJa6D7cbg3yZ8NMB, pLtR1ncCYDyKzJ3B,
pMdnV9GJwPBcKQTX, pQtqkMxmTwX4F1z7, pTFt2yWhkJrDGRmK, pVNna7r8qH64dcRb, pVcFkdBwh3LW47r1, pW2X1rdwRLPAtnq6,
pXcQRNCYTDb79q3m, pY6MFz8Zck2Bqnv1, pgQfMcDWZhKGrq76, pjzanALHMm4cRyKG, pkPK1vjc2t7rTgZH, pqKWtfN2n4J1TGwg,
pqZbQ7J2aHWjz3tx, ptMCf3y6Wk1jg9Rx, ptXRqwAZCMh6kNKB, pwVcnYPzD7XjAm4t, pyhwdHcqRamYDXzK, pzy9Bhkf3rdVaTLF,
q23KFCkvcj9wBWga, q69HajBV3gTZhcCM, q71W6NGyBK93cp2m, q9cwaZbQXAWkPCH8, qAmXf9tZnvzCTQkK, qDfjAC6HkvTZWPLc,
qG68VWwXrPKvfFxh, qKAf1PwxbX8vjdYV, qKy8L1Fz7PjwpvXT, qLMkzwp97H8rAJWQ, qPGTcLFKjVR1C6Q8, qQAVXnmHLNb8TvGJ,
qV6WhG3QwgnrYT92, qWD12NRamtvZ6LKY, qX2RLKvnyhWVt48b, qZHchLpJYMRQrG1A, qgrct1z63XQCF7vp, qhKVdD93LH1PTQxm,
qhNVgACxp1TPXfbQ, qjHF6tQ9PdBfJTn4, qmhtZnK3jYACTWgD, qp6P4GLHwa8mdVjM, qt3n6j7H2pfdvNTF, qtVHcwza1QDN4nG2,
qtfJaPZzGRw4hTg8, r1TZ4pzxjc6PCWyN, r9Wd4xmqNzP2jaAy, rCFm1pdgknvtPyqw, rDCpd9J4jPFtqbWM, rFC1KxH2MD8hfn7B,
rJ8mHR4by7cPxnBN, rKmGwcgaJfpq39B8, rLyBQNKtDWg62mHc, rMydHq3vx9wPjmR1, rNmcdj9HkhAfv1tD, rTFJPA84KRG3gMBk,
rTVJphLgkAaxNqBt, rTcFgPqB2RktaQbL, rTzFjbtDqY4xVC6f, rVhy4TwgCX9jMQ7k, rW82MzFnp6VRLa34, rXAdyCnkhqHN1ZDt,
rYj7BxLKmAN8t2fv, rdtjnfKcwkvN4Zhb, rgjPnt9fdb2LV43C, rgzWPBMCLYhcyNwK, rjxKNT7wBFPM4J1v, rpGhF49YCmTnXB7v,
rpa4CbLcPAzwhxkj, rpavFzHCZwqD6mbc, rqGyz4xg9AYdnTVa, rqyGxHBg813vdZT7, ryHCwcz92KkPhvn3, ryh6MmLgBZNFqPkp,
t1yGxzP7L3Aa6CQr, t2hXRgcLaf3pwdDJ, t9PLr4H8gdkXncRZ, tA29NyM6arRXTJzL, tCRTq1FWGLXnJVma, tGpwdHTaDmVhgvP9,
tKA18rMLC4Njn7aG, tLa8PHcGpWX9qxMV, tMAQXCTvW6YcfZy2, tMpK7wQXD6WfFcyN, tNW8cRjTXDhC3Fwq, tVj4Lr3kgxQRNaAw,
tXPbzk3Ym8vFHBVQ, taRFk3KJ17AdmWBh, tdx2Hv4ngz1BKXhy, thTwHnVYF4J2WN7P, tkKvpNWbL6x81MdT, tr3H4xMAqLf9DXQa,
tr4wnmvhKCJ2786R, trWNfC2GZQJcjdYX, tv7qQjA1yY4WX82G, tvpNxRAmVKLQh6k7, twN4W6cRgDyMA2vT, txRbXZwMJm4BW7q6,
txVrY43FmBdCXHw9, v2pqdhYHyKCftJ9F, v3JRZVCbL46xNfMP, v3zFR4Kkfq7McbwC, v6H1ZcbA3MxWtCRX, v92H7xhkjnKGLrBq,
vAHRKrZ18kgJF6xG, vANqtacy7Kw1PfYQ, vAZkQ4KqBPTHYdm7, vBZgnfrHYACw9Mzt, vCBPWqhJXdLkcA19, vGxLrFDkg823p9qK,
vJYyTnPtLDfpr2za, vKCTVfaLp2hy3bxN, vKtBJDkxHb8y6ArM, vMfY2dGH8CxN6L9q, vNPnZjryCdJqGQpt, vNTdcYygrDPFWXk1,
vQmaD63RcLHk2WN9, vRJ4wdAfTCX6tbYN, vRYfZ3h24XJQpyGt, vXmtBzAgJGkyDCrT, vbpkW6YzanfxgNd4, vcdKnPtkXVF4RQxW,
vhHkwZ1cQJYnfLDt, vkMcXtA8pWJGxKyq, vmWGpkna3cQgBxbV, vw8BhyC3TM9XJZzf, vxJPNwr1FGnCHpTA, w6vQNqMhYFcWDBAk,
wC2pGtAnLyBcNDj7, wC9xrvghAYWG1KbM, wFQXdZknKhAvfyaz, wKZgQHdqz8Wp9FMa, wRBLd8bjVnvMqKZ7, waT1V3RrycKLP6CY,
wdTxDVZjHkLChfnR, wfTXdvbpt41N2AnD, whGTPXkxbFfMCLda, wkDVn8bA9QgrFZCt, wkbf47F1WQjRrvNt, wpYZMtGbKm2nBTQq,
wrzBmbfCdAPa8QKD, wvNWGAzc6Yxp2D4T, wvatCknQRA7x3YhZ, wvtyBRzc7mXfbZV6, wy19QPBmNYdWbjkg, wyMQ3GHq9vahCYbr,
x3LngQkX6Gfc1V4N, x4G6DvR9HQhW2nYZ, x4zdRLtq7mZ6wD38, x9PbAKQ4zBRW8yYD, xAHXJLYPCFcb7a4d, xAaNpWfYjDRhrmMC,
xDwFaXG9nCqjmKHQ, xFY1LmP4twqnyGTR, xJKy8gwqzmvFd3h2, xQy7YfRrB2mF3ndw, xRgtMJH93XbGzBPn, xWGB2XrgJmFc9QDh,
xc1ZpdyRQzNFtbq3, xhBFVY8LZA9DpgHt, xhzFqGmY3P4Nr2QR, xjPJacbzvnXrYKpM, xkYm63jJQhgqyf1p, xqCYf4nQh1tcNrwz,
xqa8TPVbRkC62MW7, xrNLvPbAZBVkCY46, xtFrvz1nGNcH2CX9, y6xbWnBDtGdTMC83, y72Cf4pTxQ1WFbaV, y7BHgm1pwa3Q2KGD,
yDhWKJPcp3AFnY9w, yGhwxvjFtHPb3pCQ, yWc8Kk3B6jfqFDmp, yYFjDNk7vbH8Tzmn, ycJXQm8x2tTjZgkG, yfGLgvpWV1rJRcdM,
yfdCN1t8FmzPxYMD, yfwhbHv8JBVXdGCF, yhjnabTfN9RMz8Pk, yjCrB2wz7QVxLdvA, ykGzhvaqbADp3TXx, ytkHZ2MNrvpx1YTK,
yvbCrQW82PZBTNt9, yxYV13QvKbFD9azr, yzfRac4wTXKQ1CG8, z1XMnKDH3NfAGkc7, z6MmCZ3HRdp9YWrK, z9dA7TJc1m2Dwk8x,
zANpjD2vRn7q8YH9, zAj2RWMtnmdX6D47, zJgM3rTtmLkKxyd4, zQHBfLVNPWqYdrv3, zRybPNv3hAcwtf7J, zVGbtByLrCv9kX4h,
zVK9BrM1Ht3wDbWC, zYPAwt4gc1GRDWVk, zYjf8K7Xvw2QhNAg, zawngyXWJ3NdjT1r, zd4rcDQ7f2j1bJ3K, zgAGCB4mV91KhrcR,
zhyBJnT3D4Gfc7am, zmJxXw9jBVDnZ3AK, zmxwLqN7raAvFgtG
