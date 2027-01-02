package database

import (
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func TestInferPhases(t *testing.T) {
	var openRaid, openRaidFaction, unknownFaction int32
	for _, raid := range raids {
		if raid.open {
			openRaid = raid.mapID
		}
		if len(raid.factions) > 0 {
			if raid.open {
				openRaidFaction = raid.factions[0]
			} else {
				unknownFaction = raid.factions[0]
			}
		}
	}
	if openRaid == 0 || openRaidFaction == 0 || unknownFaction == 0 {
		t.Fatal("raids lists no open raid, no open raid with a faction, or no closed raid with a faction")
	}
	var unknownItem, unknownNpc int32
	for id := range unknownItems {
		unknownItem = id
	}
	for id := range unknownDropNpcs {
		unknownNpc = id
	}
	var unknownEnchantSpell int32
	for id := range unknownEnchantSpells {
		unknownEnchantSpell = id
	}
	const (
		openWorld, openRaidZone, unknownRaidZone, unknownRaidSubzone int32 = 10, 11, 12, 13
		unknownRaid                                                  int32 = 1 << 20
	)
	drop := func(zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{ZoneId: zone}}}
	}
	npcDrop := func(npc int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: npc, ZoneId: openWorld}}}
	}
	craft := func(spell int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: spell}}}
	}
	quest := func(id int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id}}}
	}
	rep := func(faction int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Rep{Rep: &proto.RepSource{RepFactionId: faction}}}
	}
	pvp := func(rankGear bool) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Pvp{Pvp: &proto.PvpSource{RankGear: rankGear}}}
	}
	item := func(id, ilvl, set int32, sources ...*proto.UIItemSource) *proto.UIItem {
		return &proto.UIItem{Id: id, SetId: set, Sources: sources, ScalingOptions: map[int32]*proto.ScalingItemProperties{0: {Ilvl: ilvl}}}
	}

	db := NewWowDatabase()
	for _, item := range []*proto.UIItem{
		item(100, phase1MaxIlvl, 0, drop(openWorld)),
		item(101, 1, 1, drop(unknownRaidZone)),
		item(102, 1, 0, drop(unknownRaidZone), drop(openWorld)),
		item(103, 1, 0, craft(500)),
		item(104, 1, 0, craft(501)),
		item(105, 1, 0, quest(600)),
		item(106, 1, 0, quest(601)),
		item(107, phase1MaxIlvl+1, 0, drop(openWorld)),
		item(108, phase1MaxIlvl+1, 0, drop(openRaidZone)),
		item(109, 1, 1),
		item(110, 1, 2),
		item(111, 1, 2, drop(openWorld)),
		item(112, 1, 2, drop(unknownRaidZone)),
		item(113, 1, 0, craft(502)),
		item(114, 1, 0, drop(openWorld), rep(unknownFaction)),
		item(115, 1, 0, craft(504)),
		item(116, 1, 0, drop(openRaidZone)),
		item(117, phase1MaxIlvl+1, 0, rep(openRaidFaction)),
		item(119, 1, 0, quest(603)),
		item(121, phase1MaxIlvl+1, 3, drop(openWorld)),
		item(122, 1, 3, drop(openWorld)),
		item(123, phase1MaxIlvl+1, 4, drop(openWorld)),
		item(124, phase1MaxIlvl+1, 4, drop(openWorld)),
		item(125, 1, 0, drop(unknownRaidZone)),
		item(126, 1, 0, npcDrop(unknownNpc)),
		item(127, 1, 0, npcDrop(unknownNpc), drop(openWorld)),
		item(128, phase1MaxIlvl+1, 0, drop(unknownRaidZone)),
		item(129, phase1MaxIlvl+1, 0, pvp(true)),
		item(130, phase1MaxIlvl+1, 0, pvp(false)),
		item(unknownItem, 1, 0),
	} {
		db.Items[item.Id] = item
	}
	enchants := map[int32]*proto.UIEnchant{}
	for effect, enchantItem := range map[int32]int32{1: 101, 2: 106, 3: 100, 4: 0, 5: 0, 6: unknownItem} {
		enchants[effect] = &proto.UIEnchant{EffectId: effect, ItemId: enchantItem}
		db.Enchants[EnchantToDBKey(enchants[effect])] = enchants[effect]
	}
	enchants[7] = &proto.UIEnchant{EffectId: 7, SpellId: unknownEnchantSpell}
	db.Enchants[EnchantToDBKey(enchants[7])] = enchants[7]
	enchants[8] = &proto.UIEnchant{EffectId: 8, ItemId: 101}
	db.Enchants[EnchantToDBKey(enchants[8])] = enchants[8]
	enchants[9] = &proto.UIEnchant{EffectId: 9, RecipeItemIds: []int32{unknownItem}}
	db.Enchants[EnchantToDBKey(enchants[9])] = enchants[9]
	enchants[5].RecipeItemIds = []int32{906}
	enchants[6].RecipeItemIds = []int32{100}

	InferPhases(db, PhaseInputs{
		Sources: map[int32][]*proto.UIItemSource{
			125: {drop(openWorld)},
			900: {drop(unknownRaidSubzone)},
			901: {drop(openWorld), rep(unknownFaction)},
			902: {craft(503)},
			903: {drop(unknownRaidZone)},
			904: {craft(505)},
			905: {craft(504)},
			906: {drop(unknownRaidZone)},
		},
		Reagents: map[int32][]int32{500: {900}, 502: {902}, 503: {903}, 504: {904}, 505: {905}},
		Recipes:  map[int32][]int32{501: {901}},
		Quests: map[int32]*QuestieQuest{
			600: {Zone: unknownRaidZone},
			601: {Zone: openWorld, Items: []int32{101}},
			603: {Zone: openWorld, Items: []int32{unknownItem}},
		},
		RaidMaps:   map[int32]int32{openRaidZone: openRaid, unknownRaidZone: unknownRaid, unknownRaidSubzone: unknownRaid},
		AddedItems: map[int32]bool{128: true, unknownItem: true},
		AddedEnchants: map[EnchantDBKey]bool{
			EnchantToDBKey(enchants[6]): true, EnchantToDBKey(enchants[7]): true, EnchantToDBKey(enchants[8]): true, EnchantToDBKey(enchants[9]): true,
		},
	})

	for id, want := range map[int32]struct {
		phase int32
		why   string
	}{
		100:         {phase1, "an open-world drop at the item level cap is phase 1"},
		101:         {unknownPhase, "a drop in a raid phase 1 does not open is Unknown"},
		102:         {phase1, "one open source is enough for phase 1"},
		103:         {unknownPhase, "a craft with a reagent from an Unknown raid's subzone is Unknown"},
		104:         {unknownPhase, "a craft whose only recipe needs an Unknown faction's reputation is Unknown"},
		105:         {unknownPhase, "a quest filed under an Unknown raid is Unknown"},
		106:         {unknownPhase, "a quest asking for an Unknown item is Unknown"},
		107:         {unknownPhase, "an item above the item level cap is Unknown"},
		108:         {phase1, "an open raid's drop stays phase 1 above the item level cap"},
		109:         {unknownPhase, "an item with no source takes Unknown from its set when every sourced piece is Unknown"},
		110:         {phase1, "an item with no source stays phase 1 when a sourced piece of its set is phase 1"},
		113:         {unknownPhase, "a craft is Unknown through a crafted reagent whose own reagent is Unknown"},
		114:         {unknownPhase, "an Unknown faction's reputation makes the item Unknown beside an open vendor or drop"},
		115:         {phase1, "reagents that are only crafted from each other are not Unknown"},
		116:         {phase1, "a drop in an open raid is phase 1"},
		117:         {phase1, "an open raid's reputation reward stays phase 1 above the item level cap"},
		119:         {unknownPhase, "a quest asking for an item of an event phase 1 does not hold is Unknown"},
		121:         {phase1, "a piece above the item level cap follows its set when its other pieces are phase 1"},
		123:         {unknownPhase, "a set whose every piece is above the item level cap stays Unknown"},
		125:         {phase1, "an open source the inputs give and the database item does not show makes it phase 1"},
		126:         {unknownPhase, "a drop from a boss of an event phase 1 does not hold is Unknown"},
		127:         {phase1, "an item such a boss drops stays phase 1 beside an open drop"},
		128:         {phase1, "an item a build or hotfix added is phase 1 above the item level cap and from an Unknown raid"},
		129:         {phase1, "rank gear is phase 1 above the item level cap"},
		130:         {unknownPhase, "a PvP item that is not rank gear is Unknown above the item level cap"},
		unknownItem: {unknownPhase, "an item listed Unknown stays Unknown when a build or hotfix added it"},
	} {
		if got := db.Items[id].Phase; got != want.phase {
			t.Errorf("item %d has phase %d, want %d: %s", id, got, want.phase, want.why)
		}
	}
	for effect, want := range map[int32]struct {
		phase int32
		why   string
	}{
		1: {unknownPhase, "an enchant whose item drops in an Unknown raid is Unknown"},
		2: {unknownPhase, "an enchant whose item is an Unknown quest's reward is Unknown"},
		3: {phase1, "an enchant whose item has an open source is phase 1"},
		4: {phase1, "an enchant with no item and no recipe is phase 1"},
		5: {unknownPhase, "an enchant whose only recipe is Unknown is Unknown"},
		6: {unknownPhase, "an enchant whose item phase 1 does not hold is Unknown beside an open source, added or not"},
		7: {unknownPhase, "an enchant with no item whose spell phase 1 does not hold is Unknown, added or not"},
		8: {phase1, "an enchant a build or hotfix added is phase 1 though its item drops in an Unknown raid"},
		9: {unknownPhase, "an enchant whose recipe phase 1 does not hold is Unknown, added or not"},
	} {
		if got := enchants[effect].Phase; got != want.phase {
			t.Errorf("enchant %d has phase %d, want %d: %s", effect, got, want.phase, want.why)
		}
	}
}

