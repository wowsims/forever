package core

// A rotation pass looks for the first ready line of the priority list (getNextAction in apl.go), and of a group's
// actions through a group reference. It calls readyInPass on each line. A pass gate finds a cast waiting on its GCD or
// cooldown without reading its condition (passGate). A line has one only when its condition changes no state
// (readOnlyValue), so the read it skips changes nothing.
//
// Every other caller uses IsReady, which reads each condition. The check for a major cooldown ahead of the spell queued
// after a hardcast is one. A Strict Sequence that drops its queued spell needs those reads to fill the variable caches.

// What a pass reads to find a line waiting without reading its condition.
type passGate struct {
	spell   *Spell   // The spell a cast casts, which waits on its GCD and cooldown.
	canCast []*Spell // The spells whose Can Cast the condition reads. With any, only the GCD makes the line wait.
}

// IsReady for a pass. A line its pass gate finds waiting is not ready.
func (action *APLAction) readyInPass(sim *Simulation) bool {
	if gate := action.gate; gate != nil && gate.waitsOnTimers(sim) {
		return false
	}
	if group, ok := action.impl.(*APLActionGroupReference); ok {
		return (action.condition == nil || action.condition.GetBool(sim)) && group.readyInPass(sim)
	}
	return action.IsReady(sim)
}

func (action *APLActionGroupReference) readyInPass(sim *Simulation) bool {
	if action.group == nil {
		return false
	}
	held := action.rot.unit.queuedSpellHoldsCasts(sim)
	for _, groupAction := range action.group.actions {
		if !(held && groupAction.heldByQueuedSpell(sim)) && groupAction.readyInPass(sim) {
			return true
		}
	}
	return false
}

// The GCD and cooldown checks CanQueue starts with. For a spell that starts the GCD, a Can Cast the condition
// reads stops at the same GCD check, ahead of the cost check that writes the spell's current cost.
func (gate *passGate) waitsOnTimers(sim *Simulation) bool {
	spell := gate.spell
	if spell.DefaultCast.GCD > 0 && spell.Unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow {
		return gate.canCastStopsAtGCD()
	}
	return len(gate.canCast) == 0 && spell.rotationTimeToReady(sim) > MaxSpellQueueWindow
}

func (gate *passGate) canCastStopsAtGCD() bool {
	for _, canCast := range gate.canCast {
		if canCast.DefaultCast.GCD <= 0 {
			return false
		}
	}
	return true
}

// Runs once the rotation is built, as a group reference replaces its group's conditions while it finalizes.
func (action *APLAction) setPassGate() {
	gate := passGate{}
	switch impl := action.impl.(type) {
	case *APLActionCastSpell:
		gate.spell = impl.spell
	case *APLActionCastFriendlySpell:
		gate.spell = impl.spell
	default:
		return
	}
	if action.condition != nil && !readOnlyValue(action.condition, gate.spell.Unit, &gate) {
		return
	}
	action.gate = &gate
}
