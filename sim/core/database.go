package core

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"

	"github.com/wowsims/forever/sim/core/itemfit"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	"google.golang.org/protobuf/encoding/protojson"
)

var WITH_DB = false

var itemsByID = map[int32]Item{}
var randomSuffixesByID = map[int32]RandomSuffix{}
var enchantRowsByEffectID = map[int32][]Enchant{} // Every row with distinct slot rules per effect id, in load order.
var itemEffectRandPropPointsByIlvl = map[int32]ItemEffectRandPropPoints{}
var consumablesByID = map[int32]Consumable{}
var spellEffectsById = map[int32]*proto.SpellEffect{}

// These maps are written at request time by AddToDatabase while other requests are
// mid-flight, and a concurrent map read/write is an unrecoverable fatal error rather than
// a panic something can recover from. They are unexported so every access has to go
// through an accessor below that holds dbMu. Do not export them.
var dbMu sync.RWMutex

// The only bulk scan of the item map. Runs fn for every item that belongs to a set, under the
// read lock, stopping early if fn returns false.
func forEachSetItem(fn func(item Item) bool) {
	dbMu.RLock()
	defer dbMu.RUnlock()
	for _, item := range itemsByID {
		if item.SetName == "" {
			continue
		}
		if !fn(item) {
			return
		}
	}
}

func AddToDatabase(newDB *proto.SimDatabase) {
	addToDatabase(newDB)
}

func addToDatabase(newDB *proto.SimDatabase) {
	dbMu.Lock()
	defer dbMu.Unlock()

	for _, v := range newDB.Items {
		if _, ok := itemsByID[v.Id]; !ok {
			for _, opts := range v.ScalingOptions {
				for _, entry := range opts.GetAreaStats() {
					upgradeBucketStats(&entry.UnitStats, &entry.Stats)
				}
				for _, entry := range opts.GetMobTypeStats() {
					upgradeBucketStats(&entry.UnitStats, &entry.Stats)
				}
			}
			itemsByID[v.Id] = ItemFromProto(v)
		}
	}

	for _, v := range newDB.RandomSuffixes {
		if _, ok := randomSuffixesByID[v.Id]; !ok {
			upgradeStatArrays(&v.UnitStats, &v.Stats, &v.PseudoStats)
			randomSuffixesByID[v.Id] = RandomSuffixFromProto(v)
		}
	}

	for _, v := range newDB.Enchants {
		upgradeStatArrays(&v.UnitStats, &v.Stats, &v.PseudoStats)
		enchant := EnchantFromProto(v)
		if !slices.ContainsFunc(enchantRowsByEffectID[v.EffectId], enchant.sameSlotRules) {
			enchantRowsByEffectID[v.EffectId] = append(enchantRowsByEffectID[v.EffectId], enchant)
		}
	}

	for _, v := range newDB.ItemEffectRandPropPoints {
		if _, ok := itemEffectRandPropPointsByIlvl[v.Ilvl]; !ok {
			itemEffectRandPropPointsByIlvl[v.Ilvl] = ItemEffectRandPropPointsFromProto(v)
		}
	}
	for _, v := range newDB.Consumables {
		if _, ok := consumablesByID[v.Id]; !ok {
			upgradeStatArrays(&v.UnitStats, &v.Stats, &v.PseudoStats)
			if enchant := v.TemporaryEnchant; enchant != nil {
				upgradeStatArrays(&enchant.UnitStats, &enchant.Stats, &enchant.PseudoStats)
			}
			for _, entry := range v.MobTypeStats {
				upgradeBucketStats(&entry.UnitStats, &entry.Stats)
			}
			for _, entry := range v.ZoneStats {
				upgradeBucketStats(&entry.UnitStats, &entry.Stats)
			}
			consumablesByID[v.Id] = ConsumableFromProto(v)
		}
	}
	for _, v := range newDB.SpellEffects {
		if _, ok := spellEffectsById[v.Id]; !ok {
			spellEffectsById[v.Id] = v
		}
	}
}

