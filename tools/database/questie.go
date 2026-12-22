package database

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/tools"
	"github.com/wowsims/forever/tools/database/dbc"
	"github.com/wowsims/forever/tools/database/overrides"
)

// QuestieDB (github.com/Questie/QuestieDB, GPLv3) names each item's quest rewards, vendors and dropping NPCs, which
// the game files do not hold. A release's baked Forever data has QuestieDB's Forever corrections applied. The
// repository's data/Forever Lua files do not. sourceVersions pins the release.

// An item with more dropping NPCs than this takes one source in their place, since a list can run to hundreds of mobs:
// multipleNpcsName in their zone when they share one, else worldDropName. Only QuestieDB's or AllTheThings' list says
// so: an item with no drop data has no drop source.
const (
	maxListedDrops   = 5
	worldDropName    = "World Drop"
	multipleNpcsName = "Multiple NPCs"
)

// A reward quest's zone and the items it asks for, which decide the phase of the items it rewards, and the classes
// that may take it.
type QuestieQuest struct {
	Zone    int32   `json:"zone,omitempty"`    // An AreaTable id; a negative QuestSort id for a quest sorted by theme.
	Items   []int32 `json:"items,omitempty"`   // The objectives' items, then the items it needs that are no objective.
	Classes int32   `json:"classes,omitempty"` // The game's class bits; 0 is every class.
}

