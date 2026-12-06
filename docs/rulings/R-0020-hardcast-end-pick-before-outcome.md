# R-0020: At a hardcast end the rotation picks before the cast's outcome applies

- Skill: wowsims-apl
- Code: `sim/core/gcd.go`
- Pull request: #640
- Evidence: not needed: a sim design choice

At a player's hardcast end, the rotation picks at the cast-end timestamp, before the cast's outcome applies. A pushback
re-queues the pick. The major cooldowns that go ahead of the pick and the units that look after the landing are in
`docs/rotation.md` §The flow.
