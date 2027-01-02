import { PROVEN_Z } from '@features/results/model/reference_diffs';
import type { PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkResults, TopGearResult } from '@sim/bulk/types';
import { SCORE_METRICS, scoredChange, scorePoints, scoreShares } from '@sim/settings/score_weights';
import { formatToNumber } from '@sim/utils/format';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';

import { type BulkOtherRowMetrics, otherRowMetrics } from './row_metrics';

export interface BulkScoreRowMetrics extends BulkOtherRowMetrics {
	/** The metric's share of the weights. */
	share: number;
	/** What the metric adds to the row's Score over the baseline's, or takes away. */
	points: number;
	/** The metric's change is more than chance (`PROVEN_Z`), as the single sim asks of its Score's lines. */
	proven: boolean;
	/** The metric's own ± is wider than what the run asks of the row's Score, which may still meet it. */
	aboveTarget: boolean;
}

/**
 * `otherRowMetrics` with what each metric does to the row's Score. The points add up to the row's Score over the baseline's.
 * A Drops row that is clear stops early, so none of its metrics reads as above the target.
 */
export const scoreRowMetrics = (
	row: TopGearResult,
	results: BulkResults,
	weights: ScoreWeights,
	metrics: readonly PrecisionMetric[],
	options: { drops?: boolean } = {},
): BulkScoreRowMetrics[] => {
	const shares = scoreShares(weights);
	const target = options.drops ? 0 : (row.scoreTargetErrorPct ?? 0);
	return otherRowMetrics(row, results, metrics, options).map(entry => {
		const weighed = SCORE_METRICS.find(({ metric }) => metric === entry.metric);
		const share = weighed ? shares[weighed.key] : 0;
		return {
			...entry,
			share,
			points: scorePoints(entry.metric, share, entry.diff, entry.baselineAvg),
			proven: entry.significance.z > PROVEN_Z,
			aboveTarget: target > 0 && share > 0 && scoredChange(entry.metric, entry.plusMinus, entry.avg) > target,
		};
	});
};

const formatTarget = (pct: number) => formatToNumber(pct, { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Says so where a Gear row's Score ended with a wider ± than the run asks of it, as at the iteration cap. */
export const scoreAboveTarget = ({ scoreTargetErrorPct: target = 0 }: TopGearResult, plusMinus: number): string | undefined => {
	const error = (plusMinus / SCORE_BASELINE) * 100;
	if (target <= 0 || error <= target) return undefined;
	return i18n.t('bulk_tab.results.score.above_target', { error: formatTarget(error), target: formatTarget(target) });
};
