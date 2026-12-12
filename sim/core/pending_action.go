package core

import (
	"slices"
	"time"
)

type ActionPriority int32

const (
	ActionPriorityLow ActionPriority = -1
	ActionPriorityGCD ActionPriority = 0

	// Higher than GCD because regen can cause GCD actions (if we were waiting
	// for mana).
	ActionPriorityRegen ActionPriority = 1

	// Autos can cause regen (JoW, rage, energy procs, etc) so they should be
	// higher prio so that we never go backwards in the priority order.
	ActionPriorityAuto ActionPriority = 2

	// DOTs need to be higher than anything else so that dots can properly expire before we take other actions.
	ActionPriorityDOT ActionPriority = 3

	ActionPriorityPrePull ActionPriority = 10
)

type PendingAction struct {
	NextActionAt time.Duration
	Priority     ActionPriority

	// Action to perform (required).
	OnAction func(sim *Simulation)
	// Cleanup when the action is cancelled (optional).
	CleanUp func(sim *Simulation)

	cancelled bool
	consumed  bool
	canPool   bool // Flags the PA as safe to use in shared object pools.
}

func (pa *PendingAction) IsConsumed() bool {
	return pa == nil || pa.consumed
}

func (pa *PendingAction) Cancel(sim *Simulation) {
	if pa.cancelled {
		return
	}

	if pa.CleanUp != nil {
		pa.CleanUp(sim)
		pa.CleanUp = nil
	}

	pa.cancelled = true

	if i := slices.Index(sim.pendingActions, pa); i != -1 {
		sim.pendingActions = append(sim.pendingActions[:i], sim.pendingActions[i+1:]...)
	}
}

func (pa *PendingAction) dispose(sim *Simulation) {
	if pa.canPool && pa.consumed {
		sim.pendingActionPool.Put(pa)
	}
}

// A free list of pending actions that run one function on a value each carries. Unlike the sim's
// pendingActionPool, an action keeps its closures, so a queued value costs no allocation once a record
// is free.
type PendingActionPool[T any] struct {
	run  func(sim *Simulation, value *T)
	free []*pooledAction[T]
}

type pooledAction[T any] struct {
	pa      PendingAction
	value   T
	cleanUp func(*Simulation)
}

func NewPendingActionPool[T any](run func(sim *Simulation, value *T)) *PendingActionPool[T] {
	return &PendingActionPool[T]{run: run}
}

// Queues the pool's function on the value at the given time and priority. The record returns to the
// free list once the function has run, or when the action is cancelled or left queued at the end.
func (pool *PendingActionPool[T]) Add(sim *Simulation, at time.Duration, priority ActionPriority, value T) {
	var action *pooledAction[T]
	if n := len(pool.free); n > 0 {
		action = pool.free[n-1]
		pool.free = pool.free[:n-1]
	} else {
		action = &pooledAction[T]{}
		action.pa.OnAction = func(sim *Simulation) {
			pool.run(sim, &action.value)
			pool.release(action)
		}
		action.cleanUp = func(*Simulation) { pool.release(action) }
	}
	action.value = value
	action.pa.NextActionAt = at
	action.pa.Priority = priority
	action.pa.CleanUp = action.cleanUp // Cancel clears it.
	sim.AddPendingAction(&action.pa)
}

// The value stays in the record until the record is reused, so a run that hands out a pointer into it
// keeps it readable after the run.
func (pool *PendingActionPool[T]) release(action *pooledAction[T]) {
	pool.free = append(pool.free, action)
}
