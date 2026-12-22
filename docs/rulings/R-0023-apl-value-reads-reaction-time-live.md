# R-0023: An APL value reads the unit's reaction time when it runs

- Skill: wowsims-apl
- Code: `sim/core/gcd.go` `drawReactionTime`, `sim/core/apl_values_aura.go`
- Pull request: #848, amended in #1748 and #1749
- Evidence: not needed: a sim design choice

An APL value reads `unit.ReactionTime` when the value runs, never a copy taken when the rotation is built. With a
reaction range (`reaction_time_max_ms`), each rotation pass draws a new reaction time. If the next look falls a
reaction time after an event, whoever set it at the event's instant (the event, a pass the event ran, or a pass just before it), that look reads the same
reaction and draws none. So a value with `include_reaction_time` sees the event at that look.
