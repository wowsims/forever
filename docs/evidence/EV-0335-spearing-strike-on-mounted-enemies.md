# EV-0335: Spearing Strike on mounted enemies

- Claim: Spearing Strike (1310222) deals its double damage on every strike to three enemies that read as mounted, and no
  strike ends the bonus.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the reports and fights under Reports
- Game build: 1.60.1.71427 to 1.60.1.71619, by report date. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-17 to 2026-12-23
- Pull request: #1804

## Method

Take the warriors' Spearing Strikes that land as normal hits. Divide each hit's damage before armor by the warrior's
normalized weapon damage, read from their own white swings within 15 s with the same two-hand weapon: the weapon's
average damage plus the rest of the mean swing times 3.3 / weapon speed. Leave out a hit with fewer than 3 such swings.
The row's 75% reads 0.75, and the doubled strike 1.50.

A second strike is the same warrior's next one on the same NPC id within 40 s. Trash creatures of one id are not told
apart, so theirs may be on another creature.

## Counts

The logs state no mount. "Mounted" is an inference: the first three enemies are night elves, neither Giants nor
Dragonkin, and none of their 184 hits logs an absorbed amount, which leaves the mount of the tooltip's cases. The last
three are night elves that take the plain strike.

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
- Dismount: the tooltip says the strike dismounts a mounted target. These three keep the bonus after it.
- A target with an active Physical absorb effect: not tested.

## Reports

Each report code with its fight ids.

- Huntress Aelandra: 2GFtadgYv4bxMBmL 49, 52; 8DCNygzfL2tbPvRx 52; AF4B9rQ1xJcKkjhZ 9, 11; DRrPN1MpBH2aFchw 3, 5, 6,
  7, 8, 9, 10; DvmpFtZRYW1bkcg6 46; FtgPHYNK4mDwAyRz 8, 10; HbT67LwnKr3Gyv2Q 46; PQnAJNY27Cvbk9G3 64; PafAHLmznbyt2WCp
  42; PzLvR6M9Cp7kd2KF 40, 41; RcPvQb1WBMX4Thnt 1; T1Wz728CkGFRjXA3 40, 42, 43; TW7DhLcz61aYH2px 32; TcxGXQwjypkrLma4
  42; Tq8xXvRMwGnkNdc6 10; VfM7ZamqHv1xhLtB 51; ZGBAVQ1tYMakRPzp 25; bHtJqTWwnAZGD3KV 58; cBvWNnTyC8pVzD3h 87;
  cg9JT71RKrvynC36 41; ckgNjpTYtHavF7QL 51; czM3mHr8kWZyjqnT 9; dWcAZm612zjJy3rT 55; hmDjv6cf7MHYC9zr 57;
  jmW4ngVY1NTZtR3y 37; mGj2JcBgrTC8d4WN 49; nMbfCDQPG2vYaKFg 6; ndMqjbP23c91kaGY 17, 19, 21; nqGzHdpbJL8DY1Tx 43;
  p89BZDC3NrLVKQqW 18, 20, 22; rdKXMyLHcTq3FN2v 53, 54, 55; vYK2QhFHjAbPc4pZ 40, 41
- Huntress Sylandris: 2CLg7ZBxPNdrVMw3 28; 8DCNygzfL2tbPvRx 48, 50, 54; 8V4MqwDkQcPyKaJr 42, 44; DRrPN1MpBH2aFchw 1,
  5, 6, 9; FtgPHYNK4mDwAyRz 8; HnmLa7C236YRTZvF 67; Kdv1rBmAZJbQ4P8f 49; Kwfnvt6hAJ2zXpFT 142; PQnAJNY27Cvbk9G3 62;
  PzLvR6M9Cp7kd2KF 41; QvdgGVWck9ZnTJrY 53; T1Wz728CkGFRjXA3 43; TW7DhLcz61aYH2px 29, 33; ZGBAVQ1tYMakRPzp 25;
  bHtJqTWwnAZGD3KV 54, 55, 56, 58; cBvWNnTyC8pVzD3h 86, 87, 88; cg9JT71RKrvynC36 41; hmDjv6cf7MHYC9zr 53, 54, 55, 57;
  jmW4ngVY1NTZtR3y 37; mGj2JcBgrTC8d4WN 49; ndMqjbP23c91kaGY 17, 19, 23, 24; p89BZDC3NrLVKQqW 18, 20, 24, 25;
  rdKXMyLHcTq3FN2v 52, 54, 55; vYK2QhFHjAbPc4pZ 41
