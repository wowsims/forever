package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/wowsims/forever/sim"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	_ "github.com/wowsims/forever/sim/encounters" // Needed for preset encounters.
	"github.com/wowsims/forever/tools"
	"github.com/wowsims/forever/tools/database"
	"github.com/wowsims/forever/tools/database/dbc"
	googleProto "google.golang.org/protobuf/proto"
)

// To do a full re-scrape, delete the previous output file first.
// go run ./tools/database/gen_db -outDir=assets -gen=atlasloot
// go run ./tools/database/gen_db -outDir=assets -gen=sources -latest
// go run ./tools/database/gen_db -outDir=assets -gen=db
// go run ./tools/database/gen_db -outDir=assets -gen=tooltips

var outDir = flag.String("outDir", "assets", "Path to output directory for writing generated .go files.")
var genAsset = flag.String("gen", "", "Asset to generate. Valid values are 'db', 'tooltips', 'atlasloot', 'sources' and 'go-to-ts'")
var dbPath = flag.String("dbPath", "./tools/database/wowsims.db", "Location of the wowsims.db file produced by tools/db2tool")
var latest = flag.Bool("latest", false, "With -gen=sources, take the newest QuestieDB release and AllTheThings commit in place of the pinned ones")
var classes = flag.String("classes", "", "Write the talent files of these classes only (comma-separated package names, all or none, as gen_spelldata -classes); the item database is always written")

