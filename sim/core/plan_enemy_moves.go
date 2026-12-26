package core

import (
	"fmt"

	"github.com/wowsims/forever/sim/core/proto"
)

// At one instant an enemy comes back from its downtime or spawns before it moves, and the boss sets off before an enemy that is
// sent to him. All of them come before the end of a walk and the rotations.
const (
	planBossMovePriority  = planEndPriority - 1
	planEnemyMovePriority = planEndPriority - 2
)

// An enemy move of the plan: a target's, at its own occurrences, or a wave's, for each add at a time after each spawn.
type planEnemyMove struct {
	config      *proto.PlanEnemyMove
	target      *Target // nil for a wave's.
	occurrences planOccurrences

	wave    *planWave       // nil for a target's.
	offsets []float64       // Per spawn of the wave this iteration: the fraction of the fight after it.
	actions []PendingAction // Per slot of the wave's pool.
	queued  []bool
}

func (plan *encounterPlan) movesEnemies() bool {
	return plan != nil && len(plan.enemyMoves) > 0
}

func (plan *encounterPlan) newEnemyMoves(encounter *Encounter) {
	for number, config := range plan.config.EnemyMoves {
		move := &planEnemyMove{config: config}
		index, skip := int(config.Index), ""
		switch {
		case config.Yards < 0:
			skip = "leads to a negative distance"
		case config.Wave && (index < 0 || index >= len(plan.waves)):
			skip = fmt.Sprintf("names wave %d, which the plan does not have", index)
		case config.Wave && plan.waves[index].pool == nil:
			skip = fmt.Sprintf("names wave %d, which spawns nothing", index)
		case !config.Wave && (index < 0 || index >= plan.numEncounterTargets):
			skip = fmt.Sprintf("names target %d, which the encounter does not have", index)
		}
		if skip != "" {
			plan.constructNotes = append(plan.constructNotes, fmt.Sprintf("enemy move %d %s; skipped.", number+1, skip))
			continue
		}
		if config.Wave {
			move.wave = plan.waves[index]
			move.offsets = make([]float64, 0, cap(move.wave.occurrences.times))
			move.queued = make([]bool, len(move.wave.pool))
			for slot, target := range move.wave.pool {
				move.actions = append(move.actions, PendingAction{Priority: planEnemyMovePriority, OnAction: func(sim *Simulation) {
					move.queued[slot] = false
					plan.walkEnemy(sim, move, target)
				}})
			}
		} else {
			move.target = encounter.AllTargets[index]
			move.occurrences = newPlanOccurrences(maxOccurrences(config.At, config.Repeat), Ternary(index == 0, planBossMovePriority, planEnemyMovePriority), func(sim *Simulation) {
				move.occurrences.advance(sim)
				plan.walkEnemy(sim, move, move.target)
			})
		}
		plan.enemyMoves = append(plan.enemyMoves, move)
	}
}

func (plan *encounterPlan) scheduleEnemyMoves(sim *Simulation) {
	for _, move := range plan.enemyMoves {
		if move.wave == nil {
			move.occurrences.schedule(sim, plan, move.config.At, move.config.Repeat)
			continue
		}
		clear(move.queued)
		move.offsets = move.offsets[:0]
		for range move.wave.occurrences.times {
			move.offsets = append(move.offsets, plan.roll(sim, move.config.GetAt().GetAt(), move.config.GetAt().GetJitter()))
		}
	}
}

// Queues the wave's moves for an add of the spawn under way.
func (plan *encounterPlan) queueWaveMoves(sim *Simulation, wave *planWave, add *Target) {
	slot := add.Index - wave.pool[0].Index
	for _, move := range plan.enemyMoves {
		if move.wave != wave {
			continue
		}
		move.actions[slot].NextActionAt = sim.CurrentTime + planTime(sim, move.offsets[wave.occurrences.next-1])
		move.queued[slot] = true
		sim.AddPendingAction(&move.actions[slot])
	}
}

// Drops the moves a dead add has not made.
func (plan *encounterPlan) cancelWaveMoves(sim *Simulation, wave *planWave, add *Target) {
	slot := add.Index - wave.pool[0].Index
	for _, move := range plan.enemyMoves {
		if move.wave == wave && move.queued[slot] {
			move.actions[slot].Cancel(sim)
			move.queued[slot] = false
		}
	}
}

// Sets the enemy off to its yards from the first player's spot now, on the line between them. An enemy that is down stays.
func (plan *encounterPlan) walkEnemy(sim *Simulation, move *planEnemyMove, target *Target) {
	if !target.IsEnabled() {
		return
	}
	target.walkTo(sim, target.moveSpot(sim, move.config.Yards), DurationFromSeconds(max(move.config.Seconds, 0)))
}

// Without yards the boss goes back to its first spot and any other enemy to the boss, or to where he is headed. An enemy on
// the player's own spot walks away from the side he came from.
func (target *Target) moveSpot(sim *Simulation, yards float64) Spot {
	if boss := sim.Encounter.AllTargets[0]; yards == 0 && target != boss {
		return boss.headedFor()
	} else if yards == 0 {
		return Spot{}
	}
	player := sim.Raid.AllPlayerUnits[0].at
	if player == target.at {
		return player.minus(Spot{X: yards})
	}
	return player.toward(target.at, yards)
}
