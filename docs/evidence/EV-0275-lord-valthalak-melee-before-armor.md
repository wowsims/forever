# EV-0275: Lord Valthalak's melee swings before armor

- Claim: Lord Valthalak's largest normal melee hit on his tank is 3,478 before armor. The logged unmitigated amount of a
  boss swing leaves out armor, Defensive Stance and every other damage taken reduction, and a crit's unmitigated amount
  equals a normal hit's.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), Upper Blackrock Spire runs `1JnjhzYGQHvmXFqP`,
  `1anwZMtBmCv8YczK`, `2LQhtyFrPmnxM4aY`, `3wPZdG9XNy8aWjvr`, `4DPAHqntNC9XKQc1`, `4c9JyDwvGCV1nk3Y`,
  `4dQGN1KHCq9mbTjA` and `63DbQnGw29T4ApY1`. The armor check uses 120 runs of Upper and Lower Blackrock Spire,
  Stratholme and Scholomance from the same window.
- Game build: 1.60.1.71309, after the 2026-12-01 ~22:00 UTC dungeon damage hotfix. The logs are other players'
  public reports, and boss melee is set server-side, so a relog does not apply.
- Date: 2026-12-05 16:13 to 2026-12-06 13:55 UTC (Valthalak runs); 2026-12-05 05:45 to 2026-12-06 14:22 UTC (armor
  check)
- Pull request: #1455

## Method

Take every melee swing (ability 1) Lord Valthalak lands. Read its `unmitigatedAmount`. Count a swing when it lands on
the run's tank and has hit type 1 (a normal hit). Leave out crits, crushes, blocks, glancing blows and avoided swings
for the main numbers.

| Hit type | Swings | Min   | Median | p99   | Max   |
| -------- | ------ | ----- | ------ | ----- | ----- |
| Normal   | 204    | 2,262 | 2,850  | 3,456 | 3,478 |
| Crit     | 18     | 2,477 | 2,893  | 3,387 | 3,474 |
| Crushing | 195    | 2,257 | 2,909  | 3,442 | 3,484 |

## Armor check

For each normal hit on the run's tank with nothing blocked or absorbed, divide the landed amount by the unmitigated
amount. Divide that by `1 - A / (A + 85 x L + 400)`, with `A` the tank's armor from the run's first combatant info and
`L` the boss level from 60 to 63.

| Tank    | Hits  | Tanks | Median armor | Landed / armor alone, L60 to L63 |
| ------- | ----- | ----- | ------------ | -------------------------------- |
| Warrior | 1,433 | 50    | 6,564        | 0.897 to 0.875                   |
| Druid   | 1,774 | 23    | 7,728        | 0.993 to 0.965                   |
| Paladin | 794   | 47    | 6,920        | 0.842 to 0.821                   |

- Warrior: the 0.9 left after armor is Defensive Stance, so the unmitigated amount is taken before the stance.
- Druid: armor alone accounts for Bear Form's landed damage.
- Paladin: about 17% of the reduction is not armor. The unmitigated amount is taken before it too.
- Crit: a crit's unmitigated amount sits in the normal hit's range, so it is taken before the crit multiplier.
