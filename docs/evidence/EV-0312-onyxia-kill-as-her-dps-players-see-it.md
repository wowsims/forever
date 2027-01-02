# EV-0312: Onyxia's kill as her DPS players see it

- Claim: A median Onyxia kill lasts 713 s, with the phases, adds, walk-ins, raid debuffs on the adds, hits and fears on
  DPS players and their pets, and moves below, which the Onyxia DPS presets follow.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 44 Onyxia kills, one per report, listed at the end. They
  are a seeded random pick of 45 kills over 200 s long, one per report. One of the 45 reports was private.
- Game build: 1.60.1.71346 for 25 kills, and 1.60.1.71427 for the 19 after the CDN first lists it in every region,
  2026-12-14 18:41 UTC. Every kill is after hotfix push 114976 (2026-12-10 22:33 to 23:28 UTC). 8 kills start after
  2026-12-15 16:11 UTC, when class tuning push 115073 first shows in logs (EV-0304). Which of them ran it is not
  recorded. The logs are other players' public reports, and boss abilities are set server-side, so a relog does not
  apply.
- Date: 2026-12-11 02:37 to 2026-12-16 02:05 UTC
- Pull request: #719

## Method

Fetch each kill's casts, damage, auras, summons and deaths of every NPC. Fetch the damage and casts of every player and
pet, with the target's resources. Mark the phases from her own events:

- Lift-off: her last melee swing before her first Fireball begincast.
- Landing: her first melee swing or Bellowing Roar begincast after her last Fireball, whichever comes first.
- 65%, 40%, 35% and 20%: the first player hit that reads her health at or below that share.

Give every time as a fraction of its kill. Count a player as a tank when Onyxia or a Lair Guard swings at them 10 times
or more. Count every other player as DPS when their damage is at least 30% of the kill's 75th percentile. Count a DPS as
melee when white swings are 25% or more of their damage events. A hunter is never melee. Credit pets to their owner.

- Adds: take the whelps and Lair Guards that took player damage. Their spawn is their first event and their lifetime
  runs to their death. Put the phase 2 whelps that spawn within 60 s of lift-off into wave 1. Put those that spawn 100
  to 145 s after it into a second group, and the rest into the trickle.
- Deaths: take the lifetimes of the adds that die. In each kill with 6 or more of a whelp group, or 2 Lair Guards, measure
  the group's first and last death from its median spawn.
- Melee targets: count the white swings melee DPS players land in phase 2, in steps of 5 s from the first Lair Guard's
  spawn. Take each player's first swing on a Lair Guard. If the player swung at a whelp in the 6 s before it, read
  whether that whelp still lived.
- Hits: count each ability's hits on DPS players per DPS-minute of the phase. Read the damage before mitigation from
  `unmitigatedAmount`.
- Moves: read each DPS player's position from the x/y their casts carry. Count a step when the position changes by over
  3 yd between casts at most 10 s apart in one phase. Read a displacement across lift-off and landing from the first
  position 20 to 2 s before it to the last 10 to 40 s after it.
- Fear: take each Bellowing Roar fear on a DPS player, from the debuff's gain to its removal. Count a player feared by a
  Roar when the fear starts within 3 s of its begincast.
- Fireball cadence: take her Fireball casts between lift-off and landing.
- Lava Eruption: group its hits on any player within 1 s into one eruption. An eruption that hits no one leaves no
  event, so the count is a floor.
- Pets: take the hunter and warlock pets. Count a pet present at a cast when it deals damage or casts within 10 s
  either side of it. Count the DPS players present by the same rule, to compare the two. Count a Fireball hit within
  3 s of the cast and a Lava Eruption hit in its eruption.
- Walk-in: take the adds of the Adds table, grouped as there. Measure from an add's spawn to the first white swing a
  melee DPS player lands on it, pets left out. The fetch holds damage, not misses, so a first swing that misses counts
  at the next one that lands. Measure the first damage of any ability by a melee DPS player, and by a ranged DPS
  player, the same way.
- Raid debuffs on the adds: take, for each debuff of the Debuffs panel a player casts on a target, the first cast on
  each add. Take Thunder Clap from its damage. A Judgement cast stands for no debuff, as its debuff depends on the seal.
  Check the casts against the debuffs that land on the adds in `JXQypz81ZY3gCq7b` 9, the one kill fetched with every
  aura on the enemies.