func main() {
	flag.Parse()

	database.DatabasePath = *dbPath

	if *outDir == "" {
		panic("outDir flag is required!")
	}

	dbDir := fmt.Sprintf("%s/database", *outDir)
	inputsDir := fmt.Sprintf("%s/db_inputs", *outDir)
	talentTreesDir = fmt.Sprintf("%s/../../ui/sim/talents/trees", inputsDir)

	if *genAsset == "go-to-ts" {
		if err := database.GenerateCharacterConstantsTSFile(); err != nil {
			log.Fatalf("failed to generate capabilities TS file: %v", err)
		}
		if err := database.GenerateBulkSimConstantsTSFile(); err != nil {
			log.Fatalf("failed to generate bulk sim constants TS file: %v", err)
		}
		if err := database.GenerateBulkSimTuningConstantsTSFile(); err != nil {
			log.Fatalf("failed to generate bulk sim tuning constants TS file: %v", err)
		}
		if err := database.GenerateSimTablesTSFile(); err != nil {
			log.Fatalf("failed to generate sim tables TS file: %v", err)
		}
		if err := database.GenerateRoundsConstantsTSFile(); err != nil {
			log.Fatalf("failed to generate rounds constants TS file: %v", err)
		}
		return
	} else if *genAsset == "atlasloot" {
		helper, err := database.NewDBHelper()
		if err != nil {
			log.Fatalf("failed to initialize database: %v", err)
		}
		defer helper.Close()

		db := database.ReadAtlasLootData(helper)
		db.WriteJson(fmt.Sprintf("%s/atlasloot_db.json", inputsDir))
		return
	} else if *genAsset == "sources" {
		helper, err := database.NewDBHelper()
		if err != nil {
			log.Fatalf("failed to initialize database: %v", err)
		}
		defer helper.Close()

		placement, err := database.LoadNpcPlacement(helper)
		if err != nil {
			log.Fatalf("failed to load the NPC placement: %v", err)
		}
		if err := database.UpdateSources(inputsDir, placement, *latest); err != nil {
			log.Fatalf("item sources: %v", err)
		}
		return
	} else if *genAsset == "tooltips" {
		// The tooltips alone, which -gen=db writes too: the parser reads the spells, their effects and the enchants
		// from the game files database the overrides have run on, and the item sell prices need the price tables.
		helper, err := database.NewDBHelper()
		if err != nil {
			log.Fatalf("failed to initialize database: %v", err)
		}
		defer helper.Close()
		if err := database.RequireItemPriceTables(helper); err != nil {
			log.Fatalf("%v", err)
		}
		if err := database.RunOverrides(helper, "tools/database/overrides"); err != nil {
			log.Fatalf("failed to run overrides: %v", err)
		}
		var g errgroup.Group
		writeDBCInputs(&g, helper, inputsDir)
		g.Go(func() error { _, err := database.LoadAndWriteConsumables(helper, inputsDir); return err })
		if err := g.Wait(); err != nil {
			log.Fatalf("failed to write the game files tables: %v", err)
		}
		db := database.ReadDatabaseFromJson(tools.ReadFile(fmt.Sprintf("%s/db.json", dbDir)))
		leftovers := database.ReadDatabaseFromJson(tools.ReadFile(fmt.Sprintf("%s/leftover_db.json", dbDir)))
		writeTooltips(helper, dbc.GetDBC(), dbDir, inputsDir, db.ToUIProto(), leftovers.ToUIProto())
		return
	} else if *genAsset != "db" {
		panic("Invalid gen value")
	}
	helper, err := database.NewDBHelper()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer helper.Close()

	only, behind, err := database.ResolveSpellDataGroups(helper, *classes, false, true)
	if err != nil {
		log.Fatalf("spell data groups: %v", err)
	}
	for _, line := range behind {
		fmt.Fprintf(os.Stderr, "talent files kept, not ported: %s\n", line)
	}

	// The item database and the talent files of the groups taken are written from the database, so one
	// behind the committed inputs in hotfixes would drop the items and talents only a hotfix adds.
	if err := database.RequireCommittedHotfixes(helper, only); err != nil {
		log.Fatalf("hotfixes: %v", err)
	}
	if err := database.RequireItemPriceTables(helper); err != nil {
		log.Fatalf("%v", err)
	}

	if err := database.RunOverrides(helper, "tools/database/overrides"); err != nil {
		log.Fatalf("failed to run overrides: %v", err)
	}

	// The extractions below only read the (post-override) database and write
	// disjoint files, so they run concurrently.
	var (
		consumables     []dbc.Consumable
		dropSources     map[int][]*proto.DropSource
		names           map[int]string
		craftingSources map[int][]*proto.CraftedSource
		repSources      map[int][]*proto.RepSource
		factionNames    map[int32]string
		atlaslootDB     *database.WowDatabase
		questieDB       *database.WowDatabase
		allTheThingsDB  *database.WowDatabase
		questieQuests   map[int32]*database.QuestieQuest
		raidZoneMaps    map[int32]int32
		spellReagents   map[int32][]int32
		spellRecipes    map[int32][]int32
		learnedSpells   map[int32]int32
		dungeonZones    map[int32]bool
		areaNames       map[int32]string
		setListedItems  map[int32]bool
		tierTokenPieces map[int32][]int32
		iconsMap        map[int]string
		icons           map[int]database.SpellIcon
	)
	var g errgroup.Group
	writeDBCInputs(&g, helper, inputsDir)
	g.Go(func() (err error) { consumables, err = database.LoadAndWriteConsumables(helper, inputsDir); return })
	g.Go(func() (err error) {
		dropSources, names, err = database.LoadAndWriteDropSources(helper, inputsDir)
		return
	})
	g.Go(func() (err error) { icons, err = database.LoadSpellIcons(helper); return })
	g.Go(func() error { craftingSources = database.LoadCraftedItems(helper); return nil })
	g.Go(func() (err error) { repSources, factionNames, err = database.LoadRepItems(helper); return })
	g.Go(func() error {
		//Todo: See if we cant get rid of these as well
		atlaslootDB = database.ReadDatabaseFromJson(tools.ReadFile(fmt.Sprintf("%s/atlasloot_db.json", inputsDir)))
		return nil
	})
	g.Go(func() error {
		questieDB = database.ReadDatabaseFromJson(tools.ReadFile(fmt.Sprintf("%s/%s", inputsDir, database.QuestieFile)))
		questieQuests = database.ReadQuestieQuests(fmt.Sprintf("%s/%s", inputsDir, database.QuestieQuestsFile))
		return nil
	})
	g.Go(func() error {
		allTheThingsDB = database.ReadDatabaseFromJson(tools.ReadFile(fmt.Sprintf("%s/%s", inputsDir, database.AllTheThingsFile)))
		return nil
	})
	g.Go(func() (err error) { raidZoneMaps, err = database.LoadRaidZoneMaps(helper); return })
	g.Go(func() (err error) { spellReagents, err = database.LoadSpellReagents(helper); return })
	g.Go(func() (err error) { spellRecipes, err = database.LoadSpellRecipes(helper); return })
	g.Go(func() (err error) { learnedSpells, err = database.LoadLearnedSpells(helper); return })
	g.Go(func() (err error) { dungeonZones, err = database.LoadDungeonZoneIDs(helper); return })
	g.Go(func() (err error) { areaNames, err = database.LoadAreaTableNames(helper); return })
	g.Go(func() (err error) { setListedItems, err = database.LoadItemSetListedItems(helper); return })
	g.Go(func() (err error) { tierTokenPieces, err = database.LoadTierTokenPieces(helper); return })
	g.Go(func() (err error) { iconsMap, err = database.LoadArtTexturePaths(database.ListfilePath); return })
	if err := g.Wait(); err != nil {
		panic(fmt.Sprintf("Error loading DBC data %v", err))
	}

	raidZones := core.MapMap(raidZoneMaps, func(zone, _ int32) (int32, bool) { return zone, true })
	raidBossDrops, err := database.ResolveRaidBossDrops(tierTokenPieces)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.AddRaidBossDrops(atlaslootDB, raidBossDrops); err != nil {
		log.Fatal(err)
	}
	pruneAtlasLootDrops(atlaslootDB, raidZones, areaNames)
	for _, sources := range []*database.WowDatabase{questieDB, allTheThingsDB} {
		database.PruneZonelessSources(sources, raidZones, dungeonZones, areaNames)
		database.ApplyQuestZones(sources, questieQuests, areaNames)
	}

	// The presets carry the tables this binary was built with, so they take the rows just read.
	expectedStatMods, err := database.LoadExpectedStatMods(helper)
	if err != nil {
		log.Fatalf("failed to load the ExpectedStatMod rows: %v", err)
	}
	if err := core.RetunePresets(expectedStatMods.Mods, expectedStatMods.MapDifficulty); err != nil {
		log.Fatalf("failed to tune the preset targets: %v", err)
	}
	if err := database.GenerateExpectedStatModsFile(expectedStatMods); err != nil {
		log.Fatalf("failed to generate the ExpectedStatMod tables: %v", err)
	}

	db := database.NewWowDatabase()
	db.Encounters = core.PresetEncounters

	var instance = dbc.GetDBC()
	instance.LoadSpellScaling()
	instance.LoadShieldBlockValues()
	database.GenerateProtos(instance, db, only)

	processItems(instance, iconsMap, names, dropSources, craftingSources, repSources, db)

	for _, enchant := range instance.Enchants {
		parsed := enchant.ToProto()

		if parsed.Icon == "" {
			parsed.Icon = strings.ToLower(database.GetIconName(iconsMap, enchant.FDID))
		}
		if !enchant.IsLive {
			nonLiveEnchants[database.EnchantToDBKey(parsed)] = struct{}{}
		}
		db.MergeEnchant(parsed)
	}

	for _, atlaslootItem := range atlaslootDB.Items {
		if dbItem, ok := db.Items[atlaslootItem.Id]; ok {
			atlaslootItem.Sources = database.AtlasLootSourcesBeside(dbItem.Sources, atlaslootItem.Sources)
			db.MergeItem(atlaslootItem)
		}
	}
	// An enchant's formula is no item of the database.
	enchantItems := map[int32]bool{}
	for _, enchant := range db.Enchants {
		enchantItems[enchant.ItemId] = true
		for _, id := range enchant.RecipeItemIds {
			enchantItems[id] = true
		}
	}
	for _, boss := range raidBossDrops {
		for _, id := range boss.Items {
			if db.Items[id] == nil && !enchantItems[id] {
				log.Fatalf("overrides.RaidBossDrops: the database holds no item %d, listed under %s in zone %d", id, boss.Name, boss.Zone)
			}
		}
	}
	database.AppendQuestieSources(db, questieDB)
	database.FillAllTheThingsSources(db, allTheThingsDB)
	if err := database.CheckLinksAllTheThingsHolds(db, allTheThingsDB); err != nil {
		log.Fatal(err)
	}

	consumableRoutes := map[int]*database.ConsumableRouting{}
	for _, consumable := range consumables {
		routing := database.RouteConsumable(&consumable, instance)
		consumableRoutes[consumable.Id] = routing
		if !database.ShipsConsumable(routing) {
			continue
		}
		db.MergeConsumable(database.ShippedConsumable(&consumable, routing, instance))
	}

	for _, consumable := range database.ConsumableOverrides {
		db.MergeConsumable(consumable)
	}
	if err := database.AddUnparsedStats(db); err != nil {
		log.Fatalf("failed to add the stats the parse leaves out: %v", err)
	}
	if err := database.AddPotionClasses(db); err != nil {
		log.Fatalf("failed to classify the potions: %v", err)
	}

	db.MergeItems(database.ItemOverrides)
	database.ApplyItemSetClasses(db)
	database.ApplyQuestClasses(db, questieQuests)
	db.MergeEnchants(database.EnchantOverrides)
	ApplyGlobalFilters(db)
	database.DropObsoleteDungeonSetPieces(db, setListedItems)
	database.AddConsumableIcons(db, consumables, instance, iconsMap)
	// The PvP source follows from the item's name, so the names must be final here.
	for _, item := range db.Items {
		database.InferPvpSource(item, allTheThingsDB)
	}
	sourceInputs := database.ItemSourceInputs{
		Crafted:      craftingSources,
		Rep:          repSources,
		Atlas:        atlaslootDB,
		Questie:      questieDB,
		AllTheThings: allTheThingsDB,
		Learned:      learnedSpells,
	}
	database.AddEnchantSources(db.Enchants, sourceInputs)
	if err := database.CheckEnchantTrainers(db.Enchants, sourceInputs); err != nil {
		log.Fatal(err)
	}
	// Only db.json's items and enchants take a stamp, so the rule reads them alone.
	addedItems, addedEnchants := database.AddedSinceFirstImport(fmt.Sprintf("%s/item_first_seen.json", dbDir), database.FirstSeenSubjects{
		Items:    core.FilterMap(db.Items, simmableItemFilter),
		Enchants: core.FilterMap(db.Enchants, simmableEnchantFilter),
	})
	database.InferPhases(db, database.PhaseInputs{
		Sources:       database.PhaseSources(sourceInputs),
		Reagents:      spellReagents,
		Recipes:       spellRecipes,
		Quests:        questieQuests,
		RaidMaps:      raidZoneMaps,
		AddedItems:    addedItems,
		AddedEnchants: addedEnchants,
	})
	database.RemoveDropsNotInForever(db)
	database.RemoveOriginalRankGearVendors(db)
	leftovers := db.Clone()
	ApplyNonSimmableFilters(leftovers)
	applyRepSources(leftovers, factionNames)
	leftovers.WriteBinaryAndJson(fmt.Sprintf("%s/leftover_db.bin", dbDir), fmt.Sprintf("%s/leftover_db.json", dbDir))
	ApplySimmableFilters(db)

	database.GenerateItemEffects(instance, db)
	database.GenerateEnchantEffects(instance, db)
	if err := database.GenerateConsumableRegistrations(instance, db, consumableRoutes); err != nil {
		log.Fatalf("failed to generate the consumable registrations: %v", err)
	}
	if err := database.GenerateConsumablesTSFile(db); err != nil {
		log.Fatalf("failed to generate the consumables TS file: %v", err)
	}
	generatedSets, err := database.GenerateSetBonuses(instance, db)
	if err != nil {
		log.Fatalf("failed to generate the set bonuses: %v", err)
	}
	if err := database.GenerateItemGuardians(instance, db); err != nil {
		log.Fatalf("failed to generate the item guardians: %v", err)
	}
	knownRates, unvalidatedRates, err := database.GenerateMissingEffectsFile(instance, db, generatedSets)
	if err != nil {
		log.Fatalf("failed to generate the missing effects TS file: %v", err)
	}
	database.StampProcRates(db, knownRates, unvalidatedRates)
	database.GenerateItemEffectRandomPropPoints(instance, db)

	// Disbabled due to duplicate SpellIDs
	// Our enchants already have the icon saved so this is redundant
	// for _, enchant := range db.Enchants {
	// 	if enchant.ItemId != 0 {
	// 		db.AddItemIcon(enchant.ItemId, enchant.Icon, enchant.Name)
	// 	}
	// 	if enchant.SpellId != 0 {
	// 		db.AddSpellIcon(enchant.SpellId, enchant.Icon, enchant.Name)
	// 	}
	// }

	for _, consume := range db.Consumables {
		if len(consume.EffectIds) > 0 {
			for _, se := range consume.EffectIds {
				effect := instance.SpellEffectsById[int(se)]
				db.MergeEffect(effect.ToProto())
			}
		}
	}

	for _, item := range db.Items {
		for _, id := range item.RandomSuffixOptions {
			if _, exists := db.RandomSuffixes[id]; !exists {
				db.RandomSuffixes[id] = instance.RandomSuffix[int(id)].ToProto()
			}
		}
	}

	addSpellIcons(db, database.SharedSpellsIcons, icons, iconsMap)

	for _, group := range GetAllTalentSpellIds(&inputsDir) {
		addSpellIcons(db, group, icons, iconsMap)
	}

	for _, group := range GetAllRotationSpellIds() {
		addSpellIcons(db, group, icons, iconsMap)
	}

	craftedSpellIds := []int32{}
	for _, item := range db.Items {
		for _, source := range item.Sources {
			if crafted := source.GetCrafted(); crafted != nil {
				craftedSpellIds = append(craftedSpellIds, crafted.SpellId)

				// Manual override for epic crafted items with crafting requirement
				if item.BindType == proto.BindType_BindTypeOnPickup && item.Quality == proto.ItemQuality_ItemQualityEpic && item.RequiredProfession == proto.Profession_ProfessionUnknown {
					item.RequiredProfession = crafted.Profession
				}
			}
		}
	}
	addSpellIcons(db, craftedSpellIds, icons, iconsMap)

	// An enchant that names no item shows the first spell that applies it.
	itemlessEnchantSpellIds := []int32{}
	for _, enchant := range db.Enchants {
		if enchant.ItemId == 0 && len(enchant.ApplySpellIds) > 0 {
			itemlessEnchantSpellIds = append(itemlessEnchantSpellIds, enchant.ApplySpellIds[0])
		}
	}
	addSpellIcons(db, itemlessEnchantSpellIds, icons, iconsMap)

	database.LoadAndWriteEnchantDescriptions("assets/enchants/descriptions.json", db, instance)

	atlasDBProto := atlaslootDB.ToUIProto()
	db.MergeZones(atlasDBProto.Zones)
	db.MergeNpcs(atlasDBProto.Npcs)
	// The UI looks up every zone and NPC in db.json, the leftovers' as well.
	database.AddSourceZonesAndNpcs(db, db, areaNames, questieDB, allTheThingsDB)
	database.AddSourceZonesAndNpcs(db, leftovers, areaNames, questieDB, allTheThingsDB)
	if err := database.LoadZoneAreas(db, helper); err != nil {
		log.Fatal(err)
	}
	database.AddQuestZones(db, db, areaNames)
	database.AddQuestZones(db, leftovers, areaNames)
	if err := database.LoadZoneInstanceTypes(db, helper); err != nil {
		log.Fatal(err)
	}
	if err := database.LoadZoneParents(db, helper); err != nil {
		log.Fatal(err)
	}
	database.InheritZoneAreas(db)
	database.ExpandZoneStats(db)
	applyRepSources(db, factionNames)
	db.WriteBinaryAndJson(fmt.Sprintf("%s/db.bin", dbDir), fmt.Sprintf("%s/db.json", dbDir))
	database.UpdateItemFirstSeen(fmt.Sprintf("%s/item_first_seen.json", dbDir), database.FirstSeenSubjects{Items: db.Items, Enchants: db.Enchants}, time.Now().Unix())
	writeTooltips(helper, instance, dbDir, inputsDir, db.ToUIProto(), leftovers.ToUIProto())
}

