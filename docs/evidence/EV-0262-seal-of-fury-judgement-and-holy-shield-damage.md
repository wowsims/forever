# EV-0262: Seal of Fury, Judgement of Fury and Holy Shield base damage and spell power

- Claim: Seal of Fury's hit (20418) deals 29 plus 0.082 of spell power, Judgement of Fury (20414) at level 60 131 plus
  0.352 of spell power with its roll on the base alone, and Holy Shield's damage, on a block (1239570) and Shieldsworn's
  strike (456544) under rank 4 alike, 181 plus 0.065 of spell power: each row's base and spell power share.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-04 to 2026-12-05, 118 paladins in 144 reports; the fits after
  the switch in these 73: 1PAZdYBJmaTFvyQ2, 1R2CwcPbDXNWrypA, 37CXb9z2QcAKHMna, 3QXa8d7WTvrbN1gm, 3dRfbGnjWCvBTAFV,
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
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05: 18 of 19 paladins read in
  both states switched between 05:09:34 and 05:10:42 UTC, median 05:10:14
- Date: 2026-12-04 to 2026-12-05
- Pull request: not recorded

## Method

Only non-crit hits with no resist count, deduplicated across reports by paladin, time, spell and amount, each with the
spell power of the paladin's own last cast before it (or the next within 30 s). Paladins whose combatant info shows
Improved Seals or Vengeance are left out, and for Judgement of Fury so are wearers of Libram of Law and paladins below
level 60. Hits before 05:09 UTC on 2026-12-05 are old and after 05:12 new; report paZG97R1nDgQ4q6f, which switches at
04:59:58, is left out. Each fit is a line through each paladin's mean hit at each spell power, weighted by hits, with
errors bootstrapped over paladins.

| Fit                    | Paladins | Reports |   Hits | Base        | Spell power     | Row          |
| ---------------------- | -------: | ------: | -----: | ----------- | --------------- | ------------ |
| Seal of Fury, old      |       63 |      67 | 41,141 | 35.0 ± 0.1  | 0.0995 ± 0.0003 | 35, 0.10     |
| Seal of Fury, new      |       74 |      73 | 38,941 | 28.8        | 0.0822 ± 0.0002 | 29, 0.082    |
| Judgement of Fury, old |       49 |      52 |  8,628 | 160.2 ± 0.2 | 0.4292 ± 0.0015 | 160.4, 0.429 |
| Judgement of Fury, new |       58 |      57 |  7,453 | 130.9 ± 0.3 | 0.3523 ± 0.0019 | 131.1, 0.352 |
| Holy Shield, old       |       59 |      63 | 22,845 | 220.9 ± 0.3 | 0.0818 ± 0.0018 | 221, 0.08    |
| Holy Shield, new       |       69 |      68 | 23,566 | 181.5 ± 0.3 | 0.0638 ± 0.0013 | 181, 0.065   |

The fits span 20 to 482 spell power. Read without the talent filter, each paladin's median hit after the switch over
before reads 0.830 for Seal of Fury (the rows give 0.826 at those paladins' spell power), 0.819 for Judgement of Fury
(0.818) and 0.818 for Holy Shield (0.819).

Judgement of Fury's spread, per paladin and spell power with 60 or more hits, is 1.061 (30 groups, old) and 1.017 (37,
new) times a roll of the row's variance on the base alone, and 0.762 and 0.752 times a roll on the base and the spell
power together.
