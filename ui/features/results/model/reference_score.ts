import type { DistributionMetrics, ScoreWeights } from '@generated/proto/api';
import type { SimResult } from '@sim/proto/sim_result';
import { bulkState } from '@sim/settings/bulk_settings';
import { DEFAULT_SCORE_WEIGHTS, SCORE_METRICS, type ScoreMetric, scoreShares } from '@sim/settings/score_weights';
import type { IndividualSimHost } from '@sim/sim_host';
import { stDevToConf95 } from '@sim/utils/math';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';

export interface ReferenceScore {
	score: number;
	/** At most this wide at 95%: the sum of the metrics' own margins, over both runs, which draw seeds of their own. */
	plusMinus: number;
	/** What each weighted metric adds to the Score over the reference's, or takes away. */
	points: Array<{ key: ScoreMetric; points: number }>;
}

const readMetric = (result: SimResult, key: ScoreMetric): DistributionMetrics => (key === 'dps' ? result.raidMetrics.dps : result.getFirstPlayer()![key]);

/** The run's Score against the reference's 1,000, or the weighted metric that averages 0 or less in the reference and so has no percent change. */
export const referenceScore = (current: SimResult, reference: SimResult, weights: ScoreWeights): ReferenceScore | { unscored: ScoreMetric } => {
	const shares = scoreShares(weights);
	const weighted = SCORE_METRICS.filter(({ key }) => shares[key] > 0);
	const unscored = weighted.find(({ key }) => readMetric(reference, key).avg <= 0);
	if (unscored) return { unscored: unscored.key };
	const margin = (result: SimResult) =>
		weighted.reduce(
			(sum, { key }) => sum + (shares[key] * stDevToConf95(readMetric(result, key).stdev, result.iterations)) / readMetric(reference, key).avg,
			0,
		);
	const points = weighted.map(({ key, lowerIsBetter }) => {
		const change = readMetric(current, key).avg / readMetric(reference, key).avg - 1;
		return { key, points: SCORE_BASELINE * shares[key] * change * (lowerIsBetter ? -1 : 1) || 0 };
	});
	return {
		score: points.reduce((sum, entry) => sum + entry.points, SCORE_BASELINE),
		plusMinus: SCORE_BASELINE * Math.hypot(margin(current), margin(reference)),
		points,
	};
};

/** Whether the single sim offers a Score: for a tank with the threat metrics shown, while power tools are on. */
export const offersSingleScore = ({ sim, player }: IndividualSimHost<any>): boolean =>
	player.getPlayerSpec().isTankSpec && sim.getShowThreatMetrics() && sim.getShowPowerTools();

/** The weights of the Score the single sim shows and its Target ± follows, or undefined while it is off. */
export const singleScoreWeights = (host: IndividualSimHost<any>): ScoreWeights | undefined => {
	if (!offersSingleScore(host)) return undefined;
	const { singleScore, scoreWeights } = bulkState(host.player);
	return singleScore ? (scoreWeights ?? DEFAULT_SCORE_WEIGHTS) : undefined;
};