// Moves a payload's stats from the deprecated map into unit_stats, which wins where both are set, and clears the
// map, so no reader counts both.
func upgradeBucketStats(unitStats **proto.UnitStats, legacy *map[int32]float64) {
	if len(*legacy) == 0 {
		return
	}
	if *unitStats == nil {
		*unitStats = stats.FromProtoMap(*legacy).ToUnitStatsProto()
	}
	*legacy = nil
}

// Moves a payload's deprecated stats and pseudo stats arrays into unit_stats as they are, which wins where both are
// set, and clears them, so no reader counts both.
func upgradeStatArrays(unitStats **proto.UnitStats, legacyStats, legacyPseudoStats *[]float64) {
	if len(*legacyStats) == 0 && len(*legacyPseudoStats) == 0 {
		return
	}
	if *unitStats == nil {
		*unitStats = &proto.UnitStats{Stats: *legacyStats, PseudoStats: *legacyPseudoStats}
	}
	*legacyStats, *legacyPseudoStats = nil, nil
}

type ItemEffectRandPropPoints struct {
	Ilvl           int32
	RandPropPoints int32
}

// Converts a protobuf ItemEffectRandPropPoints to a Go ItemEffectRandPropPoints
func ItemEffectRandPropPointsFromProto(ieRpp *proto.ItemEffectRandPropPoints) ItemEffectRandPropPoints {
	return ItemEffectRandPropPoints{
		Ilvl:           ieRpp.GetIlvl(),
		RandPropPoints: ieRpp.GetRandPropPoints(),
	}
}

// Converts a Go ItemEffectRandPropPoints to a protobuf ItemEffectRandPropPoints
func ItemEffectRandPropPointsToProto(ieRpp ItemEffectRandPropPoints) *proto.ItemEffectRandPropPoints {
	return &proto.ItemEffectRandPropPoints{
		Ilvl:           ieRpp.Ilvl,
		RandPropPoints: ieRpp.RandPropPoints,
	}
}

type Consumable struct {
	Id                 int32
	Type               proto.ConsumableType
	Stats              stats.Stats
	BuffsMainStat      bool
	Name               string
	ItemEffects        []*proto.ItemEffect
	RequiredProfession proto.Profession
	ReqProfRank        int32
	// The category the first on-use shares: the item row's, or where it states none, its spell's.
	CategoryId int32
	// The enchant a temporary enchant puts on a weapon, nil on consumables that enchant nothing, and
	// the weapon subclasses and inventory types it takes, where a zero mask takes any.
	TemporaryEnchant        *Enchant
	WeaponSubclassMask      int32
	WeaponInventoryTypeMask int32
	// The exclusive group, of which only the first consumable the spec names applies. Empty on
	// consumables that stack with everything.
	GroupKey          string
	CountsWithElixirs bool // Stats that count with the elixirs', though the game files do not type it as one (R-0054).
	ZoneStats         []*proto.ZoneStats
}

// Whether the consumable's zone stats apply in the zone.
func (consumable Consumable) InZone(zoneID int32) bool {
	return slices.ContainsFunc(consumable.ZoneStats, func(entry *proto.ZoneStats) bool { return slices.Contains(entry.ZoneIds, zoneID) })
}

// The item's on-use rows.
func (consumable Consumable) OnUseEffects() []*proto.ItemEffect {
	return FilterSlice(consumable.ItemEffects, func(effect *proto.ItemEffect) bool { return effect.GetOnUse() != nil })
}

// The first on-use row, the one a consumable's builder runs.
func (consumable Consumable) OnUse() *proto.ItemEffect {
	onUses := consumable.OnUseEffects()
	if len(onUses) == 0 {
		panic(fmt.Sprintf("consumable %d (%s) states no on-use row", consumable.Id, consumable.Name))
	}
	return onUses[0]
}

