package core

import (
	"time"
)

type QueuedSpell struct {
	spell       *Spell
	target      *Unit
	queueAction *PendingAction
	castFn      func(*Simulation)

	channelAction *APLActionChannelSpell // The channel action that queued the spell, which its cast carries when it fires.
	afterHardcast bool                   // Queued under a hardcast that holds the rotation, as the cast that follows it.
	line          int                    // The priority list line it was queued from; -1 for a controlling action's step.
	entryPath     string                 // The path of the APL entry that queued the spell, which its cast carries when it fires.
	dropped       bool                   // Dropped as it was due, for a major cooldown that went ahead of it.

	// Stores the time at which QueueSpell() was called to ensure that only one spell can be queued up per timestep
	QueueInitiatedAt time.Duration
}

// Models the use of /cqs macros to change which spell should be cast at the last minute
func (qs *QueuedSpell) Cancel(sim *Simulation) {
	if (qs.queueAction != nil) && !qs.queueAction.consumed {
		qs.queueAction.Cancel(sim)
		qs.queueAction = nil
		qs.afterHardcast = false
	}

	qs.channelAction = nil
	qs.entryPath = ""
	qs.QueueInitiatedAt = -NeverExpires
}

func (unit *Unit) CancelQueuedSpell(sim *Simulation) {
	if unit.QueuedSpell != nil {
		unit.QueuedSpell.Cancel(sim)
	}
}

func (qs *QueuedSpell) InitiateQueue(sim *Simulation, spell *Spell, target *Unit, executeAt time.Duration) {
	qs.Cancel(sim)
	qs.spell = spell
	qs.target = target

	if qs.queueAction == nil {
		if qs.castFn == nil {
			qs.castFn = func(sim *Simulation) {
				spell, target, channelAction, entryPath := qs.spell, qs.target, qs.channelAction, qs.entryPath
				unit := spell.Unit
				// A major cooldown that went ahead and starts the GCD or queues itself drops the spell.
				goesOff := true
				if !qs.afterHardcast && unit.Rotation != nil && unit.Rotation.castMajorCooldownsAhead(sim) {
					goesOff = unit.CanQueueSpell(sim) && spell.CanCast(sim, target)
				}
				qs.dropped = !goesOff
				if goesOff {
					unit.setRotationCastEntryPath(entryPath)
					spell.castForRotation(sim, target, channelAction)
				} else if sim.Log != nil {
					unit.Log(sim, "Dropping queued %s for a major cooldown that went ahead of it.", spell.ActionID)
				}
				// The rotation goes on from a queued instant at once, so an action off the GCD does not
				// wait for the next GCD.
				if unit.Hardcast.Expires <= sim.CurrentTime {
					unit.SetRotationTimer(sim, sim.CurrentTime)
				}
			}
		}
		pa := &PendingAction{
			NextActionAt: executeAt,
			Priority:     ActionPriorityGCD,
			OnAction:     qs.castFn,
		}
		qs.queueAction = pa
	} else {
		qs.queueAction.cancelled = false
		qs.queueAction.NextActionAt = executeAt
	}

	sim.AddPendingAction(qs.queueAction)
	qs.QueueInitiatedAt = sim.CurrentTime
}

func (unit *Unit) QueueSpell(sim *Simulation, spell *Spell, target *Unit, queueAt time.Duration) {
	if unit.QueuedSpell == nil {
		qs := &QueuedSpell{}
		unit.QueuedSpell = qs
	}

	fireAt := queueAt + time.Duration(1) // 1ns artificial delay guarantees last-second cancellation if desired
	unit.QueuedSpell.InitiateQueue(sim, spell, target, fireAt)

	if sim.Log != nil {
		unit.Log(sim, "Queueing up %s to cast at %s.", spell.ActionID, fireAt)
	}
}

// Enforce only one queued spell per timestep
func (unit *Unit) CanQueueSpell(sim *Simulation) bool {
	return (unit.QueuedSpell == nil) || (unit.QueuedSpell.QueueInitiatedAt != sim.CurrentTime)
}

