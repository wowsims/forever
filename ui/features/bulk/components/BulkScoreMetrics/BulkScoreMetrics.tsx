import { formatScorePoints, ScorePoints } from '@features/components/ScorePoints';
import i18n from '@i18n/config';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { Tooltip } from '@ui-kit/Tooltip';
import { Fragment, useId } from 'react';

import { formatBulkPct } from '../../model/results/format';
import { gainPct } from '../../model/results/row_metrics';
import type { BulkScoreRowMetrics } from '../../model/results/score';
import { metricLabel } from '../../model/run/metric';
import { BulkMetricError } from '../BulkOtherMetrics';

export interface BulkScoreMetricsProps {
	metrics: readonly BulkScoreRowMetrics[];
	/** The current gear's row: no differences. */
	isBase?: boolean;
	/** Leaves the points uncoloured, as on outdated results. */
	noColor?: boolean;
}

const t = (key: string, options: Record<string, string> = {}) => i18n.t(`bulk_tab.results.score.${key}`, options);

/** What a row's Score is made of: a line per metric with its value, its change to the current gear's and the points that gives. */
export const BulkScoreMetrics = ({ metrics, isBase = false, noColor = false }: BulkScoreMetricsProps) => {
	const tooltipId = useId();
	if (!metrics.length) return null;
	const scale = Math.max(...metrics.map(({ points }) => Math.abs(points)));
	return (
		<>
			<div
				className="mt-2 grid grid-cols-[auto_1fr_auto_auto] items-baseline gap-x-2 gap-y-1 text-xs whitespace-nowrap tabular-nums"
				data-testid="bulk-score-metrics">
				{metrics.map(({ metric, avg, plusMinus, spread, diff, baselineAvg, share, points, aboveTarget }) => {
					const label = metricLabel(metric);
					return (
						<Fragment key={metric}>
							<span className="text-gray-400">{label}</span>
							<span>
								{formatToNumber(avg, { minimumFractionDigits: 1, maximumFractionDigits: 1 })}
								<BulkMetricError
									plusMinus={plusMinus}
									spread={spread}
									tooltipId={tooltipId}
									marginTooltip={t(aboveTarget ? 'metric_above_target' : 'metric_margin', { metric: label })}
									warn={aboveTarget}
								/>
							</span>
							<span className="text-right text-gray-400">{!isBase && formatBulkPct(gainPct(diff, baselineAvg, metric), metric)}</span>
							{isBase || share === 0 ? (
								<span />
							) : (
								<ScorePoints
									points={points}
									scale={scale}
									noColor={noColor}
									tooltipId={tooltipId}
									tooltip={t('points', {
										metric: label,
										share: formatToPercent(share * 100, { maximumFractionDigits: 1 }),
										points: formatScorePoints(points),
									})}
								/>
							)}
						</Fragment>
					);
				})}
			</div>
			<Tooltip id={tooltipId} />
		</>
	);
};