func readQuestieRelease(release string, placement *NpcPlacement) (*questieReader, error) {
	archive, err := tools.ReadWeb("https://github.com/Questie/QuestieDB/releases/download/v" + release + "/QuestieDB-" + release + "-Forever.zip")
	if err != nil {
		return nil, err
	}
	files, err := zip.NewReader(strings.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	var contents [4]string
	for i, name := range []string{"QuestieDB_Forever.toc", "src/meta/itemMeta.lua", "src/meta/questMeta.lua", "src/meta/npcMeta.lua"} {
		data, err := fs.ReadFile(files, "QuestieDB/"+name)
		if err != nil {
			return nil, err
		}
		contents[i] = string(data)
	}
	return newQuestieReader(contents[0], contents[1], contents[2], contents[3], placement)
}

// One override table of item id to the ids of the quests or NPCs that give it, with the id a source of its kind names.
type linkTable struct {
	name   string
	links  map[int32][]int32
	linked func(*proto.UIItemSource) int32
}

// A func, so a test that swaps an overrides table is read here.
func linkTables() []linkTable {
	return []linkTable{
		{"QuestRewardLinks", overrides.QuestRewardLinks, func(source *proto.UIItemSource) int32 { return source.GetQuest().GetId() }},
		{"VendorLinks", overrides.VendorLinks, func(source *proto.UIItemSource) int32 { return source.GetSoldBy().GetNpcId() }},
	}
}

// An overrides.QuestRewardLinks or overrides.VendorLinks entry always yields a source on an item QuestieDB has a row
// for, so an entry whose item db lacks names an item QuestieDB does not know.
func linksHaveItems(db *WowDatabase) error {
	for _, table := range linkTables() {
		for itemID := range table.links {
			if db.Items[itemID] == nil {
				return fmt.Errorf("overrides.%s: QuestieDB has no item %d", table.name, itemID)
			}
		}
	}
	return nil
}

// Writes quests one per line, by id.
func WriteQuestieQuests(path string, quests map[int32]*QuestieQuest) {
	lines := make([]string, 0, len(quests))
	for _, id := range slices.Sorted(maps.Keys(quests)) {
		quest, err := json.Marshal(quests[id])
		if err != nil {
			log.Fatalf("writing quest %d: %v", id, err)
		}
		lines = append(lines, fmt.Sprintf(`"%d":%s`, id, quest))
	}
	tools.WriteFile(path, "{\n"+strings.Join(lines, ",\n")+"\n}\n")
}

func ReadQuestieQuests(path string) map[int32]*QuestieQuest {
	quests := map[int32]*QuestieQuest{}
	if err := json.Unmarshal([]byte(tools.ReadFile(path)), &quests); err != nil {
		log.Fatalf("reading %s: %v", path, err)
	}
	return quests
}

// The baked data of one release. Each NPC takes the zone placement gives it, else the zone its Questie zone stands for.
type questieReader struct {
	items, quests, npcs *questieEntity
	placement           *NpcPlacement
	killQuestMaps       map[int][]int32 // The instances whose quests ask for each NPC's kill, from every quest, a reward quest or not.
	standIns            map[int32]int32 // The zone each zone AreaTable lacks stands for.

	questRewards, vendors, npcDrops                                                   int
	questName, questRaces, questClasses, questZone, questObjectives, questSourceItems int
	npcName, npcZone, npcFriendlyTo                                                   int
}

// The baked data is the TOC's "## X-<entity>-<id>-<field>: <value>" lines. Each meta file maps an entity's field
// names to indexes.
func newQuestieReader(toc, itemMeta, questMeta, npcMeta string, placement *NpcPlacement) (*questieReader, error) {
	store := readQuestieStore(toc)
	r := &questieReader{placement: placement, killQuestMaps: map[int][]int32{}, standIns: map[int32]int32{}}
	var err error
	if r.items, err = newQuestieEntity(store, "Item", itemMeta); err != nil {
		return nil, err
	}
	if r.quests, err = newQuestieEntity(store, "Quest", questMeta); err != nil {
		return nil, err
	}
	if r.npcs, err = newQuestieEntity(store, "Npc", npcMeta); err != nil {
		return nil, err
	}
	for _, key := range []struct {
		entity *questieEntity
		name   string
		index  *int
	}{
		{r.items, "questRewards", &r.questRewards},
		{r.items, "vendors", &r.vendors},
		{r.items, "npcDrops", &r.npcDrops},
		{r.quests, "name", &r.questName},
		{r.quests, "requiredRaces", &r.questRaces},
		{r.quests, "requiredClasses", &r.questClasses},
		{r.quests, "zoneOrSort", &r.questZone},
		{r.quests, "objectives", &r.questObjectives},
		{r.quests, "requiredSourceItems", &r.questSourceItems},
		{r.npcs, "name", &r.npcName},
		{r.npcs, "zoneID", &r.npcZone},
		{r.npcs, "friendlyToFaction", &r.npcFriendlyTo},
	} {
		index, ok := key.entity.keys[key.name]
		if !ok {
			return nil, fmt.Errorf("%s has no key %q", key.entity.name, key.name)
		}
		*key.index = index
	}

	for _, id := range r.quests.ids {
		quest, err := r.quests.row(id)
		if err != nil {
			return nil, err
		}
		if quest == nil {
			continue
		}
		zone, err := quest.integer(r.questZone)
		if err != nil {
			return nil, err
		}
		instance, ok := placement.instanceOf(int32(zone))
		if !ok {
			continue
		}
		kills, err := quest.objectiveCreatures(r.questObjectives)
		if err != nil {
			return nil, err
		}
		for _, npc := range kills {
			r.killQuestMaps[npc] = append(r.killQuestMaps[npc], instance)
		}
	}

	// A zone AreaTable lacks stands for the one zone its placed NPCs move to (BRD's 1585 for 1584), so the NPCs there
	// that no encounter or quest places follow them. A zone whose NPCs move to two zones stands for itself.
	for _, id := range r.npcs.ids {
		npc, err := r.npcs.row(id)
		if err != nil {
			return nil, err
		}
		if npc == nil {
			continue
		}
		_, zone, placed, err := r.placeNpc(npc, id)
		if err != nil {
			return nil, err
		}
		if zone == 0 || placed == zone || placement.inAreaTable(zone) {
			continue
		}
		if standIn, seen := r.standIns[zone]; !seen {
			r.standIns[zone] = placed
		} else if standIn != placed {
			r.standIns[zone] = zone
		}
	}
	return r, nil
}

func (r *questieReader) readQuest(quest *questieRow) (*QuestieQuest, error) {
	zone, err := quest.integer(r.questZone)
	if err != nil {
		return nil, err
	}
	objectiveItems, err := quest.objectiveItems(r.questObjectives)
	if err != nil {
		return nil, err
	}
	sourceItems, err := quest.ids(r.questSourceItems)
	if err != nil {
		return nil, err
	}
	classes, err := quest.integer(r.questClasses)
	if err != nil {
		return nil, err
	}
	read := &QuestieQuest{Zone: int32(zone), Classes: int32(classes)}
	for _, id := range append(objectiveItems, sourceItems...) {
		read.Items = append(read.Items, int32(id))
	}
	return read, nil
}

// An NPC's name, its Questie zone and the zone placement gives it.
func (r *questieReader) placeNpc(npc *questieRow, id int) (string, int32, int32, error) {
	name, err := npc.text(r.npcName)
	if err != nil {
		return "", 0, 0, err
	}
	zone, err := npc.integer(r.npcZone)
	if err != nil {
		return "", 0, 0, err
	}
	return name, int32(zone), r.placement.zone(name, int32(zone), r.killQuestMaps[id]), nil
}

// Nil for an NPC with no row, with the side it is friendly to.
func (r *questieReader) readNpc(id int) (*proto.UINPC, proto.Faction, error) {
	npc, err := r.npcs.row(id)
	if err != nil || npc == nil {
		return nil, proto.Faction_Unknown, err
	}
	name, zone, placed, err := r.placeNpc(npc, id)
	if err != nil {
		return nil, proto.Faction_Unknown, err
	}
	if standIn, ok := r.standIns[zone]; ok && placed == zone {
		placed = standIn
	}
	friendlyTo, err := npc.text(r.npcFriendlyTo)
	if err != nil {
		return nil, proto.Faction_Unknown, err
	}
	return &proto.UINPC{Id: int32(id), Name: name, ZoneId: placed}, questieNpcFaction(friendlyTo), nil
}

// A quest's name and the side that may take it.
func (r *questieReader) questNameAndSide(quest *questieRow) (string, proto.Faction, error) {
	name, err := quest.text(r.questName)
	if err != nil {
		return "", proto.Faction_Unknown, err
	}
	races, err := quest.integer(r.questRaces)
	return name, factionOfRaceMask(dbc.Race(races)), err
}

// Nil for an NPC with no row and for one of NotVendorNpcs.
func (r *questieReader) vendorSource(id int32) (*proto.UIItemSource, error) {
	if _, ok := NotVendorNpcs[id]; ok {
		return nil, nil
	}
	npc, faction, err := r.readNpc(int(id))
	if err != nil || npc == nil {
		return nil, err
	}
	return &proto.UIItemSource{Source: &proto.UIItemSource_SoldBy{SoldBy: &proto.SoldBySource{
		NpcId:   npc.Id,
		NpcName: npc.Name,
		ZoneId:  npc.ZoneId,
		Faction: faction,
	}}}, nil
}

// Every item QuestieDB lists a reward quest, a vendor or a dropping NPC for, as Quest, SoldBy and Drop sources, with
// the NPCs of the listed drops in Npcs, and each of those reward quests by id. An item's reward quests include its
// overrides.QuestRewardLinks. Enchants holds the NPCs that teach each spell of trainers, as overrides.EnchantTrainers
// lists them.
func (r *questieReader) database(trainers map[int32][]int32) (*WowDatabase, map[int32]*QuestieQuest, error) {
	db := NewWowDatabase()
	rewardQuests := map[int32]*QuestieQuest{}
	for _, id := range r.items.ids {
		item, err := r.items.row(id)
		if err != nil {
			return nil, nil, err
		}
		questIDs, err := item.ids(r.questRewards)
		if err != nil {
			return nil, nil, err
		}
		var sources []*proto.UIItemSource
		for _, questID := range overrides.QuestRewardLinks[int32(id)] {
			if slices.Contains(questIDs, int(questID)) {
				return nil, nil, fmt.Errorf("overrides.QuestRewardLinks: QuestieDB links item %d to quest %d, so its entry goes", id, questID)
			}
			quest, err := r.quests.row(int(questID))
			if err != nil {
				return nil, nil, err
			}
			if quest != nil {
				questIDs = append(questIDs, int(questID))
				continue
			}
			name, unlisted := overrides.UnlistedQuests[questID]
			if !unlisted {
				return nil, nil, fmt.Errorf("overrides.QuestRewardLinks: neither QuestieDB nor overrides.UnlistedQuests has quest %d for item %d", questID, id)
			}
			sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{Id: questID, Name: name}}})
		}
		npcIDs, err := item.ids(r.vendors)
		if err != nil {
			return nil, nil, err
		}
		for _, npcID := range overrides.VendorLinks[int32(id)] {
			if slices.Contains(npcIDs, int(npcID)) {
				return nil, nil, fmt.Errorf("overrides.VendorLinks: QuestieDB lists vendor %d for item %d, so its entry goes", npcID, id)
			}
			if npc, err := r.npcs.row(int(npcID)); err != nil {
				return nil, nil, err
			} else if npc == nil {
				return nil, nil, fmt.Errorf("overrides.VendorLinks: QuestieDB has no NPC %d for item %d", npcID, id)
			}
			npcIDs = append(npcIDs, int(npcID))
		}

		for _, questID := range questIDs {
			quest, err := r.quests.row(questID)
			if err != nil {
				return nil, nil, err
			}
			if quest == nil {
				continue
			}
			if rewardQuests[int32(questID)], err = r.readQuest(quest); err != nil {
				return nil, nil, err
			}
			name, side, err := r.questNameAndSide(quest)
			if err != nil {
				return nil, nil, err
			}
			if unlistedName, ok := overrides.UnlistedQuests[int32(questID)]; ok {
				if name != "" {
					return nil, nil, fmt.Errorf("overrides.UnlistedQuests: QuestieDB names quest %d, so its entry goes", questID)
				}
				name = unlistedName
			}
			if name == "" {
				return nil, nil, fmt.Errorf("QuestieDB has no name for quest %d: add it to overrides.UnlistedQuests", questID)
			}
			sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Quest{Quest: &proto.QuestSource{
				Id:      int32(questID),
				Name:    name,
				Faction: side,
			}}})
		}
		soldInAZone := false
		for _, npcID := range npcIDs {
			source, err := r.vendorSource(int32(npcID))
			if err != nil {
				return nil, nil, err
			}
			if source == nil {
				continue
			}
			soldInAZone = soldInAZone || source.GetSoldBy().ZoneId != 0
			sources = append(sources, source)
		}
		// An item a vendor sells takes no drops, recipes included: QuestieDB's drop lists hold an item's vendors. An NPC
		// with no zone counts as no vendor, since it is pruned and an item it alone sells would rest on a source that
		// never ships.
		if !soldInAZone {
			drops, err := r.dropSources(db, item)
			if err != nil {
				return nil, nil, err
			}
			sources = append(sources, drops...)
		}
		if len(sources) > 0 {
			db.Items[int32(id)] = &proto.UIItem{Id: int32(id), Sources: sources}
		}
	}

	// A spell trainers lists is an enchant whose SpellId is that spell, with a trainer source for each of its NPCs.
	for spellID, npcIDs := range trainers {
		enchant := &proto.UIEnchant{SpellId: spellID}
		for _, npcID := range npcIDs {
			npc, faction, err := r.readNpc(int(npcID))
			if err != nil {
				return nil, nil, err
			}
			if npc == nil {
				return nil, nil, fmt.Errorf("overrides.EnchantTrainers: QuestieDB has no NPC %d for spell %d", npcID, spellID)
			}
			enchant.Sources = append(enchant.Sources, &proto.UIItemSource{Source: &proto.UIItemSource_Trainer{Trainer: &proto.TrainerSource{
				NpcId:   npc.Id,
				NpcName: npc.Name,
				ZoneId:  npc.ZoneId,
				Faction: faction,
				SpellId: spellID,
			}}})
		}
		db.Enchants[trainersKey(spellID)] = enchant
	}
	return db, rewardQuests, nil
}

