import { Icon } from '@ui-kit/Icon';

export interface StatWeightValueProps {
	value: number;
	ci: number;
	className?: string;
	sign?: 'positive' | 'negative';
}

export const StatWeightValue = ({ value, ci, className, sign }: StatWeightValueProps) => (
	<>
		<span data-testid="results-avg" className={className} data-sign={sign}>
			{value.toFixed(2)}
		</span>{' '}
		<span className="whitespace-nowrap">
			{'('}
			<Icon name="plus-minus" />
			{ci.toFixed(2)}
			{')'}
		</span>
	</>
);
