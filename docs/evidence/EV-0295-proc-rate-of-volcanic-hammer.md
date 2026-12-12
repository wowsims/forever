# EV-0295: Proc rate of Volcanic Hammer

- Claim: Volcanic Hammer (12792) procs Fireball (18082) at 0.5 PPM, an observed rate priced on the weapon base speed of
  each hit that rolls it.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 5 reports and fights listed below, from every
  wearer stream on disk for the weapon
- Game build: 1.60.1.71139 by report date (71139 from 2026-11-25 19:14 UTC in the US and the EU); the hotfix each player
  ran is not recorded
- Date: 2026-11-25 to 2026-11-28
- Pull request: #1543

## Method

The count is EV-0136 §Count of the 2026-11-05 to 2026-12-08 reports, run on this weapon.

## Volcanic Hammer (item 12792, spell 18082): 0.5, observed

93 procs on 4,346 rolling hits, 5 wearers, 5 runs, in the off hand: all hits 0.51 [0.42, 0.64]. The analyzer finds no
proc on an isolated hit, so it measures no window and no lone unit. Observed: no lone-unit rate checks it, and the
interval is wider than 10% of the rate. No paladin wears it in the count. Dropping the swapped stretches (36 active
minutes, 15% of hits, in 1 run) moved the read from 0.44 to 0.51. Its swings are split between the hands by timing.
Split by damage alone, all hits read 0.49 [0.42, 0.57]. One run logged in two reports counts once. Reports from
2026-11-25 to 2026-11-28.

| Class   | Wearers | Procs |  Hits |  PPM |
| ------- | ------: | ----: | ----: | ---: |
| Rogue   |       4 |    75 | 3,409 | 0.53 |
| Warrior |       1 |    18 |   937 | 0.46 |

Reports and fights: 2xhmNtQWK4pF6TvX 2-3; 4CQazt7yg9BTJWVH 2-3; 4aCcvKJhMgp3DNdz 1-5; B3j6YpRMDfWmVNhH 1-9;
VTW8c3jFZGACDQ7d 1-2.