func (r *questieReader) dropSources(db *WowDatabase, item *questieRow) ([]*proto.UIItemSource, error) {
	ids, err := item.ids(r.npcDrops)
	if err != nil {
		return nil, err
	}
	var npcs []*proto.UINPC
	for _, id := range ids {
		npc, _, err := r.readNpc(id)
		if err != nil {
			return nil, err
		}
		if npc != nil {
			npcs = append(npcs, npc)
		}
	}
	return npcDropSources(db, npcs), nil
}

// The drop sources of an item's dropping NPCs, which are added to db.Npcs: one source per NPC in a zone, or one
// source in their place when over maxListedDrops. An NPC with no zone is never listed, since it is pruned, but
// counts toward maxListedDrops, so a long list never reads as the few NPCs that have a zone.
func npcDropSources(db *WowDatabase, npcs []*proto.UINPC) []*proto.UIItemSource {
	placed := core.FilterSlice(npcs, func(npc *proto.UINPC) bool { return npc.ZoneId != 0 })
	if len(npcs) > maxListedDrops && len(placed) > 0 {
		zone := placed[0].ZoneId
		drop := &proto.DropSource{OtherName: worldDropName}
		if !slices.ContainsFunc(placed, func(npc *proto.UINPC) bool { return npc.ZoneId != zone }) {
			drop = &proto.DropSource{OtherName: multipleNpcsName, ZoneId: zone}
		}
		return []*proto.UIItemSource{{Source: &proto.UIItemSource_Drop{Drop: drop}}}
	}
	var sources []*proto.UIItemSource
	for _, npc := range placed {
		db.Npcs[npc.Id] = npc
		sources = append(sources, &proto.UIItemSource{Source: &proto.UIItemSource_Drop{Drop: &proto.DropSource{
			NpcId:  npc.Id,
			ZoneId: npc.ZoneId,
		}}})
	}
	return sources
}

