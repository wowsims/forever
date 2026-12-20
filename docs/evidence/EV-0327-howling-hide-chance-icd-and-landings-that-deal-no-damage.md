# EV-0327: Howling Hide's chance, its ICD and the landings that deal no damage

- Claim: Howling Hide's trigger 1330916 rolls 10% on each landed hit of the wearer with a 20 s ICD, and a landing that
  deals no damage rolls it too, as one on a Swine target rolls Swine Fists' 1293783 at its full chance, while it rolls
  no Cursed Murloc Eye 1292674 (EV-0226), though all three share one proc mask.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the wearer streams on disk. Howling Hide: every stream
  of a wearer of 284262, 40 runs in 40 reports (17 warriors, 17 shamans, 6 druids). The 34 paladin runs and the 1 rogue
  run of the Hide have no stream and are not counted. The chance and ICD count leaves out the 6 druid runs. Swine
  Fists: 169 runs of wearers of 10760, 95 from the streams on disk and 74 fetched for this count. The 81 runs in 81
  reports that fight a Swine target count (29 druids, 23 rogues, 13 shamans, 10 hunters, 3 paladins, 3 warriors). The
  report codes are in the scripts' inputs and are not listed here.
- Game build: by report start, Howling Hide 1.60.1.71139 in 8 reports, 71309 in 8, 71346 in 17, 71427 in 4 and 71542
  in 3. Swine Fists 1.60.1.70938 in 16 reports, 70959 in 13, 71037 in 13, 71037 or 71091 in 2 (between the US and the
  EU dates), 71139 in 27, 71309 in 7, 71427 in 2 and 71542 in 1. The reports are other players', so the hotfix each
  player ran is not recorded.
- Date: Howling Hide 2026-12-01 to 2026-12-19, Swine Fists 2026-11-13 to 2026-12-18
- Pull request: #1736

In the game files 1330916 states ProcChance 10, a proc category recovery of 20,000 ms and the ProcTypeMask 0x11154. The
mask holds the melee swing, melee ability, ranged attack, ranged ability, harmful ability and harmful spell bits.
Swine Fists' 1293783 and Cursed Murloc Eye's 1292674 carry the same mask at ProcChance 100, with no ICD.

## Method

Take a proc of the Hide as an apply, a refresh or a failed damage event of Howler's Cry 1315767. Join its events within
50 ms on one target. Count the Hide as worn when the last combatantinfo in the stream before the event lists it. Leave
out every event on Onyxia. Her actor ids come from the report metadata.

For the ICD, take the gaps between a wearer's consecutive procs.

For the chance, count lone white swings. A lone white swing is one landed white swing with no other rolling event of the
wearer within 50 ms, outside the ICD. Take the interval from draws that resample the wearers.

For the landings that deal no damage:

1. Take the Hide's delay from lone landed white swings with no other own event on an enemy within 1,000 ms. Use the
   delays as the credit window: from 10 ms before the landing to 100 ms after it.
2. Count as one unit the landing events of one ability within 50 ms, with the ability's own cast and rage event.
3. Count a unit only when all of these hold:
    - No Hide proc fell in the 20 s before it.
    - The Hide is worn.
    - No other own event on an enemy falls within 150 ms either side of it. Self buffs, rage and heals may.
4. Count a unit as a proc when a Hide proc lands on one of its targets inside the credit window.
5. Count the strict units apart: no other own event of any kind within 500 ms either side.
6. For the background rate, take moments on a 250 ms grid with no own event on an enemy within 500 ms, outside the ICD,
   with the Hide worn. Count the procs inside the credit window of each moment.
7. Split every count by event time at the hotfix of 2026-12-08 21:00 UTC.

Give a share the Wilson 95% interval, unless a row says otherwise.

## Chance and ICD

| Lone white swings, outside the ICD                   | Procs / swings | Share [95%, wearers resampled] | Wearers |
| ---------------------------------------------------- | -------------: | -----------------------------: | ------: |
| All                                                  |    613 / 8,259 |                7.4% [6.0, 8.8] |      33 |
| Dungeons                                             |    173 / 2,011 |               8.6% [6.9, 10.2] |      16 |
| Raids, Onyxia left out                               |    431 / 5,415 |                8.0% [6.1, 9.7] |      17 |
| Onyxia                                               |        9 / 833 |                1.1% [0.7, 2.0] |       6 |
| The first 10 s after the ICD, Onyxia left out        |    260 / 2,847 |               9.1% [7.8, 10.3] |      31 |
| Stretches whose combatantinfo does not list the Hide |        0 / 694 |                             0% |       2 |

