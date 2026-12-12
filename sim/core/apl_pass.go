package core

import "slices"

// A rotation pass looks for the first ready line of the priority list (getNextAction in apl.go), and of a group's
// actions through a group reference. It calls readyInPass on each line, which leaves out reads that could not make
// the line ready. Three things decide which lines and conditions a pass reads:
//
//   - A line that is never ready is left out, and a constant condition goes unread (neverReady and skipCondition,
//     set by foldCondition). IsReady skips them too, as a constant reads the same unread.
//   - While the GCD runs beyond the spell queue window, a pass reads only the lines that can go then (passLines).
//     It leaves out a cast whose pass gate finds it waiting on the GCD, and a group whose actions are all left out.
//   - A pass gate finds a line waiting without reading its condition: a cast on its GCD or cooldown, a Strict
//     Sequence on the GCD or a Strict Multidot whose dots are up (passGate). A line has one only when its condition
//     changes no state (readOnlyValue), so the read it skips changes nothing.
//
// Every other caller uses IsReady, which reads each condition that is not constant. The check for a major cooldown
// ahead of the spell queued after a hardcast is one. A Strict Sequence that drops its queued spell needs those reads
// to fill the variable caches.

// What a pass reads to find a line waiting without reading its condition. At most one of spell, sequence and group
// is set.
type passGate struct {
	spell    *Spell                       // The spell a cast or Multidot casts, which waits on its GCD and cooldown.
	sequence *APLActionStrictSequence     // The Strict Sequence, which waits on the GCD.
	group    *APLActionGroupReference     // The group reference, left out during the GCD when all its actions are.
	canCast  []*Spell                     // The spells whose Can Cast the condition reads. With any, only the GCD makes the line wait.
	expects  []*APLValueSpellExpectedDpet // The expected damage the condition reads, which logs and runs the target's absorbs.
	dots     *APLActionStrictMultidot     // The Strict Multidot, which also waits while its dots are up on every target it reads.
}

// IsReady for a pass. A line its pass gate finds waiting is not ready, and a group reference reads its actions as
// a pass does.
func (action *APLAction) readyInPass(sim *Simulation) bool {
	if gate := action.gate; gate != nil {
		waits := gate.spell != nil && gate.waitsOnTimers(sim) || gate.sequence != nil && gate.sequenceWaitsOnGCD(sim)
		if waits && (gate.expects == nil || gate.expectedDamageLeavesNoTrace(sim)) {
			return false
		}
	}
	if group, ok := action.impl.(*APLActionGroupReference); ok {
		return action.conditionHolds(sim) && group.readyInPass(sim)
	}
	return action.IsReady(sim)
}

// IsReady for a pass, which reads the group's actions as a pass over the priority list does.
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

// Whether the expected damage the condition reads would leave no trace: the sim does not log, where each one logs
// its damage, and no target has a damage taken modifier, where an absorb would take it off its shield.
func (gate *passGate) expectedDamageLeavesNoTrace(sim *Simulation) bool {
	if sim.Log != nil {
		return false
	}
	for _, value := range gate.expects {
		if target := value.targetRef.Get(); target != nil && len(target.DynamicDamageTakenModifiers) > 0 {
			return false
		}
	}
	return true
}

// The GCD and cooldown checks CanQueue starts with. For a spell that starts the GCD, a Can Cast the condition
// reads stops at the same GCD check, ahead of the cost check that writes the spell's current cost. A Strict
// Multidot also waits while its dots are up, unless the condition reads a Can Cast, which would reach the cost check.
func (gate *passGate) waitsOnTimers(sim *Simulation) bool {
	spell := gate.spell
	if spell.DefaultCast.GCD > 0 && spell.Unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow {
		return gate.canCastStopsAtGCD()
	}
	return len(gate.canCast) == 0 && (spell.rotationTimeToReady(sim) > MaxSpellQueueWindow ||
		gate.dots != nil && gate.dots.dotsUp(sim))
}