// The side an NPC's friendlyToFaction holds, "A" or "H": unknown for "AH", and for no value, an NPC hostile to both.
func questieNpcFaction(friendlyTo string) proto.Faction {
	switch friendlyTo {
	case "A":
		return proto.Faction_Alliance
	case "H":
		return proto.Faction_Horde
	}
	return proto.Faction_Unknown
}

// Removes the vendors and drops with no zone or a zone that is not in the game files, and sets each drop's difficulty
// from its zone, which stays unknown in the open world. A world drop names neither an NPC nor a zone.
func PruneZonelessSources(db *WowDatabase, raidZones, dungeonZones map[int32]bool, areaNames map[int32]string) {
	for _, item := range db.Items {
		item.Sources = core.FilterSlice(item.Sources, func(source *proto.UIItemSource) bool {
			if soldBy := source.GetSoldBy(); soldBy != nil {
				return areaNames[soldBy.ZoneId] != ""
			}
			drop := source.GetDrop()
			if drop == nil || drop.ZoneId == 0 && drop.NpcId == 0 {
				return true
			}
			if raidZones[drop.ZoneId] || dungeonZones[drop.ZoneId] {
				drop.Difficulty = ParseDungeonDifficulty(raidZones[drop.ZoneId])
			}
			return areaNames[drop.ZoneId] != ""
		})
	}
}

