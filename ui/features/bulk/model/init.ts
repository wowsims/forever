import { ItemSlot } from '@generated/proto/common';
import { BULK_SIM_ITEM_SLOT_TO_ITEM_SLOT_PAIRS, BulkSimItemSlot } from '@sim/bulk/utils';
import type { Player } from '@sim/player/player';
import type { EquippedItem } from '@sim/proto/equipped_item';
import {
	bulkState,
	loadStoredBulkBuildEnchantPresets,
	loadStoredBulkBundles,
	loadStoredBulkDropsSettings,
	loadStoredBulkEncounters,
	loadStoredBulkMode,
	loadStoredBulkRankingMetrics,
	loadStoredBulkSettings,
	loadStoredBulkTopResults,
	loadStoredEnchantPresets,
	patchBulkState,
	seedBulkSettings,
	storeBulkSettings,
} from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';
import type { BulkSlice } from '@sim/state/sim_store';
import { subscribeAll, subscribeBulkChange, subscribePlayerField, subscribeSimChange } from '@sim/state/subscriptions';

import { addBulkItems, loadEquippedBulkItems, seedBulkPickerGroups } from './gear/items';
import { type BulkFrozenSlot, createBulkSettingsProto, setBulkFrozenItem, setBulkFrozenWeaponSlot, setBulkWeaponTypeFilter } from './gear/settings';
import { bulkRunsDrops } from './mode';
import { refreshBulkCombinations } from './run/run';

const equippedItemForFrozenSlot = (player: Player<any>, bulkSlot: BulkFrozenSlot, itemSlot: number): EquippedItem | null => {
	const slots = BULK_SIM_ITEM_SLOT_TO_ITEM_SLOT_PAIRS.get(bulkSlot);
	if (!slots?.includes(itemSlot)) {
		return null;
	}

	return player.getGear().getEquippedItem(itemSlot) ?? null;
};

const loadSettings = (player: Player<any>) => {
	const settings = loadStoredBulkSettings(player);
	if (settings != null) {
		addBulkItems(player, settings.items, true);
		setBulkFrozenItem(player, BulkSimItemSlot.ItemSlotFinger, equippedItemForFrozenSlot(player, BulkSimItemSlot.ItemSlotFinger, settings.freezeRingSlot));
		setBulkFrozenItem(
			player,
			BulkSimItemSlot.ItemSlotTrinket,
			equippedItemForFrozenSlot(player, BulkSimItemSlot.ItemSlotTrinket, settings.freezeTrinketSlot),
		);
		setBulkFrozenWeaponSlot(player, settings.freezeWeaponSlot);
		setBulkWeaponTypeFilter(player, ItemSlot.ItemSlotMainHand, settings.freezeMainhandWeaponSlots);
		setBulkWeaponTypeFilter(player, ItemSlot.ItemSlotOffHand, settings.freezeOffhandWeaponSlots);
	}

	// Patches what a loader read, when it read anything.
	const patchStored = <T>(value: T | null, patch: (value: T) => Partial<Omit<BulkSlice, 'v'>>, bumps: ReadonlyArray<keyof BulkSlice['v']> = []) => {
		if (value != null) patchBulkState(player, patch(value), bumps);
	};
	patchStored(loadStoredEnchantPresets(player), ({ presets }) => ({ enchantPresets: presets }), ['settings']);
	patchStored(loadStoredBulkBuildEnchantPresets(player), ({ names }) => ({ buildEnchantPresets: names }));
	patchStored(loadStoredBulkBundles(player), ({ bundles, currentUnchecked }) => ({ bundles, currentBundleChecked: !currentUnchecked }));
	patchStored(loadStoredBulkEncounters(player), ({ encounters }) => ({ encounters }));
	patchStored(loadStoredBulkMode(player), mode => ({ mode }));
	patchStored(loadStoredBulkTopResults(player), ({ gear, builds }) => ({ gearTopResults: gear, buildsTopResults: builds }));
};

/**
 * The batch belongs to the page, not to its tab: the gear tab adds items to it and the autosave
 * has to keep them, so none of this can wait for `BulkTabBody` to mount.
 */
export const initBulk = (host: IndividualSimHost<any>) => {
	const { sim, player } = host;
	seedBulkSettings(player);
	// Each Drops setter stores the whole message, so one that ran before this load would store the defaults over it. The
	// ranking metrics' setter stores both modes' the same way.
	const drops = loadStoredBulkDropsSettings(player);
	if (drops) patchBulkState(player, drops);
	const metrics = loadStoredBulkRankingMetrics(player);
	if (metrics)
		patchBulkState(player, {
			gearMetric: metrics.gear,
			buildsMetric: metrics.builds,
			scoreWeights: metrics.scoreWeights ?? null,
			scoreSlider: metrics.scoreSlider ?? null,
			scoreCustom: metrics.scoreCustom,
			singleScore: metrics.singleScore,
		});
	seedBulkPickerGroups(player);

	sim.waitForInit().then(() => {
		loadSettings(player);

		subscribePlayerField(player, 'gear')(() => loadEquippedBulkItems(player));
		subscribeBulkChange(player)(() => storeBulkSettings(player, createBulkSettingsProto(player)));
		subscribeBulkChange(player)(() => void refreshBulkCombinations(host));
		// Enchanting unlocks enchants, so it can change the enchant pool.
		subscribeAll([subscribePlayerField(player, 'profession1'), subscribePlayerField(player, 'profession2')])(() => void refreshBulkCombinations(host));
		// The phase and the race, whose side `player.getFaction()` reads, change the Drops list, and any input of the Drops
		// request changes which selected items the cache holds. Neither changes another mode's count. A gear change
		// recounts through `loadEquippedBulkItems`, which bumps `items`.
		subscribeSimChange(sim)(() => {
			if (bulkRunsDrops(sim.getShowPowerTools(), bulkState(player).mode)) void refreshBulkCombinations(host);
		});

		loadEquippedBulkItems(player);
		void refreshBulkCombinations(host);
	});
};
