# R-0060: A maximum mana or health gain before the pull raises the current amount with it

- Skill: wowsims-core-mechanics
- Code: `sim/core/unit.go`, `processDynamicBonus`
- Pull request: pending
- Evidence: not needed: a sim design choice, the player tops up before the pull

Mana and health start each iteration at their maximum. A gain in maximum mana or health before the pull, from a prepull
item use (Headmaster's Charge, Admiral's Hat), a prepull item swap or a prepull buff, raises the current amount by the
same amount, as a player who buffs before the pull drinks or eats back to full. What a prepull cast spent stays spent.
From the pull on, a gain raises only the maximum, as in game. A druid's form change keeps its share of health either
way.
