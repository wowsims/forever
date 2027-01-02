import type { PrecisionMetric } from '@generated/proto/api';
import type { BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { useUiStore } from '@sim/hooks/useUiStore';

import { otherRowMetrics } from '../../model/results/row_metrics';
import { scoreRowMetrics } from '../../model/results/score';
import { BulkOtherMetrics } from '../BulkOtherMetrics';
import { BulkScoreMetrics } from '../BulkScoreMetrics';

export interface BulkRowMetricsProps {
	row: BulkRankedResult;
	results: BulkResults;
	/** `useOtherMetrics` of the run's metric. */
	metrics: readonly PrecisionMetric[];
	drops?: boolean;
	isBase?: boolean;
	noColor?: boolean;
}

/**
 * The metrics under a row's ranked value: the other ones, or what the row's Score is made of. Their σ and the mark
 * on a ± wider than the target show with power tools.
 */
export const BulkRowMetrics = ({ row, results, metrics, drops, isBase, noColor }: BulkRowMetricsProps) => {
	const powerTools = useUiStore('showPowerTools');
	const hidden = powerTools ? {} : { spread: 0, aboveTarget: false };
	if (!results.scoreWeights) {
		const entries = otherRowMetrics(row, results, metrics, { drops }).map(entry => ({ ...entry, ...hidden }));
		return <BulkOtherMetrics metrics={entries} isBase={isBase} noColor={noColor} />;
	}
	const entries = scoreRowMetrics(row, results, results.scoreWeights, metrics, { drops }).map(entry => ({ ...entry, ...hidden }));
	return <BulkScoreMetrics metrics={entries} isBase={isBase} noColor={noColor} />;
};
