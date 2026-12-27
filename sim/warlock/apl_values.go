package warlock

import (
	"fmt"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

func (warlock *Warlock) NewAPLValue(rot *core.APLRotation, config *proto.APLValue) core.APLValue {
	switch config.Value.(type) {
	case *proto.APLValue_WarlockIsAssignedCurse:
		return warlock.newValueWarlockIsAssignedCurse(rot, config.GetWarlockIsAssignedCurse())
	case *proto.APLValue_WarlockActivePet:
		return warlock.newValueWarlockActivePet(rot, config.GetWarlockActivePet())
	case *proto.APLValue_WarlockAssignedCurseIsActive:
		return warlock.newValueWarlockAssignedCurseIsActive(rot, config.GetWarlockAssignedCurseIsActive())
	case *proto.APLValue_WarlockBaneIsActiveOnAllTargets:
		return &APLValueWarlockActiveOnAllTargets{spells: core.MapSlice(warlock.Banes, newDebuffReading), label: "Bane Is Active On All Targets"}
	case *proto.APLValue_WarlockAssignedCurseIsActiveOnAllTargets:
		// With no curse assigned it holds no spell and reads false, with no validation warning.
		value := &APLValueWarlockActiveOnAllTargets{label: "Assigned Curse Is Active On All Targets (none)"}
		if curse := warlock.GetAssignedCurse(); curse != nil {
			value.spells = []debuffReading{newDebuffReading(curse)}
			value.label = fmt.Sprintf("Assigned Curse Is Active On All Targets (%s)", curse.ActionID)
		}
		return value
	case *proto.APLValue_WarlockTimeToHalfTick:
		return warlock.newValueWarlockTimeToHalfTick(rot, config.GetWarlockTimeToHalfTick(), config.Uuid)
	default:
		return nil
	}
}

type APLValueWarlockTimeToHalfTick struct {
	core.DefaultAPLValueImpl
	target core.UnitReference
	dots   []*core.Spell // Every registered rank of the effect
	label  string
}

func (warlock *Warlock) newValueWarlockTimeToHalfTick(rot *core.APLRotation, config *proto.APLValueWarlockTimeToHalfTick, uuid *proto.UUID) core.APLValue {
	target := rot.GetTargetUnit(config.TargetUnit)
	if target.Get() == nil {
		return nil
	}
	mask := map[proto.APLValueWarlockTimeToHalfTick_WrackDot]int64{
		proto.APLValueWarlockTimeToHalfTick_Corruption:  WarlockSpellCorruption,
		proto.APLValueWarlockTimeToHalfTick_SiphonLife:  WarlockSpellSiphonLife,
		proto.APLValueWarlockTimeToHalfTick_BaneOfAgony: WarlockSpellBaneOfAgony,
	}[config.Dot]
	var dots []*core.Spell
	for _, spell := range warlock.afflictionDots {
		if spell.Matches(mask) {
			dots = append(dots, spell)
		}
	}
	if len(dots) == 0 {
		rot.ValidationMessageByUUID(uuid, proto.LogLevel_Warning, "Time To Half Tick: the warlock does not know %s", config.Dot)
		return nil
	}
	return &APLValueWarlockTimeToHalfTick{target: target, dots: dots, label: fmt.Sprintf("Time To Half Tick(%s)", config.Dot)}
}

func (x *APLValueWarlockTimeToHalfTick) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeDuration
}

// The dot ticks on its expiry less whole normal periods, and Wrack adds the points between them on its own
// period's grid from the expiry. The half tick read is the latest such point before the expiry that is after now
// and after the instant the dot is up from, so a half tick due at this instant reads as the next one.
func (x *APLValueWarlockTimeToHalfTick) GetDuration(sim *core.Simulation) time.Duration {
	for _, spell := range x.dots {
		dot := spell.Dot(x.target.Get())
		remaining, upFrom := dot.RemainingWithHardcast(sim)
		if remaining <= 0 {
			continue
		}
		// An effect read from a hardcast's end ticks at the period it lands with, one up now at its own.
		normal := core.TernaryDuration(upFrom > sim.CurrentTime, dot.CalcTickPeriod(), dot.TickPeriod())
		fast := wrackHalfPeriod(dot, normal)
		// Points from the expiry back: the half tick is j fast periods before it, j*fast short of the time
		// left after the instant the dot is up from.
		upFor := remaining - (upFrom - sim.CurrentTime)
		for j := int64((upFor - 1) / fast); j > 0; j-- {
			if back := time.Duration(j) * fast; back%normal != 0 {
				return remaining - back
			}
		}
		return 0
	}
	return 0
}

