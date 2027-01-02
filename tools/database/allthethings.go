package database

import (
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools/database/overrides"
	googleProto "google.golang.org/protobuf/proto"
)

// AllTheThings (github.com/ATTWoWAddon/AllTheThings, MIT) keeps the source of every collectible item by hand. Its
// Forever files hold drops and world drops QuestieDB lacks. sourceVersions pins the commit.
const (
	allTheThingsURL = "https://github.com/ATTWoWAddon/AllTheThings"
	allTheThingsDir = ".contrib/.db/forever"
)

// The Lua files of the Forever database at a commit, by path, without its settings, what it marks as never implemented
// (.nyi) and the "00 - " folders of what it has not sorted yet. An excluded folder needs its own "/**": the ".lua"
// pattern still takes the files of one named alone.
func readAllTheThingsFiles(commit string) (map[string]string, error) {
	dir, err := os.MkdirTemp("", "allthethings")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", allTheThingsURL},
		{"sparse-checkout", "set", "--no-cone", "/" + allTheThingsDir + "/**/*.lua", "!/" + allTheThingsDir + "/.*/**", "!/" + allTheThingsDir + "/00 - */**"},
		{"fetch", "-q", "--depth", "1", "--filter=blob:none", "origin", commit},
		{"checkout", "-q", "FETCH_HEAD"},
	} {
		if _, err := runGit(append([]string{"-C", dir}, args...)...); err != nil {
			return nil, err
		}
	}
	files := map[string]string{}
	root := filepath.Join(dir, filepath.FromSlash(allTheThingsDir))
	err = filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(name) != ".lua" {
			return err
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	return files, err
}

func runGit(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if exit, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}

// What an entry's NPCs do with the items below them, from the header above them.
type attRole int

const (
	attDrops attRole = iota
	attSells
	attNone // Neither: quest givers, trainers, flight masters.
)

var attHeaderRoles = map[string]attRole{
	"VENDORS": attSells, "COMMON_VENDOR_ITEMS": attSells,
	"RARES": attDrops, "TREASURES": attDrops, "WORLD_BOSSES": attDrops, "ZONE_DROPS": attDrops, "COMMON_BOSS_DROPS": attDrops,
	"QUESTS": attNone, "ACHIEVEMENTS": attNone, "FACTIONS": attNone, "FLIGHT_PATHS": attNone, "PROFESSIONS": attNone,
	"RIDING_TRAINER": attNone, "WEAPON_MASTER": attNone, "MAILBOX": attNone, "STARTER_GEAR": attNone,
}

// Quest NPCs with an item to find for them below them, and no header that says so.
var attNotDroppers = map[int32]bool{
	259012: true, // Ealaane Nimbuswalker.
}

// Items below these headers drop from the zone's mobs.
var attZoneDropHeaders = map[string]bool{"ZONE_DROPS": true, "COMMON_BOSS_DROPS": true}

// The side the rank gear below these headers is sold to.
var attSides = map[string]proto.Faction{
	"FACTION_HEADER_ALLIANCE": proto.Faction_Alliance, "FACTION_HEADER_HORDE": proto.Faction_Horde,
}

type attEntry struct {
	kind string // "n" an NPC, "e" an encounter, "o" an object, "q" a quest.
	id   int32
	name string
	npcs []int32 // An encounter's.
}

type attContext struct {
	entry      attEntry
	role       attRole
	zoneDrops  bool
	worldDrops bool
	rankGear   bool
	side       proto.Faction // Set below rankGear alone.
	inItem     bool          // Inside a container, or what another item turns into.
}

// What the files list for one item.
type attItem struct {
	npcs    map[int32]*proto.UINPC // The mobs that drop it, with the name and zone of their entry, either of them unknown.
	vendors map[int32]bool
	quests  map[int32]string // Names by id.
	other   []*proto.DropSource
	side    proto.Faction // Rank gear's.
}

type attReader struct {
	items  map[int32]*attItem
	locals map[string]luaValue
	zone   int32
}

var attFilePrefix = regexp.MustCompile(`^\d+(\.\d+)? - `)