// QuestieDB's sources for an item that already holds existing. An AtlasLoot drop stands in for QuestieDB's, since it
// names the boss or the instance's trash where QuestieDB lists every mob.
func questieSourcesBeside(existing []*proto.UIItemSource, questieSources []*proto.UIItemSource) []*proto.UIItemSource {
	if !slices.ContainsFunc(existing, func(source *proto.UIItemSource) bool { return source.GetDrop() != nil }) {
		return questieSources
	}
	return core.FilterSlice(questieSources, func(source *proto.UIItemSource) bool { return source.GetDrop() == nil })
}

// Adds QuestieDB's sources to the items the database has.
func AppendQuestieSources(db, questie *WowDatabase) {
	for id, questieItem := range questie.Items {
		if item, ok := db.Items[id]; ok {
			item.Sources = append(slices.Clip(item.Sources), questieSourcesBeside(item.Sources, questieItem.GetSources())...)
		}
	}
}

// Sets each quest source's zone from the quest's QuestieDB zone: a negative QuestSort id stays as it is, and a positive
// zone the game files have no AreaTable row for reads as unknown (0).
func ApplyQuestZones(questie *WowDatabase, quests map[int32]*QuestieQuest, areaNames map[int32]string) {
	for _, item := range questie.Items {
		for _, source := range item.GetSources() {
			quest := source.GetQuest()
			if quest == nil {
				continue
			}
			quest.ZoneId = 0
			if row, ok := quests[quest.Id]; ok && row != nil && (row.Zone < 0 || areaNames[row.Zone] != "") {
				quest.ZoneId = row.Zone
			}
		}
	}
}

