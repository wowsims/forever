package database

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

func soldBySource(npcID int32) *proto.UIItemSource {
	return &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: npcID, NpcName: "Vendor", ZoneId: 1519}}}
}

func dropSource(npcID, zoneID int32) *proto.UIItemSource {
	return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: npcID, ZoneId: zoneID}}}
}

func namedDropSource(npcID int32, name string, zoneID int32) *proto.UIItemSource {
	return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: npcID, OtherName: name, ZoneId: zoneID}}}
}

func trainerSource(trainer *proto.TrainerSource) *proto.UIItemSource {
	return &proto.UIItemSource{Source: &proto.UIItemSource_Trainer{Trainer: trainer}}
}

func itemWithSources(id int32, sources ...*proto.UIItemSource) *proto.UIItem {
	return &proto.UIItem{Id: id, Sources: sources}
}

func TestAddEnchantSources(t *testing.T) {
	crafted := &proto.CraftedSource{Profession: proto.Profession_Leatherworking, SpellId: 2152}
	rep := &proto.RepSource{RepFactionId: 59, RepLevel: proto.RepLevel_RepLevelHonored}
	atlasDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 1, ZoneId: 2017, Difficulty: proto.DungeonDifficulty_DifficultyDungeon}}}
	atlasRep := &proto.UIItemSource{Source: &proto.UIItemSource_Rep{Rep: &proto.RepSource{RepFactionId: 59}}}

	inputs := ItemSourceInputs{
		Crafted:      map[int][]*proto.CraftedSource{10: {crafted}},
		Rep:          map[int][]*proto.RepSource{50: {rep}},
		Atlas:        NewWowDatabase(),
		Questie:      NewWowDatabase(),
		AllTheThings: NewWowDatabase(),
		Learned:      map[int32]int32{7418: 7411},
	}
	inputs.AllTheThings.Items[20] = itemWithSources(20, dropSource(3, 28))
	inputs.AllTheThings.Items[60] = itemWithSources(60, dropSource(3, 28))
	inputs.Atlas.Items[40] = itemWithSources(40, atlasDrop)
	inputs.Atlas.Items[50] = itemWithSources(50, atlasRep)
	inputs.Questie.Items[20] = itemWithSources(20, soldBySource(7))
	inputs.Questie.Items[30] = itemWithSources(30, soldBySource(8))
	inputs.Questie.Items[31] = itemWithSources(31, soldBySource(8))
	inputs.Questie.Items[32] = itemWithSources(32, dropSource(9, 28))
	inputs.Questie.Items[40] = itemWithSources(40, dropSource(1, 1585))
	inputs.Atlas.Items[41] = itemWithSources(41, atlasDrop)
	inputs.Questie.Items[41] = itemWithSources(41, soldBySource(8))
	// Enchant Bracer - Greater Strength, which Annora teaches.
	annora := trainerSource(&proto.TrainerSource{NpcId: 11073, NpcName: "Annora", ZoneId: 1337, SpellId: 13939})
	inputs.Questie.Enchants[trainersKey(13939)] = &proto.UIEnchant{SpellId: 13939, Sources: []*proto.UIItemSource{annora}}
	// Enchanting, whose first rank Betty Quin teaches, with Enchant Bracer - Inferior Stamina.
	betty := trainerSource(&proto.TrainerSource{NpcId: 11068, NpcName: "Betty Quin", SpellId: 7411})
	inputs.Questie.Enchants[trainersKey(7411)] = &proto.UIEnchant{SpellId: 7411, Sources: []*proto.UIItemSource{betty}}

	repSource := &proto.UIItemSource{Source: &proto.UIItemSource_Rep{Rep: rep}}
	craftedSource := &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: crafted}}
	for _, test := range []struct {
		name    string
		itemID  int32
		recipes []int32
		applied []int32
		want    []*proto.UIItemSource
	}{
		{name: "its own item", itemID: 10, want: []*proto.UIItemSource{craftedSource}},
		{name: "a recipe and no item of its own", recipes: []int32{20}, want: []*proto.UIItemSource{soldBySource(7)}},
		{name: "a scroll whose recipe is another item", itemID: 99, recipes: []int32{20}, want: []*proto.UIItemSource{soldBySource(7)}},
		{name: "a source two recipes share comes once", itemID: 99, recipes: []int32{30, 31}, want: []*proto.UIItemSource{soldBySource(8)}},
		{name: "a recipe no vendor sells has its drop", itemID: 99, recipes: []int32{32}, want: []*proto.UIItemSource{dropSource(9, 28)}},
		{name: "own item before recipe", itemID: 10, recipes: []int32{20}, want: []*proto.UIItemSource{craftedSource, soldBySource(7)}},
		{name: "the trainers of a spell that puts it on", applied: []int32{13939}, want: []*proto.UIItemSource{annora}},
		{name: "items before trainers", itemID: 10, applied: []int32{13939}, want: []*proto.UIItemSource{craftedSource, annora}},
		{name: "a spell no trainer teaches", applied: []int32{1}},
		{name: "the trainers of the profession rank a spell comes with", applied: []int32{7418}, want: []*proto.UIItemSource{betty}},
		{name: "a spell's own trainers before its rank's", applied: []int32{13939, 7418}, want: []*proto.UIItemSource{annora, betty}},
		{name: "AtlasLoot's drop stands in for QuestieDB's", itemID: 40, want: []*proto.UIItemSource{atlasDrop}},
		{name: "a sold item with an AtlasLoot drop keeps both", itemID: 41, want: []*proto.UIItemSource{atlasDrop, soldBySource(8)}},
		{name: "the game files' rep stands in for AtlasLoot's", itemID: 50, want: []*proto.UIItemSource{repSource}},
		{name: "AllTheThings' drop for a recipe nothing else gives a source", itemID: 99, recipes: []int32{60}, want: []*proto.UIItemSource{dropSource(3, 28)}},
		{name: "no source anywhere", itemID: 99},
		{name: "no item", itemID: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			enchant := &proto.UIEnchant{EffectId: 1, ItemId: test.itemID, Name: test.name, RecipeItemIds: test.recipes, ApplySpellIds: test.applied}
			AddEnchantSources(map[EnchantDBKey]*proto.UIEnchant{EnchantToDBKey(enchant): enchant}, inputs)

			if len(enchant.Sources) != len(test.want) {
				t.Fatalf("sources = %v, want %v", enchant.Sources, test.want)
			}
			for i := range test.want {
				if !googleProto.Equal(enchant.Sources[i], test.want[i]) {
					t.Errorf("source %d = %v, want %v", i, enchant.Sources[i], test.want[i])
				}
			}
		})
	}
}

