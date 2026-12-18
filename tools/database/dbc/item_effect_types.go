package dbc

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/tools/database/overrides"
)

// What a spell tooltip calls the creatures an effect counts against, each also read with a plural s.
// A name that holds another comes first, so "Earth Elementals" is no Elemental.
var tooltipTargetNames = []struct {
	name   string
	mob    proto.MobType
	family proto.CreatureFamily
}{
	{name: "earth elemental", family: proto.CreatureFamily_CreatureFamilyEarthElemental},
	{name: "fire elemental", family: proto.CreatureFamily_CreatureFamilyFireElemental},
	{name: "mountain giant", family: proto.CreatureFamily_CreatureFamilyMountainGiant},
	{name: "undead", mob: proto.MobType_MobTypeUndead},
	{name: "demon", mob: proto.MobType_MobTypeDemon},
	{name: "beast", mob: proto.MobType_MobTypeBeast},
	{name: "dragonkin", mob: proto.MobType_MobTypeDragonkin},
	{name: "elemental", mob: proto.MobType_MobTypeElemental},
	{name: "giant", mob: proto.MobType_MobTypeGiant},
	{name: "humanoid", mob: proto.MobType_MobTypeHumanoid},
	{name: "mechanical", mob: proto.MobType_MobTypeMechanical},
	{name: "naga", family: proto.CreatureFamily_CreatureFamilyNaga},
	{name: "satyr", family: proto.CreatureFamily_CreatureFamilySatyr},
	{name: "aquatic", family: proto.CreatureFamily_CreatureFamilyAquatic},
	{name: "swine", family: proto.CreatureFamily_CreatureFamilySwine},
	{name: "plant", family: proto.CreatureFamily_CreatureFamilyPlant},
	{name: "troll", family: proto.CreatureFamily_CreatureFamilyTroll},
	{name: "orc", family: proto.CreatureFamily_CreatureFamilyOrc},
	{name: "ogre", family: proto.CreatureFamily_CreatureFamilyOgre},
	{name: "wolves", family: proto.CreatureFamily_CreatureFamilyWolf},
	{name: "wolf", family: proto.CreatureFamily_CreatureFamilyWolf},
	{name: "worgen", family: proto.CreatureFamily_CreatureFamilyWorgen},
	{name: "murloc", family: proto.CreatureFamily_CreatureFamilyMurloc},
	{name: "furbolg", family: proto.CreatureFamily_CreatureFamilyFurbolg},
	{name: "dwarves", family: proto.CreatureFamily_CreatureFamilyDwarf},
	{name: "dwarf", family: proto.CreatureFamily_CreatureFamilyDwarf},
	{name: "dinosaur", family: proto.CreatureFamily_CreatureFamilyDinosaur},
	{name: "serpentine", family: proto.CreatureFamily_CreatureFamilySerpentine},
	{name: "elves", family: proto.CreatureFamily_CreatureFamilyElf},
	{name: "elf", family: proto.CreatureFamily_CreatureFamilyElf},
}

// The words a tooltip puts before the creatures an effect counts against.
var tooltipTargetLead = regexp.MustCompile(`\b(?:against|damage to|when fighting|versus|there is an?|if attacking an?|when you kill an?)\s+`)

// A sentence that opens with the creatures: "Trolls and Orcs take 2 times as much damage".
var tooltipTargetSentence = regexp.MustCompile(`(?:^|[.!]\s+)`)
var tooltipTargetVerb = regexp.MustCompile(`^(?:targets |enemies )?(?:take|that strike)\b`)
var tooltipTargetSkip = regexp.MustCompile(`^(?:(?:all|the|and|or)\b|,)\s*`)

