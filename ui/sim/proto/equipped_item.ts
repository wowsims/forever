import { ItemRandomSuffix, ItemSlot, ItemSpec, Profession, PseudoStat, ScalingItemProperties } from '@generated/proto/common';
import { UIEnchant as Enchant, UIItem as Item } from '@generated/proto/ui';

import { distinct } from '../utils/collections';
import { ActionId } from './action_id';
import { enchantAppliesToItem } from './items';
import { pseudoStatArrayOf, statArrayOf, Stats } from './stats';

// The damage range the item deals with the suffix: one that reduces caster DPS swaps in the range the item carries for it.
export const getWeaponDamageRange = (item: Item, upgradeStep: 0, randomSuffix?: ItemRandomSuffix | null) => {
	const scalingOptions = item.scalingOptions[upgradeStep];
	const reduced = randomSuffix?.reducedCasterDps ? scalingOptions.reducedCasterWeaponDamage : undefined;
	const { weaponDamageMin, weaponDamageMax } = reduced ?? scalingOptions;
	return { weaponDamageMin, weaponDamageMax };
};

export const getWeaponDPS = (item: Item, upgradeStep: 0, randomSuffix?: ItemRandomSuffix | null): number => {
	const { weaponDamageMin, weaponDamageMax } = getWeaponDamageRange(item, upgradeStep, randomSuffix);
	return (weaponDamageMin + weaponDamageMax) / 2 / (item.weaponSpeed || 1);
};

// A hand's weapon pseudo stats. The ranged hand's speed counts in attacks per second, the melee hands' in seconds.
const WEAPON_HAND_PSEUDO_STATS: Partial<Record<ItemSlot, { dps: PseudoStat; averageHit: PseudoStat; speed: PseudoStat; perAttack?: boolean }>> = {
	[ItemSlot.ItemSlotMainHand]: {
		dps: PseudoStat.PseudoStatMainHandDps,
		averageHit: PseudoStat.PseudoStatMainHandAverageHit,
		speed: PseudoStat.PseudoStatMainHandWeaponSpeed,
	},
	[ItemSlot.ItemSlotOffHand]: {
		dps: PseudoStat.PseudoStatOffHandDps,
		averageHit: PseudoStat.PseudoStatOffHandAverageHit,
		speed: PseudoStat.PseudoStatOffHandWeaponSpeed,
	},
	[ItemSlot.ItemSlotRanged]: {
		dps: PseudoStat.PseudoStatRangedDps,
		averageHit: PseudoStat.PseudoStatRangedAverageHit,
		speed: PseudoStat.PseudoStatRangedAttacksPerSecond,
		perAttack: true,
	},
};

// A hand's average hit and weapon speed share its DPS row's exclusion: stat weights solve the three from the same runs.
const EXCLUSION_PSEUDO_STATS = new Map(
	Object.values(WEAPON_HAND_PSEUDO_STATS).flatMap(hand => [
		[hand.averageHit, hand.dps],
		[hand.speed, hand.dps],
	]),
);
export const exclusionPseudoStat = (pseudoStat: PseudoStat): PseudoStat => EXCLUSION_PSEUDO_STATS.get(pseudoStat) ?? pseudoStat;

// The weights with each hand's average hit folded into its DPS at the speed of the weapon it holds: what a point of DPS
// is worth on that weapon, for a reader that weighs a weapon by its DPS alone. The speed weight has no place there.
export const withAverageHitInDps = (weights: Stats, weaponSpeedIn: (slot: ItemSlot) => number): Stats =>
	Object.entries(WEAPON_HAND_PSEUDO_STATS).reduce((merged, [slot, hand]) => {
		const speed = weaponSpeedIn(Number(slot) as ItemSlot);
		return speed ? merged.withPseudoStat(hand.dps, merged.getPseudoStat(hand.dps) + merged.getPseudoStat(hand.averageHit) * speed) : merged;
	}, weights);

// Damage added to each of a weapon's hits: its DPS at the weapon's speed, and the same damage as average hit.
export const weaponDamageStatsBySlot = (damagePerHit: number, weaponSpeed: number, slot: ItemSlot): Stats => {
	const hand = WEAPON_HAND_PSEUDO_STATS[slot];
	if (!hand || !weaponSpeed) return new Stats();
	return new Stats().withPseudoStat(hand.dps, damagePerHit / weaponSpeed).withPseudoStat(hand.averageHit, damagePerHit);
};

export const enchantWeaponDamageEP = (enchant: Enchant, epPerWeaponDamage: number): number => (enchant.weaponDamage || 0) * epPerWeaponDamage;

export const enchantEP = (enchant: Enchant, weights: Stats, epChannels: ReadonlyArray<PseudoStat>, epPerWeaponDamage: number): number =>
	Stats.fromProto(enchant.unitStats).computeEP(weights, epChannels) + enchantWeaponDamageEP(enchant, epPerWeaponDamage);

export const getWeaponStatsBySlot = (item: Item, slot: ItemSlot, upgradeStep: 0, randomSuffix?: ItemRandomSuffix | null) => {
	const hand = WEAPON_HAND_PSEUDO_STATS[slot];
	if (item.weaponSpeed > 0 && hand) {
		const { weaponDamageMin, weaponDamageMax } = getWeaponDamageRange(item, upgradeStep, randomSuffix);
		const averageHit = (weaponDamageMin + weaponDamageMax) / 2;
		return weaponDamageStatsBySlot(averageHit, item.weaponSpeed, slot).withPseudoStat(hand.speed, hand.perAttack ? 1 / item.weaponSpeed : item.weaponSpeed);
	}
	return new Stats();
};

type EquippedItemOptions = {
	item: Item;
	enchant?: Enchant | null;
	randomSuffix?: ItemRandomSuffix | null;
};

