package core

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// A move of the plan with this iteration's start times.
type planMove struct {
	config        *proto.PlanMove
	skipped       bool
	occurrences   planOccurrences
	delayed       []PendingAction // Per player: the run out that waits for a hardcast or a walk to another range.
	delayedQueued []bool
	back          []PendingAction // Per player: the run back.
	left          []Spot          // Per player: where it ran out from.
}

// Builds the moves' occurrence buffers and actions once, with the environment.
func (plan *encounterPlan) registerMoves(env *Environment) {
	players := env.Raid.AllPlayerUnits
	plan.walks = make([]*MovementAction, len(players))
	for index, config := range plan.config.Moves {
		move := &planMove{config: config}
		if config.Yards <= 0 {
			move.skipped = true
			plan.constructNotes = append(plan.constructNotes, fmt.Sprintf("move %d runs out no yards; skipped.", index+1))
		}
		move.occurrences = newPlanOccurrences(maxOccurrences(config.At, config.Repeat), ActionPriorityDOT+1, func(sim *Simulation) { plan.runMove(sim, move) })
		move.delayed = make([]PendingAction, len(players))
		move.delayedQueued = make([]bool, len(players))
		move.back = make([]PendingAction, len(players))
		move.left = make([]Spot, len(players))
		for i, player := range players {
			move.delayed[i] = PendingAction{
				OnAction: func(sim *Simulation) {
					move.delayedQueued[i] = false
					plan.runOutOrWait(sim, move, i, player)
				},
			}
			move.back[i] = PendingAction{
				Priority: ActionPriorityPrePull + 1, // Before the rotation looks at the end of a hardcast it waited for.
				OnAction: func(sim *Simulation) { plan.runBackOrWait(sim, move, i, player) },
			}
		}
		plan.moves = append(plan.moves, move)
	}
}

func (plan *encounterPlan) scheduleMoves(sim *Simulation) {
	clear(plan.walks)
	for _, move := range plan.moves {
		clear(move.delayedQueued)
		if !move.skipped {
			move.occurrences.schedule(sim, plan, move.config.At, move.config.Repeat)
		}
	}
	plan.updateMoveLookahead(sim)
}

// Sends every player of the raid out for the move, and queues the move's next occurrence. A player who is out or whose run
// is still queued from an earlier occurrence takes that run only.
func (plan *encounterPlan) runMove(sim *Simulation, move *planMove) {
	move.occurrences.advance(sim)
	plan.updateMoveLookahead(sim)

	for i, player := range sim.Raid.AllPlayerUnits {
		plan.runOutOrWait(sim, move, i, player)
	}
}

// Sends the player out now, or as what he waits for ends: a hardcast that cannot move, or a walk to another range, such as a
// melee player's approach, which a run out would turn around. A walk along with his target does not hold him. A channel ends.
func (plan *encounterPlan) runOutOrWait(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	var waitUntil time.Duration
	var priority ActionPriority
	switch {
	case player.heldOut:
		return
	case player.Hardcast.Expires > sim.CurrentTime && !player.Hardcast.CanMove:
		waitUntil, priority = player.Hardcast.Expires, ActionPriorityPrePull+1
	case player.movementAction != nil && player.movementAction.velocity != (Spot{}) && !player.walksAlong():
		// Below the walk's own end at the same time, so the walk arrives and ends first.
		waitUntil, priority = player.movementAction.NextActionAt, ActionPriorityLow
	default:
		plan.runOut(sim, move, playerIndex, player)
		return
	}
	if !move.delayedQueued[playerIndex] {
		move.delayedQueued[playerIndex] = true
		move.delayed[playerIndex].NextActionAt, move.delayed[playerIndex].Priority = waitUntil, priority
		sim.AddPendingAction(&move.delayed[playerIndex])
	}
}

// Runs the player the move's yards straight away from his target and keeps him there for its seconds. An enemy on him that he
// reaches runs along, so he walks in place for as long as he would run.
func (plan *encounterPlan) runOut(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	move.left[playerIndex] = player.at
	player.missedAdds = player.missedAdds[:0]
	if player.tanksItsTarget() {
		player.MoveDurationByHand(move.runTime(player), sim)
		walk := player.movementAction
		plan.walks[playerIndex] = walk
		walk.then = func(sim *Simulation) bool {
			plan.runBack(sim, move, playerIndex, player)
			return player.movementAction != walk
		}
		return
	}

	player.heldOut = true
	spot := player.spotOf(player.CurrentTarget)
	player.runTo(sim, spot.toward(player.at, spot.yardsAcross(player.at)+move.config.Yards), true)
	out := player.movementAction
	plan.walks[playerIndex] = out
	out.then = func(sim *Simulation) bool {
		if move.config.Seconds <= 0 {
			plan.runBack(sim, move, playerIndex, player)
			return player.movementAction != out
		}
		move.back[playerIndex].NextActionAt = sim.CurrentTime + DurationFromSeconds(move.config.Seconds)
		sim.AddPendingAction(&move.back[playerIndex])
		return false
	}
}