func parseAllTheThings(files map[string]string, placement *NpcPlacement) (map[int32]*attItem, error) {
	reader := &attReader{items: map[int32]*attItem{}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		calls, locals, err := parseLuaCalls(files[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		reader.locals = locals
		reader.zone = 0
		// A zone's or an instance's file has its name.
		area := attFilePrefix.ReplaceAllString(strings.TrimSuffix(path.Base(name), ".lua"), "")
		switch folder, _, _ := strings.Cut(name, "/"); folder {
		case "dungeons & raids":
			reader.zone = placement.instanceZoneNamed(area)
		case "zones":
			reader.zone = placement.topLevelZoneNamed(area, false)
		}
		for _, call := range calls {
			reader.walk(call, attContext{})
		}
	}
	return reader.items, nil
}

func (r *attReader) resolve(value luaValue) luaValue {
	if value.kind == luaName {
		if local, ok := r.locals[value.text]; ok && local.kind != luaName {
			return local
		}
	}
	return value
}

func (r *attReader) ids(value luaValue) []int32 {
	value = r.resolve(value)
	if value.kind == luaNumber {
		if id, err := strconv.ParseInt(value.text, 10, 32); err == nil {
			return []int32{int32(id)}
		}
	}
	var ids []int32
	if value.kind == luaTable {
		for _, element := range value.list {
			ids = append(ids, r.ids(element)...)
		}
	}
	return ids
}

// The creatures an entry names in place of, or beside, the one it is.
func (r *attReader) creatures(table luaValue) []int32 {
	var ids []int32
	for _, field := range []string{"creatureID", "cr", "crs"} {
		ids = append(ids, r.ids(table.fields[field])...)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// Whether no player can get what an entry holds in Forever: it left the game before, is in the game files alone, or
// comes with a later expansion. The timeline lists its changes in order, as ADDED_1_60_1, and one a later expansion
// makes to an entry the game already has does not count.
// A CREATED_ mark often stays on an item the game already has, so it takes away AllTheThings' source alone.
func attUnobtainable(table luaValue) bool {
	obtainable := true
	for i, entry := range table.fields["timeline"].list {
		change, version, _ := strings.Cut(strings.TrimPrefix(entry.text, "TIMELINE."), "_")
		if strings.HasPrefix(version, "1_") {
			obtainable = change == "ADDED"
		} else if i == 0 && change != "REMOVED" && change != "DELETED" {
			return true
		}
	}
	return !obtainable
}

func (r *attReader) walk(value luaValue, ctx attContext) {
	value = r.resolve(value)
	switch value.kind {
	case luaTable:
		if attUnobtainable(value) {
			return
		}
		for _, element := range value.list {
			r.walk(element, ctx)
		}
		for _, field := range []string{"groups", "g"} {
			if groups, ok := value.fields[field]; ok {
				r.walk(groups, ctx)
			}
		}
		return
	case luaCall:
	default:
		return
	}

	var head, table luaValue
	if len(value.list) > 0 {
		head = value.list[0]
	}
	for _, arg := range value.list {
		if arg = r.resolve(arg); arg.kind == luaTable {
			table = arg
		}
	}
	id := int32(0)
	if ids := r.ids(head); len(ids) == 1 {
		id = ids[0]
	}
	children := value.list
	switch value.text {
	case "root":
		ctx.worldDrops = head.text == "ROOTS.WorldDrops"
	case "sharedData", "bubbleDown", "bubbleDownSelf": // The fields of the first argument hold for all below.
		if attUnobtainable(r.resolve(head)) {
			return
		}
	case "n", "e", "o", "q":
		children = children[min(1, len(children)):]
		if id != 0 {
			ctx.entry = attEntry{kind: value.text, id: id, name: table.comment}
			if value.text != "q" { // "Pusillin <the Imp>" names a title.
				ctx.entry.name, _, _ = strings.Cut(table.comment, " <")
			}
			if value.text == "e" {
				ctx.entry.npcs = r.creatures(table)
			}
			break
		}
		ctx.entry = attEntry{}
		// A file's own header with creatures is a fight of several bosses, so its loot is the fight's.
		if header, npcs := r.resolve(head), r.creatures(table); header.text == "createHeader" && len(header.list) == 1 && len(npcs) > 0 {
			ctx.entry = attEntry{kind: "e", name: header.list[0].fields["readable"].text, npcs: npcs}
		}
		ctx.zoneDrops = attZoneDropHeaders[head.text]
		if role, ok := attHeaderRoles[head.text]; ok {
			ctx.role = role
		}
		ctx.rankGear = ctx.rankGear || head.text == "PREMIER_PVP_GEAR"
		if side, ok := attSides[head.text]; ok && ctx.rankGear {
			ctx.side = side
		}
	case "i", "ig":
		if id == 0 {
			break
		}
		if !attUnobtainable(table) {
			r.addItem(id, table, ctx)
		}
		ctx.inItem = true
		children = children[1:]
	}
	for _, child := range children {
		r.walk(child, ctx)
	}
}

func (r *attReader) addItem(id int32, table luaValue, ctx attContext) {
	item := r.items[id]
	if item == nil {
		item = &attItem{npcs: map[int32]*proto.UINPC{}, vendors: map[int32]bool{}, quests: map[int32]string{}}
	}
	mob := func(npc int32, name string) {
		if seen := item.npcs[npc]; seen == nil || seen.Name == "" {
			item.npcs[npc] = &proto.UINPC{Id: npc, Name: name, ZoneId: r.zone}
		}
	}
	drop := func(name string, zone, npc int32) {
		if !slices.ContainsFunc(item.other, func(seen *proto.DropSource) bool {
			return seen.OtherName == name && seen.ZoneId == zone && seen.NpcId == npc
		}) {
			item.other = append(item.other, &proto.DropSource{OtherName: name, ZoneId: zone, NpcId: npc})
		}
	}
	entry := ctx.entry
	creatures := r.creatures(table)
	_, bought := table.fields["cost"]
	switch {
	case ctx.side != proto.Faction_Unknown:
		item.side = ctx.side
	case entry.kind == "q":
		item.quests[entry.id] = entry.name
	case ctx.inItem || ctx.role == attNone:
		return
	case entry.kind == "n" && (ctx.role == attSells || bought):
		item.vendors[entry.id] = true
	case ctx.role == attSells || bought:
		return
	case len(creatures) > 0:
		for _, npc := range creatures {
			mob(npc, "")
		}
	case entry.kind == "n" && attNotDroppers[entry.id]:
		return
	case entry.kind == "n":
		mob(entry.id, entry.name)
	case entry.kind == "e" && len(entry.npcs) == 1:
		mob(entry.npcs[0], entry.name)
	case entry.kind == "e" || entry.kind == "o":
		if entry.name == "" || r.zone == 0 {
			return
		}
		if len(entry.npcs) == 0 {
			drop(entry.name, r.zone, 0)
		}
		for _, boss := range entry.npcs { // CreditGroupFights reads which bosses the fight has.
			drop(entry.name, r.zone, boss)
		}
	case ctx.zoneDrops && r.zone != 0:
		drop(multipleNpcsName, r.zone, 0)
	case ctx.worldDrops:
		drop(worldDropName, 0, 0)
	default:
		return
	}
	r.items[id] = item
}

// The sources of every item, with the NPCs of the listed drops in Npcs. An NPC takes its name, zone and side from its
// QuestieDB row, and a quest its name and side. What the row lacks comes from AllTheThings, which names no zone for a
// vendor. An NPC or a quest neither names is left out.
func allTheThingsDatabase(items map[int32]*attItem, questie *questieReader) (*WowDatabase, error) {
	db := NewWowDatabase()
	for id, item := range items {
		var sources []*proto.UIItemSource
		for _, questID := range slices.Sorted(maps.Keys(item.quests)) {
			if _, ok := overrides.QuestsNotInForever[questID]; ok {
				continue
			}
			source, err := questie.questSource(questID, item.quests[questID])
			if err != nil {
				return nil, err
			}
			// The game's own mark on a quest that is not yet implemented.
			if name := source.GetQuest().Name; name != "" && !strings.Contains(name, "<NYI>") {
				sources = append(sources, source)
			}
		}
		for _, npcID := range slices.Sorted(maps.Keys(item.vendors)) {
			source, err := questie.vendorSource(npcID)
			if err != nil {
				return nil, err
			}
			if source.GetSoldBy().GetZoneId() != 0 {
				sources = append(sources, source)
			}
		}
		var npcs []*proto.UINPC
		for _, npcID := range slices.Sorted(maps.Keys(item.npcs)) {
			npc, _, err := questie.readNpc(int(npcID))
			if err != nil {
				return nil, err
			}
			listed := item.npcs[npcID]
			if npc == nil {
				npc = &proto.UINPC{Id: npcID}
			}
			npc.Name, npc.ZoneId = cmp.Or(npc.Name, listed.Name), cmp.Or(npc.ZoneId, listed.ZoneId)
			if npc.Name != "" {
				npcs = append(npcs, npc)
			}
		}
		sources = append(sources, npcDropSources(db, npcs)...)
		slices.SortStableFunc(item.other, func(a, b *proto.DropSource) int { return cmp.Compare(b.ZoneId, a.ZoneId) })
		for _, drop := range item.other {
			sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: drop}})
		}
		if item.side != proto.Faction_Unknown {
			sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Pvp{Pvp: &proto.PvpSource{Faction: item.side}}})
		}
		if len(sources) > 0 {
			db.Items[id] = &proto.UIItem{Id: id, Sources: sources}
		}
	}
	return db, nil
}

