package database

import (
	"fmt"
	"maps"
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

// What says where an item or an enchant comes from, by item id, or by spell id for an enchant's trainers and Learned.
// Atlas and Questie are the pruned inputs.
type ItemSourceInputs struct {
	Crafted      map[int][]*proto.CraftedSource
	Rep          map[int][]*proto.RepSource
	Atlas        *WowDatabase
	Questie      *WowDatabase
	AllTheThings *WowDatabase
	Learned      map[int32]int32 // By spell id, the first rank of the skill whose learning teaches the spell.
}

// Sets each enchant's sources, without repeats: those of its own item and its recipes, then the trainers QuestieDB
// gives a spell that puts it on, or the first rank of the profession whose learning teaches that spell. An enchant none
// of them gives a source takes none.
func AddEnchantSources(enchants map[EnchantDBKey]*proto.UIEnchant, inputs ItemSourceInputs) {
	for _, enchant := range enchants {
		var found []*proto.UIItemSource
		for _, itemID := range append([]int32{enchant.ItemId}, enchant.RecipeItemIds...) {
			if itemID != 0 {
				found = append(found, inputs.itemSources(int(itemID))...)
			}
		}
		for _, spellID := range inputs.trainerSpells(enchant) {
			found = append(found, inputs.Questie.Enchants[trainersKey(spellID)].GetSources()...)
		}
		enchant.Sources = withoutRepeats(found)
	}
}

func withoutRepeats(sources []*proto.UIItemSource) []*proto.UIItemSource {
	var kept []*proto.UIItemSource
	for _, source := range sources {
		if !slices.ContainsFunc(kept, func(seen *proto.UIItemSource) bool { return googleProto.Equal(seen, source) }) {
			kept = append(kept, source)
		}
	}
	return kept
}

// The first fault in overrides.EnchantTrainers: a spell whose trainers teach no enchant in enchants, or a spell whose
// trainers in inputs.Questie, read from questie_db.json, differ from the ones it lists. Nil when there is none.
func CheckEnchantTrainers(enchants map[EnchantDBKey]*proto.UIEnchant, inputs ItemSourceInputs) error {
	applied := map[int32]bool{}
	for _, enchant := range enchants {
		for _, spellID := range inputs.trainerSpells(enchant) {
			applied[spellID] = true
		}
	}
	held := map[int32][]int32{}
	for _, enchant := range inputs.Questie.Enchants {
		for _, source := range enchant.Sources {
			held[enchant.SpellId] = append(held[enchant.SpellId], source.GetTrainer().GetNpcId())
		}
	}
	spellIDs := slices.Concat(slices.Collect(maps.Keys(held)), slices.Collect(maps.Keys(overrides.EnchantTrainers)))
	slices.Sort(spellIDs)
	for _, spellID := range slices.Compact(spellIDs) {
		listed, ok := overrides.EnchantTrainers[spellID]
		if ok && !applied[spellID] {
			return fmt.Errorf("overrides.EnchantTrainers: spell %d puts on no enchant and teaches no spell that does", spellID)
		}
		if !slices.Equal(held[spellID], listed) {
			return fmt.Errorf("overrides.EnchantTrainers lists trainers %v for spell %d and questie_db.json %v: run gen_db -gen=sources",
				listed, spellID, held[spellID])
		}
	}
	return nil
}

// The spells whose trainers teach enchant: each spell that puts it on, and the first rank of the profession whose
// learning teaches that spell.
func (inputs ItemSourceInputs) trainerSpells(enchant *proto.UIEnchant) []int32 {
	var spellIDs []int32
	for _, spellID := range enchant.ApplySpellIds {
		spellIDs = append(spellIDs, spellID)
		if rank, ok := inputs.Learned[spellID]; ok {
			spellIDs = append(spellIDs, rank)
		}
	}
	return spellIDs
}

// The key of the questie_db.json enchant that holds the trainers of spellID.
func trainersKey(spellID int32) EnchantDBKey {
	return EnchantToDBKey(&proto.UIEnchant{SpellId: spellID})
}

// One item's sources in the order an item in the database lists them.
func (inputs ItemSourceInputs) itemSources(itemID int) []*proto.UIItemSource {
	sources := inputs.gameFilesSources(itemID)
	sources = append(sources, AtlasLootSourcesBeside(sources, inputs.Atlas.Items[int32(itemID)].GetSources())...)
	sources = append(sources, questieSourcesBeside(sources, inputs.Questie.Items[int32(itemID)].GetSources())...)
	return append(sources, allTheThingsSourcesBeside(sources, inputs.AllTheThings.Items[int32(itemID)].GetSources())...)
}

// One item's crafting and reputation sources from the game files.
func (inputs ItemSourceInputs) gameFilesSources(itemID int) []*proto.UIItemSource {
	var sources []*proto.UIItemSource
	for _, crafted := range inputs.Crafted[itemID] {
		sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: crafted}})
	}
	for _, rep := range inputs.Rep[itemID] {
		sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Rep{Rep: rep}})
	}
	return sources
}

// AtlasLoot's sources for an item that already holds existing from the game files, less the ones they repeat: the
// crafting spell both state, and a rep source of the faction the game files name.
func AtlasLootSourcesBeside(existing, atlasLoot []*proto.UIItemSource) []*proto.UIItemSource {
	return core.FilterSlice(atlasLoot, func(source *proto.UIItemSource) bool {
		return !slices.ContainsFunc(existing, func(held *proto.UIItemSource) bool {
			if held.GetRep() != nil && source.GetRep() != nil {
				return held.GetRep().RepFactionId == source.GetRep().RepFactionId
			}
			return googleProto.Equal(held, source)
		})
	})
}

// The zones and NPCs the drop sources of from's items and enchants name, and the zones of its enchants' trainers, each
// only where db lacks it, so a row db holds stays as it is. A zone takes its AreaTable name and an NPC its row in
// the first of inputs that has one. AtlasLoot's are already in db whole.
func AddSourceZonesAndNpcs(db, from *WowDatabase, areaNames map[int32]string, inputs ...*WowDatabase) {
	addZone := func(id int32) {
		if name, ok := areaNames[id]; ok && db.Zones[id] == nil {
			db.Zones[id] = &proto.UIZone{Id: id, Name: name}
		}
	}
	add := func(sources []*proto.UIItemSource) {
		for _, source := range sources {
			if trainer := source.GetTrainer(); trainer != nil {
				addZone(trainer.ZoneId)
			}
			drop := source.GetDrop()
			if drop == nil {
				continue
			}
			addZone(drop.ZoneId)
			for _, input := range inputs {
				if npc, ok := input.Npcs[drop.NpcId]; ok && db.Npcs[drop.NpcId] == nil {
					db.Npcs[drop.NpcId] = npc
				}
			}
		}
	}
	for _, item := range from.Items {
		add(item.Sources)
	}
	for _, enchant := range from.Enchants {
		add(enchant.Sources)
	}
}
