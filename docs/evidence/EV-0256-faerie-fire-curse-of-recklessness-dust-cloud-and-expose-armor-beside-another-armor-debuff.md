# EV-0256: Faerie Fire, Curse of Recklessness, Dust Cloud and Expose Armor beside another armor debuff

- Claim: Faerie Fire and Curse of Recklessness both stay on a target that carries both, and with both at rank 4 the
  target's armor drops by 505, as under one of them. Faerie Fire or Curse of Recklessness landing on a target that
  carries Dust Cloud removes Dust Cloud in the same millisecond, at equal armor too, while Dust Cloud landing on a
  target that carries Faerie Fire mostly leaves Faerie Fire on it. Expose Armor landing on a target that carries
  Sunder Armor removes Sunder Armor in the same millisecond, and no Sunder Armor application logs on a target that
  carries Expose Armor.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 279 reports starting from 2026-11-26 00:54 to
  2026-12-04 04:25 UTC, listed under §Reports: every armor debuff event and every melee swing of the players and their
  pets
- Game build: 1.60.1.71139 by report date, listed from 2026-11-25 19:14 UTC in the US and the EU; the newest version
  file, of 2026-12-03 18:07 UTC, still lists it for every region. The hotfix each player ran is not recorded.
- Date: 2026-11-26 to 2026-12-04
- Pull request: #1383

## Method

Per enemy (fight, unit and instance), each armor debuff is up from its apply to its remove. A landing is an apply, a
refresh or a new stack of one debuff while another is up on that enemy. The other stays when it is still up after the
landing, and is removed when its remove logs in the same millisecond. Do not count two debuffs that land in the same
millisecond against each other, and count duplicate events once.

Read armor from each attacker's normal white hits on an enemy. Take hits not blocked or absorbed and over 20 damage
before mitigation. Read the median share a bucket of hits loses, d, as armor through K × d / (1 − d). Take K as 5,500,
an attacker at level 60 (levels are not read). Take a debuff's armor as the bucket with no armor debuff up minus the
bucket under it. Require two hits in a bucket, and leave out a pair whose armor with no debuff reads under 1,100. Count
only rank 4 of each spell (9907 and 11717, 505 armor each), with no other armor debuff up.

## Faerie Fire and Curse of Recklessness

| Landing               | Already on the target | Stays | Removed in the same ms | Reports |
| --------------------- | --------------------- | ----: | ---------------------: | ------: |
| Curse of Recklessness | Faerie Fire           |   482 |                      0 |      92 |
| Faerie Fire           | Curse of Recklessness |   386 |                      0 |      75 |

| Debuffs up                 | Attacker and enemy pairs | Reports | Armor taken off, median (quartiles) |
| -------------------------- | -----------------------: | ------: | ----------------------------------- |
| Faerie Fire only           |                    2,264 |     165 | 506 (481 to 531)                    |
| Curse of Recklessness only |                      502 |      92 | 505 (482 to 533)                    |
| Both                       |                       48 |      20 | 498 (459 to 536)                    |

## Dust Cloud

| Landing               | Already on the target | Stays | Removed in the same ms | Reports |
| --------------------- | --------------------- | ----: | ---------------------: | ------: |
| Faerie Fire           | Dust Cloud            |     0 |                     94 |      15 |
| Curse of Recklessness | Dust Cloud            |     0 |                     16 |       3 |
| Dust Cloud            | Faerie Fire           |    73 |                      2 |       5 |

In every removal the landing debuff's rank takes off at least as much armor as the Dust Cloud's. Faerie Fire rank 4
removed a rank 5 Dust Cloud, both 505 armor, all 42 times. A rank 5 Dust Cloud landing on rank 4 Faerie Fire left it
73 times and removed it twice. Even without the rank and 1,100 armor limits, only three attacker and enemy pairs give a
reading with both Dust Cloud and Faerie Fire up. That is too few to settle the armor.

## Expose Armor and Sunder Armor

