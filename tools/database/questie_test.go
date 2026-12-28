package database

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

// The subset of CBOR the baked data holds, with strings as byte strings as it writes them.
func encodeCBOR(value any) []byte {
	head := func(major byte, arg int) []byte {
		switch {
		case arg < 24:
			return []byte{major<<5 | byte(arg)}
		case arg < 1<<8:
			return []byte{major<<5 | 24, byte(arg)}
		case arg < 1<<16:
			return []byte{major<<5 | 25, byte(arg >> 8), byte(arg)}
		default:
			return binary.BigEndian.AppendUint64([]byte{major<<5 | 27}, uint64(arg))
		}
	}
	switch value := value.(type) {
	case nil:
		return []byte{0xf6}
	case int:
		if value < 0 {
			return head(1, -1-value)
		}
		return head(0, value)
	case string:
		return append(head(2, len(value)), value...)
	case []any:
		out := head(4, len(value))
		for _, element := range value {
			out = append(out, encodeCBOR(element)...)
		}
		return out
	case map[any]any:
		out := head(5, len(value))
		for key, element := range value {
			out = append(append(out, encodeCBOR(key)...), encodeCBOR(element)...)
		}
		return out
	}
	panic(fmt.Sprintf("cannot encode %T", value))
}

func questieValue(value any) string {
	return base64.StdEncoding.EncodeToString(encodeCBOR(value))
}

func questieIDs(ids ...any) string {
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	writer.Write(encodeCBOR(ids))
	writer.Close()
	return base64.StdEncoding.EncodeToString(compressed.Bytes())
}

// Splits a value into a "~N~" header and its N parts.
func questieChunks(key, value string, parts int) string {
	lines := []string{fmt.Sprintf("## X-%s: ~%d~", key, parts)}
	size := (len(value) + parts - 1) / parts
	for i := range parts {
		lines = append(lines, fmt.Sprintf("## X-%s-%d: %s", key, i+1, value[min(i*size, len(value)):min((i+1)*size, len(value))]))
	}
	return strings.Join(lines, "\n")
}

const questieTestItemMeta = `local meta = {
  entity = 'Item',
  keys = {
    -- Localized item name.
    ['name'] = 1,
    -- Quest IDs that reward this item.
    ['questRewards'] = 2,
    ['vendors'] = 3, -- NPC IDs for vendors that sell this item.
    ['npcDrops'] = 4, -- NPC IDs that can drop this item.
  },
  types = { [1]='string', [2]='table', [3]='table', [4]='table' },
}`

const questieTestQuestMeta = `local meta = {
  keys = {
    ['name'] = 1,
    ['zoneOrSort'] = 2, -- int, <0: QuestSort.dbc ID
    ['requiredRaces'] = 3, -- Allowed-race bitmask.
    ['objectives'] = 4,
    ['requiredSourceItems'] = 5,
    ['requiredClasses'] = 6, -- Allowed-class bitmask.
  },
}`

const questieTestNpcMeta = `local meta = {
  keys = {
    ['name'] = 1,
    ['spawns'] = 2, -- table {[zoneID(int)] = {coordPair(floatVector2D),...},...}
    ['zoneID'] = 3,
    ['friendlyToFaction'] = 4,
  },
}`

const questieTestQuestRewards = "## X-Item-100-2: "
const questieTestQuestRow = "## X-Quest-8561-S: "

