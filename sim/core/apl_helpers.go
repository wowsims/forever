package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// Struct for handling unit references, to account for values that can
// change dynamically (e.g. CurrentTarget).
type UnitReference struct {
	Type               proto.UnitReference_Type
	fixedUnit          *Unit
	targetLookupSource *Unit
	randomFriendly     *randomFriendlyTarget
}

// One target dummy for an action pick, shared by every reference in its conditions and cast. A random one, or with
// injured the one with the most health missing, ties to the first in raid order, and a random one when none is hurt.
type randomFriendlyTarget struct {
	units   []*Unit
	unit    *Unit
	injured bool
}

func newRandomFriendlyTarget(raid *Raid, injured bool) *randomFriendlyTarget {
	r := &randomFriendlyTarget{units: MapSlice(raid.GetTargetDummies(), func(dummy *TargetDummy) *Unit { return &dummy.Unit }), injured: injured}
	if len(r.units) > 0 {
		r.unit = r.units[0]
	}
	return r
}

func (r *randomFriendlyTarget) roll(sim *Simulation) {
	if len(r.units) == 0 {
		return
	}
	if r.injured {
		missing := 0.0
		for _, unit := range r.units {
			if unit.HasHealthBar() && unit.MaxHealth()-unit.CurrentHealth() > missing {
				missing, r.unit = unit.MaxHealth()-unit.CurrentHealth(), unit
			}
		}
		if missing > 0 {
			return
		}
	}
	r.unit = r.units[int(sim.RandomFloat("APL Random Friendly Target")*float64(len(r.units)))]
}

func (ur UnitReference) Get() *Unit {
	if ur.fixedUnit != nil {
		return ur.fixedUnit
	} else if ur.randomFriendly != nil {
		return ur.randomFriendly.unit
	} else if ur.targetLookupSource != nil {
		switch ur.Type {
		case proto.UnitReference_PreviousTarget:
			return ur.targetLookupSource.Env.PreviousActiveTargetUnit(ur.targetLookupSource.CurrentTarget)
		case proto.UnitReference_CurrentTarget:
			return ur.targetLookupSource.CurrentTarget
		case proto.UnitReference_NextTarget:
			return ur.targetLookupSource.Env.NextActiveTargetUnit(ur.targetLookupSource.CurrentTarget)
		}
	}

	return nil
}

func (ur *UnitReference) String() string {
	return ur.Get().Label
}

func NewUnitReference(ref *proto.UnitReference, contextUnit *Unit) UnitReference {
	switch {
	case ref == nil,
		ref.Type == proto.UnitReference_Unknown:
		return UnitReference{}
	case ref.Type == proto.UnitReference_PreviousTarget,
		ref.Type == proto.UnitReference_CurrentTarget,
		ref.Type == proto.UnitReference_NextTarget:
		return UnitReference{
			Type:               ref.Type,
			targetLookupSource: contextUnit,
		}
	default:
		return UnitReference{
			fixedUnit: contextUnit.GetUnit(ref),
		}
	}
}

func (rot *APLRotation) getUnit(ref *proto.UnitReference, defaultRef *proto.UnitReference) UnitReference {
	if ref == nil || ref.Type == proto.UnitReference_Unknown {
		return NewUnitReference(defaultRef, rot.unit)
	} else if ref.Type == proto.UnitReference_RandomFriendlyTarget || ref.Type == proto.UnitReference_MostInjuredFriendlyTarget {
		injured := ref.Type == proto.UnitReference_MostInjuredFriendlyTarget
		target, name := &rot.randomFriendlyTarget, "random friendly target"
		if injured {
			target, name = &rot.injuredFriendlyTarget, "most injured friendly target"
		}
		if *target == nil {
			*target = newRandomFriendlyTarget(rot.unit.Env.Raid, injured)
		}
		if (*target).unit == nil {
			rot.ValidationMessage(proto.LogLevel_Warning, "No target dummy found for the %s", name)
		}
		return UnitReference{Type: ref.Type, randomFriendly: *target}
	} else {
		unitRef := NewUnitReference(ref, rot.unit)
		if unitRef.Get() == nil {
			rot.ValidationMessage(proto.LogLevel_Warning, "No unit found matching reference: %s", ref)
		}
		return unitRef
	}
}

