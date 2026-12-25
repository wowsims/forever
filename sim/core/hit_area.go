package core

import "math"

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

// The active enemies the spell's hit reaches around the target of its last cast, in the encounter's order. The slice
// is good until the spell's next call.
func (spell *Spell) ReachedTargets(sim *Simulation) []*Unit {
	return spell.ReachedTargetsAround(sim, spell.areaTarget)
}

// The same around a target the spell has not been cast on yet.
func (spell *Spell) ReachedTargetsAround(sim *Simulation, centre *Unit) []*Unit {
	active := sim.Encounter.ActiveTargetUnits
	for i, enemy := range active {
		if spell.reaches(sim, centre, enemy) {
			continue
		}
		spell.reachedTargets = append(spell.reachedTargets[:0], active[:i]...)
		for _, enemy := range active[i+1:] {
			if spell.reaches(sim, centre, enemy) {
				spell.reachedTargets = append(spell.reachedTargets, enemy)
			}
		}
		return spell.reachedTargets
	}
	return active
}

// Whether the spell's hit reaches the enemy around the target of its last cast.
func (spell *Spell) Reaches(sim *Simulation, enemy *Unit) bool {
	return spell.reaches(sim, spell.areaTarget, enemy)
}

// A melee hit reaches the enemies in melee reach. Any other reaches those within its area's radius, once an enemy has a
// distance of its own: until then all of them stand in one spot. An enemy has yards from the player and no direction, so
// the yards between two enemies are estimated as the difference between their distances.
func (spell *Spell) reaches(sim *Simulation, centre *Unit, enemy *Unit) bool {
	caster := spell.Unit
	if spell.rolledDefenseType() == DefenseTypeMelee {
		if !enemy.InMeleeReach(sim, caster) {
			return false
		}
		if caster.Type != PetUnit {
			return true
		}
	}
	if spell.Area.Radius == 0 || !sim.Encounter.distancesStated {
		return true
	}

	// A pet runs to its target, so the owner's yards tell where the enemies stand.
	if caster.petOwner != nil {
		caster = caster.petOwner
	}
	yards := caster.DistanceTo(enemy)
	switch {
	case spell.Area.Centre == HitAroundTarget || spell.Unit.Type == PetUnit:
		yards = math.Abs(yards - caster.DistanceTo(centre))
	case spell.areaLaid && enemy.standsAt == 0:
		yards = spell.areaLaidAt
	}
	return yards <= spell.Area.Radius+hitAreaTolerance
}

// Leaves the area of a spell centred on its caster where the caster stands now, as a totem, a trap or Consecration's
// ground stays when the caster walks off. An enemy with a distance of its own keeps it from there too.
func (spell *Spell) LayArea() {
	spell.areaLaid, spell.areaLaidAt = true, spell.Unit.DistanceFromTarget
}
