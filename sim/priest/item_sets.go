package priest

import (
	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A bonus whose spell the parse states whole, exposed to the APL under the spell's id.
func parsedSetBonus(id int32) core.ApplySetBonus {
	row := spelldata.MustFind(id)
	return func(agent core.Agent, setBonusAura *core.Aura) {
		spelldata.ParseEffects(agent.GetCharacter(), setBonusAura, row)
		setBonusAura.ExposeToAPL(row.ID)
	}
}

// The six slots of a Conviction set and of a PvP set.
var sixPieceSetSlots = []proto.ItemSlot{
	proto.ItemSlot_ItemSlotHead,
	proto.ItemSlot_ItemSlotShoulder,
	proto.ItemSlot_ItemSlotChest,
	proto.ItemSlot_ItemSlotHands,
	proto.ItemSlot_ItemSlotLegs,
	proto.ItemSlot_ItemSlotFeet,
}

// Zul'Gurub
// https://www.wowhead.com/forever/item-set=480/confessors-raiment
var ItemSetConfessorsRaiment = core.NewItemSet(core.ItemSet{
	ID:   480,
	Name: "Confessor's Raiment",
	Slots: []proto.ItemSlot{
		proto.ItemSlot_ItemSlotNeck,
		proto.ItemSlot_ItemSlotShoulder,
		proto.ItemSlot_ItemSlotWrist,
		proto.ItemSlot_ItemSlotWaist,
		proto.ItemSlot_ItemSlotTrinket1,
		proto.ItemSlot_ItemSlotTrinket2,
	},
	Bonuses: map[int32]core.ApplySetBonus{
		2: parsedSetBonus(9408),  // Increases healing done by spells and effects by up to 22.
		3: parsedSetBonus(24482), // Increase the range of your Smite and Holy Fire spells by 5 yds.
		5: parsedSetBonus(24483), // Reduces the casting time of your Mind Control spell by 0.5 sec.
	},
})

// Ruins of Ahn'Qiraj
// https://www.wowhead.com/forever/item-set=508/finery-of-infinite-wisdom
var ItemSetFineryOfInfiniteWisdom = core.NewItemSet(core.ItemSet{
	ID:   508,
	Name: "Finery of Infinite Wisdom",
	Slots: []proto.ItemSlot{
		proto.ItemSlot_ItemSlotMainHand,
		proto.ItemSlot_ItemSlotFinger1,
		proto.ItemSlot_ItemSlotFinger2,
		proto.ItemSlot_ItemSlotBack,
	},
	Bonuses: map[int32]core.ApplySetBonus{
		// Increases the damage of your Shadow Word: Pain spell by 5%.
		3: parsedSetBonus(26172),
	},
})

// Temple of Ahn'Qiraj
// https://www.wowhead.com/forever/item-set=507/garments-of-the-oracle
//
// The 3-piece bonus (26169) heals the priest for a share of the heals cast on others, which the sim
// does not model.
var ItemSetGarmentsOfTheOracle = core.NewItemSet(core.ItemSet{
	ID:   507,
	Name: "Garments of the Oracle",
	Slots: []proto.ItemSlot{
		proto.ItemSlot_ItemSlotHead,
		proto.ItemSlot_ItemSlotShoulder,
		proto.ItemSlot_ItemSlotChest,
		proto.ItemSlot_ItemSlotLegs,
		proto.ItemSlot_ItemSlotFeet,
	},
	Bonuses: map[int32]core.ApplySetBonus{
		5: parsedSetBonus(26171), // Increases the duration of your Renew spell by 3 sec.
	},
})

var (
	faithEpiphanyProc = spelldata.MustFind(28802) // 8pc: Epiphany, the proc
	faithEpiphanyBuff = spelldata.MustFind(28804) // 8pc: Epiphany, the mana regeneration
)

// Tier 3
// https://www.wowhead.com/forever/item-set=525/vestments-of-faith
//
// The 4-piece bonus (28809) shields the target of a Greater Heal crit with Armor of Faith, which
// the sim does not model.
var ItemSetVestmentsOfFaith = core.NewItemSet(core.ItemSet{
	ID:    525,
	Name:  "Vestments of Faith",
	Slots: shared.TierThreeSlots,
	Bonuses: map[int32]core.ApplySetBonus{
		2: parsedSetBonus(28807), // Renew costs 12% less.
		6: parsedSetBonus(28808), // Less threat from healing spells.
		8: func(agent core.Agent, setBonusAura *core.Aura) {
			// Each spell you cast can trigger an Epiphany, increasing your mana regeneration by 24
			// for 30 sec.
			character := agent.GetCharacter()
			epiphany := character.RegisterAura(spelldata.AuraConfig(faithEpiphanyBuff))
			spelldata.ParseEffects(character, epiphany, faithEpiphanyBuff)

			// The proc effect's class flags name Shadow Word: Pain alone. The tooltip says each spell
			// you cast, and the tooltip wins: the flags come off.
			trigger := spelldata.ProcTrigger(character, faithEpiphanyProc,
				func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
					epiphany.Activate(sim)
				})
			trigger.Name = "Vestments of Faith - 8PC"
			trigger.ClassFlags = core.ClassFlags{}

			setBonusAura.AttachProcTrigger(trigger)
			setBonusAura.ExposeToAPL(faithEpiphanyProc.ID)
		},
	},
})