// Item 100 has a quest with no row, item 101's vendors are chunked and sold by a vendor stored as a list row and one
// with a null zone, item 102 has no table fields, and item 103 has a vendors field its presence bits leave out. Item
// 104 is dropped by the two NPCs that have rows and one that has none, and item 105 by more NPCs than are listed, in
// two zones. A vendor sells items 106 and 107, whose drop lists name that vendor, the second with more NPCs than are
// listed. More NPCs than are listed drop item 108, all in one zone. Item 109 lists eight NPCs in two zones, six of them with no zone, and
// the only vendor of item 110 has no zone. Item 111 rewards the Alliance and Horde quests of Darkmantle Cap and one any
// race may take, and item 112 is sold by a vendor of each kind of friendlyToFaction.
func questieTestTOC() string {
	return strings.Join([]string{
		"## Interface: 16001",
		"## X-Flavor: Forever",
		questieChunks("Item-IDS", questieIDs(100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112), 3),
		"## X-Item-111-S: " + questieValue(map[any]any{1: "Darkmantle Cap", "p": 1 << 1}),
		"## X-Item-111-2: " + questieValue([]any{9004, 9010, 9011}),
		"## X-Quest-9004-S: " + questieValue(map[any]any{1: "Saving the Best for Last", 2: 3456, 3: 4294967373, 6: 1 | 1<<8, "p": 1 << 3}),
		"## X-Quest-9004-4: " + questieValue([]any{nil, nil, []any{[]any{22361, nil, 0}, []any{12360, "Bars"}}}),
		"## X-Quest-9010-S: " + questieValue(map[any]any{1: "Saving the Best for Last", 2: -364, 3: 8589934770, "p": 1<<3 | 1<<4}),
		"## X-Quest-9010-4: " + questieValue(map[any]any{3: []any{[]any{22361}}}),
		"## X-Quest-9010-5: " + questieValue([]any{15407}),
		"## X-Quest-9011-S: " + questieValue(map[any]any{1: "Any Race", 3: 0}),
		"## X-Quest-9012-S: " + questieValue(map[any]any{3: 4294967373}),
		"## X-Quest-9013-S: " + questieValue(map[any]any{3: 0}),
		"## X-Item-112-S: " + questieValue(map[any]any{1: "Sold To Sides", "p": 1 << 2}),
		"## X-Item-112-3: " + questieValue([]any{51, 52, 53, 54}),
		"## X-Npc-51-S: " + questieValue([]any{"Alliance Vendor", nil, 28, "A"}),
		"## X-Npc-52-S: " + questieValue([]any{"Horde Vendor", nil, 28, "H"}),
		"## X-Npc-53-S: " + questieValue([]any{"Neutral Vendor", nil, 28, "AH"}),
		"## X-Npc-54-S: " + questieValue([]any{"Unfriendly Vendor", nil, 28}),
		"## X-Item-108-S: " + questieValue(map[any]any{1: "Gnomeregan Band", "p": 1 << 3}),
		"## X-Item-108-4: " + questieValue([]any{31, 32, 33, 34, 35, 36}),
		"## X-Item-109-S: " + questieValue(map[any]any{1: "Veteran Girdle", "p": 1 << 3}),
		"## X-Item-109-4: " + questieValue([]any{5, 7, 41, 42, 43, 44, 45, 46}),
		"## X-Item-110-S: " + questieValue(map[any]any{1: "Unsold Ring", "p": 1<<2 | 1<<3}),
		"## X-Item-110-3: " + questieValue([]any{6}),
		"## X-Item-110-4: " + questieValue([]any{7}),
		"## X-Npc-21-S: " + questieValue([]any{"Mob 21", nil, 28}),
		"## X-Npc-22-S: " + questieValue([]any{"Mob 22", nil, 28}),
		"## X-Npc-23-S: " + questieValue([]any{"Mob 23", nil, 28}),
		"## X-Npc-24-S: " + questieValue([]any{"Mob 24", nil, 28}),
		"## X-Npc-31-S: " + questieValue([]any{"Trogg 31", nil, 721}),
		"## X-Npc-32-S: " + questieValue([]any{"Trogg 32", nil, 721}),
		"## X-Npc-33-S: " + questieValue([]any{"Trogg 33", nil, 721}),
		"## X-Npc-34-S: " + questieValue([]any{"Trogg 34", nil, 721}),
		"## X-Npc-35-S: " + questieValue([]any{"Trogg 35", nil, 721}),
		"## X-Npc-36-S: " + questieValue([]any{"Trogg 36", nil, 721}),
		"## X-Npc-41-S: " + questieValue(map[any]any{1: "Zoneless 41", 3: nil}),
		"## X-Npc-42-S: " + questieValue(map[any]any{1: "Zoneless 42", 3: nil}),
		"## X-Npc-43-S: " + questieValue(map[any]any{1: "Zoneless 43", 3: nil}),
		"## X-Npc-44-S: " + questieValue(map[any]any{1: "Zoneless 44", 3: nil}),
		"## X-Npc-45-S: " + questieValue(map[any]any{1: "Zoneless 45", 3: nil}),
		"## X-Npc-46-S: " + questieValue(map[any]any{1: "Zoneless 46", 3: nil}),
		"## X-Item-106-S: " + questieValue(map[any]any{1: "Sold Sword", "p": 1<<2 | 1<<3}),
		"## X-Item-106-3: " + questieValue([]any{5}),
		"## X-Item-106-4: " + questieValue([]any{5}),
		"## X-Item-107-S: " + questieValue(map[any]any{1: "Formula: Sold Recipe", "p": 1<<2 | 1<<3}),
		"## X-Item-107-3: " + questieValue([]any{5}),
		"## X-Item-107-4: " + questieValue([]any{5, 7, 21, 22, 23, 24}),
		"## X-Item-104-S: " + questieValue(map[any]any{1: "Formula: Enchant Weapon - Crusader", "p": 1 << 3}),
		"## X-Item-104-4: " + questieValue([]any{5, 7, 9999}),
		"## X-Item-105-S: " + questieValue(map[any]any{1: "Plain Sword", "p": 1 << 3}),
		"## X-Item-105-4: " + questieValue([]any{5, 7, 21, 22, 23, 24}),
		"## X-Npc-7-S: " + questieValue([]any{"Scarlet Spellbinder", nil, 28}),
		"## X-Item-100-S: " + questieValue(map[any]any{1: "Conqueror's Crown", "p": 1 << 1}),
		questieTestQuestRewards + questieValue([]any{8561, 9999}),
		"## X-Item-101-S: " + questieValue(map[any]any{1: "Plain Ring", "p": 1 << 2}),
		questieChunks("Item-101-3", questieValue([]any{5, 6}), 2),
		"## X-Item-102-S: " + questieValue([]any{"Unsold, Unrewarded"}),
		"## X-Item-103-S: " + questieValue(map[any]any{1: "Stale Vendors"}),
		"## X-Item-103-3: " + questieValue([]any{5}),
		"## X-Quest-IDS: " + questieIDs(8561),
		questieTestQuestRow + questieValue(map[any]any{1: "Conqueror's Crown", 2: -15}),
		"## X-Npc-IDS: " + questieIDs(5, 6),
		"## X-Npc-5-S: " + questieValue([]any{`Grizzle "Rings, Bands" O'Hare`, nil, 1519}),
		"## X-Npc-6-S: " + questieValue(map[any]any{1: "Nowhere Vendor", 3: nil}),
	}, "\r\n")
}

