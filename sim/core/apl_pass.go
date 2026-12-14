package core

import "slices"

// A rotation pass reads the priority list, and a group through a group reference, with readyInPass. While the GCD
// runs beyond the spell queue window it reads only the lines that can go then (passLines). A cast whose condition
// changes no state (readOnlyValue) has a pass gate: waiting on its GCD it is left out of those lines, and waiting on
// its cooldown it is not ready without its condition read. Every other caller reads each condition with IsReady.

type passGate struct {
	canCast  []*Spell // The spells whose Can Cast the condition reads.
	cooldown bool     // The spell has a cooldown and canCast is empty.
}

// IsReady for a pass. A line waiting on its cooldown skips impl.IsReady too, as CanQueue checks the timers ahead of
// the cost check, the one check that writes.
func (action *APLAction) readyInPass(sim *Simulation) bool {
	if action.gate != nil && action.gate.cooldown && action.spell.rotationTimeToReady(sim) > MaxSpellQueueWindow {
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

// Whether a pass finds the line not ready whenever the GCD runs beyond the spell queue window. A Can Cast of a spell
// with a GCD stops at the same GCD check.
func (action *APLAction) passedOverOnGCD() bool {
	return action.gate != nil && action.spell.DefaultCast.GCD > 0 &&
		!slices.ContainsFunc(action.gate.canCast, func(spell *Spell) bool { return spell.DefaultCast.GCD <= 0 })
}

// The indices of the lines a pass reads, built again once a spell gains or loses its GCD. Nothing a pass reads
// starts the GCD, so a pass that starts on the GCD stays on it.
type passLines struct {
	free    []int  // All lines, read while the GCD is ready or within the spell queue window.
	onGCD   []int  // The lines but those passedOverOnGCD, read while the GCD runs beyond the window.
	changes uint32 // The unit's gcdChanges the lists were built at.
}

func (lines *passLines) get(unit *Unit, actions []*APLAction, onGCD bool) []int {
	if lines.free == nil || lines.changes != unit.gcdChanges {
		lines.free, lines.onGCD = lines.free[:0], lines.onGCD[:0]
		for i, action := range actions {
			lines.free = append(lines.free, i)
			if !action.passedOverOnGCD() {
				lines.onGCD = append(lines.onGCD, i)
			}
		}
		lines.changes = unit.gcdChanges
	}
	return Ternary(onGCD, lines.onGCD, lines.free)
}

// Runs once the rotation is built, as a group reference replaces its group's conditions while it finalizes.
func (action *APLAction) setPassGate() {
	switch action.impl.(type) {
	case *APLActionCastSpell, *APLActionCastFriendlySpell:
	default:
		return
	}
	gate := passGate{}
	if action.condition != nil && !readOnlyValue(action.condition, &gate) {
		return
	}
	gate.cooldown = len(gate.canCast) == 0 && (action.spell.CD.Timer != nil || action.spell.SharedCD.Timer != nil)
	action.gate = &gate
}
