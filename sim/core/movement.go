package core

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// A place on the ground in yards. The boss starts at the zero Spot, a player on the X axis at his start distance.
type Spot struct{ X, Y float64 }

func (spot Spot) plus(way Spot) Spot {
	return Spot{spot.X + way.X, spot.Y + way.Y}
}

func (spot Spot) minus(from Spot) Spot {
	return Spot{spot.X - from.X, spot.Y - from.Y}
}

// The way at that many yards per second. One of no length counts as along +X.
func (way Spot) atSpeed(speed float64) Spot {
	if way.Y == 0 {
		return Spot{X: math.Copysign(speed, way.X)}
	}
	yards := way.length()
	return Spot{way.X / yards * speed, way.Y / yards * speed}
}

func (way Spot) length() float64 {
	return math.Hypot(way.X, way.Y)
}

// Along X to one at X 0, as every enemy is until the encounter spreads them, the yards are X to the last bit.
func (spot Spot) yardsTo(other Spot) float64 {
	if spot.Y == other.Y && other.X == 0 {
		return math.Abs(spot.X)
	}
	return spot.yardsAcross(other)
}

// To a millionth, so a walk to 13.19 yd reads 13.19 at its end and not a hair more.
func (spot Spot) yardsAcross(other Spot) float64 {
	return math.Round(spot.minus(other).length()*1e6) / 1e6
}

// Whether the spot is that many yards from the other, but for yardsAcross's rounding.
func (spot Spot) isAway(yards float64, other Spot) bool {
	if spot.Y == other.Y && other.X == 0 {
		return math.Abs(spot.X) == yards
	}
	return math.Abs(spot.yardsAcross(other)-yards) <= 1e-6
}

// The spot that many yards from this one, on the side of from. With both on one spot that is the side players start on.
func (spot Spot) toward(from Spot, yards float64) Spot {
	if spot.Y == from.Y {
		if from.X < spot.X {
			yards = -yards
		}
		return Spot{spot.X + yards, spot.Y}
	}
	way := from.minus(spot)
	share := yards / way.length()
	return Spot{spot.X + way.X*share, spot.Y + way.Y*share}
}

// Where the yards to the target count from.
func (unit *Unit) spotOf(target *Unit) Spot {
	if target != nil && target.Type == EnemyUnit {
		return target.at
	}
	return unit.spotOfFriend(target)
}

// A raid unit's yards to a friend are its own to the enemy it is on, or to where the boss starts without one. An enemy
// reaches its tank from anywhere until the encounter spreads the enemies, and a target dummy even then.
func (unit *Unit) spotOfFriend(target *Unit) Spot {
	if unit.Type == EnemyUnit {
		if target != nil && !target.standsNowhere && unit.Env.Encounter.spread {
			return target.at
		}
		return unit.at
	}
	if enemy := unit.CurrentTarget; enemy != nil && enemy.Type == EnemyUnit {
		return enemy.at
	}
	return Spot{}
}

type MovementAction struct {
	PendingAction
	src        Spot                   // where the unit was at startTime
	dest       Spot                   // where the walk ends, src for a walk in place
	startTime  time.Duration          // the walk's start, or the last speed change on the way
	velocity   Spot                   // yards per second, none for a walk in place
	target     *Unit                  // whom the walk leads to, nil for a walk in place, a planned move's run and an enemy's
	yards      float64                // how far from the target it leads
	meleeEdge  *PendingAction         // wakes the unit where the walk crosses melee range
	keepsSpeed bool                   // a timed walk, which a movement speed change leaves alone
	move       *APLActionMove         // the rotation's Move that re-checks it, nil for any other walk
	then       func(*Simulation) bool // a planned move's next step at the walk's end, nil for any other walk; true once it has the unit walk on
}

func (action *MovementAction) GetCurrentPosition(sim *Simulation) Spot {
	elapsed := float64(sim.CurrentTime - action.startTime)
	return Spot{
		action.src.X + elapsed*action.velocity.X/float64(time.Second),
		action.src.Y + elapsed*action.velocity.Y/float64(time.Second),
	}
}

// The yards between the unit and the target it acts on. Until the encounter spreads the enemies, each of them stands on the
// zero Spot and everyone else on the X axis, at X 0 or above. Kept small enough to inline into the range checks.
func (unit *Unit) DistanceTo(target *Unit) float64 {
	if unit.Env.Encounter.spread {
		return unit.spreadDistanceTo(target)
	}
	return unit.at.X
}

func (unit *Unit) spreadDistanceTo(target *Unit) float64 {
	return unit.at.yardsTo(unit.spotOf(target))
}

