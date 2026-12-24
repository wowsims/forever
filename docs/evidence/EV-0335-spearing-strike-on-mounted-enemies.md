# EV-0335: Spearing Strike on mounted enemies

- Claim: Spearing Strike (1310222) deals its double damage to a mounted enemy on every strike, and no strike dismounts
  it.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 52 reports under Reports for the mounted enemies; the
  enemies on foot come from the same week's warrior reports
- Game build: 1.60.1.71427 to 1.60.1.71619, by report date. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-17 to 2026-12-23
- Pull request: #PRNUM

## Method

Take the warriors' Spearing Strikes that land as normal hits. Divide each hit's damage before armor by the warrior's
normalized weapon damage, read from their own white swings within 15 s with the same two-hand weapon: the weapon's
average damage plus the rest of the mean swing times 3.3 / weapon speed. Leave out a hit with fewer than 3 such swings.
The row's 75% reads 0.75, and the doubled strike 1.50.

A second strike is the same warrior's next one on the same NPC id within 40 s. Trash creatures of one id are not told
apart, so theirs may be on another creature.

## Counts

The logs state no mount, so "mounted" is read from the damage: the first three enemies are night elves, neither Giants
nor Dragonkin, and a mount is the tooltip's other lasting reason for the bonus. The last three are night elves that take
the plain strike.

| Enemy                       | Hits | Warriors |  Mean | Lowest | Highest | Second strikes doubled |
| --------------------------- | ---: | -------: | ----: | -----: | ------: | ---------------------: |
| Huntress Aelandra 254160    |   64 |       33 | 1.482 |   1.21 |    1.68 |                 6 of 6 |
| Huntress Sylandris 254161   |   56 |       25 | 1.509 |   1.20 |    1.85 |                 4 of 4 |
| Blackthorne Huntress 256490 |   64 |       42 | 1.502 |   1.20 |    1.85 |                 7 of 7 |
| Vor'danaar Huntress 267967  |   85 |       18 | 0.749 |   0.57 |    1.15 |                0 of 27 |
| Vor'danaar Sentinel 267968  |   75 |       18 | 0.755 |   0.64 |    1.21 |                0 of 15 |
| Blackthorne Ranger 265272   |  125 |       44 | 0.750 |   0.58 |    0.95 |                0 of 28 |

- Huntress Aelandra, Huntress Sylandris and Blackthorne Huntress: no hit reads the plain 0.75, the first strike of a
  fight and the later ones alike.
- A shield that absorbs Physical damage: not tested.

## Reports

2CLg7ZBxPNdrVMw3, 2GFtadgYv4bxMBmL, 6zpKy78GP9qfjMXd, 8DCNygzfL2tbPvRx, 8V4MqwDkQcPyKaJr, AF4B9rQ1xJcKkjhZ,
DPmTCQLF86ZzwxvA, DRrPN1MpBH2aFchw, DvmpFtZRYW1bkcg6, FtgPHYNK4mDwAyRz, GXmLYKJZ8aDzT7Q6, HbT67LwnKr3Gyv2Q,
HnmLa7C236YRTZvF, Kdv1rBmAZJbQ4P8f, Kwfnvt6hAJ2zXpFT, PQnAJNY27Cvbk9G3, PafAHLmznbyt2WCp, PzLvR6M9Cp7kd2KF,
QvdgGVWck9ZnTJrY, RcPvQb1WBMX4Thnt, T1Wz728CkGFRjXA3, TW7DhLcz61aYH2px, TcxGXQwjypkrLma4, Tq8xXvRMwGnkNdc6,
VfM7ZamqHv1xhLtB, WAxcqZCpX48QgVfd, WhzvfHcYXdnkQNrV, XPWdYc1LTQzDhfCZ, ZGBAVQ1tYMakRPzp, bHtJqTWwnAZGD3KV,
c6hfY1ZTp2drt4GN, cBvWNnTyC8pVzD3h, cg9JT71RKrvynC36, ckgNjpTYtHavF7QL, czM3mHr8kWZyjqnT, d3tZHVrAWqp7nNab,
dWcAZm612zjJy3rT, fmPnQw1pjA6YHGrd, hGKL32FjrfCdzpJ8, hmDjv6cf7MHYC9zr, jBx2a8dfCAnYTXvN, jmW4ngVY1NTZtR3y,
k9xNXqKafcJTD3L1, mGj2JcBgrTC8d4WN, nMbfCDQPG2vYaKFg, ndMqjbP23c91kaGY, nqGzHdpbJL8DY1Tx, p89BZDC3NrLVKQqW,
rdKXMyLHcTq3FN2v, tKn43xkaTJ729MF6, v3Tkw1DGHmZ4xQMr, vYK2QhFHjAbPc4pZ
