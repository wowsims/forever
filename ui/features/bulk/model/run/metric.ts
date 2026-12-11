import { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { patchBulkState, storeBulkMetric } from '@sim/settings/bulk_settings';

// The sidebar's keys for the same metrics, so a batch ranked by DTPS reads "DTPS" wherever the sidebar does.
const METRIC_KEYS: Record<PrecisionMetric, string> = {
	[PrecisionMetric.PrecisionMetricDps]: 'dps',
	[PrecisionMetric.PrecisionMetricHps]: 'hps',
	[PrecisionMetric.PrecisionMetricTps]: 'tps',
	[PrecisionMetric.PrecisionMetricDtps]: 'dtps',
	[PrecisionMetric.PrecisionMetricTmi]: 'tmi',
};

export const bulkMetricLabel = (metric: PrecisionMetric): string => i18n.t(`sidebar.results.metrics.${METRIC_KEYS[metric]}.label`);

// No `settings` bump: the metric changes neither the combination count nor the stored BulkSettings.
export const setBulkMetric = (player: Player<any>, metric: PrecisionMetric) => {
	patchBulkState(player, { metric });
	storeBulkMetric(player, metric);
};