func parseQuestieTestData() (*WowDatabase, map[int32]*QuestieQuest, error) {
	return parseQuestieData(questieTestTOC(), questieTestItemMeta, questieTestQuestMeta, questieTestNpcMeta, newNpcPlacement(nil, nil, nil), nil)
}

func TestParseQuestieData(t *testing.T) {
	db, quests, err := parseQuestieTestData()
	if err != nil {
		t.Fatal(err)
	}

	// Objectives come as a list of groups or as a map from group number, and the items no objective names follow.
	wantQuests := map[int32]*QuestieQuest{
		8561: {Zone: -15},
		9004: {Zone: 3456, Items: []int32{22361, 12360}, Classes: 1 | 1<<8},
		9010: {Zone: -364, Items: []int32{22361, 15407}},
		9011: {},
	}
	if len(quests) != len(wantQuests) {
		t.Errorf("got %d quests, want the %d reward quests that have a row", len(quests), len(wantQuests))
	}
	for id, want := range wantQuests {
		if !reflect.DeepEqual(quests[id], want) {
			t.Errorf("quest %d = %+v, want %+v", id, quests[id], want)
		}
	}

	want := map[int32][]*proto.UIItemSource{
		100: {{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 8561, Name: "Conqueror's Crown"}}}},
		101: {
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 5, NpcName: `Grizzle "Rings, Bands" O'Hare`, ZoneId: 1519}}},
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 6, NpcName: "Nowhere Vendor"}}},
		},
		104: {
			{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 5, ZoneId: 1519}}},
			{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 7, ZoneId: 28}}},
		},
		105: {{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}},
		106: {{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 5, NpcName: `Grizzle "Rings, Bands" O'Hare`, ZoneId: 1519}}}},
		107: {{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 5, NpcName: `Grizzle "Rings, Bands" O'Hare`, ZoneId: 1519}}}},
		108: {{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: multipleNpcsName, ZoneId: 721}}}},
		109: {{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}},
		110: {
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 6, NpcName: "Nowhere Vendor"}}},
			{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 7, ZoneId: 28}}},
		},
		111: {
			{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 9004, Name: "Saving the Best for Last", Faction: proto.Faction_Alliance}}},
			{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 9010, Name: "Saving the Best for Last", Faction: proto.Faction_Horde}}},
			{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 9011, Name: "Any Race"}}},
		},
		112: {
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 51, NpcName: "Alliance Vendor", ZoneId: 28, Faction: proto.Faction_Alliance}}},
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 52, NpcName: "Horde Vendor", ZoneId: 28, Faction: proto.Faction_Horde}}},
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 53, NpcName: "Neutral Vendor", ZoneId: 28}}},
			{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 54, NpcName: "Unfriendly Vendor", ZoneId: 28}}},
		},
	}
	if len(db.Items) != len(want) {
		t.Errorf("got %d items, want %d: an item with no quest, vendor or drop is left out, and so is a table field without its presence bit", len(db.Items), len(want))
	}
	if len(db.Npcs) != 2 || db.Npcs[5].GetName() != `Grizzle "Rings, Bands" O'Hare` || db.Npcs[7].GetZoneId() != 28 {
		t.Errorf("Npcs = %v, want the two NPCs a listed drop names", db.Npcs)
	}
	for id, sources := range want {
		item, ok := db.Items[id]
		if !ok {
			t.Errorf("item %d is missing", id)
			continue
		}
		if len(item.Sources) != len(sources) {
			t.Errorf("item %d has %d sources, want %d: a quest with no row is left out", id, len(item.Sources), len(sources))
			continue
		}
		for i := range sources {
			if !googleProto.Equal(item.Sources[i], sources[i]) {
				t.Errorf("item %d source %d = %v, want %v", id, i, item.Sources[i], sources[i])
			}
		}
	}
}

