# EV-0296: Proc-trigger damage with no defense type rolls no hit table

- Claim: the damage a block deals through an A_PROC_TRIGGER_DAMAGE aura with no defense type (the shield spikes, Girdle
  of Extracted Answers' Shield Spike and Aegis of the Scarlet Commander's Scarlet Retribution) is never missed, dodged,
  parried, blocked, resisted or critical, and only an immune target stops it.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), all fights of the 119 reports listed under
  Reports
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-11
- Pull request: #1546

## Method

Take every report that started from 2026-12-09 01:00 to 2026-12-12 00:00 UTC and shows one of the spells. 93 reports
have the wearer's stream in the store. Count the wearer's own damage events of each spell by hit type there, a report's
repeated events once. Draw 20 more reports at random from the indexed reports with no stream, and count every damage
event of the spells in each whole report; 15 of them show the spells.

The stream wearers' own white swings in the same 93 reports are the control: the same hit table, for the same players
against the same targets.

The scripts and results are in `requests/forever-shield-spike-1212` in the log parser's folder.

## Counts

| Spell                       | Reports | Wearers |    Hit | Immune | Miss, dodge, parry, block, resist, crit |
| --------------------------- | ------: | ------: | -----: | -----: | --------------------------------------: |
| Thorium Shield Spike 16624  |      79 |      87 | 36,610 |      5 |                                       0 |
| Mithril Shield Spike 9782   |      30 |      30 |  9,104 |      0 |                                       0 |
| Shield Spike 1308777        |      11 |      11 |  4,780 |     11 |                                       0 |
| Scarlet Retribution 1293539 |       1 |       1 |    906 |      0 |                                       0 |

No report in the window shows Iron Shield Spike 9784.

| Control: the wearers' white swings |  Events | Miss  | Dodge | Parry | Block | Crit   | Glance |
| ---------------------------------- | ------: | ----- | ----- | ----- | ----- | ------ | ------ |
| 93 reports                         | 120,495 | 5,275 | 4,856 | 3,414 | 2,009 | 23,477 | 30,651 |

- At the control's rates, the 50,510 shield spike events in the window would show about 2,200 misses, 2,000 dodges and
  1,400 parries. They show none.
- Holy Shield 1239570: its damage on a block is an A_PROC_TRIGGER_DAMAGE effect with the magic defense type. In 28
  stream reports of the window it logs 8,199 hits and 304 full resists, so this claim does not cover it.

## Reports

1Fqb9TYcy8QH3BJx, 1VqBLG9W3xazdQjk, 2z1xbFgaBNJMmq6G, 3CGY2tWTcnQxr8qd, 3LwRkz42YpVqN6P7, 3hymwfW2G9pv8Atj, 3zMxT26Jqc91QaPA, 3zPfYr4CaK1cRjhF, 4X3WkpcRvh6rZN1m, 4dpkXPLBCRKJxtNc, 4xJtG3Hq1aCfQ6yg, 62YQZtFrjmDqf7dR, 67P9HmzTBRQFtaZp, 6RyvQntjxJgHZ7rd, 6XrJQn8qw9Pfgc7K, 7nax8DWYfBXLQyzc, 8G7nmN2gjzhrFpcL, 8WZymTAGdzqBPj2f, 8mn3JTwGNFKd7gp2, 9vFdGaLZ2my6Kbjf, B4DmgvQHwL6PRMdx, CmVMxDywgKjQaL9A, DZzwVr9WNjR816C4, Da38qVJHWNRQfx9w, DnpyCNzB3jxmQK7d, DrTqBvC96z1Ah4Fn, Dt38dvrRCxb6y1gn, DzcFxbnTK8wajhqJ, F2GNAyvkbTg9Hwpm, FxXjvg9bBwadCTcq, GDxXvBZRp9gqw4cK, GWmBJ3L9ADYMcvZp, HVWwQnCzdcGMFRA8, HpdyajDh6rRvZ8QB, JaYfAVBPxRXr6mnM, JjVCDg6WNKXm2qz3, L3HY2c4bzBtWpjVv, LanvdKf9YGVczDQ6, Lt2w1znXrKdx68pY, Lt47Tycr3dq6Z9Yv, M1j7DxH8vfNcyBYq, MGfAn7jvXgTKDQPw, McmTGLWg6ZhRBdjx, N6J3DHkvjAmQycR8, N7razPJm3jHLYWAk, NpF1KPMb6tD4V9Bf, PYwCLMcq8TgJr1D6, QTazD8L7RpXVYF1g, QrB6MAd1XVjhqtaN, RaHhLCn1pgwY4v9W, V3APJ28QMpCrwaxD, Vnr28GM6KXHz7LaN, W4tDLH6GfkcPxjM1, W7kvmKXQwHRgYLNx, WMnFxG7mdBX3ARVQ, WtLnXRFJCVaq36Gx, WzpFTB4cnjAyhYqR, XNTQfG3YVrBpRkP2, XWYyNQrxwH7AgaTM, XvbdnDMTHYjzt7q9, YVA4xBXhrc2JMpka, Z19C2pcWHyTKYhMx, Z2chqzgvNbFKYRD4, ZC1LYnmqVv9MPKNA, ZdTAmcKBayvQ2Yw7, ZjLdqM9BDgTRNWx3, ZyznrhxaLdM4TmDc, aprVHbgDMALG4fyc, azAhj9FVyDptR3CJ, b1WxfVPN3GHDhm6Y, bLtjZ6pBQmxafJYW, bP2JYjWpkXBdHG4h, bQnWD28FLzpdAmBv, bX3PQMDZNAqc72ap, bd2FmLqZjk8x1RAr, bdZY1JXKgBhLw2a6, bzTZBJapRGYCxKd7, cDBFJGV1xyab38mY, cDt1K3Q29xymNFPz, cZH16t2fgpmL8zhF, dGwxvk4NL8cpgHbM, fGwqhJDvFpc4YnKx, fcyX7Bn6hNGkvTR9, frvNDwPRdpJGmVXx, htqQjnRPb6WNa4fd, hvRC3DfJQFpYPkT9, j13LtpKDHCcxWrAG, j4MmKw6xhGkdBqvJ, j4bqaTw1JNkFn7Gm, jk37WvBLrqtzTGCf, kCZxpFjJXvRw7A2c, mMdjBLcfX8kgtr93, mTdDcrBgGzavkfVA, mZfKBpqb6QjcAwk8, pCNMgAmfbak9zvjt, pP3wqvJM7YtkaNzC, pWTZK7rQfV6y3ntL, pgZm4RbCjtc7rdw3, pnN4Fvjky1Kr6qYC, qCXvZjFaBVPR4M2T, qF2r6Ldva9ZxNKjW, qK7VN1Fb3gcPC9DZ, ra6hTVWwvxgtPqzQ, rjbNLynwkWftQAg9, rxHjf8DXR6FMK3aY, t892QdHwLJA16RnP, tQ12grN4GVMaYnPq, v6BZfAnz9Xc3r7J8, v9ZykNDXMGxh8nCF, vK9w6a2R8APqXnNB, vgqfBWkHz4MJKwZh, w8tBAN4Xa9xmZCy6, wVBFbkmNjagJtf1d, xRFjWZqyVHJ64aGD, xz6y3mWrH9wCAgMN, yATbz1ha9JK4r8XP, z3qW4GJ8r9TPZbY1, zFfx7cTRNabG2hAQ, zkt36Kbx1amqjTgy
