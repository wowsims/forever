package database

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

func attTestPlacement() *NpcPlacement {
	return newNpcPlacement(
		[]instanceMapRow{
			{ID: 429, Name: "Dire Maul", InstanceType: 1, AreaTableID: 2557, ForeverDifficulty: true},
			{ID: 2800, Name: "Dire Maul", InstanceType: 1, AreaTableID: 9999},
			{ID: 3052, Name: "The Barrow Deeps", InstanceType: 2, AreaTableID: 16871},
		},
		[]instanceAreaRow{
			{ID: 28, Name: "Western Plaguelands"},
			{ID: 29, Name: "Western Plaguelands", ParentID: 28},
			{ID: 1637, Name: "Orgrimmar"},
			{ID: 2557, Name: "Dire Maul", ContinentID: 429},
		}, nil)
}

// NPCs 5, 7, 21 to 24 and quests 8561 and 9004 have a row in the QuestieDB test data, and 14354 has none.
var attTestFiles = map[string]string{
	"dungeons & raids/dire maul.lua": `
-- i(900) in a comment
local WING = createHeader({ readable = "Wing", text = { en = [[~A.." (" .. L.EAST ..")"]] } });
local MOBS = {	-- Shared mobs
	5,	-- Grizzle
	7,
};
local SUBMAP = function(mapID, headerID, t)
	if t.maps then for i, m in ipairs(t.maps) do i(901); end end
	return map(mapID, t);
end
instanceroot(230, {	-- Dire Maul
	mapID = MAP.DIRE_MAUL,
	coord = { 64.83, -30.24, MAP.FERALAS },
	groups = {
		n(QUESTS, {
			q(9004, {	-- Not Its Name
				qg = 5,
				groups = { i(100), i(101, { groups = { i(102) } }) },
			}),
			q(81924, { i(100) }),	-- Season of Discovery
			q(9900, {	-- Not Ready <NYI> <TXT>
				i(103),
			}),
			n(5, { i(104) }),
		}),
		SUBMAP(239, WING, {
			groups = {
				n(VENDORS, { n(5, { i(105, { cost = { { "i", 106, 1 } } }) }) }),
				n(ZONE_DROPS, {
					i(107, { crs = MOBS }),
					i(108),
				}),
				n(14354, {	-- Pusillin <the Imp>
					description = "Talk to him, then \"chase\" him.",
					groups = {
						i(18316, { timeline = { TIMELINE.ADDED_1_60_1 } }),
						i(109, { timeline = { TIMELINE.CREATED_1_60_1 } }),
						i(110, { timeline = { REMOVED_1_7_0 } }),
						i(111, { timeline = { REMOVED_5_0_4 } }),
						i(112, { cost = 100 }),
						i(126, { timeline = { ADDED_7_0_3 } }),
						i(127, { timeline = { CREATED_7_0_3 } }),
						i(128, { timeline = { REMOVED_1_7_0, ADDED_1_60_1 } }),
						i(129, { timeline = { ADDED_1_1_1, REMOVED_1_7_0, ADDED_4_0_3 } }),
					},
				}),
			},
		}),
		e(404, { creatureID = 7, groups = { i(113) } }),
		e(405, {	-- The Council
			crs = { 5, 7 },
			groups = { i(114) },
		}),
		n(WING, { crs = MOBS, groups = { i(133) } }),
		n(WING, { crs = { 7 }, groups = { i(134) } }),
		n(WING, { i(135), n(5, { i(136) }) }),
		o(665113, {	-- A Chest
			i(115),
		}),
	},
});`,
	"dungeons & raids/1.0 - barrow deeps.lua": `instanceroot(78790, { n(9001, {	-- Songwood
		i(116) }) });`,
	"zones/kalimdor/1 - orgrimmar.lua": `maproot(MAP.KALIMDOR, MAP.ORGRIMMAR, { o(1, {	-- A Crate
		i(122) }) });`,
	"pvp/battlegrounds.lua": `local SHARED = { timeline = { CREATED_1_60_1 } };
root(ROOTS.PVP, {
	n(5, { groups = sharedData({ timeline = { TIMELINE.CREATED_1_60_1 } }, { i(123) }) }),
	n(5, bubbleDown(SHARED, { i(124) })),
	n(5, bubbleDown({ classes = { DRUID } }, { i(125) })),
});`,
	"pvp/premier gear.lua": `root(ROOTS.PVP, { n(PREMIER_PVP_GEAR, { groups = {
	n(FACTION_HEADER_ALLIANCE, { groups = { n(WEAPONS, { i(130, { cost = { { "c", 1792, 10500 } } }) }) } }),
	n(FACTION_HEADER_HORDE, { groups = { cl(MAGE, bubbleDownSelf({ classes = { MAGE } }, { i(131) })) } }),
} }) });`,
	"world events/war effort.lua":                    `root(ROOTS.WorldEvents, { n(FACTION_HEADER_ALLIANCE, { i(132) }) });`,
	"zones/eastern kingdoms/western plaguelands.lua": `maproot(MAP.EASTERN_KINGDOMS, MAP.WESTERN_PLAGUELANDS, { n(ZONE_DROPS, { i(117) }) });`,
	"world drops/world drops.lua": `root(ROOTS.WorldDrops, {
	filter(CLOTH, { i(118), i(18316), i(119, { i(120) }) }),
	n(WEAPONS, { filter(BOWS, { i(121, { crs = { 5, 7, 21, 22, 23, 24 } }) }) }),
});`,
}

