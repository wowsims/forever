# EV-0306: Hits that extend a dot

- Claim: every Fire Nova hit of a Totem of Elders 278963 wearer extends the Flame Shock on its target, and every Wrath
  crit of an Idol of the Wild Court 278460 wearer the Insect Swarm, by 1 s, or by 3 s on the creatures that take the
  bonus. A hit leaves Flame Shock at most 12 s, also when more was left, and Insect Swarm at most 14 s. A dot that ends
  between two ticks deals a whole tick at its end.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3003), the boss fights of 6 wearers of the totem
  and 4 of the idol, listed under §Reports
- Game build: 1.60.1.71346, and 1.60.1.71427, which every region listed from 2026-12-14 18:41 UTC. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-15
- Pull request: #PRNUM

The game files state the time in each equip spell, 1308939 for the totem and 1307400 for the idol: a dummy effect of
1000 ms and one of 2000 ms for Beasts, with a proc chance of 100 and no cooldown or charges. They do not state whether
a second hit extends the dot again, a cap, or what becomes of an end between two ticks.

## Method

- Take the wearers from the gear in the ranked parses, and the fights with the relic on from each fight's
  `CombatantInfo`. The same players' fights with another relic listed there are the control.
- Start an application one tick length before its first tick.
- Read its end off its last tick. Keep the application in either of these cases:
    - The last tick came early after the one before it.
    - No tick followed it, the dot was not recast for longer than a tick, and the player hit the target later.
- Count the Fire Nova hits with damage, and the Wrath crits, on the same target before that end.
- Compute the end each rule gives and compare it with the one read. They agree within 0.1 s.

Every shaman counted has Call of Flame, so their Flame Shock lasts 21 s. Every druid's Insect Swarm lasts 14 s with the
idol on.

## Every hit extends

Applications with the relic on and at least one hit, by the number of hits. "First hit only" lets one hit extend each
application. Both rules have the cap.

| Dot          | Hits on it | Applications | Every hit extends | First hit only |
| ------------ | ---------: | -----------: | ----------------: | -------------: |
| Flame Shock  |          1 |           80 |                79 |             79 |
| Flame Shock  |          2 |          117 |               117 |              0 |
| Flame Shock  |          3 |           11 |                11 |              0 |
| Insect Swarm |          1 |          113 |               113 |            113 |
| Insect Swarm |          2 |           13 |                13 |              0 |
| Insect Swarm |     3 or 4 |            6 |                 6 |              0 |

- All 147 applications with more than one hit end where every hit extends them, and none where only the first does.
- The one that fits neither is a Flame Shock on Kathris that ended at 9 s.
- One Insect Swarm on Nythus took crits at 3.27, 6.73, 11.31 and 12.53 s and ended at 18.00 s, 4 s late. One Flame Shock
  on Kathris took hits at 8.57, 14.56 and 21.04 s and ended at 22.59 s.
- Control, with hits on the dot: 100 of 101 Flame Shocks without the totem still end at 21 s, and 78 of 79 Insect Swarms
  without the idol at 16 s, the length the Swarming Idol worn instead gives them.

## The cap

- Flame Shock: the first hit moves the end to 12 s after it, less than the 21 s the cast gave. A hit at 1.5 s ends the
  dot at 13.5 s. Of 208 applications, 207 fit the cap, and 29 fit the same rule without one. 12 s is the spell's own
  duration, without the 9 s from Call of Flame.
- Insect Swarm: only five applications took a crit early enough to reach the cap, within 0.31 s of the cast, and all five
  fit 14 s. The three with no later crit end 14.0 s after it, so a crit at 0.18 s ends the dot at 14.21 s. 14 s is its full
  duration, 2 s of it from Nature's Splendor.
- Why one cap leaves a talent's time out and the other does not is not known.

## The bonus time

- Chillhowl, Broodweaver Arrax, Khalith the Dreadspinner and Stormwraith take 3 s a hit. Insect Swarm ends at 17 s after
  one crit on the first three.
- Every other target takes 1 s.

## The last tick

- 319 applications with the relic on end between two ticks. Each deals a tick at that end.
- Its damage before armor, resistance and crits equals the tick's before it in 300 of the 319, and is 0.94 to 1.10 times
  it in the rest, for gaps from 0.01 to 2.92 s. The tick is whole, not a share for the time.

## Reports

With the relic on, by report and fight:

- Totem of Elders: `BHNcrqptGhMR7jvF` 35, 38, 39, 40; `L3HY2c4bzBtWpjVv` 52, 53, 58, 66, 68, 77, 81 to 85;
  `xdmrpbHB4LzC8Fch` 6, 7, 8, 12, 13, 18, 19, 25, 30 to 36, 38, 39, 40, 42 to 47; `ntdvpMTjxh7gYCmN` 46, 47;
  `KFn9jGJDp3dkPrVA` 64, 65, 68, 74 to 79; `3pjWqfFX6YmnPAK2` 46, 48, 59, 68, 69, 73, 74
- Idol of the Wild Court: `TD36tLXW2JrBNCFa` 1 to 7; `Tn89FAXmRyK4Htfb` 40 to 47; `fGqdFPD2AbYvrKxg` 30, 31, 32, 34;
  `9NTgQhqbf7JtGpWL` 15, 16, 18, 20, 22 to 27, 33, 47, 57, 59, 60, 64, 66, 71

The control is the other boss fights of these reports with the player's gear listed, 47 for the totem and 40 for the idol.
