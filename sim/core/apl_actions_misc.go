package core

import (
	"fmt"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

type APLActionChangeTarget struct {
	defaultAPLActionImpl
	unit      *Unit
	newTarget UnitReference

	lastExecutedAt time.Duration
}

func (rot *APLRotation) newActionChangeTarget(config *proto.APLActionChangeTarget) APLActionImpl {
	newTarget := rot.GetTargetUnit(config.NewTarget)
	if newTarget.Get() == nil {
		return nil
	}
	// Auto attacks, pets, procs and every cast that names no target go at the current target, so it is always an enemy.
	if !rot.unit.IsOpponent(newTarget.Get()) {
		rot.ValidationMessage(proto.LogLevel_Warning, "Change Target takes an enemy, not %s. A heal or buff names its friend on its own cast line.", newTarget.Get().Label)
		return nil
	}
	return &APLActionChangeTarget{
		unit:      rot.unit,
		newTarget: newTarget,
	}
}
func (action *APLActionChangeTarget) Reset(sim *Simulation) {
	action.lastExecutedAt = NeverExpires
}
func (action *APLActionChangeTarget) IsReady(sim *Simulation) bool {
	// Prevent infinite loops by only allowing this action to be performed once at each timestamp.
	// A change to the unit already targeted is not ready. Inside a sequence such a step is ready and
	// does nothing, so the sequence goes on.
	if action.lastExecutedAt == sim.CurrentTime {
		return false
	}
	return action.newTarget.Get() != action.unit.CurrentTarget || action.unit.Rotation.inSequence
}
func (action *APLActionChangeTarget) Execute(sim *Simulation) {
	action.lastExecutedAt = sim.CurrentTime
	newTarget := action.newTarget.Get()
	if newTarget == action.unit.CurrentTarget {
		return
	}
	action.unit.SetCurrentTarget(sim, newTarget)
	action.unit.choseTarget = true
}
func (action *APLActionChangeTarget) String() string {
	return fmt.Sprintf("Change Target(%s)", action.newTarget.Get().Label)
}

type APLActionCancelAura struct {
	defaultAPLActionImpl
	aura *Aura
}

type APLActionActivateAura struct {
	defaultAPLActionImpl
	aura *Aura
}

func (rot *APLRotation) newActionCancelAura(config *proto.APLActionCancelAura) APLActionImpl {
	aura := rot.GetAPLAura(rot.GetSourceUnit(&proto.UnitReference{Type: proto.UnitReference_Self}), config.AuraId)
	if aura.Get() == nil {
		return nil
	}
	return &APLActionCancelAura{
		aura: aura.Get(),
	}
}

func (rot *APLRotation) newActionActivateAura(config *proto.APLActionActivateAura) APLActionImpl {
	aura := rot.GetAPLAura(rot.GetSourceUnit(&proto.UnitReference{Type: proto.UnitReference_Self}), config.AuraId)
	if aura.Get() == nil {
		return nil
	}
	return &APLActionActivateAura{
		aura: aura.Get(),
	}
}

func (action *APLActionCancelAura) IsReady(sim *Simulation) bool {
	return action.aura.IsActive()
}
func (action *APLActionCancelAura) Execute(sim *Simulation) {
	if sim.Log != nil {
		action.aura.Unit.Log(sim, "Cancelling aura %s", action.aura.ActionID)
	}
	action.aura.Deactivate(sim)
}
func (action *APLActionCancelAura) String() string {
	return fmt.Sprintf("Cancel Aura(%s)", action.aura.ActionID)
}

func (action *APLActionActivateAura) IsReady(sim *Simulation) bool {
	return (action.aura.Icd == nil) || action.aura.Icd.IsReady(sim)
}

func (action *APLActionActivateAura) Execute(sim *Simulation) {
	if !action.IsReady(sim) {
		if sim.Log != nil {
			action.aura.Unit.Log(sim, "Could not activate aura %s because it's not ready", action.aura.ActionID)
		}
		return
	}

	if sim.Log != nil {
		action.aura.Unit.Log(sim, "Activating aura %s", action.aura.ActionID)
	}

	action.aura.Activate(sim)
	if action.aura.Icd != nil {
		action.aura.Icd.Use(sim)
	}
}

func (action *APLActionActivateAura) String() string {
	return fmt.Sprintf("Activate Aura(%s)", action.aura.ActionID)
}

type APLActionActivateAuraWithStacks struct {
	defaultAPLActionImpl
	aura      *Aura
	numStacks int32
}

func (rot *APLRotation) newActionActivateAuraWithStacks(config *proto.APLActionActivateAuraWithStacks) APLActionImpl {
	aura := rot.GetAPLAura(rot.GetSourceUnit(&proto.UnitReference{Type: proto.UnitReference_Self}), config.AuraId)
	if aura.Get() == nil {
		return nil
	}
	if aura.Get().MaxStacks == 0 {
		rot.ValidationMessage(proto.LogLevel_Warning, "%s is not a stackable aura", ProtoToActionID(config.AuraId))
		return nil
	}
	return &APLActionActivateAuraWithStacks{
		aura:      aura.Get(),
		numStacks: int32(min(config.NumStacks, aura.Get().MaxStacks)),
	}
}
func (action *APLActionActivateAuraWithStacks) IsReady(sim *Simulation) bool {
	return (action.aura.Icd == nil) || action.aura.Icd.IsReady(sim)
}
func (action *APLActionActivateAuraWithStacks) Execute(sim *Simulation) {
	if !action.IsReady(sim) {
		if sim.Log != nil {
			action.aura.Unit.Log(sim, "Could not activate aura %s (%d stacks) because it's not ready", action.aura.ActionID, action.numStacks)
		}
		return
	}
	if sim.Log != nil {
		action.aura.Unit.Log(sim, "Activating aura %s (%d stacks)", action.aura.ActionID, action.numStacks)
	}
	action.aura.Activate(sim)
	action.aura.SetStacks(sim, action.numStacks)
}
func (action *APLActionActivateAuraWithStacks) String() string {
	return fmt.Sprintf("Activate Aura(%s) Stacks(%d)", action.aura.ActionID, action.numStacks)
}

type APLActionActivateAllStatBuffProcAuras struct {
	defaultAPLActionImpl
	character *Character

	swapSet          proto.APLActionItemSwap_SwapSet
	statTypesToMatch []stats.Stat

	allProcAuras  []*StatBuffAura
	allSubactions []*APLActionActivateAura
}

func (rot *APLRotation) newActionActivateAllStatBuffProcAuras(config *proto.APLActionActivateAllStatBuffProcAuras) APLActionImpl {

	unit := rot.unit
	character := unit.Env.Raid.GetPlayerFromUnit(unit).GetCharacter()
	statTypesToMatch := stats.IntTupleToStatsList(config.StatType1, config.StatType2, config.StatType3)
	allProcAuras := FilterSlice(character.GetMatchingItemProcAuras(statTypesToMatch, 0), func(aura *StatBuffAura) bool {
		return (aura.IsSwapped && (config.SwapSet == proto.APLActionItemSwap_Swap1)) || (!aura.IsSwapped && (config.SwapSet == proto.APLActionItemSwap_Main))
	})
	allSubactions := MapSlice(allProcAuras, func(statBuffAura *StatBuffAura) *APLActionActivateAura {
		return &APLActionActivateAura{
			aura: statBuffAura.Aura,
		}
	})

	if !character.ItemSwap.IsEnabled() && config.SwapSet != proto.APLActionItemSwap_Main {
		rot.ValidationMessage(proto.LogLevel_Warning, "No swap set configured in Settings.")
		return nil
	} else if len(allProcAuras) == 0 {
		rot.ValidationMessage(proto.LogLevel_Warning, "There are no proc items buffing the specified stat type(s) for the specified item set.")
		return nil
	}

	action := &APLActionActivateAllStatBuffProcAuras{
		character:        character,
		statTypesToMatch: statTypesToMatch,
		allProcAuras:     allProcAuras,
		allSubactions:    allSubactions,
		swapSet:          config.SwapSet,
	}

	actionIDs := MapSlice(allProcAuras, func(aura *StatBuffAura) ActionID {
		return aura.ActionID
	})

	rot.ValidationMessage(proto.LogLevel_Information, "%s will activate the following Auras: %s", action, StringFromActionIDs(actionIDs))

	return action
}

func (action *APLActionActivateAllStatBuffProcAuras) IsReady(sim *Simulation) bool {
	return true
}

func (action *APLActionActivateAllStatBuffProcAuras) Execute(sim *Simulation) {
	if action.character.ItemSwap.IsEnabled() && (action.swapSet != action.character.ItemSwap.swapSet) {
		return
	}
	for _, subaction := range action.allSubactions {
		subaction.Execute(sim)
	}
}

func (action *APLActionActivateAllStatBuffProcAuras) String() string {
	return fmt.Sprintf("Activate All Stat Buff Proc Auras (%s) for swap set: %s", StringFromStatTypes(action.statTypesToMatch), action.swapSet)
}

type APLActionTriggerICD struct {
	defaultAPLActionImpl
	aura *Aura
}

func (rot *APLRotation) newActionTriggerICD(config *proto.APLActionTriggerICD) APLActionImpl {
	aura := rot.GetAPLICDAura(rot.GetSourceUnit(&proto.UnitReference{Type: proto.UnitReference_Self}), config.AuraId)
	if aura.Get() == nil {
		return nil
	}
	return &APLActionTriggerICD{
		aura: aura.Get(),
	}
}
func (action *APLActionTriggerICD) IsReady(sim *Simulation) bool {
	return action.aura.IsActive()
}
func (action *APLActionTriggerICD) Execute(sim *Simulation) {
	if sim.Log != nil {
		action.aura.Unit.Log(sim, "Triggering ICD %s", action.aura.ActionID)
	}
	action.aura.Icd.Use(sim)
}
func (action *APLActionTriggerICD) String() string {
	return fmt.Sprintf("Trigger ICD(%s)", action.aura.ActionID)
}

type APLActionItemSwap struct {
	defaultAPLActionImpl
	character *Character
	swapSet   proto.APLActionItemSwap_SwapSet
}

func (rot *APLRotation) newActionItemSwap(config *proto.APLActionItemSwap) APLActionImpl {
	if config.SwapSet == proto.APLActionItemSwap_Unknown {
		rot.ValidationMessage(proto.LogLevel_Warning, "Unknown item swap set")
		return nil
	}

	character := rot.unit.Env.Raid.GetPlayerFromUnit(rot.unit).GetCharacter()
	if !character.ItemSwap.IsEnabled() {
		if config.SwapSet != proto.APLActionItemSwap_Main {
			rot.ValidationMessage(proto.LogLevel_Warning, "No swap set configured in Settings.")
		}
		return nil
	}

	return &APLActionItemSwap{
		character: character,
		swapSet:   config.SwapSet,
	}
}
func (action *APLActionItemSwap) IsReady(sim *Simulation) bool {
	return (action.swapSet == proto.APLActionItemSwap_Main) == action.character.ItemSwap.IsSwapped()
}
func (action *APLActionItemSwap) Execute(sim *Simulation) {
	if action.character.ItemSwap.swapSet == action.swapSet {
		if sim.Log != nil {
			action.character.Log(sim, "Item Swap already set to %s", action.swapSet)
		}
	} else {
		if sim.Log != nil {
			action.character.Log(sim, "Item Swap to set %s", action.swapSet)
		}
	}

	action.character.ItemSwap.SwapItems(sim, action.swapSet, false)
}
func (action *APLActionItemSwap) String() string {
	return fmt.Sprintf("Item Swap(%s)", action.swapSet)
}

type APLActionMove struct {
	defaultAPLActionImpl
	unit      *Unit
	moveRange APLValue

	recheckWhileMoving bool
	entry              *APLAction // The rotation entry, whose condition the walk is held to.
}

func (rot *APLRotation) newActionMove(config *proto.APLActionMove) APLActionImpl {
	moveRange := rot.coerceTo(rot.newAPLValue(config.RangeFromTarget), proto.APLValueType_ValueTypeFloat)
	if moveRange == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "Move needs a range from the target, ignoring this action")
		return nil
	}
	action := &APLActionMove{
		unit:               rot.unit,
		moveRange:          moveRange,
		recheckWhileMoving: config.RecheckWhileMoving,
	}
	if action.recheckWhileMoving {
		rot.recheckedMoves = append(rot.recheckedMoves, action)
	}
	return action
}
func (action *APLActionMove) GetAPLValues() []APLValue {
	return []APLValue{action.moveRange}
}
func (action *APLActionMove) ReplaceAPLValues(replace func(APLValue) APLValue) {
	action.moveRange = replace(action.moveRange)
}

