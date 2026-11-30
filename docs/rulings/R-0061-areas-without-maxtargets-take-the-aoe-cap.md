# R-0061: An area with no MaxTargets takes the AoE cap

- Skill: wowsims-core-mechanics
- Code: `sim/core/target.go`, `AOECapMultiplierOf`; `sim/core/spell_result.go`, `aoeIteration` and `CapAreaDamage`;
  the area loops of Cone of Cold, Hellfire, Rain of Fire, Volley, Explosive Trap, Consecration, Holy Wrath and
  Dragonbreath Chili
- Pull request: #PRNUM
- Evidence: EV-0236

A damaging area whose spell states no MaxTargets deals each enemy it reaches min(1, 20 / enemies reached) of its
damage. The cap takes the whole amount, the power the spell's coefficient adds included, before the outcome roll, so a
crit, a Spell Piercing bonus and a partial resist scale the capped amount, and each target rolls its own. An area's
periodic ticks take it as its direct hits do. A spell with MaxTargets, a chain and an area that splits one roll among
its targets take no cap. An area limited to creature types counts the enemies of those types alone (R-0058).

`CalcAoeDamage` and the other helpers built on `aoeIteration` set the cap for the encounter's active targets. A spell
that loops over the targets itself, or passes its own units to `CalcDamageOnEach`, calls `CapAreaDamage` with
`Encounter.AOECapMultiplier()`, or with `AOECapMultiplierOf` for the units it reaches, and `UncapAreaDamage` after its
hits.

EV-0236 measures the cap on Blizzard ticks alone. The owner ruled on 2026-11-30 in #PRNUM that every area with no
MaxTargets follows it.
