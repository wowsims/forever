# R-0033: EffectVariance is the full roll width

- Skill: wowsims-core-mechanics
- Code: `sim/core/spell_result.go` `BonusRoll`; `sim/core/spelldata/effect.go` `RollAt`
- Pull request: #267
- Evidence: EV-0106, EV-0045, EV-0267

`EffectVariance` is the full roll width. Every effect rolls its base points by ±V/2, rounded to the nearest whole
number, and adds the per-level gain after. Spell hits and heals roll the power they add by its own ±V/2 roll
(`Spell.BonusVariance`). Only Acid Spit, whose base is a share of its creature's damage rather than base points, rolls
its whole amount, power included, by one ±V/2 roll (`Spell.WholeHitVariance`). Instant Poison, whose split between base
and attack power share is not measured, keeps that roll too. Physical effects add attack power after the roll,
unrolled.