func ConsumableFromProto(consumable *proto.Consumable) Consumable {
	var temporaryEnchant *Enchant
	if consumable.TemporaryEnchant != nil {
		enchant := EnchantFromProto(consumable.TemporaryEnchant)
		temporaryEnchant = &enchant
	}
	return Consumable{
		Id:                      consumable.Id,
		Type:                    consumable.Type,
		Stats:                   stats.FromProtoArray(consumable.GetUnitStats().GetStats()),
		BuffsMainStat:           consumable.BuffsMainStat,
		Name:                    consumable.Name,
		ItemEffects:             consumable.ItemEffects,
		RequiredProfession:      consumable.RequiredProfession,
		ReqProfRank:             consumable.ReqProfRank,
		CategoryId:              consumable.CategoryId,
		TemporaryEnchant:        temporaryEnchant,
		WeaponSubclassMask:      consumable.WeaponSubclassMask,
		WeaponInventoryTypeMask: consumable.WeaponInventoryTypeMask,
		GroupKey:                consumable.GroupKey,
		CountsWithElixirs:       consumable.CountsWithElixirs,
		ZoneStats:               consumable.ZoneStats,
	}
}

type Item struct {
	ID        int32
	Type      proto.ItemType
	ArmorType proto.ArmorType
	// Weapon Stats
	WeaponType       proto.WeaponType
	HandType         proto.HandType
	RangedWeaponType proto.RangedWeaponType
	WeaponDamageMin  float64
	WeaponDamageMax  float64
	UnroundedDPS     float32
	SwingSpeed       float64
	QualityModifier  float64           // Per-item offset to weapon "average damage"; negative for caster weapons.
	SpellSchool      proto.SpellSchool // The weapon's damage school; unset means physical.

	Name          string
	Stats         stats.Stats // Stats applied to wearer
	PseudoStats   []float64   // Indexed by proto.PseudoStat; percents through stats.FromPseudoStatsProto, haste through registerEquipSpeedAuras
	Quality       proto.ItemQuality
	Unique        bool
	LimitCategory int32
	SetName       string // Empty string if not part of a set.
	SetID         int32  // 0 if not part of a set.

	ClassAllowlist []proto.Class

	// Modified for each instance of the item.
	RandomSuffix RandomSuffix
	Enchant      Enchant

	//Internal use
	TempEnchant             int32
	TempEnchantWeaponDamage float64
	WeaponImbue             int32        // The Effect 360 imbue (poison, firestone, class imbue), beside the Effect 54 TempEnchant.
	TempEnchantStats        *stats.Stats // The stats the TempEnchant and the WeaponImbue put on the item, counted with its enchant's.
	TempEnchantPseudoStats  []float64    // The TempEnchant's pseudo stats, whose haste registerEquipSpeedAuras applies.
	WeaponImbuePseudoStats  []float64    // The WeaponImbue's pseudo stats, whose haste registerEquipSpeedAuras applies.
	ScalingOptions          map[int32]*proto.ScalingItemProperties
	RandPropPoints          int32
	ItemEffects             []*proto.ItemEffect
}

// Matches either slot: the Effect 54 TempEnchant or the Effect 360 WeaponImbue.
func (item *Item) HasTempEnchant(effectID int32) bool {
	return item.TempEnchant == effectID || item.WeaponImbue == effectID
}

func ItemFromProto(pData *proto.SimItem) Item {
	return Item{
		ID:               pData.Id,
		Name:             pData.Name,
		Type:             pData.Type,
		ArmorType:        pData.ArmorType,
		WeaponType:       pData.WeaponType,
		HandType:         pData.HandType,
		RangedWeaponType: pData.RangedWeaponType,
		SwingSpeed:       pData.WeaponSpeed,
		QualityModifier:  pData.QualityModifier,
		SpellSchool:      pData.SpellSchool,
		PseudoStats:      pData.PseudoStats,
		Unique:           pData.Unique,
		LimitCategory:    pData.LimitCategory,
		SetName:          pData.SetName,
		SetID:            pData.SetId,
		ClassAllowlist:   pData.ClassAllowlist,
		ScalingOptions:   pData.ScalingOptions,
		ItemEffects:      pData.ItemEffects,
	}
}

func (item *Item) UsableBy(class proto.Class) bool {
	return len(item.ClassAllowlist) == 0 || slices.Contains(item.ClassAllowlist, class)
}

