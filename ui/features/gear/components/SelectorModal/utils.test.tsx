import { EnchantProcKind, ItemQuality, ScalingItemProperties, UnitStats } from '@generated/proto/common';
import { UIEnchant as Enchant, UIItem as Item } from '@generated/proto/ui';
import type { Player } from '@sim/player/player';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { describe, expect, it } from 'vitest';

import { type GearData, SelectorModalTabs } from '../../types';
import { buildSelectorTabs } from './utils';

const gearData: GearData = { equipItem: () => undefined, getEquippedItem: () => null, subscribe: () => () => undefined };

// `itemsTabData` builds a real `EquippedItem` per row, and that reads the base scaling entry.
const scalingOptions = { 0: ScalingItemProperties.create({ ilvl: 120 }) };

interface ItemStub {
	randomSuffixOptions?: number;
	randomSuffix?: object | null;
}

const equippedItem = ({ randomSuffixOptions = 0, randomSuffix = null }: ItemStub) =>
	({
		item: Item.create({
			id: 1,
			name: 'Stub',
			quality: ItemQuality.ItemQualityEpic,
			ilvl: 120,
			scalingOptions,
			randomSuffixOptions: Array.from({ length: randomSuffixOptions }, (_, index) => index + 1),
		}),
		randomSuffix,
		_randomSuffix: randomSuffix,
		hasRandomSuffixOptions: () => randomSuffixOptions > 0,
		withRandomSuffix: () => ({}),
	}) as unknown as EquippedItem;

interface PlayerStub {
	items?: number;
	enchants?: number;
	randomSuffixes?: number;
}

const player = ({ items = 1, enchants = 1, randomSuffixes = 1 }: PlayerStub) =>
	({
		getItems: () => Array.from({ length: items }, (_, index) => Item.create({ id: index + 1, name: `Item ${index}`, ilvl: 120, scalingOptions })),
		getEnchants: () => Array.from({ length: enchants }, (_, index) => Enchant.create({ effectId: index + 1, name: `Enchant ${index}` })),
		getRandomSuffixes: () => Array.from({ length: randomSuffixes }, (_, index) => ({ id: index + 1, name: `Suffix ${index}` })),
		computeItemEP: () => 1,
		computeEnchantEP: () => 1,
		computeRandomSuffixEP: () => 1,
	}) as unknown as Player<any>;

const tabs = (options: { player: PlayerStub; item: ItemStub | null; addOnly?: boolean }) =>
	buildSelectorTabs({
		player: player(options.player),
		slot: 0,
		gearData: { ...gearData, addOnly: options.addOnly },
		equippedItem: options.item ? equippedItem(options.item) : null,
	});

const labels = (options: { player: PlayerStub; item: ItemStub | null }) => tabs(options).map(tab => tab.label);

describe('buildSelectorTabs', () => {
	it('offers only the item and enchant tabs for an empty slot', () => {
		expect(labels({ player: {}, item: null })).toEqual([SelectorModalTabs.Items, SelectorModalTabs.Enchants]);
	});

	it('drops a tab whose data is empty rather than showing it blank', () => {
		expect(labels({ player: { enchants: 0 }, item: null })).toEqual([SelectorModalTabs.Items]);
	});

	it('orders the tabs items, enchants, suffix', () => {
		expect(
			labels({
				player: {},
				item: { randomSuffixOptions: 2, randomSuffix: { id: 1 } },
			}),
		).toEqual([SelectorModalTabs.Items, SelectorModalTabs.Enchants, SelectorModalTabs.RandomSuffixes]);
	});

	it('offers the suffix tab only to an item that has suffix options', () => {
		expect(labels({ player: {}, item: {} })).not.toContain(SelectorModalTabs.RandomSuffixes);
		expect(labels({ player: {}, item: { randomSuffixOptions: 2 } })).toContain(SelectorModalTabs.RandomSuffixes);
	});

	it('offers an add-only picker the items tab alone, with nothing to remove', () => {
		const built = tabs({ player: {}, item: null, addOnly: true });
		expect(built.map(tab => tab.label)).toEqual([SelectorModalTabs.Items]);
		expect(built[0].onRemove).toBeUndefined();
		expect(tabs({ player: {}, item: null })[0].onRemove).toBeDefined();
	});
});

describe('the items tab over several slots', () => {
	const item = (id: number) => Item.create({ id, name: `Item ${id}`, ilvl: 120, scalingOptions });
	const listsBySlot: Record<number, Item[]> = { 1: [item(1), item(2)], 2: [item(2), item(3)] };
	const multiSlotPlayer = {
		getItems: (slot: number) => listsBySlot[slot] ?? [],
		getEnchants: () => [],
		computeItemEP: (listed: Item, slot: number) => listed.id * 10 + slot,
	} as unknown as Player<any>;
	const itemsTab = buildSelectorTabs({
		player: multiSlotPlayer,
		slot: 1,
		gearData: { ...gearData, addOnly: true, itemSlots: [1, 2] },
		equippedItem: null,
	})[0];

	it("lists each slot's items once, in slot order", () => {
		expect(itemsTab.itemData.map(row => row.id)).toEqual([1, 2, 3]);
	});

	it('values each item in the first slot that lists it', () => {
		expect(itemsTab.itemData.map(row => itemsTab.computeEP(row.item))).toEqual([11, 21, 32]);
	});

	it('leaves out the items the gear data does not list', () => {
		const listed = buildSelectorTabs({
			player: multiSlotPlayer,
			slot: 1,
			gearData: { ...gearData, addOnly: true, itemSlots: [1, 2], listsItem: listedItem => listedItem.id !== 2 },
			equippedItem: null,
		})[0];

		expect(listed.itemData.map(row => row.id)).toEqual([1, 3]);
	});
});

describe('the enchants tab EP comparison', () => {
	it('compares only enchants whose EP is their whole worth, not a proc enchant', () => {
		const comparable = tabs({ player: {}, item: null }).find(tab => tab.label === SelectorModalTabs.Enchants)!.epComparable!;
		const stat = Enchant.create({ effectId: 1, unitStats: UnitStats.create({ stats: [0, 25] }) });
		const proc = Enchant.create({ effectId: 2, unitStats: UnitStats.create({ stats: [0, 25] }), procKind: EnchantProcKind.EnchantProcKindCombat });
		expect(comparable(stat)).toBe(true);
		expect(comparable(proc)).toBe(false);
	});
});