// The run of names at the start of lowered text, joined by "and", "or" and commas, and the text after
// it. The run ends at the first other word, so "undead have a chance to summon a fire elemental"
// names the Undead alone.
func tooltipNameRun(rest string) (mobTypes []proto.MobType, families []proto.CreatureFamily, after string) {
	for {
		if skip := tooltipTargetSkip.FindString(rest); skip != "" {
			rest = rest[len(skip):]
			continue
		}
		matched := false
		for _, target := range tooltipTargetNames {
			tail, found := strings.CutPrefix(rest, target.name)
			if !found {
				continue
			}
			tail = strings.TrimPrefix(tail, "s")
			if tail != "" && tail[0] >= 'a' && tail[0] <= 'z' {
				continue
			}
			if target.mob != proto.MobType_MobTypeUnknown {
				mobTypes = append(mobTypes, target.mob)
			} else {
				families = append(families, target.family)
			}
			rest, matched = strings.TrimLeft(tail, " "), true
			break
		}
		if !matched {
			return mobTypes, families, rest
		}
	}
}

// What a spell tooltip calls each terrain area: "in Strongholds and Cities", "in Wasteland and Haunted
// areas", "in swamps".
var tooltipAreaNames = map[string]proto.AreaType{
	"forest":      proto.AreaType_AreaTypeForestGrassland,
	"grassland":   proto.AreaType_AreaTypeForestGrassland,
	"mountainous": proto.AreaType_AreaTypeMountainous,
	"snowy":       proto.AreaType_AreaTypeSnowy,
	"desert":      proto.AreaType_AreaTypeDesert,
	"marsh":       proto.AreaType_AreaTypeSwamp,
	"swamp":       proto.AreaType_AreaTypeSwamp,
	"swamps":      proto.AreaType_AreaTypeSwamp,
	"wasteland":   proto.AreaType_AreaTypeWasteland,
	"haunted":     proto.AreaType_AreaTypeHaunted,
	"cavernous":   proto.AreaType_AreaTypeCavernous,
	"underground": proto.AreaType_AreaTypeCavernous,
	"volcanic":    proto.AreaType_AreaTypeVolcanic,
	"strongholds": proto.AreaType_AreaTypeStrongholdsCities,
	"cities":      proto.AreaType_AreaTypeStrongholdsCities,
}

// "in" and the words after it joined by "and", "or" and commas.
var tooltipAreaRun = regexp.MustCompile(`\bin ([a-z]+(?:(?:,| and| or) [a-z]+)*)`)

var tooltipAreaWord = regexp.MustCompile(`[a-z]+`)

// The areas a tooltip names an effect in: "This effect is doubled in Snowy areas". The run of area names
// after "in" ends at the first other word, so "in melee" names none.
func tooltipAreas(tooltip string) []proto.AreaType {
	var areaTypes []proto.AreaType
	for _, run := range tooltipAreaRun.FindAllStringSubmatch(strings.ToLower(tooltip), -1) {
		for _, word := range tooltipAreaWord.FindAllString(run[1], -1) {
			if word == "and" || word == "or" {
				continue
			}
			areaType, ok := tooltipAreaNames[word]
			if !ok {
				break
			}
			areaTypes = append(areaTypes, areaType)
		}
	}
	// "Damage range and school change with the Season" names all four.
	if strings.Contains(tooltip, "with the Season") {
		areaTypes = append(areaTypes, proto.AreaType_AreaTypeSpring, proto.AreaType_AreaTypeSummer, proto.AreaType_AreaTypeAutumn, proto.AreaType_AreaTypeWinter)
	}
	return areaTypes
}

// The mob types and creature groups a tooltip states a bonus against: the names after a lead, and
// the names that open a sentence about what they take or do. "Only works against Beasts" limits an
// effect and states no bonus, so it names none.
func tooltipTargets(tooltip string) (mobTypes []proto.MobType, families []proto.CreatureFamily) {
	lower := strings.ToLower(tooltip)
	for _, lead := range tooltipTargetLead.FindAllStringIndex(lower, -1) {
		if strings.HasSuffix(lower[:lead[0]], "only works ") {
			continue
		}
		mobs, fams, _ := tooltipNameRun(lower[lead[1]:])
		mobTypes, families = append(mobTypes, mobs...), append(families, fams...)
	}
	for _, start := range tooltipTargetSentence.FindAllStringIndex(lower, -1) {
		if mobs, fams, after := tooltipNameRun(lower[start[1]:]); tooltipTargetVerb.MatchString(after) {
			mobTypes, families = append(mobTypes, mobs...), append(families, fams...)
		}
	}
	return mobTypes, families
}