// Returns whether the spell could be queued by the player at the current time using the
// game's spell queueing functionality. Assumes the maximum spell queue window of 400ms
// that the game allows.
func (spell *Spell) CanQueue(sim *Simulation, target *Unit) bool {
	if !spell.canStart(sim, target) {
		return false
	}

	// Apply SQW leniency to any pending hardcasts
	if spell.Flags.Matches(SpellFlagChanneled) && spell.Unit.Hardcast.Expires > sim.CurrentTime+MaxSpellQueueWindow {
		return false
	}

	// Apply SQW leniency to GCD timer
	if spell.DefaultCast.GCD > 0 && spell.Unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow {
		return false
	}

	// Spells that are within one SQW of coming off cooldown can also be queued
	if spell.rotationTimeToReady(sim) > MaxSpellQueueWindow {
		return false
	}

	if spell.waitsForCastEnd(sim) {
		return false
	}

	return spell.meetsCost(sim, false)
}

// Under a hardcast that holds the rotation, a spell off the GCD and a major cooldown are not queued: they
// decide in the cast-end pass, once the cast has landed. A spell off the GCD goes there after the spell
// queued after the hardcast, a major cooldown ahead of it or, on the GCD, in its place.
func (spell *Spell) waitsForCastEnd(sim *Simulation) bool {
	return (spell.DefaultCast.EffectiveTime() == 0 || spell.Flags.Matches(SpellFlagMCD)) && spell.Unit.hardcastHoldsRotation(sim)
}

// Helper function for APL checks to prevent infinite loops
func (spell *Spell) CanCastOrQueue(sim *Simulation, target *Unit) bool {
	return !spell.heldByQueuedSpell(sim) && spell.CanQueue(sim, target)
}

// Whether a queued spell keeps the spell from being cast or queued now: once a hardcast has ended, the spell
// queued after it, which holds only spells on the GCD or with a cast time and lets a major cooldown go;
// otherwise one queued at this instant.
func (spell *Spell) heldByQueuedSpell(sim *Simulation) bool {
	if spell.Unit.pickPending(sim) {
		return spell.waitsForQueuedCast(sim)
	}
	return !spell.Unit.CanQueueSpell(sim)
}

// Whether a queued spell may hold back the unit's casts now, so that a rotation look checks for it.
func (unit *Unit) queuedSpellHoldsCasts(sim *Simulation) bool {
	return !unit.CanQueueSpell(sim) || unit.pickPending(sim)
}

// Once a hardcast ends, the spell queued after it is the rotation's next one: until it goes off, no other
// spell that starts the GCD or a hardcast is cast or queued. A major cooldown still goes, in its place.
func (spell *Spell) waitsForQueuedCast(sim *Simulation) bool {
	return spell.Unit.pickPending(sim) && spell.DefaultCast.EffectiveTime() > 0 && !spell.Flags.Matches(SpellFlagMCD)
}

// Whether a spell queued under a hardcast has yet to go off.
func (unit *Unit) spellQueuedAfterHardcast() bool {
	qs := unit.QueuedSpell
	return qs != nil && qs.afterHardcast && !qs.queueAction.IsConsumed()
}

// Whether the spell queued after a hardcast that has ended has yet to go off.
func (unit *Unit) pickPending(sim *Simulation) bool {
	return unit.spellQueuedAfterHardcast() && unit.Hardcast.Expires <= sim.CurrentTime
}

// Whether the spell queued after a hardcast went off at this instant, on its own or in the cast-end look.
// Other queued spells do not count.
func (unit *Unit) queuedSpellWentOff(sim *Simulation) bool {
	qs := unit.QueuedSpell
	return qs != nil && qs.afterHardcast && qs.queueAction.IsConsumed() && qs.queueAction != nil &&
		(qs.queueAction.NextActionAt == sim.CurrentTime || qs.queueAction.NextActionAt == sim.CurrentTime+1)
}

// Whether the spell queued after a hardcast that has ended is due to go off. Other queued spells go off
// through their own pending action.
func (unit *Unit) queuedSpellDue(sim *Simulation) bool {
	return unit.pickPending(sim) && unit.QueuedSpell.queueAction.NextActionAt <= sim.CurrentTime+1
}

// Casts the spell queued after a hardcast that has ended, as its pending action would.
func (unit *Unit) castDueQueuedSpell(sim *Simulation) {
	queueAction := unit.QueuedSpell.queueAction
	queueAction.Cancel(sim)
	queueAction.consumed = true
	queueAction.OnAction(sim)
}

func (spell *Spell) CastOrQueue(sim *Simulation, target *Unit) {
	spell.castOrQueue(sim, target, nil)
}

