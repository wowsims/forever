package core

import (
	"fmt"
	"slices"

	"github.com/wowsims/forever/sim/core/proto"
)

type APLAction struct {
	condition APLValue
	impl      APLActionImpl
	spell     *Spell // The spell a cast action casts or queues, whose queue check runs before the condition.
	entryPath string // The path of the config entry the action runs for; empty outside APL rotations.
	rot       *APLRotation

	timerGate        *Spell                   // The cast's spell when a pass may pass over the action on its timers without reading the condition.
	sequenceGate     *APLActionStrictSequence // The Strict Sequence a pass may pass over while the GCD runs, without reading the condition.
	groupGate        *APLActionGroupReference // The group reference a pass may pass over when the GCD passes over all its actions.
	timerGateCanCast []*Spell                 // The spells whose Can Cast the condition reads. With any, only the GCD passes the action over.
	gateExtras       *gateExtras              // Set for the few gates that read more than timers, apart so the struct stays small.

	neverReady    bool // The condition is a constant false, or the action runs a group with no actions.
	skipCondition bool // The condition is a constant true, so it goes unread.
}

// What a gate reads beyond the unit's timers.
type gateExtras struct {
	expects []*APLValueSpellExpectedDpet // The expected damage the condition reads, which logs and runs the target's absorbs.
	dots    *APLActionStrictMultidot     // The Strict Multidot a pass may pass over while its dots are up on every target it reads.
}

func (action *APLAction) Finalize(rot *APLRotation) {
	// Defensive check to prevent nil pointer dereference
	if action == nil || action.impl == nil {
		return
	}

	action.impl.Finalize(rot)
	for _, value := range action.GetAllAPLValues() {
		value.Finalize(rot)
	}
}

func (action *APLAction) IsReady(sim *Simulation) bool {
	return action.conditionHolds(sim) && action.impl.IsReady(sim)
}

// Whether the condition reads true. A constant condition goes unread.
func (action *APLAction) conditionHolds(sim *Simulation) bool {
	return !action.neverReady && (action.condition == nil || action.skipCondition || action.condition.GetBool(sim))
}

// IsReady for a pass over the priority list or a group. A cast that waits on the GCD or its cooldown beyond the
// spell queue window is not ready, nor is a Strict Sequence that waits on the GCD, so its condition goes unread
// when reading it changes no state. A group reference reads its actions the same way. Other walks call IsReady,
// which skips only a constant condition, so a walk ahead of a Strict Sequence dropping its queued spell fills the
// variable caches.
func (action *APLAction) readyInPass(sim *Simulation) bool {
	if spell := action.timerGate; spell != nil && action.waitsOnTimers(sim, spell) && (action.gateExtras == nil || action.expectsUnseen(sim)) {
		return false
	}
	if sequence := action.sequenceGate; sequence != nil && action.sequenceWaitsOnGCD(sim, sequence) &&
		(action.gateExtras == nil || action.expectsUnseen(sim)) {
		return false
	}
	if group, ok := action.impl.(*APLActionGroupReference); ok {
		return action.conditionHolds(sim) && group.readyInPass(sim)
	}
	return action.IsReady(sim)
}

// Whether the expected damage the condition reads would leave no trace: the sim does not log, where each one logs
// its damage, and no target has a damage taken modifier, where an absorb would take it off its shield.
func (action *APLAction) expectsUnseen(sim *Simulation) bool {
	if action.gateExtras.expects == nil {
		return true
	}
	if sim.Log != nil {
		return false
	}
	for _, value := range action.gateExtras.expects {
		if target := value.targetRef.Get(); target != nil && len(target.DynamicDamageTakenModifiers) > 0 {
			return false
		}
	}
	return true
}

