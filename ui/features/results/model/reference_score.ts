import type { DistributionMetrics, ScoreWeights } from '@generated/proto/api';
import type { SimResult } from '@sim/proto/sim_result';
import { bulkState } from '@sim/settings/bulk_settings';
import { isInPoints } from '@sim/settings/display_metrics';
import { activeScoreWeights, SCORE_METRICS, type ScoreMetric, scorePoints, scoreShares } from '@sim/settings/score_weights';
import type { IndividualSimHost } from '@sim/sim_host';
import { stDevToConf95 } from '@sim/utils/math';
import { ROUND_Z95, SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';

export interface ReferenceScore {
	score: number;
	/** At most this wide at 95%: the sum of the metrics' own margins, over both runs, which draw seeds of their own. */
	plusMinus: number;
	/** What each weighted metric adds to the Score over the reference's, or takes away. */
	points: Array<{ key: ScoreMetric; points: number }>;
}

const readMetric = (result: SimResult, key: ScoreMetric): DistributionMetrics => {
	if (key === 'dps') return result.raidMetrics.dps;
	const player = result.getFirstPlayer()!;
	return key === 'cod' ? player.chanceOfDeath : player[key];
};

// The chance of death's stdev is the error of its average already.
const marginOf = (result: SimResult, key: ScoreMetric): number => {
	const { stdev } = readMetric(result, key);
	return key === 'cod' ? ROUND_Z95 * stdev : stDevToConf95(stdev, result.iterations);
};

/**
 * The run's Score against the reference's 1,000. In its place the weighted metric that averages 0 or less in the reference
 * and so has no percent change, or null for a mix in which nothing counts.
 */
export const referenceScore = (current: SimResult, reference: SimResult, weights: ScoreWeights): ReferenceScore | { unscored: ScoreMetric | null } => {
	const shares = scoreShares(weights);
	const weighted = SCORE_METRICS.filter(({ key }) => shares[key] > 0);
	if (!weighted.length) return { unscored: null };
	const unscored = weighted.find(({ key, metric }) => !isInPoints(metric) && readMetric(reference, key).avg <= 0);
	if (unscored) return { unscored: unscored.key };
	const margin = (result: SimResult) =>
		weighted.reduce((sum, { key, metric }) => sum + Math.abs(scorePoints(metric, shares[key], marginOf(result, key), readMetric(reference, key).avg)), 0);
	const points = weighted.map(({ key, metric }) => {
		const { avg } = readMetric(reference, key);
		return { key, points: scorePoints(metric, shares[key], readMetric(current, key).avg - avg, avg) };
	});
	return {
		score: points.reduce((sum, entry) => sum + entry.points, SCORE_BASELINE),
		plusMinus: Math.hypot(margin(current), margin(reference)),
		points,
	};
};

/** Whether the single sim offers a Score: for a tank with the threat metrics shown, while power tools are on. */
export const offersSingleScore = ({ sim, player }: IndividualSimHost<any>): boolean =>
	player.getPlayerSpec().isTankSpec && sim.getShowThreatMetrics() && sim.getShowPowerTools();

/** The weights of the Score the single sim shows and its Target ± follows, or undefined while it is off. */
export const singleScoreWeights = (host: IndividualSimHost<any>): ScoreWeights | undefined => {
	if (!offersSingleScore(host)) return undefined;
	const mix = bulkState(host.player);
	return mix.singleScore ? activeScoreWeights(mix, host.sim.getShowPowerTools()) : undefined;
};
