package forever

import (
	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Items whose effect reaches the wearer's whole party. Each puts the party buff's own copy on the
// wearer, and that copy joins the party buff's category: a party buff ticked in the settings and the
// wearer's own item are worth one buff.
func init() {
	// Darkspear
	// https://www.wowhead.com/forever/item=12802/darkspear
	//
	// Chance on hit to grant nearby party members 4% increased critical strike chance.
	core.NewItemEffect(12802, func(agent core.Agent) {
		character := agent.GetCharacter()
		buff := buffs.NewSpellDataDarkspearAura(&character.Unit, true, 0)

		trigger := spelldata.ProcTrigger(character, spelldata.MustFind(1314143), func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			buff.Activate(sim)
		})
		trigger.Name = "Darkspear"
		trigger.ActionID = core.ActionID{ItemID: 12802}
		character.ItemSwap.RegisterProc(12802, character.MakeProcTriggerAura(trigger))
	})

	// Admiral's Hat
	// https://www.wowhead.com/forever/item=10030/admiral-s-hat
	//
	// Gives 10 additional stamina to party members within 30 yards.
	registerPartyItemUse(10030, 12022, buffs.NewSpellDataAdmiralsHatAura, core.CooldownTypeSurvival)

	// Headmaster's Charge
	// https://www.wowhead.com/forever/item=13937/headmasters-charge
	//
	// Use: Gives 20 additional intellect to party members within 30 yards. (10 Min Cooldown)
	registerPartyItemUse(13937, 18264, buffs.NewSpellDataHeadmastersChargeAura, core.CooldownTypeDPS)
}

// An item's use that puts the party buff's own copy on the wearer, on the cooldown the item's on-use
// effect states. The item swap finds the buff through RelatedSelfBuff and drops it when the item
// comes off.
//
// A wearer of the item in the main set starts each iteration with the buff up and the use on its
// cooldown, as one who used it before the pull and drank to full: the buff is up before the reset
// fills health and mana, so both start at the maximum it raises.
func registerPartyItemUse(itemID, spellID int32, newAura func(*core.Unit, bool, int32) *core.Aura, cdType core.CooldownType) {
	core.NewItemEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		buff := newAura(&character.Unit, true, 0)
		row := spelldata.MustFind(spellID)
		slots := core.EligibleSlotsForItem(core.GetItemByID(itemID))
		var use *core.Spell
		buff.ApplyOnReset(func(aura *core.Aura, sim *core.Simulation) {
			if character.HasItemEquipped(itemID, slots) {
				aura.Activate(sim)
				use.CD.Use(sim)
			}
		})

		config := core.SpellConfig{
			ActionID:        core.ActionID{ItemID: itemID},
			SpellSchool:     row.SpellSchool(),
			ProcMask:        core.ProcMaskEmpty,
			Cast:            spelldata.Cast(row),
			RelatedSelfBuff: buff,
			ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				buff.Activate(sim)
			},
		}
		for _, effect := range core.GetItemByID(itemID).ItemEffects {
			if effect.GetOnUse() != nil {
				itemCast := shared.OnUseCast(character, effect)
				config.Cast.CD, config.Cast.SharedCD = itemCast.CD, itemCast.SharedCD
			}
		}

		use = character.RegisterSpell(config)
		character.AddMajorCooldown(core.MajorCooldown{
			Spell: use,
			Type:  cdType,
		})
	})
}
