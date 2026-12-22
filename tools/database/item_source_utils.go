package database

import (
	"slices"
	"strings"

	"github.com/wowsims/forever/sim/core/proto"
)

// Forever's reissued honor rank items. Its quartermasters sell no other rank gear.
const rankGearPrefix = "Premier "

// The quartermasters QuestieDB lists the original rank gear under.
var rankQuartermasters = map[int32]bool{
	12781: true, // Master Sergeant Biggins.
	12784: true, // Lieutenant Jackspring.
	12785: true, // Sergeant Major Clate.
	12792: true, // Lady Palanseer.
	12799: true, // Sergeant Ba'sha.
	12805: true, // Officer Areyn.
	14581: true, // Sergeant Thunderhorn.
}

// Honor rank and battleground item name prefixes.
var pvpNamePrefixes = []string{
	rankGearPrefix,
	"Private's ",
	"Corporal's ",
	"Sergeant's ",
	"Master Sergeant's ",
	"Sergeant Major's ",
	"Knight-Lieutenant's ",
	"Knight-Captain's ",
	"Knight-Champion's ",
	"Lieutenant Commander's ",
	"Marshal's ",
	"Field Marshal's ",
	"Grand Marshal's ",
	"Scout's ",
	"Grunt's ",
	"Senior Sergeant's ",
	"First Sergeant's ",
	"Stone Guard's ",
	"Blood Guard's ",
	"Legionnaire's ",
	"Centurion's ",
	"Champion's ",
	"Lieutenant General's ",
	"General's ",
	"Warlord's ",
	"High Warlord's ",
	"Highlander's ",
	"Defiler's ",
	"Sentinel's ",
	"Outrider's ",
	"Stormpike ",
	"Frostwolf ",
	"Insignia of the ",
}

// PvE items whose names start with a PvP prefix.
var pveItemNames = map[string]bool{
	"Legionnaire's Leggings": true,
	"Sentinel's Guard":       true,
	"Sentinel's Belt":        true,
	"Sentinel's Gauntlet":    true,
	"Sentinel's Plate":       true,
	"Sentinel's Boots":       true,
	"Sentinel's Gloves":      true,
	"Sentinel's Sabatons":    true,
	"Sentinel's Waistguard":  true,
	"Sentinel's Pauldrons":   true,
	"Sentinel's Wristguards": true,
	"Scout's Dagger":         true,
	"Champion's Legplates":   true,
}

func isPvpItemName(name string) bool {
	if pveItemNames[name] {
		return false
	}
	for _, prefix := range pvpNamePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// Appends a PvpSource after the item's other sources when its name is a PvP name. Items of the same name can share
// one Sources slice, so the append copies it. Only AllTheThings lists the side rank gear is sold to.
func InferPvpSource(item *proto.UIItem, allTheThings *WowDatabase) {
	if !isPvpItemName(item.Name) {
		return
	}
	pvp := &proto.PvpSource{RankGear: strings.HasPrefix(item.Name, rankGearPrefix)}
	for _, source := range allTheThings.Items[item.Id].GetSources() {
		pvp.Faction = max(pvp.Faction, source.GetPvp().GetFaction())
	}
	item.Sources = append(slices.Clip(item.Sources), &proto.UIItemSource{Source: &proto.UIItemSource_Pvp{Pvp: pvp}})
}

// Removes the rank quartermasters from the original rank gear, which they do not sell in Forever and nobody wears (EV-0332).
func RemoveOriginalRankGearVendors(db *WowDatabase) {
	for _, item := range db.Items {
		if !isPvpItemName(item.Name) || strings.HasPrefix(item.Name, rankGearPrefix) {
			continue
		}
		item.Sources = slices.DeleteFunc(item.Sources, func(source *proto.UIItemSource) bool {
			return rankQuartermasters[source.GetSoldBy().GetNpcId()]
		})
	}
}
