# R-0060: A maximum mana or health change before the pull moves the current amount with it

- Skill: wowsims-core-mechanics
- Code: `sim/core/unit.go`, `processDynamicBonus`; `sim/core/health.go`, `UpdateMaxHealth`
- Pull request: #1301
- Evidence: not needed: a sim design choice, the player tops up before the pull

Mana and health start each iteration at their maximum. Before the pull, a change in maximum mana or health moves the
current amount by as much. This matches a player who buffs before the pull and drinks or eats back to full.

- A gain from a prepull item use (Headmaster's Charge, Admiral's Hat), a prepull item swap or a prepull buff raises
  the current amount.
- A loss before the pull, such as swapping that gear back off, lowers the current amount again.
- Mana or health a prepull cast took stays lost.
- An effect that heals by its own gain (Last Stand, Mark of Tyranny, Lifegiving Gem) heals by that gain once.

The sim log shows each such move. From the pull on, a gain raises only the maximum, as in game, and a loss caps the
current amount at the new maximum. A druid's form change keeps its share of health either way.