// The areas, mob types and creature groups an item's effects and stats state a bonus in or
// against, which the gear picker filters by: the areas a spell requires or is stronger in, the mob types
// a versus aura or a creature type stat counts against. A tooltip states the rest, which no row holds: the
// creature groups (tooltipTargets), and the areas (tooltipAreas) only of an effect the sim models by hand,
// since only hand-written code reads a tooltip's area. Every item effect counts, whatever triggers it, with
// each spell its trigger chain reaches. A spell that requires a single zone names no terrain area, and one
// that can only hit a mob type (TargetCreatureType: a stun, a charm) states no bonus against it.
func ItemEffectTypes(itemID int32, modelledItem bool, modelledSetBonus func(pieces int32) bool) ([]proto.AreaType, []proto.MobType, []proto.CreatureFamily) {
	var areaTypes []proto.AreaType
	var mobTypes []proto.MobType
	var families []proto.CreatureFamily
	addBonusAreas := func(spellID int) {
		bonus, _ := spelldata.Find(int32(spellID)).AreaBonus()
		areaTypes = append(areaTypes, bonus.Areas...)
	}

	w := newChainWalker()
	var visit func(spellID int)
	visit = func(spellID int) {
		if w.visited[spellID] {
			return
		}
		effects := w.effects(spellID)
		spell := dbcInstance.Spells[spellID]

		if areaType := spelldata.AreaTypeOfGroup(spell.RequiredAreasID); areaType != proto.AreaType_AreaTypeUnknown {
			areaTypes = append(areaTypes, areaType)
		}
		addBonusAreas(spellID)
		if modelledItem {
			areaTypes = append(areaTypes, tooltipAreas(spell.Description)...)
		}
		tooltipMobs, tooltipFamilies := tooltipTargets(spell.Description)
		mobTypes = append(mobTypes, tooltipMobs...)
		families = append(families, tooltipFamilies...)

		for _, effect := range effects {
			if spelldata.IsVersusAura(effect.EffectAura) && len(effect.EffectMiscValues) > 0 {
				mobTypes = append(mobTypes, spelldata.MobTypes(int32(effect.EffectMiscValues[0]))...)
			}
			if effect.EffectTriggerSpell != 0 {
				visit(effect.EffectTriggerSpell)
			}
		}
	}
	for _, itemEffect := range dbcInstance.ItemEffectsByParentID[int(itemID)] {
		visit(itemEffect.SpellID)
	}
	for _, setSpell := range dbcInstance.ItemSetSpells[dbcInstance.Items[int(itemID)].ItemSetId] {
		addBonusAreas(setSpell.SpellID)
		if modelledSetBonus(int32(setSpell.Threshold)) {
			areaTypes = append(areaTypes, tooltipAreas(dbcInstance.Spells[setSpell.SpellID].Description)...)
		}
	}
	for _, stat := range dbcInstance.Items[int(itemID)].BonusStat {
		if versus, ok := mobTypeStatByBonusStat[stat]; ok {
			mobTypes = append(mobTypes, versus.mobType)
		}
	}

	slices.Sort(areaTypes)
	slices.Sort(mobTypes)
	slices.Sort(families)
	return slices.Compact(areaTypes), slices.Compact(mobTypes), slices.Compact(families)
}

