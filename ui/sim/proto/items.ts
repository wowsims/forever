// What a player may equip: item and enchant eligibility, weapon-type rules and
// the gear identity keys the reforge cache is keyed on.
import {
	EnchantProcKind,
	EnchantType,
	EquipmentSpec,
	HandType,
	ItemRandomSuffix,
	ItemSlot,
	ItemType,
	Profession,
	RangedWeaponType,
	Spec,
	Stat,
	WeaponType,
} from '@generated/proto/common';
import { UIEnchant as Enchant, UIItem as Item } from '@generated/proto/ui';

import { PlayerSpec } from '../player/player_spec';
import { PlayerSpecs } from '../player/specs';
import { intersection, swap } from '../utils/collections';
import type { Gear } from './gear';
import { BLUNT_WEAPON_TYPES, ITEM_TYPE_TO_SLOTS, SHARP_WEAPON_TYPES } from './sim_tables_auto_gen';
import { pseudoStatArrayOf, statArrayOf } from './stats';

export function isSharpWeaponType(weaponType: WeaponType): boolean {
	return SHARP_WEAPON_TYPES.includes(weaponType);
}

export function isBluntWeaponType(weaponType: WeaponType): boolean {
	return BLUNT_WEAPON_TYPES.includes(weaponType);
}

// Returns true if this item may be equipped in at least 1 slot for the given Spec.
export function canEquipItem<SpecType extends Spec>(item: Item, playerSpec: PlayerSpec<SpecType>, slot: ItemSlot | undefined): boolean {
	const playerClass = PlayerSpecs.getPlayerClass(playerSpec);
	if (item.classAllowlist.length > 0 && !item.classAllowlist.includes(playerClass.classID)) {
		return false;
	}

	if ([ItemType.ItemTypeFinger, ItemType.ItemTypeTrinket].includes(item.type)) {
		return true;
	}

	if (item.type == ItemType.ItemTypeWeapon) {
		const eligibleWeaponType = playerClass.weaponTypes.find(wt => wt.weaponType == item.weaponType);
		if (!eligibleWeaponType) {
			return false;
		}

		if (
			(item.handType == HandType.HandTypeOffHand || (item.handType == HandType.HandTypeOneHand && slot == ItemSlot.ItemSlotOffHand)) &&
			![WeaponType.WeaponTypeShield, WeaponType.WeaponTypeOffHand].includes(item.weaponType) &&
			!playerSpec.canDualWield
		) {
			return false;
		}

		if (item.handType == HandType.HandTypeTwoHand && !eligibleWeaponType.canUseTwoHand) {
			return false;
		}
		if (item.handType == HandType.HandTypeTwoHand && slot == ItemSlot.ItemSlotOffHand) {
			return false;
		}

		return true;
	}

	if (item.type == ItemType.ItemTypeRanged) {
		return playerClass.rangedWeaponTypes.includes(item.rangedWeaponType);
	}

	// At this point, we know the item is an armor piece (feet, chest, legs, etc).
	return playerClass.armorTypes[0] >= item.armorType;
}

export const baseIlvl = (item: Item): number => item.scalingOptions?.[0]?.ilvl || item.ilvl;

// The stats an item adds by itself at its base item level (scaling option 0), against a mob type included, and those its effects grant, whatever triggers them.
export function itemGrantedStats(item: Item): Set<Stat> {
	const base = item.scalingOptions[0];
	const own = Object.entries(base?.stats ?? {})
		.filter(([, value]) => value > 0)
		.map(([stat]) => Number(stat) as Stat);
	const versus = (base?.mobTypeStats ?? []).flatMap(entry => carriedStats(statArrayOf(entry.unitStats)));
	return new Set([...own, ...versus, ...item.effectStats].map(asFilterStat));
}

// The gear stat filter counts Armor (No Mods) as Armor: it offers and matches it as Armor. Bonus Armor stays its own stat.
const asFilterStat = (stat: Stat): Stat => (stat === Stat.StatArmorNoMods ? Stat.StatArmor : stat);

// The stats a stat array holds above zero, as the gear stat filter names them.
export const carriedStats = (values: ReadonlyArray<number>): Stat[] => values.flatMap((value, stat) => (value > 0 ? [asFilterStat(stat)] : []));