- Blackthorne Huntress: 2CLg7ZBxPNdrVMw3 26; 2GFtadgYv4bxMBmL 44; 6zpKy78GP9qfjMXd 13; 8DCNygzfL2tbPvRx 21, 37, 43;
  8V4MqwDkQcPyKaJr 47; DvmpFtZRYW1bkcg6 40; FtgPHYNK4mDwAyRz 16; GXmLYKJZ8aDzT7Q6 55; HnmLa7C236YRTZvF 62;
  Kdv1rBmAZJbQ4P8f 37; Kwfnvt6hAJ2zXpFT 106; PQnAJNY27Cvbk9G3 60; PafAHLmznbyt2WCp 33, 38; QvdgGVWck9ZnTJrY 47;
  RcPvQb1WBMX4Thnt 5; T1Wz728CkGFRjXA3 25; TW7DhLcz61aYH2px 17; TcxGXQwjypkrLma4 40; Tq8xXvRMwGnkNdc6 14;
  VfM7ZamqHv1xhLtB 44, 54; WAxcqZCpX48QgVfd 7; WhzvfHcYXdnkQNrV 34; XPWdYc1LTQzDhfCZ 31; ZGBAVQ1tYMakRPzp 22;
  bHtJqTWwnAZGD3KV 38, 47; c6hfY1ZTp2drt4GN 69; cBvWNnTyC8pVzD3h 63, 70, 83; cg9JT71RKrvynC36 17, 34, 44;
  ckgNjpTYtHavF7QL 54; d3tZHVrAWqp7nNab 47; fmPnQw1pjA6YHGrd 9; hGKL32FjrfCdzpJ8 50; hmDjv6cf7MHYC9zr 37, 46;
  jBx2a8dfCAnYTXvN 41; jmW4ngVY1NTZtR3y 24, 29, 33; k9xNXqKafcJTD3L1 41; ndMqjbP23c91kaGY 12, 15; nqGzHdpbJL8DY1Tx 41;
  p89BZDC3NrLVKQqW 13, 16; rdKXMyLHcTq3FN2v 42, 49; tKn43xkaTJ729MF6 41; v3Tkw1DGHmZ4xQMr 43
- Vor'danaar Huntress: 7LzwKWXbvkCrp4Yy 44, 45, 52, 55, 56; 9TAN3dFxWtvknmDz 35, 40, 41, 52, 53; ADrTwCh7PzBbXknK 36;
  Cxg9a6ZPXtcywYHW 63, 64, 65, 70, 73, 74, 85, 88, 94, 95; D8kd6nMGPVF7W4LA 120; DTH86WzMhyGrpJwQ 52, 61;
  F3KTdqM7wCYbWVh9 51, 58; FhvYCRfLdtqmryBc 37, 39; FtgPHYNK4mDwAyRz 36, 47, 49; QN2K9b4qCy6fzVjd 41, 58, 59;
  V3m98wkXaLgZdKnv 57, 61; V8NkFWX2LaPdrxqc 27, 34, 35, 45; gxDT7wPZNFRyLHh9 39, 41, 52, 60; jnrzGqpyLQB9NFDV 50, 52,
  63, 71; kdKjnXFhQH83Nrxp 50, 52; kjHaQ6zmcL3KTGWX 47; qgYJLByTtmKXa1Pc 27, 38, 52, 55; xbqYZpJ9XVWdnPzy 53, 70, 73
