import { ItemSpec } from '@generated/proto/common';
import { BulkSelection } from '@generated/proto/ui';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { bulkState } from '@sim/settings/bulk_settings';
import { batch } from '@sim/state/batch';
import { toastManager } from '@ui-kit/Toast';

import { setDropsExcluded, setDropsSources } from './drops/settings';
import { addBulkItems, clearBulkItems } from './gear/items';
import { bulkRunMode } from './mode';

/**
 * The selection of the mode the batch tab shows, for a JSON export: the Drops sources and deselected items, or the
 * Combinations items. Builds mode and an empty selection give an empty message: an empty part would clear the importer's,
 * and with no message at all the file would hold no category, which loads every category.
 */
export const bulkSelectionOf = (player: Player<any>): BulkSelection => {
	const { mode, dropsSources, dropsExcluded, items } = bulkState(player);
	const shown = bulkRunMode(player.sim.getShowPowerTools(), mode);
	if (shown === 'drops' && dropsSources.length) {
		return BulkSelection.create({ drops: { sources: [...dropsSources], excludedItemIds: [...dropsExcluded] } });
	}
	const picks = items.flatMap(spec => (spec ? [ItemSpec.clone(spec)] : []));
	if (shown === 'gear' && picks.length) {
		return BulkSelection.create({ combinations: { items: picks } });
	}
	return BulkSelection.create();
};

/**
 * Replaces each part of the batch's selection that `selection` holds and leaves the others as they are. Items the
 * player cannot wear are left out, and one toast counts them.
 */
export const applyBulkSelection = (player: Player<any>, selection: BulkSelection) =>
	batch(() => {
		const { drops, combinations } = selection;
		if (drops) {
			setDropsSources(player, drops.sources);
			setDropsExcluded(player, drops.excludedItemIds);
		}
		if (combinations) {
			clearBulkItems(player);
			const unwearable = addBulkItems(player, combinations.items, true);
			if (unwearable) toastManager.add({ variant: 'warning', body: i18n.t('bulk_tab.notifications.items_unwearable', { count: unwearable }) });
		}
	});
