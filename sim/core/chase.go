package core

import (
	"math"
	"slices"
	"time"
)

const chaseYards = MaxMeleeRange - 0.5 // Where Charge stops too.

// Sends the unit after its target if that ends out of its reach. Melee players and melee pets run on their own, at once. The
// rotation decides for a unit that also attacks at range, and at the pull for everyone whose target stands on the boss's
// first spot.
func (unit *Unit) startChase(sim *Simulation) {
	if unit.heldOut {
		return // The plan's move sends it after its target as it runs back.
	}
	target := unit.CurrentTarget
	chasing := sim.Encounter.spread && unit.meleeOnly() && target != nil && (sim.CurrentTime > 0 || target.at != Spot{} || target.movementAction != nil)
	if walk := unit.movementAction; walk != nil && unit.chasing && !chasing && walk.target != target {
		unit.StopMoving(sim) // The run to the target before.
	}
	unit.chasing = chasing
	unit.chase(sim)
}

// Runs at each walk's end and each look of the rotation too, so a hardcast, a channel or a walk in place holds the run up
// until its end, and a walk that ends short of the target goes on. The unit runs to where it meets the target, then walks
// along with one still on its way.
func (unit *Unit) chase(sim *Simulation) {
	if !unit.chasing || unit.heldOut || !unit.IsEnabled() {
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
	if unit.at.yardsTo(target.headedFor()) <= MaxMeleeRange {
		unit.StopMoving(sim)                        // A run to the target before.
		unit.chasing = target.movementAction != nil // A walk of his own can still end out of the target's reach.
		return
	}
	if lead := target.movementAction; lead != nil && unit.DistanceTo(target) <= chaseYards+0.25 && lead.velocity.length() <= unit.GetMovementSpeed() {
		unit.UpdatePosition(sim, false)
		unit.walkAlong(sim, target, chaseYards, lead.velocity, unit.at.plus(lead.dest.minus(target.at)), false)
		return
	}
	unit.MoveTo(target, chaseYards, sim)
}

// Where the unit stands or where its walk ends.
func (unit *Unit) headedFor() Spot {
	if unit.movementAction == nil {
		return unit.at
	}
	return unit.movementAction.dest
}

// Whether a walking target is that many yards off, give or take slack or what a walk of whole milliseconds leaves of them.
func (unit *Unit) caughtUp(target *Unit, yards float64, slack float64) bool {
	return target != nil && target.Type == EnemyUnit && target.movementAction != nil && math.Abs(unit.at.yardsTo(target.at)-yards) <= max(slack, 2*unit.GetMovementSpeed()/1000)
}

// Walks the unit, that many yards from the target, at the target's side to dest, until the target's walk ends.
func (unit *Unit) walkAlong(sim *Simulation, target *Unit, yards float64, velocity Spot, dest Spot, byHand bool) {
	registerMovementAction(unit, sim, velocity, target.movementAction.NextActionAt, dest, byHand)
	unit.movementAction.target, unit.movementAction.yards = target, yards
	unit.movementAction.keepsSpeed = true
}

// Where the unit gets, running now, to that many yards from the target: straight to one that stands, to the first place it
// meets one that walks, or to where that one is headed if it meets it no sooner.
func (unit *Unit) meet(sim *Simulation, target *Unit, yards float64) Spot {
	spot := unit.spotOf(target)
	if target == nil || target.Type != EnemyUnit || target.movementAction == nil {
		return spot.toward(unit.at, yards)
	}
	lead, way := target.movementAction, spot.minus(unit.at)
	// At time t the target is at way + velocity*t from here, and the unit has closed in or backed off speed*t.
	closing := unit.GetMovementSpeed()
	if way.length() < yards {
		if unit.chasing {
			return lead.dest.toward(unit.at, yards) // A chase takes no step back.
		}
		closing = -closing
	}
	a := lead.velocity.X*lead.velocity.X + lead.velocity.Y*lead.velocity.Y - closing*closing
	b := way.X*lead.velocity.X + way.Y*lead.velocity.Y - yards*closing
	c := way.X*way.X + way.Y*way.Y - yards*yards
	for _, t := range quadraticRoots(a, b, c) {
		// A walk of no length would end now and start anew forever.
		if t > 0.002 && t < (lead.NextActionAt-sim.CurrentTime).Seconds() && yards+closing*t >= 0 {
			return spot.plus(Spot{lead.velocity.X * t, lead.velocity.Y * t}).toward(unit.at, yards)
		}
	}
	return lead.dest.toward(unit.at, yards)
}

// The roots of a*t^2 + 2*b*t + c, the lower one first. One that does not exist is NaN or infinite, which fails the callers'
// checks of its time.
func quadraticRoots(a, b, c float64) [2]float64 {
	if math.Abs(a) < 1e-9 {
		root := -c / (2 * b)
		return [2]float64{root, root}
	}
	root := math.Sqrt(b*b - a*c)
	first, last := (-b-root)/a, (-b+root)/a
	return [2]float64{min(first, last), max(first, last)}
}

// Turns the walks that lead to the enemy, now that it stands or goes elsewhere, and sends its melee attackers after it.
func (target *Target) turned(sim *Simulation) {
	enemy := &target.Unit
	for _, unit := range sim.Raid.AllUnits {
		if walk := unit.movementAction; walk != nil && walk.target == enemy && !walk.IsConsumed() {
			switch {
			case walk.move != nil && walk.move.keepUp(sim):
			case !walk.keepsSpeed:
				unit.UpdatePosition(sim, false)
				unit.redirect(sim, walk, unit.meet(sim, enemy, walk.yards))
			case unit.chasing || walk.move != nil:
				unit.StopMoving(sim) // The walk along with it.
			}
		}
		if unit.CurrentTarget == enemy {
			unit.startChase(sim)
		}
	}
}

// Walks the enemy straight to the spot, in duration or, for 0, at its run speed. It casts and swings on the way. The walk
// under way gives way to it.
func (target *Target) walkTo(sim *Simulation, dest Spot, duration time.Duration) {
	if target.at == dest {
		if target.movementAction != nil {
			target.halt(sim)
			target.arrived(sim)
		}
		return
	}
	if target.movementAction != nil {
		target.movementAction.cancel(sim)
	} else {
		sim.movingUnits = append(sim.movingUnits, &target.Unit)
	}

	way, speed := dest.minus(target.at), target.GetMovementSpeed()
	walk := &MovementAction{src: target.at, dest: dest, startTime: sim.CurrentTime, keepsSpeed: duration > 0}
	if walk.keepsSpeed {
		speed = way.length() / duration.Seconds()
	} else {
		duration = walkTime(way, speed)
	}
	walk.velocity = way.atSpeed(speed)
	walk.NextActionAt = sim.CurrentTime + duration
	walk.OnAction = func(sim *Simulation) {
		if target.movementAction == walk {
			target.UpdatePosition(sim, true)
			target.stopWalk(sim)
			target.arrived(sim)
		}
	}
	target.movementAction = walk
	target.logWalk(sim, walk)
	target.scheduleWalk(sim, walk)
	target.turned(sim)
}

func (target *Target) arrived(sim *Simulation) {
	if target.defaultTarget != nil && !sim.Encounter.isOwn(target) { // An add has come to its tank.
		target.turnTank(sim)
	}
	sim.Encounter.plan.enemyArrived(sim, target)
	sim.Encounter.turnRaidTo(sim, target)
	target.wakeRotations(sim)
}

// Cuts the walk short. The units on their way to the enemy turn to where it stands now.
func (target *Target) halt(sim *Simulation) {
	if target.movementAction != nil {
		target.stopWalk(sim)
		target.turned(sim)
	}
}

// Leaves the enemy where it is now, for a walk at its end or cut short.
func (target *Target) stopWalk(sim *Simulation) {
	if target.movementAction == nil {
		return
	}
	target.movementAction.cancel(sim)
	target.movementAction = nil
	if i := slices.Index(sim.movingUnits, &target.Unit); i != -1 {
		sim.movingUnits = slices.Delete(sim.movingUnits, i, i+1)
	}
	target.logStop(sim)
	sim.scheduleRangeEdge()
}

// Wakes the sim where the walks under way next bring a target into or out of range of an auto attack, an enemy's on its
// tank included, or an enemy over the edge of a watched area. trackRanges, which advance runs, then starts or stops the
// attack.
func (sim *Simulation) scheduleRangeEdge() {
	if !sim.Encounter.spread {
		return
	}
	sim.rangeEdge.Cancel(sim)
	next := sim.Encounter.nextAreaCrossing(sim)
	for _, unit := range sim.AllUnits {
		target := unit.swingsAt()
		if target == nil || target.Type == unit.Type || !unit.IsEnabled() || unit.movementAction == nil && target.movementAction == nil {
			continue
		}
		aa := &unit.AutoAttacks
		if aa.AutoSwingMelee {
			next = min(next, unit.reaches(sim, target, aa.mh.reach()))
		}
		if aa.AutoSwingRanged {
			next = min(next, unit.reaches(sim, target, aa.ranged.MinRange), unit.reaches(sim, target, aa.ranged.reach()))
		}
	}
	if next < NeverExpires {
		sim.rangeEdge.NextActionAt = next
		sim.rangeEdge.OnAction = (*Simulation).passRangeEdge
		sim.AddPendingAction(&sim.rangeEdge)
	}
}

func (sim *Simulation) passRangeEdge() {
	sim.Encounter.crossAreas(sim)
	sim.scheduleRangeEdge()
}

// When the unit and its target next are that many yards apart, or NeverExpires if not before one of their walks ends.
func (unit *Unit) reaches(sim *Simulation, target *Unit, yards float64) time.Duration {
	way, ends := unit.at.minus(target.at), NeverExpires
	var velocity Spot
	if walk := unit.movementAction; walk != nil {
		velocity, ends = walk.velocity, walk.NextActionAt
	}
	if walk := target.movementAction; walk != nil {
		velocity, ends = velocity.minus(walk.velocity), min(ends, walk.NextActionAt)
	}
	return crossing(sim, way, velocity, yards, ends)
}

// When what is at way now and moves at velocity is next that many yards off, a hair late so that the yards read as crossed,
// or NeverExpires if not before the time given.
func crossing(sim *Simulation, way, velocity Spot, yards float64, ends time.Duration) time.Duration {
	speed := velocity.length()
	if speed < 1e-6 { // Side by side, but for a rounding.
		return NeverExpires
	}
	hair := max(1e-6, 2e-6/speed)
	b, c := way.X*velocity.X+way.Y*velocity.Y, way.X*way.X+way.Y*way.Y-yards*yards
	for _, t := range quadraticRoots(speed*speed, b, c) {
		if t > -hair/2 && t+hair < (ends-sim.CurrentTime).Seconds() {
			return sim.CurrentTime + DurationFromSeconds(t+hair)
		}
	}
	return NeverExpires
}