// The yards from the spot to the unit's target. An enemy's walks are told in yards from the first player.
func (unit *Unit) targetYardsFrom(spot Spot) float64 {
	if unit.Type == EnemyUnit {
		return spot.yardsTo(unit.Env.Raid.AllPlayerUnits[0].at)
	}
	return spot.yardsTo(unit.spotOf(unit.CurrentTarget))
}

// At construction as well as at each reset: a prepull action times itself by a missile's travel time before the first one.
func (unit *Unit) standAtStart() {
	unit.at = Spot{X: unit.StartDistanceFromTarget}
	if unit.Type == EnemyUnit {
		unit.movementAction = nil // A raid unit's ends with its Movement aura.
	}
}

// Puts the unit on the spot at once.
func (unit *Unit) standOn(sim *Simulation, spot Spot) {
	if !sim.Encounter.spread {
		unit.at = spot
		return
	}
	sim.trackRanges(func() { unit.at = spot })
	sim.scheduleRangeEdge()
	unit.logStand(sim)
}

// The results page's movement view draws a unit that stands still from this line.
func (unit *Unit) logStand(sim *Simulation) {
	if sim.Log != nil && sim.Encounter.spread {
		unit.Log(sim, "Stands at (%.2f, %.2f)", unit.at.X, unit.at.Y)
	}
}

// Puts the unit that many yards from its target at once, on the side it stands on.
func (unit *Unit) StandAt(sim *Simulation, yards float64) {
	unit.standOn(sim, unit.spotOf(unit.CurrentTarget).toward(unit.at, yards))
}

func (unit *Unit) StandBeside(sim *Simulation, other *Unit) {
	unit.standOn(sim, other.at)
}

// Where the unit stands, for what it leaves there.
func (unit *Unit) StandsOn() Spot {
	return unit.at
}

// Whether the unit fights in melee and not at range. A Holy paladin swings at what is in his reach, but heals from where he
// stands.
func (unit *Unit) meleeOnly() bool {
	aa := &unit.AutoAttacks
	return aa.AutoSwingMelee && !aa.AutoSwingRanged && aa.character.Spec != proto.Spec_SpecHolyPaladin
}

func (unit *Unit) initMovement() {
	unit.moveAura = unit.GetOrRegisterAura(Aura{
		Label:     "Movement",
		ActionID:  ActionID{OtherID: proto.OtherAction_OtherActionMove},
		Duration:  NeverExpires,
		MaxStacks: 100,

		OnGain: func(aura *Aura, sim *Simulation) {
			unit.Moving = true
			sim.movingUnits = append(sim.movingUnits, unit)
			unit.AutoAttacks.cancelRangedWindup(sim)
		},
		OnExpire: func(aura *Aura, sim *Simulation) {
			unit.Moving = false
			sim.dropWalker(unit)
			unit.movementAction = nil
			unit.AutoAttacks.resumeHeldRangedSwing(sim)
		},
	})

	unit.moveSpell = unit.GetOrRegisterSpell(SpellConfig{
		ActionID:     ActionID{OtherID: proto.OtherAction_OtherActionMove},
		Flags:        SpellFlagMeleeMetrics,
		MetricSplits: 2, // 0 for the walks the player starts by hand, 1 for those a spell or a pet's own logic causes.

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			unit.moveAura.Activate(sim)
			unit.moveAura.SetStacks(sim, max(int32(unit.targetYardsFrom(unit.at)), 1))
		},
	})
}

// A walk a spell or a pet's own logic causes, e.g. Charge's, straight to that many yards from the target.
func (unit *Unit) MoveTo(target *Unit, yards float64, sim *Simulation) {
	unit.moveTo(target, yards, sim, false)
}

func (unit *Unit) moveTo(target *Unit, yards float64, sim *Simulation, byHand bool) {
	if unit.inPlace(target, yards) {
		return
	}

	unit.UpdatePosition(sim, false)
	unit.runTo(sim, unit.meet(sim, target, yards), byHand)
	unit.movementAction.target, unit.movementAction.yards = target, yards
}

func (unit *Unit) runTo(sim *Simulation, dest Spot, byHand bool) {
	way, speed := dest.minus(unit.at), unit.GetMovementSpeed()
	registerMovementAction(unit, sim, way.atSpeed(speed), sim.CurrentTime+walkTime(way, speed), dest, byHand)
}

