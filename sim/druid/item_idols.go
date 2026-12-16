package druid

import (
	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The idols' equip spells reach their spells by class flags.
func init() {
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 27851}, []shared.ItemVariant{
		{ItemID: 22397, ItemName: "Idol of Ferocity"},
	})
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 28855}, []shared.ItemVariant{
		{ItemID: 23198, ItemName: "Idol of Brutality"},
	})

	core.NewItemEffect(263435, func(agent core.Agent) {
		character := agent.GetCharacter()
		row := spelldata.MustFind(1270490)
		config := spelldata.AuraConfig(row)
		if character.HasItemEquipped(263435, []proto.ItemSlot{proto.ItemSlot_ItemSlotRanged}) {
			config.BuildPhase = core.CharacterBuildPhaseGear
		}
		aura := character.RegisterAura(config)
		spelldata.ParseEffects(character, aura, row)
		character.ItemSwap.RegisterProc(263435, core.MakePermanent(aura))
	})

	core.NewItemEffect(279251, func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		row := spelldata.MustFind(1306483)
		trigger := spelldata.ProcTrigger(&druid.Character, row, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			druid.PrimalBite.CD.Reset()
		})
		trigger.Outcome = core.OutcomeLanded
		// TODO: Ingame test needed -- whether a fully absorbed Lacerate qualifies; the sim lets it.
		trigger.RequireDamageDealt = false
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return druid.PrimalBite != nil && spell.SpellID == lacerateHitSpellID
		}
		druid.ItemSwap.RegisterProc(279251, druid.MakeProcTriggerAura(trigger))
	})

	// Idol of Health
	// https://www.wowhead.com/forever/item=22399/idol-of-health
	//
	// Reduces the casting time of your Healing Touch spell by 0.15 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 27846},
		[]shared.ItemVariant{
			{ItemID: 22399, ItemName: "Idol of Health"},
		})

	// Howling Idol
	// https://www.wowhead.com/forever/item=272427/howling-idol
	//
	// Reduces the cooldown of your Shifting Power ability by 0.5 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1291059},
		[]shared.ItemVariant{
			{ItemID: 272427, ItemName: "Howling Idol"},
		})

	// Enraged Idol
	// https://www.wowhead.com/forever/item=272428/enraged-idol
	//
	// Your Enrage ability generates an additional 10 Rage over its duration.
	//
	// Enrage's ticks add the rage (enrage.go).
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1291060},
		[]shared.ItemVariant{
			{ItemID: 272428, ItemName: "Enraged Idol"},
		})

	// Swarming Idol
	// https://www.wowhead.com/forever/item=272430/swarming-idol
	//
	// Increases the duration of your Insect Swarm ability by 2 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1291061},
		[]shared.ItemVariant{
			{ItemID: 272430, ItemName: "Swarming Idol"},
		})

	// Idol of Shifting Tides
	//
	// Reduces the mana cost of your shapeshifts by 40. The cut comes off the spell's cost before
	// the percent cost mods.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1270470},
		[]shared.ItemVariant{
			{ItemID: 263411, ItemName: "Idol of Shifting Tides"},
		})

	// Mystic Mushroom
	//
	// Increases your Spirit by 5%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1248751},
		[]shared.ItemVariant{
			{ItemID: 249396, ItemName: "Mystic Mushroom"},
		})

	// Idol of Swiftness
	// https://www.wowhead.com/forever/item=279250/idol-of-swiftness
	//
	// Reduces the cooldown of your Swiftmend spell by 3 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1306488},
		[]shared.ItemVariant{
			{ItemID: 279250, ItemName: "Idol of Swiftness"},
		})

	// Idol of the Wild Court
	// https://www.wowhead.com/forever/item=278460/idol-of-the-wild-court
	//
	// Wrath critical strikes extend the duration of your Insect Swarm on the target by 1 sec. Against
	// Beasts, this duration is extended by an additional 2 sec.
	//
	// The hit debuff is part of Insect Swarm and lasts as much longer as the dot.
	// The dot has at most its full duration left after a crit, with what Nature's Splendor adds (EV-0306).
	// TODO: Ingame test needed -- whether the 4 sec of Grovekeeper Eclipse's 5 piece count toward that too; the sim
	// lets them.
	core.NewItemEffect(278460, func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		row := spelldata.MustFind(1307400)
		extension := shared.ExtensionVersus(&druid.Character, 278460, row, proto.MobType_MobTypeBeast)

		var swarms []*core.Spell
		druid.OnSpellRegistered(func(spell *core.Spell) {
			if spellData.InsectSwarm.Contains(spell) {
				swarms = append(swarms, spell)
			}
		})

		trigger := spelldata.ProcTrigger(&druid.Character, row, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			longer := extension(result.Target)
			for _, swarm := range swarms {
				dot := swarm.Dot(result.Target)
				if !dot.IsActive() {
					continue
				}
				dot.ExtendExpiry(sim, longer, dot.Duration)
				for _, debuffs := range swarm.RelatedAuraArrays {
					if debuff := debuffs.Get(result.Target); debuff.IsActive() {
						debuff.UpdateExpires(max(debuff.ExpiresAt(), dot.ExpiresAt()))
					}
				}
			}
		})
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return spellData.Wrath.Contains(spell)
		}
		druid.ItemSwap.RegisterProc(278460, druid.MakeProcTriggerAura(trigger))
	})

	// Idol of Primal Attraction
	// https://www.wowhead.com/forever/item=278969/idol-of-primal-attraction
	//
	// Shred damage extends the duration of your Rake on the target by 1 sec. Against Demons, this duration is
	// extended by an additional 2 sec.
	//
	// TODO: Ingame test needed -- whether Rake follows Flame Shock and Insect Swarm in EV-0306: every hit extends it, it
	// has at most its full duration left after one, and an end between two ticks deals a whole tick.
	core.NewItemEffect(278969, func(agent core.Agent) {
		druid := agent.(DruidAgent).GetDruid()
		row := spelldata.MustFind(1309062)
		extension := shared.ExtensionVersus(&druid.Character, 278969, row, proto.MobType_MobTypeDemon)

		trigger := spelldata.ProcTrigger(&druid.Character, row, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			rake := druid.Rake.Dot(result.Target)
			rake.ExtendExpiry(sim, extension(result.Target), rake.Duration)
		})
		trigger.Outcome = core.OutcomeLanded
		trigger.RequireDamageDealt = true
		trigger.ExtraCondition = func(_ *core.Simulation, spell *core.Spell, _ *core.SpellResult) bool {
			return spellData.Shred.Contains(spell)
		}
		druid.ItemSwap.RegisterProc(278969, druid.MakeProcTriggerAura(trigger))
	})
}
