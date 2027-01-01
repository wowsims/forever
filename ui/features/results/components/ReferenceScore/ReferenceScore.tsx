import { formatScorePoints, SCORE_COLORS, ScoreBar, scoreTone } from '@features/components/ScoreBar';
import { ScoreWeightsField } from '@features/components/ScoreWeightsField';
import type { ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { SimResult } from '@sim/proto/sim_result';
import { formatToNumber } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Popover } from '@ui-kit/Popover';
import { Tooltip } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { useId } from 'react';

import { referenceScore } from '../../model/reference_score';
import { resultMetricLabel } from '../../model/sim_results';
import { ResultMetricValue } from '../ResultMetricValue';

export interface ReferenceScoreProps {
	current: SimResult;
	reference: SimResult;
	weights: ScoreWeights;
	onWeightsChange: (weights: ScoreWeights) => void;
}

const t = (key: string, options: Record<string, string> = {}) => i18n.t(`sidebar.score_mix.${key}`, options);

/** The run's Score against the reference, what each metric adds to it or takes away, and a cog that opens the Score mix. */
export const ReferenceScore = ({ current, reference, weights, onWeightsChange }: ReferenceScoreProps) => {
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
						{t('unscored', { metric: resultMetricLabel(scored.unscored) })}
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
					<ScoreWeightsField idPrefix="sidebar-score-weight" value={weights} onChange={onWeightsChange} />
				</Popover>
			</div>
			{'points' in scored && (
				<>
					<ScoreBar points={scored.points} tooltipId={tooltipId} tooltip={t('bar')} />
					<div className="flex flex-wrap gap-x-2 gap-y-1 text-xs tabular-nums">
						{scored.points.map(({ key, points }) => (
							<span key={key} className="flex items-center gap-1">
								<span aria-hidden className={clsx('size-2', SCORE_COLORS[key])} />
								<span className="text-gray-400">{resultMetricLabel(key)}</span>
								<span className="data-[tone=negative]:text-danger data-[tone=positive]:text-success" data-tone={scoreTone(points)}>
									{formatScorePoints(points)}
								</span>
							</span>
						))}
					</div>
				</>
			)}
			<Tooltip id={tooltipId} />
		</div>
	);
};