// A reward quest, with its name and side from its QuestieDB row. One QuestieDB does not name takes
// overrides.UnlistedQuests' name, else fallback.
func (r *questieReader) questSource(id int32, fallback string) (*proto.UIItemSource, error) {
	source := &proto.QuestSource{Id: id, Name: cmp.Or(overrides.UnlistedQuests[id], fallback)}
	quest, err := r.quests.row(int(id))
	if err != nil {
		return nil, err
	}
	if quest != nil {
		name, side, err := r.questNameAndSide(quest)
		if err != nil {
			return nil, err
		}
		source.Name, source.Faction = cmp.Or(name, source.Name), side
	}
	return &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: source}}, nil
}

// Names the fight alone in each drop allthethings_db.json lists once for each boss of a group fight. In a raid the fight
// also takes the place of a QuestieDB drop that credits only one of its bosses.
func CreditGroupFights(questie, allTheThings *WowDatabase, raidZones map[int32]bool) {
	for id, item := range allTheThings.Items {
		var sources []*proto.UIItemSource
		for _, source := range item.Sources {
			if drop := source.GetDrop(); drop.GetNpcId() != 0 && drop.GetOtherName() != "" {
				credited := core.FilterSlice(questie.Items[id].GetSources(), func(source *proto.UIItemSource) bool { return source.GetDrop() != nil })
				if len(credited) == 1 && raidZones[drop.ZoneId] {
					if only := credited[0].GetDrop(); only.NpcId == drop.NpcId && only.ZoneId == drop.ZoneId {
						only.NpcId, only.OtherName = 0, drop.OtherName
					}
				}
				drop.NpcId = 0
				if slices.ContainsFunc(sources, func(seen *proto.UIItemSource) bool { return googleProto.Equal(seen, source) }) {
					continue
				}
			}
			sources = append(sources, source)
		}
		item.Sources = sources
	}
}

