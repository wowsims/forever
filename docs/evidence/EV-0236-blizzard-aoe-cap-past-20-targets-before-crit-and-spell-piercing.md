# EV-0236: Blizzard's AoE cap past 20 targets lands before crit and Spell Piercing

- Claim: A Blizzard tick that hits more than 20 targets deals each of them its uncapped damage, spell power included,
  times 20 / targets, and each target then rolls its own crit and Spell Piercing bonus on that amount at the rates of
  an uncapped tick. Frost Nova's hit takes the same cap.
- Sources: two combat logs of a level 60 Frost mage alone, casting Blizzard rank 1 and rank 6 on level 38 to 42 mobs
- Game build: 1.60.1.71139, after hotfix push 114399, relogged
- Date: 2026-11-29 13:34 to 22:46 and 2026-11-30 09:06 to 13:25, the player's local time
- Pull request: #1306

A tick is the hits of one tick spell, 1279949 for rank 6 or 1279976 for rank 1, that fall within 50 ms. The log writes
one tick over up to three adjacent milliseconds. Its targets are its damage lines. Each line states the amount dealt,
the base amount before the crit and the piercing bonus, and the piercing bonus as a negative resisted amount. Every
target of a tick shares one base amount, in all 6,685 ticks.

The 2026-11-30 log holds 2,599 ticks, 2,026 of them on more than 20 targets and the largest on 103. Spell power stayed
at 251, so the uncapped base is known:

- Rank 6: 146 + 0.042 × 251 = 156.54.
- Rank 1: 24.5 + 0.042 × 251 = 35.04.

Each is also known under Frigid Power's 15%, and under Frigid Power with a further 5% seen only while Ice Barrier is up.
The base amount of every tick equals the uncapped base of one of those six states times min(1, 20 / targets), rounded
down. The step falls between 20 and 21 targets: rank 6 deals 189 on 20 and 180 on 21.

The 2026-11-29 log holds 4,086 ticks with no evading target, 3,218 of them on more than 20 targets, 93 at most. Spell
power changed with the gear worn, so the uncapped bases are the base amounts its ticks on 20 targets or fewer show.
Every tick on more than 20 targets fits at least one of them under the same formula. The bases lie close together, so
1,769 of the ticks fit more than one. Leave out the seven ticks with an evading target. No tick in either log has a miss
or a resist, so the logs do not show whether a target the tick misses counts.

The base amount a line states is rounded down. The amount dealt is not. A hit with no crit and no piercing bonus
averages 1.003 times the unrounded capped amount. A crit with no bonus averages 1.999 times it (Frost crits deal double
under Ice Shards). On 93 targets the capped 40.65 lands as:

- 40 or 41.
- 44 or 45 with a 10% bonus.
- 81 or 82 as a crit.
- 97 as a crit with a 20% bonus.

The rates do not move with the cap, in the 138,006 hits of the 2026-11-30 log, where Spell Piercing stayed at 24:

| Targets in the tick | Hits   | Crit  | Piercing bonus of the capped base | Damage of the capped base |
| ------------------- | ------ | ----- | --------------------------------- | ------------------------- |
| 1 to 20             | 4,205  | 8.25% | 4.35%                             | 1.124                     |
| 21 to 40            | 12,921 | 8.05% | 4.49%                             | 1.124                     |
| 41 to 70            | 34,121 | 8.41% | 4.45%                             | 1.131                     |
| 71 and more         | 86,759 | 8.37% | 4.39%                             | 1.129                     |

Frost Nova rank 1 hit more than 20 targets twice, both on 2026-11-29 at 251 spell power. Its uncapped hit is 21 to 24
plus 0.029 × 251, 28.3 to 31.3. On 41 targets the cap leaves 13.8 to 15.3, and the 41 hits show base amounts of 13, 14
and 15. On 26 targets under Frigid Power and the further 5% it leaves 26.3 to 29.1, and the 26 hits show 26, 27 and 28.

No other area spell in the logs hit more than 20 targets: Arcane Explosion reached 11 and Cone of Cold 11.
