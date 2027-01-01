import { PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import type { BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { Gear } from '@sim/proto/gear';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';
import { dropsMetrics, dropsOtherMetric as other } from '@testing/storybook/fixtures/bulk-drops';
import { describe, expect, it } from 'vitest';

import { bulkRowMetrics } from './row_metrics';
import { scoreAboveTarget, scoreRowMetrics } from './score';

const { PrecisionMetricDps: DPS, PrecisionMetricTps: TPS, PrecisionMetricDtps: DTPS, PrecisionMetricTmi: TMI, PrecisionMetricScore: SCORE } = PrecisionMetric;
const METRICS = [DPS, TPS, DTPS, TMI];

const row = (score: number, error: number, [dps, tps, dtps, tmi]: number[]): BulkRankedResult =>
	({
		gear: new Gear({}),
		dpsMetrics: dropsMetrics(score),
		pairedErrorToBaseline: error,
		pairedDiffToBaseline: score - SCORE_BASELINE,
		otherMetrics: [other(DPS, 500 + dps, dps, 1), other(TPS, 1700 + tps, tps, 1), other(DTPS, 540 + dtps, dtps, 1), other(TMI, 20 + tmi, tmi, 1)],
	}) as unknown as BulkRankedResult;

const BASELINE = row(SCORE_BASELINE, 0, [0, 0, 0, 0]);
// DPS +1%, TPS +2%, DTPS +5% and TMI +10%: 1 + 15 - 5 - 5 points.
const TRADE = row(1006, 0.4, [5, 34, 27, 2]);
const SAFER = row(1008, 0.4, [0, 0, -27, -0.6]);

const results = (targetErrorPct: number, weights = ScoreWeights.create({ dps: 2, tps: 15, dtps: 2, tmi: 1 })): BulkResults => ({
	metric: SCORE,
	score: { weights, targetErrorPct },
	chains: [[SAFER], [TRADE], [BASELINE]],
	originalGearResults: BASELINE,
	referenceIsCurrent: true,
	currentGear: new Gear({}),
	iterations: 10_000,
});

describe('scoreRowMetrics', () => {
	it('gives each metric its share and the points it adds or takes, which add up to the row’s Score over the baseline’s', () => {
		const run = results(0);
		const metrics = scoreRowMetrics(TRADE, run, run.score!, METRICS);
		expect(metrics.map(({ key, share }) => [key, share])).toEqual([
			['dps', 0.1],
			['tps', 0.75],
			['dtps', 0.1],
			['tmi', 0.05],
		]);
		[1, 15, -5, -5].forEach((points, index) => expect(metrics[index].points).toBeCloseTo(points));
	});

	it('gives a metric with no weight no points', () => {
		const run = results(0.001, ScoreWeights.create({ tps: 1 }));
		expect(scoreRowMetrics(TRADE, run, run.score!, [DTPS])).toMatchObject([{ key: 'dtps', share: 0, points: 0, aboveTarget: false }]);
	});

	it('marks a weighted metric whose own ± is wider than the run’s target', () => {
		// 1.96 * 100 / sqrt(10,000) is 0.12% of the row's 1,734 TPS and 0.35% of its 567 DTPS.
		const run = results(0.2);
		expect(scoreRowMetrics(TRADE, run, run.score!, [TPS, DTPS]).map(({ aboveTarget }) => aboveTarget)).toEqual([false, true]);
	});
});

describe('a Score’s ±', () => {
	it('is its paired difference’s in every mode, and the current gear shows none', () => {
		expect(bulkRowMetrics(TRADE, results(0))).toMatchObject({ avg: 1006, diff: 6, plusMinus: 1.96 * 0.4 });
		expect(bulkRowMetrics(BASELINE, results(0))).toMatchObject({ avg: SCORE_BASELINE, diff: 0, plusMinus: 0 });
	});

	it('says so where it ended above the run’s target, and never on a run without one', () => {
		expect(scoreAboveTarget(results(0.1), 2.1)).toContain('above_target');
		expect(scoreAboveTarget(results(0.1), 1)).toBeUndefined();
		expect(scoreAboveTarget(results(0), 50)).toBeUndefined();
	});
});
