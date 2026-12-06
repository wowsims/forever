# R-0063: Periodic damage from a creature's aura never pushes back a hardcast or a channel

- Skill: wowsims-core-mechanics
- Code: `sim/core/character.go`, the "Pushback trigger" proc trigger
- Pull request: #1452
- Evidence: pending

Periodic damage from a creature's aura never pushes back a hardcast or a channel. An example is Baron Rivendare's
Unholy Aura. The owner ruled this on 2026-12-06.

The sim has no creature aura damage yet. The pushback trigger skips a spell that has dots or an area dot. Every other
landed hit that deals damage can push back. If the sim gains creature aura damage, add the rule to that trigger's
`ExtraCondition`, so a hit from such an aura never pushes back.

One channel in the logs took this damage. A Restoration druid's Tranquility took 5 hits of Unholy Aura (17466) on
2026-12-05 on 1.60.1.71309. The druid was under Barkskin, whose pushback protection covers channels. The channel does
not test the rule. No other channel in the logs was free of Barkskin. Measure the rule with a channel or a hardcast
under no pushback protection.
