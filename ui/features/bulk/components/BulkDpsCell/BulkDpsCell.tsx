import { ResultReferenceDiff } from '@features/results/components/ResultMetricList';
import { ResultMetricValue } from '@features/results/components/ResultMetricValue';
import type { ReferenceDiff } from '@features/results/model/reference_diffs';
import i18n from '@i18n/config';
import { Tooltip } from '@ui-kit/Tooltip';
import { useId } from 'react';

import { formatBulkDps, formatBulkMargin, formatBulkSpread } from '../../model/results/format';

export interface BulkDpsCellProps {
	testId?: string;
	/** A line above the value, such as "Current gear". */
	label?: string;
	avg: number;
	/** The metric's label after the value, DPS when left out. */
	unit?: string;
	/** The 95% margin of the value. Zero leaves it out. */
	plusMinus: number;
	/** The standard deviation of the single fights. Zero leaves it out. */
	spread?: number;
	marginTooltip?: string;
	/** A line under the value, such as a margin above the run's target. */
	warning?: string;
	/** The difference to the row it is measured against. Null shows none. */
	diff: ReferenceDiff | null;
}

// A result row's value with its margin and its difference, each with a tooltip.
export const BulkDpsCell = ({
	testId,
	label,
	avg,
	unit = i18n.t('sidebar.results.metrics.dps.label'),
	plusMinus,
	spread = 0,
	marginTooltip = i18n.t('bulk_tab.results.margin_of_error', { metric: unit }),
	warning,
	diff,
}: BulkDpsCellProps) => {
	const errorTooltipId = useId();
	const deltaTooltipId = useId();

	return (
		<div className="flex flex-col items-start gap-2 text-left font-bold" data-testid={testId}>
			{label && <span className="text-sm font-normal">{label}</span>}
			<div>
				<ResultMetricValue
					average={formatBulkDps(avg)}
					unit={unit}
					error={
						plusMinus > 0
							? {
									margin: formatBulkMargin(plusMinus),
									spread: spread > 0 ? formatBulkSpread(spread) : undefined,
									marginTooltip,
									tooltipId: errorTooltipId,
								}
							: undefined
					}
				/>
			</div>
			{warning && (
				<span className="text-xs font-normal text-warning" data-testid="bulk-value-warning">
					{warning}
				</span>
			)}
			{diff && <ResultReferenceDiff diff={diff} tooltipId={deltaTooltipId} hideLabel />}
			<Tooltip id={errorTooltipId} />
			<Tooltip id={deltaTooltipId} />
		</div>
	);
};
