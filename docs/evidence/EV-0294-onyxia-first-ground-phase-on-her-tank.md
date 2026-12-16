# EV-0294: Onyxia's first ground phase on her tank

- Claim: In her first ground phase Onyxia swings every 2.5 s and holds the swing through her casts, her swing and attack
  power follow ExpectedStatMod 537's melee mod as Hyjal Summit's bosses' do, her Cleave adds the points its spell states
  at her level and never crushes or crits, and Flame Breath and Wing Buffet deal 537's spell mod, 1.1, times their share
  of the level's creature spell damage, on timers the game files do not state; Flame Breath is resisted in full or not
  at all. Her first ground phase's tank receives about 1,690 healing per second.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 40 Onyxia kills for her casts and hits, 40 more after
  the hotfix for her swings (EV-0287), and 75 first ground phase tanks in 79 reports for the healing, listed at the end.
  The game files rows are Cleave 19983, Flame Breath 18435 and Wing Buffet 18500, and ExpectedStat level 63, on build
  1.60.1.71346 with hotfixes to push 115019.
- Game build: 1.60.1.71346. Her casts and hits are from before hotfix push 114976 (2026-12-10 22:33 to 23:28 UTC), her
  healing from after it. 40 kills after it show the same cast gaps, hit table and spell damage; only her melee and
  Cleave's swing fall, with the mod (EV-0287). The logs are other players' public reports, and boss abilities are set
  server-side, so a relog does not apply.
- Date: 2026-12-10 01:53 to 03:20 UTC (her casts and hits); 2026-12-12 04:08 to 2026-12-13 11:29 UTC (healing)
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
- Parries: she parries a median 11.3 white hits a minute from the raid's melee on her flanks, and 1.2 from her tank.
  Each one hastens her next swing at the tank, so she swings at it 13.7 times a minute for every tank class.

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
  name no content tuning, and her CreatureDifficulty row is not in the game files. Her swing and attack power fell to
  1.05 / 1.40 of their values at push 114976 (EV-0287), as ExpectedStatMod 537's melee mod did, so her tuning is 537,
  whose spell mod is 1.1.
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

Take the warriors, paladins and druids that tank her after the hotfix, from the pull until her first gap of 15 s or more
in swings at them, her lift-off. Keep a tank when her first swing lands on them within 10 s of the pull and the phase
lasts 90 to 220 s. Divide by the phase's length, and count overhealing in the healing. The cadence is the median gap
between other players' heals on the tank. The variation is twice the distance from that median to the 75th percentile.
The table gives medians over tanks.

| Class   | Tanks | Damage taken / s | Healing / s | Healing / damage taken | Cadence | Variation | Absorbs | Inspiration |
| ------- | ----: | ---------------: | ----------: | ---------------------: | ------: | --------: | ------: | ----------: |
| Warrior |    48 |              819 |       1,741 |                   2.07 |  0.23 s |    0.48 s |    3.1% |         29% |
| Paladin |    12 |              723 |       1,516 |                   2.14 |  0.24 s |    0.51 s |    3.3% |         30% |
| Druid   |    15 |              799 |       1,689 |                   2.07 |  0.26 s |    0.53 s |    3.1% |         30% |
| All     |    75 |              799 |       1,689 |                   2.07 |  0.24 s |    0.50 s |    3.1% |         30% |

- Overhealing: 56% of the healing, the median over all 75 tanks.
- Inspiration: the uptime over the whole kill, which the logs give per kill only.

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

`1bRyQjNDZHBYMvth`, `1xBNTVHnvh46faLw`, `2pgjtJTbGyckLCZM`, `3pGt6WZx1LaBJrQC`, `6ym3zGcTdh8XZWtC`, `71XzPyvN4VRK3mjG`,
`8DfCPXmQNq9ZrKM4`, `8NKw4Z2yQAP7f9c1`, `8qDnTFcC4wZg2H6x`, `9LcZHkG1MWtz8hqj`, `9YygZGWB2znCQRT3`, `A1xgfadryZtjKk9q`,
`AZrW8Hq2JvdLVxtn`, `AhRDmfZdvYbV91nX`, `AtfqV7Za61phPGLb`, `CNab3cnYKrhgVGm7`, `DGARwk4TgB72aKCx`, `FPg3T8wcLNytzkXA`,
`FqaLQTNc8bnt4kwy`, `FraxMY1mCpjfKwd2`, `HbKWPgV7DMBJ2tqC`, `KDRamfWHxVqvdhbr`, `Kpwvqg6PB1fyGVRj`, `LZCNxFQ3fq29w7H6`,
`MPtxaNjCQZKYAR9r`, `N4y8zVDwTaKBLG21`, `NQKn7RBzPC31tdAc`, `NhgTFVtDyfrvn1Lj`, `P7MLJFarthzjpNB3`, `PLwfybWHKMv4jCQ9`,
`PaXMyLw31bvWdD7x`, `PzNtkCFL6R7aZHv2`, `Q9FhXzZr6Kvq8NVj`, `Qfqh9vPKkRGW8tAx`, `RQ24jL3hAFN7aC9b`, `T1DLn9f2R3zGdj4g`,
`T36tK9axvAmB7rzV`, `TQcVdaCH2wfg83Jp`, `TvrhQj6pbY4MnP9f`, `TyvbrAn6JfFQkXR3`, `V8hfBLJTDZx1ypgq`, `VR8ZCzfjNHtWvMa7`,
`VTh6fKdbpwy9cWHD`, `WGpmdwgQHP3nxvX9`, `WjY3GXNaMLcBDZQw`, `XpFLmGKPC6TAbNg7`, `YJHj6kyPXzVK4QW7`, `ZyRg3L1BqGz2varm`,
`afxZmPA3HpnYcjQX`, `bx3vmFwqD7krKcVX`, `c1tDPnhXywC86dRk`, `cJGvyD23L4YVMFxb`, `cZ8gbRXNztWq7PYF`, `dj4FwR7mzyaHQG2X`,
`f41pPNHtGbaB3WLK`, `gXrWHtbpZLnc91qy`, `gfpKvAYHzkmLTrbd`, `gkR32fvKbNBVL4tp`, `gwQWarq4xtnPBCAD`, `hNWwGP8C3TQLgAqc`,
`hRxKczvm9DB3a48y`, `hv13NQRTyL8x2m7F`, `kPBjFhvRK71X68VG`, `mZF6b1Ld3NCarHKQ`, `mr21RLN86Jv3PgAt`, `qv3DXh7L2gpFCtx9`,
`qzK1ncLwtG8JrCQa`, `qzh1bjCyVQt6pgPc`, `rA1vyV7HWTDjCmb3`, `rC86GWRLcVQNDv4K`, `rcDJ7ptz432nQAZj`, `vfLJcNyr9VTQpXjx`,
`wDzMc9JRTKLyCq78`, `wGqmnfLzR9KvXaYM`, `wPRf6mkndJbQrK9D`, `wQCNGbg6apBnhyq9`, `yaqJ2D3xAgMbNXLH`, `z72gWBkjTNZ3nYpm`,
`zcRMD1Fyw7j3WA8C`.
