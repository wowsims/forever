import { ScoreWeights } from '@generated/proto/api';
import type { SimResult } from '@sim/proto/sim_result';
import { describe, expect, it } from 'vitest';

import { referenceScore } from './reference_score';

const run = ({ dps = 500, tps = 1700, dtps = 540, tmi = 20 }, iterations = 10_000) => {
	// A spread of 10% in every metric.
	const metric = (avg: number) => ({ avg, stdev: Math.abs(avg) / 10 });
	return {
		iterations,
		raidMetrics: { dps: metric(dps) },
		getFirstPlayer: () => ({ tps: metric(tps), dtps: metric(dtps), tmi: metric(tmi) }),
	} as unknown as SimResult;
};

const WEIGHTS = ScoreWeights.create({ dps: 10, tps: 75, dtps: 10, tmi: 5 });

describe('referenceScore', () => {
	it('scores a run against the reference’s 1,000, with more damage taken and a higher TMI taking points away', () => {
		const scored = referenceScore(run({ dps: 505, tps: 1734, dtps: 567, tmi: 22 }), run({}), WEIGHTS);
		if (!('points' in scored)) throw new Error('not scored');
		expect(scored.points.map(({ key }) => key)).toEqual(['dps', 'tps', 'dtps', 'tmi']);
		[1, 15, -5, -5].forEach((points, index) => expect(scored.points[index].points).toBeCloseTo(points));
		expect(scored.score).toBeCloseTo(1006);
	});

	it('takes its ± from both runs’ spread, each run’s metrics at their widest together', () => {
		// 1.96 * 10% / sqrt(10,000) is 0.196%, 1.96 points, and twice that at a quarter of the iterations.
		const scored = referenceScore(run({}, 2_500), run({}), WEIGHTS);
		expect('plusMinus' in scored && scored.plusMinus).toBeCloseTo(Math.hypot(1.96, 3.92));
	});

	it('names a weighted metric that averages 0 or less in the reference, and reads past one with no weight', () => {
		expect(referenceScore(run({}), run({ tmi: -1 }), WEIGHTS)).toEqual({ unscored: 'tmi' });
		expect(referenceScore(run({}), run({ tmi: -1 }), ScoreWeights.create({ tps: 1 }))).toMatchObject({ score: 1000 });
	});
});