## Phases

| Mark        |   p10 | Median |   p90 |
| ----------- | ----: | -----: | ----: |
| Kill length | 546 s |  713 s | 977 s |
| Lift-off    | 0.150 |  0.203 | 0.243 |
| 65% health  | 0.152 |  0.210 | 0.244 |
| 40% health  | 0.538 |  0.627 | 0.683 |
| Landing     | 0.557 |  0.649 | 0.705 |
| 35% health  | 0.633 |  0.700 | 0.755 |
| 20% health  | 0.787 |  0.836 | 0.871 |

- Melee on Onyxia after lift-off: their white swings per 5 s run at 0.87 of the phase 1 rate 15 s after lift-off, 0.35
  at 20 s and 0.07 at 25 s. In the minute before her landing they run at 0.13 to 0.23 of it, and at 0.47 from 10 s
  after it.
- Melee in phase 2: Onyxia takes a median 17% of their damage, the Lair Guards 46% and the whelps 36%. The kills hold
  357 melee players.
- Ranged in phase 2: Onyxia takes a median 65% of their damage, the whelps 13% and the Lair Guards 11%. The kills hold
  828 ranged players.

## Adds

| Add                  | Level |  Health | Armor | Per kill, p10 / median / p90 | Spawn, p10 / median / p90          | Lifetime, p10 / median / p90 | Lifetime, mean |
| -------------------- | ----: | ------: | ----: | ---------------------------: | ---------------------------------- | ---------------------------: | -------------: |
| Whelp 11262, wave 1  |    57 |  34,399 | 3,402 |                 11 / 12 / 12 | lift-off + 16.8 / 23.8 / 31.6 s    |        21.0 / 55.5 / 116.6 s |         63.5 s |
| Whelp 11262, trickle |    57 |  34,399 | 3,402 |              7.3 / 17 / 29.5 | lift-off + 156.0 / 248.2 / 382.4 s |         22.2 / 46.9 / 94.6 s |         55.6 s |
| Whelp 11262, phase 3 |    57 |  34,399 | 3,402 |                  2 / 14 / 35 | landing + 11.7 / 79.9 / 198.4 s    |        28.9 / 51.6 / 108.9 s |         58.7 s |
| Lair Guard 267197    |    61 | 472,079 | 3,622 |                    2 / 2 / 4 | lift-off + 33.2 / 35.5 / 43.2 s    |       62.4 / 111.7 / 179.4 s |        117.8 s |

- Level, health and armor: read from the hits in the first 20 kills.
- Whelp level: 47% of the hits on whelps read level 56, 33,044 health and 3,348 armor.
- Phase 2 whelps between wave 1 and the trickle: a second group of a median 3.5 spawns at lift-off + 112.1 to 139.9 s,
  with a median lifetime of 51.5 s.
- Whelps in phase 1: a median 6 a kill, from 0 to 24.
- Wave 1 deaths: the first whelp dies a median 17.8 s after the wave's spawn and the last after 105.4 s, over 44 kills.
- Lair Guard deaths: the first dies a median 82.1 s after they spawn and the last after 124.4 s, over 40 kills.
- Wave 1 spawns: the whelps of a kill spawn from 6.0 s before to 6.3 s after their median, p10 to p90. The presets spawn
  them at once.
- Presets: each add lives its group's mean lifetime ± a jitter that puts a tenth of the adds below the group's p10. That is
  63.5 ± 53.1 s for wave 1, 55.6 ± 41.8 s for the trickle, 58.7 ± 37.3 s for phase 3 and 117.8 ± 69.2 s for the Lair
  Guards.

## Melee targets

| Seconds from the first Lair Guard's spawn | Onyxia | Whelps | Lair Guards |
| ----------------------------------------- | -----: | -----: | ----------: |
| -5 to 0                                   |     0% |   100% |          0% |
| 0 to 5                                    |     0% |    85% |         15% |
| 5 to 10                                   |     0% |    49% |         51% |
| 10 to 15                                  |     0% |    26% |         74% |
| 20 to 25                                  |     0% |    18% |         82% |
| 50 to 55                                  |     0% |    11% |         88% |
| 90 to 95                                  |     1% |     8% |         91% |
| 120 to 125                                |     2% |    45% |         52% |

