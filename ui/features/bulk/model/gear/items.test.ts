import { ArmorType, Class, ItemSlot, ItemSpec, ItemType, Spec } from '@generated/proto/common';
import { BulkSimItemSlot } from '@sim/bulk/constants_auto_gen';
import type { BulkPickerEntry } from '@sim/bulk/types';
import type { Player } from '@sim/player/player';
import { PlayerSpecs } from '@sim/player/specs';
import type { EquippedItem } from '@sim/proto/equipped_item';
import type { Gear } from '@sim/proto/gear';
import { bulkState, patchBulkState } from '@sim/settings/bulk_settings';
import { createSimStore, seedKeyed } from '@sim/state/sim_store';
import { compareGearSet } from '@testing/storybook/fixtures/bulk-compare';
import { beforeEach, describe, expect, it } from 'vitest';

import { loadEquippedBulkItems, moveBulkItemsForGearChange, updateBulkItem } from './items';

// `loadEquippedBulkItems` runs the real slot-eligibility helpers, so the fake item has to be a
// real enough `Item`: only `type`, `id`, `armorType` and `classAllowlist` are read on these paths.
const STORE_KEY = 0;
const HELM_ID = 1000;
const helmSpec = ItemSpec.create({ id: HELM_ID });
const helm: EquippedItem = {
	id: HELM_ID,
	item: { id: HELM_ID, type: ItemType.ItemTypeHead, armorType: ArmorType.ArmorTypeUnknown, classAllowlist: [] },
	_item: { id: HELM_ID, name: 'Helm' },
	withDynamicStats: () => helm,
} as unknown as EquippedItem;
const RING_ID = 2000;
const OTHER_RING_ID = 2001;
const ringSpec = ItemSpec.create({ id: RING_ID });
const otherRingSpec = ItemSpec.create({ id: OTHER_RING_ID });
const fakeRing = (id: number): EquippedItem => {
	const ring = {
		id,
		item: { id, type: ItemType.ItemTypeFinger, classAllowlist: [] },
		_item: { id, name: `Ring ${id}`, unique: false, limitCategory: 0 },
		withDynamicStats: () => ring,
	};
	return ring as unknown as EquippedItem;
};
const ring = fakeRing(RING_ID);
const otherRing = fakeRing(OTHER_RING_ID);
const knownItems = [helm, ring, otherRing];

let store: ReturnType<typeof createSimStore>;
let equipped: Map<ItemSlot, EquippedItem | null>;
let player: Player<any>;

beforeEach(() => {
	store = createSimStore();
	seedKeyed(store, 'bulk', STORE_KEY, {
		items: [],
		pickerGroups: new Map<BulkSimItemSlot, readonly BulkPickerEntry[]>([
			[BulkSimItemSlot.ItemSlotHead, []],
			[BulkSimItemSlot.ItemSlotFinger, []],
		]),
		isRunning: false,
		v: { settings: 0, items: 0 },
	} as never);
	equipped = new Map();
	player = {
		storeKey: STORE_KEY,
		sim: { store, db: { lookupItemSpec: (spec: ItemSpec) => knownItems.find(item => item.id === spec.id) ?? null } },
		getSpec: () => Spec.SpecDpsWarrior,
		getClass: () => Class.ClassWarrior,
		getPlayerSpec: () => PlayerSpecs.DpsWarrior,
		getEquippedItems: () => equipped,
	} as unknown as Player<any>;
});

describe('loadEquippedBulkItems', () => {
	it('drops the batch spec of an item that has since been equipped, not just its picker entry', () => {
		patchBulkState(player, { items: [helmSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: 0, item: helm }]]]) });
		equipped.set(ItemSlot.ItemSlotHead, helm);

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

	it('drops the batch spec of a ring worn in one finger slot, so the group shows the two worn rings only', () => {
		patchBulkState(player, { items: [ringSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotFinger, [{ index: 0, item: ring }]]]) });
		equipped.set(ItemSlot.ItemSlotFinger1, ring);
		equipped.set(ItemSlot.ItemSlotFinger2, otherRing);

		loadEquippedBulkItems(player);

		expect(
			bulkState(player)
				.pickerGroups.get(BulkSimItemSlot.ItemSlotFinger)
				?.map(entry => entry.index),
		).toEqual([-2, -1]);
		expect(bulkState(player).items).toEqual([null]);
	});
});

describe('updateBulkItem', () => {
	it('refuses to swap a batch entry to a worn ring and keeps the entry as it was', () => {
		patchBulkState(player, {
			items: [otherRingSpec],
			pickerGroups: new Map([[BulkSimItemSlot.ItemSlotFinger, [{ index: 0, item: otherRing }]]]),
		});
		equipped.set(ItemSlot.ItemSlotFinger1, ring);
		loadEquippedBulkItems(player);

		updateBulkItem(player, 0, ringSpec);

		expect(bulkState(player).pickerGroups.get(BulkSimItemSlot.ItemSlotFinger)).toEqual([
			{ index: -1, item: ring },
			{ index: 0, item: otherRing },
		]);
		expect(bulkState(player).items).toEqual([otherRingSpec]);
	});
});

describe('moveBulkItemsForGearChange', () => {
	it('adds the item the new gear takes off', () => {
		moveBulkItemsForGearChange(player, compareGearSet(HELM_ID), compareGearSet(2));

		expect(bulkState(player).items.map(spec => spec?.id)).toEqual([HELM_ID]);
		expect(
			bulkState(player)
				.pickerGroups.get(BulkSimItemSlot.ItemSlotHead)
				?.map(entry => entry.index),
		).toEqual([0]);
	});

	it('adds nothing for an item the new gear still wears', () => {
		moveBulkItemsForGearChange(player, compareGearSet(HELM_ID), compareGearSet(HELM_ID));

		expect(bulkState(player).items).toEqual([]);
	});

	it('takes the item the new gear puts on out of the batch', () => {
		patchBulkState(player, { items: [helmSpec], pickerGroups: new Map([[BulkSimItemSlot.ItemSlotHead, [{ index: 0, item: helm }]]]) });

		moveBulkItemsForGearChange(player, compareGearSet(2), compareGearSet(HELM_ID));

		expect(bulkState(player).items).toEqual([null]);
		expect(bulkState(player).pickerGroups.get(BulkSimItemSlot.ItemSlotHead)).toEqual([]);
	});

	it('keeps a batch ring with another random suffix than the ring the new gear puts on', () => {
		const eagleRing = ItemSpec.create({ id: RING_ID, randomSuffix: 2 });
		patchBulkState(player, { items: [eagleRing] });
		const bearRing = { id: RING_ID, asSpec: () => ItemSpec.create({ id: RING_ID, randomSuffix: 1 }) };
		const next = { getEquippedItems: () => [bearRing] } as unknown as Gear;

		moveBulkItemsForGearChange(player, { getEquippedItems: () => [] } as unknown as Gear, next);

		expect(bulkState(player).items).toEqual([eagleRing]);
	});
});
