import { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkResults, BulkScoreRun, TopGearResult } from '@sim/bulk/types';
import { SCORE_METRICS, scoreShares } from '@sim/settings/score_weights';
import { formatToNumber } from '@sim/utils/format';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';

import { type BulkOtherRowMetrics, gainPct, metricLead, otherRowMetrics } from './row_metrics';

export interface BulkScoreRowMetrics extends BulkOtherRowMetrics {
	/** The metric's share of the weights. */
	share: number;
	/** What the metric adds to the row's Score over the baseline's, or takes away. */
	points: number;
	/** The metric's own ± is wider than what the run asks of the row's Score, which may still meet it. */
	aboveTarget: boolean;
}

// The ± in percent the run asks of the row, or 0 on a run with a count and on Drops.
const scoreTarget = ({ score }: BulkResults, { scoreTargetErrorPct = 0 }: TopGearResult) => (score?.targetErrorPct ? scoreTargetErrorPct : 0);

/** `otherRowMetrics` with what each metric does to the row's Score. The points add up to the row's Score over the baseline's. */
export const scoreRowMetrics = (
	row: TopGearResult,
	results: BulkResults,
	{ weights }: BulkScoreRun,
	metrics: readonly PrecisionMetric[],
	options: { drops?: boolean } = {},
): BulkScoreRowMetrics[] => {
	const shares = scoreShares(weights);
	const target = scoreTarget(results, row);
	return otherRowMetrics(row, results, metrics, options).map(entry => {
		const weighed = SCORE_METRICS.find(({ metric }) => metric === entry.metric);
		const share = weighed ? shares[weighed.key] : 0;
		return {
			...entry,
			share,
			points: metricLead((SCORE_BASELINE * share * gainPct(entry.diff, entry.baselineAvg, entry.metric)) / 100, entry.metric) || 0,
			aboveTarget: target > 0 && share > 0 && gainPct(entry.plusMinus, entry.avg, entry.metric) > target,
		};
	});
};

const formatTarget = (pct: number) => formatToNumber(pct, { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Says so where a row's Score ended with a wider ± than the run asks of it, as at the iteration cap. */
export const scoreAboveTarget = (results: BulkResults, row: TopGearResult, plusMinus: number): string | undefined => {
	const error = gainPct(plusMinus, SCORE_BASELINE, PrecisionMetric.PrecisionMetricScore);
	const target = scoreTarget(results, row);
	if (target <= 0 || error <= target) return undefined;
	return i18n.t('bulk_tab.results.score.above_target', { error: formatTarget(error), target: formatTarget(target) });
};
