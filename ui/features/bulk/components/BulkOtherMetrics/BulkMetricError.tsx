import { ResultMetricError } from '@features/results/components/ResultMetricValue';

import { formatBulkMargin, formatBulkSpread } from '../../model/results/format';

export interface BulkMetricErrorProps {
	plusMinus: number;
	spread: number;
	tooltipId: string;
	marginTooltip: string;
	/** Colours the margin, as one looser than the run's target. */
	warn?: boolean;
}

/** " ±0.28 · σ 23" after a metric's average under a row's ranked value, or nothing for one with no error. */
export const BulkMetricError = ({ plusMinus, spread, tooltipId, marginTooltip, warn = false }: BulkMetricErrorProps) =>
	plusMinus > 0 && (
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
	);
