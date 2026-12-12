# EV-0294: Onyxia's first ground phase on her tank

- Claim: In her first ground phase Onyxia swings every 2.5 s and holds the swing through her casts, her Cleave adds the
  points its spell states at her level and never crushes or crits, and Flame Breath and Wing Buffet deal 1.1 times their
  share of the level's creature spell damage, on timers the game files do not state; Flame Breath is resisted in full or
  not at all. Her tanks receive about 1,340 healing per second.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 40 Onyxia kills for her casts and hits and 60 tank kills
  in 46 reports for the healing, listed at the end. The game files rows are Cleave 19983, Flame Breath 18435 and Wing
  Buffet 18500, and ExpectedStat level 63, on build 1.60.1.71346 with hotfixes to push 115019.
- Game build: 1.60.1.71346, after the 2026-12-09 hotfix (push 114916). The logs are other players' public reports, and
  boss abilities are set server-side, so a relog does not apply.
- Date: 2026-12-10 01:53 to 03:20 UTC (her casts and hits); 2026-12-10 01:32 to 06:41 UTC (healing)
- Pull request: #1513

## Method

Phase 1 runs from the pull until she drops to 65% health and lifts off. Her main tank is the player she swings at most
in it. Count her casts by their `begincast` event where one exists, and her hits on the main tank by `hitType`, all of
it from the pull to 65% health. Take the damage ranges over the whole kill and every target. Read swings before armor
from `unmitigatedAmount` (EV-0275), and her attack power from the white hits on her, as EV-0287 does.

| Phase 1                     | Kills |     p10 |  Median |     p90 |
| --------------------------- | ----: | ------: | ------: | ------: |
| Pull to 65% health          |    40 | 122.6 s | 145.0 s | 169.3 s |
| Main tank's share of swings |    40 |         |    100% |         |

- Tank swaps: none in 36 of the 40 kills.
- Health and armor: her health reads 6,044,247 and her armor 3,731 before debuffs.
- Her swing: the common gaps are 2.5 s, 3.0 s under Thunder Clap and 1.5 to 1.8 s after a parry.

## Casts

| Ability            | Cast | First use p10 / median / p90 |     Gap min / p5 / median / p95 / max | Per minute |
| ------------------ | ---: | ---------------------------: | ------------------------------------: | ---------: |
| Cleave 19983       |    — |            4.1 / 5.8 / 6.5 s |  6.05 / 6.54 / 8.03 / 11.98 / 16.86 s |        7.0 |
| Flame Breath 18435 |  2 s |         11.0 / 16.6 / 20.3 s | 12.15 / 13.35 / 18.19 / 23.0 / 25.5 s |        3.1 |
| Wing Buffet 18500  |  1 s |         11.7 / 16.6 / 20.7 s |   16.95 / 17.0 / 24.3 / 31.6 / 35.2 s |        2.4 |

- Cleave: the spell's 6 s category cooldown is the shortest gap, and the Cleave replaces the next swing after it. Its
  first cooldown drawn from 2.5 to 6.5 s, then the swing after it, gives first uses like the logs'.
- Flame Breath and Wing Buffet: the spells state no cooldown, so the gaps come from these logs.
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

- Modifier: 1.1 fits both spells. One Wing Buffet of 228 reads 1% under the formula's minimum. Her map's difficulty rows
  name no content tuning, so the modifier is read from the logs.
- Cleave: the spell is weapon damage plus 50 points and 5 per level, 365 at level 63. Cleave reads 365 to 385 above her
  swing at every attack power, minimum to minimum, with no modifier on the points. The swing minimums at 246 and 450
  attack power are EV-0287's.

| Attack power | Cleaves | Cleave min | Swing min | Min difference |
| -----------: | ------: | ---------: | --------: | -------------: |
|          246 |     687 |      8,108 |     7,738 |            370 |
|          314 |      24 |      8,575 |     8,190 |            385 |
|          382 |      48 |      9,000 |     8,635 |            365 |
|          450 |     233 |      9,393 |     9,022 |            371 |

## Outcomes on the main tank

| Ability      | Warrior                     | Paladin                    | Druid          |
| ------------ | --------------------------- | -------------------------- | -------------- |
| Cleave       | 346: 211 blocked, 0 crushed | 208: 89 blocked, 0 crushed | 127: 0 crushed |
| Flame Breath | 155: 0 blocked              | 93: 27 blocked             | 57: 0 blocked  |
| Wing Buffet  | 104: 0 blocked              | 65: 15 blocked             | 38: 0 blocked  |

- Cleave: it is missed, dodged, parried and blocked, and none of 739 Cleave hits on any player crushes or crits.
- Flame Breath and Wing Buffet: only paladins block them, and nothing dodges or parries them.
- Flame Breath: 65 of 305 breaths on the main tank are resisted in full, and none in part.

## Healing on her tanks

Take the warriors, paladins and druids that tank her, 20 kills per class, over the whole kill. Divide by the time the
tank is being hit, and count overhealing in the healing, as EV-0287 does. The cadence is the median gap between other
players' heals on the tank. The variation is twice the distance from that median to the 75th percentile. The table gives
medians over tanks.

