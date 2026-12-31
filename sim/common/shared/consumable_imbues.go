package shared

import (
	"fmt"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// Target resistance a temporary enchant ignores on one school's spells.
type SchoolPiercing struct {
	School stats.SchoolIndex
	Amount float64
}

// A temporary enchant consumable. Its stats, speed percents and flat weapon damage are core's, on the
// item carrying the enchant. The equip spells named are the enchant's that grant no stat of the
// enchant's own: their auras are parsed onto an aura per hand, since each weapon carries its own copy
// of the equip aura, and each copy reaches the attacks of both hands (EV-0310). One that procs is a
// listener of its own. The piercing is a stat slot of the enchant that has no place in the stat array.
func NewSpellDataTemporaryEnchant(itemID int32, piercing SchoolPiercing, equipSpellIDs ...int32) {
	core.NewSpellDataConsumableEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		consumable := core.GetConsumableByID(itemID)
		slots := applyTemporaryEnchant(character, consumable)
		if len(slots) == 0 {
			return
		}
		var equipSpells []*spelldata.Spell
		for _, spellID := range equipSpellIDs {
			row := spelldata.MustFind(spellID)
			if TemporaryEnchantEquipSpellProcs(row) {
				registerTemporaryEnchantProc(character, consumable, row, slots)
				continue
			}
			equipSpells = append(equipSpells, row)
		}
		if piercing.Amount == 0 && len(equipSpells) == 0 {
			return
		}
		for _, slot := range slots {
			registerTemporaryEnchantHand(character, consumable, slot, piercing, equipSpells)
		}
	})
}

// Returns the melee hands carrying the enchant in the main set or the item swap set.
func applyTemporaryEnchant(character *core.Character, consumable core.Consumable) []proto.ItemSlot {
	enchant := consumable.TemporaryEnchant
	if enchant == nil {
		return nil
	}

	var slots []proto.ItemSlot
	for _, slot := range []proto.ItemSlot{proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand} {
		swapped := character.ItemSwap.GetUnequippedItemBySlot(slot).HasTempEnchant(enchant.EffectID)
		if character.Equipment[slot].HasTempEnchant(enchant.EffectID) || swapped {
			slots = append(slots, slot)
		}
	}
	if len(slots) == 0 {
		return nil
	}

	for _, effect := range enchant.EnchantEffects {
		registerTemporaryEnchantCombatSpell(character, consumable, effect)
	}
	return slots
}

// The combat spell rolls on the hits of the weapons carrying the enchant, at their own speeds.
func registerTemporaryEnchantCombatSpell(character *core.Character, consumable core.Consumable, effect *proto.ItemEffect) {
	damage := spelldata.MustFind(effect.BuffId)
	enchantID := consumable.TemporaryEnchant.EffectID
	chance := damage.StatedChance()

	config := spelldata.ProcTrigger(character, damage, nil, spelldata.WeaponProc(), func(character *core.Character, trigger *core.ProcTrigger) {
		trigger.ProcChance = 0
		trigger.DPM = character.NewDynamicLegacyProcForTempEnchant(enchantID, 0, func(core.ProcMask) float64 { return chance })
	})
	config.Name = consumable.Name
	config.ActionID = core.ActionID{ItemID: consumable.Id}
	// An imbue's hit takes the table its school gives: no log has measured one with no defense type.
	attachProcDamage(character, &config, procDamageSpell(character, damage, true, false))

	character.MakeProcTriggerAura(config)
}

// The enchant's copy on one hand, up while the weapon in that hand carries the enchant.
func registerTemporaryEnchantHand(character *core.Character, consumable core.Consumable, slot proto.ItemSlot, piercing SchoolPiercing, equipSpells []*spelldata.Spell) {
	enchantID := consumable.TemporaryEnchant.EffectID
	actionID := core.ActionID{ItemID: consumable.Id}
	if len(equipSpells) == 1 {
		actionID = core.ActionID{SpellID: equipSpells[0].ID}
	}
	equipped := character.Equipment[slot].HasTempEnchant(enchantID)
	aura := character.RegisterAura(core.Aura{
		Label:    fmt.Sprintf("%s (%s)", consumable.Name, core.Ternary(slot == proto.ItemSlot_ItemSlotMainHand, "Main Hand", "Off Hand")),
		ActionID: actionID.WithHand(slot),
		Duration: core.NeverExpires,
		// On the hand from the start, the enchant's equip spells show among the sheet's consumables.
		BuildPhase: core.Ternary(equipped, core.CharacterBuildPhaseConsumes, core.CharacterBuildPhaseNone),
	})
	if piercing.Amount != 0 {
		aura.AttachAdditivePseudoStatBuff(&character.PseudoStats.SchoolSpellPiercing[piercing.School], piercing.Amount)
	}
	for _, row := range equipSpells {
		spelldata.ParseEffects(character, aura, row, spelldata.Count(1))
	}

	if equipped {
		core.MakePermanent(aura)
	}
	character.ItemSwap.RegisterEnchantProcWithSlots(enchantID, aura, []proto.ItemSlot{slot})
}

func TemporaryEnchantEquipSpellProcs(row *spelldata.Spell) bool {
	return row.FirstAura(dbcenums.A_PROC_TRIGGER_SPELL) != spelldata.NilEffect
}

// Why an enchant's equip spell that procs cannot be built, or nil where it can.
func EnchantProcUnsupported(row *spelldata.Spell) []string {
	return append(spelldata.EnchantAuraUnsupported(row), firedUnsupported(row)...)
}

// An equip spell that procs, built from the game files, listening while a weapon carrying the enchant is
// equipped. A listener on the wearer's own weapon hits hears the hands carrying the enchant alone. One on
// spell hits (EV-0356) or on the hits the wearer takes hears every one of them.
func registerTemporaryEnchantProc(character *core.Character, consumable core.Consumable, row *spelldata.Spell, slots []proto.ItemSlot) {
	config := spelldata.ProcTrigger(character, row, nil)
	config.Name = consumable.Name
	config.ActionID = core.ActionID{ItemID: consumable.Id}
	if !attachFired(character, &config, row) {
		return
	}
	enchantID := consumable.TemporaryEnchant.EffectID

	if config.Callback.Matches(core.CallbackOnSpellHitDealt) {
		var hands core.ProcMask
		for _, slot := range slots {
			hands |= character.GetProcMaskForWeaponSlot(slot)
		}
		config.ProcMask &^= core.ProcMaskMeleeOrRanged &^ hands

		if character.ItemSwap.IsEnabled() {
			enchanted := character.GetDynamicProcMaskForWeaponTempEnchant(enchantID)
			extraCondition := config.ExtraCondition
			config.ExtraCondition = func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
				return (spell == nil || !spell.ProcMask.Matches(core.ProcMaskMeleeOrRanged) || spell.ProcMask.Matches(*enchanted)) && (extraCondition == nil || extraCondition(sim, spell, result))
			}
		}
	}

	character.ItemSwap.RegisterEnchantProcWithSlots(enchantID, character.MakeProcTriggerAura(config), slots)
}
