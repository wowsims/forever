import type { TopGearResult } from '@sim/bulk/types';
import { Z_95, zTest } from '@sim/utils/math';

/** A row's own iteration count, or `fallback` for a result that carries none. */
export const rowIterations = (result: TopGearResult, fallback: number): number => result.dpsMetrics.aggregatorData?.n || fallback;

/**
 * Whether two adjacent results are indistinguishable, which decides where the results table draws a
 * "tied" bracket.
 *
 * The backend returns a *paired* error, the error of the difference between two runs that shared
 * their random seeds, but only for the pairs it actually compared: each result against the
 * baseline, and each result against the one ranked immediately below it. Anywhere else, or where
 * the backend returned nothing, this falls back to an unpaired two-sample z-test on the two means.
 *
 * `backendRank` is what makes "immediately below" mean the backend's order rather than the display
 * order: the two differ, because the baseline row is spliced in and everything is re-sorted by DPS.
 * A pair the backend settled as tied within the run's precision is tied whatever its gap in paired errors.
 */
const pairTied = (upper: TopGearResult, lower: TopGearResult, baseline: TopGearResult | null, iterations: number): boolean => {
	let pairedError: number | undefined;
	if (upper === baseline) {
		pairedError = lower.pairedErrorToBaseline;
	} else if (lower === baseline) {
		pairedError = upper.pairedErrorToBaseline;
	} else if (upper.backendRank !== undefined && lower.backendRank === upper.backendRank + 1) {
		if (upper.tiedWithNextResult) return true;
		pairedError = upper.pairedErrorToNextResult;
	}
	if (pairedError) {
		return Math.abs(upper.dpsMetrics.avg - lower.dpsMetrics.avg) <= Z_95 * pairedError;
	}
	return !zTest(
		rowIterations(upper, iterations),
		upper.dpsMetrics.avg,
		upper.dpsMetrics.stdev,
		rowIterations(lower, iterations),
		lower.dpsMetrics.avg,
		lower.dpsMetrics.stdev,
	).isDiff;
};

/**
 * The results split into runs of adjacent rows that cannot be told apart. Adjacency is deliberately
 * transitive-by-neighbour rather than all-pairs: A ties B and B ties C puts all three in one chain
 * even where A and C would separate.
 */
export const buildTieChains = <T extends TopGearResult>(results: readonly T[], baseline: T | null, iterations: number): T[][] => {
	const chains: T[][] = [];
	for (const result of results) {
		const currentChain = chains[chains.length - 1];
		const previousResult = currentChain?.[currentChain.length - 1];
		if (previousResult && pairTied(previousResult, result, baseline, iterations)) {
			currentChain.push(result);
		} else {
			chains.push([result]);
		}
	}
	return chains;
};
