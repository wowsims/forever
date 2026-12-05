# EV-0262: Seal of Fury, Judgement of Fury and Holy Shield base damage and spell power

- Claim: each hit deals its spell's base and spell power share from the game files: Seal of Fury's hit (20418) 29 plus
  0.082 of spell power, Judgement of Fury (20414) 131.1 plus 0.352 at level 60, and Holy
  Shield rank 4's damage (1239570), on a block and as Shieldsworn's strike (456544) alike, 181 plus 0.065. Judgement
  of Fury rolls its base and its spell power apart, about 2% narrower than stated.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 to 2026-12-05, every fight of each paladin; the fits in
  these 73: 1PAZdYBJmaTFvyQ2, 1R2CwcPbDXNWrypA, 37CXb9z2QcAKHMna, 3QXa8d7WTvrbN1gm, 3dRfbGnjWCvBTAFV,
  4NHkCrWxGcb82twX, 4g92NRAYxy8Zf6aJ, 4gd2nPk1vtqhJyAG, 6ftHXR1yFqnP9dMG, 7Y81qgrzHBbJdcKN, 8FkHaYxJrzcN3GwX,
  8hfXrM6KzAJZgqQD, 91N2hMGdWQcpHXRJ, 9Bx2q3ynJvWAw6t7, 9DacNztvCWXZPQfn, B7xmvD1kRadLhcny, B8zLGvqxADr2bXCV,
  BLNxC32Y41wpaWvT, CWfRMYg6jzadth7c, CYBgzmvxTdN8ryXM, Dj9CcXJ3dH18KAyL, DvanK37MrjV1WZBc, FhKYCbV2xTc19XWp,
  H2WTVj3gmNn7R8M1, HKagX1LC3MbdFYrw, J2MNrZydgaT48x6h, KBnyQzmbDqkcZAN8, KwrGt4HCTNvzbaxm, LHv68zqG4Jd2bN3R,
  LpyjzxHw62rn7ZBb, MXRbmLTcG4kdNPzA, MdqFag47YW6nXpmv, PMwgZ4y2hcARjvt9, Prx8YRMKF9jpGX7D, Q6b13MLf2rdxGRXN,
  QM6RfqN8tPnLxm7r, QVGXyZ3Jjq9vTzLm, QfjXZmvWRCrtMDk1, RKvrxzjCJAcQ27Dq, RvtMqLafjFwWHny6, T4p3hCDBY7bXQVmP,
  T9wCf6QMBHvmqt7j, TCgvdfQR9jrhBkqD, TkqQFn8zaKJDY9jG, V9cvf4q1RJ73GCd2, VBAMYb7p2WwmG4qx, VnZgNTAJCzrqwG3m,
  W1AyCPZGQr8mdnaH, WBwYcJLyDbPVkgGQ, XNDa6H9YfBAgLxj2, Y3tT2wyJHXDvzhkj, Y7zLfMbgrRZ4PH9a, ZB8dwayHkT1CVPhf,
  aVZrvkCzbmGLtcgH, axm4pgdNtbMJvr79, b2KpR4CV1PjZhA6M, dLpyrwaYqWJvkh6x, dnZFGXPq6vxyWz9K, hmXAr6DjCt83aPpn,
  j1YcgTqa6BnLfCv7, jKdG3MwCcnyTQrhY, kDGBzYw4xHyaFcNd, kyH9Dm283jpqnPBM, mPKCjbByhkaAt4Wp, p9yV7Nz2FwmajKth,
  rtjNRfG83JkPhQp9, tXFW8K47z3Qk6Pcv, w4B8CfKJ9HjPZNmy, w6vQp1q3WtjrCDyP, wBhDTWZxvH1VJcX8, wp6NnDj8v2MYQBAg,
  xHdnyPDJjpZ9kKwv, zgGLm96JvcAHrBCY
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05: 18 of 19 paladins read on
  both sides switched between 05:09:34 and 05:10:42 UTC, median 05:10:14; the hotfix push each player ran is not
  recorded
- Date: 2026-12-04 to 2026-12-05
- Pull request: #1416
- Later count: Judgement of Fury's roll, §Count of the 2026-11-10 to 2026-12-05 reports

## Method

Only non-crit hits with no resist count, deduplicated across reports by paladin, time, spell and amount, each with the
spell power of the paladin's own last cast before it (or the next within 30 s). Paladins whose combatant info shows
Improved Seals or Vengeance are left out, and so are paladins below level 60; for Judgement of Fury so are wearers of
Libram of Law. Only hits after 05:12 UTC on 2026-12-05 count; report paZG97R1nDgQ4q6f, which switches at 04:59:58, is
left out. Each fit is a line through each paladin's mean hit at each spell power, weighted by hits, with errors
bootstrapped over paladins. The same fit over the hits before 05:09 UTC returns that build's base and spell power share
for all three within two standard errors.

| Fit               | Paladins | Reports |   Hits | Base        | Spell power     | Game files   |
| ----------------- | -------: | ------: | -----: | ----------- | --------------- | ------------ |
| Seal of Fury      |       74 |      73 | 38,941 | 28.8 ± 0.05 | 0.0822 ± 0.0002 | 29, 0.082    |
| Judgement of Fury |       58 |      57 |  7,453 | 130.9 ± 0.3 | 0.3523 ± 0.0019 | 131.1, 0.352 |
| Holy Shield       |       69 |      68 | 23,566 | 181.5 ± 0.3 | 0.0638 ± 0.0013 | 181, 0.065   |

The fits span 26 to 482 spell power, Judgement of Fury's 26 to 345. Seal of Fury's base reads 0.2 under the game files'
29, more than its error, which is not explained. Without the talent filter, each paladin's median hit after the switch
over the one before (45, 44 and 43 paladins) reads 0.830 for Seal of Fury, 0.819 for Judgement of Fury and 0.818 for
Holy Shield; the game files give 0.826, 0.818 and 0.819 at those paladins' spell power.

## Count of the 2026-11-10 to 2026-12-05 reports

- Sources: the paladins' Judgement of Fury hits of EV-0266's reports
- Game build: 1.60.1.71139 and 1.60.1.71309; the hotfix push each player ran is not recorded
- Date: 2026-12-01 to 2026-12-05
- Pull request: #1423

The count runs the pair test of EV-0267 §Method as that file's first count does, reading the roll width over the
level-60 base. Over 8,295 pairs of 110 characters, Judgement of Fury (β 0.72) reads sd/A 0.753, sd/B 1.042 and sd/C
0.967. A fit of the scale and the share together, 6 d² / v² = s β² + s k (1 − β)², gives scale 0.959 [0.917, 1.001]
and k 0.81 [0.56, 1.06], 95% over characters: base and spell power roll apart, with a roll about 2% narrower than
stated (the square root of the scale).