func (rot *APLRotation) GetSourceUnit(ref *proto.UnitReference) UnitReference {
	return rot.getUnit(ref, &proto.UnitReference{Type: proto.UnitReference_Self})
}
func (rot *APLRotation) GetTargetUnit(ref *proto.UnitReference) UnitReference {
	return rot.getUnit(ref, &proto.UnitReference{Type: proto.UnitReference_CurrentTarget})
}

type AuraReference struct {
	fixedAura *Aura

	targetRef      UnitReference
	allTargetAuras AuraArray
}

func (ar *AuraReference) Get() *Aura {
	if ar.fixedAura != nil {
		return ar.fixedAura
	} else if ar.targetRef.Get() != nil {
		return ar.allTargetAuras.Get(ar.targetRef.Get())
	} else {
		return nil
	}
}

func (ar *AuraReference) String() string {
	return ar.Get().ActionID.String()
}

func newAuraReferenceHelper(sourceUnit UnitReference, auraId *proto.ActionID, auraGetter func(*Unit, ActionID) *Aura) AuraReference {
	resolvedSourceUnit := sourceUnit.Get()
	if resolvedSourceUnit == nil {
		return AuraReference{}
	} else if sourceUnit.fixedUnit != nil {
		return AuraReference{
			fixedAura: auraGetter(sourceUnit.fixedUnit, ProtoToActionID(auraId)),
		}
	} else {
		auras := make([]*Aura, len(resolvedSourceUnit.Env.AllUnits))
		for _, unit := range resolvedSourceUnit.Env.AllUnits {
			auras[unit.UnitIndex] = auraGetter(unit, ProtoToActionID(auraId))
		}
		return AuraReference{
			targetRef:      sourceUnit,
			allTargetAuras: auras,
		}
	}
}

func NewAuraReference(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	return newAuraReferenceHelper(sourceUnit, auraId, func(unit *Unit, actionID ActionID) *Aura { return unit.GetAuraByID(actionID) })
}

func NewIcdAuraReference(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	return newAuraReferenceHelper(sourceUnit, auraId, func(unit *Unit, actionID ActionID) *Aura { return unit.GetIcdAuraByID(actionID) })
}

type DotReference struct {
	fixedDot *Dot

	targetRef UnitReference
	allDots   DotArray
}

func (ar *DotReference) Get() *Dot {
	if ar.fixedDot != nil {
		return ar.fixedDot
	} else if ar.targetRef.Get() != nil {
		return ar.allDots.Get(ar.targetRef.Get())
	} else {
		return nil
	}
}

func (ar *DotReference) String() string {
	return ar.Get().ActionID.String()
}

func (rot *APLRotation) NewDotReference(targetUnitRef UnitReference, auraId *proto.ActionID) *DotReference {
	resolvedTargetUnit := targetUnitRef.Get()
	if resolvedTargetUnit == nil {
		return &DotReference{}
	} else if targetUnitRef.fixedUnit != nil {
		return &DotReference{
			fixedDot: rot.GetAPLDot(targetUnitRef, auraId),
		}
	} else {
		dots := make([]*Dot, len(resolvedTargetUnit.Env.AllUnits))
		// Looks the spell up once, so an unknown spell warns once.
		if rot.GetAPLSpell(auraId) != nil {
			for _, unit := range resolvedTargetUnit.Env.AllUnits {
				dots[unit.UnitIndex] = rot.GetAPLDot(UnitReference{fixedUnit: unit}, auraId)
			}
		}

		return &DotReference{
			targetRef: targetUnitRef,
			allDots:   dots,
		}
	}
}

func (rot *APLRotation) GetAPLAura(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	resolvedSourceUnit := sourceUnit.Get()
	if resolvedSourceUnit == nil {
		return AuraReference{}
	}

	aura := NewAuraReference(sourceUnit, auraId)
	if aura.Get() == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "No aura found on %s for: %s", resolvedSourceUnit.Label, ProtoToActionID(auraId))
	}
	return aura
}

