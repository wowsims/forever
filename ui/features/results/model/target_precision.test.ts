import type { SimResult } from '@sim/proto/sim_result';
import { describe, expect, it } from 'vitest';

import { targetPrecision } from './target_precision';

const run = (errorPct: number, targetErrorPct?: number) =>
	({
		request: { simOptions: targetErrorPct === undefined ? {} : { precision: { targetErrorPct } } },
		result: { errorPct, iterationsDone: 8400 },
	}) as unknown as SimResult;

describe('targetPrecision', () => {
	it('reads the iterations and the ± of a Target ± run that reached its target', () => {
		expect(targetPrecision(run(0.2, 0.2))).toEqual({ iterations: 8400, errorPct: 0.2, capReached: false });
	});

	it('marks a run the cap ended above its target', () => {
		expect(targetPrecision(run(0.35, 0.2))?.capReached).toBe(true);
	});

	it('reads a run with no spread as reaching its target', () => {
		expect(targetPrecision(run(0, 0.2))?.capReached).toBe(false);
	});

	it('reads nothing for a fixed count', () => {
		expect(targetPrecision(run(0.2))).toBeUndefined();
	});
});
