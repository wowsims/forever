import type { SimResult } from '@sim/proto/sim_result';
import { describe, expect, it } from 'vitest';

import { referenceDiffs } from './reference_diffs';

const ITERATIONS = 10_000;

const run = ({ dps = 800, deaths = 50 }) => {
	// A spread of 100 is a standard error of 1, and √2 for the difference of two runs.
	const metric = (avg: number) => ({ avg, stdev: 100 });
	return {
		iterations: ITERATIONS,
		raidMetrics: { dps: metric(dps), hps: metric(0) },
		getFirstPlayer: () => ({
			tps: metric(2000),
			dtps: metric(500),
			tmi: metric(20),
			tto: metric(0),
			chanceOfDeath: { avg: deaths, stdev: Math.sqrt((deaths * (100 - deaths)) / ITERATIONS) },
		}),
	} as unknown as SimResult;
};

describe('referenceDiffs', () => {
	it('colours a change past 3 standard errors, and leaves one that a rerun of the same setup may show uncoloured', () => {
		const dps = (gain: number) => referenceDiffs(run({ dps: 800 + gain }), run({})).dps!;
		// 2.8 and 3.2 standard errors. The first is past the 95% mark.
		expect([dps(4).tone, dps(4.5).tone, dps(-4.5).tone]).toEqual([null, 'positive', 'negative']);
		expect(dps(4).text).toBe('+4.00 (0.50%)');
	});

	it('reads the chance of death by the error of its average, where fewer deaths are the gain', () => {
		const deaths = (diff: number) => referenceDiffs(run({ deaths: 50 + diff }), run({})).cod!.tone;
		expect([deaths(1.6), deaths(2.3), deaths(-2.3)]).toEqual([null, 'negative', 'positive']);
	});
});
