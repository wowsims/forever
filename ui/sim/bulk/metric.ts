import { PrecisionMetric, type RaidSimResult } from '@generated/proto/api';

// A batch ranks its gear sets by one metric (BulkSimRequest.metric), DPS unless the user picks another. As
// sim/core/bulk/metric.go: every order the UI builds itself goes through bulkMetricLead.

/** The metrics a batch can rank by, in the order the picker lists them. */
export const BULK_METRICS: readonly PrecisionMetric[] = [
	PrecisionMetric.PrecisionMetricDps,
	PrecisionMetric.PrecisionMetricHps,
	PrecisionMetric.PrecisionMetricTps,
	PrecisionMetric.PrecisionMetricDtps,
	PrecisionMetric.PrecisionMetricTmi,
];

/** DTPS and TMI rank lower values first. */
export const bulkMetricLowerIsBetter = (metric: PrecisionMetric): boolean =>
	metric === PrecisionMetric.PrecisionMetricDtps || metric === PrecisionMetric.PrecisionMetricTmi;

/** How far `a` is ahead of `b`: positive when `a` is the better value, whichever way the metric ranks. */
export const bulkMetricLead = (metric: PrecisionMetric, a: number, b: number): number => (bulkMetricLowerIsBetter(metric) ? b - a : a - b);

/** The metric's best value of a list, or `empty` for none. */
export const bulkMetricBest = (metric: PrecisionMetric, values: readonly number[], empty = 0): number =>
	values.length ? values.reduce((best, value) => (bulkMetricLead(metric, value, best) > 0 ? value : best)) : empty;

/** The metric's per-iteration values of a block, as bulkRankingValues in sim/core/bulk/metric.go reads them: the raid's DPS or HPS, the first player's TPS, DTPS or TMI. */
export const bulkRankingValues = (result: RaidSimResult, metric: PrecisionMetric): number[] => {
	const raid = result.raidMetrics;
	const player = raid?.parties[0]?.players[0];
	switch (metric) {
		case PrecisionMetric.PrecisionMetricHps:
			return raid?.hps?.allValues ?? [];
		case PrecisionMetric.PrecisionMetricTps:
			return player?.threat?.allValues ?? [];
		case PrecisionMetric.PrecisionMetricDtps:
			return player?.dtps?.allValues ?? [];
		case PrecisionMetric.PrecisionMetricTmi:
			return player?.tmi?.allValues ?? [];
		default:
			return raid?.dps?.allValues ?? [];
	}
};
