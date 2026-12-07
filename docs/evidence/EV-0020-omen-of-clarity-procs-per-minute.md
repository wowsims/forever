# EV-0020: Omen of Clarity procs 2.0 times a minute

- Claim: Omen of Clarity procs at 2.0 per minute, a rate the game files do not state, and in combat a Wild Growth
  rolls it at the cast once for each target it lands on, each roll at 2 per minute times its cast time after talents.
- Sources: combat logs of feral druids quoted in issue #225; report codes and counts per row not recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #248, which set the override to the measured rate; the logs are issue #225's
- Later count: Wild Growth and the single-target heals, §Count of the 2026-11-24 to 2026-12-06 logs

The pull request quotes these readings from those logs. Specials landed at about 8.6% with weapons of about 3.1 s.
A fixed 2.5 s and the weapon's speed at about 1.6 procs per minute fit equally well.
2.0 per minute on the weapon's speed predicts about 10.4%.

Every logged feral swung a slow weapon, so a dagger or one-hander cat log would tell the two fits apart.

Applications of damage-free hits rolled it too:

- Faerie Fire: 23 of 365 applications.
- Bash: 2 of 22.

Growl did not roll it: 0 of 150.

The sim rolls auto attacks at their own swing speed and specials at the equipped main-hand weapon's speed in every
form. It rolls spells at their cast time, with an instant at 1.5 s.

## Count of the 2026-11-24 to 2026-12-06 logs

- Sources: combat logs `WoWCombatLog-112426_085850` to `WoWCombatLog-120626_072032` with StatLedger, a High Order
  Skyborne druid at levels 57 to 60 in Restoration and Balance
- Game build: 1.60.1.71037, 1.60.1.71091 from the 2026-11-25 08:11 log on, 1.60.1.71139 from the 2026-11-26 08:49 log
  on to the 2026-12-05 14:53 login, then 1.60.1.71309 after that relog; hotfix state not recorded. Every Wild Growth
  cast counted ran on 1.60.1.71139 or 1.60.1.71309
- Date: 2026-11-24 to 2026-12-06
- Pull request: #1452

Count the druid's Wild Growth Rank 3 (1238215) casts. Take a cast's targets from the Wild Growth applications and
refreshes within 50 ms of its cast success. Count a cast as gained if Clearcasting is applied or refreshed 0 to 300 ms
after it. Count a cast only if all of these hold:

- The StatLedger puts the druid in combat.
- The cast comes at least 15.5 s after its log segment starts, so the StatLedger state is known.
- Clearcasting is down.
- The last Clearcasting gain came at least 10 s before, the proc's cooldown out of Moonkin Form.

Fit one roll for each target at a free chance. Compare it with fixed chances, one roll for each player target and a
flat chance per cast.

For the controls, run the same filter over the single-target heals of the logs from `WoWCombatLog-113026_190926` on. If
several casts fall 0 to 300 ms before one gain, split the gain's credit evenly among them.

Of the 174 casts counted, 58 gained (33.3%). One roll per cast at 8.33% gives P 1.0e-20 for 58 or more gains.

| Targets | Gained / casts | One roll per target at 8.33% | One roll per target at 5% |
| ------: | -------------- | ---------------------------: | ------------------------: |
|       1 | 0 / 1          |                           8% |                        5% |
|       2 | 0 / 2          |                          16% |                       10% |
|       4 | 5 / 16, 31%    |                          29% |                       19% |
|       5 | 26 / 99, 26%   |                          35% |                       23% |
|       6 | 27 / 56, 48%   |                          41% |                       26% |

A model fits when its log-likelihood is within 1.92 of the best (95%).

| Model                                   | Chance               | Log-likelihood |
| --------------------------------------- | -------------------- | -------------: |
| One roll per target, chance free        | 0.076 [0.059, 0.096] |        −108.40 |
| One roll per target at 0.0833           |                      |        −108.67 |
| One roll per player target, chance free | 0.081 [0.063, 0.103] |        −109.72 |
| A flat chance per cast, free            | 0.333                |        −110.75 |
| One roll per target at 0.10 (3.0 s)     |                      |        −110.97 |
| One roll per target at 0.05             |                      |        −113.09 |
| One roll per cast at 0.0833             |                      |        −154.24 |

| Control      | Credit / casts | Rate             | 2 per minute times the cast time |
| ------------ | -------------- | ---------------- | -------------------------------: |
| Regrowth     | 69.0 / 1,087   | 6.35% [5.0, 8.0] |                    6.67% (2.0 s) |
| Rejuvenation | 37.3 / 876     | 4.26% [3.1, 5.8] |           5.00% (instant, 1.5 s) |
| Swiftmend    | 16.7 / 343     | 4.86% [3.1, 7.8] |           5.00% (instant, 1.5 s) |

- Wild Growth: one roll for each target fits at the 8.33% chance. A flat chance per cast fits 2.35 worse, and 5% a
  roll 4.69 worse.
- Wild Growth's pets: counting pets as targets fits 1.32 better than counting players alone. That fit alone does not
  rule out players only.
- Wild Growth: the chance uses the cast time after talents, 2.5 s with Naturalist (EV-0274), so 2 × 2.5 / 60 gives
  8.33% a roll. The untalented 3.0 s, 10% a roll, fits 2.57 worse.
- Wild Growth: the roll comes at the cast. All 66 gains within 1.5 s after a cast, eligible or not, came 0 to 0.1 s
  after its cast success.
- Wild Growth out of combat: 0 of 17 casts gained, with Clearcasting down and the cooldown ready.
- Wild Growth by build: 48 of 133 casts gained on 1.60.1.71139 (per target 0.084 [0.063, 0.108]), and 10 of 41 on
  1.60.1.71309 (0.052 [0.027, 0.090]).
- Wild Growth refreshes: all 900 landings counted were new applications, so whether a refresh rolls was not measured.
- Wild Growth ranks: only Rank 3 was measured.
- Regrowth, Rejuvenation and Swiftmend: each rolls once per cast at 2 per minute times its cast time, with an instant
  at 1.5 s.
