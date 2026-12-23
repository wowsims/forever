# R-0006: DoTs do not snapshot and every tick uses the stats of the moment it lands

- Skill: wowsims-abilities-auras
- Code: `sim/core/spelldata/resolve_aura.go`, `DotConfig`
- Pull request: none
- Evidence: EV-0333

DoTs do not snapshot. Every tick deals damage on the stats and modifiers of the moment it lands
(`CalcAndDealPeriodicDamage` in `OnTick`, no `OnSnapshot`). Deep Wounds' rollover pool is the one amount fixed at the
crit.

Bane of Agony's share from Blood Fury is the one exception: it is the share the Bane landed with (EV-0333).