func (x *APLValueWarlockTimeToHalfTick) String() string {
	return x.label
}

// True while every target that is up holds one of the spells.
type APLValueWarlockActiveOnAllTargets struct {
	core.DefaultAPLValueImpl
	spells []debuffReading
	label  string
}

func (x *APLValueWarlockActiveOnAllTargets) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeBool
}

func (x *APLValueWarlockActiveOnAllTargets) GetBool(sim *core.Simulation) bool {
	for _, target := range sim.Encounter.ActiveTargetUnits {
		if !slices.ContainsFunc(x.spells, func(spell debuffReading) bool { return spell.activeOn(target) }) {
			return false
		}
	}
	return true
}

func (x *APLValueWarlockActiveOnAllTargets) String() string {
	return x.label
}

func anyActiveOn(spells []*core.Spell, target *core.Unit) bool {
	for _, spell := range spells {
		if activeOn(spell, target) {
			return true
		}
	}
	return false
}

// Whether the spell's dot or one of its debuffs is up on the target.
func activeOn(spell *core.Spell, target *core.Unit) bool {
	dot := spell.Dot(target)
	return (dot != nil && dot.IsActive()) || spell.RelatedAuraArrays.AnyActive(target)
}

// A spell as a rotation value reads it: its dot or one of its debuffs up on the target, read as it is, since
// Banes and curses are instant and never the running hardcast. The arrays come out of the RelatedAuraArrays
// map once, as a value reads them every rotation pass and ranging over a map costs more than the check.
type debuffReading struct {
	spell *core.Spell
	auras []core.AuraArray
}

func newDebuffReading(spell *core.Spell) debuffReading {
	reading := debuffReading{spell: spell}
	for _, auras := range spell.RelatedAuraArrays {
		reading.auras = append(reading.auras, auras)
	}
	return reading
}

func (reading debuffReading) activeOn(target *core.Unit) bool {
	if dot := reading.spell.Dot(target); dot != nil && dot.IsActive() {
		return true
	}
	for _, auras := range reading.auras {
		if auras.Get(target).IsActive() {
			return true
		}
	}
	return false
}

type APLValueWarlockAssignedCurseIsActive struct {
	core.DefaultAPLValueImpl
	target core.UnitReference
	curse  debuffReading // Holds no spell when no curse is assigned.
}

func (warlock *Warlock) newValueWarlockAssignedCurseIsActive(rot *core.APLRotation, config *proto.APLValueWarlockAssignedCurseIsActive) core.APLValue {
	target := rot.GetTargetUnit(config.TargetUnit)

	if target.Get() == nil {
		return nil
	}
	value := &APLValueWarlockAssignedCurseIsActive{target: target}
	if curse := warlock.GetAssignedCurse(); curse != nil {
		value.curse = newDebuffReading(curse)
	}
	return value
}

func (x *APLValueWarlockAssignedCurseIsActive) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeBool
}

func (x *APLValueWarlockAssignedCurseIsActive) GetBool(sim *core.Simulation) bool {
	return x.curse.spell != nil && x.curse.activeOn(x.target.Get())
}

func (x *APLValueWarlockAssignedCurseIsActive) String() string {
	if x.curse.spell == nil {
		return "Is Assigned Curse Active (none)"
	}
	return fmt.Sprintf("Is Assigned Curse Active (%s)", x.curse.spell.ActionID)
}

type APLValueWarlockIsAssignedCurse struct {
	core.DefaultAPLValueImpl
	warlock         *Warlock
	isAssignedCurse bool
}

func (x *APLValueWarlockIsAssignedCurse) GetSpellFromAction(sim *core.Simulation) *core.Spell {
	return x.warlock.GetAssignedCurse()
}

func (warlock *Warlock) newValueWarlockIsAssignedCurse(_ *core.APLRotation, config *proto.APLValueWarlockIsAssignedCurse) core.APLValue {
	isAssignedCurse := config.CurseType == warlock.Options.CurseOptions

	return &APLValueWarlockIsAssignedCurse{
		warlock:         warlock,
		isAssignedCurse: isAssignedCurse,
	}
}

func (x *APLValueWarlockIsAssignedCurse) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeBool
}