// A reward link QuestieDB lacks takes the quest's name, side and zone from its row, after the item's own links. A link
// QuestieDB already has and a quest it has no row for stop the parse, and an item it has no row for fails
// linksHaveItems. An UnlistedQuests quest gives its name alone, or its name beside a nameless QuestieDB row's
// side. One QuestieDB names stops the parse, and so does a nameless row with no UnlistedQuests entry.
func TestParseQuestieDataTakesRewardLinks(t *testing.T) {
	links := overrides.QuestRewardLinks
	unlisted := overrides.UnlistedQuests
	t.Cleanup(func() { overrides.QuestRewardLinks, overrides.UnlistedQuests = links, unlisted })
	parse := func(table map[int32][]int32) (*WowDatabase, map[int32]*QuestieQuest, error) {
		overrides.QuestRewardLinks = table
		return parseQuestieTestData()
	}
	overrides.UnlistedQuests = map[int32]string{9011: "Any Race"}
	if _, _, err := parse(nil); err == nil {
		t.Error("an unlisted quest QuestieDB names: parsed without an error")
	}
	overrides.UnlistedQuests = map[int32]string{9998: "Unlisted", 9012: "Nameless"}
	for name, table := range map[string]map[int32][]int32{
		"a link QuestieDB has": {111: {9004}},
		"a quest with no row":  {102: {9999}},
		"a quest with no name": {102: {9013}},
	} {
		if _, _, err := parse(table); err == nil {
			t.Errorf("%s: parsed without an error", name)
		}
	}
	if db, _, err := parse(map[int32][]int32{999: {9010}}); err != nil {
		t.Fatal(err)
	} else if linksHaveItems(db) == nil {
		t.Error("an item with no row: linksHaveItems found no error")
	}

	db, quests, err := parse(map[int32][]int32{102: {9010, 9998, 9012}, 111: {8561}})
	if err != nil {
		t.Fatal(err)
	}
	ApplyQuestZones(db, quests, map[int32]string{})

	quest := func(id int32, name string, zone int32, faction proto.Faction) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id, Name: name, ZoneId: zone, Faction: faction}}}
	}
	for id, want := range map[int32][]*proto.UIItemSource{
		102: {
			quest(9998, "Unlisted", 0, proto.Faction_Unknown),
			quest(9010, "Saving the Best for Last", -364, proto.Faction_Horde),
			quest(9012, "Nameless", 0, proto.Faction_Alliance),
		},
		111: {
			quest(9004, "Saving the Best for Last", 0, proto.Faction_Alliance),
			quest(9010, "Saving the Best for Last", -364, proto.Faction_Horde),
			quest(9011, "Any Race", 0, proto.Faction_Unknown),
			quest(8561, "Conqueror's Crown", -15, proto.Faction_Unknown),
		},
	} {
		got := db.Items[id].GetSources()
		if len(got) != len(want) {
			t.Errorf("item %d sources = %v, want %v", id, got, want)
			continue
		}
		for i := range want {
			if !googleProto.Equal(got[i], want[i]) {
				t.Errorf("item %d source %d = %v, want %v", id, i, got[i], want[i])
			}
		}
	}
}