// Whether a walk to that many yards from the target leads nowhere: the unit stands there, or where a walking target will be
// that far from it.
func (unit *Unit) inPlace(target *Unit, yards float64) bool {
	if target != nil && target.Type == EnemyUnit {
		return unit.at.isAway(yards, target.headedFor())
	}
	return unit.at.isAway(yards, unit.spotOf(target))
}

// In whole milliseconds. The walk's end puts the unit on its destination.
func walkTime(way Spot, speed float64) time.Duration {
	return time.Duration(way.length()/speed*1000) * time.Millisecond
}

// A timed walk a spell or a pet's own logic causes.
func (unit *Unit) MoveDuration(duration time.Duration, sim *Simulation) {
	unit.moveDuration(duration, sim, false)
}

// A timed walk the player starts by hand: the rotation's Move Duration, or a run with an enemy it tanks.
func (unit *Unit) MoveDurationByHand(duration time.Duration, sim *Simulation) {
	unit.moveDuration(duration, sim, true)
}

func (unit *Unit) moveDuration(duration time.Duration, sim *Simulation, byHand bool) {
	if duration == 0 {
		return
	}

	unit.UpdatePosition(sim, false)
	registerMovementAction(unit, sim, Spot{}, sim.CurrentTime+duration, unit.at, byHand)
}

// Walks the unit to that many yards from the target in duration, at the speed that takes instead of its run speed.
func (unit *Unit) MoveToOver(target *Unit, yards float64, duration time.Duration, sim *Simulation) {
	spot := unit.spotOf(target)
	if unit.at.isAway(yards, spot) {
		return
	}

	unit.UpdatePosition(sim, false)
	dest := spot.toward(unit.at, yards)
	way := dest.minus(unit.at)
	velocity := Spot{way.X / duration.Seconds(), way.Y / duration.Seconds()}
	registerMovementAction(unit, sim, velocity, sim.CurrentTime+duration, dest, false)
	unit.movementAction.target, unit.movementAction.yards = target, yards
	unit.movementAction.keepsSpeed = true
}

func (unit *Unit) UpdatePosition(sim *Simulation, isFinal bool) {
	if unit.movementAction == nil {
		return
	}

	spot := unit.movementAction.dest
	if !isFinal {
		spot = unit.movementAction.GetCurrentPosition(sim)
	}
	if spot == unit.at {
		return
	}
	if sim.Encounter.spread {
		sim.trackRanges(func() { unit.at = spot })
		unit.afterStep(sim)
		return
	}

	unit.at = spot
	unit.OnMovement(sim, MovementUpdate)

	unit.AutoAttacks.updateRange(sim)
	unit.updateMoveStacks(sim)
}

func (unit *Unit) afterStep(sim *Simulation) {
	if unit.Type != EnemyUnit {
		unit.OnMovement(sim, MovementUpdate)
		unit.updateMoveStacks(sim)
	}
}

// Moves every walking unit to where it is now. Once the encounter spreads the enemies, all of them step before the ranges
// are read, since a unit and its target may walk together.
func (sim *Simulation) stepWalks() {
	if !sim.Encounter.spread {
		for i := 0; i < len(sim.movingUnits); i++ {
			sim.movingUnits[i].UpdatePosition(sim, false)
		}
		return
	}
	sim.trackRanges(func() {
		for _, unit := range sim.movingUnits {
			unit.at = unit.movementAction.GetCurrentPosition(sim)
		}
	})
	for i := 0; i < len(sim.movingUnits); i++ {
		sim.movingUnits[i].afterStep(sim)
	}
}

func (sim *Simulation) dropWalker(unit *Unit) {
	if i := slices.Index(sim.movingUnits, unit); i != -1 {
		sim.movingUnits = slices.Delete(sim.movingUnits, i, i+1)
	}
}

func (unit *Unit) updateMoveStacks(sim *Simulation) {
	yards := max(int32(unit.DistanceTo(unit.CurrentTarget)), 1) // never set to 0 yards as we deactivate the aura
	if yards != unit.moveAura.GetStacks() {
		unit.moveAura.SetStacks(sim, yards)
	}
}

// The end of the walk under way, 0 without one.
func (unit *Unit) WalkEndsAt() time.Duration {
	if unit.movementAction == nil {
		return 0
	}
	return unit.movementAction.NextActionAt
}

// Whether the unit is in a hardcast it cannot walk during.
func (unit *Unit) rootedByHardcast(sim *Simulation) bool {
	return unit.Hardcast.Expires > sim.CurrentTime && !unit.Hardcast.CanMove
}