// The GCD and cooldown checks CanQueue starts with. For a spell that starts the GCD, a Can Cast the condition
// reads stops at the same GCD check, ahead of the cost check that writes the spell's current cost. A Strict
// Multidot also waits while its dots are up, unless the condition reads a Can Cast, which would reach the cost check.
func (action *APLAction) waitsOnTimers(sim *Simulation, spell *Spell) bool {
	if spell.DefaultCast.GCD > 0 && spell.Unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow {
		return action.canCastStopsAtGCD()
	}
	return len(action.timerGateCanCast) == 0 && (spell.rotationTimeToReady(sim) > MaxSpellQueueWindow ||
		action.gateExtras != nil && action.gateExtras.dots != nil && action.gateExtras.dots.dotsUp(sim))
}

// The GCD check a Strict Sequence's IsReady starts with. Its IsReady clears inSequence, which a false condition
// leaves as it is, so the sequence is passed over only while inSequence is clear.
func (action *APLAction) sequenceWaitsOnGCD(sim *Simulation, sequence *APLActionStrictSequence) bool {
	unit := sequence.unit
	return !unit.Rotation.inSequence && unit.GCD.TimeToReady(sim) > MaxSpellQueueWindow && action.canCastStopsAtGCD()
}

// Whether every Can Cast the condition reads stops at its GCD check while the GCD runs.
func (action *APLAction) canCastStopsAtGCD() bool {
	for _, canCast := range action.timerGateCanCast {
		if canCast.DefaultCast.GCD <= 0 {
			return false
		}
	}
	return true
}

// Whether a walk finds the action not ready whenever the unit's GCD runs beyond the spell queue window, reading only
// what changes no state: a line never ready, a cast on its timer gate, or a group reference whose actions all are.
func (action *APLAction) passedOverOnBusyGCD(unit *Unit) bool {
	if action.neverReady {
		return true
	}
	// Whether reading the expected damage leaves a trace is known only at the walk.
	if action.gateExtras != nil && action.gateExtras.expects != nil {
		return false
	}
	if group := action.groupGate; group != nil {
		return group.group != nil && action.canCastStopsAtGCD() && !slices.ContainsFunc(group.group.actions, func(groupAction *APLAction) bool {
			return !groupAction.passedOverOnBusyGCD(unit)
		})
	}
	spell := action.timerGate
	return spell != nil && spell.Unit == unit && spell.DefaultCast.GCD > 0 && action.canCastStopsAtGCD()
}

// The indices of the actions a walk reads: all but those neverReady and, while the unit's GCD runs beyond the
// spell queue window, those passedOverOnBusyGCD. Nothing a walk reads starts the GCD, so it stays beyond the
// window through the walk. The lists are built again after a spell mod changes the GCD of one of the unit's spells.
type walkLines struct {
	ready   []int
	busy    []int
	changes uint32
	built   bool
}

func (lines *walkLines) get(unit *Unit, actions []*APLAction, busy bool) []int {
	if !lines.built || lines.changes != unit.gcdChanges {
		lines.ready, lines.busy = lines.ready[:0], lines.busy[:0]
		for i, action := range actions {
			if action.neverReady {
				continue
			}
			lines.ready = append(lines.ready, i)
			if !action.passedOverOnBusyGCD(unit) {
				lines.busy = append(lines.busy, i)
			}
		}
		lines.changes, lines.built = unit.gcdChanges, true
	}
	return Ternary(busy, lines.busy, lines.ready)
}