func (item *Item) ToItemSpecProto() *proto.ItemSpec {
	itemSpec := &proto.ItemSpec{
		Id:           item.ID,
		RandomSuffix: item.RandomSuffix.ID,
		Enchant:      item.Enchant.EffectID,
	}

	return itemSpec
}

type RandomSuffix struct {
	ID               int32
	Name             string
	Stats            stats.Stats // Allocations per 10000 of the item's random property points.
	PseudoStats      []float64   // Indexed by proto.PseudoStat; flat, through stats.FromPseudoStatsProto.
	ReducedCasterDps bool        // A weapon with the suffix deals its scaling options' ReducedCasterWeaponDamage.
}

func RandomSuffixFromProto(pData *proto.ItemRandomSuffix) RandomSuffix {
	return RandomSuffix{
		ID:               pData.Id,
		Name:             pData.Name,
		Stats:            stats.FromProtoArray(pData.GetUnitStats().GetStats()),
		PseudoStats:      pData.GetUnitStats().GetPseudoStats(),
		ReducedCasterDps: pData.ReducedCasterDps,
	}
}

type Enchant struct {
	EffectID       int32 // Used by UI to apply effect to tooltip
	Stats          stats.Stats
	PseudoStats    []float64 // Indexed by proto.PseudoStat; percents through stats.FromPseudoStatsProto, haste through registerEquipSpeedAuras
	WeaponDamage   float64   // Applied by newWeaponFromItem
	EnchantEffects []*proto.ItemEffect
	Name           string         // Only needed for unit tests
	Type           proto.ItemType // Only needed for unit tests
	EnchantType    proto.EnchantType
	ExtraTypes     []proto.ItemType
	ProcKind       proto.EnchantProcKind
}

func EnchantFromProto(pData *proto.SimEnchant) Enchant {
	return Enchant{
		EffectID:       pData.EffectId,
		Stats:          stats.FromProtoArray(pData.GetUnitStats().GetStats()),
		PseudoStats:    pData.GetUnitStats().GetPseudoStats(),
		WeaponDamage:   pData.WeaponDamage,
		EnchantEffects: pData.EnchantEffects,
		Name:           pData.Name,
		Type:           pData.Type,
		EnchantType:    pData.EnchantType,
		ExtraTypes:     append([]proto.ItemType(nil), pData.ExtraTypes...),
		ProcKind:       pData.ProcKind,
	}
}

type ItemSpec struct {
	ID           int32
	RandomSuffix int32
	Enchant      int32
}

type Equipment [NumItemSlots]Item

func (equipment *Equipment) MainHand() *Item {
	return &equipment[proto.ItemSlot_ItemSlotMainHand]
}

func (equipment *Equipment) OffHand() *Item {
	return &equipment[proto.ItemSlot_ItemSlotOffHand]
}

func (equipment *Equipment) Ranged() *Item {
	return &equipment[proto.ItemSlot_ItemSlotRanged]
}

func (equipment *Equipment) Head() *Item {
	return &equipment[proto.ItemSlot_ItemSlotHead]
}

func (equipment *Equipment) Neck() *Item {
	return &equipment[proto.ItemSlot_ItemSlotNeck]
}

func (equipment *Equipment) Shoulder() *Item {
	return &equipment[proto.ItemSlot_ItemSlotShoulder]
}

func (equipment *Equipment) Back() *Item {
	return &equipment[proto.ItemSlot_ItemSlotBack]
}

func (equipment *Equipment) Chest() *Item {
	return &equipment[proto.ItemSlot_ItemSlotChest]
}

func (equipment *Equipment) Wrist() *Item {
	return &equipment[proto.ItemSlot_ItemSlotWrist]
}

func (equipment *Equipment) Hands() *Item {
	return &equipment[proto.ItemSlot_ItemSlotHands]
}

func (equipment *Equipment) Waist() *Item {
	return &equipment[proto.ItemSlot_ItemSlotWaist]
}

func (equipment *Equipment) Legs() *Item {
	return &equipment[proto.ItemSlot_ItemSlotLegs]
}

func (equipment *Equipment) Feet() *Item {
	return &equipment[proto.ItemSlot_ItemSlotFeet]
}

