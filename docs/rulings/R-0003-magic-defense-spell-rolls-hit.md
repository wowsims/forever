# R-0003: A spell with magic DefenseType and no Always Hit rolls a magic hit even without damage

- Skill: wowsims-abilities-auras
- Code: `sim/warrior/taunt.go`
- Pull request: #649
- Evidence: pending

If a spell's row has DefenseType magic and no Always Hit, the spell rolls `OutcomeMagicHit` even when it deals no
damage. Taunt, Challenging Shout, Intimidating Shout, Growl and Challenging Roar roll this way. Taunts carry
`ProcMaskEmpty`.