// Gives a cast, a Multidot, a Strict Sequence or a group reference whose condition changes no state its timer gate.
// Runs once the rotation is built, as a group reference replaces its group's conditions while it finalizes.
func (action *APLAction) setTimerGate() {
	var spell *Spell
	var sequence *APLActionStrictSequence
	var group *APLActionGroupReference
	var unit *Unit
	var canCast []*Spell
	var expects []*APLValueSpellExpectedDpet
	var dots *APLActionStrictMultidot
	switch impl := action.impl.(type) {
	case *APLActionCastSpell:
		spell, unit = impl.spell, impl.spell.Unit
	case *APLActionCastFriendlySpell:
		spell, unit = impl.spell, impl.spell.Unit
	case *APLActionMultidot, *APLActionStrictMultidot:
		// Each target's cast waits on the same timers. The max overlap is read ahead of them.
		spell = castSpellOf(impl)
		unit = spell.Unit
		for _, value := range impl.GetAPLValues() {
			if !readOnlyValue(value, unit, &canCast, &expects) {
				return
			}
		}
		dots, _ = impl.(*APLActionStrictMultidot)
	case *APLActionStrictSequence:
		// A sequence that casts nothing does not wait on the GCD.
		if len(impl.subactionSpells) == 0 {
			return
		}
		sequence, unit = impl, impl.unit
	case *APLActionGroupReference:
		group, unit = impl, impl.rot.unit
	default:
		return
	}
	if action.condition != nil && !readOnlyValue(action.condition, unit, &canCast, &expects) {
		return
	}
	action.timerGate, action.sequenceGate, action.groupGate, action.timerGateCanCast = spell, sequence, group, canCast
	if expects != nil || dots != nil {
		action.gateExtras = &gateExtras{expects: expects, dots: dots}
	}
}

// Sets up the faster reads of the action's own condition and values once the rotation is finalized.
func (action *APLAction) foldConstants() {
	for _, value := range action.impl.GetAPLValues() {
		foldConstants(value)
	}
	constant := action.condition == nil
	if !constant && foldConstants(action.condition) {
		var holds bool
		if constant = constantRead(func() { holds = action.condition.GetBool(nil) }); constant {
			action.neverReady, action.skipCondition = !holds, holds
		}
	}
	// A group with no actions is not ready and reads nothing. A condition read ahead of it may fill a variable's
	// cache, so only a constant one goes unread.
	if group, ok := action.impl.(*APLActionGroupReference); ok && constant && (group.group == nil || len(group.group.actions) == 0) {
		action.neverReady = true
	}
}

// Whether a queued spell holds back the action's cast, which is then not ready whatever its condition says.
func (action *APLAction) heldByQueuedSpell(sim *Simulation) bool {
	return action.spell != nil && action.spell.heldByQueuedSpell(sim)
}

// Whether the action casts spell, itself or one its class spell mask names.
func (action *APLAction) casts(spell *Spell) bool {
	return action.spell != nil && (action.spell == spell || action.spell.Matches(spell.ClassSpellMask))
}

func (action *APLAction) Execute(sim *Simulation) {
	if sim.aplActionExecuted != nil {
		sim.aplActionExecuted(sim, action)
	}
	if sim.Log != nil {
		action.executeLogged(sim)
		return
	}
	action.impl.Execute(sim)
}

// While the sim logs, the action's entry path is the rotation's running entry path until the action returns.
func (action *APLAction) executeLogged(sim *Simulation) {
	rot := action.rot
	if rot == nil {
		action.impl.Execute(sim)
		return
	}
	outer := rot.runningEntryPath
	rot.runningEntryPath = action.entryPath
	action.impl.Execute(sim)
	rot.runningEntryPath = outer
}

// Returns this Action, along with all inner Actions.
func (action *APLAction) GetAllActions() []*APLAction {
	// Defensive check to prevent nil pointer dereference
	if action == nil || action.impl == nil {
		return nil
	}

	actions := action.impl.GetInnerActions()
	actions = append(actions, action)
	return actions
}

// Returns all APLValues used by this action and all of its inner Actions.
func (action *APLAction) GetAllAPLValues() []APLValue {
	var values []APLValue
	for _, a := range action.GetAllActions() {
		// Defensive check to prevent nil pointer dereference
		if a == nil || a.impl == nil {
			continue
		}

		unprocessed := a.impl.GetAPLValues()
		if a.condition != nil {
			unprocessed = append(unprocessed, a.condition)
		}

		for len(unprocessed) > 0 {
			next := unprocessed[len(unprocessed)-1]
			unprocessed = unprocessed[:len(unprocessed)-1]
			if next == nil {
				continue
			}
			values = append(values, next)
			unprocessed = append(unprocessed, next.GetInnerValues()...)
		}
	}
	return FilterSlice(values, func(val APLValue) bool { return val != nil })
}