// The stats an item's effects grant the wearer or an ally, which the gear picker's stat filter counts. Every
// spell an effect reaches counts, through a trigger whatever its condition, a periodic trigger, a $<id> token
// in a description or overrides.EffectStatAuras. An equip spell folded into the item's own stats adds none,
// unless an area gates it. A debuff, a removed aura and a set bonus add none, and neither does a pseudo stat.
func ItemEffectStats(item *proto.UIItem) []proto.Stat {
	granted := map[proto.Stat]bool{}
	addPositive := func(s map[int32]float64) {
		for stat, value := range s {
			if value > 0 {
				granted[proto.Stat(stat)] = true
			}
		}
	}
	var addEffect func(effect *proto.ItemEffect)
	addEffect = func(effect *proto.ItemEffect) {
		for _, opt := range effect.GetScalingOptions() {
			addPositive(opt.GetStats())
		}
		if effect.GetStackingAura() != nil {
			addEffect(effect.GetStackingAura())
		}
	}
	for _, effect := range item.ItemEffects {
		addEffect(effect)
	}

	ilvl := int(item.GetScalingOptions()[0].GetIlvl())
	w := newChainWalker()
	var visit func(spellID int, collect bool)
	visit = func(spellID int, collect bool) {
		if w.visited[spellID] {
			return
		}
		spell := dbcInstance.Spells[spellID]
		for _, effect := range w.effects(spellID) {
			if collect {
				addPositive(effectGrantedStats(effect, spell.ScalesWithItemLevel(), ilvl).ToProtoMap())
			}
			if effect.EffectTriggerSpell != 0 && effect.EffectType != dbcenums.E_REMOVE_AURA && effect.EffectType != dbcenums.E_REMOVE_AURA_2 {
				visit(effect.EffectTriggerSpell, true)
			}
		}
		for _, match := range descriptionSpellRef.FindAllStringSubmatch(spell.Description, -1) {
			if referenced, err := strconv.Atoi(match[1]); err == nil && dbcInstance.Spells[referenced].ID != 0 {
				visit(referenced, true)
			}
		}
	}
	for _, itemEffect := range dbcInstance.ItemEffectsByParentID[int(item.Id)] {
		collect := true
		if itemEffect.TriggerType == ITEM_SPELLTRIGGER_ON_EQUIP {
			if equipStats, _, area, ok := FoldedEquipSpellStats(itemEffect.SpellID); ok {
				collect = false
				if area != proto.AreaType_AreaTypeUnknown {
					addPositive(equipStats.ToProtoMap())
				}
			}
		}
		visit(itemEffect.SpellID, collect)
	}
	if aura, ok := overrides.EffectStatAuras[item.Id]; ok {
		if w.visited[int(aura)] {
			panic(fmt.Sprintf("item %d's effects reach %d, so its entry in overrides.EffectStatAuras is stale", item.Id, aura))
		}
		visit(int(aura), true)
	}

	effectStats := slices.Collect(maps.Keys(granted))
	slices.Sort(effectStats)
	return effectStats
}

// The stats one effect puts on its caster or an ally: an aura, a party or raid aura included. A periodic trigger
// adds none, so the spell it casts counts only where the walk finds its own targets friendly.
func effectGrantedStats(effect SpellEffect, scalesWithIlvl bool, ilvl int) stats.Stats {
	switch effect.EffectType {
	case dbcenums.E_APPLY_AURA:
	case dbcenums.E_APPLY_AREA_AURA_PARTY, dbcenums.E_APPLY_AREA_AURA_RAID:
		// ParseStatEffect reads a main stat, spell power and regen off E_APPLY_AURA alone.
		effect.EffectType = dbcenums.E_APPLY_AURA
	default:
		return stats.Stats{}
	}
	if effect.HitsAnEnemy() || effect.EffectAura == dbcenums.A_PERIODIC_TRIGGER_SPELL {
		return stats.Stats{}
	}
	effectStats, _ := effect.ParseStatEffect(scalesWithIlvl, ilvl)
	return effectStats
}