func writeTooltips(helper *database.DBHelper, instance *dbc.DBC, dbDir string, inputsDir string, databases ...*proto.UIDatabase) {
	talents, err := database.LoadTalents(helper)
	if err != nil {
		log.Fatalf("failed to load the talents: %v", err)
	}
	treeTalents := map[int32]int32{}
	for _, class := range talentClasses {
		for _, tree := range loadTalentTrees(fmt.Sprintf("%s/%s.json", talentTreesDir, class)) {
			for _, talent := range tree.Talents {
				treeTalents[int32(talent.SpellID)] = int32(talent.MaxPoints)
			}
		}
	}
	if err := database.WriteTooltips(fmt.Sprintf("%s/tooltips.json", dbDir), helper, instance, treeTalents, talents, databases...); err != nil {
		log.Fatalf("failed to write the spell tooltips: %v", err)
	}
}

// The game files tables dbc.GetDBC reads, written under inputsDir/dbc in g. The consumables are not among them:
// each caller loads those itself.
func writeDBCInputs(g *errgroup.Group, helper *database.DBHelper, inputsDir string) {
	g.Go(func() error { _, err := database.LoadAndWriteRawRandomSuffixes(helper, inputsDir); return err })
	g.Go(func() error {
		_, err := database.LoadAndWriteRawItems(helper, database.SimItemFilter(core.CharacterLevel), inputsDir)
		return err
	})
	g.Go(func() error { _, err := database.LoadAndWriteRandomPropAllocations(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteRawEnchants(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteRawSpellEffects(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemDamageTables(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemArmorTotal(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemArmorQuality(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemArmorShield(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteArmorLocation(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemEffects(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteItemSetSpells(helper, inputsDir); return err })
	g.Go(func() error { _, err := database.LoadAndWriteSpells(helper, inputsDir); return err })
}

// Drop sources from NPCs that are not in Forever although their zone is.
var dropNpcsNotInForever = map[int32]bool{
	36296: true, // Apothecary Hummel, Shadowfang Keep.
}

// pruneAtlasLootDrops removes the zones, NPCs and drop sources of AtlasLoot that are not in the game files or
// are in dropNpcsNotInForever, sets the remaining drops to Raid in a raid zone and Dungeon elsewhere, and
// removes the exact duplicates this leaves. The NPCs of database.DropZonesNotInForever go as well. Their drops stay
// until the phases are set.
func pruneAtlasLootDrops(atlas *database.WowDatabase, raidZones map[int32]bool, areaNames map[int32]string) {
	maps.DeleteFunc(atlas.Zones, func(id int32, _ *proto.UIZone) bool { return areaNames[id] == "" })
	maps.DeleteFunc(atlas.Npcs, func(id int32, npc *proto.UINPC) bool {
		return areaNames[npc.ZoneId] == "" || database.DropZonesNotInForever[npc.ZoneId] || dropNpcsNotInForever[id]
	})
	for _, item := range atlas.Items {
		var drops []*proto.DropSource
		item.Sources = core.FilterSlice(item.Sources, func(source *proto.UIItemSource) bool {
			drop := source.GetDrop()
			if drop == nil {
				return true
			}
			if areaNames[drop.ZoneId] == "" || dropNpcsNotInForever[drop.NpcId] {
				return false
			}
			drop.Difficulty = database.ParseDungeonDifficulty(raidZones[drop.ZoneId])
			if slices.ContainsFunc(drops, func(seen *proto.DropSource) bool { return googleProto.Equal(seen, drop) }) {
				return false
			}
			drops = append(drops, drop)
			return true
		})
	}
}

func applyRepSources(db *database.WowDatabase, factionNames map[int32]string) {
	for _, item := range db.Items {
		sides := make(map[proto.Faction]bool)
		for _, source := range item.Sources {
			if rep := source.GetRep(); rep != nil {
				db.MergeFaction(&proto.UIFaction{Id: rep.RepFactionId, Name: factionNames[rep.RepFactionId]})
				sides[rep.FactionId] = true
			}
		}
		// A side's restriction holds only when every rep source names that side.
		if len(sides) == 1 && !sides[proto.Faction_Unknown] {
			for side := range sides {
				item.FactionRestriction = database.AtlasLootFactionRestrictions[side]
			}
		}
	}
	for _, enchant := range db.Enchants {
		for _, source := range enchant.Sources {
			if rep := source.GetRep(); rep != nil {
				db.MergeFaction(&proto.UIFaction{Id: rep.RepFactionId, Name: factionNames[rep.RepFactionId]})
			}
		}
	}
}

func processItems(instance *dbc.DBC,
	iconsMap map[int]string,
	names map[int]string,
	dropSources map[int][]*proto.DropSource,
	craftingSources map[int][]*proto.CraftedSource,
	repSources map[int][]*proto.RepSource,
	db *database.WowDatabase) {
	// Crafted tier pieces share their names with raid pieces and carry their own name description.
	type itemSourceKey struct {
		name        string
		description string
	}
	sourceMap := make(map[itemSourceKey][]*proto.UIItemSource, len(instance.Items))
	parsedItems := make([]*proto.UIItem, 0, len(instance.Items))

	sortedItemKeys := slices.Sorted(maps.Keys(instance.Items))
	sortedItems := make([]dbc.Item, len(instance.Items))
	for i, k := range sortedItemKeys {
		sortedItems[i] = instance.Items[k]
	}

	for _, item := range sortedItems {
		if item.Flags2&0x10 != 0 && (item.StatAlloc[0] > 0 && item.StatAlloc[0] < 600) {
			continue
		}
		if _, allowed := database.ItemAllowList[int32(item.Id)]; item.Flags0.Has(dbc.DEPRECATED) && !allowed {
			continue
		}
		parsed := item.ToUIItem()
		if parsed.Icon == "" {
			parsed.Icon = strings.ToLower(database.GetIconName(iconsMap, item.FDID))
		}

		drops := dropSources[int(item.Id)]
		if drops != nil {
			sources := make([]*proto.UIItemSource, 0, len(drops))
			for _, drop := range drops {
				sources = append(sources, &proto.UIItemSource{
					Source: &proto.UIItemSource_Drop{Drop: drop},
				})
				db.MergeZone(&proto.UIZone{Id: drop.ZoneId, Name: names[int(drop.ZoneId)]})
				db.MergeNpc(&proto.UINPC{Id: drop.NpcId, Name: drop.OtherName, ZoneId: drop.ZoneId})
			}
			parsed.Sources = sources
		}

		crafted := craftingSources[int(item.Id)]
		if crafted != nil {
			sources := make([]*proto.UIItemSource, 0, len(crafted))
			for _, craft := range crafted {
				sources = append(sources, &proto.UIItemSource{
					Source: &proto.UIItemSource_Crafted{Crafted: craft},
				})
			}
			parsed.Sources = sources
		}

		rep := repSources[int(item.Id)]
		if rep != nil {
			sources := make([]*proto.UIItemSource, 0, len(rep))
			for _, repItem := range rep {
				sources = append(sources, &proto.UIItemSource{
					Source: &proto.UIItemSource_Rep{Rep: repItem},
				})
			}
			parsed.Sources = append(parsed.Sources, sources...)
		}
		if len(parsed.Sources) > 0 {
			sourceMap[itemSourceKey{parsed.Name, parsed.NameDescription}] = parsed.Sources
		}

		parsedItems = append(parsedItems, parsed)
	}

	for _, parsed := range parsedItems {
		if len(parsed.Sources) == 0 {
			parsed.Sources = sourceMap[itemSourceKey{parsed.Name, parsed.NameDescription}]
		}
	}
	db.MergeItems(parsedItems)
}

// Filters out entities which shouldn't be included anywhere.
func ApplyGlobalFilters(db *database.WowDatabase) {
	db.Items = core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		if _, ok := database.ItemAllowList[item.Id]; ok {
			return true
		}
		if _, ok := database.ItemDenyList[item.Id]; ok {
			return false
		}
		if len(item.ScalingOptions) <= 0 {
			return false
		}
		if item.ScalingOptions[0].Ilvl > core.MaxIlvl {
			return false
		}
		for _, pattern := range database.DenyListNameRegexes {
			if pattern.MatchString(item.Name) {
				return false
			}
		}
		return true
	})

	// There is an 'unavailable' version of every naxx set, e.g. https://www.wowhead.com/mop-classic/item=43728/bonescythe-gauntlets
	heroesItems := core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		return strings.HasPrefix(item.Name, "Heroes' ")
	})
	db.Items = core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		nameToMatch := "Heroes' " + item.Name
		for _, heroItem := range heroesItems {
			if heroItem.Name == nameToMatch {
				return false
			}
		}
		return true
	})

	// There is an 'unavailable' version of many t8 set pieces, e.g. https://www.wowhead.com/mop-classic/item=46235/darkruned-gauntlets
	valorousItems := core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		return strings.HasPrefix(item.Name, "Valorous ")
	})
	db.Items = core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		nameToMatch := "Valorous " + item.Name
		for _, item := range valorousItems {
			if item.Name == nameToMatch {
				return false
			}
		}
		return true
	})

	// There is an 'unavailable' version of many t9 set pieces, e.g. https://www.wowhead.com/mop-classic/item=48842/thralls-hauberk
	triumphItems := core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		return strings.HasSuffix(item.Name, "of Triumph")
	})
	db.Items = core.FilterMap(db.Items, func(_ int32, item *proto.UIItem) bool {
		nameToMatch := item.Name + " of Triumph"
		for _, item := range triumphItems {
			if item.Name == nameToMatch {
				return false
			}
		}
		return true
	})

	database.DropLowerSameNameSets(db)

	db.ItemIcons = core.FilterMap(db.ItemIcons, func(_ int32, icon *proto.IconData) bool {
		return icon.Name != "" && icon.Icon != ""
	})
	db.SpellIcons = core.FilterMap(db.SpellIcons, func(_ int32, icon *proto.IconData) bool {
		return icon.Name != "" && icon.Icon != "" && icon.Id != 0
	})

	db.Enchants = core.FilterMap(db.Enchants, func(_ database.EnchantDBKey, enchant *proto.UIEnchant) bool {
		return database.KeepEnchant(enchant)
	})

	db.Consumables = core.FilterMap(db.Consumables, func(_ int32, consumable *proto.Consumable) bool {
		return database.KeepConsumable(consumable)
	})
}