// gen_db refuses a trainer entry for a spell that neither puts on an enchant nor is the rank a spell that does comes
// with, so an entry for a spell that leaves the database goes. It also refuses trainers questie_db.json does not hold
// as listed, so -gen=sources reruns after an entry changes.
func TestCheckEnchantTrainers(t *testing.T) {
	trainers := overrides.EnchantTrainers
	t.Cleanup(func() { overrides.EnchantTrainers = trainers })
	overrides.EnchantTrainers = map[int32][]int32{7001: {51, 52}, 7002: {53}, 7010: {54}}
	// Spell 7011 comes with the profession rank 7010.
	learned := map[int32]int32{7011: 7010}
	// An enchant each listed spell puts on, 7010 through 7011, and questie_db.json holding each spell's trainers as listed.
	listed := func() (map[EnchantDBKey]*proto.UIEnchant, *WowDatabase) {
		enchants := map[EnchantDBKey]*proto.UIEnchant{}
		questie := NewWowDatabase()
		for spellID, npcIDs := range overrides.EnchantTrainers {
			enchant := &proto.UIEnchant{EffectId: spellID, ApplySpellIds: []int32{spellID}}
			if spellID == 7010 {
				enchant.ApplySpellIds = []int32{7011}
			}
			enchants[EnchantToDBKey(enchant)] = enchant
			trainers := &proto.UIEnchant{SpellId: spellID}
			for _, npcID := range npcIDs {
				trainers.Sources = append(trainers.Sources, trainerSource(&proto.TrainerSource{NpcId: npcID, SpellId: spellID}))
			}
			questie.Enchants[trainersKey(spellID)] = trainers
		}
		return enchants, questie
	}
	enchants, questie := listed()
	if err := CheckEnchantTrainers(enchants, ItemSourceInputs{Learned: learned, Questie: questie}); err != nil {
		t.Errorf("every listed spell, held as listed: %v", err)
	}
	for _, test := range []struct {
		name    string
		change  func(enchants map[EnchantDBKey]*proto.UIEnchant, questie *WowDatabase)
		spellID int32
	}{
		{"a spell no enchant is put on by", func(enchants map[EnchantDBKey]*proto.UIEnchant, _ *WowDatabase) {
			delete(enchants, EnchantDBKey{EffectID: 7001})
		}, 7001},
		{"a rank no enchant's spell comes with", func(enchants map[EnchantDBKey]*proto.UIEnchant, _ *WowDatabase) {
			delete(enchants, EnchantDBKey{EffectID: 7010})
		}, 7010},
		{"a spell questie_db.json lacks", func(_ map[EnchantDBKey]*proto.UIEnchant, questie *WowDatabase) {
			delete(questie.Enchants, trainersKey(7001))
		}, 7001},
		{"a trainer questie_db.json lacks", func(_ map[EnchantDBKey]*proto.UIEnchant, questie *WowDatabase) {
			trainers := questie.Enchants[trainersKey(7001)]
			trainers.Sources = trainers.Sources[1:]
		}, 7001},
		{"a spell overrides.EnchantTrainers lacks", func(_ map[EnchantDBKey]*proto.UIEnchant, questie *WowDatabase) {
			questie.Enchants[trainersKey(7003)] = &proto.UIEnchant{SpellId: 7003, Sources: questie.Enchants[trainersKey(7002)].Sources}
		}, 7003},
	} {
		t.Run(test.name, func(t *testing.T) {
			enchants, questie := listed()
			test.change(enchants, questie)
			if err := CheckEnchantTrainers(enchants, ItemSourceInputs{Learned: learned, Questie: questie}); err == nil || !strings.Contains(err.Error(), fmt.Sprint(test.spellID)) {
				t.Errorf("error %v, want one naming spell %d", err, test.spellID)
			}
		})
	}
}

