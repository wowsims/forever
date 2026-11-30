# EV-0236: Blizzard's AoE cap past 20 targets lands before crit and Spell Piercing

- Claim: A Blizzard tick that hits more than 20 targets deals each of them its uncapped damage, spell power included,
  times 20 / targets, rounded down, and each target then rolls its own crit and Spell Piercing bonus on that amount at
  the rates of an uncapped tick.
- Sources: two combat logs of a level 60 Frost mage alone, casting Blizzard rank 1 and rank 6 on level 38 to 42 mobs
- Game build: 1.60.1.71139, after hotfix push 114399, relogged
- Date: 2026-11-29 13:34 to 22:46 and 2026-11-30 09:06 to 13:25, the player's local time
- Pull request: #PRNUM

A tick is the hits of one tick spell, 1279949 for rank 6 or 1279976 for rank 1, that fall within 50 ms; the log writes
one tick over up to three adjacent milliseconds. Its targets are its damage lines. Each line states the amount dealt,
the base amount before the crit and the piercing bonus, and the piercing bonus as a negative resisted amount. Every
target of a tick shares one base amount, in all 6,685 ticks.

The 2026-11-30 log holds 2,599 ticks, 2,026 of them on more than 20 targets and the largest on 103. Spell power stayed
at 251, so the uncapped base is known: 146 + 0.042 × 251 = 156.54 for rank 6 and 24.5 + 0.042 × 251 = 35.04 for rank 1,
each also under Frigid Power's 15% and under Frigid Power with a further 5% seen only while Ice Barrier is up. The base
amount of every tick equals the uncapped base of one of those six states times min(1, 20 / targets), rounded down. The
step falls between 20 and 21 targets: rank 6 deals 189 on 20 and 180 on 21.

The 2026-11-29 log holds 4,086 ticks with no evading target, 3,218 of them on more than 20 targets, 93 at most. Spell
power changed with the gear worn, so the uncapped bases are the base amounts its ticks on 20 targets or fewer show.
Every tick on more than 20 targets fits one of them under the same formula. Seven ticks with an evading target are left
out; no tick in either log has a miss or a resist, so the logs do not show whether a target the tick misses counts.

The crit and the piercing bonus scale the capped amount. On 93 targets a base of 40.6 lands as 44 with a 10% bonus, 48
with 20%, 82 as a crit and 97 as a crit with 20%. The rates do not move with the cap, in the 138,006 hits of the
2026-11-30 log, where Spell Piercing stayed at 24:

| Targets in the tick | Hits   | Crit  | Piercing bonus of the capped base | Damage of the capped base |
| ------------------- | ------ | ----- | --------------------------------- | ------------------------- |
| 1 to 20             | 4,205  | 8.25% | 4.35%                             | 1.124                     |
| 21 to 40            | 12,921 | 8.05% | 4.49%                             | 1.124                     |
| 41 to 70            | 34,121 | 8.41% | 4.45%                             | 1.131                     |
| 71 and more         | 86,759 | 8.37% | 4.39%                             | 1.129                     |

No other area spell in the logs hit more than 20 targets: Arcane Explosion reached 4.