// Filters out entities which shouldn't be included in the sim.
func ApplySimmableFilters(db *database.WowDatabase) {
	db.Items = core.FilterMap(db.Items, simmableItemFilter)
	db.Enchants = core.FilterMap(db.Enchants, simmableEnchantFilter)
}

func ApplyNonSimmableFilters(db *database.WowDatabase) {
	db.Items = core.FilterMap(db.Items, func(id int32, item *proto.UIItem) bool {
		return !simmableItemFilter(id, item)
	})
	db.Enchants = core.FilterMap(db.Enchants, func(id database.EnchantDBKey, enchant *proto.UIEnchant) bool {
		return !simmableEnchantFilter(id, enchant)
	})
	// db.json ships every consumable and its icon.
	for id := range db.Consumables {
		delete(db.ItemIcons, id)
	}
	db.Consumables = map[int32]*proto.Consumable{}
}
func simmableItemFilter(_ int32, item *proto.UIItem) bool {
	if _, ok := database.ItemAllowList[item.Id]; ok {
		return true
	}

	if item.Quality < proto.ItemQuality_ItemQualityUncommon {
		return false
	} else if item.Quality == proto.ItemQuality_ItemQualityArtifact {
		return false
	} else if item.Quality >= proto.ItemQuality_ItemQualityHeirloom {
		return false
	}
	if item.ScalingOptions[0].Ilvl == 0 {
		fmt.Printf("Missing ilvl: %s\n", item.Name)
	}
	// A green below the item effect floor is leveling gear, and the ones a level 60 character wears are in
	// ItemAllowList. Rares and epics stay at every level.
	if item.Quality < proto.ItemQuality_ItemQualityRare && item.ScalingOptions[0].Ilvl < core.MinEffectItemLevel {
		return false
	}

	return true
}