// At each look of the rotation during this action's walk: the walk stops where it is once the condition is
// false, and turns to the range once it changes. A walk something else replaced or that ended is let go.
func (action *APLActionMove) recheck(sim *Simulation) {
	walk := action.unit.movementAction
	if walk == nil || walk.move != action {
		return
	}
	if action.entry != nil && action.entry.condition != nil && !action.entry.condition.GetBool(sim) {
		if sim.Log != nil {
			action.unit.Log(sim, "[DEBUG] Stopping at %.1f yards", action.unit.targetYardsFrom(action.unit.at))
		}
		action.unit.StopMoving(sim)
		return
	}
	if unit := action.unit; action.yards(sim) != walk.yards || unit.spotOf(unit.CurrentTarget) != unit.spotOf(walk.target) {
		action.Execute(sim)
	}
}

// Walks along with a target on its way that is at the range now, unless it outruns the unit.
func (action *APLActionMove) keepUp(sim *Simulation) bool {
	unit, target, yards := action.unit, action.unit.CurrentTarget, action.yards(sim)
	if !unit.caughtUp(target, yards, 0) {
		return false
	}
	lead := target.movementAction
	if lead.NextActionAt <= sim.CurrentTime || lead.velocity.length() > unit.GetMovementSpeed() {
		return false
	}
	dest := lead.dest.toward(unit.at.plus(lead.dest.minus(target.at)), yards)
	way, seconds := dest.minus(unit.at), (lead.NextActionAt - sim.CurrentTime).Seconds()
	unit.walkAlong(sim, target, yards, Spot{way.X / seconds, way.Y / seconds}, dest, true)
	unit.movementAction.move = action
	return true
}