func attTestDatabase(t *testing.T) *WowDatabase {
	t.Helper()
	items, err := parseAllTheThings(attTestFiles, attTestPlacement())
	if err != nil {
		t.Fatal(err)
	}
	questie, err := newQuestieReader(questieTestTOC(), questieTestItemMeta, questieTestQuestMeta, questieTestNpcMeta, attTestPlacement())
	if err != nil {
		t.Fatal(err)
	}
	db, err := allTheThingsDatabase(items, questie)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestAllTheThingsSources(t *testing.T) {
	db := attTestDatabase(t)
	npc := func(id, zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: id, ZoneId: zone}}}
	}
	other := func(name string, zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: name, ZoneId: zone}}}
	}
	fight := func(id int32, name string, zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: id, OtherName: name, ZoneId: zone}}}
	}
	soldTo := func(side proto.Faction) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Pvp{Pvp: &proto.PvpSource{Faction: side}}}
	}
	quest := &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: 9004, Name: "Saving the Best for Last", Faction: proto.Faction_Alliance}}}
	want := map[int32][]*proto.UIItemSource{
		100:   {quest},
		101:   {quest},
		102:   {quest}, // In the box the quest gives.
		105:   {{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 5, NpcName: `Grizzle "Rings, Bands" O'Hare`, ZoneId: 1519}}}},
		107:   {npc(5, 1519), npc(7, 28)},
		108:   {other(multipleNpcsName, 2557)},
		111:   {npc(14354, 2557)}, // Leaves the game after Forever's version.
		113:   {npc(7, 28)},
		114:   {fight(5, "The Council", 2557), fight(7, "The Council", 2557)},
		115:   {other("A Chest", 2557)},
		116:   {npc(9001, 16871)},
		117:   {other(multipleNpcsName, 28)},
		118:   {other(worldDropName, 0)},
		119:   {other(worldDropName, 0)},
		121:   {other(worldDropName, 0)},
		122:   {other("A Crate", 1637)},
		125:   {npc(5, 1519)},
		130:   {soldTo(proto.Faction_Alliance)},
		131:   {soldTo(proto.Faction_Horde)},
		128:   {npc(14354, 2557)}, // Forever brings it back.
		133:   {fight(5, "Wing", 2557), fight(7, "Wing", 2557)},
		134:   {npc(7, 28)},
		136:   {npc(5, 1519)},
		18316: {npc(14354, 2557), other(worldDropName, 0)},
	}
	if got, want := slices.Sorted(maps.Keys(db.Items)), slices.Sorted(maps.Keys(want)); !slices.Equal(got, want) {
		t.Errorf("items %v, want %v", got, want)
	}
	for id, sources := range want {
		if !slices.EqualFunc(db.Items[id].GetSources(), sources, func(a, b *proto.UIItemSource) bool { return googleProto.Equal(a, b) }) {
			t.Errorf("item %d = %v, want %v", id, db.Items[id].GetSources(), sources)
		}
	}
	if got := db.Npcs[14354]; got.GetName() != "Pusillin" || got.GetZoneId() != 2557 {
		t.Errorf("NPC 14354 = %v, want Pusillin in 2557: QuestieDB has no row for it", got)
	}
}