// AllTheThings' sources for an item that already holds existing from every other source: none unless existing is empty
// but for drops in DropZonesNotInForever.
func allTheThingsSourcesBeside(existing, allTheThings []*proto.UIItemSource) []*proto.UIItemSource {
	if slices.ContainsFunc(existing, func(source *proto.UIItemSource) bool { return !dropNotInForever(source) }) {
		return nil
	}
	return allTheThings
}

// Gives AllTheThings' sources to the items no other source reaches in Forever. A PvP item gets its source from its name.
func FillAllTheThingsSources(db, allTheThings *WowDatabase) {
	for id, listed := range allTheThings.Items {
		if item, ok := db.Items[id]; ok && !isPvpItemName(item.Name) {
			item.Sources = append(item.Sources, allTheThingsSourcesBeside(item.Sources, listed.Sources)...)
		}
	}
}

// The first entry of overrides.QuestRewardLinks or overrides.VendorLinks that AllTheThings gives as it is: its item has
// no source in db but the entry's quests or vendors, and AllTheThings lists them all. Nil when there is none.
func CheckLinksAllTheThingsHolds(db, allTheThings *WowDatabase) error {
	for _, table := range linkTables() {
		for _, id := range slices.Sorted(maps.Keys(table.links)) {
			listed := table.links[id]
			held := map[int32]bool{}
			for _, source := range allTheThings.Items[id].GetSources() {
				held[table.linked(source)] = true
			}
			other := slices.ContainsFunc(db.Items[id].GetSources(), func(source *proto.UIItemSource) bool {
				return !slices.Contains(listed, table.linked(source))
			})
			if !other && !slices.ContainsFunc(listed, func(link int32) bool { return !held[link] }) {
				return fmt.Errorf("overrides.%s: AllTheThings gives item %d %v, so its entry goes", table.name, id, listed)
			}
		}
	}
	return nil
}
