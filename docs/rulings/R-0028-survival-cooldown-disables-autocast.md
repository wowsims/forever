# R-0028: A survival cooldown that adds no damage or mana disables autocast

- Skill: wowsims-consumables-items
- Code: `sim/core/major_cooldown.go`
- Pull request: #335
- Evidence: not needed: a sim design choice

Unless the character sits in a raid Tanks slot, a survival cooldown that adds no damage or mana has `DisableAutocast`
set. The flag makes Autocast Other Cooldowns use the cooldown only at a cooldown timing. Defensive on-use buffs count
as Survival, and MP5 or Spirit ones as Mana. Explicit APL casts are unaffected.