// Adds a zone row for each quest zone the UI database lacks, from the quest sources of from's items and enchants. It
// runs after LoadZoneAreas, so a quest zone takes no area types and no area group member folds into it.
func AddQuestZones(db, from *WowDatabase, areaNames map[int32]string) {
	add := func(sources []*proto.UIItemSource) {
		for _, source := range sources {
			zone := source.GetQuest().GetZoneId()
			if _, ok := db.Zones[zone]; zone > 0 && !ok {
				db.Zones[zone] = &proto.UIZone{Id: zone, Name: areaNames[zone]}
			}
		}
	}
	for _, item := range from.Items {
		add(item.GetSources())
	}
	for _, enchant := range from.Enchants {
		add(enchant.GetSources())
	}
}

// A bind-on-pickup item whose every source is a quest some classes alone may take is open to those classes alone: the
// game files open the Sunken Temple and Silithus class quests' rewards to every class. An item another source reaches, a
// craft or a drop, stays open, and one that already has an allowlist keeps it. Quests that together allow every class
// leave the item open, and so does QuestClassExemptions.
func ApplyQuestClasses(db *WowDatabase, quests map[int32]*QuestieQuest) {
	for _, item := range db.Items {
		if _, exempt := QuestClassExemptions[item.Id]; exempt {
			continue
		}
		if len(item.ClassAllowlist) > 0 || item.BindType != proto.BindType_BindTypeOnPickup {
			continue
		}
		mask := 0
		for _, source := range item.Sources {
			var quest *QuestieQuest
			if questSource := source.GetQuest(); questSource != nil {
				quest = quests[questSource.Id]
			}
			if quest == nil || quest.Classes == 0 {
				mask = 0
				break
			}
			mask |= int(quest.Classes)
		}
		if classes := dbc.GetClassesFromClassMask(mask); len(classes) < len(dbc.Classes) {
			item.ClassAllowlist = classes
		}
	}
}

// The TOC's X- fields by key, without the "X-".
type questieStore map[string]string

func readQuestieStore(toc string) questieStore {
	store := questieStore{}
	for line := range strings.SplitSeq(toc, "\n") {
		if key, value, ok := strings.Cut(strings.TrimSuffix(line, "\r"), ": "); ok && strings.HasPrefix(key, "## X-") {
			store[strings.TrimPrefix(key, "## X-")] = value
		}
	}
	return store
}

var questieChunkHeader = regexp.MustCompile(`^~(\d+)~$`)

// The base64-decoded value of a key, false when the key is missing. A "~N~" value stands for the values of
// <key>-1 to <key>-N joined.
func (s questieStore) base64(key string) ([]byte, bool, error) {
	value, ok := s[key]
	if !ok {
		return nil, false, nil
	}
	if header := questieChunkHeader.FindStringSubmatch(value); header != nil {
		parts, _ := strconv.Atoi(header[1])
		var joined strings.Builder
		for i := 1; i <= parts; i++ {
			part, ok := s[key+"-"+strconv.Itoa(i)]
			if !ok {
				return nil, false, fmt.Errorf("%s declares %d parts but part %d is missing", key, parts, i)
			}
			joined.WriteString(part)
		}
		value = joined.String()
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", key, err)
	}
	return data, true, nil
}

// The CBOR value of a key, nil when the key is missing.
func (s questieStore) value(key string) (any, error) {
	data, ok, err := s.base64(key)
	if err != nil || !ok {
		return nil, err
	}
	value, err := decodeCBOR(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	return value, nil
}

type questieEntity struct {
	name  string
	store questieStore
	keys  map[string]int // Field names to indexes, from the keys table of the entity's meta file.
	ids   []int          // Every id the entity has, from <name>-IDS: a CBOR list, zlib compressed.
}

func newQuestieEntity(store questieStore, name, meta string) (*questieEntity, error) {
	keys, err := readQuestieKeys(meta)
	if err != nil {
		return nil, fmt.Errorf("%s meta: %w", name, err)
	}
	compressed, ok, err := store.base64(name + "-IDS")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("no %s-IDS", name)
	}
	ids, err := decodeQuestieIDs(compressed)
	if err != nil {
		return nil, fmt.Errorf("%s-IDS: %w", name, err)
	}
	return &questieEntity{name: name, store: store, keys: keys, ids: ids}, nil
}