// Whether the unit runs a channel that starting to walk ends.
func (unit *Unit) walkEndsChannel() bool {
	return unit.ChanneledDot != nil && unit.ChanneledDot.Spell.needsStandingStill(0)
}

// Ends the walk under way where the unit is now, on its destination if the walk is due to end now.
func (unit *Unit) StopMoving(sim *Simulation) {
	if !unit.Moving {
		return
	}

	unit.UpdatePosition(sim, unit.movementAction.NextActionAt <= sim.CurrentTime)
	unit.movementAction.cancel(sim)
	unit.moveAura.Deactivate(sim)
	unit.logStop(sim)
	sim.scheduleRangeEdge()

	unit.OnMovement(sim, MovementEnd)
}

func (unit *Unit) FinalizeMovement(sim *Simulation) {
	if !unit.Moving {
		return
	}

	unit.UpdatePosition(sim, true)
	unit.moveAura.Deactivate(sim)
	unit.logStop(sim)
	sim.scheduleRangeEdge()

	unit.OnMovement(sim, MovementEnd)
	unit.chase(sim)
}

func (unit *Unit) logStop(sim *Simulation) {
	if sim.Log != nil {
		unit.Log(sim, "Stopped walking at %.2f yards", unit.targetYardsFrom(unit.at))
		unit.logStand(sim)
	}
}

func registerMovementAction(unit *Unit, sim *Simulation, velocity Spot, endTime time.Duration, dest Spot, byHand bool) {
	if unit.movementAction != nil {
		unit.movementAction.cancel(sim)
	} else {
		// SetMetricsSplit would tag the action id the log records, and the timeline draws every walk
		// from those casts in one Moving row.
		unit.moveSpell.recordInSplit(TernaryInt32(byHand, 0, 1))
		// A walk by hand from standing is one press. Turning a walk under way is none.
		if unit.moveSpell.Cast(sim, unit.CurrentTarget) && byHand {
			unit.moveSpell.CountManualCast(unit.CurrentTarget)
		}
	}

	movementAction := MovementAction{
		src:       unit.at,
		dest:      dest,
		velocity:  velocity,
		startTime: sim.CurrentTime,
	}

	movementAction.NextActionAt = endTime
	movementAction.OnAction = func(sim *Simulation) {
		if unit.movementAction != &movementAction { // Replaced at the instant it ends.
			return
		}
		if move := movementAction.move; move != nil {
			unit.UpdatePosition(sim, true)
			if move.keepUp(sim) {
				return
			}
		}
		if movementAction.then != nil {
			unit.UpdatePosition(sim, true)
			if movementAction.then(sim) {
				return
			}
		}
		unit.FinalizeMovement(sim)
	}

	unit.logWalk(sim, &movementAction)
	if unit.walkEndsChannel() {
		channel := unit.ChanneledDot
		channel.stopTicking(sim)
		channel.Deactivate(sim)
	}
	unit.OnMovement(sim, MovementStart)
	unit.movementAction = &movementAction
	unit.scheduleWalk(sim, &movementAction)
}

// The results page's movement view draws each walk from this line and the stop that ends it.
func (unit *Unit) logWalk(sim *Simulation, walk *MovementAction) {
	if sim.Log == nil {
		return
	}
	spots := ""
	if sim.Encounter.spread {
		spots = fmt.Sprintf(", (%.2f, %.2f) to (%.2f, %.2f)", walk.src.X, walk.src.Y, walk.dest.X, walk.dest.Y)
	}
	unit.Log(sim, "Walking from %.2f to %.2f yards over %.3fs%s", unit.targetYardsFrom(walk.src), unit.targetYardsFrom(walk.dest), (walk.NextActionAt - sim.CurrentTime).Seconds(), spots)
}

func (unit *Unit) scheduleWalk(sim *Simulation, walk *MovementAction) {
	sim.AddPendingAction(&walk.PendingAction)
	if sim.Encounter.spread {
		sim.scheduleRangeEdge()
		return
	}

	// Every event sees the current position, but a melee swing has to start or stop where the walk
	// crosses melee range even when nothing else happens there, so the walk wakes the unit on the line.
	// A ranged auto needs no wake, as it never fires on the move.
	walk.meleeEdge = nil
	edge, src, dest := unit.AutoAttacks.mh.MaxRange, unit.targetYardsFrom(walk.src), unit.targetYardsFrom(walk.dest)
	if unit.AutoAttacks.AutoSwingMelee && walk.velocity != (Spot{}) && edge != dest && (edge-src)*(edge-dest) <= 0 {
		walk.meleeEdge = &PendingAction{
			// A hair past the line, as standing on it is still in range.
			NextActionAt: sim.CurrentTime + DurationFromSeconds((edge-src)/math.Copysign(walk.velocity.length(), dest-src)) + time.Microsecond,
			OnAction:     func(sim *Simulation) {}, // advance moves the unit there
		}
		sim.AddPendingAction(walk.meleeEdge)
	}
}