func TestAtlasLootSourcesBeside(t *testing.T) {
	crafted := func(spellID int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{Profession: proto.Profession_Tailoring, SpellId: spellID}}}
	}
	rep := func(factionID int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Rep{Rep: &proto.RepSource{RepFactionId: factionID}}}
	}
	drop := dropSource(1, 2017)

	got := AtlasLootSourcesBeside([]*proto.UIItemSource{crafted(5), rep(59)}, []*proto.UIItemSource{crafted(5), crafted(6), rep(59), rep(60), drop})
	want := []*proto.UIItemSource{crafted(6), rep(60), drop}
	if len(got) != len(want) {
		t.Fatalf("sources = %v, want %v: the crafting spell the game files state and their rep faction come once", got, want)
	}
	for i := range want {
		if !googleProto.Equal(got[i], want[i]) {
			t.Errorf("source %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestAddSourceZonesAndNpcs(t *testing.T) {
	db := NewWowDatabase()
	db.Zones[28] = &proto.UIZone{Id: 28, Name: "Held Zone"}
	db.Npcs[1] = &proto.UINPC{Id: 1, Name: "Held NPC", ZoneId: 28}
	questie := NewWowDatabase()
	questie.Npcs[1] = &proto.UINPC{Id: 1, Name: "QuestieDB's NPC", ZoneId: 139}
	questie.Npcs[2] = &proto.UINPC{Id: 2, Name: "Scarlet Archmage", ZoneId: 139}
	questie.Npcs[3] = &proto.UINPC{Id: 3, Name: "No Source Names Me", ZoneId: 139}

	worldDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}
	enchant := &proto.UIEnchant{EffectId: 1, Sources: []*proto.UIItemSource{dropSource(1, 28), dropSource(2, 139), worldDrop, soldBySource(3)}}
	questie.Npcs[4] = &proto.UINPC{Id: 4, Name: "On A Leftover Item", ZoneId: 28}
	from := NewWowDatabase()
	from.Enchants[EnchantToDBKey(enchant)] = enchant
	from.Items[10] = &proto.UIItem{Id: 10, Sources: []*proto.UIItemSource{dropSource(4, 28)}}
	AddSourceZonesAndNpcs(db, from, map[int32]string{28: "AreaTable", 139: "Eastern Plaguelands"}, questie)

	if db.Zones[28].Name != "Held Zone" || db.Npcs[1].Name != "Held NPC" {
		t.Errorf("a row db holds moved: zone %v, npc %v", db.Zones[28], db.Npcs[1])
	}
	if db.Zones[139].GetName() != "Eastern Plaguelands" || db.Npcs[2].GetName() != "Scarlet Archmage" {
		t.Errorf("the missing rows did not land: zone %v, npc %v", db.Zones[139], db.Npcs[2])
	}
	if len(db.Zones) != 2 || len(db.Npcs) != 3 {
		t.Errorf("zones %v and npcs %v hold more than the drops name", db.Zones, db.Npcs)
	}
}