var nonLiveEnchants = map[database.EnchantDBKey]struct{}{}

func simmableEnchantFilter(key database.EnchantDBKey, enchant *proto.UIEnchant) bool {
	if slices.Contains(database.EnchantAllowList, enchant.EffectId) {
		return true
	}
	if _, ok := database.EnchantDenyList[enchant.EffectId]; ok {
		return false
	}
	if _, ok := nonLiveEnchants[key]; ok {
		return false
	}
	// TODO: Refine this filter to better capture simmable enchants based on effect ID and item ID ranges.
	// return enchant.EffectId > 1000 && (enchant.ItemId == 0 || enchant.ItemId > 20000 || enchant.ItemId == 18283)
	return true
}

func loadTalentTrees(path string) []database.TalentTabConfig {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to load talent json file: %s", err)
	}
	var trees []database.TalentTabConfig
	if err := json.Unmarshal(data, &trees); err != nil {
		log.Fatalf("failed to parse talent json %s: %s", path, err)
	}
	return trees
}

func getSpellIdsFromTalentJson(infile *string) []int32 {
	spellIds := make([]int32, 0)
	for _, tree := range loadTalentTrees(*infile) {
		for _, talent := range tree.Talents {
			spellIds = append(spellIds, int32(talent.SpellID))
		}
	}
	return spellIds
}

