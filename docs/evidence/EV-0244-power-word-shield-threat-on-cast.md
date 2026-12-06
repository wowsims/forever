# EV-0244: Power Word: Shield makes threat for its caster on cast

- Claim: Power Word: Shield makes threat for its caster when it is applied, before it absorbs anything. The amount, how
  it splits across enemies, threat from an absorb and Divine Aegis's threat are not measured; the sim uses the Classic
  addon model (half the rank's base absorb, on cast, split across the enemies like a heal's threat, none on an absorb)
  until an in-game test measures them.
- Sources: local combat logs on EU realms, 2026-11-05 to 2026-11-20, with every priest in them:
  1,692 Power Word: Shield casts, 204 of them on a unit other than the caster (197 on another player)
- Game build: 1.60.1.70790 to 1.60.1.71037 by log date (EU: 70840 from 2026-11-06 23:22 UTC, 70862 from 2026-11-07
  04:43 UTC, 70888 from 2026-11-11 02:19 UTC, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC, 71037
  from 2026-11-20 18:23 UTC); the hotfix each player ran is not recorded
- Date: 2026-11-05 to 2026-11-20
- Pull request: #1337

## Method

The logs carry no threat values, so the probe counts aggro switches. Take each Power Word: Shield a priest casts on
another player. Count the mobs that swung at that player in the 5 s before the cast. Leave out any that swung at the
priest in the 10 s before. Count a mob as switched when it swings at the priest within 6 s of the cast. It must swing
before the priest's next action. Run the same count after each direct heal on another player by the priests who also
shield others. Take as idle windows the 3 s after a mob's swing at a player those priests shield or heal. Keep only
windows with no action by the priest from 6 s before the swing to the window's end. Require the priest to act within a
minute of the window.

| Trigger                 | Switched to the priest | Of those with no priest action in the 15 s before |
| ----------------------- | ---------------------- | ------------------------------------------------- |
| Power Word: Shield      | 3 of 83                | 1 of 12                                           |
| Direct heal             | 5 of 381               | 0 of 19                                           |
| Idle window, no trigger | 0 of 5,930             |                                                   |

Three switches after a shield, read by hand. Times are the log's own clock, the player's local time.

| Log                                   | Case                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-11-15 20:24:43.369, 1.60.1.70938 | A priest shields a paladin (Rank 6, 6066, absorbing 464) who holds a level-31 Young Mesa Buzzard. The paladin's only threat on it is Retribution Aura damage, 16 and 15. The priest has no action before it in the log. The buzzard swings at the priest 1.03 s later, before the shield's first absorb at 20:24:47.40, so the cast alone made more than the paladin's 31 threat, and over 40 if the priest stood at range, where taking aggro needs 130% of the holder's threat. |
| 2026-11-09 12:34:40.147, 1.60.1.70862 | A priest shields a shaman (Rank 4, 3747, absorbing 234), 0.33 s after the priest's last action. A Bloodfury Roguefeather on the shaman swings at the priest 1.33 s later; the shield's first absorb lands at 12:34:41.876.                                                                                                                                                                                                                                                        |
| 2026-11-13 21:52:50.941, 1.60.1.70938 | A priest shields a paladin (Rank 3, 600, absorbing 154), 4.03 s after the priest's last action. A Voidwalker Minion on the paladin switches to the priest 0.40 s later; the shield's first absorb lands at 21:52:51.974.                                                                                                                                                                                                                                                          |

Only in the first case does the priest do nothing before the shield. So in the other two, the earlier action may have
made some of the threat. A switch shows the priest's threat passed the holder's. It does not show by how much. The
counts are too few to tell a shield's threat from a heal's. Absorb threat cannot be told apart in these logs, since
every switch above lands before the first absorb.

## The model the sim uses

LibThreatClassic2's Classic priest module
(https://github.com/dfherr/LibThreatClassic2, `ClassModules/Classic/Priest.lua`) gives each Power Word: Shield rank a
flat threat of half its base absorb on cast. The module applies Improved Power Word: Shield and Silent Resolve, and
divides the threat across the enemies in combat. It gives nothing on an absorb. That is an addon's model of Classic, not
a statement by the game.

## The test that would replace this

Shield an idle ally while a tank holds one mob, then two. Read the priest's threat with the game's threat display. Test
two ranks, with and without spell power, with Improved Power Word: Shield and Silent Resolve. Test Divine Aegis from
crit heals on a player at full health.