// A range below 0 is as close as the target itself.
func (action *APLActionMove) yards(sim *Simulation) float64 {
	return max(action.moveRange.GetFloat(sim), 0)
}
func (action *APLActionMove) IsReady(sim *Simulation) bool {
	isPrepull := sim.CurrentTime < 0
	return !action.unit.Moving && !action.unit.heldOut && (!action.inPlace(sim) || isPrepull) && action.unit.Hardcast.Expires < sim.CurrentTime && !action.unit.walkEndsChannel()
}

// How far a walking target gets off the range before a unit in Auto Shot's steps after it. Each step cuts a windup short.
const autoShotSlack = 2.0

// A walking target at the range now is one to walk along with for a Move that re-checks and one to stay put for otherwise.
func (action *APLActionMove) inPlace(sim *Simulation) bool {
	unit, target, yards := action.unit, action.unit.CurrentTarget, action.yards(sim)
	if unit.inPlace(target, yards) {
		return true
	}
	if action.recheckWhileMoving || target == nil || target.movementAction == nil {
		return false
	}
	aa := &unit.AutoAttacks
	return unit.caughtUp(target, yards, TernaryFloat64(aa.AutoSwingRanged && aa.ranged.IsInRange(), autoShotSlack, 0))
}
func (action *APLActionMove) Execute(sim *Simulation) {
	yards := action.yards(sim)
	if sim.Log != nil {
		action.unit.Log(sim, "[DEBUG] Moving to %.1f yards", yards)
	}

	if action.recheckWhileMoving && action.keepUp(sim) {
		return
	}
	action.unit.moveTo(action.unit.CurrentTarget, yards, sim, true)
	if action.recheckWhileMoving && action.unit.Moving {
		action.unit.movementAction.move = action
	}
}
func (action *APLActionMove) String() string {
	return fmt.Sprintf("Move(%s)", action.moveRange)
}