func decodeQuestieIDs(compressed []byte) ([]int, error) {
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	value, err := decodeCBOR(data)
	if err != nil {
		return nil, err
	}
	return cborIDs(value)
}

// The scalar row of an id, nil when the entity has no such id. It is stored under <name>-<id>-S, as a map from field
// index or as a list when the indexes run from 1 without a gap.
func (e *questieEntity) row(id int) (*questieRow, error) {
	key := fmt.Sprintf("%s-%d", e.name, id)
	value, err := e.store.value(key + "-S")
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}
	row := &questieRow{store: e.store, key: key, fields: map[int64]any{}}
	switch value := value.(type) {
	case []any:
		for i, field := range value {
			row.fields[int64(i+1)] = field
		}
	case map[any]any:
		for index, field := range value {
			switch index := index.(type) {
			case int64:
				row.fields[index] = field
			case string:
				presence, ok := field.(int64)
				if index != "p" || !ok {
					return nil, fmt.Errorf("%s-S: %q = %v is not the presence bits", key, index, field)
				}
				row.presence = presence
			}
		}
	default:
		return nil, fmt.Errorf("%s-S: %v is not a row", key, value)
	}
	return row, nil
}

type questieRow struct {
	store    questieStore
	key      string
	fields   map[int64]any
	presence int64 // Bit index-1 is set for each table field the row has, each stored under <key>-<index>.
}

func (r *questieRow) text(index int) (string, error) {
	switch value := r.fields[int64(index)].(type) {
	case nil:
		return "", nil
	case string:
		return value, nil
	default:
		return "", fmt.Errorf("%s field %d: %v is not a string", r.key, index, value)
	}
}

func (r *questieRow) integer(index int) (int64, error) {
	switch value := r.fields[int64(index)].(type) {
	case nil:
		return 0, nil
	case int64:
		return value, nil
	default:
		return 0, fmt.Errorf("%s field %d: %v is not an integer", r.key, index, value)
	}
}

// The ids a table field holds, as parse reads the value stored under <key>-<index>, or none when the presence bits
// leave the field out.
func (r *questieRow) table(index int, parse func(any) ([]int, error)) ([]int, error) {
	if r.presence&(1<<(index-1)) == 0 {
		return nil, nil
	}
	key := fmt.Sprintf("%s-%d", r.key, index)
	value, err := r.store.value(key)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, fmt.Errorf("%s: no value", key)
	}
	ids, err := parse(value)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	return ids, nil
}

func (r *questieRow) ids(index int) ([]int, error) {
	return r.table(index, cborIDs)
}

func (r *questieRow) objectiveCreatures(index int) ([]int, error) {
	return r.table(index, func(value any) ([]int, error) { return cborObjectiveIDs(value, 1, "creature") })
}

func (r *questieRow) objectiveItems(index int) ([]int, error) {
	return r.table(index, func(value any) ([]int, error) { return cborObjectiveIDs(value, 3, "item") })
}

// The ids of one group of a quest's objectives. The field holds six positional groups (creature, object, item,
// reputation, kill credit, spell) as a list, or as a map from group number when groups are missing. Each creature or
// item entry is a list that opens with the id.
func cborObjectiveIDs(value any, number int, kind string) ([]int, error) {
	var group any
	switch value := value.(type) {
	case []any:
		if len(value) >= number {
			group = value[number-1]
		}
	case map[any]any:
		group = value[int64(number)]
	default:
		return nil, fmt.Errorf("%v is not the objectives", value)
	}
	if group == nil {
		return nil, nil
	}
	entries, ok := group.([]any)
	if !ok {
		return nil, fmt.Errorf("%v is not a list of %s objectives", group, kind)
	}
	ids := make([]int, 0, len(entries))
	for _, entry := range entries {
		fields, ok := entry.([]any)
		if !ok || len(fields) == 0 {
			return nil, fmt.Errorf("%v is not a %s objective", entry, kind)
		}
		id, ok := fields[0].(int64)
		if !ok {
			return nil, fmt.Errorf("%v is not a %s id", fields[0], kind)
		}
		ids = append(ids, int(id))
	}
	return ids, nil
}

