import type { BulkSettings } from '@generated/proto/api';
import type { BulkSimOverrides } from '@sim/bulk/types';
import { bulkState } from '@sim/settings/bulk_settings';
import { PRECISION_METRICS } from '@sim/settings/display_metrics';
import type { IndividualSimHost } from '@sim/sim_host';

import { batchEncounterSetup } from '../batch_encounter';
import { dropsOfferedMetrics, dropsRequestSettings, dropsShownMetric, dropsTargetErrorPct } from './settings';

/**
 * The Drops request a run sends, which the count's cache read builds too: on the batch encounter, ranked to the baseline
 * at the Drops target on the shown metric.
 */
export const dropsRequest = (host: IndividualSimHost<any>): { bulkSettings: BulkSettings; overrides: BulkSimOverrides } => {
	const { player, sim } = host;
	const offered = dropsOfferedMetrics({
		healing: sim.getShowHealingMetrics(),
		threat: sim.getShowThreatMetrics(),
		healingSpec: player.getPlayerSpec().isHealingSpec,
	});
	return {
		bulkSettings: dropsRequestSettings(player),
		overrides: {
			encounter: batchEncounterSetup(host).encounter,
			rankToBaseline: true,
			targetErrorPct: dropsTargetErrorPct(sim.getShowPowerTools(), bulkState(player)),
			rankingMetric: PRECISION_METRICS[dropsShownMetric(bulkState(player).dropsMetric, offered)],
		},
	};
};