Expose Armor landed on an enemy carrying Sunder Armor 48 times in 10 reports, and Sunder Armor was removed in the same
millisecond each time. No Sunder Armor apply, refresh or stack logs while Expose Armor is up. So how many Sunder Armor
casts fell under Expose Armor is not counted.

## Reports

12RcD6Vf3aHB9JNG, 12WhmnkfMdJ4LKaq, 1AyfPtGNh7qgFvVb, 1QxtK8fW6qGmJBAj, 1mQ7p64fZFY8rWtV, 2TWarj7FC8dK1YxN,
2jCYf1hX8kwmvxcB, 2nAzYX4cy9GTFqkK, 2qZFXRPLgvz7ymBV, 38jQv6aLARwFNVXd, 38nrx9Nkqv71LBzQ, 3XyCjhPxmFrLz2Wn,
3Zhj7c9CBT8NJ6Yx, 3mNkGrZF79MABzcj, 3n6zHjCNGM7hfLwA, 4GK7Vr1hwngTQzAk, 4ZRgywqmpacHQADL, 4aJxhdjYVrqN1zmc,
4fV9ZK8qPm6RTNrG, 6DRpGMAXLJbkxmrT, 6MbWXqHzAGc4Lhn7, 6bzj3n2LhTVm7rDG, 74r2dnL8JKQg16fh, 76jAdp4WMNx8Pch9,
7aK9FNBcHMgQwXT8, 7bqCNXFWPaTdD3Ak, 7gab1rRGYF9j4JXZ, 7jqNtvMGCKdDTbz4, 7nwV4L2GbN83qpRW, 8C2YtrxkZfdpyQaM,
8CwyhtVa3qzXmG1F, 8GXbNH4VcQmTv9hn, 8T7LXnd9pyzWRAjK, 8nfwCYpWQB6ZVgtP, 8v41rFQCxHjAJzKh, ApPatDrjGM4TxCw2,
AwCWrpJd37nYzjHZ, B27NQmwMJjxtVbrL, BHMGThfQvrq9tn83, BNvKAj7w8Pc4gfGT, BWdYMwqpkcXJ38h9, BrnGbhxAKZj6VzMc,
BvYym29fCVGH3ZFk, C1A4fcwFm28yK6Lt, CAJPN4fg1XkV2TWv, CAd2Zaf9t7qghYBc, CHrYX1fV3bALcv6N, CPQXH82xkAJhfj6B,
Ch6wBvmGWzfdVn2x, CvdfJQZG1c9RgmTN, D2MWazq4mHtJrFkf, D3FBqJRvYxPVtXCg, D3J2zFbcvgfwMtBY, D4NPAg1RtKYfZxnM,
DtnmApca4JMwfCdF, FDAwKZTBka7m4Pqn, FLtWQ1HgGvwAT3kx, FVPD7CW6TqLf3j92, Fcah2PCwt8y3D4XQ, FqC3rdfbp7gkjaT8,
Fwx8DzPgykRHabGJ, FxrqVQjY6NnRZTGB, G3vxjP8DRrwZfVmB, GX31qwF8LA7VB9yn, GY1xNc9rdWqkQ7wD, Gnz9xXRVFk8QjvTw,
GpgKMCVQ1vjbXzRn, HphBDT1g4Vm7WYbc, HqQRGtjTdZKfcvYP, HtNLDxQCMpfzWrGP, JAPbDBwn4FcTr8aL, JD4BPFfVkw6py8cQ,
JDQCm4LPBhTVGF1p, JGkvTPD3n6YxdBFt, JHYCchMApRQqzFgm, JQfFwqxRWDACkncd, JQvYxmqAkVBfw987, JnxZq3gWFbCpPyhc,
JtGr2yvjTBAnHwaV, K3tDz1Rxyk8QhrTf, KXGpmw6yT93ZLbj4, KpxqAk3DQzFHgPVZ, L8CjMfFkVw2341zN, LMVtYFCAQ2HTJg4k,
LPq7T3KVxQM9vGnH, La4mb9cFtR3phnVw, M1YBLQHvx76DWZjc, M4HcKtjhDxX68Ay7, MB6vRaPAXWmxCzcq, MBjFQkfH49zC78VP,
MGPQ3rWRhZ47j9V1, ML9BdpTJfCHx4kRG, MNHh6mD1xGRf8BKk, MRfwNKgYbQvBj4Ak, MXCVGHvRyxWPzgfc, MnwVvzm6fy13cqxA,
MvFYThwQ2496B7Jk, MyZq4mAHVvDKPdN3, N32yAkwf8nqDaBYc, N3WL79DbTjKF4QAc, N6XfPQ3mbLyajgqB, NZfXzhBdVTbAktC9,
NdfGpQR84gFMwcYH, NhrC29DB6nqVYtj1, Nnxrh6VfcMtaLZP3, NrMmJg6Dn4QFCRq9, PbxnzcBZAf6FWdT1, Q8P6hjt3knpf91JM,
QJxCbLyHpnP82vaq, QW67c1R3tVYxFL8M, Qm3Hz6gb7kZqWAxF, QqHmk26ZtbjY7La3, QyAaTpCVcPXLtmWd, R3VrdF4YZk7pmAwb,
RH3g6LZKV7AaFkW1, RN4YyKrQM1BAbHqj, RPwN7bZp3zLyYJta, TMvG1HNK27dJYm8x, TdBY3yvcgkMRjxAQ, Tnc1bgGFpamJHD6r,
TxHhtjfC2K4qXGk6, V62KygcnXDYCzjW1, VF7K2XwrvDnL3Tk4, VNBL8yzZ2xtcWkj3, VRQLnaGfrkBgKmWv, VZDgf7zbwjAG1Jnr,
WB6DrQdPkhZKc3Ga, WMbyVqChnjH2QgaF, WVvb4waYhDH6ZzB1, WYBQGDLxvb6nRFTZ, Wda6AVFxYLvDhkyG, Wf9CGNDFKYBHR7mt,
WncVgQbkq4fHCXm1, Wqk2HJQj1P9v8fxc, WqmV4A28x9tzdNBH, X4mzxkjrJFaZ1vHh, X4wNbHyLztxqMVv7, X9jzFvRbanBtcxAL,
XGWmwdnBrv6NYaRD, XW2BCFqrAHpZyhLd, XcPWagnTAvBQMZKt, Xkjv6bzR42CTtadL, XpwgAG8YPMhzbn41, XyPf3tMQZFvpd1gr,
Y8rTcgy3Jvz1MXkW, YRwg4rKMTqzBxG9h, YZtpr2bTkWwyqBNm, Yqg6bGnKZ2RC9Dtx, ZBczT4FhdJkKAQvt, ZVnJMWbxdkFQRhYB,
ZnB6CVDqh32QFJWf, Zv82CT74HYtFXkaQ, ZyaFBXWLK2Rd8fqm, a6bfxL3YtFQgMHCv, a9XM3gG4cW2yChpD, aHWAdrcT1Mpq38x2,
aJF2QM6C9B1ZwvLg, aTBLFNwYGVQhg7A8, aYT96qnWZkJ481th, ab3m78rJHTnzWjF1, b7W3VGcC8jktQwvT, bHafWy4JCpKq7nxv,
bJ8x6qw4ZVABGP2H, bVwLNGhmq8WQ7dyH, bgwKNMV9RQJt83Fd, bpx7gQtMn9KycmaY, c13XrpKaV2zQytn9, c4mNkFpwvZtzTfjx,
c7yWzrHCj1GbnQLT, cHKB1dLabyFpXMGh, cTP2tjmVr8dL1qpD, czVfW2vj6QFGRMt7, d6ADH4WPQmxrvnT2, dA6QtwrK4mvzY8XZ,
dATfQ6NZHtB1ajnY, dWpa4JfKYzCFcBHL, dZaQCBmn79VrXb38, dkcwfGNKxB3pCYZm, f3QnLq8BHDCFJxmK, f8kYNQKRz7BX4tHp,
f9GznxvpkjWm81VP, fFmtDkdzMjAyra37, fKzCAB8gQb7ZkqYD, fhjBra16YCD3tmzJ, fqVm6jAWhbGTr4d1, frRkxZtMTQXj3Ca8,
fv36tMAyxQYghqKJ, fvV9BNK2xcCA4FRm, fxKDtjMrB34NZ1RC, fzRnQC76Mx8XH39r, gG6k4wmMdhB7ZaQj, gG7cCJM1DdXrHA84,
gGhcATf1L6mPHZ8v, gQK7RmbG6MZYJX9w, gRqpNHjWCx4Yn1wA, gxmk8HZf3NrqYpdc, hHTbBmVRMQprX913, hadt2MGXqvkjV4Aw,
hdNX4mycpJLCRYaz, j2a9VCbMGLv48rcF, jDWKgZ8tyBzAGndH, jRk7bYHnMAyC8DTV, jYbWqz1Lxht628CG, jYtqJKMfayLTdvgn,
jZrhpt29Mkda1HLQ, jfqK2t6F49mz8JyN, jgHT432rKhv6Y9fQ, jkYBcNFwmLftXbGQ, jwGvakc8FYxKVDPm, kDHayTRVf3pjmdqW,
kDbhGVazf8HAqwc3, kXABVFfzW1nCpHPG, kZ4C6tx1FgqcVfwz, kzHZBMdv8C9TVLa4, mFVHMKQrzhpZBxvY, mdbqK26cTxCGVwYD,
n1pA6bvcRBk7C8gN, nAFDjw3mKMyN6aZ7, nJmP2C4L8GMX7Krk, ndgRGWw8KNXHhfYF, nqG8b49FN2mhQpBZ, ptNhRdfv4CHa1Yny,
pwTdzLWY6fAn4k8m, pwaCc8jDmyYtQhGX, q9xB2kyMDhbpjKfJ, qMKzPBxJYcbkwHZA, qRrxfdA4WPb6XyQg, qW1AKRtPNzQ4fwJZ,
qYnBbV1J9TvHQMZR, qac3xh4RrJVL7Cd2, r3fwDAaqGgvVycjF, rCdMK8VvqPWJDB26, rFbkvdwLz6Kj9a27, rHRLvtTpc8VDhNfn,
rLxwjBhCyHWAfTmX, rMTYhj6ZxbFLk3d4, rPmxXgVL7C3jZT81, rV8fNHtA3JzwLpCy, rdGyFKaLkpDX69z3, rfhKjB1RDv6APqam,
rgMxpba72AqJ16By, rwZcnzAPfJFGTa7k, ry9V8R6KnGFtPbNC, tC1xMdfH9FJcZBK6, tGqk7cCrmd6gvAYF, tQBymhXvfrVFwjcC,
tT14CLGjmh2f7HKR, tfw9bPhFaGkHjdnm, thM3rRn4ZDFp6jcb, tkvFphV36MCAGbxN, tn2F1gAzBbGvWDak, v6ZKFpg4aq8MRnDm,
vDFzVNjy8tTWCpXA, vWMDAfmp736KQw2J, vYXcKyznWrwD2Mda, vyWMJRDNpFV24wf3, vzkZMFLHBTjVYhaK, waWhDb6TXBc4j19f,
wzT4NxQhRXLCJF6c, xA3MnJ8vf1yZWqz6, xJPh9K3qfyTCGpjg, xf4bq7vFwWgQntLC, xphzaky74KLXcvWH, xtGCTQDvFXmKrhpb,
y1fgTVaL3AWwFRPG, yA32NzbXGVKvcpQd, yBDCvcbrgPqR8f9V, yBHndGMmAjQT4WY9, ydLCDbGparfHAM12, yq9dTFLf1jRpBZrJ,
yqJAwg1Dczdt4RxM, yqXMrpYj9xdt8cWJ, yqXPftrbMgvV62ph, zBjhywJL7pfHDRYt, zHGXrdBkTYavnCRg, zLrV6H4Tf7Xjm3Gw,
zXNThrYvdCfHAKc4, zbJQ28WLdkFt9D1G, zxN1H7w9fAJFKrBm.
