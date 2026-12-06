# EV-0068: Hunter shot attack power shares, the normalised shot bonus and Volley's waves at levels 34 and 36

- Claim: Multi-Shot and Aimed Shot hit 9 harder than the rows state, Arcane Shot takes 10.5% of ranged attack power, each Serpent Sting tick 5%, Explosive Trap's initial hit 10% with no share on its ticks, and Volley's waves land a tick apart from the cast.
- Sources: two combat logs of a Beast Mastery hunter at levels 34 and 36 (Redridge on 2026-11-07, Uldaman on 2026-11-08)
- Game build: not recorded
- Date: 2026-11-07 and 2026-11-08
- Pull request: #909; the Volley reading is in its commit 47a1687366
- Later count: Arcane Shot, §Count of the 2026-11-18 to 2026-12-04 reports

The game files state no attack power share on these rows and no bonus on the normalised shots. The shares below are the
ones that fit the logs.

- Multi-Shot and Aimed Shot take 9 a hit on top of the rows' normalised weapon damage, across the whole weapon roll.
  The 9 was measured against Auto Shot on the same 2.8 speed bow with Jagged Arrows, which hits for its own damage.
  The 9 was read at levels 34 and 36. There a flat bonus and one that grows with ranged attack power predict the same
  hits, so the logs cannot tell them apart. Sniper Shot, the third normalised shot, was not in the logs and takes none.
- Arcane Shot takes 10.5% of ranged attack power.
    - Count: §Count of the 2026-11-18 to 2026-12-04 reports
- Each Serpent Sting tick takes 5% of ranged attack power, read at each tick. Spell power adds nothing.
- Explosive Trap's initial hit takes 10% of ranged attack power. Its ticks take no ranged attack power and roll no hit:
  none of 1451 ticks missed.

The hunter pet's Immolation Trap share is not measured. The site that gives it keeps a TODO.

Volley's waves land a tick of the cast row's periodic dummy apart, from the cast. The spacing is 0.980 s at Wind
Blessed's 2% cast speed, and Quick Shots and Rapid Fire left it alone. The pull request and its commits do not record
that the missile's flight delays the channel's aura but not the waves. That part has no count.

## Count of the 2026-11-18 to 2026-12-04 reports

- Sources: Warcraft Logs reports of four level-60 hunters, every fight, listed in the table below; w6VaFNdTMLqpPQmv runs across the hotfix and counts on both sides
- Game build: 1.60.1.71139 with the 2026-12-04 hotfix (pushes 114529, 114553 and 114597, in game from about 18:50 UTC) for the hits after it; the hits before it ran on the game as it was from 2026-11-18 until that hotfix
- Date: 2026-11-18 to 2026-12-04
- Pull request: #1422

Each hunter wears the same main hand and ranged weapon and has the same talents before and after the hotfix, and none
has Lone Wolf. Take ranged attack power as the logged attack power less 14 x the main hand's dps. Divide each normal hit
after the hotfix by a median. Take the median of the same hunter's hits before the hotfix within 40 ranged attack power.
Read a hit before overkill. Leave out a hit in any of these cases:

- Part of it was resisted.
- The hunter's own Hunter's Mark is on the target.
- The shot was cast under Rapid Killing.

The hotfix lowers Arcane Shot's damage in the game files from 280 to 196. A share cut by the same 30%, to 10.5%, makes
every hit 196/280 = 0.700 of the one before at any ranged attack power. A share left at 15% gives a different ratio.
At the median 1,325 ranged attack power it is (196 + 0.15 x 1325) / (280 + 0.15 x 1325) = 0.825.

| Reports after the hotfix           | Reports before it                                                                                                                              | Improved Arcane Shot | Hits after | After over before |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | -------------------: | ---------: | ----------------: |
| w6VaFNdTMLqpPQmv, rBAmTfdb96yqRx4t | w6VaFNdTMLqpPQmv, LTRgxcVHnFGz7kM3                                                                                                             |                    5 |        264 |             0.699 |
| hdxY37VAjLpbJ9gP                   | 2jL7TrZMxAR3khbt, 6fxJHmdyR8DTLhBt, 6xygv7QnbRjLXGVf, MazXZJYPrAkG7vWm, V8WGckYjRq6z74MD                                                       |                    0 |         97 |             0.690 |
| 6MXwHNKCWdfjcyGY, ZvtYwNDK9Ffr1Bc8 | 4Awa6yNkzGqMYdZJ, 6fxJHmdyR8DTLhBt, FG3XhVnPwZrtv9Ha, MRL1r2GTfvht3z4b, RMNaKxZDTdy6WqnH, c9x26dwJ3RMazWbn, mwrDFNLdhgJxAvct                   |                    0 |         63 |             0.694 |
| c7F6tzRYvKAVjwGk                   | 13WH2NcCdqJD7L6X, BPZh2fYQ7NXtzjKR, Fhdty4J8jrDV7cbn, YKqp6cRhg9zAfPJ8, d7xrp3LnhRQAb4Jq, jDfKLTzaWywBAZMk, qHy9VNBJX3ajgDnv, zXHqKnhPtVAWb7rM |                    0 |         12 |             0.677 |

The four read 0.677 to 0.699, median 0.692, which puts the share at 0.096 to 0.105 at each hunter's ranged attack
power. The hunter with 5 points in Improved Arcane Shot reads like the three with none: in the game files the talent
only shortens the cooldown.
