import type { BulkSettings } from '@generated/proto/api';
import type { BulkSimOverrides } from '@sim/bulk/types';
import { bulkState } from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';

import { rankingMetricOf } from '../run/metric';
import { bulkRunEncounterSetup } from '../run_encounter';
import { dropsRequestSettings, dropsTargetErrorPct } from './settings';

/**
 * The Drops request a run sends, which the count's cache read builds too: on the run encounter, ranked to the baseline
 * at the Drops target on the shown metric.
 */
export const dropsRequest = (host: IndividualSimHost<any>): { bulkSettings: BulkSettings; overrides: BulkSimOverrides } => {
	const { player, sim } = host;
	const { encounter, healingModel } = bulkRunEncounterSetup(host);
	return {
		bulkSettings: dropsRequestSettings(player),
		overrides: {
			encounter,
			healingModel,
			rankToBaseline: true,
			targetErrorPct: dropsTargetErrorPct(sim.getShowPowerTools(), bulkState(player)),
			rankingMetric: rankingMetricOf(host, 'drops'),
		},
	};
};