func cborIDs(value any) ([]int, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%v is not a list", value)
	}
	ids := make([]int, len(list))
	for i, id := range list {
		number, ok := id.(int64)
		if !ok {
			return nil, fmt.Errorf("%v is not an id", id)
		}
		ids[i] = int(number)
	}
	return ids, nil
}

// A line that opens the keys table, so that a name ending in "keys" or a comment quoting it does not match.
var questieKeysTable = regexp.MustCompile(`(?m)^\s*keys = \{`)

// The field names and indexes of a meta file's table `keys = { ['name'] = 1, -- comment ... }`.
func readQuestieKeys(meta string) (map[string]int, error) {
	start := questieKeysTable.FindStringIndex(meta)
	if start == nil {
		return nil, fmt.Errorf("no keys table")
	}
	p := &luaParser{src: meta, pos: start[1]}
	keys := map[string]int{}
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			return nil, p.errorf("unclosed table")
		}
		if p.src[p.pos] == '}' {
			return keys, nil
		}
		if err := p.expect('['); err != nil {
			return nil, err
		}
		name, err := p.string()
		if err != nil {
			return nil, err
		}
		if err := p.expect(']'); err != nil {
			return nil, err
		}
		if err := p.expect('='); err != nil {
			return nil, err
		}
		index, err := p.index()
		if err != nil {
			return nil, err
		}
		keys[name] = index
		p.skipSpace()
		if p.pos < len(p.src) && p.src[p.pos] == ',' {
			p.pos++
		} else if p.pos >= len(p.src) || p.src[p.pos] != '}' {
			return nil, p.errorf("expected , or }")
		}
	}
}

// Reads the Lua a keys table holds: quoted strings without escapes, field indexes and -- comments to the end of the
// line.
type luaParser struct {
	src string
	pos int
}

func (p *luaParser) errorf(format string, args ...any) error {
	return fmt.Errorf("offset %d: %s", p.pos, fmt.Sprintf(format, args...))
}

func (p *luaParser) skipSpace() {
	for p.pos < len(p.src) {
		switch {
		case strings.HasPrefix(p.src[p.pos:], "--"):
			if end := strings.IndexByte(p.src[p.pos:], '\n'); end >= 0 {
				p.pos += end + 1
			} else {
				p.pos = len(p.src)
			}
		case strings.IndexByte(" \t\r\n", p.src[p.pos]) >= 0:
			p.pos++
		default:
			return
		}
	}
}

func (p *luaParser) expect(c byte) error {
	p.skipSpace()
	if p.pos >= len(p.src) || p.src[p.pos] != c {
		return p.errorf("expected %q", c)
	}
	p.pos++
	return nil
}

func (p *luaParser) string() (string, error) {
	p.skipSpace()
	if p.pos >= len(p.src) || (p.src[p.pos] != '\'' && p.src[p.pos] != '"') {
		return "", p.errorf("expected a string")
	}
	quote := p.src[p.pos]
	end := strings.IndexByte(p.src[p.pos+1:], quote)
	if end < 0 {
		return "", p.errorf("unclosed string")
	}
	text := p.src[p.pos+1 : p.pos+1+end]
	if strings.ContainsAny(text, "\\\n") {
		return "", p.errorf("escape or newline in string %q", text)
	}
	p.pos += end + 2
	return text, nil
}

// A field index, from 1 to 63 so that it has a presence bit.
func (p *luaParser) index() (int, error) {
	p.skipSpace()
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
	}
	index, err := strconv.Atoi(p.src[start:p.pos])
	if err != nil || index < 1 || index > 63 {
		return 0, p.errorf("bad field index %q", p.src[start:p.pos])
	}
	return index, nil
}