var talentTreesDir string

// The talent string GetAllRotationSpellIds registers each spec with, to reach the rotation
// spells whose icons the database needs: every talent of the class at its maximum. An
// unmodelled talent returns rather than panics, so a maxed build registers every ability a
// talent grants.
func rotationTalentsString(class string) string {
	return database.MaxedTalentsString(loadTalentTrees(fmt.Sprintf("%s/%s.json", talentTreesDir, class)))
}

// The classes with a talent tree file under talentTreesDir, by file name.
var talentClasses = []string{"druid", "hunter", "mage", "paladin", "priest", "rogue", "shaman", "warlock", "warrior"}

func GetAllTalentSpellIds(inputsDir *string) map[string][]int32 {
	talentsDir := talentTreesDir

	ret_db := make(map[string][]int32, 0)

	for _, class := range talentClasses {
		specPath := fmt.Sprintf("%s/%s.json", talentsDir, class)
		ret_db[class] = getSpellIdsFromTalentJson(&specPath)
	}

	return ret_db

}

// Returns nil rather than dying when the spec cannot be built. Every class has abilities
// still stubbed as panic("To be implemented"), and building an agent runs its registrars,
// so a stubbed spec takes the whole database build down with it.
func CreateTempAgent(r *proto.Raid) (agent core.Agent) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Fprintf(os.Stderr, "[rotation] spec skipped: %v\n%s\n", err, debug.Stack())
			agent = nil
		}
	}()

	encounter := core.MakeSingleTargetEncounter(0.0)
	env, _, _ := core.NewEnvironment(r, encounter, false, false)
	return env.Raid.Parties[0].Players[0]
}