func (equipment *Equipment) Trinket1() *Item {
	return &equipment[proto.ItemSlot_ItemSlotTrinket1]
}

func (equipment *Equipment) Trinket2() *Item {
	return &equipment[proto.ItemSlot_ItemSlotTrinket2]
}

func (equipment *Equipment) Finger1() *Item {
	return &equipment[proto.ItemSlot_ItemSlotFinger1]
}

func (equipment *Equipment) Finger2() *Item {
	return &equipment[proto.ItemSlot_ItemSlotFinger2]
}

func (equipment *Equipment) GetItemBySlot(slot proto.ItemSlot) *Item {
	if (slot < 0) || (slot >= NumItemSlots) {
		panic(fmt.Sprintf("%d is an invalid item slot index!", slot))
	}

	return &equipment[slot]
}

func (equipment *Equipment) EquipItem(item Item) {
	if item.Type == proto.ItemType_ItemTypeFinger {
		if equipment.Finger1().ID == 0 {
			*equipment.Finger1() = item
		} else {
			*equipment.Finger2() = item
		}
	} else if item.Type == proto.ItemType_ItemTypeTrinket {
		if equipment.Trinket1().ID == 0 {
			*equipment.Trinket1() = item
		} else {
			*equipment.Trinket2() = item
		}
	} else if item.Type == proto.ItemType_ItemTypeWeapon {
		if item.WeaponType == proto.WeaponType_WeaponTypeShield && equipment.MainHand().HandType != proto.HandType_HandTypeTwoHand {
			*equipment.OffHand() = item
		} else if item.HandType == proto.HandType_HandTypeMainHand || item.HandType == proto.HandType_HandTypeUnknown {
			*equipment.MainHand() = item
		} else if item.HandType == proto.HandType_HandTypeOffHand {
			*equipment.OffHand() = item
		} else if item.HandType == proto.HandType_HandTypeOneHand || item.HandType == proto.HandType_HandTypeTwoHand {
			if equipment.MainHand().ID == 0 {
				*equipment.MainHand() = item
			} else if equipment.OffHand().ID == 0 {
				*equipment.OffHand() = item
			}
		}
	} else {
		equipment[ItemTypeToSlot(item.Type)] = item
	}
}

func (equipment *Equipment) EquipEnchant(enchant Enchant) {
	// Some shield enchants parse as ItemTypeUnknown, so default those to
	// the OH slot to ensure they still get tested.
	if enchant.Type == proto.ItemType_ItemTypeUnknown {
		equipment.OffHand().Enchant = enchant
	} else {
		equipment[ItemTypeToSlot(enchant.Type)].Enchant = enchant
	}
}

func (equipment *Equipment) containsEnchantInSlot(effectID int32, slot proto.ItemSlot) bool {
	return (equipment[slot].Enchant.EffectID == effectID) || equipment[slot].HasTempEnchant(effectID)
}

func (equipment *Equipment) containsEnchantInSlots(effectID int32, possibleSlots []proto.ItemSlot) bool {
	return slices.ContainsFunc(possibleSlots, func(slot proto.ItemSlot) bool {
		return equipment.containsEnchantInSlot(effectID, slot)
	})
}

func (equipment *Equipment) containsItemInSlots(itemID int32, possibleSlots []proto.ItemSlot) bool {
	return slices.ContainsFunc(possibleSlots, func(slot proto.ItemSlot) bool {
		return equipment[slot].ID == itemID
	})
}

func GetEnchantByEffectID(effectID int32) *Enchant {
	dbMu.RLock()
	rows := enchantRowsByEffectID[effectID]
	dbMu.RUnlock()
	if len(rows) == 0 {
		return nil
	}
	enchant := rows[0]
	return &enchant
}

// Every row under effectID, as AddToDatabase stores them.
func GetEnchantRowsByEffectID(effectID int32) []Enchant {
	dbMu.RLock()
	defer dbMu.RUnlock()
	return slices.Clone(enchantRowsByEffectID[effectID])
}

// The first row under effectID that fits item, for the stats an enchant gives that item.
func FittingEnchantRow(effectID int32, item Item) (Enchant, bool) {
	dbMu.RLock()
	defer dbMu.RUnlock()
	return fittingEnchantRow(effectID, item)
}

