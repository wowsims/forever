import type { PrecisionMetric } from '@generated/proto/api';
import type { BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { formatSignificance } from '@sim/utils/format';

import { bulkRowMetrics, otherRowMetrics } from '../../model/results/row_metrics';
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

/** The metrics under a row's ranked value: the other ones, or what the row's Score is made of. */
export const BulkRowMetrics = ({ row, results, metrics, drops, isBase, noColor }: BulkRowMetricsProps) => {
	if (!results.score) return <BulkOtherMetrics metrics={otherRowMetrics(row, results, metrics, { drops })} isBase={isBase} noColor={noColor} />;
	return (
		<BulkScoreMetrics
			metrics={scoreRowMetrics(row, results, results.score, metrics, { drops })}
			isBase={isBase}
			noColor={noColor}
			significance={formatSignificance(bulkRowMetrics(row, results, { drops }).significance)}
		/>
	);
};
