package core

import (
	"math"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

type MovementAction struct {
	PendingAction
	srcPosition  float64        // starting position
	moveDistance float64        // distance moved, optional
	startTime    time.Duration  // starting time of the movement
	speed        float64        // theoretical movement speed, can be 0
	meleeEdge    *PendingAction // wakes the unit where the walk crosses melee range
	keepsSpeed   bool           // a timed walk, which a movement speed change leaves alone
}

func (action *MovementAction) GetCurrentPosition(sim *Simulation) float64 {
	return action.srcPosition + float64(sim.CurrentTime-action.startTime)*action.speed/float64(time.Second)
}

// The yards between the unit and the target it acts on: an enemy with a distance of its own stands that far from
// every player, wherever the player walks. A pet runs to its target, so it keeps its own distance to any.
func (unit *Unit) DistanceTo(target *Unit) float64 {
	if unit.standsAt > 0 {
		return unit.standsAt
	}
	if target != nil && target.standsAt > 0 && unit.Type != PetUnit {
		return target.standsAt
	}
	return unit.DistanceFromTarget
}

// Whether the target keeps a distance of its own past melee range, so the unit gets no closer to it wherever it walks.
func (unit *Unit) keptFrom(target *Unit) bool {
	return target != nil && target.standsAt > MaxMeleeRange && unit.Type != PetUnit
}

// Whether the unit attacks in melee and not at range.
func (unit *Unit) meleeOnly() bool {
	return unit.AutoAttacks.AutoSwingMelee && !unit.AutoAttacks.AutoSwingRanged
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
			if i := slices.Index(sim.movingUnits, unit); i != -1 {
				sim.movingUnits = slices.Delete(sim.movingUnits, i, i+1)
			}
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
			unit.moveAura.SetStacks(sim, max(int32(unit.DistanceFromTarget), 1))
		},
	})
}

// A walk a spell or a pet's own logic causes, e.g. Charge's.
func (unit *Unit) MoveTo(moveRange float64, sim *Simulation) {
	unit.moveTo(moveRange, sim, false)
}

func (unit *Unit) moveTo(moveRange float64, sim *Simulation, byHand bool) {
	if moveRange == unit.DistanceFromTarget {
		return
	}

	unit.UpdatePosition(sim, false)
	moveDistance := moveRange - unit.DistanceFromTarget
	registerMovementAction(unit, sim, unit.GetMovementSpeed()*TernaryFloat64(moveDistance < 0, -1., 1.), sim.CurrentTime+walkTime(moveDistance, unit.GetMovementSpeed()), moveDistance, byHand)
}

// In whole milliseconds. The walk's end puts the unit on its destination.
func walkTime(distance, speed float64) time.Duration {
	return time.Duration(math.Abs(distance)/speed*1000) * time.Millisecond
}

// A timed walk a spell or a pet's own logic causes.
func (unit *Unit) MoveDuration(duration time.Duration, sim *Simulation) {
	unit.moveDuration(duration, sim, false)
}

// A timed walk the player starts: the rotation's Move Duration or the encounter's movement.
func (unit *Unit) MoveDurationByHand(duration time.Duration, sim *Simulation) {
	unit.moveDuration(duration, sim, true)
}

func (unit *Unit) moveDuration(duration time.Duration, sim *Simulation, byHand bool) {
	if duration == 0 {
		return
	}

	unit.UpdatePosition(sim, false)
	registerMovementAction(unit, sim, 0., sim.CurrentTime+duration, 0, byHand)
}

// Walks the unit to moveRange in duration, at the speed that takes instead of its run speed.
func (unit *Unit) MoveToOver(moveRange float64, duration time.Duration, sim *Simulation) {
	if moveRange == unit.DistanceFromTarget {
		return
	}

	unit.UpdatePosition(sim, false)
	moveDistance := moveRange - unit.DistanceFromTarget
	registerMovementAction(unit, sim, moveDistance/duration.Seconds(), sim.CurrentTime+duration, moveDistance, false)
	unit.movementAction.keepsSpeed = true
}

func (unit *Unit) UpdatePosition(sim *Simulation, isFinal bool) {
	if !unit.Moving {
		return
	}

	oldDist := unit.DistanceFromTarget
	if isFinal && unit.movementAction.moveDistance != 0 {
		unit.DistanceFromTarget = unit.movementAction.srcPosition + unit.movementAction.moveDistance
	} else {
		unit.DistanceFromTarget = unit.movementAction.GetCurrentPosition(sim)
	}
	if oldDist == unit.DistanceFromTarget {
		return
	}

	unit.OnMovement(sim, unit.DistanceFromTarget, MovementUpdate)

	unit.AutoAttacks.updateRange(sim)

	yards := max(int32(unit.DistanceFromTarget), 1) // never set to 0 yards as we deactivate the aura
	if yards != unit.moveAura.GetStacks() {
		unit.moveAura.SetStacks(sim, yards)
	}
}

// Whether the unit runs a channel that starting to walk ends.
func (unit *Unit) walkEndsChannel() bool {
	return unit.ChanneledDot != nil && unit.ChanneledDot.Spell.needsStandingStill(0)
}