func TestParseLuaCallsRefusesAnUnclosedFile(t *testing.T) {
	for _, src := range []string{"n(1, {", `n("a`, "n(1, { a = [[x })", "n(1 2"} {
		if calls, _, err := parseLuaCalls(src); err == nil {
			t.Errorf("%q: read %v without an error", src, calls)
		}
	}
}

func TestFillAllTheThingsSources(t *testing.T) {
	zones := DropZonesNotInForever
	t.Cleanup(func() { DropZonesNotInForever = zones })
	DropZonesNotInForever = map[int32]bool{4: true}
	world := []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{OtherName: worldDropName}}}}
	crafted := []*proto.UIItemSource{{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: 1}}}}
	closed := []*proto.UIItemSource{dropSource(9, 4)}
	closedAndSold := []*proto.UIItemSource{dropSource(9, 4), soldBySource(7)}
	db := NewWowDatabase()
	db.Items[1] = &proto.UIItem{Id: 1, Name: "Bloodrazor"}
	db.Items[2] = &proto.UIItem{Id: 2, Name: "Crafted Sword", Sources: crafted}
	db.Items[3] = &proto.UIItem{Id: 3, Name: "Warlord's Blade"}
	db.Items[4] = &proto.UIItem{Id: 4, Name: "Closed Raid Claw", Sources: closed}
	db.Items[5] = &proto.UIItem{Id: 5, Name: "Sold Claw", Sources: closedAndSold}
	listed := NewWowDatabase()
	for id := range int32(7) {
		listed.Items[id] = &proto.UIItem{Id: id, Sources: world}
	}
	FillAllTheThingsSources(db, listed)
	for id, want := range map[int32][]*proto.UIItemSource{1: world, 2: crafted, 3: nil, 4: slices.Concat(closed, world), 5: closedAndSold} {
		if !reflect.DeepEqual(db.Items[id].Sources, want) {
			t.Errorf("%s = %v, want %v", db.Items[id].Name, db.Items[id].Sources, want)
		}
	}
	if len(db.Items) != 5 {
		t.Errorf("got %d items, want the 5 the database has", len(db.Items))
	}
}