// A vendor overrides.VendorLinks names joins the item's QuestieDB vendors, with its row's name, zone and side.
// -gen=sources refuses a vendor QuestieDB already lists, an NPC with no row, and an item with no row.
func TestParseQuestieDataTakesVendorLinks(t *testing.T) {
	links := overrides.VendorLinks
	t.Cleanup(func() { overrides.VendorLinks = links })
	parse := func(table map[int32][]int32) (*WowDatabase, error) {
		overrides.VendorLinks = table
		db, _, err := parseQuestieTestData()
		return db, err
	}
	for name, table := range map[string]map[int32][]int32{
		"a vendor QuestieDB lists": {112: {51}},
		"an NPC with no row":       {102: {9999}},
	} {
		if _, err := parse(table); err == nil {
			t.Errorf("%s: parsed without an error", name)
		}
	}
	if db, err := parse(map[int32][]int32{999: {51}}); err != nil {
		t.Fatal(err)
	} else if linksHaveItems(db) == nil {
		t.Error("an item with no row: linksHaveItems found no error")
	}

	db, err := parse(map[int32][]int32{102: {52}})
	if err != nil {
		t.Fatal(err)
	}
	want := &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 52, NpcName: "Horde Vendor", ZoneId: 28, Faction: proto.Faction_Horde}}}
	if got := db.Items[102].GetSources(); len(got) != 1 || !googleProto.Equal(got[0], want) {
		t.Errorf("item 102 sources = %v, want %v", got, want)
	}
}

// A spell the trainer table lists takes a trainer source for each of its NPCs, with its QuestieDB name, zone and
// side. -gen=sources refuses an NPC with no row.
func TestParseQuestieDataTakesEnchantTrainers(t *testing.T) {
	parse := func(trainers map[int32][]int32) (*WowDatabase, map[int32]*QuestieQuest, error) {
		return parseQuestieData(questieTestTOC(), questieTestItemMeta, questieTestQuestMeta, questieTestNpcMeta, newNpcPlacement(nil, nil, nil), trainers)
	}
	if _, _, err := parse(map[int32][]int32{13939: {51, 9999}}); err == nil {
		t.Error("an NPC with no row: parsed without an error")
	}

	db, _, err := parse(map[int32][]int32{13939: {51, 53}})
	if err != nil {
		t.Fatal(err)
	}
	want := []*proto.UIItemSource{
		trainerSource(&proto.TrainerSource{NpcId: 51, NpcName: "Alliance Vendor", ZoneId: 28, Faction: proto.Faction_Alliance, SpellId: 13939}),
		trainerSource(&proto.TrainerSource{NpcId: 53, NpcName: "Neutral Vendor", ZoneId: 28, Faction: proto.Faction_Unknown, SpellId: 13939}),
	}
	got := db.Enchants[trainersKey(13939)].GetSources()
	if len(got) != len(want) {
		t.Fatalf("spell 13939 sources = %v, want %v", got, want)
	}
	for i := range want {
		if !googleProto.Equal(got[i], want[i]) {
			t.Errorf("spell 13939 source %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestParseQuestieDataRejectsMalformedData(t *testing.T) {
	toc := questieTestTOC()
	vendorsPart := "## X-Item-101-3-2: "
	for name, test := range map[string]struct{ toc, itemMeta string }{
		"missing chunk":            {strings.Replace(toc, vendorsPart, "## X-Item-101-3-9: ", 1), questieTestItemMeta},
		"bad base64":               {toc + "\n" + vendorsPart + "!", questieTestItemMeta},
		"truncated CBOR":           {toc + "\n" + questieTestQuestRewards + questieValue([]any{8561, 9999})[:4], questieTestItemMeta},
		"id is not a number":       {toc + "\n" + questieTestQuestRewards + questieValue([]any{"8561"}), questieTestItemMeta},
		"name is a number":         {toc + "\n" + questieTestQuestRow + questieValue([]any{8561}), questieTestItemMeta},
		"missing key":              {toc, strings.Replace(questieTestItemMeta, "['vendors'] = 3,", "", 1)},
		"no IDS":                   {strings.Replace(toc, "## X-Npc-IDS: ", "## X-Npc-Ids: ", 1), questieTestItemMeta},
		"bad field index":          {toc, strings.Replace(questieTestItemMeta, "['name'] = 1,", "['name'] = 64,", 1)},
		"objectives are a number":  {toc + "\n## X-Quest-9004-4: " + questieValue(7), questieTestItemMeta},
		"item objective has no id": {toc + "\n## X-Quest-9004-4: " + questieValue([]any{nil, nil, []any{[]any{"Bars"}}}), questieTestItemMeta},
	} {
		if _, _, err := parseQuestieData(test.toc, test.itemMeta, questieTestQuestMeta, questieTestNpcMeta, newNpcPlacement(nil, nil, nil), nil); err == nil {
			t.Errorf("%s: parsed without an error", name)
		}
	}
}

func TestPruneZonelessSources(t *testing.T) {
	soldBy := func(zoneID int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 1, ZoneId: zoneID}}}
	}
	quest := &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 1, Name: "Bounty"}}}
	worldDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}
	vendor, openWorld, inDungeon, inRaid := soldBy(28), dropSource(1, 28), dropSource(2, 2057), dropSource(3, 2717)
	zoneDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: multipleNpcsName, ZoneId: 2057}}}
	lostZoneDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: multipleNpcsName, ZoneId: 1585}}}

	questie := NewWowDatabase()
	questie.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{quest, vendor, soldBy(1585), openWorld, inDungeon, inRaid, dropSource(4, 1585), dropSource(5, 0), worldDrop, zoneDrop, lostZoneDrop}}
	PruneZonelessSources(questie, map[int32]bool{2717: true}, map[int32]bool{2057: true}, map[int32]string{28: "Western Plaguelands", 2057: "Scholomance", 2717: "Molten Core"})

	want := []*proto.UIItemSource{quest, vendor, openWorld, inDungeon, inRaid, worldDrop, zoneDrop}
	got := questie.Items[1].Sources
	if len(got) != len(want) {
		t.Fatalf("sources = %v, want the quest, the vendor and NPCs in known zones, and the world drop", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("source %d = %v, want %v", i, got[i], want[i])
		}
	}
	for source, difficulty := range map[*proto.UIItemSource]proto.DungeonDifficulty{
		openWorld: proto.DungeonDifficulty_DifficultyUnknown,
		inDungeon: proto.DungeonDifficulty_DifficultyDungeon,
		inRaid:    proto.DungeonDifficulty_DifficultyRaid,
		worldDrop: proto.DungeonDifficulty_DifficultyUnknown,
		zoneDrop:  proto.DungeonDifficulty_DifficultyDungeon,
	} {
		if source.GetDrop().Difficulty != difficulty {
			t.Errorf("%v has difficulty %v, want %v", source, source.GetDrop().Difficulty, difficulty)
		}
	}
}

