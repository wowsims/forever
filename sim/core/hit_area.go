package core

import (
	"slices"
	"time"
)

// Where the area of a spell's hit is centred.
type HitCentre uint8

const (
	HitAroundCaster HitCentre = iota // Around the caster, or a cone in front of it.
	HitAroundTarget                  // Around the cast's target: a bomb, a spot placed on it, or a chain that starts on it.
)

// The enemies an area or chain hit takes in: those within Radius yards of its centre, or every one at no Radius.
type HitArea struct {
	Centre HitCentre
	Radius float64
	Chain  bool // Each hit after the first takes the nearest enemy not yet struck: to the one struck last around the target, to the caster around it.
}

// The other targets of Cleave and the druid's Swipe. The cast's range keeps the first in melee reach (EV-0342).
var CleaveArea = HitArea{Centre: HitAroundCaster, Radius: 8, Chain: true}

// Yards on the way through a walk or between two distances carry a rounding error.
const hitAreaTolerance = 1e-6

// The active enemies the spell's hit reaches around the target of its last cast, in the encounter's order. The slice
// is good until the spell next picks targets, here or for an area or cleave calculation.
func (spell *Spell) ReachedTargets(sim *Simulation) []*Unit {
	return spell.reachedAround(sim, spell.areaCentre)
}

// The same around a target the spell has not been cast on yet.
func (spell *Spell) ReachedTargetsAround(sim *Simulation, target *Unit) []*Unit {
	return spell.reachedAround(sim, spell.Unit.spotOf(target))
}

func (spell *Spell) reachedAround(sim *Simulation, centre Spot) []*Unit {
	active := sim.Encounter.ActiveTargetUnits
	if !sim.Encounter.spread {
		return active
	}
	spell.reachedTargets = spell.reachedTargets[:0]
	for _, enemy := range active {
		if spell.reaches(sim, centre, enemy) {
			spell.reachedTargets = append(spell.reachedTargets, enemy)
		}
	}
	return spell.reachedTargets
}

// The enemies a chain or a capped area of the spell's last cast takes, at most count of them. A capped area takes those it
// reaches from the first on, in the encounter's order. A chain does too until the encounter spreads the enemies.
func (spell *Spell) ReachedTargetsFrom(sim *Simulation, first *Unit, count int32) []*Unit {
	return spell.reachedFrom(sim, spell.areaCentre, first, count)
}

