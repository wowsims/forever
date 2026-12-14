package core

// A rotation pass looks for the first ready line of the priority list (getNextAction in apl.go), and of a group's
// actions through a group reference. While the GCD runs beyond the spell queue window, it reads only the lines that
// can go then (passLines). It calls readyInPass on each line it reads. A pass gate finds a cast waiting on its GCD or
// cooldown without reading its condition (passGate): one waiting on its GCD is left out of the lines read, and one
// waiting on its cooldown is not ready before its condition is read. A line has one only when its condition changes
// no state (readOnlyValue), so the read it skips changes nothing.
//
// Every other caller uses IsReady, which reads each condition. The check for a major cooldown ahead of the spell queued
// after a hardcast is one. A Strict Sequence that drops its queued spell needs those reads to fill the variable caches.

// What a pass reads to find a line waiting without reading its condition.
type passGate struct {
	spell    *Spell   // The spell a cast casts, which waits on its GCD and cooldown.
	canCast  []*Spell // The spells whose Can Cast the condition reads. With any, only the GCD makes the line wait.
	cooldown bool     // Whether a cooldown can make the line wait: the spell has a cooldown and canCast is empty.
}

// IsReady for a pass. A line its pass gate finds waiting on its cooldown is not ready. CanQueue reads the GCD and
// the cooldown first, ahead of the cost check that writes the spell's current cost.
func (action *APLAction) readyInPass(sim *Simulation) bool {
	if gate := action.gate; gate != nil && gate.cooldown && gate.spell.rotationTimeToReady(sim) > MaxSpellQueueWindow {
		return false
	}
	if action.condition != nil && !action.condition.GetBool(sim) {
		return false
	}
	if group, ok := action.impl.(*APLActionGroupReference); ok {
		return group.readyInPass(sim)
	}
	return action.impl.IsReady(sim)
}

func (action *APLActionGroupReference) readyInPass(sim *Simulation) bool {
	if action.group == nil {
		return false
	}
	unit := action.rot.unit
	held := unit.queuedSpellHoldsCasts(sim)
	onGCD := unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow
	for _, i := range action.passLines.get(unit, action.group.actions, onGCD) {
		if groupAction := action.group.actions[i]; !(held && groupAction.heldByQueuedSpell(sim)) && groupAction.readyInPass(sim) {
			return true
		}
	}
	return false
}

// For a spell that starts the GCD, a Can Cast the condition reads stops at the same GCD check, ahead of the cost
// check.
func (gate *passGate) canCastStopsAtGCD() bool {
	for _, canCast := range gate.canCast {
		if canCast.DefaultCast.GCD <= 0 {
			return false
		}
	}
	return true
}

// Whether a pass finds the line not ready whenever the unit's GCD runs beyond the spell queue window, reading only
// what changes no state.
func (action *APLAction) passedOverOnGCD(unit *Unit) bool {
	gate := action.gate
	return gate != nil && gate.spell.Unit == unit && gate.spell.DefaultCast.GCD > 0 && gate.canCastStopsAtGCD()
}

// The indices of the lines a pass reads, built once and again after a spell mod gives one of the unit's spells a
// GCD or takes it away. Nothing a pass reads starts the GCD, so a pass that starts on the GCD stays on it.
type passLines struct {
	free    []int  // All lines, read while the GCD is ready or within the spell queue window.
	onGCD   []int  // The lines but those passedOverOnGCD, read while the GCD runs beyond the window.
	changes uint32 // The unit's gcdChanges the lists were built at.
	built   bool
}

func (lines *passLines) get(unit *Unit, actions []*APLAction, onGCD bool) []int {
	if !lines.built || lines.changes != unit.gcdChanges {
		lines.free, lines.onGCD = lines.free[:0], lines.onGCD[:0]
		for i, action := range actions {
			lines.free = append(lines.free, i)
			if !action.passedOverOnGCD(unit) {
				lines.onGCD = append(lines.onGCD, i)
			}
		}
		lines.changes, lines.built = unit.gcdChanges, true
	}
	return Ternary(onGCD, lines.onGCD, lines.free)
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
	gate.cooldown = len(gate.canCast) == 0 && (gate.spell.CD.Timer != nil || gate.spell.SharedCD.Timer != nil)
	action.gate = &gate
}
