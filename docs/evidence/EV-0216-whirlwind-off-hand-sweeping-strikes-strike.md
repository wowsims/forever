# EV-0216: Whirlwind's off-hand strike brings off-hand Sweeping Strikes strikes

- Claim: With Sweeping Strikes up, a dual-wield Whirlwind brings off-hand strikes (462890) beside the main hand's one
  normalized strike (26654), each spending a charge. One 26654 plus one 462890 for each off-hand strike, landed or not,
  capped by the charges up, fits most casts; how many a cast brings is not settled.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the streams of 6 dual-wield warriors in the 6 reports
  under Reports, all their fights
- Game build: 1.60.1.70938 for 48 of the casts, 1.60.1.70959 for 4 and 1.60.1.71037 for 7, by report date; the
  hotfix each player ran is not recorded
- Date: 2026-11-15 to 2026-11-22
- Pull request: #1236

## Method

Each Whirlwind cast (1680) is paired with the warrior's own events in the 2 ms on either side:

- The main-hand strikes (1680).
- The off-hand strikes (462891).
- The Sweeping Strikes strikes 26654 and 462890.
- The charges of Sweeping Strikes (12292) before the cast and used in it, from the buff's stack events.

The casts counted have charges up and both a main-hand and an off-hand strike: 59 casts. Each model predicts the strikes
before the charges cap them, and the cap is the charges up before the cast. 11 casts end with charges left, so the cap
does not decide them.

## Numbers

| Model                                                                             | Casts it fits, of 59 | Of the 11 with charges left |
| --------------------------------------------------------------------------------- | -------------------- | --------------------------- |
| One 26654, plus one 462890 per off-hand strike, landed or not                     | 55                   | 7                           |
| One 26654, plus one 462890 per landed off-hand strike                             | 52                   | 6                           |
| One 26654 if a main-hand strike lands, plus one 462890 per landed off-hand strike | 51                   | 5                           |
| One strike for each hand that lands a strike                                      | 25                   | 2                           |
| One 26654 if a main-hand strike lands, and no 462890 (the two-handed reading)     | 9                    | 1                           |

The 59 casts bring 57 of 26654 and 93 of 462890 against 159 landed off-hand strikes. In every one of those casts the
charges used equal the strikes brought. The four casts the first model misses all end with charges left and bring one
or two strikes fewer than it predicts. By report build it fits 44 of 48 casts on 70938, 4 of 4 on 70959 and 7 of 7
on 71037. None of the 2,209 Whirlwinds cast with no charges up by the 20 warrior streams EV-0213 counts brings either
strike. No cast without an off-hand strike brings a 462890.

462890 deals off-hand damage. In the fights whose gear lists a weapon in each hand, the average strike is:

- 462890: 69.8 over 96 strikes.
- 26654: 189.4 over 77 strikes.
- Copied hits (12723): 125.9 over 350 hits.

The 93 strikes of 462890 above log 76 hits and 17 crits, no avoidance. Over those fights, the damage of 5 of the 6
warriors (one has no fight with two weapons listed) splits as follows:

- 462890 deals 0.75% of it.
- 26654 deals 1.64%.
- 12723 deals 4.96%.

## Reports

782JNDc1pgGRZxVC, 8Zp12yQdxz67MaDL, gDtFwpGPLM2TyZKB, mPMpkAgjbtR7HBXD, y6FZRHQnckD8YjAC, ZFXTPc8fz3RHjKM9.
