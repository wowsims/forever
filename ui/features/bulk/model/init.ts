import { ItemSlot } from '@generated/proto/common';
import { BULK_SIM_ITEM_SLOT_TO_ITEM_SLOT_PAIRS, BulkSimItemSlot } from '@sim/bulk/utils';
import type { Player } from '@sim/player/player';
import type { EquippedItem } from '@sim/proto/equipped_item';
import {
	bulkState,
	loadStoredBatchEncounter,
	loadStoredBulkBuildEnchantPresets,
	loadStoredBulkBundles,
	loadStoredBulkDropsCombinedGain,
	loadStoredBulkDropsExcluded,
	loadStoredBulkDropsFilters,
	loadStoredBulkDropsOrder,
	loadStoredBulkDropsSources,
	loadStoredBulkDropsView,
	loadStoredBulkEncounters,
	loadStoredBulkMode,
	loadStoredBulkSettings,
	loadStoredBulkTopResults,
	loadStoredEnchantPresets,
	patchBulkState,
	seedBulkSettings,
	storeBulkSettings,
} from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';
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

	const enchantPresets = loadStoredEnchantPresets(player);
	if (enchantPresets != null) {
		patchBulkState(player, { enchantPresets: enchantPresets.presets }, ['settings']);
	}

	const buildEnchantPresets = loadStoredBulkBuildEnchantPresets(player);
	if (buildEnchantPresets != null) {
		patchBulkState(player, { buildEnchantPresets: buildEnchantPresets.names });
	}

	const bundles = loadStoredBulkBundles(player);
	if (bundles != null) {
		patchBulkState(player, { bundles: bundles.bundles, currentBundleChecked: !bundles.currentUnchecked });
	}

	const encounters = loadStoredBulkEncounters(player);
	if (encounters != null) {
		patchBulkState(player, { encounters: encounters.encounters });
	}

	const batchEncounter = loadStoredBatchEncounter(player);
	if (batchEncounter != null) {
		patchBulkState(player, { batchEncounter });
	}

	const dropsSources = loadStoredBulkDropsSources(player);
	if (dropsSources != null) {
		patchBulkState(player, { dropsSources });
	}

	const dropsExcluded = loadStoredBulkDropsExcluded(player);
	if (dropsExcluded != null) {
		patchBulkState(player, { dropsExcluded });
	}

	const dropsView = loadStoredBulkDropsView(player);
	if (dropsView != null) {
		patchBulkState(player, { dropsView });
	}

	const dropsOrder = loadStoredBulkDropsOrder(player);
	if (dropsOrder != null) {
		patchBulkState(player, { dropsOrder });
	}

	const dropsFilters = loadStoredBulkDropsFilters(player);
	if (dropsFilters != null) {
		patchBulkState(player, { dropsFilters });
	}

	const dropsCombinedGain = loadStoredBulkDropsCombinedGain(player);
	if (dropsCombinedGain != null) {
		patchBulkState(player, { dropsCombinedGain });
	}

	const mode = loadStoredBulkMode(player);
	if (mode != null) {
		patchBulkState(player, { mode });
	}

	const topResults = loadStoredBulkTopResults(player);
	if (topResults != null) {
		patchBulkState(player, { gearTopResults: topResults.gear, buildsTopResults: topResults.builds });
	}
};

/**
 * The batch belongs to the page, not to its tab: the gear tab adds items to it and the autosave
 * has to keep them, so none of this can wait for `BulkTabBody` to mount.
 */
export const initBulk = (host: IndividualSimHost<any>) => {
	const { sim, player } = host;
	seedBulkSettings(player);
	seedBulkPickerGroups(player);

	sim.waitForInit().then(() => {
		loadSettings(player);

		subscribePlayerField(player, 'gear')(() => loadEquippedBulkItems(player));
		subscribeBulkChange(player)(() => storeBulkSettings(player, createBulkSettingsProto(player)));
		subscribeBulkChange(player)(() => void refreshBulkCombinations(host));
		// Enchanting unlocks enchants, so it can change the enchant pool.
		subscribeAll([subscribePlayerField(player, 'profession1'), subscribePlayerField(player, 'profession2')])(() => void refreshBulkCombinations(host));
		// The phase and the race, whose side `player.getFaction()` reads, change the Drops list, and any input of the Drops
		// request changes which picks the cache holds; neither changes another mode's count. A gear change recounts through
		// `loadEquippedBulkItems`, which bumps `items`.
		subscribeSimChange(sim)(() => {
			if (bulkRunsDrops(sim.getShowPowerTools(), bulkState(player).mode)) void refreshBulkCombinations(host);
		});

		loadEquippedBulkItems(player);
		void refreshBulkCombinations(host);
	});
};