func (x *APLValueWarlockIsAssignedCurse) GetBool(sim *core.Simulation) bool {
	return x.isAssignedCurse
}

func (x *APLValueWarlockIsAssignedCurse) String() string {
	return fmt.Sprintf("Is Assigned Curse (%t)", x.isAssignedCurse)
}

type APLValueWarlockActivePet struct {
	core.DefaultAPLValueImpl
	warlock *Warlock
	summon  proto.WarlockOptions_Summon
}

func (warlock *Warlock) newValueWarlockActivePet(_ *core.APLRotation, config *proto.APLValueWarlockActivePet) core.APLValue {
	return &APLValueWarlockActivePet{
		warlock: warlock,
		summon:  config.Summon,
	}
}

func (x *APLValueWarlockActivePet) Type() proto.APLValueType {
	return proto.APLValueType_ValueTypeBool
}

func (x *APLValueWarlockActivePet) GetBool(_ *core.Simulation) bool {
	pet := x.warlock.ActivePet
	if pet == nil || !pet.IsEnabled() {
		return x.summon == proto.WarlockOptions_NoSummon
	}
	return pet.summon == x.summon
}

func (x *APLValueWarlockActivePet) String() string {
	return fmt.Sprintf("Active Pet Is (%s)", x.summon)
}

func (warlock *Warlock) NewAPLAction(rot *core.APLRotation, config *proto.APLAction) core.APLActionImpl {
	switch config.Action.(type) {
	case *proto.APLAction_CastWarlockAssignedCurse:
		return warlock.newActionWarlockAssignedCurseAction(rot, config.GetCastWarlockAssignedCurse())
	default:
		return nil
	}
}

type APLActionCastWarlockAssignedCurse struct {
	warlock *Warlock
	target  core.UnitReference
}

func (x *APLActionCastWarlockAssignedCurse) GetInnerActions() []*core.APLAction { return nil }
func (x *APLActionCastWarlockAssignedCurse) GetAPLValues() []core.APLValue      { return nil }
func (x *APLActionCastWarlockAssignedCurse) Finalize(*core.APLRotation)         {}
func (x *APLActionCastWarlockAssignedCurse) PostFinalize(*core.APLRotation)     {}
func (x *APLActionCastWarlockAssignedCurse) GetNextAction(*core.Simulation) *core.APLAction {
	return nil
}
func (x *APLActionCastWarlockAssignedCurse) ReplaceAPLValues(func(core.APLValue) core.APLValue) {}

func (x *APLActionCastWarlockAssignedCurse) GetSpellFromAction(sim *core.Simulation) *core.Spell {
	return x.warlock.GetAssignedCurse()
}

func (warlock *Warlock) newActionWarlockAssignedCurseAction(rot *core.APLRotation, config *proto.APLActionCastWarlockAssignedCurse) core.APLActionImpl {
	target := rot.GetTargetUnit(nil)
	if curse := warlock.GetAssignedCurse(); curse != nil {
		target = rot.CastTarget(curse, config.Target)
	}
	if target.Get() == nil {
		return nil
	}
	return &APLActionCastWarlockAssignedCurse{
		warlock: warlock,
		target:  target,
	}
}

func (x *APLActionCastWarlockAssignedCurse) Execute(sim *core.Simulation) {
	x.GetSpellFromAction(sim).CastOrQueue(sim, x.target.Get())
}

func (x *APLActionCastWarlockAssignedCurse) IsReady(sim *core.Simulation) bool {
	spell := x.GetSpellFromAction(sim)
	return spell != nil && spell.CanCastOrQueue(sim, x.target.Get())
}

func (x *APLActionCastWarlockAssignedCurse) Reset(*core.Simulation) {}

func (x *APLActionCastWarlockAssignedCurse) String() string {
	curse := x.warlock.GetAssignedCurse()
	if curse == nil {
		return "Cast Assigned Curse(none)"
	}
	return fmt.Sprintf("Cast Assigned Curse(%s)", curse.ActionID)
}

// Nil under NoCurse. Elements is the default: any value it does not name falls back to it.
func (warlock *Warlock) GetAssignedCurse() *core.Spell {
	switch warlock.Options.CurseOptions {
	case proto.WarlockOptions_NoCurse:
		return nil
	case proto.WarlockOptions_Recklessness:
		return warlock.CurseOfRecklessness
	case proto.WarlockOptions_Weakness:
		return warlock.CurseOfWeakness
	}
	return warlock.CurseOfElements
}
