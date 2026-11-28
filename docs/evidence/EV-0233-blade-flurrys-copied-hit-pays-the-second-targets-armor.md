# EV-0233: Blade Flurry's copied hit pays the second target's armor

- Claim: Blade Flurry's copied hit (1230700) is the hit it copies with the first target's armor taken out and the
  second target's armor applied. The copies also land about 10% below that, which nothing the logs record explains.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every fight of the 2,476 indexed reports whose
  abilities list 1230700, from the event streams of the 2,531 rogues in them that log it; the reciprocal pairs come
  from the 654 reports under Reports
- Game build: 1.60.1.70862 to 1.60.1.71139 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-07 to 2026-11-27
- Pull request: not recorded

## Method

Each copied hit is paired with the rogue's last damage event within 100 ms before it on another target, with damage
and no absorb and not a tick: 744,488 of 750,902 copies. Every comparison takes hits that did not crit. A target's
armor multiplier is the median amount over unmitigatedAmount of the rogue's own hits on it that did not crit, within
3 s of the copy.

## The copy follows its hit

Two copies on the same pair of targets (the same target ids and instances, the hit on the first, the copy on the
second) at most 10 s apart: 396,028 such pairs. Their copy-to-hit ratio changes by a median 0.70% (75th percentile
2.25%) while the hits change by a median 73.53%, so the copy scales with its hit. The copy is never the hit's
amount before armor: a copy lies within 2% of its hit's unmitigatedAmount in 0.2% of copies.

## Armor: the second target's

For a rogue whose copies run both ways between targets A and B (at least 3 copies each way), the ratio k(A to B) of
copy to hit and its reverse k(B to A) cancel everything the two directions share. The square root of k(A to B) over
k(B to A) reads mB / mA when the copy pays the second target's armor in place of the first's, and 1 when it keeps the
hit's armor. 969 such pairs, binned by the armor multipliers' ratio, the larger over the smaller:

| mB / mA      | Pairs | sqrt(k(A to B) / k(B to A)), median |
| ------------ | ----- | ----------------------------------- |
| 1.00 to 1.05 | 627   | 0.999                               |
| 1.05 to 1.10 | 149   | 1.079                               |
| 1.10 to 1.16 | 52    | 1.129                               |
| 1.16 to 1.22 | 51    | 1.197                               |
| 1.22 to 1.28 | 34    | 1.209                               |
| 1.28 to 1.35 | 12    | 1.290                               |

## The loss the armor does not explain

The square root of k(A to B) times k(B to A) is what the copy keeps once both targets' armor cancels: 0.897 over the 969
pairs. It is 0.896 on the 805 pairs before 2026-11-24, when armor debuffs did nothing, and 0.895 from 2026-11-25. It
holds at 0.86 to 0.90 on every report date from 2026-11-10 to 2026-11-27, and over armor multipliers 0.5 to 0.8, levels
30 to 60, every main-hand and off-hand weapon type, and every hit that brings a copy (Melee 0.899, Sinister Strike
0.894, Kick 0.897, Eviscerate 0.895, Shank 0.909). The median absolute deviation is 0.056 between rogues' medians, more
than 0.034 between target pairs of one rogue and 0.004 between copies of one pair, and about one rogue in ten gets the
whole copy. No talent or logged aura separates those rogues. Among 150 rogues whose Buffs events were fetched, with each
buff from any source up against down within a rogue, every buff moves the copy by 0.97 to 1.03.

## Reports