// Zone 3 is a raid and zone 8 none. Bosses 5 and 7 fight together in both.
func TestCreditGroupFights(t *testing.T) {
	drop := func(npc int32, name string, zone int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{NpcId: npc, OtherName: name, ZoneId: zone}}}
	}
	type sources = []*proto.UIItemSource
	for _, test := range []struct {
		name                          string
		allTheThings, questie         sources
		wantAllTheThings, wantQuestie sources
	}{
		{"one of the bosses",
			sources{drop(5, "Council", 3), drop(7, "Council", 3)}, sources{soldBySource(2), dropSource(7, 3)},
			sources{drop(0, "Council", 3)}, sources{soldBySource(2), drop(0, "Council", 3)}},
		{"both bosses",
			sources{drop(5, "Council", 3), drop(7, "Council", 3)}, sources{dropSource(5, 3), dropSource(7, 3)},
			sources{drop(0, "Council", 3)}, sources{dropSource(5, 3), dropSource(7, 3)}},
		{"another NPC",
			sources{drop(5, "Council", 3), drop(7, "Council", 3)}, sources{dropSource(9, 3)},
			sources{drop(0, "Council", 3)}, sources{dropSource(9, 3)}},
		{"outside a raid",
			sources{drop(5, "Council", 8), drop(7, "Council", 8)}, sources{dropSource(7, 8)},
			sources{drop(0, "Council", 8)}, sources{dropSource(7, 8)}},
		{"a chest",
			sources{drop(0, "Cache", 3)}, sources{dropSource(7, 3)},
			sources{drop(0, "Cache", 3)}, sources{dropSource(7, 3)}},
		{"no QuestieDB row",
			sources{drop(5, "Council", 3), drop(7, "Council", 3), dropSource(9, 3)}, nil,
			sources{drop(0, "Council", 3), dropSource(9, 3)}, nil},
	} {
		allTheThings, questie := NewWowDatabase(), NewWowDatabase()
		allTheThings.Items[1] = itemWithSources(1, test.allTheThings...)
		if test.questie != nil {
			questie.Items[1] = itemWithSources(1, test.questie...)
		}
		CreditGroupFights(questie, allTheThings, map[int32]bool{3: true})
		equal := func(a, b *proto.UIItemSource) bool { return googleProto.Equal(a, b) }
		if got := allTheThings.Items[1].Sources; !slices.EqualFunc(got, test.wantAllTheThings, equal) {
			t.Errorf("%s: AllTheThings %v, want %v", test.name, got, test.wantAllTheThings)
		}
		if got := questie.Items[1].GetSources(); !slices.EqualFunc(got, test.wantQuestie, equal) {
			t.Errorf("%s: QuestieDB %v, want %v", test.name, got, test.wantQuestie)
		}
	}
}

// An entry AllTheThings gives in full to an item with no other source stops the run, and no other entry does.
func TestCheckLinksAllTheThingsHolds(t *testing.T) {
	quests, vendors := overrides.QuestRewardLinks, overrides.VendorLinks
	t.Cleanup(func() { overrides.QuestRewardLinks, overrides.VendorLinks = quests, vendors })
	quest := func(id int32) *proto.UIItemSource {
		return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: id}}}
	}
	vendor := &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{NpcId: 9}}}
	crafted := &proto.UIItemSource{Source: &proto.UIItemSource_Crafted{Crafted: &proto.CraftedSource{SpellId: 1}}}
	db, att := NewWowDatabase(), NewWowDatabase()
	db.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{quest(7), quest(8)}}
	att.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{quest(7)}}
	db.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{quest(7), crafted}}
	att.Items[2] = &proto.UIItem{Id: 2, Sources: []*proto.UIItemSource{quest(7)}}
	att.Items[3] = &proto.UIItem{Id: 3, Sources: []*proto.UIItemSource{vendor}}
	db.Items[4] = &proto.UIItem{Id: 4, Sources: []*proto.UIItemSource{quest(7)}}
	att.Items[4] = &proto.UIItem{Id: 4, Sources: []*proto.UIItemSource{quest(7)}}

	for _, test := range []struct {
		name            string
		quests, vendors map[int32][]int32
		fails           bool
	}{
		{name: "AllTheThings lists one of two quests", quests: map[int32][]int32{1: {7, 8}}},
		{name: "a craft beside the quest", quests: map[int32][]int32{2: {7}}},
		{name: "AllTheThings lists every quest", quests: map[int32][]int32{4: {7}}, fails: true},
		{name: "AllTheThings lists the vendor", vendors: map[int32][]int32{3: {9}}, fails: true},
	} {
		overrides.QuestRewardLinks, overrides.VendorLinks = test.quests, test.vendors
		if err := CheckLinksAllTheThingsHolds(db, att); (err != nil) != test.fails {
			t.Errorf("%s: error %v, want one: %v", test.name, err, test.fails)
		}
	}
}