type RotContainer struct {
	Name string
	Raid *proto.Raid
}

func GetAllRotationSpellIds() map[string][]int32 {
	sim.RegisterAll()

	rotMapping := []RotContainer{
		// Druid
		{Name: "balanceDruid", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassDruid,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("druid"),
		}, &proto.Player_BalanceDruid{BalanceDruid: &proto.BalanceDruid{Options: &proto.BalanceDruid_Options{ClassOptions: &proto.DruidOptions{}}}}), nil, nil, nil)},
		{Name: "feralCatDruid", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassDruid,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("druid"),
		}, &proto.Player_FeralCatDruid{FeralCatDruid: &proto.FeralCatDruid{Options: &proto.FeralCatDruid_Options{ClassOptions: &proto.DruidOptions{}}}}), nil, nil, nil)},
		{Name: "feralBearDruid", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassDruid,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("druid"),
		}, &proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{Options: &proto.FeralBearDruid_Options{ClassOptions: &proto.DruidOptions{}}}}), nil, nil, nil)},
		{Name: "restorationDruid", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassDruid,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("druid"),
		}, &proto.Player_RestorationDruid{RestorationDruid: &proto.RestorationDruid{Options: &proto.RestorationDruid_Options{ClassOptions: &proto.DruidOptions{}}}}), nil, nil, nil)},

		// Hunter
		{Name: "hunter", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassHunter,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("hunter"),
		}, &proto.Player_Hunter{Hunter: &proto.Hunter{Options: &proto.Hunter_Options{ClassOptions: &proto.HunterOptions{}}}}), nil, nil, nil)},

		// Mage
		{Name: "mage", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassMage,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("mage"),
		}, &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{ClassOptions: &proto.MageOptions{}}}}), nil, nil, nil)},

		// Paladin
		{Name: "holyPaladin", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPaladin,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("paladin"),
		}, &proto.Player_HolyPaladin{HolyPaladin: &proto.HolyPaladin{Options: &proto.HolyPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}}), nil, nil, nil)},
		{Name: "protPaladin", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPaladin,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("paladin"),
		}, &proto.Player_ProtectionPaladin{ProtectionPaladin: &proto.ProtectionPaladin{Options: &proto.ProtectionPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}}), nil, nil, nil)},
		{Name: "retPaladin", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPaladin,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("paladin"),
		}, &proto.Player_RetributionPaladin{RetributionPaladin: &proto.RetributionPaladin{Options: &proto.RetributionPaladin_Options{ClassOptions: &proto.PaladinOptions{}}}}), nil, nil, nil)},

		// Priest
		{Name: "priest", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("priest"),
		}, &proto.Player_DpsPriest{DpsPriest: &proto.DpsPriest{Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}}}), nil, nil, nil)},
		{Name: "healerPriest", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("priest"),
		}, &proto.Player_HealerPriest{HealerPriest: &proto.HealerPriest{Options: &proto.HealerPriest_Options{ClassOptions: &proto.PriestOptions{}}}}), nil, nil, nil)},

		// Rogue
		{Name: "rogue", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassRogue,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("rogue"),
		}, &proto.Player_Rogue{Rogue: &proto.Rogue{Options: &proto.Rogue_Options{ClassOptions: &proto.RogueOptions{}}}}), nil, nil, nil)},

		// Shaman
		{Name: "elementalShaman", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassShaman,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("shaman"),
		}, &proto.Player_ElementalShaman{ElementalShaman: &proto.ElementalShaman{Options: &proto.ElementalShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}), nil, nil, nil)},
		{Name: "enhancementShaman", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassShaman,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("shaman"),
		}, &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{Options: &proto.EnhancementShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}), nil, nil, nil)},
		{Name: "restorationShaman", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassShaman,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("shaman"),
		}, &proto.Player_RestorationShaman{RestorationShaman: &proto.RestorationShaman{Options: &proto.RestorationShaman_Options{ClassOptions: &proto.ShamanOptions{}}}}), nil, nil, nil)},

		// Warlock
		{Name: "warlock", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassWarlock,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("warlock"),
			Profession1:   proto.Profession_Herbalism,
		}, &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.Warlock_Options{ClassOptions: &proto.WarlockOptions{}}}}), nil, nil, nil)},

		// Warrior
		{Name: "DpsWarrior", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("warrior"),
		}, &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}}), nil, nil, nil)},
		{Name: "protectionWarrior", Raid: core.SinglePlayerRaidProto(core.WithSpec(&proto.Player{
			Class:         proto.Class_ClassWarrior,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: rotationTalentsString("warrior"),
		}, &proto.Player_ProtectionWarrior{ProtectionWarrior: &proto.ProtectionWarrior{Options: &proto.ProtectionWarrior_Options{ClassOptions: &proto.WarriorOptions{}}}}), nil, nil, nil)},
	}

	ret_db := make(map[string][]int32, 0)

	stubbed := 0
	for _, r := range rotMapping {
		var spells []int32
		built := false
		// A class registers some spells for one race only (the priest racials, Shadowmeld), so each spec is
		// built as every race it can be.
		for _, race := range core.ClassRaceCapabilities[r.Raid.Parties[0].Players[0].Class] {
			raid := googleProto.Clone(r.Raid).(*proto.Raid)
			raid.Parties[0].Players[0].Race = race
			agent := CreateTempAgent(raid)
			if agent == nil {
				fmt.Fprintf(os.Stderr, "[rotation] %s as %s skipped\n", r.Name, race)
				continue
			}
			built = true
			f := agent.GetCharacter()

			for _, s := range f.Spellbook {
				if s.SpellID != 0 {
					spells = append(spells, s.SpellID)
				}
			}

			for _, s := range f.GetAuras() {
				if s.ActionID.SpellID != 0 {
					spells = append(spells, s.ActionID.SpellID)
				}
			}
		}
		if !built {
			stubbed++
			continue
		}

		ret_db[r.Name] = spells
	}
	if stubbed > 0 {
		fmt.Printf("Rotation spell ids: %d of %d specs skipped, their abilities are still stubbed\n", stubbed, len(rotMapping))
	}

	return ret_db
}

func addSpellIcons(db *database.WowDatabase, spellIds []int32, icons map[int]database.SpellIcon, iconsMap map[int]string) {
	for _, spellId := range spellIds {
		iconEntry := icons[int(spellId)]
		if iconEntry.Name == "" {
			continue
		}
		db.SpellIcons[spellId] = &proto.IconData{
			Id:      int32(iconEntry.SpellID),
			Name:    iconEntry.Name,
			Icon:    strings.ToLower(database.GetIconName(iconsMap, iconEntry.FDID)),
			HasBuff: iconEntry.HasBuff,
			Rank:    int32(iconEntry.Rank),
		}
	}
}
