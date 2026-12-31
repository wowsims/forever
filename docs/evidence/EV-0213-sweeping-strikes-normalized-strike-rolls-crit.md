# EV-0213: Sweeping Strikes' normalized strike rolls a crit of its own and is never avoided

- Claim: The normalized strike Sweeping Strikes brings from a Whirlwind or an Execute (26654) is never missed, dodged or
  parried and rolls a crit of its own, at about the warrior's melee crit chance, whether or not the hit that brought it
  crit, and an Execute brings it only when the second target is above 20% health, and the copied hit (12723) otherwise.
  No log shows Flurry from its crit.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the warrior streams on disk that log both a dual-wield
  Whirlwind (the off-hand strike 462891) and a Sweeping Strikes hit (26654 or 462890), 20 streams of 20 warriors in the
  20 reports under Reports, all their fights
- Game build: 1.60.1.70938 to 1.60.1.71037 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-13 to 2026-11-24
- Pull request: #1236
- Later count: Execute, §Count of the 2026-11-14 to 2026-12-28 reports

## Method

Take each Whirlwind cast (1680) of these warriors, in two-handed fights and dual-wield fights alike. Read the warrior's
own events in the 2 ms on either side of the cast. Count every 26654 event in that window, whatever its hit type. A
miss, dodge or parry would show as one. Take the crit share of the landed main-hand Whirlwind strikes of the same casts
as the rate beside it.

## Numbers

| Report build | 26654 strikes | Crits | Crit share | The casts' landed main-hand strikes |
| ------------ | ------------- | ----- | ---------- | ----------------------------------- |
| 70938        | 201           | 33    | 16.4%      | 76 of 518, 14.7%                    |
| 70959        | 147           | 27    | 18.4%      | 107 of 452, 23.7%                   |
| 71037        | 104           | 31    | 29.8%      | 66 of 307, 21.5%                    |
| All          | 452           | 91    | 20.1%      | 249 of 1,277, 19.5%                 |

The 452 strikes log 361 hits and 91 crits: no miss, dodge, parry, block or glance.

| The cast's main-hand Whirlwind strikes | 26654 strikes | Crits     |
| -------------------------------------- | ------------- | --------- |
| At least one crit                      | 188           | 42, 22.3% |
| None crit                              | 264           | 49, 18.6% |

The strike's crit does not follow the strike that brought it. Sweeping Strikes' copied hit 12723
differs: it carries its hit's crit and never crits itself (EV-0182). Over every Whirlwind cast of these warriors, 1,286
of 6,697 landed main-hand strikes crit (19.2%).

Flurry: of the crits these warriors deal with no other crit of theirs within 200 ms, 9 are 26654 strikes. None is
followed by Flurry (12966) within 50 ms. But none comes from a fight with a Flurry event within 60 s, so the logs do not
show whether the strike's crit starts Flurry.

## Reports

16GhDNRmVn8KWjBT, 6q1mWrtM7zXFckvp, 782JNDc1pgGRZxVC, 8Zp12yQdxz67MaDL, AcP9Y3qbw2G7fxgn, cbkDQfXNPGj3tnWT,
cZ9B6Ay3RDTWgq4K, DJ436qAXGnBHLdTa, DQ62GWmAajLh4zbN, gDtFwpGPLM2TyZKB, gKdFBvXjnTfDLHzx, GMrxRanAp9fJ46bQ,
gvWZG1cjrChKwdtz, mPMpkAgjbtR7HBXD, MwVH1KQmak73NPd8, NWDCd6xf9AXK17yv, t3g6TX91AGmz8yhr, tnyh4dxq6pNXQzLw,
y6FZRHQnckD8YjAC, ZFXTPc8fz3RHjKM9.

## Count of the 2026-11-14 to 2026-12-28 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), the 23 reports at the end of this section, 140 Executes of 26
  warriors
- Game build: 1.60.1.70938 in 2 reports, 71139 in 3, 71309 in 1, 71346 in 1, 71427 in 1, 71542 in 8 and 71619 in 7 by
  report date; the hotfix each player ran is not recorded
- Date: 2026-11-14 to 2026-12-28
- Pull request: #1890

### Method

Take each landed Execute (its damage event, 20647) with a charge of Sweeping Strikes up. Leave it out if another hit of
the warrior lies within 150 ms while the buff is up. A hit after the last charge brings nothing, so it does not count.
Take the warrior's copied hits (12723) and normalized strikes (26654) from 8 ms before the Execute to 120 ms after it.
Leave out an Execute that brings neither. Count an event the report repeats once.

A damage event states the target's health after the hit. So add the hit's damage to it for the second target's health
before the hit.

### Numbers

| Second target's health | Executes | Warriors | Copied hit (12723) | Normalized strike (26654) |
| ---------------------- | -------- | -------- | ------------------ | ------------------------- |
| 0% to 18.8%            | 51       | 20       | 51                 | 0                         |
| 20.1% to 99.7%         | 89       | 20       | 0                  | 89                        |

- The second target's health decides which hit an Execute brings. The first target is at or below 20% in every row,
  since Execute needs it.
- No Execute brought both hits or two of one.
- 180 more landed Executes brought neither hit. 167 of them used no charge. 10 used one and logged no hit, and why is
  open. In the other 3 the charge event is the buff running out or comes before the Execute.
- The strike: 71 hits and 18 crits (20.2%), with no miss, dodge, parry, block or glance. 6 of the 23 strikes from an
  Execute that crit did so too, and 12 of the other 66.
- The copied hit: none of the 51 crit.
- No second target stood between 18.8% and 20.1%.

### Reports of this count

nPLWN2VDTZMz7Qk6, b186j7df4hKxNPkV, fThVNn2FxCjJb6HP, HK4bRQ3WdqxmZnr6, RkQJpN2gLn7hTKvZ, Dx9FM8cd3BQWzj2N,
TP9jDZ1xXprkFJMR, NL2z7ctjhrTXvdF8, Tq8xXvRMwGnkNdc6, PafAHLmznbyt2WCp, maJBnfLDZtXy2Kz9, p9cnvkNZT7yKbMdA,
TcxGXQwjypkrLma4, QvfDnMNYLxWwqGHb, paNFtP2wYMzg9vJZ, jmW4ngVY1NTZtR3y, dvHPbKjNAWQp814J, YzhxtVf7dQgGvnJN,
VGha3mQbwxWp7MjX, TpfFAQPWg8hb7C9k, VxWv1KP62CnZA9cM, 2vdZtqTGAfDcLMgV, LzJZgkCN3pnyfqj2.
