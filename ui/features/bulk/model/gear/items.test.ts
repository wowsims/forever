import { ArmorType, Class, HandType, ItemSlot, ItemSpec, ItemType, Spec, WeaponType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { BulkSimItemSlot } from '@sim/bulk/constants_auto_gen';
import type { BulkPickerEntry } from '@sim/bulk/types';
import type { Player } from '@sim/player/player';
import { PlayerSpecs } from '@sim/player/specs';
import type { EquippedItem } from '@sim/proto/equipped_item';
import { bulkState, patchBulkState } from '@sim/settings/bulk_settings';
import { createSimStore, seedKeyed } from '@sim/state/sim_store';
import { toastManager } from '@ui-kit/Toast';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { addBulkItems, loadEquippedBulkItems, updateBulkItem } from './items';

vi.mock('@ui-kit/Toast', () => ({ toastManager: { add: vi.fn() } }));

// These run the real slot-eligibility helpers, so the fake item has to be a real enough `Item`:
// they read only `type`, `id`, `classAllowlist` and `armorType`, and for a weapon `weaponType` and `handType`.
const STORE_KEY = 0;
const HELM_ID = 1000;
const helmSpec = ItemSpec.create({ id: HELM_ID });
const helm = {
	id: HELM_ID,
	item: { id: HELM_ID, type: ItemType.ItemTypeHead, classAllowlist: [], armorType: ArmorType.ArmorTypeCloth },
	_item: { id: HELM_ID, name: 'Helm' },
	withDynamicStats: () => helm,
} as unknown as EquippedItem;

const capSpec = ItemSpec.create({ id: 1001 });
const cap = { id: 1001 } as unknown as EquippedItem;

const AXE_ID = 1002;
const axeSpec = ItemSpec.create({ id: AXE_ID });
const axeItem = {
	id: AXE_ID,
	name: 'Axe',
	type: ItemType.ItemTypeWeapon,
	classAllowlist: [],
	weaponType: WeaponType.WeaponTypeAxe,
	handType: HandType.HandTypeTwoHand,
};
const axe = { id: AXE_ID, item: axeItem, _item: { ...axeItem, unique: false, limitCategory: 0 }, withDynamicStats: () => axe } as unknown as EquippedItem;

let store: ReturnType<typeof createSimStore>;
let equipped: Array<EquippedItem | null>;
let player: Player<any>;

beforeEach(() => {
	vi.mocked(toastManager.add).mockClear();
	store = createSimStore();
	seedKeyed(store, 'bulk', STORE_KEY, {
		items: [],
		pickerGroups: new Map<BulkSimItemSlot, readonly BulkPickerEntry[]>([[BulkSimItemSlot.ItemSlotHead, []]]),
		isRunning: false,
		v: { settings: 0, items: 0 },
	} as never);
	equipped = [];
	player = {
		storeKey: STORE_KEY,
		sim: { store, db: { lookupItemSpec: (spec: ItemSpec) => [helm, axe].find(item => item.id === spec.id) ?? null } },
		getSpec: () => Spec.SpecDpsWarrior,
		getClass: () => Class.ClassWarrior,
		getPlayerSpec: () => PlayerSpecs.DpsWarrior,
		getEquippedItems: () => equipped,
	} as unknown as Player<any>;
});

const toasts = () => vi.mocked(toastManager.add).mock.calls.map(([toast]) => toast.body);

describe('addBulkItems', () => {
	it('says a picked item is equipped when it is the worn one, and adds nothing', () => {
		patchBulkState(player, { pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: -1, item: helm }]]]) });

		addBulkItems(player, [helmSpec]);

		expect(toasts()).toEqual([i18n.t('bulk_tab.search.item_equipped', { itemName: 'Helm' })]);
		expect(bulkState(player).items).toEqual([]);
	});

	it('says a picked item is already added when it is in the batch', () => {
		addBulkItems(player, [helmSpec], true);

		addBulkItems(player, [helmSpec]);

		expect(toasts()).toEqual([i18n.t('bulk_tab.search.item_unique', { itemName: 'Helm' })]);
		expect(bulkState(player).items).toEqual([helmSpec]);
	});
});

describe('updateBulkItem', () => {
	it('says the item is equipped when a pick is swapped to the worn one, and keeps the pick', () => {
		const groups = new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: 0, item: cap }]]]);
		patchBulkState(player, { items: [capSpec], pickerGroups: groups });
		equipped[ItemSlot.ItemSlotHead] = helm;

		updateBulkItem(player, 0, helmSpec);

		expect(toasts()).toEqual([i18n.t('bulk_tab.search.item_equipped', { itemName: 'Helm' })]);
		expect(bulkState(player).items).toEqual([capSpec]);
		expect(bulkState(player).pickerGroups.get(BulkSimItemSlot.ItemSlotHead)).toEqual([{ index: 0, item: cap }]);
	});

	it('says the item is already added when a pick is swapped to the item of another pick, and keeps both picks', () => {
		const picks = [
			{ index: 0, item: helm },
			{ index: 1, item: cap },
		];
		patchBulkState(player, { items: [helmSpec, capSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, picks]]) });

		updateBulkItem(player, 1, helmSpec);

		expect(toasts()).toEqual([i18n.t('bulk_tab.search.item_unique', { itemName: 'Helm' })]);
		expect(bulkState(player).items).toEqual([helmSpec, capSpec]);
		expect(bulkState(player).pickerGroups.get(BulkSimItemSlot.ItemSlotHead)).toEqual(picks);
	});

	it("says the item is equipped when a dual-wielder's weapon pick is swapped to the worn two-hander, and keeps the pick", () => {
		const weapons = [
			{ index: -1, item: axe },
			{ index: 0, item: cap },
		];
		patchBulkState(player, { items: [capSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHandWeapon, weapons]]) });
		equipped[ItemSlot.ItemSlotMainHand] = axe;

		updateBulkItem(player, 0, axeSpec);

		expect(toasts()).toEqual([i18n.t('bulk_tab.search.item_equipped', { itemName: 'Axe' })]);
		expect(bulkState(player).items).toEqual([capSpec]);
		expect(bulkState(player).pickerGroups.get(BulkSimItemSlot.ItemSlotHandWeapon)).toEqual(weapons);
	});
});

describe('loadEquippedBulkItems', () => {
	it('drops the batch spec of an item that has since been equipped, not just its picker entry', () => {
		patchBulkState(player, { items: [helmSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: 0, item: helm }]]]) });
		equipped[ItemSlot.ItemSlotHead] = helm;

		loadEquippedBulkItems(player);

		expect(
			bulkState(player)
				.pickerGroups.get(BulkSimItemSlot.ItemSlotHead)
				?.map(entry => entry.index),
		).toEqual([-1]);
		// Left in the batch it would sim, count toward the combinations readout, and be re-persisted.
		expect(bulkState(player).items).toEqual([null]);
	});

	it('keeps a batch spec the equipped gear does not cover', () => {
		patchBulkState(player, { items: [helmSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: 0, item: helm }]]]) });

		loadEquippedBulkItems(player);

		expect(
			bulkState(player)
				.pickerGroups.get(BulkSimItemSlot.ItemSlotHead)
				?.map(entry => entry.index),
		).toEqual([0]);
		expect(bulkState(player).items).toEqual([helmSpec]);
	});
});