- ICD: 1,608 of the 1,651 gaps between a wearer's consecutive procs are 20 s or more. The 2 s bin from 20 to 22 s holds
  218 gaps, and each 2 s bin under 20 s holds 2 to 6.
- The 43 gaps under 20 s (2.6%, the shortest 0.36 s) sit in 7 reports, mostly a second apply on the same target. They
  are not explained.
- Chance: right after the ICD, the wearer is known to be able to proc, and lone white swings read 9.1% [7.8, 10.3].
- Over all stretches the share falls with the time since the last proc. Stretches where nothing can proc (the Hide
  swapped out, Onyxia) pile up in the long gaps.
- Onyxia takes the debuff about 1% of the time. The cause is not settled.

## Landings that deal no damage

The background rate is 9 of 427,276 moments, 0.002%. Of the 9, 3 come 18 to 32 ms after a druid's Hurricane cast,
which deals no damage. Every proc credited to a lone landing logs 0 to 40 ms after it, mostly 14 to 37 ms, as the
white swing's procs do.

| Landing                                | After the hotfix          | Before | Wearers with a proc / with a landing | Strict units, after |
| -------------------------------------- | ------------------------- | ------ | ------------------------------------ | ------------------- |
| Sunder Armor, apply or stack           | 9/124, 7.3% [3.9, 13.2]   | 2/19   | 6 / 9                                | 2/42                |
| Sunder Armor, refresh at 5 stacks      | 0/46, 0% [0, 7.7]         | 0/4    | 0 / 5                                | –                   |
| Charge, the Charge Stun landing        | 16/133, 12.0% [7.5, 18.6] | 2/12   | 8 / 11                               | 5/73                |
| Charge Stun logged as immune           | 6/43, 14.0%               | –      | 4                                    | –                   |
| Taunt                                  | 3/18, 16.7% [5.8, 39.2]   | 1/12   | 2 / 4                                | 0/5                 |
| Demoralizing Shout                     | 4/21, 19.0% [7.7, 40.0]   | 1/9    | 4 / 9                                | 0/6                 |
| Rend, the landing                      | 11/103, 10.7% [6.1, 18.1] | –      | 5 / 9                                | 2/36                |
| Rip, the landing                       | 2/58, 3.4% [1.0, 11.7]    | 2/7    | 2 / 5                                | –                   |
| Faerie Fire                            | 2/37, 5.4% [1.5, 17.7]    | 9/80   | 5 / 6                                | 2/13                |
| Hurricane, the cast, on any enemy      | 5/10                      | 6/13   | 2 runs / 2 runs                      | –                   |
| War Stomp                              | 3/8                       | 2/11   | 4 / 6                                | 1/3                 |
| Blackhand's Breadth, the on-use        | 7/41, 17.1% [8.5, 31.3]   | 1/8    | 4 / 13                               | 4/16                |
| Growl                                  | –                         | 2/11   | 1 / 1                                | –                   |
| Every kind but Sunder Armor, pooled    | 52/492, 10.6% [8.2, 13.6] | –      | 16                                   | 15/158              |
| Sunder Armor, pooled                   | 9/170, 5.3% [2.8, 9.8]    | –      | 4                                    | –                   |
| Sunder Armor dodged, parried or missed | 0/27                      | 0/7    | –                                    | –                   |
| Faerie Fire missed or immune           | –                         | 0/5    | –                                    | –                   |
| Taunt and Demoralizing Shout missed    | 0/6                       | –      | –                                    | –                   |

- Pooled rows: each takes every kind after the hotfix except Sunder Armor. Refreshes count, and so do the kinds with
  one to four landings. Hurricane is left out, because it counts on any enemy.
- Every row with procs above stands far beyond the background rate.
- Charge Stun logged as immune still procs the Hide. So Charge itself rolls it, whether or not the stun takes.
- Taunt and Demoralizing Shout: their procs come from 2 and 4 wearers, and no strict unit procs.
- Hurricane: the cast lands on each enemy in its area, so it counts on any enemy.
- Failed landings: no proc is seen, but the counts are too few to rule one out. At 7%, Sunder's 0 of 34 has p ≈ 0.08.
- Sunder Armor's refresh at 5 stacks: 0/46. The lone white swings in the same stretches read 0/21, so the stretch
  cannot be told from the Sunder. Whether a refresh rolls the Hide is open.
