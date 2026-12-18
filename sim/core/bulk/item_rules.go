package bulk

import (
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

func replaceItem(existing core.Item, option bulkSimCandidateOption) core.Item {
	itemSpec := existing.ToItemSpecProto()
	itemSpec.Id = option.spec.GetId()
	itemSpec.RandomSuffix = option.spec.GetRandomSuffix()

	if option.enchant != 0 {
		itemSpec.Enchant = option.enchant
	} else if !core.EnchantAppliesToItem(itemSpec.GetEnchant(), option.item) {
		itemSpec.Enchant = 0
	}

	return core.NewItem(core.ItemSpec{
		ID:           itemSpec.GetId(),
		RandomSuffix: itemSpec.GetRandomSuffix(),
		Enchant:      itemSpec.GetEnchant(),
	})
}

func createSelectedItem(option bulkSimCandidateOption) core.Item {
	enchant := option.spec.GetEnchant()
	if option.enchant != 0 {
		enchant = option.enchant
	}
	return core.NewItem(core.ItemSpec{
		ID:           option.spec.GetId(),
		RandomSuffix: option.spec.GetRandomSuffix(),
		Enchant:      enchant,
	})
}

// Unique-Equipped: two copies of a unique item cannot be worn together, nor two items of a limit category that allows
// one.
func excludesEachOther(item core.Item, other core.Item) bool {
	return (item.Unique && item.ID == other.ID) ||
		(item.LimitCategory != 0 && item.LimitCategory == other.LimitCategory && item.LimitQuantity <= 1)
}

// Whether the gear holds more items of the item's limit category than the category allows, counting the item in `slot`
// and every other slot's item. A category with no quantity allows one.
func exceedsLimitQuantity(gear core.EquipmentSpec, item core.Item, slot proto.ItemSlot) bool {
	if item.LimitCategory == 0 {
		return false
	}
	worn := int32(1)
	for other, spec := range gear {
		if proto.ItemSlot(other) == slot || spec.ID == 0 {
			continue
		}
		if wornItem := core.GetItemByID(spec.ID); wornItem != nil && wornItem.LimitCategory == item.LimitCategory {
			worn++
		}
	}
	return worn > max(item.LimitQuantity, 1)
}

// The slots an item fits that the player can equip it in, in EligibleSlotsForItem's order.
func (generator *bulkSimCandidateGenerator) equippableSlots(item core.Item) []proto.ItemSlot {
	return core.FilterSlice(core.EligibleSlotsForItem(&item), func(slot proto.ItemSlot) bool {
		return canEquipItem(item, generator.playerClass, generator.playerSpec, slot)
	})
}

func canEquipItem(item core.Item, playerClass proto.Class, playerSpec proto.Spec, slot proto.ItemSlot) bool {
	if item.Type == proto.ItemType_ItemTypeFinger || item.Type == proto.ItemType_ItemTypeTrinket {
		return true
	}
	if item.Type == proto.ItemType_ItemTypeWeapon {
		eligibleWeaponTypes := core.ClassWeaponTypeCapabilities[playerClass]
		eligibleWeaponType, ok := eligibleWeaponTypes[item.WeaponType]
		if !ok {
			return false
		}
		if (item.HandType == proto.HandType_HandTypeOffHand || (item.HandType == proto.HandType_HandTypeOneHand && slot == proto.ItemSlot_ItemSlotOffHand)) && item.WeaponType != proto.WeaponType_WeaponTypeShield && item.WeaponType != proto.WeaponType_WeaponTypeOffHand && !core.SpecCanDualWieldCapabilities[playerSpec] {
			return false
		}
		if item.HandType == proto.HandType_HandTypeTwoHand && !eligibleWeaponType.CanUseTwoHand {
			return false
		}
		if item.HandType == proto.HandType_HandTypeTwoHand && slot == proto.ItemSlot_ItemSlotOffHand {
			return false
		}
		return true
	}
	if item.Type == proto.ItemType_ItemTypeRanged {
		return slices.Contains(core.ClassRangedWeaponTypeCapabilities[playerClass], item.RangedWeaponType)
	}
	classArmorTypes := core.ClassArmorTypeCapabilities[playerClass]
	if len(classArmorTypes) == 0 {
		return false
	}
	maxArmorType := classArmorTypes[0]
	return maxArmorType >= item.ArmorType
}