/**
 * Represents an equipped item along with the enchant attached to it.
 *
 * This is an immutable type.
 */
export class EquippedItem {
	readonly _item: Item;
	readonly _randomSuffix: ItemRandomSuffix | null;
	readonly _enchant: Enchant | null;

	constructor({ item, enchant, randomSuffix }: EquippedItemOptions) {
		this._item = item;
		this._enchant = enchant || null;
		// Nothing picks a default for an item with suffix options: only a suffix the item spec names applies.
		this._randomSuffix = randomSuffix || null;
	}

	get item(): Item {
		// Make a defensive copy
		return Item.clone(this._item);
	}

	get id(): number {
		return this._item.id;
	}

	get randomSuffix(): ItemRandomSuffix | null {
		return this._randomSuffix ? ItemRandomSuffix.clone(this._randomSuffix) : null;
	}
	get enchant(): Enchant | null {
		// Make a defensive copy
		return this._enchant ? Enchant.clone(this._enchant) : null;
	}
	get randomPropPoints(): number {
		return this.item.scalingOptions[0].randPropPoints || this.item.randPropPoints;
	}
	get ilvl(): number {
		return this.item.scalingOptions[0].ilvl;
	}

	getBaseScalingItemProperties(): ScalingItemProperties {
		return this._item.scalingOptions[0];
	}

	equals(other: EquippedItem, ignoreEnchants?: boolean) {
		if (this.id != other.id) return false;
		if (!Item.equals(this._item, other.item)) return false;

		if ((this._randomSuffix == null) != (other.randomSuffix == null)) return false;

		if (this._randomSuffix && other.randomSuffix && !ItemRandomSuffix.equals(this._randomSuffix, other.randomSuffix)) return false;

		if ((this._enchant == null) != (other.enchant == null) && !ignoreEnchants) return false;

		if (this._enchant && other.enchant && !Enchant.equals(this._enchant, other.enchant) && !ignoreEnchants) return false;

		return true;
	}

	/**
	 * Replaces the item and tries to keep the existing enchant if possible.
	 */
	withItem(item: Item): EquippedItem {
		let newEnchant = null;
		if (this._enchant && enchantAppliesToItem(this._enchant, item)) newEnchant = this._enchant;

		return new EquippedItem({
			item,
			enchant: newEnchant,
		});
	}

	/**
	 * Returns a new EquippedItem with the given enchant applied.
	 */
	withEnchant(enchant: Enchant | null): EquippedItem {
		return new EquippedItem({
			item: this._item,
			enchant,
			randomSuffix: this._randomSuffix,
		});
	}

	withRandomSuffix(randomSuffix: ItemRandomSuffix | null): EquippedItem {
		return new EquippedItem({
			item: this._item,
			enchant: this._enchant,
			randomSuffix,
		});
	}

	// The stats the item adds everywhere. Those it adds only in an area or against a mob type stay out, as they stay out of the sheet's totals.
	withDynamicStats() {
		const item = this.item;
		const scalingOptions = item.scalingOptions[0];

		item.stats = new Stats().asProtoArray().map((_, index) => scalingOptions.stats[index] || 0);
		({ weaponDamageMin: item.weaponDamageMin, weaponDamageMax: item.weaponDamageMax } = getWeaponDamageRange(item, 0, this._randomSuffix));
		item.randPropPoints = scalingOptions.randPropPoints;

		if (this._randomSuffix) {
			const suffixStats = statArrayOf(this._randomSuffix.unitStats);
			// The game rounds each suffix stat to the nearest point and adds it to the item's own.
			item.stats = item.stats.map((stat, index) => stat + Math.round(((suffixStats[index] || 0) * item.randPropPoints) / 10000));
		}

		return new EquippedItem({
			item,
			enchant: this._enchant,
			randomSuffix: this._randomSuffix,
		});
	}

	// Returns calculated stats
	// if slot is provided it will include slot specific stats like weapon DPS
	calcStats(slot?: ItemSlot): Stats {
		const item = this.item;
		let stats = new Stats(item.stats, item.pseudoStats);
		if (this._randomSuffix) stats = stats.add(new Stats([], pseudoStatArrayOf(this._randomSuffix.unitStats)));
		if (typeof slot === 'number') stats = stats.add(getWeaponStatsBySlot(item, slot, 0, this._randomSuffix));
		return stats;
	}

	asActionId(): ActionId {
		return ActionId.fromItemId(this._item.id, undefined, this._randomSuffix?.id || undefined);
	}

	asSpec(): ItemSpec {
		return ItemSpec.create({
			id: this._item.id,
			randomSuffix: this._randomSuffix?.id,
			enchant: this._enchant?.effectId,
		});
	}

	hasRandomSuffixOptions(): boolean {
		return !!this._item.randomSuffixOptions.length;
	}

	getProfessionRequirements(): Array<Profession> {
		const profs: Array<Profession> = [];
		if (this._item.requiredProfession != Profession.ProfessionUnknown) {
			profs.push(this._item.requiredProfession);
		}
		if (this._enchant != null && this._enchant.requiredProfession != Profession.ProfessionUnknown) {
			profs.push(this._enchant.requiredProfession);
		}
		return distinct(profs);
	}
	getFailedProfessionRequirements(professions: Array<Profession>): Array<Item | Enchant> {
		const failed: Array<Item | Enchant> = [];
		if (this._item.requiredProfession != Profession.ProfessionUnknown && !professions.includes(this._item.requiredProfession)) {
			failed.push(this._item);
		}
		if (
			this._enchant != null &&
			this._enchant.requiredProfession != Profession.ProfessionUnknown &&
			!professions.includes(this._enchant.requiredProfession)
		) {
			failed.push(this._enchant);
		}
		return failed;
	}
}
