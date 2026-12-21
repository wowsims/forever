import type { BulkSettings } from '@generated/proto/api';
import type { BulkSimOverrides } from '@sim/bulk/types';
import { dropsCacheKey } from '@sim/cache/drops_cache';
import { bulkState } from '@sim/settings/bulk_settings';
import type { Sim } from '@sim/sim';
import type { IndividualSimHost } from '@sim/sim_host';

import { rankingMetricOf } from '../run/metric';
import { dropsRequestSettings, dropsTargetErrorPct } from './settings';

/**
 * The Drops request a run sends, which the count's cache read builds too: on the current encounter, ranked to the
 * baseline at the Drops target on the shown metric.
 */
export const dropsRequest = (host: IndividualSimHost<any>): { bulkSettings: BulkSettings; overrides: BulkSimOverrides } => {
	const { player, sim } = host;
	return {
		bulkSettings: dropsRequestSettings(player),
		overrides: {
			encounter: sim.encounter.toProto(),
			rankToBaseline: true,
			targetErrorPct: dropsTargetErrorPct(sim.getShowPowerTools(), bulkState(player)),
			rankingMetric: rankingMetricOf(host, 'drops'),
		},
	};
};

/**
 * The cache key of a request `dropsRequest` gave, whatever the cache's state, or null when the request cannot be built.
 * A run's results are outdated once the key differs from the one its request had.
 */
export const dropsRequestKey = (sim: Sim, { bulkSettings, overrides }: ReturnType<typeof dropsRequest>): string | null => {
	try {
		return dropsCacheKey(sim.makeBulkSimRequest(bulkSettings, overrides));
	} catch {
		return null;
	}
};