- Caster damage-over-time, curse and channel landings (Shadow Word: Pain, Corruption, the curses, Siphon Life,
  Mind Flay, Arcane Missiles) roll both items in the sim. No mage, priest or warlock wearer of either item is in the
  logs. The nearest support is the druid's Insect Swarm (Swine Fists 6/6), Faerie Fire and Hurricane.
- Concussion Blow (0/2 and 0/2), Disarm (0/2), Purge (0/4 and 0/2), Bash (0/1), Feral Charge (0/3), Demoralizing
  Roar (0/1 and 1/6), Challenging Shout (1/1) and Intimidating Shout (1/1) have too few units to read.
- Intercept Stun, Hamstring, Mocking Blow, Thunder Clap, Pummel, Shield Bash and Earth Shock deal damage on every
  landed event, so they are no landings that deal no damage.
- No rate is claimed for the landings. The first lone white swing on the same target after a landing that did not proc
  reads 11.6% after Sunder Armor and 20.0% [13.0, 29.4] after Charge. So the baseline moves with the context.
- 9 landing procs log 0 to 1 ms after the landing: 5 Sunder Armor, 3 Faerie Fire and 1 Charge, from 5 wearers. Lone
  white swings never read under 17 ms. Whether the cast or the log order explains them is open.

### Taunt and Growl

A landed taunt rolls no proc in the sim (`sim/druid/growl.go`). The measurement nearest that rule is EV-0195, where
Taunt is the control for other items. On the Hide, over both periods, Taunt reads 4/30 from 2 wearers and Growl 2/11
from 1 wearer. Each proc logs 10 to 23 ms after the landing. Whether the rule holds for the Hide is open: the evidence
comes from 3 players.

## Swine Fists

Swine Fists fires on Swine alone, and on most landed hits there (EV-0322). It logs 17 to 45 ms after the hit. So a
landing that rolls it shows a proc of its own.

1. Take as Swine targets the NPC ids where 50% or more of the wearers' landed damaging hits proc, at 3 hits or more.
2. Take the delay from lone landed white swings on Swine, with no other own event on an enemy within 1,000 ms. Use the
   delays as the credit window: from 10 ms before the landing to 100 ms after it.
3. Count as one unit one ability's own events on one Swine target within 50 ms. These are its cast, when the cast names
   that target, and its damage and debuff events.
4. Count a unit as a landing that deals no damage when it holds an apply, stack, refresh, interrupt or dispel, and no
   damage event.
5. Count these as rolling events:
    - landed white swings, Auto Shots and wand shots
    - Blade Flurry's hits
    - every cast that names an enemy
    - every event of an ability the wearer casts
6. Do not count the events of ids the wearer never casts as rolling events: poisons, weapon and item procs, child spells.
7. Judge a unit only when no rolling event lands on its target in the 110 ms before it. The next one must come 20 ms or
   more after it.
8. Count a judged unit as a proc when a Swine Fists proc lands on its target inside the credit window. End the window
   20 ms after the next rolling event if that comes first.
9. Leave out a unit when the wearer logs a landed damage event above 0, of any id, on that target within 50 ms either
   side. This leaves out Lacerate, whose hit logs under the landing's own id.
10. Count the item as worn when the last combatantinfo in the stream before the event lists it, or when no
    combatantinfo comes before the event.
11. For the background rate, take moments on a 250 ms grid on the Swine targets the wearer fights. Take only moments
    with no rolling event on the target within 500 ms.
12. Split every count by event time at the hotfix of 2026-12-08 21:00 UTC.

Give a share the Wilson 95% interval. Count the wearers beside it. They are not resampled.