func (spell *Spell) reachedFrom(sim *Simulation, centre Spot, first *Unit, count int32) []*Unit {
	spell.reachedTargets = spell.reachedTargets[:0]
	if spell.Area.Chain && sim.Encounter.spread {
		for next := first; next != nil && len(spell.reachedTargets) < int(count); next = spell.NextInChain(sim, spell.reachedTargets) {
			spell.reachedTargets = append(spell.reachedTargets, next)
		}
		return spell.reachedTargets
	}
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

// The enemy a chain that struck these goes on to (HitArea.Chain), or nil with none in reach. Enemies equally near go in
// the encounter's order from the first struck on.
func (spell *Spell) NextInChain(sim *Simulation, struck []*Unit) *Unit {
	centre := spell.Unit.spotOf(struck[len(struck)-1])
	var nearest *Unit
	var nearestYards float64
	enemy := struck[0]
	for range sim.Environment.ActiveTargetCount() {
		enemy = sim.Environment.NextActiveTargetUnit(enemy)
		if slices.Contains(struck, enemy) || !spell.reaches(sim, centre, enemy) {
			continue
		}
		if yards := spell.yardsFrom(centre, enemy); nearest == nil || yards < nearestYards-hitAreaTolerance {
			nearest, nearestYards = enemy, yards
		}
	}
	return nearest
}

// Whether the spell's hit reaches the enemy around the target of its last cast.
func (spell *Spell) Reaches(sim *Simulation, enemy *Unit) bool {
	return spell.reaches(sim, spell.areaCentre, enemy)
}

// An area reaches the enemies within its radius once the encounter spreads them, and every one until then, when all of them
// stand in one spot. An area with no radius reaches every enemy, but a melee hit with none, or one around its target, only
// as far as a strike.
func (spell *Spell) reaches(sim *Simulation, centre Spot, enemy *Unit) bool {
	if !sim.Encounter.spread {
		return true
	}
	if spell.rolledDefenseType() == DefenseTypeMelee && (spell.Area.Radius == 0 || spell.Area.Centre == HitAroundTarget) {
		return spell.Unit.reachesInMelee(enemy)
	}
	return spell.Area.Radius == 0 || enemy.IsNear(spell.areaSpot(centre), spell.areaRadius())
}

// Whether a melee hit of the unit's reaches the enemy now. Until the encounter spreads the enemies it leaves out the unit's
// distance, which the range checks of its swings and casts read.
func (unit *Unit) reachesInMelee(enemy *Unit) bool {
	return !unit.Env.Encounter.spread || unit.DistanceTo(enemy) <= MaxMeleeRange
}

// The first enabled target after the one struck, in index order, that a melee hit of the unit's reaches, or nil when no
// other is.
func (unit *Unit) NextTargetInMeleeReach(struck *Unit) *Unit {
	count := unit.Env.TotalTargetCount()
	for step := int32(1); step < count; step++ {
		if next := unit.Env.GetTargetByIndex((struck.Index + step) % count); next.IsEnabled() && unit.reachesInMelee(&next.Unit) {
			return &next.Unit
		}
	}
	return nil
}

func (spell *Spell) yardsFrom(centre Spot, enemy *Unit) float64 {
	return spell.areaSpot(centre).yardsTo(enemy.at)
}

// Where the area is centred: on the centre, on the caster, or where the caster laid it.
func (spell *Spell) areaSpot(centre Spot) Spot {
	switch {
	case spell.Area.Centre == HitAroundTarget:
		return centre
	case spell.areaLaid:
		return spell.areaLaidAt
	}
	return spell.Unit.at
}

// The area's radius after the radius mods.
func (spell *Spell) areaRadius() float64 {
	return spell.Area.Radius * spell.RadiusMultiplier
}

func (spell *Spell) enemyInOwnArea(sim *Simulation) bool {
	return slices.ContainsFunc(sim.Encounter.ActiveTargetUnits, func(enemy *Unit) bool { return spell.reaches(sim, Spot{}, enemy) })
}

// Leaves the area around the caster where it is now, for the rest of the iteration or until it is laid again.
func (spell *Spell) LayArea() {
	spell.LayAreaOn(spell.Unit.at)
}

func (spell *Spell) LayAreaOn(spot Spot) {
	spell.areaLaid, spell.areaLaidAt = true, spot
}

// Whether the enemy stands within that many yards of the spot.
func (enemy *Unit) IsNear(spot Spot, yards float64) bool {
	return spot.yardsTo(enemy.at) <= yards+hitAreaTolerance
}

// An area on the ground whose edge a walking enemy can cross, up to a time.
type watchedArea struct {
	spell *Spell
	until time.Duration
}

// Runs the OnEnemyArrival handlers for an enemy as it walks into or out of the area of the spell's last cast, for as long
// as given.
func (spell *Spell) WatchArea(sim *Simulation, duration time.Duration) {
	encounter := &sim.Encounter
	if !encounter.spread {
		return
	}
	encounter.watchedAreas = slices.DeleteFunc(encounter.watchedAreas, func(area watchedArea) bool { return area.spell == spell || area.until <= sim.CurrentTime })
	encounter.watchedAreas = append(encounter.watchedAreas, watchedArea{spell, sim.CurrentTime + duration})
	sim.scheduleRangeEdge()
}

// When a walking enemy next crosses the edge of a watched area, or NeverExpires.
func (encounter *Encounter) nextAreaCrossing(sim *Simulation) time.Duration {
	next := NeverExpires
	for _, area := range encounter.watchedAreas {
		if area.until <= sim.CurrentTime {
			continue
		}
		centre, radius := area.spell.areaSpot(area.spell.areaCentre), area.spell.areaRadius()+hitAreaTolerance
		for _, enemy := range encounter.ActiveTargetUnits {
			if walk := enemy.movementAction; walk != nil {
				next = min(next, crossing(sim, enemy.at.minus(centre), walk.velocity, radius, walk.NextActionAt))
			}
		}
	}
	return next
}

// Tells the handlers of the walking enemies, one of which may stand on the edge of a watched area.
func (encounter *Encounter) crossAreas(sim *Simulation) {
	if !slices.ContainsFunc(encounter.watchedAreas, func(area watchedArea) bool { return area.until > sim.CurrentTime }) {
		return
	}
	for _, target := range encounter.ActiveTargets {
		if target.movementAction != nil {
			encounter.plan.enemyArrived(sim, target)
		}
	}
}