func (plan *encounterPlan) runBackOrWait(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	if player.Hardcast.Expires > sim.CurrentTime && !player.Hardcast.CanMove {
		move.back[playerIndex].NextActionAt = player.Hardcast.Expires
		sim.AddPendingAction(&move.back[playerIndex])
		return
	}
	plan.runBack(sim, move, playerIndex, player)
}

// Runs the player back to where he stood, or a melee player to his target if that is out of his reach from there: it has
// walked off, or he was still on his way in. A rotation that waits to be in range would wait forever otherwise.
func (plan *encounterPlan) runBack(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	left := move.left[playerIndex]
	player.takeUpMissedAdd(sim, left) // Before he sets off, so that he runs and charges to it.
	player.heldOut = false
	target := player.CurrentTarget
	// Without distances nobody runs after a target that comes back, so he goes to where one that is down stood.
	follows := player.meleeOnly() && target != nil && (target.IsEnabled() || !sim.Encounter.spread)
	player.chasing = follows && sim.Encounter.spread
	if follows && left.yardsTo(target.headedFor()) > MaxMeleeRange {
		player.MoveTo(target, chaseYards, sim)
	} else if player.at != left {
		player.runTo(sim, left, true)
	}
	back := player.movementAction
	plan.walks[playerIndex] = back
	if back != nil && back.NextActionAt > sim.CurrentTime {
		back.then = func(sim *Simulation) bool {
			player.takeUpMissedAdd(sim, player.at)
			if target := player.CurrentTarget; target != nil && target.IsEnabled() {
				sim.Encounter.returnStrandedRaid(sim) // He may have taken a target out there that he does not reach from here.
			}
			for _, target := range sim.Encounter.AllTargets {
				sim.Encounter.turnToAttackFirst(sim, player, target)
			}
			return player.movementAction != back
		}
	}
}

// Whether a move of the plan has the raid's player of the index out now, up to the end of his run back. A run that something
// else replaced, such as Charge, is over. One due to end now is too, though its end may still be queued.
func (plan *encounterPlan) movedOut(sim *Simulation, playerIndex int) bool {
	player, walk := sim.Raid.AllPlayerUnits[playerIndex], plan.walks[playerIndex]
	return player.heldOut || walk != nil && walk == player.movementAction && sim.CurrentTime < walk.NextActionAt
}

// How long the player runs, out and back.
func (move *planMove) runTime(player *Unit) time.Duration {
	return DurationFromSeconds(2 * move.config.Yards / player.GetMovementSpeed())
}

func (move *planMove) duration(player *Unit) time.Duration {
	if player.tanksItsTarget() {
		return move.runTime(player)
	}
	return move.runTime(player) + DurationFromSeconds(max(move.config.Seconds, 0))
}

// Whether the enemy the unit is on attacks the unit, a tank swap included, and is in its reach.
func (unit *Unit) tanksItsTarget() bool {
	target := unit.CurrentTarget
	return target != nil && target.Type == EnemyUnit && target.swingsAt() == unit && unit.inReach(target)
}

// Whether the unit walks at the side of a target on its way that it does not tank, on its own or by a Move that re-checks. A
// tank's move waits for the end of that walk, since a walk in place would leave him behind.
func (unit *Unit) walksAlong() bool {
	walk, target := unit.movementAction, unit.CurrentTarget
	return (unit.chasing || walk.move != nil) && walk.keepsSpeed && walk.target == target && target.swingsAt() != unit
}

// Turns a tank to the last add that came to him while a move had him out, of those he reaches from the spot.
func (unit *Unit) takeUpMissedAdd(sim *Simulation, from Spot) {
	for _, add := range slices.Backward(unit.missedAdds) {
		if add.IsEnabled() && from.yardsTo(add.at) <= unit.attackReach() {
			unit.SetCurrentTarget(sim, add)
			return
		}
	}
}

// Points nextMoveAt and nextMove at the earliest move not yet started.
func (plan *encounterPlan) updateMoveLookahead(sim *Simulation) {
	plan.nextMoveAt = NeverExpires
	plan.nextMove = nil
	if len(sim.Raid.AllPlayerUnits) == 0 {
		return
	}
	for _, move := range plan.moves {
		if at := move.occurrences.nextAt(); at < plan.nextMoveAt {
			plan.nextMoveAt = at
			plan.nextMove = move
		}
	}
}