| Landing that deals no damage, on Swine                                                           | Procs / landings |        Share [95%] | Wearers with a proc / with a landing |
| ------------------------------------------------------------------------------------------------ | ---------------: | -----------------: | -----------------------------------: |
| Warrior: Demoralizing Shout, Sunder Armor, Rend, War Stomp, Taunt, Concussion Blow, Thunder Clap |          281/281 |   100% [98.7, 100] |                                3 / 3 |
| Rogue: Cheap Shot, Garrote, Kidney Shot, Rupture, Kick, Hemorrhage, Expose Armor, Mystic Touch   |          286/294 | 97.3% [94.7, 98.6] |                              19 / 19 |
| Of those: Cheap Shot, Garrote, Kidney Shot, Rupture                                              |          277/285 | 97.2% [94.6, 98.6] |                              18 / 18 |
| Hunter: Serpent Sting, Concussive Shot                                                           |          207/207 |   100% [98.2, 100] |                                9 / 9 |
| Druid: Demoralizing Roar, per target                                                             |      1,405/1,433 | 98.0% [97.2, 98.6] |                              16 / 16 |
| Druid: Faerie Fire, Faerie Fire (Feral) included                                                 |          325/341 | 95.3% [92.5, 97.1] |                              26 / 26 |
| Druid: Growl                                                                                     |          167/167 |   100% [97.8, 100] |                              16 / 16 |
| Druid: Rip, Bash, War Stomp, Challenging Roar, Insect Swarm, Pounce, Rake                        |          244/244 |   100% [98.4, 100] |                              21 / 21 |
| Shaman: War Stomp, Stormstrike                                                                   |            33/34 | 97.1% [85.1, 99.5] |                                5 / 5 |
| Paladin: Hammer of Justice                                                                       |            10/10 |   100% [72.2, 100] |                                1 / 1 |
| Finishing moves: Kidney Shot, Rupture, Expose Armor, Rip                                         |          133/133 |   100% [97.2, 100] |                              19 / 19 |
| Every landing above                                                                              |      2,958/3,011 | 98.2% [97.7, 98.7] |                              65 / 65 |
| Sap                                                                                              |              0/6 |       0% [0, 39.0] |                                0 / 4 |
| Distract                                                                                         |             0/30 |       0% [0, 11.4] |                                0 / 5 |
| Hunter's Mark                                                                                    |             0/79 |        0% [0, 4.6] |                                0 / 8 |
| Avoided: a miss, dodge, parry, immune or resist of an ability                                    |            8/993 |               0.8% |                               4 / 63 |
| Avoided white swings and Auto Shots                                                              |         17/3,289 |               0.5% |                              12 / 74 |

- Swine targets: step 1 picks 41 NPC ids, the quilboars and boars of Razorfen Kraul and Razorfen Downs, Bonesnout the
  Unbroken, Aggem Thorncurse, Roogug and Ragglesnout.
- Delay: 452 of 520 lone white swings on Swine proc, 17 to 45 ms after the swing (2nd to 98th percentile).
- Background rate: 62 of 1,956,062 grid moments carry a proc.
- Every kind of landing that deals no damage rolls the item at its full chance: debuffs, stuns, taunts, interrupts and
  bleed landings. DefenseType, finishing moves, class and druid form make no difference.
- Thunder Clap, Hemorrhage and Rake: their 6 units log a damage event of 0 beside the debuff. Mystic Touch's 1 unit
  logs only a debuff. They count with their class.
- Damaging hits read 83 to 99% per ability. The landings that deal no damage read at that rate or above it.
- Druid forms: Faerie Fire reads 83/83 in Bear Form, 96/102 in Cat Form and 66/74 in Dire Bear Form.
- Sap and Hunter's Mark: both carry Suppress Caster Procs (Attributes[3] 0x10000) and roll nothing.
- Distract: it rolls nothing, though it carries no Suppress Caster Procs. The cause is not settled.
- Rogues: a prediction from the rogues' white chance over every target does not fit this item. Its proc lands only on
  Swine, so count Swine targets alone.
- Hotfix: after the hotfix of 2026-12-08 21:00 UTC, only 3 druid wearers fight Swine. Their judged landings, before
  step 9, read Demoralizing Roar 35/35, Faerie Fire 18/24, Growl 5/5 and War Stomp 6/6. Every other landing comes
  from before it.
- Swine Fists' proc fields equal Murloc Eye's: the mask, ProcChance 100, no ICD and Attr0 0x401c0. Murloc Eye answers
  none of these landings (EV-0226). So none of the proc fields compared tells the two apart.

### Casts that land nothing on the target

Count a cast as one unit when the cast event names a Swine target and no event of its ability lands on that target
within 50 ms. Judge it and count its proc as for a landing.

| Cast                        | Procs / casts | Wearers |
| --------------------------- | ------------: | ------: |
| Slice and Dice, a self buff |       445/455 |      20 |
| Pick Pocket                 |       136/138 |       8 |
| Feint                       |         14/14 |       5 |
| Skinning                    |         0/278 |       – |

- Slice and Dice, Pick Pocket and Feint: each cast rolls the item on the target its cast event names, though nothing
  lands there.
- The sim: these casts reach no proc trigger, so it does not model their rolls.
