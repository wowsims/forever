package core

const chaseYards = MaxMeleeRange - 0.5 // Where Charge stops too.

// Sends the unit after its target if that is out of its reach. Melee players and melee pets run on their own, at once. The
// rotation decides for a unit that also attacks at range, and until the pull for everyone.
func (unit *Unit) startChase(sim *Simulation) {
	unit.chasing = sim.Encounter.spread && sim.CurrentTime > 0 && unit.meleeOnly()
	unit.chase(sim)
}

// Sends the units on the enemy after it, now that it stands or goes elsewhere.
func (target *Target) wakeChasers(sim *Simulation) {
	for _, unit := range sim.Raid.AllUnits {
		if unit.CurrentTarget == &target.Unit {
			unit.startChase(sim)
		}
	}
}

// Runs at each walk's end and each look of the rotation too, so a hardcast, a channel or a walk in place holds the run up
// until its end, and a walk that ends short of the target goes on.
func (unit *Unit) chase(sim *Simulation) {
	if !unit.chasing || !unit.IsEnabled() {
		return
	}
	target, walk := unit.CurrentTarget, unit.movementAction
	if target == nil || !target.IsEnabled() {
		unit.chasing = false
		return
	}
	if walk != nil && (walk.target == nil || walk.target == target) || unit.Hardcast.Expires > sim.CurrentTime && !unit.Hardcast.CanMove || unit.walkEndsChannel() {
		return
	}
	if unit.DistanceTo(target) > MaxMeleeRange {
		unit.MoveTo(target, chaseYards, sim)
		return
	}
	unit.StopMoving(sim) // A run to the target before.
	unit.chasing = false
}
