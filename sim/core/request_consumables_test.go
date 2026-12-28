//go:build with_db

package core_test

import (
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var registerAllEffects = sync.OnceFunc(common.RegisterAllEffects)

// The consumables a browser request carries for the spec, the way the UI's
// extendPlayerProtoWithMissingEffects collects them: every id field and every id list.
func requestConsumableIDs(consumables *proto.ConsumesSpec) []int32 {
	var ids []int32
	consumables.ProtoReflect().Range(func(field protoreflect.FieldDescriptor, value protoreflect.Value) bool {
		switch {
		case field.IsList():
			for i := range value.List().Len() {
				ids = append(ids, int32(value.List().Get(i).Int()))
			}
		case field.Kind() == protoreflect.Int32Kind:
			ids = append(ids, int32(value.Int()))
		}
		return true
	})
	slices.Sort(ids)
	return slices.Compact(ids)
}

var requestPreset = &proto.ConsumesSpec{
	ResourcePotId: 13442, // Mighty Rage Potion
	Potions:       []int32{13446},
	FlaskId:       13510,                // Flask of the Titans
	ElixirIds:     []int32{9187, 13445}, // Elixir of Greater Agility, Elixir of Superior Defense
	FoodId:        20452,                // Smoked Desert Dumplings
	ExplosiveId:   18588,                // Ez-Thro Dynamite II
	MhImbueId:     12404,                // Dense Sharpening Stone
	OhImbueId:     12404,
	// Goblin Sapper Charge, Scrolls of Strength, Intellect, Spirit and Stamina IV, Bogling Root
	ExtraIds: []int32{10646, 10310, 10308, 10306, 10307, 5206},
}

type appliedConsumables struct {
	stats    []float64
	auras    map[string]core.ActionID
	spells   []core.ActionID
	enchants [2]int32
}

func applyConsumables(t *testing.T, consumables *proto.ConsumesSpec) appliedConsumables {
	t.Helper()
	gear := core.GetGearSet("../../ui/specs/warrior/dps/gear_sets", "p1_fury").GearSet
	sim := core.NewTestSim(&proto.Raid{Parties: []*proto.Party{{
		Players: []*proto.Player{{
			Name: "Requester", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
				ClassOptions: &proto.WarriorOptions{DefaultStance: proto.WarriorStance_WarriorStanceBerserker}}}},
			Equipment:   gear,
			Consumables: consumables,
			Profession1: proto.Profession_Engineering,
			Buffs:       &proto.IndividualBuffs{},
			Rotation:    &proto.APLRotation{},
		}},
		Buffs: &proto.PartyBuffs{},
	}}}, &proto.Encounter{Targets: []*proto.Target{{Name: "target", Level: 63}}, Duration: 180})

	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	applied := appliedConsumables{
		stats:    character.GetStats().ToProtoArray(),
		auras:    map[string]core.ActionID{},
		enchants: [2]int32{character.Equipment[proto.ItemSlot_ItemSlotMainHand].TempEnchant, character.Equipment[proto.ItemSlot_ItemSlotOffHand].TempEnchant},
	}
	for _, aura := range character.GetAuras() {
		applied.auras[aura.Label] = aura.ActionID
	}
	for _, spell := range character.Spellbook {
		applied.spells = append(applied.spells, spell.ActionID)
	}
	return applied
}

// A browser runs the sim on the consumables its request carries, not the whole database. Every
// consumable the preset selects applies there as it does with every consumable
// loaded.
func TestRequestCarriesEveryConsumableThePresetSelects(t *testing.T) {
	registerAllEffects()
	none := applyConsumables(t, &proto.ConsumesSpec{})
	whole := applyConsumables(t, requestPreset)

	restore := core.KeepOnlyConsumables(requestConsumableIDs(requestPreset))
	requested := applyConsumables(t, requestPreset)
	restore()

	appliesItem := func(applied appliedConsumables, id int32) bool {
		fromItem := func(actionID core.ActionID) bool { return actionID.ItemID == id }
		return slices.ContainsFunc(applied.spells, fromItem) || slices.ContainsFunc(slices.Collect(maps.Values(applied.auras)), fromItem)
	}
	imbues := []int32{requestPreset.MhImbueId, requestPreset.OhImbueId}
	ids := requestConsumableIDs(requestPreset)
	if len(ids) == 0 {
		t.Fatal("the preset selects no consumable")
	}
	for _, id := range ids {
		if id == 0 || slices.Contains(imbues, id) {
			continue
		}
		if !appliesItem(whole, id) || appliesItem(none, id) {
			t.Errorf("%d applies nothing an empty consumables spec does not, even with every consumable loaded", id)
		}
	}
	for hand, enchant := range whole.enchants {
		if enchant == 0 || enchant == none.enchants[hand] {
			t.Errorf("the preset's imbue leaves weapon %d at enchant %d, as with no consumables, even with every consumable loaded",
				hand, enchant)
		}
	}

	if !slices.Equal(requested.stats, whole.stats) {
		t.Errorf("the request's stats differ from the whole database's:\n%v\n%v", requested.stats, whole.stats)
	}
	if !maps.Equal(requested.auras, whole.auras) {
		for label := range whole.auras {
			if _, ok := requested.auras[label]; !ok {
				t.Errorf("the request is missing the aura %q", label)
			}
		}
	}
	for _, actionID := range whole.spells {
		if !slices.Contains(requested.spells, actionID) {
			t.Errorf("the request is missing the spell %v", actionID)
		}
	}
	if requested.enchants != whole.enchants {
		t.Errorf("the request enchants the weapons with %v, the whole database with %v", requested.enchants, whole.enchants)
	}
}