// The game files carry several rows under some effect ids (1897 is both 2H Lesser Impact and
// Superior Striking), differing in the items they fit. Takes no lock: it runs under the read
// lock in FittingEnchantRow and NewItem.
func fittingEnchantRow(effectID int32, item Item) (Enchant, bool) {
	for _, row := range enchantRowsByEffectID[effectID] {
		if enchantRowAppliesToItem(row, item) {
			return row, true
		}
	}
	return Enchant{}, false
}

// A static enchant gives only stats, pseudo-stats or weapon damage and has no temporary effect.
func (enchant Enchant) IsStatic() bool {
	if enchant.ProcKind != proto.EnchantProcKind_EnchantProcKindNone {
		return false
	}
	return enchant.Stats != (stats.Stats{}) || enchant.WeaponDamage != 0 || slices.ContainsFunc(enchant.PseudoStats, func(v float64) bool { return v != 0 })
}

func EnchantAppliesToItem(effectID int32, item Item) bool {
	_, ok := FittingEnchantRow(effectID, item)
	return ok
}

// Takes no lock: it runs under the read lock through fittingEnchantRow.
func enchantRowAppliesToItem(enchant Enchant, item Item) bool {
	return itemfit.EnchantFits(enchant.fit(), item.fit())
}

func (enchant Enchant) fit() itemfit.Enchant {
	return itemfit.Enchant{Type: enchant.Type, EnchantType: enchant.EnchantType, ExtraTypes: enchant.ExtraTypes}
}

func (item Item) fit() itemfit.Item {
	return itemfit.Item{Type: item.Type, HandType: item.HandType, WeaponType: item.WeaponType, RangedType: item.RangedWeaponType}
}

func (enchant Enchant) sameSlotRules(other Enchant) bool {
	return enchant.Type == other.Type && enchant.EnchantType == other.EnchantType && slices.Equal(enchant.ExtraTypes, other.ExtraTypes)
}

func GetConsumableByID(id int32) Consumable {
	dbMu.RLock()
	c := consumablesByID[id]
	dbMu.RUnlock()
	return c
}

func GetSpellEffectByID(id int32) *proto.SpellEffect {
	dbMu.RLock()
	e := spellEffectsById[id]
	dbMu.RUnlock()
	return e
}

func GetItemEffectRandPropPointsByIlvl(ilvl int32) *ItemEffectRandPropPoints {
	dbMu.RLock()
	p, ok := itemEffectRandPropPointsByIlvl[ilvl]
	dbMu.RUnlock()
	if !ok {
		return nil
	}
	return &p
}

func (equipment *Equipment) ToEquipmentSpecProto() *proto.EquipmentSpec {
	return &proto.EquipmentSpec{
		Items: MapSlice(equipment[:], func(item Item) *proto.ItemSpec {
			return item.ToItemSpecProto()
		}),
	}
}

// Structs used for looking up items/enchants
type EquipmentSpec [NumItemSlots]ItemSpec

func ProtoToEquipmentSpec(es *proto.EquipmentSpec) EquipmentSpec {
	var coreEquip EquipmentSpec
	for i, item := range es.Items {
		coreEquip[i] = ItemSpec{
			ID:           item.Id,
			RandomSuffix: item.RandomSuffix,
			Enchant:      item.Enchant,
		}
	}
	return coreEquip
}