- Shares: of the white swings 357 melee players land.
- Switch: 203 players swung at a whelp in the 6 s before their first swing on a Lair Guard. 73% of them left it alive.
- While a Lair Guard lives, the Lair Guards take 78% of the melee players' damage and the whelps 21%.
- Melee preset: a player leaves his target for a Lair Guard once it is in place, and goes back to the whelps when both are
  dead.

## Walk-in

| Add                 | Adds | Swung at by melee | First melee white swing, p10 / median / p90 | First melee damage, median | First ranged damage, median |
| ------------------- | ---: | ----------------: | ------------------------------------------: | -------------------------: | --------------------------: |
| Whelp, wave 1       |  514 |               87% |                          1.7 / 7.3 / 53.7 s |                      4.5 s |                       0.8 s |
| Whelp, second group |  171 |               85% |                         3.8 / 21.1 / 61.1 s |                     13.8 s |                       0.8 s |
| Whelp, trickle      |  784 |               88% |                         1.5 / 11.2 / 50.6 s |                      5.5 s |                       1.7 s |
| Whelp, phase 3      |  690 |               38% |                         4.9 / 19.6 / 52.7 s |                     11.5 s |                       0.7 s |
| Lair Guard          |  108 |               78% |                          1.6 / 6.4 / 31.5 s |                      5.7 s |                       4.9 s |

- Times run from the add's spawn. The swing columns cover the adds a melee DPS player swings at.
- Spawn: an add's first event, which can come after it appears. So a walk-in can run longer than the table reads.
- Presets: each wave is beside Onyxia at its group's median first melee white swing: wave 1 after 7.3 s, the trickle after
  11.2 s, the phase 3 whelps after 19.6 s and the Lair Guards after 6.4 s. A melee player reaches it there from 5 yd,
  and sooner the closer he stands to her: a whelp a fifth of the time sooner from 4.5 yd and half of it from 0 yd. The
  whelps walk in from 10 yd, where ranged players reach them at once, and the Lair Guards from 51 yd at run speed.
- Phase 3 whelps: 62% of them never take a melee white swing. Melee stay on Onyxia, and ranged kill most whelps.
- Melee white swings also follow whom melee choose to hit, so they come later than the first melee damage of any
  ability.

## Raid debuffs on the adds

| Debuff                | Wave 1 | Trickle | Phase 3 | Lair Guard | Lair Guard, first cast p10 / median / p90 |
| --------------------- | -----: | ------: | ------: | ---------: | ----------------------------------------: |
| Sunder Armor          |   9.7% |   25.4% |   11.7% |      72.2% |                        1.5 / 7.4 / 73.5 s |
| Faerie Fire           |   4.7% |   12.5% |    2.5% |      61.1% |                       0.7 / 23.8 / 81.2 s |
| Thunder Clap          |  44.6% |   56.0% |   45.7% |      57.4% |                       1.5 / 12.6 / 71.2 s |
| Hunter's Mark         |   2.5% |    1.3% |    0.6% |      48.1% |                      1.9 / 23.4 / 108.0 s |
| Curse of the Elements |   0.6% |    0.4% |      0% |      24.1% |                       4.6 / 14.5 / 76.9 s |
| Curse of Recklessness |     0% |      0% |      0% |      13.0% |                      13.0 / 54.9 / 93.0 s |
| Expose Armor          |     0% |    0.1% |      0% |       1.9% |                      71.4 / 79.8 / 88.1 s |

- Shares: of the adds in the Walk-in table that get a first cast of the debuff.
- Whelps: Sunder Armor, Faerie Fire, Hunter's Mark and the curses reach few of them. Thunder Clap reaches about half.
  The presets hold the raid's debuffs off every whelp wave.
- Lair Guards: most of them get Sunder Armor, Faerie Fire and Thunder Clap. The presets land the raid's debuffs 7.4 s
  after each spawn, Sunder Armor's median, ± 5.9 s, which reaches back to its p10.
- `JXQypz81ZY3gCq7b` 9, casts against auras: on its 12 wave 1 whelps, both read Sunder Armor on 33.3%, a median 51 s
  after the spawn. Both read Faerie Fire on 8.3% and Thunder Clap on 58.3%.