// The GCD check a Strict Sequence's IsReady starts with. Its IsReady clears inSequence, which a false condition
// leaves as it is, so the sequence waits only while inSequence is clear.
func (gate *passGate) sequenceWaitsOnGCD(sim *Simulation) bool {
	unit := gate.sequence.unit
	return !unit.Rotation.inSequence && unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow && gate.canCastStopsAtGCD()
}

// Whether every Can Cast the condition reads stops at its GCD check while the GCD runs.
func (gate *passGate) canCastStopsAtGCD() bool {
	for _, canCast := range gate.canCast {
		if canCast.DefaultCast.GCD <= 0 {
			return false
		}
	}
	return true
}

// Whether a pass finds the line not ready whenever the unit's GCD runs beyond the spell queue window, reading only
// what changes no state: a line never ready, a cast its pass gate finds waiting on the GCD, or a group reference
// whose actions all are left out.
func (action *APLAction) passedOverOnGCD(unit *Unit) bool {
	if action.neverReady {
		return true
	}
	gate := action.gate
	// Whether reading the expected damage leaves a trace is known only at the pass.
	if gate == nil || gate.expects != nil {
		return false
	}
	if group := gate.group; group != nil {
		return group.group != nil && gate.canCastStopsAtGCD() && !slices.ContainsFunc(group.group.actions, func(groupAction *APLAction) bool {
			return !groupAction.passedOverOnGCD(unit)
		})
	}
	spell := gate.spell
	return spell != nil && spell.Unit == unit && spell.DefaultCast.GCD > 0 && gate.canCastStopsAtGCD()
}

// The indices of the lines a pass reads, built once and again after a spell mod changes the GCD of one of the
// unit's spells. Nothing a pass reads starts the GCD, so a pass that starts on the GCD stays on it.
type passLines struct {
	free    []int  // All lines but those neverReady, read while the GCD is ready or within the spell queue window.
	onGCD   []int  // The free lines but those passedOverOnGCD, read while the GCD runs beyond the window.
	changes uint32 // The unit's gcdChanges the lists were built at.
	built   bool
}

// The lines of actions a pass reads, onGCD while the unit's GCD runs beyond the spell queue window.
func (lines *passLines) get(unit *Unit, actions []*APLAction, onGCD bool) []int {
	if !lines.built || lines.changes != unit.gcdChanges {
		lines.free, lines.onGCD = lines.free[:0], lines.onGCD[:0]
		for i, action := range actions {
			if action.neverReady {
				continue
			}
			lines.free = append(lines.free, i)
			if !action.passedOverOnGCD(unit) {
				lines.onGCD = append(lines.onGCD, i)
			}
		}
		lines.changes, lines.built = unit.gcdChanges, true
	}
	return Ternary(onGCD, lines.onGCD, lines.free)
}

// Gives a cast, a Multidot, a Strict Sequence or a group reference whose condition changes no state its pass
// gate. Runs once the rotation is built, as a group reference replaces its group's conditions while it finalizes.
func (action *APLAction) setPassGate() {
	gate := passGate{}
	var unit *Unit
	switch impl := action.impl.(type) {
	case *APLActionCastSpell:
		gate.spell, unit = impl.spell, impl.spell.Unit
	case *APLActionCastFriendlySpell:
		gate.spell, unit = impl.spell, impl.spell.Unit
	case *APLActionMultidot, *APLActionStrictMultidot:
		// Each target's cast waits on the same timers. The max overlap is read ahead of them.
		gate.spell = castSpellOf(impl)
		unit = gate.spell.Unit
		for _, value := range impl.GetAPLValues() {
			if !readOnlyValue(value, unit, &gate.canCast, &gate.expects) {
				return
			}
		}
		gate.dots, _ = impl.(*APLActionStrictMultidot)
	case *APLActionStrictSequence:
		// A sequence that casts nothing does not wait on the GCD.
		if len(impl.subactionSpells) == 0 {
			return
		}
		gate.sequence, unit = impl, impl.unit
	case *APLActionGroupReference:
		gate.group, unit = impl, impl.rot.unit
	default:
		return
	}
	if action.condition != nil && !readOnlyValue(action.condition, unit, &gate.canCast, &gate.expects) {
		return
	}
	action.gate = &gate
}
