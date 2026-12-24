# EV-0074: A hawk's level 30 stats, and its crit, hit and expertise from the tamed pet's

- Claim: at level 30 a hawk has 5% of the creature health and no armor or attack power of its own, and takes 80% of the
  owner's ranged attack power and 30% of the owner's armor; its crit is the tamed pet's, Ferocity included; the owner's
  hit takes misses off a hawk's swings and the tamed pet's alike, one point a point, and leaves their dodges and
  parries; the owner's expertise takes dodges off both alike.
- Sources: four level 30 combat logs (2862 hawk swings, owner ranged attack power 407 to 1023); report codes not
  recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #592, whose body is empty; the readings are in its commits 81651da664 and b89878e6f9
- Later count: the crit, §Count of the 2026-11-25 to 2026-11-26 reports
- Later count: the hit and the expertise, §Count of the 2026-12-08 to 2026-12-24 reports: hawk and tamed pet swings

## Level 30

The readings come from 2862 hawk swings in four level 30 logs. A hawk has 5% of the creature health and no armor or
attack power of its own. A hawk takes 80% of the owner's ranged attack power and 30% of the owner's armor. A swing
before armor was 3.3 to 6.7 plus 0.0179 a point of the owner's ranged attack power. Every log gives the same line.

## Crit

- Count: §Count of the 2026-11-25 to 2026-11-26 reports

## Hit

1% hit took a hawk from 1 miss in 32 swings to none in 515 against a target 8 levels below it.

The owner's hit takes a hawk's misses down as it takes the tamed pet's, one point a point of hit. It leaves a hawk's
dodges and parries, as it leaves the tamed pet's.

- Count: §Count of the 2026-12-08 to 2026-12-24 reports: hawk and tamed pet swings

## Expertise

The owner's expertise takes dodges off a hawk's swings as it takes them off the tamed pet's.

- Count: §Count of the 2026-12-08 to 2026-12-24 reports: hawk and tamed pet swings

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

## Count of the 2026-12-08 to 2026-12-24 reports: hawk and tamed pet swings

- Sources: public reports on forever.warcraftlogs.com, the 1,430 that start between 2026-12-08 21:17 and 2026-12-24
  00:42 UTC and hold a level 60 hunter with a hawk, listed under §Reports since 2026-12-08: dungeon reports (zone 3000)
  up to 2026-12-11 and raid reports (zones 3001 to 3006) from 2026-12-17 05:00 UTC
- Game build: 1.60.1.71346 to 1.60.1.71619, after the 2026-12-08 hotfix; the raid reports from 2026-12-23 01:15 UTC
  after hotfix push 115243; whether each player relogged is not recorded
- Date: 2026-12-08 to 2026-12-24
- Pull request: not yet opened

Count every white swing of a hawk or the tamed pet of a level 60 hunter: landed, missed, dodged or parried. Take the
hunter's level as its talent points plus 9. Take its hit as the hit rating of the gear its combatantinfo lists, 10
rating to the point, plus a point a rank of Surefooted. Take its expertise the same way from the expertise rating.
Enchants and scopes do not show, so both are estimates. Read a target's level from raw logs, or fit it from hawk and
pet glancing. Count a report uploaded twice once, and a hunter in two reports that overlap in time once. Leave out the
reports that start from 18:00 to 21:00 UTC on 2026-12-08, while the hotfix reached the realms.

The first table holds hunters without expertise by their hit, floored to a whole point:

| Target       | Owner hit | Characters | Hawk swings | Hawk missed | Hawk dodged | Hawk parried | Tamed pet swings | Tamed pet missed | Tamed pet dodged | Tamed pet parried |
| ------------ | --------- | ---------: | ----------: | ----------- | ----------- | ------------ | ---------------: | ---------------- | ---------------- | ----------------- |
| at or below  | 0         |         12 |       2,540 | 1.73%       | 3.54%       | 0.83%        |            5,715 | 2.33%            | 4.04%            | 0.61%             |
| at or below  | 1         |         28 |       5,019 | 2.09%       | 4.36%       | 0.88%        |           11,320 | 2.69%            | 4.05%            | 0.75%             |
| at or below  | 2         |         54 |       4,695 | 0.94%       | 3.62%       | 0.66%        |           14,921 | 1.43%            | 3.58%            | 0.72%             |
| at or below  | 3         |         97 |      10,262 | 0.44%       | 3.26%       | 0.58%        |           21,523 | 0.52%            | 3.24%            | 0.55%             |
| at or below  | 4         |        184 |      14,915 | 0.15%       | 3.14%       | 0.58%        |           38,109 | 0.09%            | 2.94%            | 0.72%             |
| at or below  | 5 or more |       1149 |      74,920 | 0.01%       | 3.04%       | 0.71%        |          190,388 | 0.13%            | 3.20%            | 0.78%             |
| 1 to 2 above | 0         |         12 |       2,852 | 3.65%       | 4.35%       | 0.67%        |            4,645 | 4.28%            | 5.27%            | 0.47%             |
| 1 to 2 above | 1         |         26 |       7,453 | 3.74%       | 5.22%       | 0.79%        |           14,315 | 4.14%            | 5.37%            | 0.87%             |
| 1 to 2 above | 2         |         54 |      19,406 | 2.10%       | 5.14%       | 0.77%        |           37,513 | 2.56%            | 4.92%            | 0.66%             |
| 1 to 2 above | 3         |         88 |      24,409 | 0.71%       | 4.90%       | 0.93%        |           54,222 | 1.33%            | 5.03%            | 0.70%             |
| 1 to 2 above | 4         |        189 |      62,128 | 0.33%       | 4.82%       | 0.76%        |          134,910 | 0.61%            | 4.90%            | 0.64%             |
| 1 to 2 above | 5 or more |       1239 |     523,490 | 0.08%       | 4.95%       | 0.84%        |        1,093,574 | 0.39%            | 4.94%            | 0.63%             |
| 3 above      | 0         |          8 |       5,894 | 5.36%       | 5.65%       | 1.63%        |            7,138 | 5.86%            | 5.03%            | 1.11%             |
| 3 above      | 1         |         20 |      14,548 | 6.15%       | 4.96%       | 1.31%        |           20,012 | 5.74%            | 4.91%            | 0.94%             |
| 3 above      | 2         |         55 |      44,797 | 4.53%       | 5.02%       | 1.39%        |           62,630 | 4.68%            | 5.16%            | 1.09%             |
| 3 above      | 3         |         96 |      64,356 | 2.70%       | 5.06%       | 1.46%        |          102,656 | 2.92%            | 5.06%            | 1.14%             |
| 3 above      | 4         |        213 |     157,496 | 1.32%       | 4.89%       | 1.40%        |          240,071 | 1.40%            | 5.08%            | 0.98%             |
| 3 above      | 5 or more |       1386 |   1,380,810 | 0.22%       | 5.00%       | 1.53%        |        2,010,461 | 0.33%            | 5.03%            | 1.05%             |

- Misses: the owner's hit takes them off both alike. A fit of miss = B - k × hit, by binomial likelihood over owners
  with 3.5 hit or less, reads k = 1.05 for the tamed pet and 1.25 for a hawk against raid targets 3 levels above (142,256
  and 97,646 swings). k = 2 loses by 70 and 33 in log likelihood. The other target bands and the dungeon reports read k
  = 0.6 to 1.2.
- Dodges: they do not move with hit, about 3%, 5% and 5% against the three bands for both.
- Parries: they do not move with hit. Against targets 3 levels above, a hawk is parried in about 1.5% of its swings and
  the tamed pet in about 1.05%. The count does not explain that difference.

The second table holds raid swings of hunters with 4 or more hit, by their expertise:

| Target       | Owner expertise | Characters | Hawk swings | Hawk dodged | Hawk parried | Tamed pet swings | Tamed pet dodged | Tamed pet parried |
| ------------ | --------------- | ---------: | ----------: | ----------- | ------------ | ---------------: | ---------------- | ----------------- |
| 1 to 2 above | 0               |       1341 |     569,602 | 4.94%       | 0.82%        |        1,196,481 | 4.94%            | 0.62%             |
| 1 to 2 above | 0.5 to 1        |        141 |      62,647 | 4.18%       | 0.73%        |           98,331 | 4.24%            | 0.53%             |
| 1 to 2 above | 1.5 to 2        |         48 |      24,043 | 3.85%       | 0.64%        |           40,886 | 3.79%            | 0.43%             |
| 1 to 2 above | over 2          |          3 |       2,691 | 1.78%       | 0.26%        |            4,559 | 1.32%            | 0.29%             |
| 3 above      | 0               |       1553 |   1,518,374 | 4.99%       | 1.52%        |        2,214,616 | 5.03%            | 1.05%             |
| 3 above      | 0.5 to 1        |        147 |     148,539 | 4.26%       | 1.45%        |          175,442 | 4.25%            | 0.85%             |
| 3 above      | 1.5 to 2        |         57 |      62,754 | 4.00%       | 1.41%        |           85,047 | 3.92%            | 0.88%             |
| 3 above      | over 2          |          3 |       6,055 | 2.53%       | 1.35%        |            7,611 | 2.26%            | 0.87%             |

