package core

import (
	"math"
	"slices"
	"time"
)

// Where the area of a spell's hit is centred.
type HitCentre uint8

const (
	HitAroundCaster HitCentre = iota // Around the caster, or a cone in front of it. A pet's is around the target it attacks.
	HitAroundTarget                  // Around the cast's target: a bomb, a spot placed on it, or a chain that starts on it.
)

// The enemies an area or chain hit takes in: those within Radius yards of its centre, or every one at no Radius.
type HitArea struct {
	Centre HitCentre
	Radius float64
}

// Yards on the way through a walk or between two distances carry a rounding error.
const hitAreaTolerance = 1e-6

// The target a hit is centred on, with the end of its walk-in as the cast read it, 0 for one in place. A ground effect
// keeps that time, since the add under it can die and its slot spawn another.
type areaCentre struct {
	unit    *Unit
	arrives time.Duration
}

func centredOn(sim *Simulation, unit *Unit) areaCentre {
	return areaCentre{unit, unit.meleeReachAt(sim)}
}

// The active enemies the spell's hit reaches around the target of its last cast, in the encounter's order. The slice
// is good until the spell next picks targets, here or for an area or cleave calculation.
func (spell *Spell) ReachedTargets(sim *Simulation) []*Unit {
	return spell.reachedAround(sim, spell.areaCentre)
}

// The same around a target the spell has not been cast on yet.
func (spell *Spell) ReachedTargetsAround(sim *Simulation, target *Unit) []*Unit {
	return spell.reachedAround(sim, centredOn(sim, target))
}

func (spell *Spell) reachedAround(sim *Simulation, centre areaCentre) []*Unit {
	active := sim.Encounter.ActiveTargetUnits
	if sim.Encounter.plan == nil && !sim.Encounter.distancesStated {
		return active // All of them stand in one spot, in place and in melee reach.
	}
	spell.reachedTargets = spell.reachedTargets[:0]
	for _, enemy := range active {
		if spell.reaches(sim, centre, enemy) {
			spell.reachedTargets = append(spell.reachedTargets, enemy)
		}
	}
	return spell.reachedTargets
}

// The enemies a chain or a capped area of the spell's last cast takes, at most count of them: those it reaches from the
// first on.
func (spell *Spell) ReachedTargetsFrom(sim *Simulation, first *Unit, count int32) []*Unit {
	return spell.reachedFrom(sim, spell.areaCentre, first, count)
}

func (spell *Spell) reachedFrom(sim *Simulation, centre areaCentre, first *Unit, count int32) []*Unit {
	spell.reachedTargets = spell.reachedTargets[:0]
	enemy := first
	for range sim.Environment.ActiveTargetCount() {
		if len(spell.reachedTargets) >= int(count) {
			break
		}
		if spell.reaches(sim, centre, enemy) {
			spell.reachedTargets = append(spell.reachedTargets, enemy)
		}
		enemy = sim.Environment.NextActiveTargetUnit(enemy)
	}
	return spell.reachedTargets
}

// Whether the spell's hit reaches the enemy around the target of its last cast.
func (spell *Spell) Reaches(sim *Simulation, enemy *Unit) bool {
	return spell.reaches(sim, spell.areaCentre, enemy)
}

// An area reaches the enemies within its radius, once an enemy has a distance of its own: until then all of them stand in
// one spot. An enemy has yards from the player and no direction, so the yards between two enemies are estimated as the
// difference between their distances. An add walking in is outside every area but one centred on it or on an add that
// walks in with it, and a melee hit skips it there too. An area with no radius counts as centred on the target, and a melee
// hit with none around its caster, as Cleave's, reaches as far as a strike.
func (spell *Spell) reaches(sim *Simulation, centre areaCentre, enemy *Unit) bool {
	caster := spell.Unit
	if spell.rolledDefenseType() == DefenseTypeMelee {
		if spell.Area.Radius == 0 || spell.Area.Centre == HitAroundTarget && caster.Type != PetUnit {
			return caster.strikeReaches(sim, enemy)
		}
		if enemy.meleeReachAt(sim) > 0 {
			return false
		}
	}
	aroundTarget := spell.Area.Centre == HitAroundTarget || caster.Type == PetUnit
	if !aroundTarget && spell.Area.Radius > 0 {
		centre = areaCentre{}
	}
	if !enemy.arrivesWith(sim, centre) {
		return false
	}
	if spell.Area.Radius == 0 || !sim.Encounter.distancesStated {
		return true
	}

	yards := spell.yardsTo(enemy)
	if aroundTarget {
		yards = math.Abs(yards - spell.yardsTo(centre.unit))
	}
	return yards <= spell.areaRadius()+hitAreaTolerance
}

// Whether the enemy walks in with the centre, as the adds of one spawn of a wave do, or both have arrived. A dead add, a
// unit that is no enemy and none at all count as arrived.
func (enemy *Unit) arrivesWith(sim *Simulation, centre areaCentre) bool {
	if centre.arrives <= sim.CurrentTime || !centre.unit.IsEnabled() {
		centre.arrives = 0
	}
	arrivesAt := enemy.meleeReachAt(sim)
	if arrivesAt != centre.arrives {
		return false
	}
	plan := sim.Encounter.plan
	return arrivesAt == 0 || plan.targets[enemy.Index].wave == plan.targets[centre.unit.Index].wave
}

// Whether a melee hit of the unit's beside its target reaches the enemy: one in melee reach and, once an enemy has a
// distance of its own, within melee range. A pet runs to its target.
func (unit *Unit) strikeReaches(sim *Simulation, enemy *Unit) bool {
	return enemy.InMeleeReach(sim, unit) &&
		(unit.Type == PetUnit || !sim.Encounter.distancesStated || unit.DistanceTo(enemy) <= MaxMeleeRange)
}

// The yards to the unit from the caster, or from where the caster stood when it laid the area. A pet runs to its target,
// so its owner's yards tell where the enemies stand.
func (spell *Spell) yardsTo(unit *Unit) float64 {
	if spell.areaLaid && (unit == nil || unit.standsAt == 0) {
		return spell.areaLaidAt
	}
	caster := spell.Unit
	if caster.petOwner != nil {
		caster = caster.petOwner
	}
	return caster.DistanceTo(unit)
}

// The area's radius after the radius mods.
func (spell *Spell) areaRadius() float64 {
	return spell.Area.Radius * spell.RadiusMultiplier
}

func (spell *Spell) enemyInOwnArea(sim *Simulation) bool {
	return slices.ContainsFunc(sim.Encounter.ActiveTargetUnits, func(enemy *Unit) bool { return spell.reaches(sim, areaCentre{}, enemy) })
}

// Leaves the spell's area where it is now, for the rest of the iteration or until it is laid again. A totem, a trap and a
// ground effect stay there when the caster walks off. An enemy with a distance of its own keeps it from there too.
func (spell *Spell) LayArea() {
	spell.areaLaid, spell.areaLaidAt = true, spell.Unit.DistanceFromTarget
}