type APLActionPetAttack struct {
	defaultAPLActionImpl
	character *Character
}

func (rot *APLRotation) newActionPetAttack(_ *proto.APLActionPetAttack) APLActionImpl {
	character := rot.unit.Env.Raid.GetPlayerFromUnit(rot.unit).GetCharacter()
	if len(character.Pets) == 0 {
		rot.ValidationMessage(proto.LogLevel_Warning, "No pet to attack with.")
		return nil
	}
	return &APLActionPetAttack{
		character: character,
	}
}
func (action *APLActionPetAttack) IsReady(_ *Simulation) bool {
	return true
}
func (action *APLActionPetAttack) Execute(sim *Simulation) {
	for _, pet := range action.character.Pets {
		if pet.IsEnabled() {
			pet.AttackBeforePull(sim)
		}
	}
}
func (action *APLActionPetAttack) String() string {
	return "Pet Attack()"
}

type APLActionStartAttack struct {
	defaultAPLActionImpl
	aa *AutoAttacks
}

func (rot *APLRotation) newActionStartAttack(_ *proto.APLActionStartAttack) APLActionImpl {
	if !rot.unit.AutoAttacks.AutoSwingMelee {
		rot.ValidationMessage(proto.LogLevel_Warning, "No melee attack to start.")
		return nil
	}
	return &APLActionStartAttack{aa: &rot.unit.AutoAttacks}
}
func (action *APLActionStartAttack) IsReady(_ *Simulation) bool {
	return !action.aa.meleeAttackOn
}
func (action *APLActionStartAttack) Execute(sim *Simulation) {
	action.aa.StartMeleeAttack(sim)
}
func (action *APLActionStartAttack) String() string {
	return "Start Attack()"
}

