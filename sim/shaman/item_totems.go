package shaman

import (
	"cmp"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Totem of the Maelstrom's dummy 1291078: the share of Maelstrom Weapon's rate Lightning Bolt rolls at, 50.
var totemOfTheMaelstromShare = spelldata.MustFind(1291078).EffectN(1).Percent()

func init() {
	// Totem of Thunder
	// https://www.wowhead.com/forever/item=228176/totem-of-thunder
	//
	// Increases the critical strike chance of Lightning Bolt by 1%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 461295},
		[]shared.ItemVariant{
			{ItemID: 228176, ItemName: "Totem of Thunder"},
		})

	// Totem of Rage
	// https://www.wowhead.com/forever/item=22395/totem-of-rage
	//
	// Increases the damage of your Shock spells by 2%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 27859},
		[]shared.ItemVariant{
			{ItemID: 22395, ItemName: "Totem of Rage"},
		})

	// Totem of Sustaining
	// https://www.wowhead.com/forever/item=23200/totem-of-sustaining
	//
	// Increases the maximum number of charges on your Water Shield by 1.
	//
	// Charge counts in EV-0347.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 28856},
		[]shared.ItemVariant{
			{ItemID: 23200, ItemName: "Totem of Sustaining"},
		})

	// Enamored Water Spirit
	// https://www.wowhead.com/forever/item=20503/enamored-water-spirit
	//
	// Use: Summons a Mana Spring Totem for 24 sec, restoring 33 Mana every 2 sec to party members within
	// 30 yards. (10 Min Cooldown)
	//
	// A water totem, which Restorative Totems strengthens as it does Mana Spring (EV-0347).
	// TODO: Verify in game whether it adds to another shaman's Mana Spring. The sim takes the larger of the two.
	core.NewItemEffect(20503, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		rank := spelldata.MustFind(24854)
		effects := core.GetItemByID(20503).ItemEffects
		onUse := effects[slices.IndexFunc(effects, func(effect *proto.ItemEffect) bool { return effect.GetOnUse() != nil })]

		aura := shaman.RegisterAura(spelldata.AuraConfig(rank, spelldata.Label("Enamored Water Spirit")))
		spelldata.ParseEffects(&shaman.Character, aura, rank.Refs()[0], spelldata.BuffAuras(),
			spelldata.ScaledBy(spellData.RestorativeTotems.Rank(shaman.Talents.RestorativeTotems).EffectN(1)),
			spelldata.ExclusivePerStat(buffs.ManaSpringTotemCategory))

		config := shaman.newTotemSpellConfig(rank)
		config.ActionID = core.ActionID{ItemID: 20503}
		config.RelatedSelfBuff = aura
		itemCast := shared.OnUseCast(&shaman.Character, onUse)
		config.Cast.CD, config.Cast.SharedCD = itemCast.CD, itemCast.SharedCD
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			shaman.dropTotem(sim, WaterTotem, spell, rank.Duration())
		}

		shaman.AddMajorCooldown(core.MajorCooldown{
			Spell:          shaman.RegisterSpell(config),
			Type:           core.CooldownTypeMana,
			ShouldActivate: shaman.waterSlotOpenToAutocast,
		})
	})

	// Totem of Tides
	// https://www.wowhead.com/forever/item=22345/totem-of-tides
	//
	// Reduces the Mana cost of Riptide by 5%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 27797},
		[]shared.ItemVariant{
			{ItemID: 22345, ItemName: "Totem of Tides"},
		})

	// Totem of Ancestral Protection
	// https://www.wowhead.com/forever/item=249443/totem-of-ancestral-protection
	//
	// Reduces the cooldown of Grounding Totem by 1 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1249011},
		[]shared.ItemVariant{
			{ItemID: 249443, ItemName: "Totem of Ancestral Protection"},
		})

	// Polished Driftwood Icon
	// https://www.wowhead.com/forever/item=249398/polished-driftwood-icon
	//
	// Allows 8% of your Mana regeneration to continue while casting.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1248756},
		[]shared.ItemVariant{
			{ItemID: 249398, ItemName: "Polished Driftwood Icon"},
		})

	// Tidal Totem
	// https://www.wowhead.com/forever/item=272431/tidal-totem
	//
	// Reduces the Mana cost of your Healing Wave ability by 5%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1291076},
		[]shared.ItemVariant{
			{ItemID: 272431, ItemName: "Tidal Totem"},
		})

	// Totem of the Maelstrom
	// https://www.wowhead.com/forever/item=272432/totem-of-the-maelstrom
	//
	// Your Lightning Bolt ability can now also trigger the Maelstrom Weapon talent, but with a 50%
	// reduced chance.
	//
	// A hardcast under 1.5 s is priced on its own time, with no floor (EV-0344).
	// The cast time is read at cast end, since the next cast can start while the bolt is in flight. Item effects
	// apply before the talents, so the buff is looked up when the bolt lands.
	core.NewItemEffect(272432, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		if shaman.Talents.MaelstromWeapon == 0 {
			return
		}

		ppm := maelstromWeaponPPM(spellData.MaelstromWeapon.Rank(shaman.Talents.MaelstromWeapon)) * totemOfTheMaelstromShare
		castTimes := map[*core.SpellResult]time.Duration{}
		core.MakePermanent(shaman.RegisterAura(core.Aura{
			Label: "Totem of the Maelstrom Cast Times",
			OnReset: func(_ *core.Aura, _ *core.Simulation) {
				clear(castTimes)
			},
			OnCastResult: func(_ *core.Aura, _ *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Matches(SpellMaskLightningBolt) {
					castTimes[result] = cmp.Or(spell.CurCast.CastTime, core.GCDDefault)
				}
			},
		}))

		var maelstromAura *core.Aura
		aura := shaman.MakeProcTriggerAura(core.ProcTrigger{
			Name:           "Totem of the Maelstrom",
			ActionID:       core.ActionID{SpellID: 1291078},
			Callback:       core.CallbackOnSpellHitDealt,
			ProcMask:       core.ProcMaskSpellDamage,
			Outcome:        core.OutcomeLanded,
			ClassSpellMask: SpellMaskLightningBolt,
			ExtraCondition: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) bool {
				return sim.Proc(ppm*castTimes[result].Minutes(), "Totem of the Maelstrom")
			},
			Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				if maelstromAura == nil {
					maelstromAura = shaman.GetAura(maelstromWeaponBuff.Name)
				}
				maelstromAura.Activate(sim)
				maelstromAura.AddStack(sim)
			},
		})

		shaman.ItemSwap.RegisterProc(272432, aura)
	})

	// Burning Totem
	// https://www.wowhead.com/forever/item=272433/burning-totem
	//
	// Increases the duration of your Flame Shock ability by 3 sec.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1291077},
		[]shared.ItemVariant{
			{ItemID: 272433, ItemName: "Burning Totem"},
		})

	// Totem of Urgency
	// https://www.wowhead.com/forever/item=279249/totem-of-urgency
	//
	// Increases the critical strike chance of your Lesser Healing Wave spell by 4%.
	shared.NewSpellDataEquipAura(shared.SpellDataProc{TriggerSpellID: 1306448},
		[]shared.ItemVariant{
			{ItemID: 279249, ItemName: "Totem of Urgency"},
		})

	// Totem of The Undergrove
	// https://www.wowhead.com/forever/item=278440/totem-of-the-undergrove
	//
	// Shock casts against Undead reduce the remaining cooldown on Stormstrike by 0.5 sec.
	core.NewItemEffect(278440, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		cut := -spelldata.MustFind(1307208).EffectN(1).TimeValue()
		undead := shaman.RegisterVersusProc(core.ActionID{ItemID: 278440}, core.VersusTargets{MobTypes: []proto.MobType{proto.MobType_MobTypeUndead}})

		shaman.ItemSwap.RegisterProc(278440, shaman.MakeProcTriggerAura(core.ProcTrigger{
			Name:           "Totem of The Undergrove",
			ActionID:       core.ActionID{SpellID: 1307208},
			Callback:       core.CallbackOnApplyEffects,
			ClassSpellMask: SpellMaskShock,
			ExtraCondition: func(_ *core.Simulation, _ *core.Spell, result *core.SpellResult) bool {
				return shaman.Stormstrike != nil && undead.Matches(result.Target)
			},
			Handler: func(_ *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
				shaman.Stormstrike.CD.Reduce(cut)
			},
		}))
	})

	// Totem of Elders
	// https://www.wowhead.com/forever/item=278963/totem-of-elders
	//
	// Fire Nova damage extends the duration of your Flame Shock on the target by 1 sec. Against Beasts,
	// this duration is extended by an additional 2 sec.
	//
	// The Flame Shock has at most its own duration left after a hit, without what Call of Flame adds (EV-0306).
	core.NewItemEffect(278963, func(agent core.Agent) {
		shaman := agent.(ShamanAgent).GetShaman()
		row := spelldata.MustFind(1308939)
		extension := shared.ExtensionVersus(&shaman.Character, 278963, row, proto.MobType_MobTypeBeast)
		type flameShock struct {
			spell   *core.Spell
			longest time.Duration
		}
		var flameShocks []flameShock
		shaman.OnSpellRegistered(func(spell *core.Spell) {
			if spellData.FlameShock.Contains(spell) {
				flameShocks = append(flameShocks, flameShock{spell, spellData.FlameShock.ByID(spell.SpellID).Duration()})
			}
		})

		trigger := spelldata.ProcTrigger(&shaman.Character, row, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			longer := extension(result.Target)
			for _, fs := range flameShocks {
				fs.spell.Dot(result.Target).ExtendExpiry(sim, longer, fs.longest)
			}
		})
		trigger.RequireDamageDealt = true
		trigger.ClassSpellMask = SpellMaskFireNova
		shaman.ItemSwap.RegisterProc(278963, shaman.MakeProcTriggerAura(trigger))
	})
}