var convictionUndeadDamage = spelldata.MustFind(1301087) // Shadow 4pc: spell damage against Undead

// Tier 1 - Discipline and Holy
// https://www.wowhead.com/forever/item-set=2104/vestments-of-conviction
var ItemSetVestmentsOfConviction = core.NewItemSet(core.ItemSet{
	ID:    2104,
	Name:  "Vestments of Conviction",
	Slots: sixPieceSetSlots,
	Bonuses: map[int32]core.ApplySetBonus{
		2: parsedSetBonus(1300954), // Increased Spirit +10.
		3: parsedSetBonus(1301041), // Reduces the cooldown of your Fear Ward spell by 60 sec.
		4: parsedSetBonus(1301085), // Increases healing done by up to 26 and damage done by up to 9 for all magical spells and effects.
		5: parsedSetBonus(1301703), // Reduces the cooldown of your Penance and Prayer of Mending spells by 1 sec.
	},
})

// Tier 1 - Shadow
// https://www.wowhead.com/forever/item-set=2105/raiments-of-conviction
var ItemSetRaimentsOfConviction = core.NewItemSet(core.ItemSet{
	ID:    2105,
	Name:  "Raiments of Conviction",
	Slots: sixPieceSetSlots,
	Bonuses: map[int32]core.ApplySetBonus{
		2: parsedSetBonus(1300955), // Improves your chance to hit by 1%.
		3: parsedSetBonus(1301045), // Increases the duration of your Shackle Undead spell by 10 sec.
		4: func(agent core.Agent, setBonusAura *core.Aura) {
			// Increases damage done by your spells and effects by up to 21 when fighting Undead.
			shared.AttachSpellDamageVersus(setBonusAura, convictionUndeadDamage).ExposeToAPL(convictionUndeadDamage.ID)
			// Increases damage and healing done by magical spells and effects by up to 14.
			spelldata.ParseEffects(agent.GetCharacter(), setBonusAura, spelldata.MustFind(1335846))
		},
		5: parsedSetBonus(1301706), // Reduces the cooldown of your Shadow Word: Death spell by 3 sec.
	},
})

// The PvP sets. Each states a spell damage and healing row, a Stamina row and a bonus to Psychic
// Scream's duration, at thresholds that differ by set.
func init() {
	for _, set := range []struct {
		id                  int32
		name                string
		twoPiece, sixPiece  int32
		psychicScreamPieces int32 // The piece count of the bonus to Psychic Scream's duration.
	}{
		{344, "Lieutenant Commander's Raiment", 14047, 14467, 4},
		{389, "Field Marshal's Raiment", 14467, 14047, 3},
		{390, "Warlord's Raiment", 14467, 14047, 3},
		{549, "Champion's Raiment", 14047, 14467, 4},
		{2072, "Champion's Investiture", 467550, 14467, 4},
		{2073, "Warlord's Investiture", 14467, 467550, 3},
		{2074, "Field Marshal's Investiture", 14467, 467550, 3},
		{2075, "Lieutenant Commander's Investiture", 467550, 14467, 4},
	} {
		core.NewItemSet(core.ItemSet{ID: set.id, Name: set.name, Slots: sixPieceSetSlots, Bonuses: map[int32]core.ApplySetBonus{
			2:                       parsedSetBonus(set.twoPiece),
			set.psychicScreamPieces: parsedSetBonus(23044), // Increases the duration of your Psychic Scream spell by 1.0 sec.
			6:                       parsedSetBonus(set.sixPiece),
		}})
	}
}
