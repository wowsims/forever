# R-0061: An area with no MaxTargets takes the AoE cap

- Skill: wowsims-core-mechanics
- Code: `sim/core/target.go`, `AOECapMultiplierOf`; `sim/core/spell_result.go`, `aoeIteration` and `CapAreaDamage`;
  `sim/common/shared/shared_utils.go`, `calcMultiTargetDamage`;
  the area loops of Cone of Cold, Hellfire, Rain of Fire, Volley, Explosive Trap, Consecration, Holy Wrath and
  Dragonbreath Chili
- Pull request: #1306
- Evidence: EV-0236

A damaging area whose spell states no MaxTargets deals each enemy it reaches min(1, 20 / enemies reached) of its damage.
The cap takes the whole amount before the outcome roll, the power the spell's coefficient adds included. A crit, a Spell
Piercing bonus and a partial resist scale the capped amount, and each target rolls its own. An area's periodic ticks
take the cap as its direct hits do. A spell with MaxTargets, a chain and an area that splits one roll among its targets
take no cap. An area limited to creature types counts the enemies of those types alone (R-0058).

The sim does not yet cap an area whose ticks run as a dot of its own on each enemy. Such areas are a consumable's cloud,
Chained Essence of Eranikus's cloud and the area dot of an item effect. Their dots are applied through
`Spell.ApplyAllDots` or `applyDotIfLanded`.

`CalcAoeDamage` and the other helpers built on `aoeIteration` set the cap for the encounter's active targets. If a spell
loops over the targets itself, or passes its own units to `CalcDamageOnEach`, call `CapAreaDamage` before its hits. Give
it `Encounter.AOECapMultiplier()`. If the spell hits a different set of units, give it `AOECapMultiplierOf` with the
number of those units. Call `UncapAreaDamage` after its hits.

EV-0236 shows the cap on Blizzard's triggered hits and on two Frost Nova casts, with the crit and Spell Piercing scaling
the capped amount. Partial resists, periodic ticks, melee areas and the exemption of chains and splits are not measured.
A flat damage-taken bonus on the target, which the sim adds after the cap, is not measured either. The owner ruled on
2026-11-30 in #1306 that every area with no MaxTargets follows the cap.