// Ends the walk under way where the unit is now.
func (unit *Unit) StopMoving(sim *Simulation) {
	if !unit.Moving {
		return
	}

	unit.UpdatePosition(sim, false)
	unit.movementAction.cancel(sim)
	unit.moveAura.Deactivate(sim)
	unit.logStop(sim)

	unit.OnMovement(sim, unit.DistanceFromTarget, MovementEnd)
}

func (unit *Unit) FinalizeMovement(sim *Simulation) {
	if !unit.Moving {
		return
	}

	unit.UpdatePosition(sim, true)
	unit.moveAura.Deactivate(sim)
	unit.logStop(sim)

	unit.OnMovement(sim, unit.DistanceFromTarget, MovementEnd)
}

func (unit *Unit) logStop(sim *Simulation) {
	if sim.Log != nil {
		unit.Log(sim, "Stopped walking at %.2f yards", unit.DistanceFromTarget)
	}
}

func registerMovementAction(unit *Unit, sim *Simulation, speed float64, endTime time.Duration, moveDistance float64, byHand bool) {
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
		startTime:    sim.CurrentTime,
		speed:        speed,
		srcPosition:  unit.DistanceFromTarget,
		moveDistance: moveDistance,
	}

	movementAction.NextActionAt = endTime
	movementAction.OnAction = func(sim *Simulation) {
		unit.FinalizeMovement(sim)
	}

	// The results page's movement view draws each walk from this line and the stop that ends it.
	if sim.Log != nil {
		unit.logWalk(sim, &movementAction)
	}
	if unit.walkEndsChannel() {
		channel := unit.ChanneledDot
		channel.stopTicking(sim)
		channel.Deactivate(sim)
	}
	unit.OnMovement(sim, unit.DistanceFromTarget, MovementStart)
	unit.movementAction = &movementAction
	unit.scheduleWalk(sim, &movementAction)
}

func (unit *Unit) logWalk(sim *Simulation, walk *MovementAction) {
	unit.Log(sim, "Walking from %.2f to %.2f yards over %.3fs", walk.srcPosition, walk.srcPosition+walk.moveDistance, (walk.NextActionAt - sim.CurrentTime).Seconds())
}

func (unit *Unit) scheduleWalk(sim *Simulation, walk *MovementAction) {
	sim.AddPendingAction(&walk.PendingAction)

	// Every event sees the current position, but a melee swing has to start or stop where the walk
	// crosses melee range even when nothing else happens there, so the walk wakes the unit on the line.
	// A ranged auto needs no wake, as it never fires on the move.
	walk.meleeEdge = nil
	edge, src, dest := unit.AutoAttacks.mh.MaxRange, walk.srcPosition, walk.srcPosition+walk.moveDistance
	if unit.AutoAttacks.AutoSwingMelee && walk.speed != 0 && edge != dest && (edge-src)*(edge-dest) <= 0 {
		walk.meleeEdge = &PendingAction{
			// A hair past the line, as standing on it is still in range.
			NextActionAt: sim.CurrentTime + DurationFromSeconds((edge-src)/walk.speed) + time.Microsecond,
			OnAction:     func(sim *Simulation) {}, // advance moves the unit there
		}
		sim.AddPendingAction(walk.meleeEdge)
	}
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

type MovementCallback func(sim *Simulation, position float64, kind MovementUpdateType)

func (unit *Unit) RegisterMovementCallback(callback MovementCallback) {
	unit.movementCallbacks = append(unit.movementCallbacks, callback)
}

func (unit *Unit) OnMovement(sim *Simulation, position float64, kind MovementUpdateType) {
	for _, movementCallback := range unit.movementCallbacks {
		movementCallback(sim, position, kind)
	}
}

func (unit *Unit) MultiplyMovementSpeed(sim *Simulation, amount float64) {
	oldMultiplier := unit.PseudoStats.MovementSpeedMultiplier
	oldSpeed := unit.GetMovementSpeed()
	unit.PseudoStats.MovementSpeedMultiplier *= amount
	if sim.Log != nil {
		unit.Log(sim, "[DEBUG] Movement speed changed from %.2f (%.2f%%) to %.2f (%.2f%%)", oldSpeed, (oldMultiplier-1)*100.0, unit.GetMovementSpeed(), (unit.PseudoStats.MovementSpeedMultiplier-1)*100.0)
	}

	// A walk under way keeps its destination and covers the rest at the new speed. It stays the same MovementAction,
	// since a Move that re-checks lets go of a walk that was replaced. A timed walk keeps its own speed.
	if walk := unit.movementAction; walk != nil && walk.speed != 0 && !walk.keepsSpeed {
		unit.UpdatePosition(sim, false)
		walk.cancel(sim)

		dest, speed := walk.srcPosition+walk.moveDistance, unit.GetMovementSpeed()
		walk.startTime = sim.CurrentTime
		walk.srcPosition = unit.DistanceFromTarget
		walk.moveDistance = dest - walk.srcPosition
		walk.speed = math.Copysign(speed, walk.speed)
		walk.NextActionAt = sim.CurrentTime + walkTime(walk.moveDistance, speed)
		if sim.Log != nil {
			unit.logWalk(sim, walk)
		}
		unit.scheduleWalk(sim, walk)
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