// Turns a run under way to dest, from where the unit is and at its speed now. It stays the same MovementAction, since a Move
// that re-checks lets go of a walk that something else replaced.
func (unit *Unit) redirect(sim *Simulation, walk *MovementAction, dest Spot) {
	walk.cancel(sim)

	way, speed := dest.minus(unit.at), unit.GetMovementSpeed()
	walk.startTime = sim.CurrentTime
	walk.src, walk.dest = unit.at, dest
	walk.velocity = way.atSpeed(speed)
	walk.NextActionAt = sim.CurrentTime + walkTime(way, speed)
	unit.logWalk(sim, walk)
	unit.scheduleWalk(sim, walk)
}

func (action *MovementAction) cancel(sim *Simulation) {
	action.Cancel(sim)
	if action.meleeEdge != nil {
		action.meleeEdge.Cancel(sim)
	}
}

type MovementUpdateType byte

const (
	MovementStart = iota
	MovementUpdate
	MovementEnd
)

type MovementCallback func(sim *Simulation, kind MovementUpdateType)

func (unit *Unit) RegisterMovementCallback(callback MovementCallback) {
	unit.movementCallbacks = append(unit.movementCallbacks, callback)
}

func (unit *Unit) OnMovement(sim *Simulation, kind MovementUpdateType) {
	for _, movementCallback := range unit.movementCallbacks {
		movementCallback(sim, kind)
	}
}

func (unit *Unit) MultiplyMovementSpeed(sim *Simulation, amount float64) {
	oldMultiplier := unit.PseudoStats.MovementSpeedMultiplier
	oldSpeed := unit.GetMovementSpeed()
	unit.PseudoStats.MovementSpeedMultiplier *= amount
	if sim.Log != nil {
		unit.Log(sim, "[DEBUG] Movement speed changed from %.2f (%.2f%%) to %.2f (%.2f%%)", oldSpeed, (oldMultiplier-1)*100.0, unit.GetMovementSpeed(), (unit.PseudoStats.MovementSpeedMultiplier-1)*100.0)
	}

	// A walk under way keeps its destination and covers the rest at the new speed. A walk whose end is running now is over:
	// queued again, its end would finish the next walk. A timed walk keeps its own speed.
	if walk := unit.movementAction; walk != nil && walk.velocity != (Spot{}) && !walk.keepsSpeed && !walk.IsConsumed() {
		unit.UpdatePosition(sim, false)
		unit.redirect(sim, walk, walk.dest)
	}
}

// Returns the units current movement speed in yards / second
func (unit *Unit) GetMovementSpeed() float64 {
	if unit.Type == PlayerUnit {
		return 7. * unit.PseudoStats.MovementSpeedMultiplier
	}

	return 8. * unit.PseudoStats.MovementSpeedMultiplier
}

func (unit *Unit) NewPassiveMovementSpeedAura(label string, actionID ActionID, multiplier float64) *Aura {
	aura := MakePermanent(unit.GetOrRegisterAura(Aura{
		Label:    label,
		ActionID: actionID,
	}))

	aura.NewPassiveMovementSpeedEffect(multiplier)

	return aura
}

func (aura *Aura) NewPassiveMovementSpeedEffect(multiplier float64) *ExclusiveEffect {
	return aura.newExclusiveMovementSpeedEffect("PassiveMovementSpeed", multiplier)
}

func (aura *Aura) NewActiveMovementSpeedEffect(multiplier float64) *ExclusiveEffect {
	return aura.newExclusiveMovementSpeedEffect("ActiveMovementSpeed", multiplier)
}

// Only the highest speed in a category applies, and the auras under it stay up: one that is outbid
// takes over again when the higher one ends.
func (aura *Aura) newExclusiveMovementSpeedEffect(categoryKey string, multiplier float64) *ExclusiveEffect {
	return aura.NewExclusiveEffect(categoryKey, false, ExclusiveEffect{
		Priority: multiplier,
		OnGain: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.MultiplyMovementSpeed(sim, 1+multiplier)
		},
		OnExpire: func(ee *ExclusiveEffect, sim *Simulation) {
			ee.Aura.Unit.MultiplyMovementSpeed(sim, 1.0/(1+multiplier))
		},
	})
}