| Class   | Damage taken / s | Healing / s | Healing / damage taken | Cadence | Variation | Absorbs | Inspiration |
| ------- | ---------------: | ----------: | ---------------------: | ------: | --------: | ------: | ----------: |
| Warrior |              795 |       1,698 |                   1.67 |  0.37 s |    0.90 s |    2.6% |         66% |
| Paladin |              663 |         936 |                   1.59 |  0.54 s |    1.15 s |    6.2% |         36% |
| Druid   |              883 |       1,396 |                   1.66 |  0.34 s |    0.84 s |    1.4% |         42% |
| All     |              787 |       1,337 |                   1.65 |  0.39 s |    0.93 s |    3.6% |         42% |

- Overhealing: 44% of the healing, the median over all 60 tanks.

## Reports

Her casts and hits:

`1kK7nVR2HMJzybBp`, `2pMHFPnjdqz3GYtw`, `43MY2cxz71gWBkrh`, `4MLFZgWjRHftzKVc`, `6N3wv4bmjBxVZLDq`, `7v2H1TYLbm89MynR`,
`7vyPwjr8B1zKTN2J`, `7zK1HFR6wkpxqXhT`, `8RC2G9gVkLYmPa41`, `8YdtFzmHhBanpVrb`, `8xXDpqBC3gtaZMnm`, `97dtHXBhnTzQ1fjY`,
`AZWNkRhfvYxpJ2rD`, `AdZcwxHtq9b3VRgj`, `F8kg9PaDAfXH1L2d`, `FWrgMtQhvBJ9xnZk`, `FZ1PNAQnf9tv7THg`, `G6ALd38QBafcXw1Y`,
`G98VHBfMyZ2NKRn1`, `JC7HVTf4hb3Bp1qA`, `KGtgy1CwMFXjqQDd`, `Ld4zxK6TymWN3hFV`, `PNcRT47Jym9zwqBd`, `RVv86byPzKHrxdWB`,
`TQMaPjvAN1HtBpGx`, `Vd1FNyDTBGvnh8rK`, `Vrz1h7ZL89CfHxAX`, `WyrY9qTCxkf13vJh`, `XVL1kwamv4b7WPh2`, `YHBgfNKL3FaJzrc8`,
`ZcFnyafLYQDATk6v`, `aBWpGAfqkbKQntMP`, `aYwnDMPbXmzKZTyN`, `b7pza3KD4Thwftj6`, `bDLhBKy1cZTWdHkv`, `bktfqazB2ChvNQKT`,
`jWfz8h7p4tqrbPYL`, `pYVNFQmvjda98rgW`, `prjaZxTbHM2RBfGd`, `wdF2pMGq19H4RfgN`.

Healing:

`1GVdkapr3YMmhFNZ`, `2nYCdvw6ZFgR1mpb`, `2pMHFPnjdqz3GYtw`, `6K3AqRrCktDP81hM`, `6N3wv4bmjBxVZLDq`, `7v2H1TYLbm89MynR`,
`7vyPwjr8B1zKTN2J`, `7zK1HFR6wkpxqXhT`, `8VwNda6nkP3TrYcb`, `8YdtFzmHhBanpVrb`, `97dtHXBhnTzQ1fjY`, `AYF3pfnXaDrjqVcm`,
`AZWNkRhfvYxpJ2rD`, `AdZcwxHtq9b3VRgj`, `FZ1PNAQnf9tv7THg`, `FtLTA4hpYQG26WZ8`, `G6ALd38QBafcXw1Y`, `G98VHBfMyZ2NKRn1`,
`HLBnf1G6XPd4cTVC`, `JC7HVTf4hb3Bp1qA`, `JLaKqPRFpw4C87QY`, `JMYkqfDcntN4C31d`, `JpVGftbj3ykDWCqm`, `JtpR28qykT793QWn`,
`KGtgy1CwMFXjqQDd`, `KLrqV1Xnjybf7haJ`, `Ld4zxK6TymWN3hFV`, `PNcRT47Jym9zwqBd`, `RVv86byPzKHrxdWB`, `VDLQb412MGpf9Ha7`,
`WDgQA1aYZNHKFXxm`, `XVL1kwamv4b7WPh2`, `YHBgfNKL3FaJzrc8`, `ZcFnyafLYQDATk6v`, `aYwnDMPbXmzKZTyN`, `bDLhBKy1cZTWdHkv`,
`bDMwJBakZFj4qpVc`, `jWfz8h7p4tqrbPYL`, `kT6dax1GtZbMJzRy`, `kdmP1DQcVhb8XC3a`, `n7DCZ2PH3dqjpAh9`, `prjaZxTbHM2RBfGd`,
`qV1HxfG78YpJQyhL`, `wPCkhjfdmMazV9gG`, `xWvZQT4VcqbR8CM2`, `xfYv6QGbrBKwTJVA`.