func (action *APLAction) GetAllSpells() []*Spell {
	var spells []*Spell
	for _, a := range action.GetAllActions() {
		if impl, ok := a.impl.(*APLActionCastSpell); ok {
			spells = append(spells, impl.spell)
		} else if impl, ok := a.impl.(*APLActionMultidot); ok {
			spells = append(spells, impl.spell)
		} else if impl, ok := a.impl.(*APLActionStrictMultidot); ok {
			spells = append(spells, impl.spell)
		} else if impl, ok := a.impl.(*APLActionMultishield); ok {
			spells = append(spells, impl.spell)
		}
	}
	return spells
}

func (action *APLAction) String() string {
	if action.condition == nil {
		return fmt.Sprintf("ACTION = %s", action.impl)
	} else {
		return fmt.Sprintf("IF = %s\nACTION = %s", action.condition, action.impl)
	}
}

type APLActionImpl interface {
	// Returns all inner APL Actions.
	GetInnerActions() []*APLAction

	// Returns all APLValues used by this Action (but not by inner Actions).
	GetAPLValues() []APLValue

	// Performs optional post-processing.
	Finalize(*APLRotation)
	PostFinalize(*APLRotation)

	// Invoked before each sim iteration.
	Reset(*Simulation)

	// Whether this action is available to be used right now.
	IsReady(*Simulation) bool

	// Performs the action.
	Execute(*Simulation)

	// Called only while this action is controlling the rotation.
	GetNextAction(sim *Simulation) *APLAction

	// Swaps each value this action holds in its own fields for what replace gives for it.
	ReplaceAPLValues(replace func(APLValue) APLValue)

	// Pretty-print string for debugging.
	String() string
}

// Provides empty implementations for the action impl interface functions.
type defaultAPLActionImpl struct {
}

func (impl defaultAPLActionImpl) GetInnerActions() []*APLAction            { return nil }
func (impl defaultAPLActionImpl) GetAPLValues() []APLValue                 { return nil }
func (impl defaultAPLActionImpl) Finalize(*APLRotation)                    {}
func (impl defaultAPLActionImpl) PostFinalize(*APLRotation)                {}
func (impl defaultAPLActionImpl) Reset(*Simulation)                        {}
func (impl defaultAPLActionImpl) GetNextAction(*Simulation) *APLAction     { return nil }
func (impl defaultAPLActionImpl) ReplaceAPLValues(func(APLValue) APLValue) {}

func (rot *APLRotation) newAPLAction(config *proto.APLAction) *APLAction {
	if config == nil {
		return nil
	}

	impl := rot.newAPLActionImpl(config)
	if impl == nil {
		// Don't create an action with a nil implementation
		return nil
	}

	condition := rot.coerceTo(rot.newAPLValue(config.Condition), proto.APLValueType_ValueTypeBool)
	if config.Condition != nil && config.Condition.Value != nil && condition == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "Condition could not be resolved and will be treated as always true. Add an 'Aura Known' check if this action should be skipped when the aura is absent.")
	}

	// Track the impl so its spells are still removed from MCD auto-casting.
	if condition != nil {
		if constVal, ok := condition.(*APLValueConst); ok && constVal.valType == proto.APLValueType_ValueTypeBool {
			if !constVal.boolVal {
				rot.prunedActions = append(rot.prunedActions, impl)
				return nil
			}
			// Const true condition is equivalent to no condition.
			condition = nil
		}
	}

	return newAPLActionEntry(condition, impl)
}

// Builds a rotation entry and hands it to the actions that read their own entry's condition.
func newAPLActionEntry(condition APLValue, impl APLActionImpl) *APLAction {
	action := &APLAction{
		condition: condition,
		impl:      impl,
		spell:     castSpellOf(impl),
	}
	switch impl := impl.(type) {
	case *APLActionStrictMultidot:
		impl.entry = action
	case *APLActionGroupReference:
		impl.entry = action
	case *APLActionMove:
		impl.entry = action
	}
	return action
}