func (spell *Spell) castOrQueue(sim *Simulation, target *Unit, channelAction *APLActionChannelSpell) {
	entryPath := spell.Unit.currentEntryPath()
	if spell.CanCast(sim, target) {
		spell.Unit.setRotationCastEntryPath(entryPath)
		spell.castForRotation(sim, target, channelAction)
	} else if spell.CanQueue(sim, target) {
		// Determine which timer the spell is waiting on
		queueTime := max(spell.Unit.Hardcast.Expires, BothTimersReadyAt(spell.CD.Timer, spell.SharedCD.Timer))

		if (spell.DefaultCast.GCD > 0) || spell.Flags.Matches(SpellFlagMCD) {
			queueTime = max(queueTime, spell.Unit.GCD.ReadyAt())
		}

		// Schedule the cast to go off without delay
		spell.Unit.QueueSpell(sim, spell, target, queueTime)
		spell.Unit.QueuedSpell.channelAction = channelAction
		spell.Unit.QueuedSpell.entryPath = entryPath
		spell.Unit.QueuedSpell.line = -1
		if rot := spell.Unit.Rotation; rot != nil {
			spell.Unit.QueuedSpell.line = rot.lookLine
		}
		spell.Unit.QueuedSpell.afterHardcast = spell.Unit.hardcastHoldsRotation(sim)
	} else {
		// Fallback to make sure there is always log output
		spell.Unit.setRotationCastEntryPath(entryPath)
		spell.castForRotation(sim, target, channelAction)
	}
}

type rotationCast struct {
	spell         *Spell                 // Until its effects apply or its hardcast ends, completed or not.
	channelAction *APLActionChannelSpell // The channel action that cast it, whose interruptIf and allowRecast the channel it starts takes.
}

// The path of the APL entry running now, kept only while the sim logs; empty outside one.
func (unit *Unit) currentEntryPath() string {
	if unit.Rotation == nil {
		return ""
	}
	return unit.Rotation.runningEntryPath
}

// Hands the APL entry path to the next rotation cast, which holds it until its Cast returns.
func (unit *Unit) setRotationCastEntryPath(entryPath string) {
	if entryPath != "" {
		unit.rotationCastEntryPath = entryPath
	}
}

// The suffix a Casting log line ends with: the APL entry path of the rotation cast. Only the rotation cast itself
// carries it, so a spell cast while it runs, such as one its effects cast, names no entry path. A spell a press
// credited, such as one queued for the next swing, names the press's entry path once, on its next Casting line.
func (spell *Spell) aplEntrySuffix() string {
	if unit := spell.Unit; spell == unit.rotationCast.spell && unit.rotationCastEntryPath != "" {
		return " APL: " + unit.rotationCastEntryPath
	}
	if entryPath := spell.creditedEntryPath; entryPath != "" {
		spell.creditedEntryPath = ""
		return " APL: " + entryPath
	}
	return ""
}

// A cast by the rotation or a major cooldown: once it completes it restarts the wand's timer. The record
// outlives the call only while the cast is still running. A press that starts counts one ManualCast on its
// target; a cast that calls Cast directly (a proc, a swing, a spell another spell casts) counts none.
func (spell *Spell) castForRotation(sim *Simulation, target *Unit, channelAction *APLActionChannelSpell) {
	unit := spell.Unit
	unit.rotationCast = rotationCast{spell: spell, channelAction: channelAction}
	cast := spell.Cast(sim, target)
	unit.rotationCastEntryPath = ""
	if cast {
		spell.CountManualCast(target)
	}
	if !cast || unit.Hardcast.Expires <= sim.CurrentTime {
		unit.endRotationCast()
	}
}

// Counts one press the player makes by hand on this spell. A press that is not the cast of this spell itself,
// such as the one that queues it for the next swing, credits it here.
func (spell *Spell) CountManualCast(target *Unit) {
	spell.SpellMetrics[target.UnitIndex].ManualCasts++
	// The press's entry path goes with its credit. A walk picked in a nested rotation pass runs its own entry path,
	// so it takes none from the cast in flight.
	running := spell.Unit.currentEntryPath()
	if entryPath := spell.Unit.rotationCastEntryPath; entryPath != "" && (running == "" || running == entryPath) {
		spell.creditedEntryPath = entryPath
	}
}

func (unit *Unit) endRotationCast() {
	unit.rotationCast = rotationCast{}
}

// Hands over the channel action of the cast in flight to a channel starting on spell, the action's own
// or its RelatedDotSpell; nil for any other channel.
func (unit *Unit) takeChannelAction(spell *Spell) *APLActionChannelSpell {
	action := unit.rotationCast.channelAction
	if action == nil || (spell != action.spell && spell != action.spell.RelatedDotSpell) {
		return nil
	}
	unit.rotationCast.channelAction = nil
	return action
}