- Expertise: it takes dodges off a hawk and the tamed pet alike, 0.7 to 1.1 points at 0.5 to 2 expertise.

### Reports since 2026-12-08

12M9h7RnAYFHzP6J, 13YatB2J7q4dTvF8, 1Am78zGVH4LwZYxv, 1Bvjd6kbPntmT3M7, 1DB3qQLcpv47MNwm, 1DRNXMjxZgdJPycz,
1KwTkgXAYC7vbqVD, 1M3qmjR4PrXC29kz, 1Nxa7W24yTvVQ9fX, 1PFanf48WrmLZRhN, 1PzNWqKVCnJhHxGw, 1QgnkZJ4zhtc2AVa,
1Ra6vAtG2MhHNQw3, 1RvZhpWfrdVnbzLG, 1TxPWyA3Jg8RqCrB, 1VzwCy2g6JLTHbrQ, 1WNazmjRbG6Bp8HF, 1ZMPXQvLmDW8NYy4,
1ad4prW9zPXNFgmj, 1bDazChxjMpgRFcn, 1d9HjKzDyZQgqXtT, 1dM2Q8H4XLzYDPT7, 1mJz3HZRCYhdwjFW, 1mvBPGpJywW7xjTq,
1nFtr8hGpJ3Vg4Pq, 1nvQJzTP43bmr6MW, 1vcKM2DWLmfztT6d, 1xz8PTRanpAbKJVB, 24QtMFPhyfY1Ck8V, 28aYLkqv6GXCP9rt,
29KtMTj1vdhWBn7R, 29NQgwyWGV3DcZKj, 2D3wcVBWFC8HKyZY, 2J3mvacRdthKYPyw, 2NCP34qvmGTMzctp, 2T9C7Zm3dAYy1rXn,
2TVXJcyb7Npnj4gx, 2VyxbWNrnLKcCmPw, 2Yw7qhRXJ8jbP63n, 2ZBzJpKANmPMXDfr, 2atDPfVhvTMqbnXm, 2bHKxtXdpvyAZfQm,
2bkZ4tGL3CMNTRap, 2c8M39nJCpWNrjhB, 2fnMkwCcLpNjbFT8, 2fta9v38F6bMBKmq, 2jA9tZNhkf1wJ8bz, 2jHdhkzVbWGgc61r,
2mTCwAVvFYbhnX7G, 2qXwfgt8PxC9A7cB, 2rZhn61dJNVjaMqC, 2rxZAdfVqRMyPDFB, 2tYzTLnbjFZN94rq, 2vtKhCp1w4RHyrfW,
2vxdpMahKcyTF73R, 2xkK7JhrtMvmYgDq, 2yTp1zNhAfYjFL7b, 2zGY89LDJ1gXphyA, 2zadLQTZvGFJRyM8, 34HBy26j8PDAVhRt,
382Wx4Ytvgpd1nMD, 38rGpnTtRc2ybhd6, 39FZXH2TdtfBa1AQ, 39JhdxyZ8GWzmwL2, 3BWrGz1ALXbm2RHp, 3C9DPyAz7NxwckjH,
3NAPd1yk26qfGCxb, 3NK7DYqdWZhRVxc6, 3PKHv6R8tnjTfckJ, 3Z2vJjKTpCa6z9xM, 3ZYHjT7MpLd6yk8C, 3cb6gKvLfARMpPHt,
3cbxJtdPGaf4hFg1, 3gjQvLXZt98mFRV4, 3kR6JQLbCHFGx8n1, 3n19jPTNYJRdZ4z2, 3p8CMPwV9xcDY4jy, 3qQ4bfBLRxHYT1Xt,
3rHaCb9DN78VLW2A, 49mHARtxTYdFrGz7, 4CPfw8qdQhZXtcpN, 4DtR9kXTzWG7bFNc, 4LJ918c32Mb6XxNj, 4N17BFx69AapRKwG,
4NTxRvM1BwcZkaKW, 4PChmwAXQ6BKzV7T, 4PtM18dcznAJYTR2, 4TKvYCbnqB3rfacd, 4V3f1YZyBHxgRkWh, 4VRadNjyGCBmMrf7,
4XhmB29ZGJkWwRYC, 4ZG3HdLDzbjpNP7a, 4ZxKNqpDFGtQzmw8, 4aNDKvCjXtGmFf8y, 4bp1YcPVQ8qm9gnA, 4hWMdFgkQn16TXKz,
4kKnxzdqjVyQPMhY, 4nXkagRry2NA3qT7, 4rkdzqhP9ZNR2D7Q, 4vctrAF27fq3YRTp, 4ycMVBKtPjFAWzHX, 61yCAjk49bafZcX2,
62MbhRFjCY83cxAQ, 68JRFHYxt9WDL2Cz, 68VXJrw7pGqcnTWK, 68bpg2yfFR1zv9CZ, 69ZY82qcC3vkFgHA, 69djcX38xykLDMbz,
6A1mzGLkFdYXwNhB, 6Akb4Lj1qX7HZP2F, 6FP2btqnpGmTvdrR, 6FztyXBWKwaC2qGv, 6HVpZYkCNRMrta8K, 6JcYBvRadWCKVpQw,
6PQgJ8YFc2h4rxfy, 6PqVJRGh1XMYNKxL, 6QZMT8GrVtf1WFga, 6Qwv9bn4XHM7B2af, 6WzHNQca4bhBt2mT, 6Y1rgtfWdHpnX9yx,
6Z3H8hfLcW7Xytz4, 6aJ7zZhNpb3TMVkt, 6bPMFagYv3DNkQtG, 6cjFhgpRHNG1tQ2K, 6gZjXzADLkbfB1td, 6hyMG29jvXJpc1N4,
6jBnYkarQpdTtA1J, 6k2cYwN4vLFCgZHA, 6mY1r9CGfDMvHctb, 6n2rBT3c4hPfxRWa, 6qYbXM3vpgjyZH8m, 6wK3GP9yrvRgqDck,
6yWtfJqR2zHNm4Vg, 73LX4VtfnjMPwG19, 74xwDPH2QgWypfBk, 7Bx9vbtCyX3NQRmV, 7DaGhFnpz6f81xKr, 7DqnfjzTtPkmcXgv,
7GcHn2TWmvBQA4rt, 7H4PqJgpkyvXYxw9, 7HNGyKjX2MmfxTnQ, 7JThq4L6ZFaCQ9AB, 7MBd4kQ9vGJjA3Ly, 7NfVFPYThGj3cZHz,
7PJDkhAyaHF93KGb, 7PQ4hpFXWaVDbT6G, 7R12FWd84mypQBVM, 7WJTNpdmcCgnLDf2, 7XgbdPx4pJ1zQAw3, 7YA3tMBc1XPQLvyb,
7a9FD36QjJMxXvcr, 7cCQVjy2zTbtJxKf, 7cVhHyLdW2KQMAYT, 7cafBX1wjvqL39Mx, 7dR6xnPzMryBt8vD, 7hwJZnfzqkPmKcVF,
7p2j1yFTcxbgX4aP, 7t96y2Xm8aMYWhLx, 7tDFYJvn64R3HGxL, 7tT6dgKYG4H8cxRW, 7xh36CXcvjTPDQbq, 7y9Rkvn3fTVXjxGN,
7yJcfMKtHgVxC9PR, 7yf2FrKCpL3PGWn4, 81dx9Dw3FZNRYQfW, 83NfmkBaQY4FHbAZ, 83zWwbdRPQc6CnBx, 84dF31hPLtr7Rgyc,
8AvHJ3rbxNhCw21j, 8BP9btgLKyC2ZFVM, 8BrxTqVFHNR76tba, 8CnKqvLMGwt2A3V9, 8DMCzvYH93cTx7nA, 8DRqtjQxwFKnNcyg,
8DXtv12PZNL3rzc6, 8DawAV3dBpyXzHTK, 8F79jHnyQLrz1xVW, 8FzJbPGHYNXkMQ21, 8KA7hWqXNrTZmVdf, 8L7QkyYGtArpfzWM,
8LdAJKNZ71CtcQkf, 8M1myfwWbXgqVCKP, 8MLPKqxhkvVt7jQn, 8Qq4pRB62thzJC3k, 8QrjTDm3w1LcJvbZ, 8RA2hy6rTxF3ZNjK,
8T6fngHxhGKQ4V1X, 8YBAadFXQJKy7TRj, 8a9gBVHjhR3Tqdtv, 8bGfqmYNh16FdtQr, 8bH6kWLaxTVm3ynp, 8dYpjzVHy4hJq1a3,
8dfDjqXKNmY6GMrW, 8dkLXV1Jvw9hGjC6, 8fhxgdGvTapX3YL2, 8gf1pCKbVPcZnaYy, 8kZb3LvKVzpXyJ6c, 8qQTcHdhDFpfnjG3,
8vF49Pwc1d6fkVZz, 94Vx1RFtnk76r3zc, 973gAyKwC2mNtWvk, 9AwtP7XWYfqCJRzN, 9C7VrLMWQxAKbY3k, 9DWFfwG6Ay3nRMdq,
9LZ8gavRbyjwQJCB, 9Lb3Ba1jWFphkG6f, 9Q3VHaAZjwDqGMB4, 9RVjHKbnwYaB4mdD, 9RY6gWxVNjb4dqMy, 9XT6t7KLHqabZCrz,
9Ygfjk3VKxwcpv7R, 9ZRMwBqHk3aW1XnA, 9cAqnZV8rDgtjFvN, 9krfHTPa86dcZJLj, 9kxfRHmqp16W2yFZ, 9m2VZxXJrALMRaBG,
9m3FgqYdh8QvaHJB, 9mMp4jRfhKbgXqxV, 9mTC1vwjF3kxr8fp, 9qGmfb1arnDHhVQ4, 9qgynAHCrMFhZaQx, 9v2qK8Xp7rGt4YFc,
9vTPjbMJCALXtVYm, 9wc27pBxhRZWnJfQ, 9xg4VmqQ6HYXGhBK, A2ztNg1w8jcRLXZa, A3Nxw19nRkQmD8MC, A4fN8YKF7rqjRbQp,
A7tcdHJPbkTj9VYq, ABGRqvLt7Xn1FW4V, AFGTVPbXQyg8hkp9, AJBmwXqjdtCfH4KM, AK8wmRNn3vhcVdyx, AKX76xwDyZWq23Rk,
AKrmy2ag9D4THpJC, ALp8RTwnDNZktQCm, APW9tgfwQVhyznBv, APrLzVMqZmYdXhnH, AY9B63MRPXKdvcn4, AZCPNRawDVgWdbtF,
AZMRYr63wyTP7aJd, Ac8HTNCqwX1yGK3Q, Afq6nDYN27Qgr8a4, AkJjZ6HRYtQB1bpM, AmV7x6ZBH8GJ1dDQ, ApGY9VX4qwKtx18W,
ApPyNXc4qVLrhFYw, ArYZ3vpmadqx7hbP, ArwKmzcQLDBRhpV9, AvHKLFRt8qkb3zrM, AvdcR9fWqmHJ1GTC, AvzhCWy1fdFXQgt9,
B1A4jwRdg2KztykF, B3vbrRApZ87VWhFw, B6NhMKw7yTCjkRvG, B6YF28N97P3LA1ar, B6YNCtf2xTWbPmQq, B7qfLVTaA3GHcDt2,
BCbNHPcg2Jftan8h, BFbcxWHfmw1g7K4Y, BHLDYjQTWc2hw3MC, BJ8MdQPatfZrhWF6, BJMCxhFvNGfm92DX, BLFgVxpa4kMPjN1K,
BN3FnqHJphwA2Yy1, BNrkdt78zyHJnqMW, BPAcD6NpZnbdtRkq, BPvTrj6YJzc7nfg9, BQZH46N1vb9JjWwz, BQvxXC6Kt8nWz3wf,
BTgFxW7ZLqC3JkRN, Bh3PCMbQvYA1t8Wx, BhF2Vc41qDCYvXg3, Bjd6WPXFLMcmfRVH, BrZaXGgw1YDvC6QT, BtkcKYpJgX16HbrD,
BwFLHY1MZ3vDN68T, BycmQdPY3hjv2Jpn, BzxkYLrmJ9cwQVZ7, C4ajHtz1JPAphnwf, C8PctnykzDqmYQfr, C9Y2V3cnfmBDjvaK,
C9ka3m1fM2RLTwv7, CB6XywW3Vp8zADNR, CFBtbGmTw4N3HnrV, CG3KWATvPwqtm9bx, CGQRXYAVr8vaZxH3, CMNY34HrgAj7QzFL,
CMtPa1b2mBWqnJXD, CRJYArzgHFjW7QZK, CRK64GhwyaZvV29c, CRhyaxBAGV1ng6YD, CW1z9XDkpJtv6VYd, CYhAPgTLmr78Xk4V,
CbwB8LDfGFMhxn1a, CdXnJDx1hzYZ8aRH, ChJmgLRAtn9VD2W6, CjRa3LPkphDMBtby, Cm8PTkGBfVR1qWpQ, CmQcrbBGfyWT7kdh,
Cp1d6rvqgmyADTGk, CqfwhdmN3PVDyR7M, CryH1tkJAwRW4MZT, Cz938vhbFWp2LyQJ, D16tbJMWRTy2mQ7x, D4qnKw1AB8b9dGLf,
D9Kk7FLdXJ8g4vPa, DAKpTyjcXQ8dhVZM, DFjrZVbTYXaHdvtW, DHkFxXyQtaNBVTgR, DMrQz6byRYfA3dwV, DNVPzv81xLnKCQRb,
DPRgJndBCyGXHV3M, DPxGR4ZmcWbN7Tr6, DRb98qCcKMN3G1Px, DThn8NLHQdAcy2mq, DWYM6TXF1RqB7Hw9, DWvX8QGBd4jxYLmh,
DYbk9cVqpj1KJm6X, DYmfXPkKxNqLdc71, Da2H9bxPctymYndr, DaC4zhgrMQKJcP3X, Dc2gBkMNdKtQ37CJ, Df9Azx1Gk3Tt2c7Q,
DgLX9Bq6Pa17tGc4, Dhz2dWYxCnJrNTMK, DyXB6Tb9QdcZqf7a, F62TZGaBLYwPjD39, F6ct7yxpqHTGWrf2, F6xHzAPW4yfZMhpm,
F7DrbcLHYnQNR1Tm, FKcxpV6AgtThH39C, FMH71wnXavPK6pmY, FMh41wKgtycW273Y, FPgjfJxqA8kVzmHc, FQLZJjn91AdWpDhG,
FVdLGKhTD8fPbJX4, FVxym7z1rKMkbgjA, FZK7YaPG4t92z18w, FZwB8bmyGqHphArD, FaNyjz1LHncdmg8k, FazrM4XdVqQ2mpxZ,
Fc9yhYXNGBpV1qH8, FfQB9KPCRGdZrDvX, FkQTDH3fXMCabPV2, FktpnDBrwW1jXqPv, FmLxA4fRT9q1NhnZ, FmRyGqhPYJ7gNZpj,
FnCwaRfX6hxBYc2A, Fq38DGMWaAcbfHJw, FrV9YagHLnmXW6t8, FrtGzqL4WnDb8MhN, FxaJMcRDqdj7kLCf, Fzb8nYdpK4cDX6BQ,
G2DjW8gP6kJ9LrZC, G72YwLHnK4cWmbtd, GBVZdqyMRcHXnp8Q, GCaWJzdyRqFN9Mcv, GJAdRbygQa7ZMKjt, GN9JvLf1HVMKPy6q,
GPxd9z1R436aVZtJ, GRFjCbghPx6q8zyB, GRfVyFM48rB2NaZx, GT1PM2Kfm7g4H8Fd, GTXzKBpakgYQcJRf, GYhD8VqCLx6ANJKP,
GZkvDf8C3mR2wXa9, GbqYQDTfg7ckhjpn, GchzZt7HQpmfX9kN, GhLXRjdfy1wbr96Q, Gjp8kaZVvAJBCPKf, GpYb2fcNtRarL9Zz,
Gz6T38cKLjNFMxp2, H2T8Pw6xnfDXKNQh, H3BZdkMD4cvNGafT, H3wTLRg9YQkyh17z, H4TBnF2kV7QmZ6hp, H7BQaM43qNzLKvFf,
H7WZdFxkLNAznPTQ, H7bqkA1wL9c2VzXY, HAqJRkv3XF8Zd4TY, HBhmRC7Pp9rbGNXJ, HCKN4tDwGRvFJL6n, HGkALgQBMK8WPyRv,
HJG6cKkFPYhnWf4V, HRTz2fQVvcr1NB3P, HThFRkzNV3dvqMGr, HV3cxdnvWjh7aFXt, HW4tC1hLVa9qTjMr, HWfjtRMghNFJAPz1,
HbACVvrQywZnFDP6, Hdntybkc7aBNzmJj, HgJQY28m1BzTMwkd, Hgxz3JrdYhjbVc4m, HktRwAQxjTPYBfqJ, Hr4nMK2wa6ZWpykf,
Ht2DhQWqFv83Raxc, Ht7XxzPjbNhfW9VY, HtXW3Y7hMv412kjB, HvkYx84zJQfg1FRT, Hwb8mrJhCzavB6Aj, HyTBvLhZ4QJ36wrn,
J1mf9nrW32ARbHat, J2A1QDt63PCzvj8p, J3M2FkHfnpwVcvA4, J4jNZ8tyzMmchqp3, J6bpkT3MWat21LjH, J6txN7dXa4KpTvF2,
J81yNhAjwnBqxaKY, J9d4VHNGBbzDmYhF, JB8bZRADhrFV6WQ4, JBpMAqaDnPKbZNvR, JCdQgx8LHBWDvpcA, JQ86kxqy2tdHWLwz,
JRWn3kZ8mytTXxAj, JT1h8GVx9X6LBbNF, JTM6zXaqjx4LcBGd, JWTQvj64YKM8pbCH, Jb2yQWX9Znq4t7DG, JbXD1K2cQqYTfrnP,
JbfVdZ4NMv9gpXHz, JcYrMgHD62ARtbQL, JcvjCzdp6Xh4wNqr, JfA7dGrT1LQpx6jn, JhY1Z6vLyQM4aj7F, JjA6QyNBtmx7zkvV,
JjGTYZDy7HBaL64R, Jp46RgydamcAzKjk, JpVAN9zfZ3CMYjkd, Jw8HVZdy6tqb3czQ, JyKmtwcXrFQHMGbD, JzGYrPpt7TyF9knw,
JzVntvL61yQ2Afw7, K238Jj7PLcxNDyFH, K3fXbGF84yZWCkwJ, K3j6gTMRBYCxLkGP, K42m1vxkGrZHL69T, K4cHWkf8xFZgNjpz,
K8GQnRbZNaqMdv6k, K94A8CTyqfQmDMbH, K9amr2JG4W7kdNYw, KABb7H1p4L8VvgtC, KAbfBJwQamt4rxVX, KF9Xz6pDmqAkbJTV,
KH7kNq3vLxnWgTaV, KJ7FmzwR6jDnkvPG, KLDG472fBNwMmVaP, KLTQ4pHv6mBNd7kV, KMzV1nvFwDdBP43r, KNPrJxpd8c7gXT3k,
KPz3Ct7xMQa9VdJj, KQ4bxLMc1GBhm6Rj, KQ7H4jRDZXn9gwGm, KQbARy6h9PWfHxDt, KRm8vtj12MVZghJ9, KV2FQCJcLMx84ZzY,
KXH2MqyxmtLQjW6B, Kb3YxDcGrpkHvywq, Kd8tw7gbzmDXHcpJ, KdcYzVNGpXQT2J71, Kjtf2a9xpFwDW7Gb, Kkdt94DRyAjM7faP,
Kp6YCzb4AhWyLVtF, KqGcft2jA6p8J3bB, Kr71Gh4nNCd3mJtk, KtM3LYTCw241Wfjh, Kwk74HWygbZdJhLB, Kx7vDbfkdTnmy31F,
KxFGwradf2m681ZH, KyZaN8pMqkJ2BzwT, KyznY673Nhmq8Mfw, L1aHGNBcdRkTXmDt, L2T9nRD34kb6BMNr, L7aqktbj9KhFndZA,
LAQt3Wz4Nxym1kHP, LFJD9H47zmravybq, LGxYpm6T8PMHbq2w, LHXcDf6mBVrPqARb, LHaTjwYrcb6P1VQN, LKwb2CPN6a93Fdf8,
LQDjP2yq7mWkCrbz, LRJgXK4dhADbMC7j, LRd6ncVjy8p74kzQ, LX6Bwnp9xPVy8bYc, LYFbKpNXMxg1qmkP, LadNht1RZxk6JKC4,
LavDzHcbC3YZMX7y, LcCYA8qPDd1WhG6k, LdbHcpTWRkZzNa1D, LgNdKW2XrDkPa6vn, LgfvFRXQKmMcDadq, LhkbYQFzfVq2gTj6,
LpDAhgnfFk2G48dv, LpYcbFR9HJa21grZ, Lwmk3Ny9zC6RKBcf, LxYrcBTv2djt61Q4, Ly8tYWg13Xk7rAd2, M2Hatfg6rPFkBWw4,
M4z2byVF9jKmRG7L, M8YGyCfRTd69xBA3, M9DNZharmK4cCwpf, M9vArWPYKbJ36jyZ, MCHaxZrgRqpF2AWX, MCKJVDGZTBYrbdwy,
MCdJKFRTVx4rb3WH, MFyg6KaJ1nBWHYNm, MGAcgXLJhtDPxK93, MHABhgD7RJrw4GxT, MHhjLQbvqXgB82tn, MPH1KNBxwAczkQbq,
MQtvrmLjhTBRp3xq, MVgA6GbFq1tB9HhQ, MY394gdc6hwVpXnN, Ma248nwLjXbfgGNh, Mc3avY9qh8GbVwRg, MckYPWmf3R4yTpzx,
Mcq9W8yTjKBQJtvk, MmxqCDz6WcPwn9vV, MnmXtcH7a49C2W1P, MqpRKALbTQ6yGNP1, Mtgp63mh1GP79ALc, MxA4GbZa8TFXwDhP,
MzFJTQnbBrdDLGtZ, MzZL3hnD4YHpr9JW, N16wpg49GTqKdFAY, N8VWZXmhb4DwQga9, N93gHjm6AyanDFVd, N9caDPzTQ7f4xv2F,
N9kjcF8vxDftM7RQ, NArvnq9bpkFG7xyW, NC8MpL2YcKdhQD1T, NDPHdp7qAZtR1Ka6, NFQrTxhPn4CckWLb, NGfDjABt8KZg7qCh,
NKCQL2V6Ywz7fXHP, NLA3KaB96FRnCcdy, NMkhV8mfzq9yZxgj, NMqRZr49XHC8vayz, NMrjGfF23mxC4wdt, NQt4bFrK2LfWhMxV,
NRcbxDk3WaCgrhAQ, NVZQmrdz7jwK3RkT, NYcFfQtx2aqyV7Xd, NZWkG2rKA1dzBm9L, NbRwgm9cY3T4JZxH, Nc7Hta3gTYBDFbVK,
NfADdgrJWXbLnyKG, NgrJv64CYk3AG8m7, Nh3xp71jBHM98z6R, NhBgXtv6WP9ypaFx, NhgJL8W1zcAH3bQq, NjrF7AMGq3cXB9RL,
NknmQZW6PDJxM431, NktQYzA7jGmbFaWf, NmL1pw8CdM3Xnkqh, NmR6d1rzvcQbA3f9, Nn2cPGWYthavdHVZ, Nq1MaFXHd9Ay63Cv,
NrbAgwKPR4GyfJQ3, NtBHWDMFPkg6r17V, NvRxaJMyCZfWT4j6, NvWZtzbCQ3849wAp, NyMKBdjcP9TZFXr3, P3KrRd9twjh1pgCH,
P8AZ9whyYpLqHR1a, PB7vgb86pmRMQVx9, PBaHcdJxCr6VGytK, PBh1CznVMXYF43am, PFJ8QZjfKGg2X3Nk, PGYt4xabvzLHhXKQ,
PM6Cm9zRTFhVr4Lt, PNw2HWCF1pafq7Ty, PQMFjmRyd8rJ9hq1, PTXN97ZtKFJvjdxM, PTfdYCWVxg6NGar9, PWCJtzvaAGkVgwRf,
PWFbB2C8jQMAxYgm, PXFnZ7KYhxGDjcyH, PZN8bxrvt6chq4aA, PaR6TNWxt8KJFbmf, Pdq1pw2QTfBjW8MX, Pdt1Tp4ZxXmAVBzK,
Ph2TgyqdZGKtYNRL, PhCbYBjwt4zg9n8F, Pk9HLcYQCNZRtBbv, PkYAryahmJZgfDGW, Pn8V4B9rYcdD7zv2, PnNpJhQg3RqAvMC2,
Pq8K2c7ACdHrN9wh, Pr9vGTAHFf7QX8Yd, PtrGTAKyJ6Y1c27a, PxbYLzQA72tK1ypa, PxwjMKG9BfkC3crd, PzjTrBmqWHLYvtZD,
Q1X2qzLjbWA3tynN, Q2Hz4LkVaXGRN6Mx, Q2K9tx73fVXMTWJm, Q3DvxBhra2TAntgP, Q3K2rBJgMfhLbvjV, Q3da2KxHLbZvry8P,
Q3yhMNfdRZWj8VrK, Q7TV9zP8k2RfXaHN, Q8gCcDYhHymw7Np3, QCNHchLZ1j82GgdR, QDR6x7d28cL1bhMr, QDgKh817XA6T4LYf,
QF6YdyANtRT1WMbc, QHjnd1M3GCT7V4FL, QKkvMycb4gGY9Jtj, QLTa9VrM2xmk1NjJ, QMA63FmrXxTVRwht, QNfWbmh96JYZwC41,
QRv4rktLVZJGb1DC, QWq6C7AV8aZdBYKv, QY4jCxHm76DzKqB9, QcyqdCajW1Jt4Zbr, Qd6rPypCxNhajWck, QfNvb42YTJC7jFyW,
QjdzhAn38KHqBPZF, Qk62qYhfVBNJF9Gg, QkW7z1p4nVhvMBZ2, Qn84NBDfLmgHzaJ9, QnVPwAy3cFYHWx1G, Qq1CNrxPkZ3Vtm7B,
QqDprzntgJ7xfZyK, Qr3K4jdLynMfwk8c, QrNXPC7BF3n6MW9p, QtZH7jNfYKXvAq34, QvK7zP3aRypBLtMq, QwJZTjkNCRtdLmKA,
QwbkyY9J6fr7DVjz, R13v6V2mDYPQJakn, R7Y6x9ay4Vpgmkrt, R8TcdhVZ3NYH9mvM, RA89QHY6a2dKTDBg, RAM693mrLdPvpqa4,
RHWXDYpvxZPbw3hA, RJT2hP9mjF4bk6AN, RJfAqdTkvjBG6wZF, RKW7pJ3NhjbZyafB, RQXMpkL2r7KvWc4V, RTJKAWDLYZ7mNka2,
RTJbrwZgXFkY6MBN, RXAPtfCyDzwFbcrx, RXgj8kTBJZVH1N9z, RY1CytnTdwP8BxWr, Raw4tcY7G8LjTg3Z, Rc8aNh3TXCwp2WHJ,
Rcx7DFtdgBzhVm4L, RgZ6mPc4XLWbjdv2, RgtzNpGWb2Y3TC8x, Rhx61wbfmBCNgPK3, RnapJg1jqNPxd9QW, RpQtANV8Dh13adzT,
Rqad36hVQcH9G1A7, RtV1yJz2HprDqbmK, RvZwDnANQPdYWkXm, RwkxKBH41rzXA9DC, RxmQwDAykqWaLYVp, RzYp8macbkVBFZQN,
RztC87KqHTWnDjk1, T3JCbXgz2wPV9cxy, T6F8Gmvzy3BrtXHq, T6bCDmqAJHXLv3pt, T7ybnNMjY1xBLFtd, T8V6hPWfMGcnd1pF,
T8nLjApGZmX9aDQ7, T9xdPGZ2a76LHnCW, TARzQ2PW1Mq69HwK, TAzrdR7xKB384Pmy, TDxrdgjHn8BqA6bL, TFchzxN8GZfRWMpb,
TFqkJBWD9HVmY2Lt, TJLyngFrKPZ1xbQA, TLapxyfrRchzWD69, TLbRxgFwNafJ6mDn, TNzG4RDdxV36pvPH, TR4PwHfVF1ghApzd,
TRzFNmt2KDAvyxWr, TV9dFrQyjkchnawq, TVXvQ2fh1LH7R4ZJ, TVbp1Pv2LK9cqGwr, TVzRZ37KB2Qdg14W, TaJZd2CfpyWj9KgL,
TbLtf4NnxCay61Bd, TdKYFA7QrNa1HqWL, TgN8cWbfRhMDnmzJ, TgfRJkpHh78abPVd, ThmbqDgjd2HK1vrB, TmAVy4vK1khMLNb3,
Tr2Jdx3CtnAqZMpF, TrgcMZW6w4YnL8xG, TtMZaJrhNqDQk3YK, TxFYPRKzbHfgwJXq, TxnzJY3FMZKtw9v7, TyX93LHcG1MhqbjK,
V2XJ1PGcF87YdCRn, V3Y1KaqxAQtRvWMh, V6XYbvcaQz9nw73x, V8dykT4KQ1Y6XqNv, V983LKhWjCatw6MH, VAWgJF9M7a1qbYxk,
VB3pkMghnmjXZbfR, VCht9J76mHcjrdkG, VCzWt8JNHDjxbqnP, VHLyGZR7akjv9mzW, VJdwX9YDL86Px24r, VP1z3gMdqY2frwQ8,
VQBk8TAbg2aRqDrW, VQGAHqhYrcpkTm1n, VTYy41zpkLvPt78D, VTdx8CHBtmXbM6pv, VWLN2C18ncaZBFdz, VbPrqJXx89Q3zWAp,
VcHGmT3Q2FdMRz14, Vd1A68yRWnYKG9DM, VdQXvD1Rwaqx7L26, VhkFZ1a2cHjDdA7K, VjnwZ1AHYyWXQgPF, Vk69PAfYrhpmQFJb,
VngYTv87dZWz1rB9, VpX6g8crGtJRbzCN, VqK71gdCzAkRnYMj, VqTNhQtcaYkpvAwy, VwXf8rq1Gpt6bYyk, VxDz8MAgQhdGynkB,
VxjfMWRgXLqcHDnF, VzCND263AaK7cMW9, W1PbNhYLmRq4ayXJ, W48HM1qcKLr9G3Yk, W4Yymn6GCNtFKXbx, WDZNcnFdhJCvYH43,
WDbHRdVQr9ftwmqh, WFfwTycM9ACb1XrK, WMTtpqdZLY2fRQHN, WMm6gBA91hwzqYcd, WNMz3xJ7XTwkFLfA, WTkrG87yxCHw1Yfn,
WVgmyf7rQRa26PM4, WYXmhrHR7TvQnqa3, Watfz8VATyxLH29R, WaytFzAHwLfPdKgn, WcX9AjwDgCKLMdGQ, WhTXKdYnHyvJk1aB,
WhdmQA7Cnaw84PJq, WnpBjfAq78aCXy2k, Wqm7gGQzwAhnfVCc, WtCQbwdmM9XaykjV, WtrNYg6bdmVCKc7n, WvkhTA1H7mcXVpb4,
WwC6gHkGtnrc8paT, WwXK6hBxCN8g2jAp, WxTqpznaZ8mfMt4h, WyGxr6CTwm39f48A, WyNvGRFMDP24QBZf, WypDfGcRw9H1JqmP,
X39YdH182ZLtgCyT, X3PbMWCjD7hg1Kkc, X7Y81C9xztparFJg, X7fZ89pQqFBLkHRt, XBDaQ1V4jK7zrdL6, XBLxt6MAcfJ4T8nb,
XBYjWgJ4LGT3AZqx, XCGwfkK3HcNBpq9F, XDJvmrgLjFpHf19Y, XG2D46hdbYjKAxNg, XKjFwRAHQGJ94p8Z, XLMpJ8aDHArZdzvB,
XNgAdGxpqH78RPKD, XPkFxV4Bp6R7L9cy, XV76TDj3bpkWd1cf, XVj8pzALyf7ZGtRM, XWPbt4HwfQZxz8n1, XZCfrJMdGaFNtvm1,
XZkyzjgWFvq7VYMJ, XaxPVkmYbpwFWfB9, XfdPHLqmKWgGcvap, XfvBLdpCHTKqRJPY, Xhc3zYd9NmLZa4qB, XjYVm1QgphdZcFJP,
Xn6mFfGcz7atZd41, XtchHCxqV4kaKDwy, XvDwfZcapYkd13VJ, XwNkafV8FzjGdK63, XzKx79Ft6ZR2BbkW, XzjvDVyTR9AJ2cQH,
Y7T6KJx8jkyCtZnV, Y9yJgzKbVaG238Nm, YBJq3VpNPvDK617A, YBwmtHQLWxzaCqnT, YFdtWNDckB3py4vw, YHMvdBjnPqcGfCRp,
YJQhfkK48CjNMwvR, YLMKhTFc3WkQj2pH, YMTByfnrR2jcNDL6, YMnbVGHF3xyKvcjD, YQ7rHkztvZqfM3j4, YQHwy63dLZ47TqcV,
YRFTDxmZA1zaqCN8, YTwP12mX36atWFfy, YXmZg3Gzq7MDBNdt, YXrjWw6tkKqHZVNv, YaxFH7PC9vbfRBhM, Yb9TPvQKnm7yRCdF,
YgHy4rn8km2Dx67t, YkxPvmHrKMN6CQaf, YnNLP9yQhdT84tp2, YpQLTPzJfd6h3RNW, Yy9XtRc8jAWq3Vwf, YzjbJALXKntdgNC9,
Z39wVmTNJKFdQnhM, Z94qCc8tz6pfG3y7, ZAPW21b6K9YRvDzj, ZCVBmc8FRbaH7NKW, ZCk46wNKr7AhYJDP, ZCmVLjky3hg4zT8R,
ZG4cYbJKvhXtCMqR, ZHc3f14MnWxaj8LX, ZHwrvB3WkthcmCp7, ZJhqyGx8NmzMkF2R, ZPmJAB6XRwYbDWC3, ZRKj826bz9HPdXNh,
ZRQqtFgAJfGnkCHD, ZYhNjR4cMmKz3p7C, Zb7mMCc1WKf9rxyg, ZfdVwHApkYJThLKb, ZfvW8QNbHKcwaMmp, ZgMGt6kCLmvxaznT,
ZmT6zMbXhv9xPVkL, Zmp8QXPLcB4VK91T, ZtfT1hxnpzmwc8RN, ZwrvgR7T6QCMPy13, ZzK4NdwVBGrtyAn8, ZzPp9rHRLdB6jmKT,
a6fMyvYKLAH9dDVm, a9wbztyC87jQMdhp, aAmqZX4N31g2LQ8z, aCg3vp2RrkJ9LKPh, aGCPQ2KX4HcFRgym, aGDr4L2g6mztc93f,
aMNdPbcBk2W8qtnG, aPBFfxQv6k4Zt2zK, aPHY49KCQ8bgMDqm, aQ39hYZjcTJpXD2B, aQkf6dThGJqvLKYZ, aRYgXQNBtTKDhGJk,
aTkn1cybLP7wG2W3, aVTPpgdZc1qrhmjY, aXLGgRZMHNBkYwmy, aYb89ZfzQqrdJNTw, acBVmKZkMH68gtYN, acYgtfNy2jkW1rzb,
ahfrGDqkK2X86NV9, ajkrvAqtChRD3PWG, apnkQmR2vDHyKxqT, aqC7TJwfnHymdb1X, aqFrNRKzt8gcw9G4, atyhGPDpZzdTR9f1,
awTHpnrcW8FDGNdQ, ax6qHLMn234cQzkX, axJKgQF91X2nqTcY, axV6FYw2tQTdCAmk, axf1JGtvnAd6Tq2B, b2pVrFWL3ZNvGdRC,
b2vhQZKnm8YWzTCx, b432nZwtfQ69jHP1, b4xwk76RrZAvH2my, b6CDJNqG19m4LykT, b71mJta4dygW2xnV, b7BPXhn9Ctxm2car,
b9QJNnctF6p2Dh4K, b9cAjBzW6GQdm7Vw, b9yvwn4BDVq2aKfR, bAvkXJTKj8Y6nQh4, bCh97cFmRA1ark4d, bDkBKgJwNdLrtpWT,
bGY4dtN3g2HLBWwf, bGgwj4ChPL7M8FVn, bH2VYCm3nLd1N4PZ, bPGLmMnDJXjg1tf8, bTBc6qYjtp4FDQrW, bX2DzHW78nKYQgTa,
baBdpYytZP96Q2Cv, bc7Bmv3ATG9PH6pN, bgda9TfpmrLc872K, bjt8DdLGaxrwK1zC, bkJAtvBhwRKFGg7D, bmXYpDh4WQC8txcB,
bratMwcHB9zDGmVh, byfqRQ2kHK9jw7xh, byz4XAmLd7pHwtBM, bzCQA2JpGTDqLwkg, c1Wr8afFNC7y3jd2, c1aNqTD2hJxBtQrR,
c6dtxKPh2k48fNFB, c7p9xKMg4HkhmQJC, c8AymNh1vpKz49Wn, c8rAhwxvRJgTBVz6, cA3CJwXNHQVaPB1z, cFdfmA918hRZ6rVk,
cJGfH6VnXWPgmdbK, cLv8NCTWrVtZAQBJ, cMRCfXaZY23KpTFN, cR2p8nGrg3aJV1dL, cRAGzbVaZtF8hXQL, cRJfKYxZGjLVDXN6,
cRy3VxJYpPvDqHQ2, cWNkZTRLAyfjBt2v, cYCqFtXd6wAzZTmQ, cYnZzbqxphgj2Wfw, cYzprhBD9NvkdGCJ, cf36YdVNZXgtMjKw,
cjNgrMp2DHFbKL6P, cnYCzDtVFp73TxPH, cp1PyA8DGqnVLQYj, crA26WmxJQLa4yjC, cw2yQdHWF4hJ8qCG, cwa9JznqNvAXx14H,
cyFmgZ7YChNKrRt4, cyWHhVd37R81xQfG, cz2jX3kM9ZTNVfyA, d4cANMK8PWV9LhGa, d83zaPCXHLjTqRvW, d9NTJnBxMv7Q2cKG,
dAnBhJT6P982Q3vr, dAzGKPgMJfQ79FNW, dBNvQ694ZVqTKrFa, dDV764Rz3nBXTC9b, dDtWZXyvaGTw7nA6, dHLfknF2Mm8tZ7bP,
dHWLF9YxZ34w8qbr, dHhcN83GJn2PX7DM, dJ3qwt8j9Rk1pY6Z, dKR8N4FcWZfmkYBL, dNMk8Hf3yDLx2Jwz, dPBWLmy71nvkDA4N,
dTXm6P23pJqyGh1Q, dVL29QD76kHWtxqh, dZ2N7mWJbrgpny4B, dZ7xfBQjGVCP1qbN, daDjN3LQfJxy6An7, dbq4ZPJYHnx3AhLp,
df4MLT18YJrcHm3X, dmBvTJ2y8HjhKpz9, drKYBZh462NMvqXc, drpR69zk4yhLgcbB, dt13DYQRhbFTgCZf, dt4TjJMfVF39cqQB,
dwVvJp8qRPDCMnra, dyvg2RCz96bh8H7G, dzDj1nLxYhp96vk3, f1YntjX3RATMqhgy, f6L8KTD1rtgMGw3p, f8D7qhjGWmP6YaXZ,
f9xJy78zPrQ6LXV1, fAn1CTQgJhZjX9Nk, fCTq7ctdb6yHpYXF, fCjwRXy7V4rJAvWG, fD4hBy1pJVgt7b2a, fFg1P7WqpzvrAHx9,
fGH1FN2qBXvrKPmb, fGH7P8Wr69QwKgkF, fGhpvZWa9gXmcANR, fJ7KZCgPmBabhWHD, fJm1YzXvDpx6bVL7, fLBJXDvbArwRcQj9,
fMXPzxYCdhRvcH96, fP3nmQZgcG29X78H, fPGZjHXqVQA1xN4z, fR8VgDdjxtFHPJ4N, fW6Lnmj8yPDathbv, fWFtmrQaAXDNHqB4,
fWkyYFN3tV47RwGA, fX2FH9d7GZ3JAThY, fZxDBW8a3RV9Jykb, fcBtQLPpVj4TgHCh, fd4y9gDJRCaTqw2b, fgZ84ncjTGdPVQJt,
fhdHnwcKq7QP1j8A, fj6DGzqnJwm2VMQ4, fj84TWbDmVzG2X9a, fjGAgdcLyZXTFwqb, fk1MYNzjqR3PbW7d, fmWDA6r24jz8at9Q,
fwkFB91GpmhCW6da, fwqCWRa7xPFh2rzd, g2AHYTfPtR7QyJDx, g7vtQFHyYd9wT3rR, gDKqnQf8Ljb6rPYy, gGRtc1xB2DQzkCHp,
gHC1bFVJG38aYyBv, gKm623QrLvJjZYzX, gPY78GjvhDFczTJa, gPjFpGhwfHTRM3JD, gPz7jBtHXxmrkbMC, gQprhyNj6JdcPCFX,
gT9K7LjtqBZPYRQ2, gTDyfGVP6Ap4Na3H, gWCmKRqdzYBLArba, gWG4aKhcNm8jrPZb, gYw9J3fX846hrvVK, gbALnhQXTZCMvGK9,
gcF8t9HfbZvBP6JX, gcKvrw6kZPDBNXbC, gfdnwPjGWyvMAKpL, gfk62XthacQVPLZw, gjfXLRyqDYz4dmQx, gm9Az28jKt7anWJq,
grQN8MZpTH3wJLh4, h2KGMaJBv3qwznmr, h2f98t61zPGdRZXN, h7xLDfbRnVzPwA6r, h8BGVZjDb3HkYfvt, h8D6aC2PHWV1GwyL,
h8PfFvBgqRyQ9Gk1, hBmwfd47gcGZbyxj, hDg2KbfcvMpLJRXx, hG3942AqQLY6cgWd, hGVCFKDJT3qxRvjW, hJMDWzj3aC12wFTd,
hKLQFjv1869ZpDq2, hLVZbTm9qC78FKrv, hLj7AYdk19FyZJKX, hM1HZKvCa8dy3BRJ, hP4gHpjfKGkZ2cRN, hP8dYAwt1BnHQW9v,
hPfvrntk3FNV1BHM, hW8pVLfyTPJja1t3, hcKnY7pJfqZjtW3m, hfHmKadJYGRMgA3p, hjnvVDR7mLJHtN3q, hpPj8VLZnHRd4Jfz,
hpYZz6wxaQrV1bX8, hrXGQJNKDxpAHj7k, hrgxkptzvPJ2F19D, htZFpQcXb3j1aC6J, htqQjnRPb6WNa4fd, htzcTqga6nCwPBGN,
hw9cv63pX2x78yKV, hxGDc6aV7HFJN8Q4, j1BktGwKrNxhnCPp, j1CPTghJVztYaKkr, j2JLyQ9ZcFkGnBrC, j3BpYgKkMDQNLfCz,
j4VrazNk6Gy2fFCw, j6DrfdGRVLcMZ4AF, j7248zDcxPBX9KJF, j8QabRm7Z2VCJLGD, jBDda7hPk6V3pYFL, jBbDQgfw94ndPTYq,
jC8wy1zW7DrhcBM4, jDp2RNKWZda14hMJ, jGVrPdxRzZKYC2tF, jGtVa1YQzFcKWAJD, jHC1dRPaxrTfYAy7, jHrw9WRc2KV6kDgf,
jJTnRGYpZ2x8rDKX, jJhg7d4ALxTt3YpD, jPWfBqzVbxFZhamJ, jQxMJ7fZXHFzRCvP, jTdbfhLnYcQgztwZ, jWmgf8rb1Xy3JBtT,
jXBMg2QnhJt3wqP7, jYw8qMVRytnhd3NH, jZaRbqJwLBmthCkf, jc7xtrD4f1TBCKAk, jdVHzQ9LcPvJ2DR4, jdnJCNcLkq4GDtWw,
jqhAdM1GY9ZJcbLX, jvbJ1tYCakVHxTGq, jxd9TDnZR3Vg2wq6, jyKt6Jw7PVaQh2GM, jz9pwDYgAVC8fBZb, k61LBnhqHcWgVtGT,
k68TFvJbWBdxwn7m, k6h2Jw3QFgVTGqPB, k6tGN4vFqZnw9DWd, k6zTnYNvZyRKfw37, k7th29ADpgmzb8Q6, kCFfy3vtA8XJ1H4B,
kF8GxDyrQYX9tLcp, kFba9TJgwrnmBKXt, kGRTczJV9jdZP8fx, kGnR2wTqHycNLF7M, kPGYMmX8AxLdZFT6, kQ9F4fP8vphDAHLZ,
kR2aP9qG7frzWDhx, kRq9NJfXWYvQcp7T, kWB8wPK9HTfzrdav, kYA8K4ZnGvQrtwxW, kby9CATcqV1a7r4n, kdCr21jDzWXAg6Qh,
kdgL4VRZqC3n7JGQ, kf76tqjpHGRBT1DM, kfc7jwgthMv8nqAp, kmnBTL8z4hRPGHQD, kqncd7TrQNm9RtvY, krLW2cyp3XVMGFJm,
kvP6jahYKxn9rMtB, kvfb8gVGYcPaAhHy, kxqXyJV1nw78cKm6, kxyYMja2wgWTD3Lb, kyFP7b8pAGvmjMCn, kyQgCvzZFwNhrWaq,
m1Wg2MTnHcVJDR7j, m3q9jryA2BCvGaxH, m4azjgd8HW9Rk13C, mBy68JWGnDxF4NpR, mBypNGR3xwQdfDnJ, mDf9q7p3YyVxNBQc,
mDkbWdHQpa4fwZcA, mG6NBKpZ2QtRWn9q, mG82AnBaJCZXc4Ht, mHnZc8QLCWG7Y9vN, mMr7XBzjRgYJqyDN, mRhQdjntYaD26Zzf,
mTRbfwKJhnpVCMYj, mTc6dvQ4Rq1xYJtn, mVHfPD4nM9qaWZBz, mYjJthfHpbLGQFnr, mZwXF7pxyV2qdAYC, maMy6fWkFzpCK9w8,
mawfWrtGKx61YhAp, mfHNhtvc4xnZB9jg, mgrGPpCv3Vjn8dZ4, mjd7xkrD9agC8HZN, mn6txBpM97jXzGaR, mr1cfdH3wA2nhaFL,
mrbwZvK49dDaTF2p, mv7k6p9YfM3HdBzD, mvwAfGg8V2rd4DCN, n4z1Jdrv6VqhDy3B, n7WpHxrFzaMXAkh9, nAVdh6QLH4G2Kytz,
nDNm1B7tzKHLX9yG, nFT8QRgwhDj1x46X, nLkBaW1MXg7Zpzf4, nMNJkRpvL7zb43Fh, nMrLag79FyK1HkjD, nP94qcAXZGjvKbTV,
nPy7Kzgq2a3ZhXDr, nQWZ2YG3X67wrgJR, nTHztf1rMVKBG4dY, nTpcCvYjt8BwMR7Q, nVwWkmcTAdQ7ZgrJ, nXvQKM8hkLWATdwR,
nYBZgPGHtWmqvXQc, nZx8jQamXJ4Ytrfw, naFz6YBgc2fWVDqX, nbQ64B9PJdctqDVw, nbh6QJWxAgYpLvPa, ncpdGBqhQmFj63LD,
ndyVpHtLkbBNJXh8, ng2rZN7RWXcVHBQK, njpLMfRXW7ZaTQHP, nk7cZYGPz9VqbmRK, nmXJDdQ21vgxWr3h, nr8BMF7CgdGD36kc,
ntMjvLFB8DfAV3J2, nwQKJPWDAdfjN3kG, ny9VXMv74q8mZwPL, nyhM6YHqVQcwbB37, nztGdmQRWNAyYfHv, p3BkAgWPKQxmdRz7,
p3RN1LjTqBAkXnDG, p6wbxzC1vhLJqfWY, pAKRQJTvaDNw4kq1, pBDRbPHGqmdTgnQ8, pCKtyBzPwNrWL1ZJ, pDLCdtHGzqZV8jhw,
pFaDtZRyJWMNxh2H, pJKkNgGWrV8fZqFz, pJxKg1rN8jvaw3nF, pK87aCFZWgAxtfkX, pLWvMwxAH9dQ4zV2, pRh7Ntakm4yQjWDK,
pTaJWmFYZA4MzKB8, pVAWaDnxct8JPZQF, pYQXbF3RCTKvkzna, pZLjHXVRMytJ42ck, pdfrXDyLg2tQPCn1, pfJPvW4ZtHBV1zLM,
pfy6KWRakQY2MjgZ, pg9LZfBjvkVHR8Kd, pgRfYMnyBj37zWF1, pj6zqrDb3H8ZKJxF, pnMJRTk4dFDPLWhQ, pnNA8mx9RwMqyHYZ,
pq3aJnFGxBW8TbAQ, pqR2w6xAjm8NTZfB, pxHFmPgtza2Md4rb, pxZ4Jkw9AD8rnycd, pxcZdHM4DnKPGrXR, pzCY28hQX6VWgkcB,
q3YMTw91RGZDfKvH, q4AQvHnTRDxPbGJm, q4GwBH69t7jh8PVX, q6rxXWnMf3Y2ZHcD, q8tdvZghMnwkbP7W, qAfN7Xp2bFQ6rTnd,
qCh73zNdrXymPkFL, qGHW29vK7htdnLbc, qGtYDVw1M8my9R2z, qJgA1Yr692hnvPCp, qLG1YVKZxam6bypR, qMfz3tLJAKPTrjp6,
qPmQrG361jYftA8C, qPtBjKJpF6Tk9yfH, qR7C1Ly3nV8B9Hxd, qRpXKQ6cnh2M1fBa, qVTpY78GkDMCh6gv, qcbHWrnvZLVKNRp1,
qdcmWxjp8HBVNnZT, qgnvHFzr1Wk2jpDM, qkPFywJYB8T6Mt1V, qnxyMJNhfZa4d6vp, qrQ4yYTBJDhvaxwZ, qtCYxHmz74ckwaBF,
qvCBg6bMfwc9t7Zk, qwL7k9AJWKayTcj2, qwyzJADZ49WxQVGf, r3vPzmcqQd26tKb4, r49dXbGZqnKtcWzP, r8KvWjbJ16QXazYA,
r9VPJQLtCFXx4Ych, r9pJYGRLVdy1anMQ, rC6LXmJDqaGWw2Zz, rCyxZH6Lca7Dv2jp, rFVzykmJYgQ9aXpv, rG6CjVgabX2nBz8F,
rHTZN93f8AqvXB2J, rK6jpFmPADhBa9VX, rKAqhZXPT6Q17pbd, rMWqR4hVZHgQavt1, rQ2wfapmKGV9tnXz, rQV29G84AbWLTcPf,
rR3TCyLGZcNwHaqF, rV8KMTJqvyDAtw7z, rVF7APptk2G6aRyJ, rZjGxBDtfHQK2Xmp, raLJkpTG8fygBNdF, rbVkQGnWDg7hFBpN,
rdtRbX14qzg3FkHc, rgfYCBaTMxKGXHtp, rhWKvyqMp4zHVnRZ, rkQLpTAyd1h67qgj, rkQqXFRpKD9AmvPL, rmwH6cJhP3ZtyGAM,
rpCvxqz3AWTa8cZN, rqJxZy728VhKPF4g, rwtLAT69NPnDfZgv, ryjF1PLk4A3bgqdZ, rzv2cRP6LWbxM1mg, t3c89bMfNqFvm7jn,
t3mZFaK8yA7xjThn, t6Bg9FNfpqPmhw1L, t89QYN7njardBCbP, t8JTQhzdPBKLjfb6, t97Gfr4gmYvBqhbH, tAzpkBGnDxXhRK19,
tCmK6Qg3NVwnz7Ph, tHnhMDjYaApFJRk9, tKF6PZ8rmYVkg2Qa, tLrHZNCAqm4TGc3a, tMCkLYrcV6JXnhg3, tMdCKh94zBQR6G7f,
tN3TDjBgQ8KPMJ4c, tNdHKL7cDpYzhrFy, tNnPcZkabrBDy9hd, tQqGd8N2vTz6kFAa, tRCrXwbjh9ncND8A, tVYaJTXqAnCfFQ2z,
ta7FynZLxv3jhJXz, tcLQ21NG7rfkwXbJ, tfK7LPyhHCkTdm6D, tfm8cj1Jp674dkDa, tg86WKMLnJdDxBCY, thAmaW7qQvR2ncGC,
tm12aWxQZBKXVj6C, tpAGxLJ76WYwfmZj, twjhP37DyHVW6axq, tyQB4MWAXLGw1gqY, tyWRmnv4Lb3a2qPz, tyjxwAXCMNFBJ1Rk,
tz4ZkQdw7qDcFn3a, tzTbhq2cHZPKL3By, tzgKnRZ3hFc2vfLr, v1aFG7BKxVCXL2ZY, v37gHXRqJPcNCQmx, v7mAx1k8qCRjYfLW,
v9F8dj4PYMTfXR3A, v9prdfcNwYBjTZgt, vBJWFZmjHCwKNR2p, vBkrQYPab9XmFhMg, vChaN7YFxnGqJ6KH, vK387MmrCyPjtpTX,
vQVd2HD9GB3pxT6k, vQn7z9YTgP6bMBa8, vRdFgBQHYrLtT6Kb, vT76KDnQJgcXCPaj, vTygaL8V2zbxrMR1, vWAt4b8R1KhDVnxd,
vY2QWgkrPx3tMDh6, vZpRAKNbHh6t71VC, va3AfFk8drBzQMw6, vaHKxbP1YpcXJmrQ, vaKwBMzGgfxj9mPy, vb2WcQZXFDNd7mPB,
vbTXhqDy8Np7VzBa, vbkBAVpWCnzJL7mH, vcHCAJrtjzkqW68G, vcJyPBKYQFz9LRfN, vdRh2rgn7pJC38HV, vdgqDHx79QFRbcZC,
vftkVyFTXnjJWx29, vmGqZPzw7A9T6pkC, vn9H6yGWtmBJqfbY, vnNkCaqGc4pr836f, vtNWCwVGKbxDX9rd, vxARL8TF3dG1qrf2,
w4v6dcm2KaLCYJQB, w9pPZkhTzaQ8nV4r, wDPBVFL8Adgx2XGT, wFqACyBmgVzQxHfZ, wHQ4vgVrZBdatPq2, wL8hqazj6xMmPHGZ,
wLqr7F6Dn8hZAYXQ, wTth3CznLFMR4r8P, wWXjAT1rzJCRHf8n, wX1n4brhZGJNkHfv, wZfCm21APrV9jnQX, waAFj6LhbXdx7WPn,
waZm2Vf3HhGWk7dF, wakxK8Z74nbzmrph, whBAn8Z7K2yb6vVc, whd9Y8qmW1rQNPv3, wjvycPkmnBARJprT, wntDLYf2vrP73Rz4,
wpjL36MPXm8qaFch, wq1W8bYZFaxPXf2R, wtMF398qNJvLQGPR, wv84cFV6N3ZhWJL1, wxDNgYKqf1JH2Mhp, wy6N3AacXT9gGv1P,
x4P8ryLNXMgWQCT7, x73mvzVnbcFWRqG2, x8ZX4z79QANmcVgh, x9YfQ1BJmjMzrTFG, xB4wC8vnGXHWfKj1, xBJCNz943VmdgHqQ,
xGJP7z2WFXy6HNTL, xGYbFM6zd8HW9Xky, xK1w9HrPq6BXptyb, xKJhGj7VFZdRDTNM, xPYAfXDN1kqHnpV7, xQVyP7GCJXR1vBL3,
xWMjtYXdB2RGb9wn, xY1tTkC6RgrNVDBL, xYf9GwBXnMyHcgF8, xYtBACK1yQdNkpcX, xZjRpzLHwvhQBr7f, xa62JLKkZzXynRHF,
xacNVMJp2tWw9mHY, xcRX9tP3VYQq8wTd, xcjrnvPRAY42VWHJ, xfYvADL4j61XTc2q, xhCrbyMXzP9F1fBN, xmCA1cDkrZBVtdLy,
xnYLbaJRdC3Vq8zT, xrVcnGbH3AzykgPK, xwA2k9tdvFc6R4py, xzRZB4CqaGFPyfQg, y12GMYXjWmwH6LCT, y1aZh68LbW3qXVfw,
y2AcadqJfHZDrKLT, y7WYkw9zDBdLgVCH, y8wzk9fGHVdFqLAc, y9FA1ZNDmnKzYCgJ, yCJ7amWdAtncD2vR, yCR62DHY1htWF8Zr,
yCaV8d6Zvm2frLBn, yD279dFzgQvVGjwL, yFWp7QK4rP2znLTk, yFc7vZq2fYGnRb6w, yGmd8tWC371kJYLb, yGvc2R6FWjfHwB7M,
yHcRqBWbfnAMPvrX, yJ39kqKBAWHVDnCr, yQ6n19jHdh7Ma48W, yZpF7tNRnj3kwc9d, ybKfD3WaHjpVXCBz, ydMXgfzG84tFL2A9,
ydMhkb6KRHNZT94P, yj3PYA7bTC9wxW6c, ynD7zr1LKWMAfBYa, ynjmAgDzY4RMth7d, yqTYb6CVJw9axKFj, yr7pYVjZbWkdxtaw,
yw12rX3QCpRKVcmv, yzF3kajHfB21GAL8, z1jfN9cAJbxayYqH, z2QxWmM68dKfvVbp, z4X3RF289ygbrxZD, z781RpB6AYPyJF3W,
z8aqnd4HMYcRCTmK, z8tRGqHpKyQfxJbn, z9DwcGCQrT8Ngx13, zHQpqLYN6bkcCrBM, zJMaQbYvPTXZfyhc, zJynHYx7C86BcNrg,
zLmWMtfB3xDynG4c, zMfkmgPFB18aCc9L, zPJHqgMmh1ACVfW8, zWcfG9dq1QxDmLJj, zY24HkvTMnN391bK, zZHDLW4Yy1CJmafB,
zaGbMnCcAgKjhYLX, zawJ1kP2Q6TCpt84, zcF2CT8MVApQKHqN, zcHR8K43TmWFhrdJ, zjaC9pv2fh61P7t3, zmP31GXL2HY7yxhF,
znW2gbyrtXcPHx1Y, zntX1T2pwcG3YrZP, zrv9Rah3J8MwfGyn, ztJZYRpwm6fyMLA3, ztV38YLTKBJvAxah, zvnPBF1t7TC3bpRd,
zwYWnAmpN3j7VMaF, zx9Dy3taAV6dQWGn
