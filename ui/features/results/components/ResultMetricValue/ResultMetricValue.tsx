import type { HTMLAttributes } from 'react';

import { ResultMetricError, type ResultMetricErrorProps } from './ResultMetricError';

export interface ResultMetricValueProps {
	/** Already formatted. */
	average: string;
	/** The metric's short name, set small after the number (e.g. "DPS"). */
	unit: string;
	/** Left out for a value with no error, such as actions per minute. */
	error?: ResultMetricErrorProps;
	size?: 'md' | 'sm';
	/** Makes the number and its unit a tooltip's anchor. The error beside them has tooltips of its own. */
	anchor?: HTMLAttributes<HTMLSpanElement>;
}

// A metric's value line as the results sidebar shows it: the number large, its unit and "(±margin · σ spread)" small beside it.
export const ResultMetricValue = ({ average, unit, error, size = 'md', anchor }: ResultMetricValueProps) => (
	<>
		<span data-testid="topline-result-avg" className={size === 'sm' ? 'text-md' : 'text-2xl leading-none'} {...anchor}>
			{average}
			<span className="text-ui font-normal"> {unit}</span>
		</span>
		{error && (
			<span data-testid="topline-result-error" className="text-ui font-normal">
				(<ResultMetricError {...error} />)
			</span>
		)}
	</>
);
