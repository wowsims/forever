# R-0004: Intercept's stun is its own spell and level plus 3 targets are immune to it

- Skill: wowsims-abilities-auras
- Code: `sim/warrior/intercept.go`
- Pull request: #652
- Evidence: pending

Intercept's stun is its own spell from the stun row. The stun rolls `OutcomeMagicHitAndCrit` with an empty proc mask.
Targets at character level + 3 are immune to the stun and its damage. At fight-end teardown, neither the stun nor its damage is applied.
