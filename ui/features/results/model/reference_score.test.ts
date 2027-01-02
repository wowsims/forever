import { ScoreWeights } from '@generated/proto/api';
import type { SimResult } from '@sim/proto/sim_result';
import { describe, expect, it } from 'vitest';

import { referenceScore } from './reference_score';

const run = ({ dps = 500, tps = 1700, dtps = 540, tmi = 20, deaths = 20 }, iterations = 10_000) => {
	// A spread of 10% in every metric. The chance of death carries the error of its average.
	const metric = (avg: number) => ({ avg, stdev: Math.abs(avg) / 10 });
	return {
		iterations,
		raidMetrics: { dps: metric(dps) },
		getFirstPlayer: () => ({
			tps: metric(tps),
			dtps: metric(dtps),
			tmi: metric(tmi),
			chanceOfDeath: { avg: deaths, stdev: Math.sqrt((deaths * (100 - deaths)) / iterations) },
		}),
	} as unknown as SimResult;
};

const WEIGHTS = ScoreWeights.create({ dps: 10, tps: 70, dtps: 10, tmi: 5, cod: 5 });

describe('referenceScore', () => {
	it('scores a run against the reference’s 1,000, with more damage taken, a higher TMI and more deaths taking points away', () => {
		const scored = referenceScore(run({ dps: 505, tps: 1734, dtps: 567, tmi: 24, deaths: 30 }), run({}), WEIGHTS);
		if (!('points' in scored)) throw new Error('not scored');
		expect(scored.points.map(({ key }) => key)).toEqual(['dps', 'tps', 'dtps', 'tmi', 'cod']);
		// Four points more TMI count as 4% and ten points more deaths as 10%, whatever the reference reads.
		[1, 14, -5, -2, -5].forEach((points, index) => expect(scored.points[index].points).toBeCloseTo(points));
		expect(scored.score).toBeCloseTo(1003);
	});

	it('takes its ± from both runs’ spread, each run’s metrics at their widest together', () => {
		// 1.96 * 10% / sqrt(10,000) is 0.196%, a TMI of 20 has 0.0392 points and a chance of death of 20% 0.784. At 90%, 5% and
		// 5% they are 2.1756 points of the Score, and twice that at a quarter of the iterations.
		const scored = referenceScore(run({}, 2_500), run({}), WEIGHTS);
		expect('plusMinus' in scored && scored.plusMinus).toBeCloseTo(Math.hypot(2.1756, 4.3512));
	});

	it('names a weighted metric that averages 0 or less in the reference, and reads past one with no weight', () => {
		expect(referenceScore(run({}), run({ dtps: 0 }), WEIGHTS)).toEqual({ unscored: 'dtps' });
		expect(referenceScore(run({}), run({ dtps: 0 }), ScoreWeights.create({ tps: 1 }))).toMatchObject({ score: 1000 });
	});

	it('calls a metric’s change proven past 3 standard errors, and one that two runs of one setup may show by luck not', () => {
		// At 11,500 iterations each a standard error is 0.66 points: 1.62 more deaths are 2.5 of them and 2.3 are 3.5.
		const provenAt = (deaths: number) => {
			const scored = referenceScore(run({ deaths }, 11_500), run({ deaths: 52.88 }, 11_500), WEIGHTS);
			return 'points' in scored && scored.points.find(({ key }) => key === 'cod')!.proven;
		};
		expect([provenAt(54.5), provenAt(55.18)]).toEqual([false, true]);
	});

	it('gives no Score for a mix in which nothing counts', () => {
		expect(referenceScore(run({}), run({}), ScoreWeights.create())).toEqual({ unscored: null });
	});

	it('counts the first deaths against a reference in which nobody died', () => {
		expect(referenceScore(run({ deaths: 10 }), run({ deaths: 0 }), WEIGHTS)).toMatchObject({ score: 995 });
	});
});
