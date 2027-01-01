import type { PrecisionMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkResults, BulkScoreRun, TopGearResult } from '@sim/bulk/types';
import { SCORE_METRICS, type ScoreMetric, scoreShares } from '@sim/settings/score_weights';
import { formatToNumber } from '@sim/utils/format';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';

import { type BulkOtherRowMetrics, gainPct, metricLead, otherRowMetrics } from './row_metrics';

export interface BulkScoreRowMetrics extends BulkOtherRowMetrics {
	/** Null for a metric no Score weighs, such as HPS. */
	key: ScoreMetric | null;
	/** The metric's share of the weights. */
	share: number;
	/** What the metric adds to the row's Score over the baseline's, or takes away. */
	points: number;
	/** The metric's own ± is wider than the run's target. The Score's may still meet it. */
	aboveTarget: boolean;
}

/** `otherRowMetrics` with what each metric does to the row's Score. The points add up to the row's Score over the baseline's. */
export const scoreRowMetrics = (
	row: TopGearResult,
	results: BulkResults,
	{ weights, targetErrorPct }: BulkScoreRun,
	metrics: readonly PrecisionMetric[],
	options: { drops?: boolean } = {},
): BulkScoreRowMetrics[] => {
	const shares = scoreShares(weights);
	return otherRowMetrics(row, results, metrics, options).map(entry => {
		const key = SCORE_METRICS.find(({ metric }) => metric === entry.metric)?.key ?? null;
		const share = key ? shares[key] : 0;
		return {
			...entry,
			key,
			share,
			points: metricLead((SCORE_BASELINE * share * gainPct(entry.diff, entry.baselineAvg)) / 100, entry.metric) || 0,
			aboveTarget: targetErrorPct > 0 && share > 0 && gainPct(entry.plusMinus, entry.avg) > targetErrorPct,
		};
	});
};

const formatTarget = (pct: number) => formatToNumber(pct, { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Says so where a row's Score ended with a wider ± than the run's target, as at the iteration cap. */
export const scoreAboveTarget = ({ score }: BulkResults, plusMinus: number): string | undefined => {
	const error = gainPct(plusMinus, SCORE_BASELINE);
	if (!score || score.targetErrorPct <= 0 || error <= score.targetErrorPct) return undefined;
	return i18n.t('bulk_tab.results.score.above_target', { error: formatTarget(error), target: formatTarget(score.targetErrorPct) });
};