// Recipe 10 drops in a raid Forever does not open and, in AllTheThings, in the open world. Recipe 11 drops in the raid
// alone.
func TestPhaseSourcesTakeAllTheThingsDrops(t *testing.T) {
	zones := DropZonesNotInForever
	t.Cleanup(func() { DropZonesNotInForever = zones })
	DropZonesNotInForever = map[int32]bool{4: true}
	inputs := ItemSourceInputs{Atlas: NewWowDatabase(), Questie: NewWowDatabase(), AllTheThings: NewWowDatabase()}
	inputs.Atlas.Items[10] = itemWithSources(10, dropSource(9, 4))
	inputs.Atlas.Items[11] = itemWithSources(11, dropSource(9, 4))
	inputs.AllTheThings.Items[10] = itemWithSources(10, dropSource(3, 28))

	db := NewWowDatabase()
	open := &proto.UIEnchant{EffectId: 1, RecipeItemIds: []int32{10}}
	closed := &proto.UIEnchant{EffectId: 2, RecipeItemIds: []int32{11}}
	db.Enchants[EnchantToDBKey(open)], db.Enchants[EnchantToDBKey(closed)] = open, closed
	AddEnchantSources(db.Enchants, inputs)
	InferPhases(db, PhaseInputs{Sources: PhaseSources(inputs), RaidMaps: map[int32]int32{4: 1 << 20}})
	RemoveDropsNotInForever(db)
	if open.Phase != phase1 || len(open.Sources) != 1 || open.Sources[0].GetDrop().GetNpcId() != 3 {
		t.Errorf("recipe 10's enchant has phase %d and sources %v, want phase %d and NPC 3's drop", open.Phase, open.Sources, phase1)
	}
	if closed.Phase != unknownPhase || len(closed.Sources) != 0 {
		t.Errorf("recipe 11's enchant has phase %d and sources %v, want phase %d and none", closed.Phase, closed.Sources, unknownPhase)
	}
}
