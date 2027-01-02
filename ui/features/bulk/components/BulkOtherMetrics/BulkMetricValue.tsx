import { ResultMetricError } from '@features/results/components/ResultMetricValue';
import { formatToNumber } from '@sim/utils/format';

import { formatBulkMargin, formatBulkSpread } from '../../model/results/format';
import type { BulkOtherRowMetrics } from '../../model/results/row_metrics';
import { metricLabel } from '../../model/run/metric';

export interface BulkMetricValueProps {
	entry: BulkOtherRowMetrics;
	tooltipId: string;
	marginTooltip: string;
	/** Colours the margin, as one looser than the run's target. */
	warn?: boolean;
}

/** The first two cells of a metric's line under a row's ranked value: "TPS" and "1,234.5 ±0.28 · σ 23", or the average alone for one with no error. */
export const BulkMetricValue = ({ entry: { metric, avg, plusMinus, spread }, tooltipId, marginTooltip, warn = false }: BulkMetricValueProps) => (
	<>
		<span className="text-gray-400">{metricLabel(metric)}</span>
		<span>
			{formatToNumber(avg, { minimumFractionDigits: 1, maximumFractionDigits: 1 })}
			{plusMinus > 0 && (
				<span className="text-gray-400">
					{' '}
					<ResultMetricError
						margin={formatBulkMargin(plusMinus)}
						spread={spread > 0 ? formatBulkSpread(spread) : undefined}
						tooltipId={tooltipId}
						marginTooltip={marginTooltip}
						marginClassName={warn ? 'text-warning' : undefined}
					/>
				</span>
			)}
		</span>
	</>
);
