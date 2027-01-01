import { PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import type { BulkRankedResult, BulkResults } from '@sim/bulk/types';
import { Gear } from '@sim/proto/gear';
import { SCORE_BASELINE } from '@sim/wasm/rounds_constants_auto_gen';
import { dropsMetrics, dropsOtherMetric as other } from '@testing/storybook/fixtures/bulk-drops';
import { describe, expect, it } from 'vitest';

import { bulkRowMetrics } from './row_metrics';
import { scoreAboveTarget, scoreRowMetrics } from './score';

const {
	PrecisionMetricDps: DPS,
	PrecisionMetricTps: TPS,
	PrecisionMetricDtps: DTPS,
	PrecisionMetricTmi: TMI,
	PrecisionMetricChanceOfDeath: DEATH,
	PrecisionMetricScore: SCORE,
} = PrecisionMetric;
const METRICS = [DPS, TPS, DTPS, TMI, DEATH];

const row = (score: number, error: number, [dps, tps, dtps, tmi, deaths]: number[]): BulkRankedResult =>
	({
		gear: new Gear({}),
		dpsMetrics: dropsMetrics(score),
		pairedErrorToBaseline: error,
		scoreTargetErrorPct: 0.2,
		pairedDiffToBaseline: score - SCORE_BASELINE,
		otherMetrics: [
			other(DPS, 500 + dps, dps, 1),
			other(TPS, 1700 + tps, tps, 1),
			other(DTPS, 540 + dtps, dtps, 1),
			other(TMI, 20 + tmi, tmi, 1),
			other(DEATH, deaths, deaths, 1),
		],
	}) as unknown as BulkRankedResult;

const BASELINE = row(SCORE_BASELINE, 0, [0, 0, 0, 0, 0]);
// DPS +1%, TPS +2%, DTPS +5%, TMI from 20 to 24 and deaths from none to 10%: 1 + 14 - 5 - 2 - 5 points.
const TRADE = row(1003, 0.4, [5, 34, 27, 4, 10]);
const SAFER = row(1005, 0.4, [0, 0, -27, 0, 0]);

const results = (targetErrorPct: number, weights = ScoreWeights.create({ dps: 2, tps: 14, dtps: 2, tmi: 1, chanceOfDeath: 1 })): BulkResults => ({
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
		expect(metrics.map(({ metric, share }) => [metric, share])).toEqual([
			[DPS, 0.1],
			[TPS, 0.7],
			[DTPS, 0.1],
			[TMI, 0.05],
			[DEATH, 0.05],
		]);
		[1, 14, -5, -2, -5].forEach((points, index) => expect(metrics[index].points).toBeCloseTo(points));
	});

	it('gives a metric with no weight no points', () => {
		const run = results(0.001, ScoreWeights.create({ tps: 1 }));
		expect(scoreRowMetrics(TRADE, run, run.score!, [DTPS])).toMatchObject([{ metric: DTPS, share: 0, points: 0, aboveTarget: false }]);
	});

	it('marks a weighted metric whose own ± is wider than what the run asks of the row', () => {
		// 1.96 * 100 / sqrt(10,000) is 0.12% of the row's 1,734 TPS and 0.35% of its 567 DTPS, and 1.96 points of its deaths.
		const run = results(0.1);
		expect(scoreRowMetrics(TRADE, run, run.score!, [TPS, DTPS, DEATH]).map(({ aboveTarget }) => aboveTarget)).toEqual([false, true, true]);
	});
});

describe('a Score’s ±', () => {
	it('is its paired difference’s in every mode, and the current gear shows none', () => {
		expect(bulkRowMetrics(TRADE, results(0))).toMatchObject({ avg: 1003, diff: 3, plusMinus: 1.96 * 0.4 });
		expect(bulkRowMetrics(BASELINE, results(0))).toMatchObject({ avg: SCORE_BASELINE, diff: 0, plusMinus: 0 });
	});

	it('says so where it ended above what the run asks of the row, wider than the target for its deaths, and never on a run without one', () => {
		expect(scoreAboveTarget(results(0.1), TRADE, 2.1)).toContain('above_target');
		expect(scoreAboveTarget(results(0.1), TRADE, 2)).toBeUndefined();
		expect(scoreAboveTarget(results(0), TRADE, 50)).toBeUndefined();
	});
});
