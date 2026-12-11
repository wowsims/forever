import { mergeEnchantPresets } from '@features/enchant-presets/model/enchant_presets';
import { ItemSpec } from '@generated/proto/common';
import { BulkEnchantPreset, BulkSelection } from '@generated/proto/ui';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { bulkState } from '@sim/settings/bulk_settings';
import { batch } from '@sim/state/batch';
import { toastManager } from '@ui-kit/Toast';

import { setDropsExcluded, setDropsSources } from './drops/settings';
import { addBulkItems, clearBulkItems } from './gear/items';
import { bulkRunMode } from './mode';

/**
 * The selection of the mode the batch tab shows, for a JSON or SIML export: the Drops sources and deselected items, or the
 * Combinations items. Every mode adds all the enchant presets. An empty part is left out, as it would clear the
 * importer's, so Builds with no presets gives an empty message. With no message at all the file would hold no category,
 * which loads every category.
 */
export const bulkSelectionOf = (player: Player<any>): BulkSelection => {
	const { mode, dropsSources, dropsExcluded, items, enchantPresets } = bulkState(player);
	const shown = bulkRunMode(player.sim.getShowPowerTools(), mode);
	const selection = BulkSelection.create();
	if (shown === 'drops' && dropsSources.length) {
		selection.drops = { sources: [...dropsSources], excludedItemIds: [...dropsExcluded] };
	}
	const picks = items.flatMap(spec => (spec ? [ItemSpec.clone(spec)] : []));
	if (shown === 'gear' && picks.length) {
		selection.combinations = { items: picks };
	}
	if (enchantPresets.length) {
		selection.enchantPresets = { presets: enchantPresets.map(preset => BulkEnchantPreset.clone(preset)) };
	}
	return selection;
};

/**
 * Applies each part of the batch's selection that `selection` holds and leaves the others as they are. Drops and
 * Combinations replace the selection. The enchant presets merge into the local ones. Items the player cannot wear are
 * left out, and one toast counts them.
 */
export const applyBulkSelection = (player: Player<any>, selection: BulkSelection) =>
	batch(() => {
		const { drops, combinations, enchantPresets } = selection;
		if (drops) {
			setDropsSources(player, drops.sources);
			setDropsExcluded(player, drops.excludedItemIds);
		}
		if (combinations) {
			clearBulkItems(player);
			const unwearable = addBulkItems(player, combinations.items, true);
			if (unwearable) toastManager.add({ variant: 'warning', body: i18n.t('bulk_tab.notifications.items_unwearable', { count: unwearable }) });
		}
		if (enchantPresets) mergeEnchantPresets(player, enchantPresets.presets);
	});