- `JXQypz81ZY3gCq7b` 9, Demoralizing Shout, which no cast names: it lands on 58% of the wave 1 whelps and 55% of the
  trickle, a median 0.8 s and 3.7 s after the spawn.
- The planner lands every debuff of the Debuffs panel at once, so a wave gets either all of them or none.

## Hits on DPS players

| Ability               | Source        | Phase | Hits per DPS-minute | Damage before mitigation     | Resists                          |
| --------------------- | ------------- | ----: | ------------------: | ---------------------------- | -------------------------------- |
| Fireball 18392        | Onyxia        |     2 |               0.987 | 3,182 to 3,517, median 3,349 | 13% to 24% in full, none in part |
| Deep Breath 1297588   | Onyxia        |     2 |               0.036 | 6,698                        | in part on 61% to 100% of hits   |
| Lava Eruption 1297431 | environment   |     3 |               0.353 | 3,780                        | in part on 84% to 100% of hits   |
| Melee                 | Onyxian Whelp |     2 |               2.929 | 428 to 645, p10 to p90       | none                             |
| Melee                 | Onyxian Whelp |     3 |               1.919 | 428 to 645, p10 to p90       | none                             |

- Resists: the share of a kill's hits, p10 to p90 over the kills.

| Event                               | Count |              p10 / median / p90 |
| ----------------------------------- | ----: | ------------------------------: |
| First Fireball begincast            |    44 | lift-off + 29.2 / 31.2 / 36.4 s |
| First Fireball hit on a player      |    44 |           0.193 / 0.257 / 0.307 |
| Deep Breath begincast               |    59 |           0.293 / 0.446 / 0.592 |
| First Deep Breath of a kill         |    27 |           0.245 / 0.397 / 0.538 |
| First Lava Eruption hit on a player |    44 |           0.560 / 0.652 / 0.708 |
| First Lava Eruption hit on each DPS |   739 |           0.617 / 0.717 / 0.902 |

- Fireball cadence: she casts a median 12.92 Fireballs a phase 2 minute, p10 11.40 and p90 13.75, and 67 a kill. The
  gap between two casts has a median of 3.01 s. Its mean in a kill has a median of 4.06 s over the kills.
- Fireball: a cast hits 7.6% of the DPS players, 6,269 hits over 82,388 casts times DPS players.
- Deep Breath: 27 of 44 kills hold one, from 0 to 5 a kill. It hits a median 6.7% of the DPS players. At 0.036 hits
  per DPS-minute over a 5.3 minute phase 2 (lift-off 0.203 to landing 0.649 of 713 s), a kill's DPS player takes 0.19
  hits, so the presets' one Deep Breath hits 19.1% of them.
- Lava Eruption: a median 2.65 eruptions a phase 3 minute hit a player, p10 2.16 and p90 3.20. At 0.353 hits per
  DPS-minute, an eruption hits 13.3% of the DPS players.
- Bellowing Roar: its median gap is 19.5 s, and it fears a median 53.6% of the DPS players. A fear lasts 2.99 s on
  average, with a median of 3.92 s. A phase 3 minute holds a median 2.59 Roars, p10 2.11 and p90 3.11.
- Presets: each Fireball, Deep Breath and Lava Eruption hits a DPS player at its share above. A Fireball comes every
  4.06 s from the first hit on a player to landing, and a Lava Eruption every 22.6 s from the first hit on a player. A
  Bellowing Roar comes at landing and every 23.2 s after, 2.59 a minute, and fears 53.6% of them for 2.99 s.

## Pets

| Cast                  | Pets present | Pets hit or feared | Share | DPS present | DPS hit or feared | Share |
| --------------------- | -----------: | -----------------: | ----: | ----------: | ----------------: | ----: |
| Bellowing Roar, fear  |          954 |                442 | 46.3% |      10,284 |             7,407 | 72.0% |
| Fireball 18392        |        6,503 |                241 |  3.7% |      73,114 |             6,252 |  8.6% |
| Lava Eruption 1297431 |          964 |                  0 |    0% |      10,326 |             1,595 | 15.4% |

- Counts: a pet or a player once for each cast it is present at.
- Bellowing Roar: it fears 408 of 834 hunter pets present, 48.9%, and 34 of 120 warlock pets, 28.3%. A pet's fear
  lasts 3.67 s on average, with a median of 4.00 s, over 443 fears.
