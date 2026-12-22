package database

import (
	"testing"

	"github.com/wowsims/forever/sim/core/proto"
)

func TestPvpSourceFollowsTheItemName(t *testing.T) {
	cases := map[string]bool{
		"Knight-Captain's Plate Helm":                  true,
		"Premier Warlord's Linked Helm":                true,
		"Premier Chain Boots":                          true,
		"Highlander's Plate Girdle":                    true,
		"Insignia of the Horde":                        true,
		"Thunderfury, Blessed Blade of the Windseeker": false,
		"Commander's Boots":                            false,
		"Knight's Lance":                               false,
		"Sentinel's Guard":                             false,
		"":                                             false,
	}
	for name, want := range cases {
		item := &proto.UIItem{Name: name}
		InferPvpSource(item, NewWowDatabase())
		if got := len(item.Sources) == 1 && item.Sources[0].GetPvp() != nil; got != want {
			t.Errorf("%q: pvp source = %v, want %v", name, got, want)
		}
	}
}

func TestPvpSourceComesAfterTheItemsOtherSources(t *testing.T) {
	item := &proto.UIItem{Name: "Stormpike Battle Charger", Sources: []*proto.UIItemSource{
		{Source: &proto.UIItemSource_Rep{Rep: &proto.RepSource{RepFactionId: 730}}},
	}}
	InferPvpSource(item, NewWowDatabase())
	if len(item.Sources) != 2 || item.Sources[0].GetRep() == nil || item.Sources[1].GetPvp() == nil {
		t.Fatalf("sources = %v, want the rep source then the pvp source", item.Sources)
	}
}

func TestRankGearTakesItsSideFromAllTheThings(t *testing.T) {
	allTheThings := NewWowDatabase()
	allTheThings.Items[1] = &proto.UIItem{Id: 1, Sources: []*proto.UIItemSource{
		{Source: &proto.UIItemSource_Pvp{Pvp: &proto.PvpSource{RankGear: true, Faction: proto.Faction_Horde}}},
	}}
	for _, tc := range []struct {
		item     *proto.UIItem
		rankGear bool
		faction  proto.Faction
	}{
		{&proto.UIItem{Id: 1, Name: "Premier Chain Boots"}, true, proto.Faction_Horde},
		{&proto.UIItem{Id: 2, Name: "Premier Chain Boots"}, true, proto.Faction_Unknown},
		{&proto.UIItem{Id: 3, Name: "Highlander's Plate Girdle"}, false, proto.Faction_Unknown},
	} {
		InferPvpSource(tc.item, allTheThings)
		if pvp := tc.item.Sources[0].GetPvp(); pvp.RankGear != tc.rankGear || pvp.Faction != tc.faction {
			t.Errorf("item %d: rank gear %v for %v, want %v for %v", tc.item.Id, pvp.RankGear, pvp.Faction, tc.rankGear, tc.faction)
		}
	}
}