func (rot *APLRotation) GetAPLICDAura(sourceUnit UnitReference, auraId *proto.ActionID) AuraReference {
	resolvedSourceUnit := sourceUnit.Get()
	if resolvedSourceUnit == nil {
		return AuraReference{}
	}

	aura := NewIcdAuraReference(sourceUnit, auraId)
	if aura.Get() == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "No aura found on %s for: %s", resolvedSourceUnit.Label, ProtoToActionID(auraId))
	}
	return aura
}

func (rot *APLRotation) GetAPLItemProcAuras(statTypesToMatch []stats.Stat, minIcd time.Duration, warnIfNoneFound bool, uuid *proto.UUID) []*StatBuffAura {
	unit := rot.unit
	character := unit.Env.Raid.GetPlayerFromUnit(unit).GetCharacter()
	matchingAuras := character.GetMatchingItemProcAuras(statTypesToMatch, minIcd)

	if (len(matchingAuras) == 0) && warnIfNoneFound {
		rot.ValidationMessageByUUID(uuid, proto.LogLevel_Warning, "No trinket proc buffs found for: %s", StringFromStatTypes(statTypesToMatch))
	}

	return matchingAuras
}

func (rot *APLRotation) GetAPLSpell(spellId *proto.ActionID) *Spell {
	if spellId == nil {
		return nil
	}
	actionID := ProtoToActionID(spellId)
	var spell *Spell

	var consumables *proto.ConsumesSpec
	if agent := rot.unit.Env.Raid.GetPlayerFromUnit(rot.unit); agent != nil {
		consumables = agent.GetCharacter().Consumables
	}
	if potionID, isPlaceholder := placeholderPotionID(consumables, actionID.OtherID); isPlaceholder {
		if potionID == 0 {
			rot.ValidationMessage(proto.LogLevel_Warning, "%s picks no potion for %s", rot.unit.Label, actionID)
			return nil
		}
		for _, s := range rot.unit.Spellbook {
			if s.ActionID.SameAction(ActionID{ItemID: potionID}) && s.Flags.Matches(SpellFlagPotion) {
				spell = s
				break
			}
		}
	} else {
		// Prefer spells marked with APL, but fallback to unmarked spells.
		var aplSpell *Spell
		for _, s := range rot.unit.Spellbook {
			if s.ActionID.SameAction(actionID) && s.Flags.Matches(SpellFlagAPL) {
				aplSpell = s
				break
			}
		}
		if aplSpell == nil {
			spell = rot.unit.GetSpell(actionID)
		} else {
			spell = aplSpell
		}
	}

	if spell == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "%s does not know spell %s", rot.unit.Label, actionID)
	}
	return spell
}

func (rot *APLRotation) GetTargetAPLSpell(spellId *proto.ActionID, targetUnit UnitReference) *Spell {
	if spellId == nil {
		return nil
	}
	actionID := ProtoToActionID(spellId)
	target := targetUnit.Get()
	if target == nil {
		return nil
	}
	spell := target.GetSpell(actionID)

	if spell == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "%s does not know spell %s", target.Label, actionID)
	}
	return spell
}

func (rot *APLRotation) GetAPLDot(targetUnit UnitReference, spellId *proto.ActionID) *Dot {
	spell := rot.GetAPLSpell(spellId)

	if spell == nil {
		return nil
	} else if spell.AOEDot() != nil {
		return spell.AOEDot()
	} else {
		target := targetUnit.Get()
		if target != nil {
			return spell.Dot(target)
		} else {
			return spell.CurDot()
		}
	}
}

func (rot *APLRotation) GetAPLMultidotSpell(spellId *proto.ActionID) *Spell {
	spell := rot.GetAPLSpell(spellId)
	if spell == nil {
		return nil
	} else if spell.CurDot() == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "Spell %s does not have an associated DoT", ProtoToActionID(spellId))
		return nil
	}
	return spell
}

func (rot *APLRotation) GetAPLMultishieldSpell(spellId *proto.ActionID) *Spell {
	spell := rot.GetAPLSpell(spellId)
	if spell == nil {
		return nil
	} else if spell.Shield(spell.Unit) == nil {
		rot.ValidationMessage(proto.LogLevel_Warning, "Spell %s does not have an associated Shield", ProtoToActionID(spellId))
		return nil
	}
	return spell
}
