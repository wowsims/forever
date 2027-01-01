import { formatScorePoints, SCORE_COLORS, ScoreBar, scoreTone } from '@features/components/ScoreBar';
import i18n from '@i18n/config';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { Fragment, useId } from 'react';

import { formatBulkPct } from '../../model/results/format';
import { gainPct } from '../../model/results/row_metrics';
import type { BulkScoreRowMetrics } from '../../model/results/score';
import { metricLabel } from '../../model/run/metric';
import { BulkMetricError } from '../BulkOtherMetrics';

export interface BulkScoreMetricsProps {
	metrics: readonly BulkScoreRowMetrics[];
	/** The current gear's row: no differences and no bar. */
	isBase?: boolean;
	/** Leaves the points uncoloured, as on outdated results. */
	noColor?: boolean;
	/** What the bar's tooltip says of the row's Score against the current gear's. */
	significance: string;
}

const t = (key: string, options: Record<string, string> = {}) => i18n.t(`bulk_tab.results.score.${key}`, options);

/**
 * What a row's Score is made of: the points each metric adds and takes away as a bar each, then a line per metric with its
 * value, its change to the current gear's and its points.
 */
export const BulkScoreMetrics = ({ metrics, isBase = false, noColor = false, significance }: BulkScoreMetricsProps) => {
	const tooltipId = useId();
	if (!metrics.length) return null;
	return (
		<>
			{!isBase && (
				<div className="mt-2">
					<ScoreBar
						points={metrics.flatMap(({ key, points }) => (key ? [{ key, points }] : []))}
						tooltipId={tooltipId}
						tooltip={`${t('bar')} ${significance}`}
					/>
				</div>
			)}
			<div
				className="mt-2 grid grid-cols-[auto_auto_1fr_auto_auto] items-baseline gap-x-2 gap-y-1 text-xs whitespace-nowrap tabular-nums"
				data-testid="bulk-score-metrics">
				{metrics.map(({ key, metric, avg, plusMinus, spread, diff, baselineAvg, share, points, aboveTarget }) => {
					const label = metricLabel(metric);
					return (
						<Fragment key={metric}>
							<span aria-hidden className={clsx('size-2', key && share > 0 && SCORE_COLORS[key])} />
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
							<span className="text-right text-gray-400">{!isBase && formatBulkPct(gainPct(diff, baselineAvg))}</span>
							<span
								className="min-w-8 text-right data-[tone=negative]:text-danger data-[tone=positive]:text-success"
								data-tone={noColor ? undefined : scoreTone(points)}
								data-testid="bulk-score-points"
								{...tooltipAnchorProps(
									isBase || share === 0 ? undefined : tooltipId,
									t('points', {
										metric: label,
										share: formatToPercent(share * 100, { maximumFractionDigits: 1 }),
										points: formatScorePoints(points),
									}),
								)}>
								{!isBase && share > 0 && formatScorePoints(points)}
							</span>
						</Fragment>
					);
				})}
			</div>
			<Tooltip id={tooltipId} />
		</>
	);
};