// An item keeps what it has. An AtlasLoot drop keeps QuestieDB's drops out and not its vendors, and an item QuestieDB
// has no row for stays as it was.
func TestAppendQuestieSources(t *testing.T) {
	atlasDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 1, ZoneId: 2017, Difficulty: proto.DungeonDifficulty_DifficultyDungeon}}}
	questieDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: 2, ZoneId: 28}}}
	worldDrop := &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}
	crafted := &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: 5}}}
	questieVendor := &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 4}}}

	db, questie := NewWowDatabase(), NewWowDatabase()
	db.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{atlasDrop}}
	db.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{crafted}}
	db.Items[3] = &proto.UIItem{Id: 3}
	db.Items[4] = &proto.UIItem{Id: 4}
	db.Items[5] = &proto.UIItem{Id: 5, Sources: []*proto.UIItemSource{atlasDrop}}
	questie.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{questieVendor}}
	questie.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{questieDrop}}
	questie.Items[3] = &proto.UIItem{Id: 3, Sources: []*proto.UIItemSource{worldDrop}}
	questie.Items[5] = &proto.UIItem{Id: 5, Sources: []*proto.UIItemSource{worldDrop}}
	questie.Items[99] = &proto.UIItem{Id: 99, Sources: []*proto.UIItemSource{worldDrop}}
	AppendQuestieSources(db, questie)

	for id, want := range map[int32][]*proto.UIItemSource{
		1: {atlasDrop, questieVendor},
		2: {crafted, questieDrop},
		3: {worldDrop},
		4: nil,
		5: {atlasDrop},
	} {
		got := db.Items[id].Sources
		if len(got) != len(want) {
			t.Errorf("item %d sources = %v, want %v", id, got, want)
			continue
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("item %d source %d = %v, want %v", id, i, got[i], want[i])
			}
		}
	}
	if len(db.Items) != 5 {
		t.Errorf("%d items, want the 5 the database has", len(db.Items))
	}
}