// Whether the item carries every one of the stats: by itself or its effects, or together with one of the random suffixes it can roll.
export function itemCarriesStats(item: Item, suffixes: ReadonlyArray<ItemRandomSuffix>, stats: ReadonlyArray<Stat>): boolean {
	const granted = itemGrantedStats(item);
	const covers = (suffixStats: ReadonlyArray<Stat>) => stats.every(stat => granted.has(asFilterStat(stat)) || suffixStats.includes(asFilterStat(stat)));
	return suffixes.length ? suffixes.some(suffix => covers(carriedStats(statArrayOf(suffix.unitStats)))) : covers([]);
}

export function getEligibleItemSlots(item: Item): Array<ItemSlot> {
	if (ITEM_TYPE_TO_SLOTS[item.type]) {
		return ITEM_TYPE_TO_SLOTS[item.type]!;
	}

	if (item.type == ItemType.ItemTypeWeapon) {
		if (item.handType == HandType.HandTypeMainHand) {
			return [ItemSlot.ItemSlotMainHand];
		} else if (item.handType == HandType.HandTypeOffHand) {
			return [ItemSlot.ItemSlotOffHand];
		} else {
			return [ItemSlot.ItemSlotMainHand, ItemSlot.ItemSlotOffHand];
		}
	}

	// Should never reach here
	throw new Error('Could not find item slots for item: ' + Item.toJsonString(item));
}

export const isSecondaryItemSlot = (slot: ItemSlot) => slot === ItemSlot.ItemSlotFinger2 || slot === ItemSlot.ItemSlotTrinket2;

// Returns whether the given main-hand and off-hand items can be worn at the
// same time.
export function validWeaponCombo(mainHand: Item | null | undefined, offHand: Item | null | undefined): boolean {
	return mainHand?.handType != HandType.HandTypeTwoHand && offHand?.handType != HandType.HandTypeTwoHand;
}

// Whether the two cannot be worn together: the same Unique-Equipped item, or two items of one limit category.
export const itemsExcludeEachOther = (a: Item, b: Item): boolean =>
	(a.unique && a.id === b.id) || (a.limitCategory !== 0 && a.limitCategory === b.limitCategory);

export function getEligibleEnchantSlots(enchant: Enchant): Array<ItemSlot> {
	return [enchant.type]
		.concat(enchant.extraTypes || [])
		.map(type => {
			if (ITEM_TYPE_TO_SLOTS[type]) {
				return ITEM_TYPE_TO_SLOTS[type]!;
			}

			if (type == ItemType.ItemTypeWeapon) {
				return [ItemSlot.ItemSlotMainHand, ItemSlot.ItemSlotOffHand];
			}

			// Should never reach here
			throw new Error('Could not find item slots for enchant: ' + Enchant.toJsonString(enchant));
		})
		.flat();
}

export function isOffHandOnlyEnchant(enchant: Enchant): boolean {
	return enchant.enchantType === EnchantType.EnchantTypeShield || enchant.enchantType === EnchantType.EnchantTypeOffHand;
}

export function enchantAppliesToItem(enchant: Enchant, item: Item): boolean {
	const sharedSlots = intersection(getEligibleEnchantSlots(enchant), getEligibleItemSlots(item));
	if (!sharedSlots.length) return false;

	if (enchant.enchantType === EnchantType.EnchantTypeTwoHand && item.handType !== HandType.HandTypeTwoHand) return false;

	if (enchant.enchantType === EnchantType.EnchantTypeStaff && item.weaponType !== WeaponType.WeaponTypeStaff) return false;

	if (enchant.enchantType === EnchantType.EnchantTypeShield && item.weaponType !== WeaponType.WeaponTypeShield) return false;

	if ((enchant.enchantType === EnchantType.EnchantTypeOffHand) !== (item.weaponType === WeaponType.WeaponTypeOffHand)) return false;

	if (item.weaponType === WeaponType.WeaponTypeShield && enchant.enchantType !== EnchantType.EnchantTypeShield) return false;

	if (enchant.type == ItemType.ItemTypeRanged) {
		if (
			![RangedWeaponType.RangedWeaponTypeBow, RangedWeaponType.RangedWeaponTypeCrossbow, RangedWeaponType.RangedWeaponTypeGun].includes(
				item.rangedWeaponType,
			)
		)
			return false;
	}

	if (item.rangedWeaponType != RangedWeaponType.RangedWeaponTypeWand && item.rangedWeaponType > 0 && enchant.type != ItemType.ItemTypeRanged) {
		return false;
	}

	return true;
}