- Lava Eruption: no pet takes a hit in the 44 kills.
- Present players: they are feared more often than the 53.6% of all DPS players above, as a dead or idle player is
  not present.
- Presets: pets roll the DPS players' shares and take their fear.

## Moves

| DPS    | Phase | Step, median | Steps per minute, median | Displacement across lift-off | Displacement across landing |
| ------ | ----: | -----------: | -----------------------: | ---------------------------: | --------------------------: |
| Ranged |     1 |       7.4 yd |                      2.5 |                      37.6 yd |                     39.7 yd |
| Ranged |     2 |       7.7 yd |                      6.4 |                              |                             |
| Ranged |     3 |       7.4 yd |                      3.5 |                              |                             |
| Melee  |     1 |       5.5 yd |                      3.0 |                      59.1 yd |                     46.1 yd |
| Melee  |     2 |       5.8 yd |                      8.6 |                              |                             |
| Melee  |     3 |       6.2 yd |                      5.9 |                              |                             |

- Deep Breath: a DPS player's position changes a median 19.8 yd across it.
- Both presets use the ranged moves for every player, half of each step or displacement out and half back.

## Not measured

- The adds' execute proportions and the share of their killing blows a player lands. The presets take the Dynamic Adds
  preset's 0.2, 0.35 and 0.2.
- The Lair Guard's creature type. The game files tables the database holds name no creature types.
- How the time a ranged DPS spends on adds falls across phase 2. The ranged preset's two downtimes give the adds about
  the share the damage table above reads.
- The debuffs that land on the adds, outside `JXQypz81ZY3gCq7b` 9. The fetch of the other kills holds no aura a player
  puts on an enemy, so the casts stand for them.
- The Deep Breath time of 0.422 in both presets. It sits between the first Deep Breath's median and the median of all 59.

## Reports

`2FfdVZj3hXbnckKP` 3, `4qAXcgNHkVvQTJFf` 1, `6CP1mgBF4zaAwYrX` 39, `6TAnWYtKNFBwxq2k` 4, `7XpVrN1vbqn4CdaF` 1,
`8DjWJXZVcNQGhTbr` 1, `AdhtpFn4c6MZHrw2` 9, `C7XLwGx6nfqBaH2y` 6, `DCpLXtjwdqFMrnNW` 1, `DwPB92MtLxyf4VCJ` 4,
`FA1TYmDVnXvdkB7j` 1, `Fanj7zcvDVhLdrg3` 2, `FknR46h1txAcyTam` 15, `JXQypz81ZY3gCq7b` 9, `Kf4HRkYL7Pya2zCt` 1,
`LcT9yjtWCzGkwQ7v` 3, `LtFV7H6d1nKhJWpD` 5, `N1gtWjKz4fVQARMm` 3, `NzrdJgbV2X6LcRY1` 3, `PC82z7DvQJrdVgHL` 7,
`QTc9npk8w3HmbtXj` 7, `QYz1g9D87FjKtZNJ` 11, `RWcf2yAgm6K1d9Vr` 4, `RdbX4x3DctP1vV6n` 1, `TkWHApGvtbJhzVm6` 1,
`a871fQ4hXygPHqCk` 36, `cRJ3Vm9yqfpYwjkM` 6, `faHTANYD1Cyn4PmL` 1, `fdbMwrVN4F3QDWpv` 3, `h9mQTf6y3JNDtcnP` 2,
`hRxKczvm9DB3a48y` 102, `hVYjZgTnLJHkC7rG` 1, `hpmKnx2DgM6bkdG7` 7, `mK3WZ2VGQv94wTnq` 3, `nMxG1cCHFZA3mqwN` 4,
`nj4NbTfyzVtDPFmX` 3, `nr3GvTyRfHxb96zN` 1, `pgLtYcxbMhwGnR26` 8, `rCHzymkaxVvdjJT2` 7, `thaYybPBLXpfZGxF` 5,
`xyKPk1mfTCpB9cHG` 5, `yazDxA3grQR7qkdP` 5, `zVJc9NFPhYdC6BHT` 3, `znYd3vLatQpHFW1B` 5. Each code is followed by its
fight id.
