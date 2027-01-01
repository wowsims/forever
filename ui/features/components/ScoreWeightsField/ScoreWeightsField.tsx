import { resultMetricLabel } from '@features/results/model/sim_results';
import type { ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import { SCORE_METRICS, scoreShares } from '@sim/settings/score_weights';
import { formatToPercent } from '@sim/utils/format';
import { Field } from '@ui-kit/Field';
import { NumberField } from '@ui-kit/TextField';

export interface ScoreWeightsFieldProps {
	/** Starts the fields' ids, as the run card and the results sidebar are both on the page. */
	idPrefix: string;
	value: ScoreWeights;
	disabled?: boolean;
	onChange: (weights: ScoreWeights) => void;
}

/** A weight per metric, each over its share of their sum. */
export const ScoreWeightsField = ({ idPrefix, value, disabled, onChange }: ScoreWeightsFieldProps) => {
	const shares = scoreShares(value);
	return (
		<Field role="group" label={i18n.t('sidebar.score_mix.label')} labelTooltip={i18n.t('sidebar.score_mix.tooltip')} testId="score-weights-field">
			<div className="grid w-full grid-cols-4 gap-2">
				{SCORE_METRICS.map(({ key }) => (
					<div key={key} className="grid gap-1 text-right text-xs">
						<NumberField
							id={`${idPrefix}-${key}`}
							label={resultMetricLabel(key)}
							size="sm"
							positive
							disabled={disabled}
							className="items-end [&>label]:pr-2"
							inputClassName="text-right"
							value={value[key]}
							onChange={weight => onChange({ ...value, [key]: weight })}
						/>
						<span className="px-2 text-gray-400 tabular-nums" data-testid="score-weight-share">
							{formatToPercent(shares[key] * 100, { maximumFractionDigits: 1 })}
						</span>
					</div>
				))}
			</div>
		</Field>
	);
};