- Vor'danaar Sentinel: 7LzwKWXbvkCrp4Yy 46, 47, 55; 9TAN3dFxWtvknmDz 38, 41, 48; ADrTwCh7PzBbXknK 36, 40;
  Cxg9a6ZPXtcywYHW 69, 73, 78, 80, 82, 83, 85, 87; D8kd6nMGPVF7W4LA 123; DTH86WzMhyGrpJwQ 55; F3KTdqM7wCYbWVh9 42, 47;
  FhvYCRfLdtqmryBc 40, 45; FtgPHYNK4mDwAyRz 38, 49; QN2K9b4qCy6fzVjd 42, 43, 45, 47, 56, 58; V3m98wkXaLgZdKnv 58, 69,
  72, 73, 74, 75; V8NkFWX2LaPdrxqc 40; c94L6DXbR2xf3CHn 47, 58; gxDT7wPZNFRyLHh9 41, 47, 49, 50, 51; jnrzGqpyLQB9NFDV
  52, 58, 60, 61, 62; kdKjnXFhQH83Nrxp 43, 50, 56; qgYJLByTtmKXa1Pc 29, 33, 44, 49, 50, 53, 55; xbqYZpJ9XVWdnPzy 55,
  59, 61, 65, 82
- Blackthorne Ranger: 2CLg7ZBxPNdrVMw3 15, 16, 17; 2GFtadgYv4bxMBmL 33, 36; 382Wx4Ytvgpd1nMD 16, 17; 3YhVz1Zv8mcC47G9
  16, 17, 20; 6zpKy78GP9qfjMXd 26, 29, 30; 8DCNygzfL2tbPvRx 31, 32, 33; AnzD9Tx7Nm4p6dhv 25, 27, 29; CxK4MnD7ABLd2qm9
  13; GXmLYKJZ8aDzT7Q6 44, 47, 48; HbT67LwnKr3Gyv2Q 30, 31, 32; HnmLa7C236YRTZvF 53, 54; Kdv1rBmAZJbQ4P8f 30, 31;
  Kwfnvt6hAJ2zXpFT 99, 100, 101; PafAHLmznbyt2WCp 30; QvdgGVWck9ZnTJrY 31, 34; RL8tXAkNfbCng6PQ 29; T1Wz728CkGFRjXA3
  19, 20, 21; TW7DhLcz61aYH2px 11, 12; VfM7ZamqHv1xhLtB 15, 16; WAxcqZCpX48QgVfd 17, 20; XPWdYc1LTQzDhfCZ 28;
  ZGBAVQ1tYMakRPzp 6; ZqV8ba49rJYQtHhC 26, 29; bHtJqTWwnAZGD3KV 15; c6hfY1ZTp2drt4GN 27, 28, 29, 30; cBvWNnTyC8pVzD3h
  31, 33, 34, 36; cg9JT71RKrvynC36 28, 31; ckgNjpTYtHavF7QL 34; d3tZHVrAWqp7nNab 17, 18, 21; dWcAZm612zjJy3rT 16;
  fmPnQw1pjA6YHGrd 22; hGKL32FjrfCdzpJ8 26; hmDjv6cf7MHYC9zr 14; jBx2a8dfCAnYTXvN 35; jmW4ngVY1NTZtR3y 18, 20;
  k9xNXqKafcJTD3L1 35; maJBnfLDZtXy2Kz9 29; ndMqjbP23c91kaGY 7, 8, 9; p89BZDC3NrLVKQqW 8, 9, 10; rdKXMyLHcTq3FN2v 20;
  tKn43xkaTJ729MF6 35; v3Tkw1DGHmZ4xQMr 18, 20, 21; vM81ghLaVXCdJkDy 16, 19; vp38MPTrzF9NL2VH 14
