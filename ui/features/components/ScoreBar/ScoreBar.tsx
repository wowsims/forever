import type { ScoreMetric } from '@sim/settings/score_weights';
import { formatToNumber } from '@sim/utils/format';
import { tooltipAnchorProps } from '@ui-kit/Tooltip';
import { Fragment } from 'react';

export const SCORE_COLORS: Record<ScoreMetric, string> = {
	dps: 'bg-chart-series-1',
	tps: 'bg-chart-series-4',
	dtps: 'bg-chart-series-8',
	tmi: 'bg-chart-series-7',
};

export const formatScorePoints = (points: number) => formatToNumber(points, { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: 'exceptZero' });

/** The points' tone as `data-tone`, none at 0. */
export const scoreTone = (points: number) => (points === 0 ? undefined : points > 0 ? 'positive' : 'negative');

export interface ScorePoints {
	key: ScoreMetric;
	points: number;
}

export interface ScoreBarProps {
	points: readonly ScorePoints[];
	tooltipId?: string;
	tooltip?: string;
}

const SIDES = [
	{ sign: 1, mark: '+', className: 'text-success' },
	{ sign: -1, mark: '−', className: 'text-danger' },
] as const;

/**
 * The points each metric adds to a Score over the points each takes away, both from the left. The longer one fills the
 * width and the other is to its scale. Hidden from assistive tech: the lines beside it say the same.
 */
export const ScoreBar = ({ points, tooltipId, tooltip }: ScoreBarProps) => {
	const sides = SIDES.map(side => ({ ...side, entries: points.filter(entry => entry.points * side.sign > 0) })).filter(({ entries }) => entries.length > 0);
	const scale = Math.max(...sides.map(({ entries }) => entries.reduce((sum, entry) => sum + Math.abs(entry.points), 0)));
	return (
		<div
			aria-hidden
			className="grid grid-cols-[auto_1fr] items-center gap-x-1 text-xs leading-none font-bold"
			data-testid="score-bar"
			{...tooltipAnchorProps(tooltipId, tooltip)}>
			{sides.map(({ mark, className, entries }) => (
				<Fragment key={mark}>
					<span className={className}>{mark}</span>
					<div className="flex h-2 gap-px">
						{entries.map(entry => (
							<div key={entry.key} className={SCORE_COLORS[entry.key]} style={{ width: `${(Math.abs(entry.points) / scale) * 100}%` }} />
						))}
					</div>
				</Fragment>
			))}
		</div>
	);
};
