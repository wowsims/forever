import { PrecisionMetric, ScoreWeights } from '@generated/proto/api';

/** The weights a tank's Score starts from. Threat leads, and the other three count enough to break ties. */
export const DEFAULT_SCORE_WEIGHTS = ScoreWeights.create({ dps: 10, tps: 75, dtps: 10, tmi: 5 });

export type ScoreMetric = Exclude<keyof ScoreWeights, symbol>;

/** In the order the weight fields and the rows list them. DTPS and TMI take points away as they rise. */
export const SCORE_METRICS: ReadonlyArray<{ key: ScoreMetric; metric: PrecisionMetric; lowerIsBetter: boolean }> = [
	{ key: 'dps', metric: PrecisionMetric.PrecisionMetricDps, lowerIsBetter: false },
	{ key: 'tps', metric: PrecisionMetric.PrecisionMetricTps, lowerIsBetter: false },
	{ key: 'dtps', metric: PrecisionMetric.PrecisionMetricDtps, lowerIsBetter: true },
	{ key: 'tmi', metric: PrecisionMetric.PrecisionMetricTmi, lowerIsBetter: true },
];

/** Each metric's share of the weights' sum, as ScoreShares in sim/core/rounds/score.go but unsigned. All are 0 while no weight is above 0. */
export const scoreShares = (weights: ScoreWeights): Record<ScoreMetric, number> => {
	const sum = SCORE_METRICS.reduce((total, { key }) => total + weights[key], 0);
	const share = (key: ScoreMetric) => (sum > 0 ? weights[key] / sum : 0);
	return { dps: share('dps'), tps: share('tps'), dtps: share('dtps'), tmi: share('tmi') };
};
