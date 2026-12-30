import { BulkMetricResult, type BulkSettings, DistributionMetrics } from '@generated/proto/api';
import { EquipmentSpec, ItemSpec } from '@generated/proto/common';
import type { BulkSimOverrides, TopGearResult } from '@sim/bulk/types';
import { dropsCacheKey, dropsCacheOn, type DropsCacheRow, readDropsCache, writeDropsCache } from '@sim/cache/drops_cache';
import type { Gear } from '@sim/proto/gear';
import type { Sim } from '@sim/sim';

import { rowIterations } from '../results/tie_chains';
import type { CoreBulkSimResult } from '../run/core_sim';
import { dropsItemKey, wornItemKeys } from './items';
import { dropsNewItem } from './results';

/**
 * A Drops request's cache read: its key, the baseline as the request sends it, and the stored rows of each selected
 * item the cache holds. A selected item's candidates never hold another one, so each is cached on its own.
 */
export interface DropsCacheHits {
	key: string;
	baseline: EquipmentSpec;
	rows: ReadonlyMap<number, readonly DropsCacheRow[]>;
}

// The request key leaves out the items, so each item's key names its suffix too.
const itemKey = (key: string, spec: ItemSpec) => `${key}:${dropsItemKey(spec)}`;

/** Null with the cache off or when the request cannot be built, which reads as nothing cached. */
export const dropsCacheHits = async (sim: Sim, bulkSettings: BulkSettings, overrides: BulkSimOverrides): Promise<DropsCacheHits | null> => {
	if (!dropsCacheOn()) return null;
	try {
		const request = sim.makeBulkSimRequest(bulkSettings, overrides);
		const key = dropsCacheKey(request);
		const stored = await readDropsCache(bulkSettings.items.map(item => itemKey(key, item)));
		const rows = new Map(bulkSettings.items.flatMap(item => (stored.has(itemKey(key, item)) ? [[item.id, stored.get(itemKey(key, item))!] as const] : [])));
		return { key, baseline: request.baseRequest!.raid!.parties[0].players[0].equipment!, rows };
	} catch (error) {
		console.warn('[Drops Cache] Failed to read cached Drops results.', error);
		return null;
	}
};

export const dropsUncachedSettings = (bulkSettings: BulkSettings, hits: DropsCacheHits): BulkSettings => ({
	...bulkSettings,
	items: bulkSettings.items.filter(item => !hits.rows.has(item.id)),
});

/**
 * What a Drops run sends: the selected items the cache does not hold. With all cached it sends an empty candidate list,
 * which sims the baseline alone and goes with no bulk settings, since settings with no candidates have the sim generate them.
 */
export const dropsUncachedRequest = (
	bulkSettings: BulkSettings,
	overrides: BulkSimOverrides,
	hits: DropsCacheHits,
): { bulkSettings: BulkSettings; overrides: BulkSimOverrides } => {
	const uncached = dropsUncachedSettings(bulkSettings, hits);
	return { bulkSettings: uncached, overrides: uncached.items.length ? overrides : { ...overrides, candidates: [] } };
};

const storedRow = (row: TopGearResult, baseline: EquipmentSpec, iterations: number): DropsCacheRow => ({
	slots: row.gear
		.asSpec()
		.items.flatMap((item, slot): Array<[number, ItemSpec]> => (ItemSpec.equals(item, baseline.items[slot] ?? ItemSpec.create()) ? [] : [[slot, item]]))
		.map(([slot, item]) => [slot, ItemSpec.toJson(item)]),
	avg: row.dpsMetrics.avg,
	stdev: row.dpsMetrics.stdev,
	n: rowIterations(row, iterations),
	sumSq: row.dpsMetrics.aggregatorData?.sumSq ?? 0,
	pairedErrorToBaseline: row.pairedErrorToBaseline,
	pairedDiffToBaseline: row.pairedDiffToBaseline,
	otherMetrics: (row.otherMetrics ?? []).map(result => BulkMetricResult.toJson(result)),
});

// No tie group: it groups the row with rows of the run that stored it.
const cachedRow = (sim: Sim, baseline: EquipmentSpec, row: DropsCacheRow): TopGearResult => {
	const spec = EquipmentSpec.clone(baseline);
	for (const [slot, item] of row.slots) {
		while (spec.items.length <= slot) spec.items.push(ItemSpec.create());
		spec.items[slot] = ItemSpec.fromJson(item);
	}
	return {
		gear: sim.db.lookupEquipmentSpec(spec),
		dpsMetrics: DistributionMetrics.create({ avg: row.avg, stdev: row.stdev, aggregatorData: { n: row.n, sumSq: row.sumSq } }),
		pairedErrorToBaseline: row.pairedErrorToBaseline,
		pairedDiffToBaseline: row.pairedDiffToBaseline,
		otherMetrics: row.otherMetrics.map(result => BulkMetricResult.fromJson(result)),
	};
};

/** The run's rows, then the cached items' rows, which pair with the baseline only and tie with the others by their own iterations. */
export const withDropsCachedRows = (sim: Sim, result: CoreBulkSimResult, hits: DropsCacheHits): CoreBulkSimResult => ({
	...result,
	topGearResults: [...result.topGearResults, ...[...hits.rows.values()].flat().map(row => cachedRow(sim, hits.baseline, row))],
});

/** Stores a finished run's own rows under each item it sent, an empty list for an item that made no candidate. */
export const storeDropsRows = (hits: DropsCacheHits, sent: BulkSettings, result: CoreBulkSimResult, currentGear: Gear): Promise<void> => {
	const worn = wornItemKeys(currentGear);
	const rowsById = new Map(sent.items.map(item => [item.id, [] as DropsCacheRow[]]));
	for (const row of result.topGearResults) {
		const id = dropsNewItem(row.gear, worn)?.id;
		if (id !== undefined) rowsById.get(id)?.push(storedRow(row, hits.baseline, result.iterations));
	}
	return writeDropsCache(sent.items.map(item => ({ key: itemKey(hits.key, item), rows: rowsById.get(item.id)! })));
};
