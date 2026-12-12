# EV-0294: Onyxia's first ground phase on her tank

- Claim: In her first ground phase Onyxia swings every 2.5 s and holds the swing through her casts, her Cleave adds its
  row's points at her level and never crushes or crits, and Flame Breath and Wing Buffet deal 1.1 times their share of
  the level's creature spell damage, on timers the game files do not state.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 40 Onyxia kills listed at the end. The game files rows
  are Cleave 19983, Flame Breath 18435 and Wing Buffet 18500, and ExpectedStat level 63, on build 1.60.1.71346 with
  hotfixes to push 115019.
- Game build: 1.60.1.71346, after the 2026-12-09 hotfix (push 114916). The logs are other players' public reports, and
  boss abilities are set server-side, so a relog does not apply.
- Date: 2026-12-10 01:53 to 03:20 UTC
- Pull request: #1513

## Method

Phase 1 runs from the pull until she drops to 65% health and lifts off. Her main tank is the player she swings at most
in it. Count her casts by their `begincast` event where one exists, and her hits on the main tank by `hitType`. Read
swings before armor from `unmitigatedAmount` (EV-0275), and her attack power from the white hits on her, as EV-0287
does.

| Phase 1                     | Kills |     p10 |  Median |     p90 |
| --------------------------- | ----: | ------: | ------: | ------: |
| Pull to 65% health          |    40 | 122.6 s | 145.0 s | 169.3 s |
| Main tank's share of swings |    40 |         |    100% |         |

- Tank swaps: none in 36 of the 40 kills.
- Her swing: the common gaps are 2.5 s, 3.0 s under Thunder Clap and 1.5 to 1.8 s after a parry.

## Casts

| Ability            | Cast | First use p10 / median / p90 |     Gap min / p5 / median / p95 / max | Per minute |
| ------------------ | ---: | ---------------------------: | ------------------------------------: | ---------: |
| Cleave 19983       |    — |            4.1 / 5.8 / 6.5 s |  6.05 / 6.54 / 8.03 / 11.98 / 16.86 s |        7.0 |
| Flame Breath 18435 |  2 s |         11.0 / 16.6 / 20.3 s | 12.15 / 13.35 / 18.19 / 23.0 / 25.5 s |        3.1 |
| Wing Buffet 18500  |  1 s |         11.7 / 16.6 / 20.7 s |   16.95 / 17.0 / 24.3 / 31.6 / 35.2 s |        2.4 |

- Cleave: the row's 6 s category cooldown is the shortest gap, and the Cleave replaces the next swing after it.
- Flame Breath and Wing Buffet: the rows state no cooldown, so the gaps come from these logs.
- Swings during a cast: none of 548 Flame Breath and Wing Buffet casts has a swing landing inside it. The next swing
  comes a median 2.3 to 2.5 s after the cast ends, so the cast restarts the swing timer.
- Tail Sweep: it never hits the main tank, so it is left out.

## Damage

A creature spell effect whose `EffectBonusCoefficient` is 1 deals `EffectBasePointsF` percent of `ExpectedStat`
`CreatureSpellDamage` at its level, 3,383 at level 63, times her modifier, and rolls `Variance / 2` either side of it.

| Ability            | Row                  | Formula, min to max | Logs, min to max | Hits |
| ------------------ | -------------------- | ------------------: | ---------------: | ---: |
| Flame Breath 18435 | 180%, variance 0.250 |      5,862 to 7,535 |   5,862 to 7,532 |  848 |
| Wing Buffet 18500  | 120%, variance 0.499 |      3,352 to 5,579 |   3,321 to 5,571 |  228 |

- Modifier: 1.1 fits both rows. Her map's difficulty rows name no content tuning, so the modifier is read from the logs.
- Cleave: the row is weapon damage plus 50 points and 5 per level, 365 at level 63. Cleave reads 365 to 385 above her
  swing at every attack power, minimum to minimum, with no modifier on the points.

| Attack power | Cleaves | Cleave min / median | Swings | Swing min / median | Min difference |
| -----------: | ------: | ------------------: | -----: | -----------------: | -------------: |
|          246 |     687 |       8,108 / 8,497 |  1,914 |      7,738 / 8,084 |            370 |
|          314 |      24 |       8,575 / 8,877 |     76 |      8,190 / 8,565 |            385 |
|          382 |      48 |       9,000 / 9,371 |    148 |      8,635 / 8,998 |            365 |
|          450 |     233 |       9,393 / 9,748 |    561 |      9,022 / 9,363 |            371 |

## Outcomes on the main tank

| Ability      | Warrior                    | Paladin                    | Druid         |
| ------------ | -------------------------- | -------------------------- | ------------- |
| Cleave       | 160: 94 blocked, 0 crushed | 131: 58 blocked, 0 crushed | 59: 0 crushed |
| Flame Breath | 72: 0 blocked              | 60: 17 blocked             | 26: 0 blocked |
| Wing Buffet  | 49: 0 blocked              | 40: 8 blocked              | 20: 0 blocked |

- Cleave: it is missed, dodged, parried and blocked, and none of 684 Cleaves on any tank crushes or crits.
- Flame Breath and Wing Buffet: only paladins block them, and nothing dodges or parries them.
- Flame Breath: 21% of hits on the main tank are partly resisted.

## Reports

`1kK7nVR2HMJzybBp`, `2pMHFPnjdqz3GYtw`, `43MY2cxz71gWBkrh`, `4MLFZgWjRHftzKVc`, `6N3wv4bmjBxVZLDq`, `7v2H1TYLbm89MynR`,
`7vyPwjr8B1zKTN2J`, `7zK1HFR6wkpxqXhT`, `8RC2G9gVkLYmPa41`, `8YdtFzmHhBanpVrb`, `8xXDpqBC3gtaZMnm`, `97dtHXBhnTzQ1fjY`,
`AZWNkRhfvYxpJ2rD`, `AdZcwxHtq9b3VRgj`, `F8kg9PaDAfXH1L2d`, `FWrgMtQhvBJ9xnZk`, `FZ1PNAQnf9tv7THg`, `G6ALd38QBafcXw1Y`,
`G98VHBfMyZ2NKRn1`, `JC7HVTf4hb3Bp1qA`, `KGtgy1CwMFXjqQDd`, `Ld4zxK6TymWN3hFV`, `PNcRT47Jym9zwqBd`, `RVv86byPzKHrxdWB`,
`TQMaPjvAN1HtBpGx`, `Vd1FNyDTBGvnh8rK`, `Vrz1h7ZL89CfHxAX`, `WyrY9qTCxkf13vJh`, `XVL1kwamv4b7WPh2`, `YHBgfNKL3FaJzrc8`,
`ZcFnyafLYQDATk6v`, `aBWpGAfqkbKQntMP`, `aYwnDMPbXmzKZTyN`, `b7pza3KD4Thwftj6`, `bDLhBKy1cZTWdHkv`, `bktfqazB2ChvNQKT`,
`jWfz8h7p4tqrbPYL`, `pYVNFQmvjda98rgW`, `prjaZxTbHM2RBfGd`, `wdF2pMGq19H4RfgN`.
