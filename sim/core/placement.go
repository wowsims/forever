package core

import "time"

const (
	runInStill = 2 * time.Second  // Longer than a hunter's stops for an Auto Shot on the way in, 1.4 s at most.
	runInLimit = 10 * time.Second // For a player who never arrives.
)

// The first player's walk to the place he fights from, which the enemies there from the start wait out beside the boss.
type runIn struct {
	player   *Unit
	walks    bool // Whether his rotation can start a walk after the pull.
	underWay bool
	ends     PendingAction
}

// Follows the first player's walks, for an encounter with an enemy at a distance of its own.
func (encounter *Encounter) registerRunIn(env *Environment) {
	if !encounter.spread || len(env.Raid.AllPlayerUnits) == 0 {
		return
	}
	run := &encounter.runIn
	run.player = env.Raid.AllPlayerUnits[0]
	run.ends = PendingAction{OnAction: encounter.endRunIn}
	run.player.RegisterMovementCallback(func(sim *Simulation, kind MovementUpdateType) {
		if run.underWay && kind != MovementUpdate {
			encounter.followRunIn(sim, kind == MovementStart)
		}
	})
}

func (encounter *Encounter) startRunIn(sim *Simulation) {
	run := &encounter.runIn
	if run.player == nil {
		return
	}
	for _, unit := range sim.AllUnits {
		if unit.IsEnabled() {
			unit.logStand(sim)
		}
	}
	run.underWay = true
	run.walks = run.player.Rotation != nil && anyMovesCloser(run.player.Rotation.allAPLActions())
	run.ends.NextActionAt = runInLimit
	sim.AddPendingAction(&run.ends)
	encounter.followRunIn(sim, run.player.Moving)
}

// The run-in ends once he stands in melee range of the boss or has stood still for 2 s, at once if his rotation has no walk
// left to start, and 10 s after the pull at the latest.
func (encounter *Encounter) followRunIn(sim *Simulation, walking bool) {
	run := &encounter.runIn
	run.ends.Cancel(sim)
	switch {
	case walking:
		run.ends.NextActionAt = runInLimit
	case !run.walks || run.player.DistanceTo(&encounter.AllTargets[0].Unit) <= MaxMeleeRange:
		run.ends.NextActionAt = sim.CurrentTime
	default:
		run.ends.NextActionAt = min(sim.CurrentTime+runInStill, runInLimit)
	}
	sim.AddPendingAction(&run.ends)
}

func (encounter *Encounter) endRunIn(sim *Simulation) {
	encounter.runIn.underWay = false
	placed := FilterSlice(encounter.AllTargets, func(target *Target) bool { return target.awaitsRunIn && target.IsEnabled() })
	sim.trackRanges(func() {
		for _, target := range placed {
			target.awaitsRunIn = false
			target.standOn(sim, target.spotBesidePlayer(sim))
		}
	})
	for _, target := range placed {
		target.wakeChasers(sim)
	}
}

// The typed yards straight to the first player's side, square to the line on which he came to the boss.
func (target *Target) spotBesidePlayer(sim *Simulation) Spot {
	return sim.Raid.AllPlayerUnits[0].at.plus(Spot{Y: target.standsAt})
}

// Puts an enemy that comes in where it stands: at its typed yards from the first player, else beside the boss, whose place
// is his last one while he is away. The boss comes back where he went down.
func (target *Target) appear(sim *Simulation) {
	encounter := &sim.Encounter
	if !encounter.spread {
		return
	}
	target.awaitsRunIn = target.standsAt > 0 && sim.CurrentTime <= 0
	spot := encounter.AllTargets[0].at
	if target.standsAt > 0 && !target.awaitsRunIn {
		spot = target.spotBesidePlayer(sim)
	}
	target.standOn(sim, spot)
}

// Runs move and starts or stops each auto attack it has brought into or out of range, an enemy's on its tank included. An
// auto attack it leaves in or out of range stays as it is, a stopped one included.
func (sim *Simulation) trackRanges(move func()) {
	for _, unit := range sim.AllUnits {
		aa := &unit.AutoAttacks
		aa.wasInMelee, aa.wasInShot = aa.mh.IsInRange(), aa.ranged.IsInRange()
	}
	move()
	for _, unit := range sim.AllUnits {
		if aa := &unit.AutoAttacks; unit.IsEnabled() && (aa.wasInMelee != aa.mh.IsInRange() || aa.wasInShot != aa.ranged.IsInRange()) {
			aa.updateRange(sim)
		}
	}
}
