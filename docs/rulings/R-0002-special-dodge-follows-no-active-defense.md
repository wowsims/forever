# R-0002: A special can be dodged, parried or blocked only when it lacks No Active Defense

- Skill: wowsims-abilities-auras
- Code: `sim/core/unit.go`, `GetTotalDodgeChanceAsDefender`
- Pull request: #712
- Evidence: pending

The spell's No Active Defense (`Attributes[0] 0x200000`) decides whether a special can be dodged, parried or blocked.
`rowFlags` turns that bit into `SpellFlagNoActiveDefense`. The outcome function never encodes it, so Backstab and
Feint, which lack the bit, can be dodged.