// Item 1 is the Sunken Temple case: a warrior quest's bind-on-pickup reward. Item 4 comes from that warrior
// quest and from one any class may take, and item 9's two quests together allow every class.
func TestApplyQuestClasses(t *testing.T) {
	quest := func(id int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id}}}
	}
	crafted := &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: 5}}}
	quests := map[int32]*QuestieQuest{8425: {Classes: 1}, 8418: {Classes: 1 << 1}, 1: {}, 792: {Classes: 1503 &^ 1}}

	db := NewWowDatabase()
	for id, sources := range map[int32][]*proto.UIItemSource{
		1: {quest(8425)},
		2: {quest(8425), quest(8418)},
		3: {quest(8425), crafted},
		4: {quest(8425), quest(1)},
		5: {quest(8425)},
		6: {quest(8425)},
		7: {quest(9999)},
		8: nil,
		9: {quest(8425), quest(792)},
	} {
		db.Items[id] = &proto.UIItem{Id: id, Sources: sources, BindType: proto.BindType_BindTypeOnPickup}
	}
	db.Items[6].ClassAllowlist = []proto.Class{proto.Class_ClassMage}
	db.Items[5].BindType = proto.BindType_BindTypeOnEquip
	ApplyQuestClasses(db, quests)

	for id, want := range map[int32][]proto.Class{
		1: {proto.Class_ClassWarrior},
		2: {proto.Class_ClassWarrior, proto.Class_ClassPaladin},
		3: nil,
		4: nil,
		5: nil,
		6: {proto.Class_ClassMage},
		7: nil,
		8: nil,
		9: nil,
	} {
		if got := db.Items[id].ClassAllowlist; !slices.Equal(got, want) {
			t.Errorf("item %d allowlist = %v, want %v", id, got, want)
		}
	}
}

// An item in QuestClassExemptions stays open although its one quest is a warrior quest.
func TestApplyQuestClassesSkipsExemptions(t *testing.T) {
	const id = 10
	QuestClassExemptions[id] = "a test item"
	t.Cleanup(func() { delete(QuestClassExemptions, id) })
	db := NewWowDatabase()
	db.Items[id] = &proto.UIItem{Id: id, Sources: []*proto.UIItemSource{
		{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 8425}}},
	}, BindType: proto.BindType_BindTypeOnPickup}
	ApplyQuestClasses(db, map[int32]*QuestieQuest{8425: {Classes: 1}})

	if got := db.Items[id].ClassAllowlist; got != nil {
		t.Errorf("allowlist = %v, want none", got)
	}
}

func TestApplyQuestZones(t *testing.T) {
	quest := func(id int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id}}}
	}
	inZone, byTheme, noRow, noArea, vendor := quest(1), quest(2), quest(3), quest(4), soldBySource(5)
	questie := NewWowDatabase()
	questie.Items[10] = &proto.UIItem{Id: 10, Sources: []*proto.UIItemSource{inZone, byTheme, noRow, noArea, vendor}}
	ApplyQuestZones(questie,
		map[int32]*QuestieQuest{1: {Zone: 1517}, 2: {Zone: -364}, 4: {Zone: 99999}},
		map[int32]string{1517: "Uldaman", 1519: "Stormwind City"})

	for _, want := range []struct {
		id     int32
		source *proto.UIItemSource
		zone   int32
	}{{1, inZone, 1517}, {2, byTheme, -364}, {3, noRow, 0}, {4, noArea, 0}} {
		if got := want.source.GetQuest().ZoneId; got != want.zone {
			t.Errorf("quest %d zone = %d, want %d", want.id, got, want.zone)
		}
	}
	if got := vendor.GetSoldBy().ZoneId; got != 1519 {
		t.Errorf("vendor zone = %d, want 1519", got)
	}
}

func TestAddQuestZones(t *testing.T) {
	questIn := func(id, zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id, ZoneId: zone}}}
	}
	held := &proto.UIZone{Id: 1337, Name: "Held Uldaman", AreaTypes: []proto.AreaType{proto.AreaType(1)}}
	db := NewWowDatabase()
	db.Zones[1337] = held
	from := NewWowDatabase()
	from.Items[10] = &proto.UIItem{Id: 10, Sources: []*proto.UIItemSource{questIn(1, 1337), questIn(2, 1517), questIn(3, -364), questIn(4, 0), dropSource(5, 28)}}
	enchant := &proto.UIEnchant{EffectId: 1, Sources: []*proto.UIItemSource{questIn(6, 1769)}}
	from.Enchants[EnchantToDBKey(enchant)] = enchant
	AddQuestZones(db, from, map[int32]string{28: "Western Plaguelands", 1337: "Uldaman", 1517: "Uldaman", 1769: "Timbermaw Hold"})

	if db.Zones[1337] != held || held.Name != "Held Uldaman" || len(held.AreaTypes) != 1 {
		t.Errorf("zone 1337 = %v, want the held row unchanged", db.Zones[1337])
	}
	for _, want := range []*proto.UIZone{{Id: 1517, Name: "Uldaman"}, {Id: 1769, Name: "Timbermaw Hold"}} {
		if got := db.Zones[want.Id]; !googleProto.Equal(got, want) {
			t.Errorf("zone %d = %v, want %v", want.Id, got, want)
		}
	}
	if len(db.Zones) != 3 {
		t.Errorf("%d zones, want 3 (none for -364, 0 or a drop's zone)", len(db.Zones))
	}
}

