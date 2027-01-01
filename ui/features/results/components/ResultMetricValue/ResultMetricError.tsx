import i18n from '@i18n/config';
import { Icon } from '@ui-kit/Icon';
import { tooltipAnchorProps } from '@ui-kit/Tooltip';

export interface ResultMetricErrorProps {
	/** The 95% margin of the average, already formatted. */
	margin: string;
	/** The standard deviation, already formatted. Left out for an average that has none of its own, such as a Score's. */
	spread?: string;
	/** The tooltip that says what each of the two means. */
	tooltipId: string;
	/** What the margin's tooltip says in place of the general text. */
	marginTooltip?: string;
	marginClassName?: string;
}

/** "±0.19 · σ 18": how far off the average can be, then how much single fights differ from it. */
export const ResultMetricError = ({
	margin,
	spread,
	tooltipId,
	marginTooltip = i18n.t('sidebar.results.margin_tooltip'),
	marginClassName,
}: ResultMetricErrorProps) => (
	<>
		<span className={marginClassName} data-testid="result-margin" {...tooltipAnchorProps(tooltipId, marginTooltip)}>
			<Icon name="plus-minus" size="xs" />
			{margin}
		</span>
		{spread !== undefined && (
			<>
				{' · '}
				<span data-testid="result-spread" {...tooltipAnchorProps(tooltipId, i18n.t('sidebar.results.spread_tooltip'))}>
					σ {spread}
				</span>
			</>
		)}
	</>
);