export function canEquipEnchant<SpecType extends Spec>(enchant: Enchant, playerSpec: PlayerSpec<SpecType>, hasEnchanting: boolean): boolean {
	if (enchant.classAllowlist.length > 0 && !enchant.classAllowlist.includes(playerSpec.classID)) {
		return false;
	}

	// This enchant requires the Enchanting profession.
	if (enchant.requiredProfession == Profession.Enchanting && !hasEnchanting) {
		return false;
	}

	return true;
}

// An enchant with no proc that grants stats, pseudo-stats or weapon damage: its EP is the whole of its worth.
export const isStaticEnchant = (enchant: Enchant): boolean =>
	enchant.procKind === EnchantProcKind.EnchantProcKindNone &&
	(statArrayOf(enchant.unitStats).some(value => value !== 0) ||
		pseudoStatArrayOf(enchant.unitStats).some(value => value !== 0) ||
		enchant.weaponDamage !== 0);

/**
 * Fingerprint for comparing or deduplicating gear sets: item, random suffix and enchant.
 *
 * NOT a cache key. Use getReforgeCacheGearKey for anything that keys an optimizer result.
 */
export function getGearIdentityKey(spec: EquipmentSpec): string {
	return buildGearKey(spec);
}

export const gearIdentityKey = (gear: Gear): string => getGearIdentityKey(gear.asSpec());

/**
 * Cache key for an optimizer result: the identity fingerprint plus each frozen slot's
 * frozen marker.
 */
export function getReforgeCacheGearKey(spec: EquipmentSpec, frozenItemSlots?: readonly ItemSlot[]): string {
	return buildGearKey(spec, frozenItemSlots);
}

function buildGearKey(spec: EquipmentSpec, frozenItemSlots?: readonly ItemSlot[]): string {
	const items = spec.items;
	const frozenSlots = frozenItemSlots ?? [];
	const frozenSlotMask = frozenSlots.length ? new Uint8Array(items.length) : undefined;
	if (frozenSlotMask) {
		for (let i = 0; i < frozenSlots.length; i++) {
			const slot = frozenSlots[i];
			if (slot >= 0 && slot < items.length) {
				frozenSlotMask[slot] = 1;
			}
		}
	}
	const itemKeys = new Array<string>(items.length);
	for (let slotIdx = 0; slotIdx < items.length; slotIdx++) {
		const item = items[slotIdx];
		if (!item?.id) {
			itemKeys[slotIdx] = '';
			continue;
		}

		const itemSlot = slotIdx as ItemSlot;
		const isFrozen = !!frozenSlotMask?.[itemSlot];
		const reforgeFingerprint = 0;
		itemKeys[slotIdx] = [item.id, item.randomSuffix ?? 0, item.enchant ?? 0, reforgeFingerprint].join(':');
		// Frozen-ness has to travel with the item through the paired-slot normalization
		// below, or swapping two rings with one of them frozen collapses to a single key
		// while the optimizer (which freezes by slot index) must leave a different ring
		// alone in each case.
		if (isFrozen) {
			itemKeys[slotIdx] += ':frozen';
		}
	}

	const reorderPairedSlots = (firstSlot: ItemSlot, secondSlot: ItemSlot): void => {
		if (itemKeys[firstSlot] > itemKeys[secondSlot]) {
			swap(itemKeys, firstSlot, secondSlot);
		}
	};

	// Normalize interchangeable slots so equivalent gear layouts share a cache key.
	reorderPairedSlots(ItemSlot.ItemSlotFinger1, ItemSlot.ItemSlotFinger2);
	reorderPairedSlots(ItemSlot.ItemSlotTrinket1, ItemSlot.ItemSlotTrinket2);

	return itemKeys.join('|');
}
