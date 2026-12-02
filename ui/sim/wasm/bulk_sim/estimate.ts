import { ceilDiv } from '../../utils/sums';
import { ROUND_BLOCK_ITERATIONS } from '../rounds_constants_auto_gen';
import { BULK_RACE_FLOOR_ITERATIONS, BULK_RACE_RESULT_FLOOR, BULK_RACE_SHOWN_ITERATIONS } from './constants_auto_gen';

// L(n), the most candidates the race keeps live at n iterations; every candidate before the first look.
const raceCeiling = (candidates: number, shown: number, iterations: number): number => {
	const least = shown + Math.max(shown, 5);
	if (iterations <= 0) return Math.max(least, candidates);
	return Math.max(least, ceilDiv(candidates * BULK_RACE_FLOOR_ITERATIONS, iterations));
};

/**
 * The iterations a race of `candidateCount` candidates is expected to run when it shows `topResults` of them, every lane
 * together: the result floor's worth with only the ceiling dropping, then the shown rows and the baseline to
 * BULK_RACE_SHOWN_ITERATIONS. The integer formula of estimateBulkSimIterations in sim/core/bulk/estimate.go.
 */
export const estimateBulkSimIterations = (candidateCount: number, topResults: number): number => {
	const shown = Math.min(topResults, candidateCount);
	let iterations = 0;
	for (let n = 0; n < BULK_RACE_RESULT_FLOOR; n += ROUND_BLOCK_ITERATIONS) {
		iterations += (Math.min(candidateCount, raceCeiling(candidateCount, shown, n)) + 1) * ROUND_BLOCK_ITERATIONS;
	}
	return iterations + (shown + 1) * (BULK_RACE_SHOWN_ITERATIONS - BULK_RACE_RESULT_FLOOR);
};
