import { formatToNumber } from '@sim/utils/format';
import { tooltipAnchorProps } from '@ui-kit/Tooltip';

export const formatScorePoints = (points: number) => formatToNumber(points, { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: 'exceptZero' });

export interface ScorePointsProps {
	points: number;
	/** The points that fill the bar: the most any metric beside it gains or loses. */
	scale: number;
	/** Leaves the gain or loss uncoloured, as on outdated results or a change that may be chance. */
	noColor?: boolean;
	tooltipId?: string;
	tooltip?: string;
}

/** What one metric adds to a Score or takes away, over a bar as long as its share of the largest: green for a gain, red for a loss. */
export const ScorePoints = ({ points, scale, noColor = false, tooltipId, tooltip }: ScorePointsProps) => (
	<span
		className="relative block min-w-14 px-1 text-right data-[tone=negative]:text-danger data-[tone=positive]:text-success"
		data-tone={noColor || points === 0 ? undefined : points > 0 ? 'positive' : 'negative'}
		data-testid="score-points"
		{...tooltipAnchorProps(tooltipId, tooltip)}>
		<span aria-hidden className="absolute inset-y-0 left-0 bg-current/25" style={{ width: `${scale ? (Math.abs(points) / scale) * 100 : 0}%` }} />
		<span className="relative">{formatScorePoints(points)}</span>
	</span>
);
