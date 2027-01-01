import { scoreMetricLabel } from '@features/results/model/sim_results';
import type { ScoreWeights } from '@generated/proto/api';
import i18n from '@i18n/config';
import { usePlayer, useSim } from '@sim/context/SimHostContext';
import { useUiStore } from '@sim/hooks/useUiStore';
import { bulkState, setScoreMix } from '@sim/settings/bulk_settings';
import { activeScoreWeights, SCORE_METRICS, type ScoreMix, scoreShares, scoreSliderWeights } from '@sim/settings/score_weights';
import { formatToNumber, formatToPercent } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Field } from '@ui-kit/Field';
import { Icon } from '@ui-kit/Icon';
import { Slider } from '@ui-kit/Slider';
import { Switch } from '@ui-kit/Switch';
import { NumberField } from '@ui-kit/TextField';
import { LocaleHtml, Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { useId } from 'react';
import { useStore } from 'zustand';

export interface ScoreMixFieldViewProps {
	/** Starts the fields' ids, as the run card and the results sidebar are both on the page. */
	idPrefix: string;
	/** The weights that count: the slider's, or the custom ones while `custom` is set. */
	value: ScoreWeights;
	custom: boolean;
	/** Offers the switch to the custom fields. */
	choice: boolean;
	disabled?: boolean;
	onCustomChange: (custom: boolean) => void;
	onChange: (weights: ScoreWeights) => void;
}

const t = (key: string, options: Record<string, string> = {}) => i18n.t(`sidebar.score_mix.${key}`, options);

const formatShare = (share: number) => formatToPercent(share * 100, { maximumFractionDigits: 1 });

// What the slider trades: a percentage point of deaths against percent of DPS, each at its share.
const worthText = (weights: ScoreWeights): string => {
	const { chanceOfDeath: survival, dps: damage } = scoreShares(weights);
	if (!damage) return t('worth.deaths_only');
	if (!survival) return t('worth.damage_only');
	return t('worth.both', { dps: formatToNumber(survival / damage, { maximumFractionDigits: 2 }) });
};

// The slider's value is the damage share, so the thumb moves towards the side that gains.
const SurvivalSlider = ({ value, disabled, onChange }: Pick<ScoreMixFieldViewProps, 'value' | 'disabled' | 'onChange'>) => {
	const survival = scoreShares(value).chanceOfDeath;
	const [survivalText, damageText] = [formatShare(survival), formatShare(1 - survival)];
	return (
		<div className="w-full">
			<div className="flex justify-between text-xs tabular-nums">
				<span>
					{t('survival')} <span className="text-gray-400">{survivalText}</span>
				</span>
				<span>
					<span className="text-gray-400">{damageText}</span> {t('damage')}
				</span>
			</div>
			<Slider
				value={Math.round((1 - survival) * 100)}
				step={5}
				disabled={disabled}
				aria-label={t('slider_label')}
				valueText={`${t('survival')} ${survivalText}, ${t('damage')} ${damageText}`}
				testId="score-slider"
				onChange={damage => onChange(scoreSliderWeights(100 - damage))}
			/>
		</div>
	);
};

// A number per metric, each over its share of their sum. The last column is as wide as its long label.
const CustomWeights = ({ idPrefix, value, disabled, onChange }: Pick<ScoreMixFieldViewProps, 'idPrefix' | 'value' | 'disabled' | 'onChange'>) => {
	const shares = scoreShares(value);
	return (
		<div className="grid w-full grid-cols-[repeat(4,minmax(0,1fr))_auto] gap-1">
			{SCORE_METRICS.map(({ key }) => (
				<div key={key} className="grid gap-1 text-right text-xs">
					<NumberField
						id={`${idPrefix}-${key}`}
						label={scoreMetricLabel(key)}
						size="sm"
						positive
						disabled={disabled}
						className="items-end"
						inputClassName="text-right"
						value={value[key]}
						onChange={weight => onChange({ ...value, [key]: weight })}
					/>
					<span className="px-2 text-gray-400 tabular-nums" data-testid="score-weight-share">
						{formatShare(shares[key])}
					</span>
				</div>
			))}
		</div>
	);
};

/** The Score mix: one slider between survival and damage, or with power tools a number per metric. */
export const ScoreMixFieldView = ({ idPrefix, value, custom, choice, disabled, onCustomChange, onChange }: ScoreMixFieldViewProps) => {
	const labelId = useId();
	const helpId = useId();
	return (
		<Field.Root role="group" labelId={labelId} aria-labelledby={labelId} testId="score-mix-field">
			<div className="flex w-full items-center gap-2">
				<Field.Label>{t('label')}</Field.Label>
				{/* As the Drops cards' info mark. */}
				<Button
					variant="unstyled"
					className="text-sm text-gray-400 hover:text-primary focus-visible:focus-ring"
					aria-label={i18n.t('common.help')}
					data-testid="score-mix-help"
					{...tooltipAnchorProps(helpId)}>
					<Icon name="circle-info" />
				</Button>
				{/* Above, so it covers neither the slider nor the fields. */}
				<Tooltip
					id={helpId}
					place="top-start"
					content={
						custom ? (
							t('tooltip.custom')
						) : (
							<>
								<LocaleHtml html={t('tooltip.simple')} />
								<p>{worthText(value)}</p>
							</>
						)
					}
				/>
				{choice && (
					<Switch
						className="ml-auto"
						size="xs"
						tone="neutral"
						labelPlacement="start"
						label={t('custom')}
						value={custom}
						disabled={disabled}
						testId="score-mix-custom"
						onChange={onCustomChange}
					/>
				)}
			</div>
			{custom ? (
				<CustomWeights idPrefix={idPrefix} value={value} disabled={disabled} onChange={onChange} />
			) : (
				<SurvivalSlider value={value} disabled={disabled} onChange={onChange} />
			)}
		</Field.Root>
	);
};

export type ScoreMixFieldProps = Pick<ScoreMixFieldViewProps, 'idPrefix' | 'disabled'>;

/** The player's Score mix, the same one everywhere it shows. */
export const ScoreMixField = (props: ScoreMixFieldProps) => {
	const sim = useSim();
	const player = usePlayer();
	const powerTools = useUiStore('showPowerTools');
	const mix: ScoreMix = useStore(sim.store, () => bulkState(player));
	const custom = powerTools && mix.scoreCustom;
	return (
		<ScoreMixFieldView
			{...props}
			value={activeScoreWeights(mix, powerTools)}
			custom={custom}
			choice={powerTools}
			onCustomChange={scoreCustom => setScoreMix(player, { scoreCustom })}
			onChange={weights => setScoreMix(player, custom ? { scoreWeights: weights } : { scoreSlider: weights })}
		/>
	);
};
