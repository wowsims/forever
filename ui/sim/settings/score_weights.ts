import { PrecisionMetric, ScoreWeights } from '@generated/proto/api';

import type { BulkSlice } from '../state/sim_store';

export type ScoreMetric = Exclude<keyof ScoreWeights, symbol>;

/** In the order the fields and the rows list them. DTPS, TMI and the chance of death take points away as they rise. */
export const SCORE_METRICS: ReadonlyArray<{ key: ScoreMetric; metric: PrecisionMetric; lowerIsBetter: boolean }> = [
	{ key: 'dps', metric: PrecisionMetric.PrecisionMetricDps, lowerIsBetter: false },
	{ key: 'tps', metric: PrecisionMetric.PrecisionMetricTps, lowerIsBetter: false },
	{ key: 'dtps', metric: PrecisionMetric.PrecisionMetricDtps, lowerIsBetter: true },
	{ key: 'tmi', metric: PrecisionMetric.PrecisionMetricTmi, lowerIsBetter: true },
	{ key: 'chanceOfDeath', metric: PrecisionMetric.PrecisionMetricChanceOfDeath, lowerIsBetter: true },
];

/** Each metric's share of the weights' sum, as ScoreShares in sim/core/rounds/score.go but unsigned. All are 0 while no weight is above 0. */
export const scoreShares = (weights: ScoreWeights): Record<ScoreMetric, number> => {
	const sum = SCORE_METRICS.reduce((total, { key }) => total + weights[key], 0);
	const share = (key: ScoreMetric) => (sum > 0 ? weights[key] / sum : 0);
	return { dps: share('dps'), tps: share('tps'), dtps: share('dtps'), tmi: share('tmi'), chanceOfDeath: share('chanceOfDeath') };
};

/** The custom mix a tank starts from. Threat leads, and the others count enough to break ties. */
export const DEFAULT_SCORE_WEIGHTS = ScoreWeights.create({ dps: 10, tps: 70, dtps: 10, tmi: 5, chanceOfDeath: 5 });

/** The slider's mix: `survival` percent on the chance of death and the rest on DPS. */
export const scoreSliderWeights = (survival: number): ScoreWeights => ScoreWeights.create({ dps: 100 - survival, chanceOfDeath: survival });

export const DEFAULT_SCORE_SLIDER = scoreSliderWeights(60);

/** A player's Score mix: the slider's weights, the custom ones and which of them the player picked. Null weights are the defaults. */
export type ScoreMix = Pick<BulkSlice, 'scoreCustom' | 'scoreWeights' | 'scoreSlider'>;

/** The weights the Score counts with: the custom ones where they are picked and power tools are on, else the slider's. */
export const activeScoreWeights = ({ scoreCustom, scoreWeights, scoreSlider }: ScoreMix, powerTools: boolean): ScoreWeights =>
	scoreCustom && powerTools ? (scoreWeights ?? DEFAULT_SCORE_WEIGHTS) : (scoreSlider ?? DEFAULT_SCORE_SLIDER);