type APLActionCustomRotation struct {
	defaultAPLActionImpl
	unit  *Unit
	agent Agent

	lastExecutedAt time.Duration
}

func (rot *APLRotation) newActionCustomRotation(config *proto.APLActionCustomRotation) APLActionImpl {
	agent := rot.unit.Env.GetAgentFromUnit(rot.unit)
	if agent == nil {
		panic("Agent not found for custom rotation")
	}

	return &APLActionCustomRotation{
		unit:  rot.unit,
		agent: agent,
	}
}
func (action *APLActionCustomRotation) Reset(sim *Simulation) {
	action.lastExecutedAt = NeverExpires
}
func (action *APLActionCustomRotation) IsReady(sim *Simulation) bool {
	// Prevent infinite loops by only allowing this action to be performed once at each timestamp.
	return action.lastExecutedAt != sim.CurrentTime
}
func (action *APLActionCustomRotation) Execute(sim *Simulation) {
	action.lastExecutedAt = sim.CurrentTime
	action.agent.ExecuteCustomRotation(sim)
}
func (action *APLActionCustomRotation) String() string {
	return "Custom Rotation()"
}

type APLActionMoveDuration struct {
	defaultAPLActionImpl
	unit         *Unit
	moveDuration APLValue
}

func (rot *APLRotation) newActionMoveDuration(config *proto.APLActionMoveDuration) APLActionImpl {
	moveDuration := rot.coerceTo(rot.newAPLValue(config.Duration), proto.APLValueType_ValueTypeDuration)
	if moveDuration == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "Move Duration needs a duration, ignoring this action")
		return nil
	}
	return &APLActionMoveDuration{
		unit:         rot.unit,
		moveDuration: moveDuration,
	}
}
func (action *APLActionMoveDuration) GetAPLValues() []APLValue {
	return []APLValue{action.moveDuration}
}
func (action *APLActionMoveDuration) ReplaceAPLValues(replace func(APLValue) APLValue) {
	action.moveDuration = replace(action.moveDuration)
}

func (action *APLActionMoveDuration) Execute(sim *Simulation) {
	action.unit.MoveDurationByHand(action.moveDuration.GetDuration(sim), sim)
}

func (action *APLActionMoveDuration) IsReady(sim *Simulation) bool {

	// only alow us to move if we're not already moving or movement action is running out this step, and no planned move is under way
	walk := action.unit.movementAction
	if action.unit.heldOut || walk != nil && (walk.then != nil || walk.NextActionAt != sim.CurrentTime) {
		return false
	}

	if action.moveDuration.GetDuration(sim) == time.Duration(0) {
		return false
	}

	// check current casting state
	return (action.unit.Hardcast.Expires < sim.CurrentTime || action.unit.Hardcast.CanMove) && action.unit.ChanneledDot == nil
}

func (action *APLActionMoveDuration) String() string {
	return "MoveDuration()"
}
