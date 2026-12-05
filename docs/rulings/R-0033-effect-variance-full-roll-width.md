# R-0033: EffectVariance is the full roll width

- Skill: wowsims-core-mechanics
- Code: `sim/core/spell_result.go` `PowerRoll`; `sim/core/spelldata/effect.go` `RollAt`
- Pull request: #267
- Evidence: EV-0106, EV-0045, EV-0267

`EffectVariance` is the full roll width. Spell hits and heals roll the base by ±V/2, a whole number of base points
plus the per-level gain, and the power they add by its own ±V/2 roll (`Spell.PowerVariance`). The base points are
the whole numbers inside base ± V/2, a fractional base included. Only Acid Spit, whose base is a share of its
creature's damage rather than base points, rolls its whole amount, power included, by one ±V/2 roll
(`Spell.DirectVariance`). Physical effects roll the base by ±V/2, rounded to a whole number, before attack power.
