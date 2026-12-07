# R-0063: Periodic damage from a creature's aura never pushes back a hardcast or a channel

- Skill: wowsims-core-mechanics
- Code: `sim/core/character.go`, the "Pushback trigger" proc trigger
- Pull request: #1452
- Evidence: pending

An example is Baron Rivendare's Unholy Aura. The owner ruled this on 2026-12-06.

The sim has no creature aura damage yet. The pushback trigger hears landed hits, never dot ticks. It skips a hit the
character dealt itself. It also skips a spell that has dots or an area dot, or whose related dot spell has them. Every
other landed hit that deals damage can push back. If the sim gains creature aura damage that lands as hits, add the
rule to that trigger's `ExtraCondition`. Then a hit from such an aura never pushes back.

No log yet tests the rule. Measure it with a channel or a hardcast that takes such damage under no pushback protection.
