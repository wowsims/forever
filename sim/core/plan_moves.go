package core

import (
	"fmt"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// A move of the plan with this iteration's start times.
type planMove struct {
	config        *proto.PlanMove
	skipped       bool
	occurrences   planOccurrences
	delayed       []PendingAction // Per player: the walk that waits for a hardcast or a walk to another range.
	delayedQueued []bool
}

// Builds the moves' occurrence buffers and actions once, with the environment.
func (plan *encounterPlan) registerMoves(env *Environment) {
	players := env.Raid.AllPlayerUnits
	plan.walks = make([]*MovementAction, len(players))
	for index, config := range plan.config.Moves {
		move := &planMove{config: config}
		if config.Yards <= 0 && config.Seconds <= 0 {
			move.skipped = true
			plan.constructNotes = append(plan.constructNotes, fmt.Sprintf("move %d walks no yards and no seconds; skipped.", index+1))
		}
		move.occurrences = newPlanOccurrences(maxOccurrences(config.At, config.Repeat), ActionPriorityDOT+1, func(sim *Simulation) { plan.runMove(sim, move) })
		move.delayed = make([]PendingAction, len(players))
		move.delayedQueued = make([]bool, len(players))
		for i, player := range players {
			move.delayed[i] = PendingAction{
				OnAction: func(sim *Simulation) {
					move.delayedQueued[i] = false
					plan.walkOrWait(sim, move, i, player)
				},
			}
		}
		plan.moves = append(plan.moves, move)
	}
}

// Schedules the iteration's moves: each one a timed walk of the sim's player, yards over its run speed or the
// move's seconds when yards is 0, that waits for a running hardcast and for a walk to another range, and ends a
// running channel.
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

// Walks every player of the raid for the move, and queues the move's next occurrence. A player whose
// walk is still queued from an earlier occurrence takes that walk only.
func (plan *encounterPlan) runMove(sim *Simulation, move *planMove) {
	move.occurrences.advance(sim)
	plan.updateMoveLookahead(sim)

	for i, player := range sim.Raid.AllPlayerUnits {
		plan.walkOrWait(sim, move, i, player)
	}
}

// Walks the player now, or queues the walk for the end of what it waits for: a hardcast that cannot move, or a
// walk to another range, such as a melee player's approach, which a timed walk would stop where it is.
func (plan *encounterPlan) walkOrWait(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	var waitUntil time.Duration
	var priority ActionPriority
	switch {
	case player.Hardcast.Expires > sim.CurrentTime && !player.Hardcast.CanMove:
		waitUntil, priority = player.Hardcast.Expires, ActionPriorityPrePull+1
	case player.movementAction != nil && player.movementAction.velocity != (Spot{}):
		// Below the walk's own end at the same time, so the walk arrives and ends first.
		waitUntil, priority = player.movementAction.NextActionAt, ActionPriorityLow
	default:
		plan.walk(sim, move, playerIndex, player)
		return
	}
	if !move.delayedQueued[playerIndex] {
		move.delayedQueued[playerIndex] = true
		move.delayed[playerIndex].NextActionAt, move.delayed[playerIndex].Priority = waitUntil, priority
		sim.AddPendingAction(&move.delayed[playerIndex])
	}
}

func (plan *encounterPlan) walk(sim *Simulation, move *planMove, playerIndex int, player *Unit) {
	duration := planMoveDuration(move.config, player)
	player.MoveDurationByHand(duration, sim)
	plan.walks[playerIndex] = player.movementAction
}

// Whether a move of the plan walks the raid's player of the index now. A walk that something else replaced, such as
// Blink, or stopped is over. One due to end now is too, though its end may still be queued.
func (plan *encounterPlan) walking(sim *Simulation, playerIndex int) bool {
	walk := plan.walks[playerIndex]
	return walk != nil && walk == sim.Raid.AllPlayerUnits[playerIndex].movementAction && sim.CurrentTime < walk.NextActionAt
}

func planMoveDuration(config *proto.PlanMove, player *Unit) time.Duration {
	if config.Yards > 0 {
		return DurationFromSeconds(config.Yards / player.GetMovementSpeed())
	}
	return DurationFromSeconds(config.Seconds)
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