// Every quest source the UI reads carries its quest's zone, and the UI database names a positive one.
func TestCommittedQuestSourcesCarryTheirZone(t *testing.T) {
	db := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	leftovers := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/leftover_db.json"))
	quests := ReadQuestieQuests("../../assets/db_inputs/questie_quests.json")

	zoned := 0
	check := func(sources []*proto.UIItemSource) {
		for _, source := range sources {
			quest := source.GetQuest()
			if quest == nil {
				continue
			}
			var want int32
			if q := quests[quest.Id]; q != nil {
				want = q.Zone
			}
			got := quest.ZoneId
			if got != want && !(want > 0 && got == 0) {
				t.Errorf("quest %d zone = %d, want %d; run gen_db -gen=db", quest.Id, got, want)
			}
			if got != 0 {
				zoned++
			}
			if got > 0 && db.Zones[got] == nil {
				t.Errorf("quest %d names zone %d, which db.json has no row for", quest.Id, got)
			}
		}
	}
	for _, source := range []*WowDatabase{db, leftovers} {
		for _, item := range source.Items {
			check(item.Sources)
		}
		for _, enchant := range source.Enchants {
			check(enchant.Sources)
		}
	}
	if zoned == 0 {
		t.Errorf("no quest source carries a zone; run gen_db -gen=db")
	}
}

// A drop in a dungeon or raid zone carries its difficulty, an NPC's drop its NPC's zone, and the drops of one zone
// share a difficulty.
func TestCommittedDropsCarryTheirZoneDifficulty(t *testing.T) {
	db := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/db.json"))
	leftovers := ReadDatabaseFromJson(tools.ReadFile("../../assets/database/leftover_db.json"))

	var raidZones, dungeonZones map[int32]bool
	DatabasePath = "wowsims.db"
	if _, err := os.Stat(DatabasePath); err == nil {
		helper, err := NewDBHelper()
		if err != nil {
			t.Fatal(err)
		}
		defer helper.Close()
		raidMaps, err := LoadRaidZoneMaps(helper)
		if err != nil {
			t.Fatal(err)
		}
		raidZones = map[int32]bool{}
		for zone := range raidMaps {
			raidZones[zone] = true
		}
		if dungeonZones, err = LoadDungeonZoneIDs(helper); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Logf("no game files database at %s: the instance zones go unchecked", DatabasePath)
	}

	byZone := map[int32]proto.DungeonDifficulty{}
	for _, source := range []*WowDatabase{db, leftovers} {
		for _, item := range source.Items {
			for _, itemSource := range item.Sources {
				drop := itemSource.GetDrop()
				if drop == nil || drop.ZoneId == 0 {
					continue
				}
				if npc := db.Npcs[drop.NpcId]; drop.NpcId != 0 && npc != nil && npc.ZoneId != drop.ZoneId {
					t.Errorf("item %d drops from NPC %d in zone %d, whose zone is %d", item.Id, drop.NpcId, drop.ZoneId, npc.ZoneId)
				}
				if seen, ok := byZone[drop.ZoneId]; ok && seen != drop.Difficulty {
					t.Errorf("item %d drops in zone %d at %v, another drop there at %v", item.Id, drop.ZoneId, drop.Difficulty, seen)
				}
				byZone[drop.ZoneId] = drop.Difficulty
				if raidZones == nil {
					continue
				}
				want := proto.DungeonDifficulty_DifficultyUnknown
				if raidZones[drop.ZoneId] || dungeonZones[drop.ZoneId] {
					want = ParseDungeonDifficulty(raidZones[drop.ZoneId])
				}
				if drop.Difficulty != want {
					t.Errorf("item %d drops in zone %d at %v, want %v", item.Id, drop.ZoneId, drop.Difficulty, want)
				}
			}
		}
	}
}

func parseQuestieData(toc, itemMeta, questMeta, npcMeta string, placement *NpcPlacement, trainers map[int32][]int32) (*WowDatabase, map[int32]*QuestieQuest, error) {
	r, err := newQuestieReader(toc, itemMeta, questMeta, npcMeta, placement)
	if err != nil {
		return nil, nil, err
	}
	return r.database(trainers)
}