func removeFromMajorCooldowns(action APLActionImpl, character *Character) {
	if spell := castSpellOf(action); spell != nil {
		character.removeInitialMajorCooldown(spell.ActionID)
	}
}

func (rot *APLRotation) newAPLActionImpl(config *proto.APLAction) APLActionImpl {
	if config == nil {
		fmt.Println("newAPLActionImpl called with nil config")
		return nil
	}

	customAction := rot.unit.Env.GetAgentFromUnit(rot.unit).NewAPLAction(rot, config)
	if customAction != nil {
		return customAction
	}

	switch config.Action.(type) {
	// Casting
	case *proto.APLAction_CastSpell:
		return rot.newActionCastSpell(config.GetCastSpell())
	case *proto.APLAction_CastFriendlySpell:
		return rot.newActionCastFriendlySpell(config.GetCastFriendlySpell())
	case *proto.APLAction_ChannelSpell:
		return rot.newActionChannelSpell(config.GetChannelSpell())
	case *proto.APLAction_Multidot:
		return rot.newActionMultidot(config.GetMultidot())
	case *proto.APLAction_StrictMultidot:
		return rot.newActionStrictMultidot(config.GetStrictMultidot())
	case *proto.APLAction_Multishield:
		return rot.newActionMultishield(config.GetMultishield())
	case *proto.APLAction_CastAllStatBuffCooldowns:
		return rot.newActionCastAllStatBuffCooldowns(config.GetCastAllStatBuffCooldowns())
	case *proto.APLAction_AutocastOtherCooldowns:
		return rot.newActionAutocastOtherCooldowns(config.GetAutocastOtherCooldowns())

	// Timing
	case *proto.APLAction_Wait:
		return rot.newActionWait(config.GetWait())
	case *proto.APLAction_WaitUntil:
		return rot.newActionWaitUntil(config.GetWaitUntil())
	case *proto.APLAction_Schedule:
		return rot.newActionSchedule(config.GetSchedule())

	// Sequences
	case *proto.APLAction_Sequence:
		return rot.newActionSequence(config.GetSequence())
	case *proto.APLAction_ResetSequence:
		return rot.newActionResetSequence(config.GetResetSequence())
	case *proto.APLAction_StrictSequence:
		return rot.newActionStrictSequence(config.GetStrictSequence())

	// Misc
	case *proto.APLAction_ChangeTarget:
		return rot.newActionChangeTarget(config.GetChangeTarget())
	case *proto.APLAction_ActivateAura:
		return rot.newActionActivateAura(config.GetActivateAura())
	case *proto.APLAction_ActivateAuraWithStacks:
		return rot.newActionActivateAuraWithStacks(config.GetActivateAuraWithStacks())
	case *proto.APLAction_ActivateAllStatBuffProcAuras:
		return rot.newActionActivateAllStatBuffProcAuras(config.GetActivateAllStatBuffProcAuras())
	case *proto.APLAction_CancelAura:
		return rot.newActionCancelAura(config.GetCancelAura())
	case *proto.APLAction_TriggerIcd:
		return rot.newActionTriggerICD(config.GetTriggerIcd())
	case *proto.APLAction_ItemSwap:
		return rot.newActionItemSwap(config.GetItemSwap())
	case *proto.APLAction_Move:
		return rot.newActionMove(config.GetMove())
	case *proto.APLAction_MoveDuration:
		return rot.newActionMoveDuration(config.GetMoveDuration())
	case *proto.APLAction_PetAttack:
		return rot.newActionPetAttack(config.GetPetAttack())
	case *proto.APLAction_StartAttack:
		return rot.newActionStartAttack(config.GetStartAttack())
	case *proto.APLAction_CustomRotation:
		return rot.newActionCustomRotation(config.GetCustomRotation())
	case *proto.APLAction_GroupReference:
		return rot.newActionGroupReference(config.GetGroupReference())

	default:
		return nil
	}
}

// Default implementation of Agent.NewAPLAction so each spec doesn't need this boilerplate.
func (unit *Unit) NewAPLAction(rot *APLRotation, config *proto.APLAction) APLActionImpl {
	return nil
}
