package bulk

import (
	"fmt"
	"math"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

type bulkSimCandidateGenerator struct {
	settings           *proto.BulkSettings
	playerClass        proto.Class
	playerSpec         proto.Spec
	playerCanDualWield bool
	playerIsEnchanter  bool
	baseEquipment      core.Equipment
	selectedByBulkSlot map[BulkSimItemSlot][]bulkSimCandidateOption
	groupedPairsBySlot map[BulkSimItemSlot][][2]bulkSimCandidateOption
	frozenItems        map[BulkSimItemSlot]*core.Item
	frozenSlots        map[BulkSimItemSlot]proto.ItemSlot // The slot each frozen ring or trinket is worn in.
	frozenWeaponSlot   proto.ItemSlot
	frozenWeaponItem   *core.Item
	weaponTypeFilters  map[proto.ItemSlot][]proto.WeaponType
	copyCounts         map[itemSpecCacheKey]int
	weaponCombos       [][2]*bulkSimCandidateOption
	singleChangeSets   []core.EquipmentSpec
}

func newBulkSimCandidateGenerator(request *proto.BulkSimRequest, player *proto.Player) (*bulkSimCandidateGenerator, error) {
	if player.GetEquipment() == nil {
		return nil, fmt.Errorf("bulk request is missing player equipment")
	}

	playerSpec, err := core.PlayerProtoToSpecSafe(player)
	if err != nil {
		return nil, err
	}

	isEnchanter := player.GetProfession1() == proto.Profession_Enchanting || player.GetProfession2() == proto.Profession_Enchanting
	return newBulkSimCandidateGeneratorForSpec(request.GetBulkSettings(), player.GetClass(), playerSpec, isEnchanter, core.ProtoToEquipment(player.GetEquipment()))
}

func newBulkSimCandidateGeneratorForSpec(settings *proto.BulkSettings, playerClass proto.Class, playerSpec proto.Spec, isEnchanter bool, equipment core.Equipment) (*bulkSimCandidateGenerator, error) {
	generator := &bulkSimCandidateGenerator{
		settings:           settings,
		playerClass:        playerClass,
		playerSpec:         playerSpec,
		playerCanDualWield: core.SpecCanDualWieldCapabilities[playerSpec],
		playerIsEnchanter:  isEnchanter,
		baseEquipment:      equipment,
		selectedByBulkSlot: make(map[BulkSimItemSlot][]bulkSimCandidateOption),
		groupedPairsBySlot: make(map[BulkSimItemSlot][][2]bulkSimCandidateOption),
		frozenItems:        make(map[BulkSimItemSlot]*core.Item),
		frozenSlots:        make(map[BulkSimItemSlot]proto.ItemSlot),
		weaponTypeFilters: map[proto.ItemSlot][]proto.WeaponType{
			proto.ItemSlot_ItemSlotMainHand: settings.GetFreezeMainhandWeaponSlots(),
			proto.ItemSlot_ItemSlotOffHand:  settings.GetFreezeOffhandWeaponSlots(),
		},
	}

	// None of the cross product's setup runs: its pair validation can refuse a selection, and its
	// weapon combos grow with the square of the selection.
	if settings.GetSingleChange() {
		sets, err := generator.singleChangeGearSets()
		if err != nil {
			return nil, err
		}
		generator.singleChangeSets = sets
		return generator, nil
	}

	generator.initFrozenSettings()
	if err := generator.initSelectedItems(); err != nil {
		return nil, err
	}
	generator.initGroupedSlotPairs()
	generator.weaponCombos = generator.getAllWeaponCombos()

	return generator, nil
}

func (generator *bulkSimCandidateGenerator) buildCandidates() []*proto.BulkGearCandidate {
	if generator.settings.GetSingleChange() {
		candidates := make([]*proto.BulkGearCandidate, 0, len(generator.singleChangeSets))
		for _, set := range generator.singleChangeSets {
			candidates = append(candidates, &proto.BulkGearCandidate{
				Index: int32(len(candidates)),
				Gear:  equipmentSpecProto(set),
			})
		}
		return candidates
	}
	rawCombinations := generator.rawCombinationsCount()
	table := generator.newCombinationTable()
	// Never reserve the whole raw space: it is an unbounded product over the bulk slots,
	// so a few extra selections take it past anything that can be allocated for.
	candidates := make([]*proto.BulkGearCandidate, 0, min(rawCombinations, maxBulkCandidatePreallocation))
	for comboIdx := range rawCombinations {
		if !table.withinLimits(comboIdx) {
			continue
		}
		candidates = append(candidates, &proto.BulkGearCandidate{
			Index: int32(len(candidates)),
			Gear:  table.gear(comboIdx),
		})
	}
	return candidates
}

func (generator *bulkSimCandidateGenerator) initFrozenSettings() {
	if slot := generator.settings.GetFreezeRingSlot(); slot == int32(proto.ItemSlot_ItemSlotFinger1) || slot == int32(proto.ItemSlot_ItemSlotFinger2) {
		item := generator.baseEquipment.GetItemBySlot(proto.ItemSlot(slot))
		if item != nil && item.ID != 0 {
			itemCopy := *item
			generator.frozenItems[BulkSimItemSlotFinger] = &itemCopy
			generator.frozenSlots[BulkSimItemSlotFinger] = proto.ItemSlot(slot)
		}
	}
	if slot := generator.settings.GetFreezeTrinketSlot(); slot == int32(proto.ItemSlot_ItemSlotTrinket1) || slot == int32(proto.ItemSlot_ItemSlotTrinket2) {
		item := generator.baseEquipment.GetItemBySlot(proto.ItemSlot(slot))
		if item != nil && item.ID != 0 {
			itemCopy := *item
			generator.frozenItems[BulkSimItemSlotTrinket] = &itemCopy
			generator.frozenSlots[BulkSimItemSlotTrinket] = proto.ItemSlot(slot)
		}
	}
	if slot := generator.settings.GetFreezeWeaponSlot(); slot == int32(proto.ItemSlot_ItemSlotMainHand) || slot == int32(proto.ItemSlot_ItemSlotOffHand) {
		generator.frozenWeaponSlot = proto.ItemSlot(slot)
		if item := generator.baseEquipment.GetItemBySlot(generator.frozenWeaponSlot); item != nil && item.ID != 0 {
			itemCopy := *item
			generator.frozenWeaponItem = &itemCopy
		}
	}
}

func (generator *bulkSimCandidateGenerator) initSelectedItems() error {
	equippedItemsBySlot := make(map[proto.ItemSlot]*core.Item)
	equippedCounts := make(map[itemSpecFingerprintKey]int)
	for slot := range core.NumItemSlots {
		equippedItem := generator.baseEquipment.GetItemBySlot(slot)
		if equippedItem == nil || equippedItem.ID == 0 {
			continue
		}
		itemCopy := *equippedItem
		equippedItemsBySlot[slot] = &itemCopy
		equippedCounts[buildItemSpecFingerprintKey(equippedItem.ToItemSpecProto())]++
	}

	weaponSelected := false
	for _, selectedItem := range generator.settings.GetItems() {
		if selectedItem == nil || selectedItem.GetId() == 0 {
			continue
		}
		selectedFingerprint := buildItemSpecFingerprintKey(selectedItem)
		if equippedCounts[selectedFingerprint] > 0 {
			// Items filling a pair of slots stack: 1 equipped + 1 added = 2 total. For single-slot
			// items a user-added duplicate of an equipped item is redundant.
			baseItem := core.GetItemByID(selectedItem.GetId())
			if baseItem == nil || !canStackTwoCopies(*baseItem, generator.playerCanDualWield) {
				equippedCounts[selectedFingerprint]--
				continue
			}
			// paired slot: fall through to add it alongside the equipped copy
		}
		option, err := newSelectedItemOption(selectedItem)
		if err != nil {
			return err
		}

		// Several physical slots can share one bulk slot (Finger1/Finger2, and both hands for a
		// dual-wielder), so dedupe on the bulk slot rather than skipping the secondary physical
		// slot: an off-hand-only item has no other eligible slot.
		addedBulkSlots := make(map[BulkSimItemSlot]struct{}, 2)
		for _, slot := range generator.equippableSlots(option.item) {
			bulkSlot := getBulkItemSlotFromSlot(slot, generator.playerCanDualWield)
			if _, added := addedBulkSlots[bulkSlot]; added {
				continue
			}
			addedBulkSlots[bulkSlot] = struct{}{}
			generator.selectedByBulkSlot[bulkSlot] = append(generator.selectedByBulkSlot[bulkSlot], option)
			if isHandWeaponBulkSlot(bulkSlot) {
				weaponSelected = true
			}
		}
	}

	// Swapping the worn weapons between the hands is a choice only once a weapon is selected.
	// Otherwise each stays in the hand it is worn in.
	for slot := range core.NumItemSlots {
		equippedItem := equippedItemsBySlot[slot]
		if equippedItem == nil {
			continue
		}
		bulkSlot := getBulkItemSlotFromSlot(slot, generator.playerCanDualWield && weaponSelected)
		generator.selectedByBulkSlot[bulkSlot] = append(generator.selectedByBulkSlot[bulkSlot], bulkSimCandidateOption{
			spec: equippedItem.ToItemSpecProto(),
			item: *equippedItem,
		})
	}

	generator.initCopyCounts()
	for bulkSlot, options := range generator.selectedByBulkSlot {
		generator.selectedByBulkSlot[bulkSlot] = dedupeCandidateOptions(options)
	}
	generator.initEnchantVariants()
	return nil
}

func newSelectedItemOption(selectedItem *proto.ItemSpec) (bulkSimCandidateOption, error) {
	if core.GetItemByID(selectedItem.GetId()) == nil {
		return bulkSimCandidateOption{}, fmt.Errorf("selected bulk item %d is missing from the database", selectedItem.GetId())
	}
	return bulkSimCandidateOption{
		spec: googleProto.Clone(selectedItem).(*proto.ItemSpec),
		item: core.NewItem(core.ItemSpec{
			ID:           selectedItem.GetId(),
			RandomSuffix: selectedItem.GetRandomSuffix(),
			Enchant:      selectedItem.GetEnchant(),
		}),
	}, nil
}

// Whether both of an item's slots can hold it at once, which is what makes a same-item combo a
// valid input.
func canStackTwoCopies(item core.Item, playerCanDualWield bool) bool {
	if item.Unique || item.LimitCategory != 0 {
		return false
	}
	switch item.Type {
	case proto.ItemType_ItemTypeFinger, proto.ItemType_ItemTypeTrinket:
		return true
	case proto.ItemType_ItemTypeWeapon:
		return playerCanDualWield &&
			item.HandType != proto.HandType_HandTypeTwoHand &&
			item.HandType != proto.HandType_HandTypeMainHand &&
			item.HandType != proto.HandType_HandTypeOffHand
	default:
		return false
	}
}

// Capture how many copies of each item are available (selected + equipped) before dedup
// collapses them. An item may only fill both of its slots when at least two copies exist.
func (generator *bulkSimCandidateGenerator) initCopyCounts() {
	generator.copyCounts = make(map[itemSpecCacheKey]int)
	for _, bulkSlot := range []BulkSimItemSlot{BulkSimItemSlotHandWeapon, BulkSimItemSlotFinger, BulkSimItemSlotTrinket} {
		for _, option := range generator.selectedByBulkSlot[bulkSlot] {
			generator.copyCounts[buildItemSpecKey(option.spec)]++
		}
	}
}

// Whether this item may occupy both of its slots at once: the item allows it and the batch
// actually holds two copies.
func (generator *bulkSimCandidateGenerator) hasTwoCopies(option bulkSimCandidateOption, item core.Item) bool {
	return canStackTwoCopies(item, generator.playerCanDualWield) && generator.copyCounts[buildItemSpecKey(option.spec)] >= 2
}

func (generator *bulkSimCandidateGenerator) initGroupedSlotPairs() {
	for _, bulkSlot := range []BulkSimItemSlot{BulkSimItemSlotFinger, BulkSimItemSlotTrinket} {
		options := generator.selectedByBulkSlot[bulkSlot]
		if len(options) == 0 {
			continue
		}
		var pairs [][2]bulkSimCandidateOption
		if frozenItem := generator.frozenItems[bulkSlot]; frozenItem != nil {
			pairs = make([][2]bulkSimCandidateOption, 0, len(options))
			frozenSpec := frozenItem.ToItemSpecProto()
			for _, option := range options {
				if candidateOptionEqualsItem(option, *frozenItem) &&
					!generator.hasTwoCopies(option, *frozenItem) {
					continue
				}
				if excludesEachOther(*frozenItem, option.item) {
					continue
				}
				frozenOption := bulkSimCandidateOption{spec: frozenSpec, item: *frozenItem}
				// A frozen item stays in the slot it is worn in: replaceItem takes the enchant from that slot.
				if generator.frozenSlots[bulkSlot] == BulkSimItemSlotToItemSlotPairs[bulkSlot][1] {
					pairs = append(pairs, [2]bulkSimCandidateOption{option, frozenOption})
				} else {
					pairs = append(pairs, [2]bulkSimCandidateOption{frozenOption, option})
				}
			}
		} else {
			pairs = make([][2]bulkSimCandidateOption, 0, len(options)*(len(options)-1)/2)
			for i := range options {
				twoCopies := generator.hasTwoCopies(options[i], options[i].item)
				if twoCopies {
					pairs = append(pairs, [2]bulkSimCandidateOption{options[i], options[i]})
				}
				for j := i + 1; j < len(options); j++ {
					if !twoCopies && candidateOptionsShareItem(options[i], options[j]) {
						continue
					}
					if excludesEachOther(options[i].item, options[j].item) {
						continue
					}
					pairs = append(pairs, [2]bulkSimCandidateOption{options[i], options[j]})
				}
			}
		}
		if len(pairs) == 0 {
			pairs = generator.singleItemPairs(bulkSlot, options)
		}
		generator.groupedPairsBySlot[bulkSlot] = pairs
	}
}

// When no two items can be worn together, each item is a candidate alone and the other slot stays
// empty. A worn item stays in the slot it is worn in, and any other item goes in the first slot. A
// frozen item is the only candidate, in its own slot with its own enchant.
func (generator *bulkSimCandidateGenerator) singleItemPairs(bulkSlot BulkSimItemSlot, options []bulkSimCandidateOption) [][2]bulkSimCandidateOption {
	slots := BulkSimItemSlotToItemSlotPairs[bulkSlot]
	if frozenItem := generator.frozenItems[bulkSlot]; frozenItem != nil {
		frozenOption := bulkSimCandidateOption{spec: frozenItem.ToItemSpecProto(), item: *frozenItem}
		if generator.frozenSlots[bulkSlot] == slots[1] {
			return [][2]bulkSimCandidateOption{{{}, frozenOption}}
		}
		return [][2]bulkSimCandidateOption{{frozenOption, {}}}
	}
	secondSlotItem := generator.baseEquipment[slots[1]]
	pairs := make([][2]bulkSimCandidateOption, 0, len(options))
	for _, option := range options {
		if secondSlotItem.ID != 0 && candidateOptionEqualsItem(option, secondSlotItem) {
			pairs = append(pairs, [2]bulkSimCandidateOption{{}, option})
		} else {
			pairs = append(pairs, [2]bulkSimCandidateOption{option, {}})
		}
	}
	return pairs
}

// The raw combination space is a plain product over the bulk slots and nothing bounds it.
// The product is clamped only to keep it inside the int32 result fields and out of
// overflow, never to refuse the request.
const maxBulkRawCombinations = math.MaxInt32
const maxBulkCandidatePreallocation = 1 << 16

func saturatingCombinationsMul(rawCombinations int, factor int) int {
	if factor == 0 {
		return 0
	}
	if rawCombinations > maxBulkRawCombinations/factor {
		return maxBulkRawCombinations
	}
	return rawCombinations * factor
}

func (generator *bulkSimCandidateGenerator) rawCombinationsCount() int {
	if generator.settings.GetSingleChange() {
		return len(generator.singleChangeSets)
	}
	rawCombinations := len(generator.weaponCombos)
	if rawCombinations == 0 {
		rawCombinations = 1
	}
	for _, bulkSlot := range bulkSimNonWeaponOrder {
		numOptions := len(generator.selectedByBulkSlot[bulkSlot])
		if numOptions == 0 {
			continue
		}
		if bulkSlot == BulkSimItemSlotFinger || bulkSlot == BulkSimItemSlotTrinket {
			rawCombinations = saturatingCombinationsMul(rawCombinations, len(generator.groupedPairsBySlot[bulkSlot]))
		} else {
			rawCombinations = saturatingCombinationsMul(rawCombinations, numOptions)
		}
	}
	return rawCombinations
}

// The combinations a run sims: those of the raw space that wear no more items of a limit category than the category
// allows.
func (generator *bulkSimCandidateGenerator) combinationsCount() int {
	if generator.settings.GetSingleChange() {
		return len(generator.singleChangeSets)
	}
	// The worn items are options too, so this covers the whole table.
	for _, options := range generator.selectedByBulkSlot {
		for _, option := range options {
			if option.item.LimitCategory != 0 {
				table := generator.newCombinationTable()
				return table.withinLimitsCount()
			}
		}
	}
	return generator.rawCombinationsCount()
}

type slotItem struct {
	slot  proto.ItemSlot
	spec  core.ItemSpec
	limit int // 1 + the index of the item's limit category in combinationTable.limits, 0 for none.
}

// Every part of a candidate, resolved once: the baseline items, and per mixed-radix digit of the
// combination index the slots each choice fills. A choice resolves the same way in every
// combination, as its carry-over enchant comes from the baseline item in its slot.
//
// A limit state packs how many items of each limit category a set wears into one int, one digit per category in base
// limit + 1. The limit fields stay empty when no item in the table has a category.
type combinationTable struct {
	base      core.EquipmentSpec
	digits    [][][]slotItem
	limits    []int32 // Per limit category the table holds, how many of its items a set may wear.
	strides   []int   // Per limit category, the place value of its count in a limit state.
	baseState int     // The limit state of the baseline items no digit replaces, -1 when they wear too many already.
}

// The worn gear as every candidate starts from: ring enchants stripped for a player without
// Enchanting, and no off hand under a two-hander.
func (generator *bulkSimCandidateGenerator) baseGearSpec() core.EquipmentSpec {
	var base core.EquipmentSpec
	for slot, item := range generator.baseEquipment {
		base[slot] = generator.slotSpec(proto.ItemSlot(slot), item)
	}
	if generator.wearsTwoHander() {
		base[proto.ItemSlot_ItemSlotOffHand] = core.ItemSpec{}
	}
	return base
}

func (generator *bulkSimCandidateGenerator) wearsTwoHander() bool {
	return generator.baseEquipment.MainHand().HandType == proto.HandType_HandTypeTwoHand
}

func (generator *bulkSimCandidateGenerator) newCombinationTable() combinationTable {
	table := combinationTable{base: generator.baseGearSpec()}
	categories := make(map[int32]int)
	limitOf := func(item core.Item) int {
		if item.LimitCategory == 0 {
			return 0
		}
		if _, ok := categories[item.LimitCategory]; !ok {
			categories[item.LimitCategory] = len(table.limits)
			table.limits = append(table.limits, max(item.LimitQuantity, 1))
		}
		return categories[item.LimitCategory] + 1
	}

	if len(generator.weaponCombos) > 0 {
		choices := make([][]slotItem, 0, len(generator.weaponCombos))
		for _, combo := range generator.weaponCombos {
			mainHand := generator.baseEquipment[proto.ItemSlot_ItemSlotMainHand]
			if combo[0] != nil {
				mainHand = generator.resolveItem(proto.ItemSlot_ItemSlotMainHand, *combo[0])
			}
			offHand := generator.baseEquipment[proto.ItemSlot_ItemSlotOffHand]
			if combo[1] != nil {
				offHand = generator.resolveItem(proto.ItemSlot_ItemSlotOffHand, *combo[1])
			}
			if mainHand.HandType == proto.HandType_HandTypeTwoHand {
				offHand = core.Item{}
			}
			choices = append(choices, []slotItem{
				{slot: proto.ItemSlot_ItemSlotMainHand, spec: itemSpecOf(mainHand), limit: limitOf(mainHand)},
				{slot: proto.ItemSlot_ItemSlotOffHand, spec: itemSpecOf(offHand), limit: limitOf(offHand)},
			})
		}
		table.digits = append(table.digits, choices)
	}

	for _, bulkSlot := range bulkSimNonWeaponOrder {
		options := generator.selectedByBulkSlot[bulkSlot]
		if len(options) == 0 {
			continue
		}
		if bulkSlot == BulkSimItemSlotFinger || bulkSlot == BulkSimItemSlotTrinket {
			slots := BulkSimItemSlotToItemSlotPairs[bulkSlot]
			pairs := generator.groupedPairsBySlot[bulkSlot]
			choices := make([][]slotItem, 0, len(pairs))
			for _, pair := range pairs {
				choice := make([]slotItem, 2)
				for i, option := range pair {
					choice[i].slot = slots[i]
					if option.spec != nil { // The empty half of a single-item pair leaves its slot empty.
						item := generator.resolveItem(slots[i], option)
						choice[i].spec = generator.slotSpec(slots[i], item)
						choice[i].limit = limitOf(item)
					}
				}
				choices = append(choices, choice)
			}
			table.digits = append(table.digits, choices)
			continue
		}
		slot := BulkSimItemSlotToSingleItemSlot[bulkSlot]
		choices := make([][]slotItem, 0, len(options))
		for _, option := range options {
			item := generator.resolveItem(slot, option)
			choices = append(choices, []slotItem{{slot: slot, spec: itemSpecOf(item), limit: limitOf(item)}})
		}
		table.digits = append(table.digits, choices)
	}

	var replaced [core.NumItemSlots]bool
	for _, choices := range table.digits {
		for _, placed := range choices[0] {
			replaced[placed.slot] = true
		}
	}
	var fixed []slotItem
	for slot, spec := range table.base {
		if !replaced[slot] && spec.ID != 0 {
			fixed = append(fixed, slotItem{limit: limitOf(generator.baseEquipment[slot])})
		}
	}
	if len(table.limits) == 0 {
		return table
	}
	table.strides = make([]int, len(table.limits))
	stride := 1
	for i, limit := range table.limits {
		table.strides[i] = stride
		stride *= int(limit) + 1
	}
	if state, ok := table.place(0, fixed); ok {
		table.baseState = state
	} else {
		table.baseState = -1
	}
	return table
}

// The limit state once the choice's items are worn, and false when that wears more items of a category than it allows.
func (table *combinationTable) place(state int, choice []slotItem) (int, bool) {
	for _, placed := range choice {
		if placed.limit == 0 {
			continue
		}
		i := placed.limit - 1
		if state/table.strides[i]%(int(table.limits[i])+1) == int(table.limits[i]) {
			return state, false
		}
		state += table.strides[i]
	}
	return state, true
}

// Whether the set at the combination index wears no more items of any limit category than the category allows.
func (table *combinationTable) withinLimits(comboIdx int) bool {
	if len(table.limits) == 0 {
		return true
	}
	state := table.baseState
	if state < 0 {
		return false
	}
	for _, choices := range table.digits {
		var ok bool
		if state, ok = table.place(state, choices[comboIdx%len(choices)]); !ok {
			return false
		}
		comboIdx /= len(choices)
	}
	return true
}

// How many combinations withinLimits accepts, counted digit by digit over the limit states the digits so far reach.
// Each state's count is clamped like the raw space, so the total is the exact count up to maxBulkRawCombinations.
func (table *combinationTable) withinLimitsCount() int {
	if table.baseState < 0 {
		return 0
	}
	counts := map[int]int{table.baseState: 1}
	for _, choices := range table.digits {
		next := make(map[int]int, len(counts))
		for state, count := range counts {
			for _, choice := range choices {
				if placed, ok := table.place(state, choice); ok {
					next[placed] = min(next[placed]+count, maxBulkRawCombinations)
				}
			}
		}
		counts = next
	}
	total := 0
	for _, count := range counts {
		total = min(total+count, maxBulkRawCombinations)
	}
	return total
}

func (generator *bulkSimCandidateGenerator) resolveItem(slot proto.ItemSlot, option bulkSimCandidateOption) core.Item {
	if existing := generator.baseEquipment[slot]; existing.ID != 0 {
		return replaceItem(existing, option)
	}
	return createSelectedItem(option)
}

func itemSpecOf(item core.Item) core.ItemSpec {
	return core.ItemSpec{ID: item.ID, RandomSuffix: item.RandomSuffix.ID, Enchant: item.Enchant.EffectID}
}

// A ring enchant needs Enchanting: without it both ring slots come out unenchanted, the baseline's
// and a selected ring's own enchant included.
func (generator *bulkSimCandidateGenerator) slotSpec(slot proto.ItemSlot, item core.Item) core.ItemSpec {
	spec := itemSpecOf(item)
	if !generator.playerIsEnchanter && (slot == proto.ItemSlot_ItemSlotFinger1 || slot == proto.ItemSlot_ItemSlotFinger2) {
		spec.Enchant = 0
	}
	return spec
}

// Builds the gear for one combination index.
func (table *combinationTable) gear(comboIdx int) *proto.EquipmentSpec {
	items := table.base
	for _, choices := range table.digits {
		for _, placed := range choices[comboIdx%len(choices)] {
			items[placed.slot] = placed.spec
		}
		comboIdx /= len(choices)
	}
	return equipmentSpecProto(items)
}

// The item specs share one backing array, so a gear set costs a fixed handful of allocations.
func equipmentSpecProto(items core.EquipmentSpec) *proto.EquipmentSpec {
	specs := make([]proto.ItemSpec, len(items))
	gear := &proto.EquipmentSpec{Items: make([]*proto.ItemSpec, len(items))}
	for slot, item := range items {
		specs[slot].Id = item.ID
		specs[slot].RandomSuffix = item.RandomSuffix
		specs[slot].Enchant = item.Enchant
		gear.Items[slot] = &specs[slot]
	}
	return gear
}