123jYCvkVGrHfXWt, 14vzPR7JyKFLh6tb, 16hJKBmq2V8tnzXR, 17RQWNTLJAgGBhrx, 17bVXjMKCRqz3nFH, 17ymZpJ6xFPf4Raj,
1ACf8FNxDv2abjtG, 1GK2P4gNxLAFJb9T, 1LK3bmTvrNXhWcwk, 1Lc9A3GxD6bZnT7P, 1Nnrd2wCHvXxBAtT, 1kbMHJnC3cv4jhRA,
1tYndm9JyBRZKxvw, 1wPAGf7pX8RWQTJx, 1z4vRDqGdM2cVPXk, 214ndcFyjpPM8wah, 26AYbFNQzMZCmfkh, 27dNt8HLBCPpAmYZ,
28mKjfgQBGvJVnW1, 2DC7xQNm9wHJnVF4, 2HzD4B3JAXyGbqRg, 2KkaByn6H9mzb4Yq, 2Wd93tJTkAYDyVQb, 2a6km9Ht7r3Xq1g8,
2mZB3p9bwQdxz6M7, 2wMznDRvmkpbtHxA, 2wPQmVqbdCcZW9gv, 38kdWHmLZKVgTPqb, 3CBqGay6HDMWbcd7, 3CmBQxdf8HYP1XJT,
3GJ8NHbVxqLRPD92, 3HpcAMkBxbJmVWzR, 3JLYGyCVQPFBchMr, 3PXfhvmTp6NQdwRb, 3RB9X8HVxgCJ4My2, 3bzCJLdDhwKmYa8j,
3cZzKyMxJH8gGrhL, 3hFnftDky7BK1VRW, 3hpaqBV4jbGdx2TX, 3jqfdPNV4Xwy7g1Q, 3kfXLnqH1ZmjzFA8, 3pCKd6jqgHyFc9kf,
43R1XHKpfLgybZqm, 47n1kLKWxF2QJcVy, 4MfdDAwCzWJtB9cZ, 4VphDGkmWdbTcB7P, 4XtvdhmQTjRV8xKH, 4ZNwHaLtygF1k3xC,
4azX71FvCjQgmJkc, 4f2ygdYCzFAvqc6K, 4jnhaMNdZczgvFBT, 4vZxJdFNqTXMRkD8, 4zKBn8NLf9Pa1DQv, 4zYkPVvpb9KXLxA7,
61dNrhntcbwVWqyY, 6DvQ2NMGgdj3cHk8, 6HKrQbyaG97x4A8D, 6LmKyBHr9bxPjRfJ, 6RPtC7B1WwVbaH2r, 6aBqgmpQhVAvn94Y,
6ht4rB7GNxMFRbCJ, 6jaJDKt7YLzrbycf, 6qQkmgNCLMFHBJ8b, 6qR7V2TXYnKptBCr, 6vNjnFVWytJ2KLAb, 716VxmNbyKraWz3G,
72JjqrWXMdtwKx68, 76zv93gbJQFrWKfd, 7CrXyLht63MGfVb1, 7G1xqYWJa3A9fcgt, 7NgdQzG6VcRaAJ9X, 7QGzZNgTftwMWnrK,
7R9HYFpnN2XCq3bJ, 7RxbGfy9ZrcdD3tk, 7TXcFNRzjwHdAybn, 7XHTkJBpxWqQ6vG4, 7YZCHRjDh9wQMFy6, 7dGmwDN6qKnFxBLz,
7hLXW9xzngBM8mj4, 7mFKVrW6QLHy3fgk, 7tYjam2PXvfcGz61, 7ycTLwMgDBZ1z3Hr, 7zBWfJYckMgvrxtK, 81JNf39X6TarqbnY,
8G3bmgKTvBxqfJQL, 8GaKc2xFBMCvTtnk, 8VFd9gqxLY1DkhaK, 8kFbLv24Dz9QYrdc, 8nHNJDbjCtxqfy46, 8paJ3GMD9TLt6mjr,
8qKTwcCyPgd4B3xZ, 8vHYDZLTPXW63cng, 8zfcqnrGHyXFP26p, 92rYfXaKn1CckRM4, 94nPrfd28kBVvyKc, 9C2rP4Hkqwtv7RdQ,
9DbJ7GdWjmpBvcnx, 9FAvgmy4fdCq2kMG, 9JZtRr8xj46N3fng, 9LgNW1jQ2Zh8XDkY, 9PRCFnY1cLqm84bt, 9PxCyQfrdhXFmNGV,
9T1NCP4vxBztFYZH, 9Tqz6MDALRw3x2N4, 9Z8BNqTWvbft7jRy, 9bPQC3VLvghDMBZd, 9cQz2ymYMgfL7TwK, 9cajk6Jqd3NTQngf,
9f76HNrLRXBDcK4Q, 9nX7rz3h2bvPJBaH, 9qtkJVNF7fwagTCG, 9x76yw3KNrY8MmZC, 9zxHaWbYT3gqDQvF, A1FKkYpPxrX8tbNv,
A1yxMTmKatkf3HRJ, A4Q7Ffk8d2bywYJK, A8hvx2WNGrJP7Qnm, A9bpD6tXZvmyMrn3, ACxnFt32myYd19Gw, AGXj4FCx83v2qLwy,
ALpDvxc3GtT7Bnkg, AXvy9JkawFZRgdNx, Aa4gR12TPhbNDkYV, AaKzvcY1wmH9pBbq, AbT6hNF2WLcPHDtx, Ap2fHzmtJLhv83DN,
AtKVCWdz64D9gXrn, AxCwvBkjqYVtLgnc, AyTmpNtxB9jbnJ2H, B1xchF3f6L2Mkga4, BACYmQ13942MgZwk, BC4Hy2GaDRQpx9zk,
BCZgcRxrh7dA4ayX, BJKCH3pRvYwfLQA1, BPxvyfp6nT2NwjKX, BQZcK6CPmMLNqf8a, BYyqMbfxpZ8nFhJg, BcXxkd4J8ACDvgQa,
BfMQJT7g4mZL6taF, BkAXLTz63mNKwjDr, C32AmxNMFH68hPrY, CD3Pwy6gz9WrRpa2, CLbmK261T3d9gAR4, CYznA2V4vjWLTg8M,
CbG9THJkRBjDmPX4, CfHvwytKJ6P4q7ag, CgwDT6Ptpd38v2Nr, ChtxWQRp9M7aLKZD, CjLKJRNhnb7TBzAZ, D463FZBX1C9maJ7b,
DAmrHcGwxNtT9qnY, DJfaPpGgWFLHnbQh, DKpBr8Y6RZt7yMca, DNc6QALhxmGbCH3Y, DRv3TVCwrAPJ9zK8, DbF8vdNBqjm7xk4w,
DbQwz3av89BpZYfn, DdKN3mXj6gH9yvpc, DtjLYKZWH7GP6ync, DwMyGjqrWF3P4gLa, DymTPFKnWwgqhJ32, DzbtXp27Z9gwFPN8,
F3n7D8gyNTMmdX6j, F8yVqYNM9HQC1aLn, F94rw2VMGYaKhdt1, F9hmfgQHZbYTKyz4, FAKHg1rxzfVvd4Jp, FHwByWtYngL3dDVp,
FWXTJcHxnwRZakDj, FbNk9QwxY7nG618P, Fdw3nRjaYcDbvyPC, FfGCMqbHYTyJAN2r, FgPGfqyhC8j7rB4Q, FjfYbn9X3LgqydCk,
FmdgnGJ3YDPWr8RL, FndJyRm1B9Dt8w6N, FrCdbcxM26VHRkym, G29y3QBWV7XDR6mj, GHK2gB78FMVCmPfW, GKWHyVpXcPx8BCNb,
GNmhV1FHCPQx4rBt, GRnMHmK69BXfWVTj, GVwT4Lz2kFy7YXfA, GYQB4c79w6TF1nWZ, Gak2MmQ34xn9ctPj, GcQ1J2m38k6DjAKv,
GkQYafnxW1Vp9twq, GmjR9hMTvBDtkNQ6, GmkC6RtH12vawYTL, Gwt9C6XrjaA8PhWd, H6hnfmvc39wqtC1D, H8XbkRvDQZ4p3Ywa,
H9FXjaBWRpYVMq4r, HKjBYG4kRJtnXyc3, HMfnLPQA8ra1xZtb, HNyG1nBQfCqPZYbL, HhgZrVXGJMyQjD4B, HjmL2fkJrqbvRDTp,
HnP6hGqcjk2vFB9y, J8YH1pCt7nWbcQha, JG9PjfzvTYADhqx1, JHF4zftRn3PaBbN1, JKYV6CpmP2GA1f7Z, JLt4PFa2qTYKh3XZ,
JMnDtLGxf4FqCV6w, JPB6NXkAGCQzmh38, JPHX2GVymAhdK4Lk, JPLDVkNF7Y43nyfp, JQvaG4Vwxnptf8gm, JQwbjnVYyGcP4rg8,
JYcjG9zAbkWZQPTN, JctLn6NBFx2rwGjv, JrAcvLQYm7bPjXqM, Jth1dNXDLrjFm7yY, JwvfWcT1Lj6m2xgQ, JyxTCZaVf2KznHw1,
K8Wkmd2x7YcAnLzR, K9VL2MYxcPWygZkD, KBPcXFVfR2G9LvNp, KG62VXF3a97CxtAg, KGCay6qn2J4kcbPV, KGbxV6BjrZ3QkdDL,
KPqgbZxhn6BXwCvJ, KR3QD1XWnkPvg7tp, KYmFPtyJ3gkzHfVM, KayYc4tQmJ81fzAR, KgZMjvNmcWPBXGfx, Kjk8dnN3y7BDhYAg,
Kpw8VjAGfJgtDaqn, KqyGLhrPVQ8pwWan, KwhaQ6r1Rf2gdB7A, KxrXLAQ2bfkc8dBF, L6fHWjbn3NVqgpkr, L7bxWV42Z6cTnp3k,
L8yaqgDXG26Nf9v1, LKkv94RHycWD8Gwn, LMdRqJGhV17XwWyT, LP1BkVKvbCc4GJpa, LQ9zMDqpmknBgAX8, LRvhYmZHFn96837g,
LTDvtp3HzQK4da7G, LWx7bgKmpQ6ktYRr, LX4B8yPtVnhxDJvq, LXWzFKcBmvyMZaH2, LXmCn6Bg7Z4yardQ, LYPNJyTX4rHv6cxk,
LbPgnwx637h8JypD, LcRQ947nqDyrKhWx, LhwmgkKDv8bCj6G1, LmDb8njHfXvAgC79, Lr6VTwchNAxWqzvK, M3azYkjNDRA96rxQ,
M8q7RFH91AVfjJrL, MAWRFbLpkha1cynK, MAf2yzqWt6knxGhN, MFtAJbv8W1L2jDV9, MNZLKVm7wx4gHC8b, MQ7A2c81Frdp3GZ4,
MQ8PrYfmaD7J9t6F, MTPBZAcQtnYaJhw2, MTYygR2FamzWrk9v, MW1Kw23ncjRDrxpA, MXZry8VfkWHhvnYc, MZxkhD3aXrcvb76L,
McgyGfNQ4FRvZDJn, MhJH1Yp28QcFB7tv, MjWDBR31KGvCtQaY, Mkz7QrJmvA6ZN4qK, MmGwAH1W3T9LCp7Q, MqzhQN9FPHL3fBvT,
MrmBNdJPwGQ2Aq7R, MwLa689WRcK3GDvP, N2m8nPTGJQrj1DhH, N2vLpDafkjbmZzgq, N4gDGmHCwFnB6zkq, N8wyX9FR3TnPBpx2,
NLftBVcrRhPwnv62, NPHc3azxL8bmgdpF, NPrqRFH78JQyvgB1, NTwgfjAkYWrqFpXV, NW7A8vwpDybJkKX6, NWDCd6xf9AXK17yv,
NWvgFp3kfR2bHyYa, NZXhmPJaAzCDBb4d, NbMzcKyJPVYBDpnh, NcCKdL4gj7y9MJ3G, Nkq1WZc8gATJRHnF, NrVY2qvGn1gWC49z,
Ntvp7VG8kdm6Ja4g, NvrDh4t3a1zcyfBd, P3QtFzTLVp1aWBbA, PHDt27hA391NBRXM, PJGwRWQYyA3nzXpv, PL36WKJbqatz1RkX,
PLyKMbdjp9Q8arnc, PgTrRBcw9vKfMGQA, PrYKDk7xQyF8apwR, Pra2pz39FBqDQCx8, PtKXrwfj8zBHm2Gy, PxfYmBXLqFg3GMvT,
PxgRcqaK9bdWjTGQ, Pzk84bCLKYcvN9fx, Q6h4T1fRryqF8Cn3, Q8MGr7WxPzRhYm4q, QH63NmDVdWyrqwak, QNfaZ9MTnWpFrqb4,
QNktGp3dybrWzgn4, QNwkdxbMvWmrqjAY, QX2xnHapd6ZPhVzb, QZ3hRyAMbDrj9cHz, QajbfyAcJdRCkP92, Qb1yWxa8vHCGL7Yr,
QgR6kbHvY1CBhXFj, QgWvNdYJnMRByc93, Qjhvm14x62HzPD79, Qkrmt4xfXgZ1qMA7, QmRPHjqK7BF96J4p, QnJkA2wNM6hYygL1,
Qr9PmCnptRWMjN7k, QrjXL7FYdBf2VmWJ, QymjLY4XrbCJxKcP, R3YPfxFG7vAkpm9M, R6B94qfAjChQnrF1, R792cjGCzgx4NaTM,
R8LnATFfcY4KZmv1, R9njq1AGDvmp36bM, RBx6WPr9fY8G2nct, RG7VfaxzJFtKH9Tj, RQJTXpABKkaFxhjt, RT1Nz9qP7b3LJdW6,
RTb1ghjZCncVk64r, RVkGfcrbZ13MWqQ2, RW1BNk6Ybyh3XjLQ, RYXfhy4WLFgaCdN8, RmjCkTnyZQ8pg9B1, T2MrDwA9hdgPXxRv,
T8JKMZh1WwyazjHY, T9FpP7vKQaL6nNj4, T9VhaMAGKLjnHQ4b, TFzR3fQkt2ap7K4Z, TLp1jza6PCrBAX94, TYnZqwA2av9z6jG7,
TbQVH1GfxM9kPwDc, TbdGtk4H3aMgcDwn, Tdva3pHk4tmCfjZK, TwhJYG3zxt2R4yWq, V19NAGr7g26JymZ4, V1wJ3t6YjPKMfDkX,
V276MGyQBN8JmYrP, V8F7qLQXzpPAmcyG, VTW8c3jFZGACDQ7d, VYBNbJx7G8kP6vXd, VYBjgJx8aZtRhmpy, VbRTGr79yhZHvx24,
VgbFTznDNP4XdAh9, VqAygFH69PTC8Y7w, VtjgHC1n9f3ZmW2F, WCrcPtvJDAMwk3BL, WGtvxLfzjnkcJpH3, WLCqdPQD9AjhFRnJ,
WM4F6BHqNpYLh2vr, WXgrtaGqh73PRNZJ, Wmn3Y1K7gaHGk4z6, Wn8wHhaxy31MLzjp, WqfyDhVHxT93Q7Pt, Wv3xD7KBm1C2tXNL,
Wz4YvgcTZt8yjCNV, Wzn2yfYmrNj9xG31, X16Yp9FzW87cNADq, X73w8hANRMqvam4k, X8PH2CG1hMkcfxYJ, X9grzJjpW4dhyCNK,
XFBnZdmqkLGar7jf, XNry2TxRndjwJQBm, XRJrztAfDK16HYFc, XVGLhJMyQgzbF4rH, XWbYtZ6mTHND2G3P, XfKMJj1BcQwP27zp,
XhWYGfBAbj4RrJy7, XxnzVJ96KqtkvZ3m, Y93DgaVkGxpTbqtQ, YGjKBMfpPJzhQn62, YNbjCvB14zAWymtT, YTn9F1x6jLqN2fdQ,
YnVFyQq3w28mr41R, YqvcHzFbKwpt7Bnx, YytNPg2r4p3h7DvM, Z1D63ychrjXAP2L8, Z4VAmgDfJ9GPFjtc, Z4Wrwy6J19qKtLHN,
ZCRLWJqmb7v3gjaN, ZGrhmwyRv7HKpqX1, ZJcLHaz2Q8V1XjNF, ZLpcV6krn1wYHJvt, ZVf9tDamcR1hk6AP, ZVgcwHrKzRn8L32a,
Zc4nDvm86PzwaVR3, ZdngxT71CyYaFRMv, ZfXrLy2MdY6kzah8, ZmCAR8bDny9kpKJ6, ZvATyxRp4NhfVdnr, ZvTrcNPQFKy92djf,
Zz3YcQk69P7N8rAn, a3J47BPrHyxVQpnY, a3XBGfYHjFAwZNdy, a8bVYw4zgT3NMpZG, aW7JMwv9zYRTBLtN, ahNJZDpnk2AjcHq4,
at2VQ6ZDvAf9CFwc, b9B4aC82PXYypWLq, bCcFJj4aQwP1rt8m, bGRfPhMWCrKg9ydV, bGhg8M19xzB46QLY, bGjk9YQT8DgdKFPf,
bHgRrBwFjqyPLAKY, bLRhqpFBm6ACr4H2, bLmVHN7BaP8DvX9Z, bMVJtkRrhZpYfa8d, bXza3gZq7nRTGVfW, bnfTwVz6BZvPxd1G,
br4AMRdq1Wv7jpcB, brvjnxhJ18mTDQL2, bt74WwCDTVPkj1g9, bvqJAwG8D4KycjhC, bxywkpHBTzg2mtCQ, c8mjK4TdzV2M7XLF,
cAYgpkdqXRDynzPK, cG3jM2YT7g68td4v, cKG7yDArxfqhJPp6, cKyZr8MFNHBT7w9t, cVBpM82T9vXyJAam, cXf64Z1GR72MYnbF,
cawCKTRvpA3LQ2JY, cfmbxDLPZArF71wt, cta2vw4CNDWrMRxQ, d8CzAt1K96wYfnqG, dBgxbz7XjKqpLmwv, dDCyrq72RwzBLtMh,
dJnLqGK6kwHvBabm, dKW8HMQmFNr1V9z6, dQPYMFHX7kq4gw9N, dVYAgntWbDqwPJvr, dXR2BPqTYQ4aMxZj, dZvyLBnWKjVJ9frk,
daTq1vcjC3QBntb8, dbnxtWJ9F1fpNZk8, dc2yWw3v6j4AGCg9, dgLhwpKJ1ZMjvzWA, dkgBJftaFNY2zDKb, dnDg7j9kRw6WtbML,
dt78h2VnRxJyqFXC, dvhR6rWnDqxGab9g, dwXv9MZWLKGFJBry, f32xyDMjJvAdBHa9, fA1GLbc6gw9nKHM2, fCrvDxhZXqJAg62m,
fFNJ7HtK49hLDvCd, fMPL97aCA1ngvKQk, fNMJcqDHb9ZzPLnk, fPXD6Hx1h8baq2dc, fRbxm7XVTNw8CYhK, fcghxMTW4VXFQNHk,
ftBFNZ3xA7WRVhcX, fw1JyYmMWRLQ7BDt, g4KqJfjzTN8AFQCr, g6CAvKqLW8xw3k9t, gAMnRkmdrKWzLJ4C, gBDMLv8J1K7nqkpd,
gC9HRNckJwMaYL18, gH6JxFpYQaXWkMbA, gHZ3LWzcD7XV1KAb, gQT9G6Phq8bJ7vFd, gQnavNZ3Wk4DPJGF, gRrPYMv7waz4jQKb,
gaF6jK78BpnfZqxD, gbFJzMXnTKkxNQY7, gdHTbk6F4aQfxmGX, gdN1cBza69wJGKZf, gfQkaTK4pyh3mD7X, ghWq2C84BJj9bQHd,
ghbnmqx4Wz8Rj3Ck, gtpTCvBjWXdRhxnz, h2BF8zNyvKfMgZV7, h2mDpLbQjRkFcyqY, h4JXmPQDqWL61Cyc, h9w4FxTq3nRGWCb7,
hAT34VWRB8aXjvk7, hc98g3LWa1wznbAf, hgTavx9DBz4Gtkcy, hgmcV2xfkQFbWMN8, hrbXCGzj9yq7mVJn, hyCdAYx8GjgKfZHp,
hyXtBKnTzDrL1RJ7, hyk7AJb1azP2GgFH, j1gbkMm2dA6XyNC7, j7J4bKFHq6M2Wfvy, j7yC2tp9bJmQAhqT, jC6FzGLJ2yn3kvw9,
jQfz47GbWx9HZcPR, jQzWyR89avmgpd7H, jgGH3A1KqvWZTcaF, jnXLPGZbrW3f2TyR, k9dcpgjKfyXGwA17, kA7Xg8VZMCnY9fJa,
kCq7GXTKbzmMvQdP, kHfNcJTYj3RtMFGL, kJYq29CBFaLthXPR, kKLpNgv8rFnbVwdB, kNwn6HXKVhCByZr3, kcy8pLfPGDgQ3dAX,
kdTc4CyXAHfwJ8MY, kpPdVKFmw72nCyM4, kvcWGjDfB7nF4N2b, m1Zg8Xyc3qNKw2J9, m1w2JQy4LDMVf6kB, m2cVkDw9XYAqnZ6g,
mAW1KFR9YP8r3bNx, mC4RQwkhz2L6gJyq, mD3vxz7paH4jKgTF, mDfBWP3bv1HtzChw, mLvFHr346ab2nT9c, mNBAdW4ajKHzhMYZ,
mNzF1MgYJypDfnPb, mQ4MqkD1nbaBXLdy, mwr3TcJQ97zLxWyF, mzTCH7rgQnB6jqkV, mzYrQXBx6Gy9b8KR, n3hjGAFXxTaBfmRz,
nJZvaYCj2brRc7Fw, nJqcvxFVj83NTrKR, nTz1vgfdJYW8XpKF, nXN3vw2hyj6TLRPt, nYXJNRv9ZBjGKtkV, nZ3kwNftM8h2L1zd,
nZBfMADvjgVrWwz3, nfC91mcXzG4Dq8rd, ngAGhLYavywCM2F3, nqNJVadK4vRh6pLW, nw2xkAQPabFB8Rgd, nyAx3XNDVmYWGdrh,
p2D4K8RMktFVgT9Z, p34dnvkg7yDKL6cr, p3dCwMJ2tYfm8bhq, pCjdMQw32FtPkYGN, pLBtwFq89TkX7DnG, pLtJjx8DCPbHRacv,
pNg8FQyXW7LZ3KV1, pRrzgtMGjnmTNWqy, pVaLq4TbGH2QFtfM, pac2twnZq7Ck3NJx, pdb9yZKJ4WxvrQqV, pjbWCqm9YXkrDfBt,
pn6B8K7C4xRyDQbV, prGRAQNfTdxFBk72, ptTk1cMFjxaAhnPK, pvTyajKB6tmzX79J, pwNAZn643XgzcbYa, qCJT8zLpNK6VfxkW,
qJX72LBYW1fAx6DP, qKD4paBTGwCc8t2P, qKrbykwYfnMcBZ2V, qKzDTJjwvXM264Q7, qL9HjmZWxGKwkMr2, qMD3CVapwb6nAgx2,
qVJHr3mzbkAvxgyd, qVvZxP3gNp12KWyb, qW3KvYDpw6ARxZbc, qcPrQg1kLYVjB4GM, qcdyZAr2ganDtxNW, qg8YWNaCdDvV7XZM,
qgKwp4NVTZYJAzv8, qnVGh316aNwRFMDC, rJR39MYVP2dFnKGv, rQ7Wh2GRMZnCYgzJ, rRnVJhQFa9zf7NqK, rTDcQk4gGxfmjN1q,
rTJ2d6QwfypanWhv, rX3ZzFYPtVGy2Ca6, raP8Fwk3dY1JmLgT, rvj8mLRtPhxKBaZw, rw23L7knKWh6x9ya, ryqgQphLxMBz4TmH,
t4fkvWyBHx9mqrNR, t7432ga9HXvFBKzy, tCRTq1FWGLXnJVma, tDK9h6nGz4cLTRq8, tFGQwdAYDWTp68LZ, tQvgam4P62MdjCGc,
tTZcGgJLv1df9hby, tYFp32ThgGPfnvQH, tb4N2WMhjXKxRVPp, tc1qGLjpgVrJ8WdQ, thgZNjF9bQ7VAvWa, trpW8QK4wFnLX2av,
twmyvrhnA8dTXj32, v1bPdgDtXypHncfN, vBMpqfA2Jgx9Cckb, vG3BpgdzWnmMrcfa, vH9PnJDV81wrthRj, vHP3bF8CdVBfYZwN,
vK8kQF4gMAWt6c1T, vTW2MZKhFA9GcyaV, vTtbzncrBG6xqX78, vYjL3q712CyTGkQh, w7H4tRrqjDpg9VvG, w7JnP2kD9x3q48Am,
wD4zyf3R9a27v8XY, wHt1n2qzvCgkJ7KR, wRXvaynkxCpdTYPZ, wRY9NtQp7bPZ1VDz, wTpN2bMCjdWyA4Jg, wj7k1zy3QLmBNY2t,
wkrzY3mDh7RGfMc2, wnBcvgTJaDPfCYxW, wrkKXTMR7pxWzC4G, wrzBmbfCdAPa8QKD, wvbng2zVTYRrc9Zd, x2QH6gyDAb9ZrR3q,
x7mkBJZvX8PnKcRf, xQ9AjB6ZVyFLCpPw, xYVML4AmD6jCXJrh, xkN3nXgd8RpHybzT, xmMcpWGYHzNKgQ8a, xn8DQ9tXrMvVpqRT,
xt7BwRzWVvbKJTXp, xvLWJj9fqFgTaZk7, xy2Va7jMb9P1vDcX, xzHZV7MFgNhWj9n4, yMgPdTKW6bxnRhzX, yPVkKpqtfJM27WFB,
yQk7NDW4whnA3Rq9, yQnph9W1VB4z6a2J, yTCwrpgZbPMkxAXa, yTwaX1W6LftgnHZ9, yVhakHxqtArKd9XL, yZXbt9YKk26mfjqB,
ya2kwVpTW1q96jKx, ycMCt3n9ZqP2bhaH, yjJAP3hBWcKg8aNQ, ykDbZHYT8CrtjFWc, z74YTAg1Jc2QFWDC, z9nW86RpNLYZH2PC,
z9wcdxZaRLhWk1Qf, zJgM3rTtmLkKxyd4, zKH31dGVpQ9gYZrm, zT1MydbFpnNtaZh3, zVhC3bma8v4jTBp9, zaLxkDJGH8YpVZX9,
zabF8pwjDWtvmn7J, zjwVLbAaYgPHC6GN, zpJaRH6Gx7CZLq3d, zqg6AMnWhRNDKPBf, ztpB7m1kbLQ3KdqR, zyF7WfbwGVCg68cH
