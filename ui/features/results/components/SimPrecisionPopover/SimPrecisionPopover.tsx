import { PrecisionOptions } from '@features/components/PrecisionOptions';
import { ScoreWeightsField } from '@features/components/ScoreWeightsField';
import i18n from '@i18n/config';
import { usePlayer, useSim } from '@sim/context/SimHostContext';
import { useSimStore } from '@sim/hooks/useSimStore';
import { setScoreWeights, setSingleScore } from '@sim/settings/bulk_settings';
import type { PrecisionSettings } from '@sim/settings/precision';
import { Sim } from '@sim/sim';
import { formatToCompactNumber } from '@sim/utils/format';
import { BooleanPicker } from '@ui-kit/BooleanPicker';
import { Button } from '@ui-kit/Button';

import { trackEvent } from '../../../../tracking/utils';
import { useSingleScore } from '../../hooks/useSingleScore';
import { resultMetricLabel } from '../../model/sim_results';

const t = (key: string) => i18n.t(`sidebar.precision.${key}`);

const setIterations = (sim: Sim, iterations: number) => {
	trackEvent({ action: 'settings', category: 'iterations', label: 'update', value: iterations });
	sim.setIterations(iterations);
};

/** Turns the single sim's Score on and sets its mix. The line under it says what a Target ± run then follows. */
const SingleScoreSetting = ({ target }: { target: boolean }) => {
	const player = usePlayer();
	const { offered, weights } = useSingleScore();
	if (!offered) return null;
	const note = weights ? (target ? 'on_target' : 'on') : target ? 'off_target' : null;
	return (
		<div className="flex flex-col gap-2 border-t border-border-muted pt-2" data-testid="single-score-setting">
			<BooleanPicker
				id="sim-score"
				label={resultMetricLabel('score')}
				labelTooltip={i18n.t('sidebar.score_mix.tooltip')}
				layout="inline"
				value={!!weights}
				onChange={on => {
					trackEvent({ action: 'settings', category: 'single_score', label: 'toggle', value: String(on) });
					setSingleScore(player, on);
				}}
			/>
			{weights && <ScoreWeightsField idPrefix="sim-score-weight" value={weights} onChange={next => setScoreWeights(player, next)} />}
			{note && <span className="text-xs text-gray-400">{i18n.t(`sidebar.score_mix.note.${note}`)}</span>}
		</div>
	);
};

/** The Simulate cog's body: Target ± with its target and Max, or a fixed count with the default and twice it as presets. */
export const SimPrecisionPopover = () => {
	const sim = useSim();
	const precisionMode = useSimStore('precisionMode');
	const iterations = useSimStore('iterations');
	const target = useSimStore('target');
	const maxIterationMultiplier = useSimStore('maxIterationMultiplier');

	// A cleared target or count keeps the one before: neither has a value that means unset.
	const onChange = (patch: Partial<PrecisionSettings>) => {
		if (patch.precisionMode) sim.setPrecisionMode(patch.precisionMode);
		if (patch.target) sim.setPrecisionTarget(patch.target);
		if (patch.maxIterationMultiplier !== undefined) sim.setMaxIterationMultiplier(patch.maxIterationMultiplier);
		if (patch.iterations) setIterations(sim, patch.iterations);
	};

	return (
		<div className="flex w-64 flex-col gap-2" data-testid="sim-precision-popover">
			<PrecisionOptions
				value={{ precisionMode, iterations, target, maxIterationMultiplier }}
				onChange={onChange}
				defaultIterations={Sim.DEFAULT_ITERATIONS}
				idPrefix="sim-precision"
				text={t}
				maxDecimalDigits={2}
				iterationsAside={Sim.ITERATION_PRESETS.map(preset => (
					<Button
						key={preset}
						size="sm"
						variant={iterations === preset ? 'primary' : 'outline-primary'}
						aria-pressed={iterations === preset}
						data-testid="sim-precision-preset"
						onClick={() => setIterations(sim, preset)}>
						{formatToCompactNumber(preset)}
					</Button>
				))}
			/>
			<SingleScoreSetting target={precisionMode === 'target'} />
		</div>
	);
};