func NewItem(itemSpec ItemSpec) Item {
	// The lock is held across the whole function rather than reacquired per lookup. Nothing
	// in here takes dbMu again.
	dbMu.RLock()
	defer dbMu.RUnlock()

	item := Item{}
	if foundItem, ok := itemsByID[itemSpec.ID]; ok {
		item = foundItem
	} else {
		panic(fmt.Sprintf("No item with id: %d", itemSpec.ID))
	}

	scalingOptions := item.ScalingOptions[0]
	item.Stats = stats.FromProtoMap(scalingOptions.Stats)

	item.WeaponDamageMax = scalingOptions.WeaponDamageMax
	item.WeaponDamageMin = scalingOptions.WeaponDamageMin
	item.UnroundedDPS = scalingOptions.UnroundedDps
	item.RandPropPoints = scalingOptions.RandPropPoints

	if itemSpec.RandomSuffix != 0 {
		if randomSuffix, ok := randomSuffixesByID[itemSpec.RandomSuffix]; ok {
			item.RandomSuffix = randomSuffix
		} else {
			panic(fmt.Sprintf("No random suffix with id: %d", itemSpec.RandomSuffix))
		}
		if reduced := scalingOptions.ReducedCasterWeaponDamage; item.RandomSuffix.ReducedCasterDps && reduced != nil {
			item.WeaponDamageMin = reduced.WeaponDamageMin
			item.WeaponDamageMax = reduced.WeaponDamageMax
			item.UnroundedDPS = reduced.UnroundedDps
		}
	}

	if itemSpec.Enchant != 0 {
		if rows := enchantRowsByEffectID[itemSpec.Enchant]; len(rows) == 1 {
			item.Enchant = rows[0]
		} else if enchant, ok := fittingEnchantRow(itemSpec.Enchant, item); ok {
			item.Enchant = enchant
		} else if len(rows) > 0 {
			item.Enchant = rows[0]
		}
		// else {
		// 	panic(fmt.Sprintf("No enchant with id: %d", itemSpec.Enchant))
		// }
	}

	return item
}

func NewEquipmentSet(equipSpec EquipmentSpec) Equipment {
	equipment := Equipment{}
	for _, itemSpec := range equipSpec {
		if itemSpec.ID != 0 {
			equipment.EquipItem(NewItem(itemSpec))
		}
	}

	return equipment
}

func ProtoToEquipment(es *proto.EquipmentSpec) Equipment {
	return NewEquipmentSet(ProtoToEquipmentSpec(es))
}

// The stats the item adds in the encounter's areas, which Stats leaves out.
func (item *Item) areaStats(encounter *Encounter) stats.Stats {
	var sum stats.Stats
	for _, areaStats := range item.ScalingOptions[0].GetAreaStats() {
		if encounter.InArea(areaStats.AreaType) {
			sum = sum.Add(stats.FromUnitStatsProto(areaStats.UnitStats))
		}
	}
	return sum
}

func (equipment *Equipment) areaStats(encounter *Encounter) stats.Stats {
	var sum stats.Stats
	for i := range equipment {
		sum = sum.Add(equipment[i].areaStats(encounter))
	}
	return sum
}

// The stats the gear adds only in an area of each type, summed over every item worn.
func (equipment Equipment) areaStatsProto() []*proto.AreaStats {
	byArea := map[proto.AreaType]stats.Stats{}
	for _, item := range equipment {
		if item.ID == 0 {
			continue
		}
		for _, areaStats := range item.ScalingOptions[0].GetAreaStats() {
			byArea[areaStats.AreaType] = byArea[areaStats.AreaType].Add(stats.FromUnitStatsProto(areaStats.UnitStats))
		}
	}
	var areaStats []*proto.AreaStats
	for _, areaType := range slices.Sorted(maps.Keys(byArea)) {
		areaStats = append(areaStats, &proto.AreaStats{AreaType: areaType, UnitStats: byArea[areaType].ToUnitStatsProto()})
	}
	return areaStats
}

// Like ItemSpec, but uses names for reference instead of ID.
type ItemStringSpec struct {
	Name    string
	Enchant string
}

func EquipmentSpecFromJsonString(jsonString string) *proto.EquipmentSpec {
	es := &proto.EquipmentSpec{}

	data := []byte(jsonString)
	if err := protojson.Unmarshal(data, es); err != nil {
		panic(err)
	}
	return es
}

func ItemSwapFromJsonString(jsonString string) *proto.ItemSwap {
	is := &proto.ItemSwap{}

	data := []byte(jsonString)
	if err := protojson.Unmarshal(data, is); err != nil {
		panic(err)
	}
	return is
}

