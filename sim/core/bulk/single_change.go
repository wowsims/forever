package bulk

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

// The selected items worn in no slot, in request order. A copy of a worn item, under any enchant,
// is no new item.
func (generator *bulkSimCandidateGenerator) newItemOptions() ([]bulkSimCandidateOption, error) {
	worn := make(map[itemSpecCacheKey]bool, core.NumItemSlots)
	for _, item := range generator.baseEquipment {
		if item.ID != 0 {
			worn[itemKeyOf(item)] = true
		}
	}

	var options []bulkSimCandidateOption
	for _, selectedItem := range generator.settings.GetItems() {
		if selectedItem == nil || selectedItem.GetId() == 0 || worn[buildItemSpecKey(selectedItem)] {
			continue
		}
		option, err := newSelectedItemOption(selectedItem)
		if err != nil {
			return nil, err
		}
		options = append(options, option)
	}
	return options, nil
}

// The other slot of a ring, trinket or hand pair.
func pairedSlot(slot proto.ItemSlot) proto.ItemSlot {
	pair := BulkSimItemSlotToItemSlotPairs[getBulkItemSlotFromSlot(slot, true)]
	if pair[0] == slot {
		return pair[1]
	}
	return pair[0]
}

// One gear set per placement of a new item: each slot it fits, crossed with that slot's pool and, for a
// hand, with the other hand's partners. Everything else stays as worn. A set that repeats the baseline or an
// earlier set is dropped, as is one that wears more items of a limit category than the category allows.
func (generator *bulkSimCandidateGenerator) singleChangeGearSets() ([]core.EquipmentSpec, error) {
	options, err := generator.newItemOptions()
	if err != nil {
		return nil, err
	}
	pools := generator.playerEnchantPools()
	base := generator.baseGearSpec()

	var sets []core.EquipmentSpec
	seen := map[core.EquipmentSpec]bool{base: true}
	add := func(gear core.EquipmentSpec, item core.Item, slot proto.ItemSlot) {
		if !seen[gear] && !exceedsLimitQuantity(gear, item, slot) {
			seen[gear] = true
			sets = append(sets, gear)
		}
	}

	for _, option := range options {
		for _, slot := range generator.equippableSlots(option.item) {
			// With dual wield off each hand reads its own row, and either finger the Finger1 row.
			for _, variant := range enchantVariants(option, pools.poolFor(getBulkItemSlotFromSlot(slot, false))) {
				gear := base
				gear[slot] = generator.slotSpec(slot, generator.resolveItem(slot, variant))
				switch slot {
				case proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand:
					for _, partner := range generator.otherHandPartners(base, option.item, slot) {
						gear[pairedSlot(slot)] = partner
						add(gear, option.item, slot)
					}
					continue
				case proto.ItemSlot_ItemSlotFinger1, proto.ItemSlot_ItemSlotFinger2, proto.ItemSlot_ItemSlotTrinket1, proto.ItemSlot_ItemSlotTrinket2:
					if excludesEachOther(option.item, generator.baseEquipment[pairedSlot(slot)]) {
						continue
					}
				}
				add(gear, option.item, slot)
			}
		}
	}
	return sets, nil
}

// What goes in the other hand beside a new item in `slot`. A two-hander, which only the main hand takes, leaves the off
// hand empty. Any other item under a worn two-hander has none, so it makes no candidate: in place of the two-hander it
// would leave the other hand empty.
func (generator *bulkSimCandidateGenerator) otherHandPartners(base core.EquipmentSpec, newItem core.Item, slot proto.ItemSlot) []core.ItemSpec {
	if newItem.HandType == proto.HandType_HandTypeTwoHand {
		return []core.ItemSpec{{}}
	}
	if generator.wearsTwoHander() {
		return nil
	}
	return generator.handPartners(base, newItem, slot, pairedSlot(slot))
}

// The other hand as worn, then for a dual wielder the one-hander worn in the new item's hand moved
// across. A moved weapon keeps its own enchant: only the new item takes the slot's carry-over.
func (generator *bulkSimCandidateGenerator) handPartners(base core.EquipmentSpec, newItem core.Item, placedSlot proto.ItemSlot, partnerSlot proto.ItemSlot) []core.ItemSpec {
	var partners []core.ItemSpec
	if stays := base[partnerSlot]; stays.ID == 0 || !excludesEachOther(newItem, generator.baseEquipment[partnerSlot]) {
		partners = append(partners, stays)
	}
	moved := generator.baseEquipment[placedSlot]
	if generator.playerCanDualWield && moved.ID != 0 && moved.HandType == proto.HandType_HandTypeOneHand &&
		canEquipItem(moved, generator.playerClass, generator.playerSpec, partnerSlot) && !excludesEachOther(newItem, moved) {
		partners = append(partners, base[placedSlot])
	}
	return partners
}
