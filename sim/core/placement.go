package core

import (
	"cmp"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
)

// Puts the enemies there from the pull in place, before the prepull.
func (encounter *Encounter) placeAtPull(sim *Simulation) {
	encounter.watchedAreas = encounter.watchedAreas[:0]
	if !encounter.spread || len(sim.Raid.AllPlayerUnits) == 0 {
		return
	}
	encounter.runInEnds = Spot{X: sim.Raid.AllPlayerUnits[0].runInEnds(sim)}
	for _, target := range encounter.AllTargets {
		if target.standsAt > 0 {
			target.at = target.standsFrom(encounter.runInEnds)
		}
	}
}

// Logs where everyone stands at the pull, and sends the melee units after a target that stands apart from the boss.
func (encounter *Encounter) startPlaces(sim *Simulation) {
	if !encounter.spread {
		return
	}
	for _, unit := range sim.AllUnits {
		if unit.IsEnabled() && unit.movementAction == nil { // The line of a walk under way says where it is.
			unit.logStand(sim)
		}
	}
	for _, unit := range sim.Raid.AllUnits {
		unit.startChase(sim)
	}
}

// The player's yards from the boss once his rotation has walked him in, as a reset can tell: the walks and charges of his
// prepull in turn, then the nearest range the priority list walks or charges to, if that is nearer. It leaves out what a
// condition that is always false holds back, and takes any other for true.
func (unit *Unit) runInEnds(sim *Simulation) float64 {
	rot := unit.Rotation
	if rot == nil {
		return unit.StartDistanceFromTarget
	}
	defer unit.standAtStart() // The ranges below are read from where the walks before have led.

	order := make([]int, len(rot.prepullActions))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(rot.prepullDoAt[a], rot.prepullDoAt[b]) })
	for _, i := range order {
		rot.prepullActions[i].eachWalk(sim, func(yards float64, _ bool) { unit.at.X = yards })
	}

	nearest := unit.at.X
	for _, action := range rot.priorityList {
		action.eachWalk(sim, func(yards float64, toTarget bool) {
			if toTarget {
				nearest = min(nearest, yards)
			}
		})
	}
	return nearest
}

// Calls walk with the yards from the target at which the action, or each one in it, leaves the unit, for a Move and for a
// cast that carries the caster and could go off where he stands. toTarget is off for Blink, which has no range and carries
// him on wherever he stands.
func (action *APLAction) eachWalk(sim *Simulation, walk func(yards float64, toTarget bool)) {
	if action == nil || action.condition != nil && alwaysFalse(action.condition) {
		return
	}
	var inner []*APLAction
	switch impl := action.impl.(type) {
	case *APLActionMove:
		walk(impl.yards(sim), true)
	case *APLActionCastSpell:
		spell, boss := impl.spell, &sim.Encounter.AllTargets[0].Unit
		if spell.LandsAt != nil && (spell.ExtraCastCondition == nil || spell.ExtraCastCondition(sim, boss)) {
			walk(spell.LandsAt(spell.Unit.DistanceTo(boss)), spell.MaxRange != 0)
		}
	case *APLActionGroupReference:
		if impl.group != nil {
			inner = impl.group.actions
		}
	case *APLActionSequence:
		inner = impl.subactions
	case *APLActionStrictSequence:
		inner = impl.subactions
	case *APLActionSchedule:
		inner = []*APLAction{impl.innerAction}
	}
	for _, action := range inner {
		action.eachWalk(sim, walk)
	}
}

// Whether the condition is a constant false, a rotation setting that is off, or an And with one in it.
func alwaysFalse(value APLValue) bool {
	switch value := value.(type) {
	case *APLValueConst:
		return value.valType == proto.APLValueType_ValueTypeBool && !value.boolVal
	case *APLValueVariableRef:
		return alwaysFalse(value.resolved)
	case *APLValueCoerced:
		return alwaysFalse(value.inner)
	case *APLValueAnd:
		return slices.ContainsFunc(value.vals, alwaysFalse)
	}
	return false
}

// That many yards to the target's side of the first player, who faces the zero Spot along X.
func (target *Target) sideways(yards float64) Spot {
	switch target.side {
	case proto.EnemySide_EnemySideRight:
		return Spot{Y: -yards}
	case proto.EnemySide_EnemySideBehind:
		return Spot{X: yards}
	case proto.EnemySide_EnemySideFront:
		return Spot{X: -yards}
	}
	return Spot{Y: yards}
}

func (target *Target) standsFrom(player Spot) Spot {
	return player.plus(target.sideways(target.standsAt))
}

// Where an enemy that comes in now stands: at its typed yards from the first player, else beside the boss, whose place is his
// last one while he is away. One that comes in at the pull counts from where the player's run-in ends, and any later one from
// his spot now. The boss comes back where he went down.
func (target *Target) place(sim *Simulation) Spot {
	encounter := &sim.Encounter
	switch {
	case target.standsAt == 0 && target.walkInYards > 0:
		return encounter.AllTargets[0].headedFor()
	case target.standsAt == 0:
		return encounter.AllTargets[0].at
	case sim.CurrentTime > 0:
		return target.standsFrom(sim.Raid.AllPlayerUnits[0].at)
	}
	return target.standsFrom(encounter.runInEnds)
}

// Puts an enemy that comes in on its place, or sets it off on its walk there.
func (target *Target) appear(sim *Simulation) {
	if !sim.Encounter.spread {
		return
	}
	place := target.place(sim)
	target.standOn(sim, place.plus(target.sideways(target.walkInYards)))
	if target.walkInYards > 0 {
		target.walkTo(sim, place, DurationFromSeconds(target.walkInSeconds))
	}
}

func (unit *Unit) swings() bool {
	return unit.enabled && (unit.AutoAttacks.AutoSwingMelee || unit.AutoAttacks.AutoSwingRanged)
}

// Runs move and starts or stops each auto attack it has brought into or out of range, an enemy's on its tank included. An
// auto attack it leaves in or out of range stays as it is, a stopped one included.
func (sim *Simulation) trackRanges(move func()) {
	for _, unit := range sim.AllUnits {
		if aa := &unit.AutoAttacks; unit.swings() {
			aa.wasInMelee, aa.wasInShot = aa.mh.IsInRange(), aa.ranged.IsInRange()
		}
	}
	move()
	for _, unit := range sim.AllUnits {
		if aa := &unit.AutoAttacks; unit.swings() && (aa.wasInMelee != aa.mh.IsInRange() || aa.wasInShot != aa.ranged.IsInRange()) {
			aa.updateRange(sim)
		}
	}
}