func (equipment *Equipment) Stats(spec proto.Spec) stats.Stats {
	equipStats := stats.Stats{}

	for _, item := range equipment {
		equipStats = equipStats.Add(ItemEquipmentBaseStats(item))
		equipStats = equipStats.Add(ItemEquipmentEnchantStats(item))
	}

	return equipStats
}

func (equipment *Equipment) temporaryEnchantStats() stats.Stats {
	sum := stats.Stats{}
	for _, item := range equipment {
		if item.ID != 0 && item.TempEnchantStats != nil {
			sum = sum.Add(*item.TempEnchantStats)
		}
	}
	return sum
}

// Returns the base stats on the equipment. That is all stats without Enchants
func ItemEquipmentBaseStats(item Item) stats.Stats {
	equipStats := stats.Stats{}

	if item.ID == 0 {
		return equipStats
	}

	equipStats = equipStats.Add(item.Stats)
	equipStats = equipStats.Add(stats.FromPseudoStatsProto(item.PseudoStats))

	// The game rounds each suffix stat to the nearest point. Multiplying before dividing keeps an exact
	// half exact (47500 at 6 points is 28.5, shown as 29).
	for stat, allocation := range item.RandomSuffix.Stats {
		equipStats[stat] += math.Round(allocation * float64(item.RandPropPoints) / 10000)
	}
	equipStats = equipStats.Add(stats.FromPseudoStatsProto(item.RandomSuffix.PseudoStats))

	return equipStats
}

func ItemEquipmentEnchantStats(item Item) stats.Stats {
	if item.ID == 0 {
		return stats.Stats{}
	}

	equipStats := stats.Stats{}
	equipStats = equipStats.Add(item.Enchant.Stats)
	equipStats = equipStats.Add(stats.FromPseudoStatsProto(item.Enchant.PseudoStats))
	if item.TempEnchantStats != nil {
		equipStats = equipStats.Add(*item.TempEnchantStats)
	}

	return equipStats
}

func GetItemByID(id int32) *Item {
	dbMu.RLock()
	item, ok := itemsByID[id]
	dbMu.RUnlock()
	if !ok {
		return nil
	}
	return &item
}

func ItemTypeToSlot(it proto.ItemType) proto.ItemSlot {
	switch it {
	case proto.ItemType_ItemTypeHead:
		return proto.ItemSlot_ItemSlotHead
	case proto.ItemType_ItemTypeNeck:
		return proto.ItemSlot_ItemSlotNeck
	case proto.ItemType_ItemTypeShoulder:
		return proto.ItemSlot_ItemSlotShoulder
	case proto.ItemType_ItemTypeBack:
		return proto.ItemSlot_ItemSlotBack
	case proto.ItemType_ItemTypeChest:
		return proto.ItemSlot_ItemSlotChest
	case proto.ItemType_ItemTypeWrist:
		return proto.ItemSlot_ItemSlotWrist
	case proto.ItemType_ItemTypeHands:
		return proto.ItemSlot_ItemSlotHands
	case proto.ItemType_ItemTypeWaist:
		return proto.ItemSlot_ItemSlotWaist
	case proto.ItemType_ItemTypeLegs:
		return proto.ItemSlot_ItemSlotLegs
	case proto.ItemType_ItemTypeFeet:
		return proto.ItemSlot_ItemSlotFeet
	case proto.ItemType_ItemTypeFinger:
		return proto.ItemSlot_ItemSlotFinger1
	case proto.ItemType_ItemTypeTrinket:
		return proto.ItemSlot_ItemSlotTrinket1
	case proto.ItemType_ItemTypeWeapon:
		return proto.ItemSlot_ItemSlotMainHand
	case proto.ItemType_ItemTypeRanged:
		return proto.ItemSlot_ItemSlotRanged
	}

	return 255
}

// gen_db -gen=go-to-ts writes this to the UI as ITEM_TYPE_TO_SLOTS, read by getEligibleItemSlots in
// ui/sim/proto/items.ts.
var ItemTypeToSlotsMap = itemfit.TypeSlots

// The item slots an item can occupy.
func EligibleSlotsForItem(item *Item) []proto.ItemSlot {
	if item == nil {
		return nil
	}
	return itemfit.ItemSlots(item.fit())
}
