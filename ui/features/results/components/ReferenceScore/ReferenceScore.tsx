import { ScorePoints } from '@features/components/ScorePoints';
import type { ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { formatToNumber } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Popover } from '@ui-kit/Popover';
import { Tooltip } from '@ui-kit/Tooltip';
import { Fragment, type ReactNode, useId } from 'react';

import { referenceScore } from '../../model/reference_score';
import { resultMetricLabel, resultMetricShortLabel } from '../../model/sim_results';
import { ResultMetricValue } from '../ResultMetricValue';

export interface ReferenceScoreProps {
	current: SimResult;
	reference: SimResult;
	weights: ScoreWeights;
	/** What the cog opens: the field that sets the mix. */
	mix: ReactNode;
}

const t = (key: string, options: Record<string, string> = {}) => i18n.t(`sidebar.score_mix.${key}`, options);

/** The run's Score against the reference, what each metric adds to it or takes away, and a cog that opens the Score mix. */
export const ReferenceScore = ({ current, reference, weights, mix }: ReferenceScoreProps) => {
	const tooltipId = useId();
	const scored = referenceScore(current, reference, weights);
	return (
		<div className="flex w-full flex-col gap-2" data-testid="reference-score">
			<div className="flex items-center justify-between gap-2 font-bold">
				{'points' in scored ? (
					<span>
						<ResultMetricValue
							average={scored.score.toFixed(2)}
							unit={resultMetricLabel('score')}
							error={{ margin: formatToNumber(scored.plusMinus, { maximumSignificantDigits: 2 }), marginTooltip: t('margin'), tooltipId }}
							size="sm"
						/>
					</span>
				) : (
					<span className="text-xs font-normal text-danger" data-testid="reference-score-unscored">
						{scored.unscored ? t('unscored', { metric: resultMetricShortLabel(scored.unscored) }) : t('empty')}
					</span>
				)}
				<Popover
					side="right"
					align="start"
					backdrop
					className="w-64"
					triggerRender={<Button variant="link" size="sm" className="shrink-0" />}
					triggerTestId="reference-score-settings"
					triggerProps={{ 'aria-label': t('label') }}
					trigger={<Icon name="gear" />}>
					{mix}
				</Popover>
			</div>
			{'points' in scored && (
				<div className="grid grid-cols-[auto_1fr] items-center gap-x-2 gap-y-1 text-xs tabular-nums">
					{scored.points.map(({ key, points, proven }) => (
						<Fragment key={key}>
							<span className="text-gray-400">{resultMetricShortLabel(key)}</span>
							<ScorePoints points={points} noColor={!proven} scale={Math.max(...scored.points.map(entry => Math.abs(entry.points)))} />
						</Fragment>
					))}
				</div>
			)}
			<Tooltip id={tooltipId} />
		</div>
	);
};
