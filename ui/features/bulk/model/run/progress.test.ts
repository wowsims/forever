import { BulkSimStage, type ProgressMetrics } from '@generated/proto/api';
import type { BulkSimProgressConfig } from '@sim/bulk/types';
import { describe, expect, it } from 'vitest';

import { batchSecondsRemaining, candidateGearProgress, requestIterationsProgress, simProgress } from './progress';

const metrics = (fields: Partial<ProgressMetrics>) =>
	({ completedIterations: 0, totalIterations: 0, completedSims: 0, totalSims: 0, bulkStage: BulkSimStage.BulkSimStageUnknown, ...fields }) as ProgressMetrics;

const config = (fields: Partial<BulkSimProgressConfig> = {}): BulkSimProgressConfig => ({ currentRound: 1, totalRounds: 2, ...fields });

describe('candidateGearProgress', () => {
	it('reports the stage and title alone until it can be measured', () => {
		expect(candidateGearProgress({ now: 1000 })).toEqual({ stage: 'preparing', title: expect.any(String) });
	});

	it('estimates the time left from the rate so far', () => {
		const progress = candidateGearProgress({ completed: 25, total: 100, startedAt: 0, now: 10_000 });
		// 10s for 25 of 100, so 30s for the remaining 75.
		expect(progress.secondsRemaining).toBe(30);
		expect(progress).toMatchObject({ current: 25, total: 100 });
	});

	it('leaves the estimate off before the first candidate lands, so it cannot divide by zero', () => {
		expect(candidateGearProgress({ completed: 0, total: 100, startedAt: 0, now: 10_000 }).secondsRemaining).toBeUndefined();
	});
});

describe('simProgress', () => {
	it('measures its rounds by the aggregate iteration counts when the caller supplies them', () => {
		const progress = simProgress(
			metrics({ totalIterations: 10, completedIterations: 5 }),
			config({ aggregateCompletedIterations: 400, aggregateTotalIterations: 1000, aggregateStartedAt: 0 }),
			0,
			10_000,
			true,
		);
		expect(progress?.total).toBe(2);
		expect(progress?.current).toBeCloseTo(0.8);
		expect(progress?.iterations).toEqual({ completed: 400, total: 1000 });
	});

	it('reports the stage’s own iteration counts without an aggregate', () => {
		const progress = simProgress(metrics({ totalIterations: 100, completedIterations: 50 }), config(), 0, 1000, true);
		expect(progress?.iterations).toEqual({ completed: 50, total: 100 });
	});

	it('reads a one-round run by its iterations, not by its lanes that left', () => {
		// The race's lanes leave long before its iterations are run: 91 of 97 gone at 15 % of the iterations.
		const progress = simProgress(
			metrics({ totalIterations: 100_000, completedIterations: 15_000, totalSims: 97, completedSims: 91 }),
			config({ totalRounds: 1, aggregateStartedAt: 0 }),
			0,
			30_000,
			true,
		);
		expect(progress?.current).toBeCloseTo(0.15);
		expect(progress?.total).toBe(1);
		// 30 s for 15 %, so 170 s for the rest.
		expect(progress?.secondsRemaining).toBeCloseTo(170);
	});

	it('reads out the finalist part’s ± against its target with power tools, the target alone before a ±, how far the run is without them, and nothing with a count', () => {
		const at = (fields: Partial<ProgressMetrics>, powerTools = true) =>
			simProgress(
				metrics({ totalIterations: 100, completedIterations: 50, bulkStage: BulkSimStage.BulkSimStageFinalist, ...fields }),
				config(),
				0,
				1000,
				powerTools,
			);
		// The test i18n stub answers with the key.
		expect(at({ precisionError: 0.31, precisionTarget: 0.2 })?.precision).toBe('sidebar.precision.running');
		expect(at({ precisionTarget: 0.2 })?.precision).toBe('sidebar.precision.running_target');
		expect(at({})?.precision).toBeUndefined();

		const plain = at({ precisionError: 0.31, precisionTarget: 0.2 }, false)!;
		expect(plain.precision).toBe(`${Math.floor((plain.current! / plain.total!) * 100)}%`);
		expect(at({}, false)?.precision).toBeUndefined();
	});

	it('returns null on an unusable estimate, so the last frame stays up', () => {
		const unusable = config({ aggregateCompletedIterations: 50, aggregateTotalIterations: 100, aggregateStartedAt: NaN });
		expect(simProgress(metrics({ totalIterations: 100, completedIterations: 50 }), unusable, 0, 1000, true)).toBeNull();
	});
});

// Seconds per step of a real batch with the same plan for every step: four encounters (1:00, 1:00, 2:00, and 3:00 with
// two targets), each running bundle groups A, B and C.
const MEASURED = [5.7, 5.5, 20.8, 5.5, 5.7, 19.8, 5.5, 5.8, 19.3, 4.2, 4.3, 8.0];

// Replays `times` with each step's progress moving linearly in time: the estimate and the true time left at four points
// of every step.
const replay = (times: readonly number[], groupsPerEncounter: number) => {
	const groups = times.map((_, step) => step % groupsPerEncounter);
	const weights = times.map(() => 40_000);
	const total = times.reduce((sum, time) => sum + time, 0);
	const points: Array<{ running: number; estimate: number | undefined; truth: number }> = [];
	let elapsed = 0;
	for (let running = 0; running < times.length; running++) {
		for (const progress of [0, 0.25, 0.5, 0.75]) {
			const estimate = batchSecondsRemaining({ groups, weights, seconds: times.slice(0, running), running, progress, projectedProgress: progress });
			points.push({ running, estimate, truth: total - elapsed - times[running] * progress });
		}
		elapsed += times[running];
	}
	return points;
};

describe('batch time left', () => {
	it('shows nothing until every bundle group has finished once, which is after the first encounter', () => {
		const points = replay(MEASURED, 3);
		expect(points.filter(point => point.running < 3).every(point => point.estimate === undefined)).toBe(true);
		expect(points.filter(point => point.running >= 3).every(point => point.estimate !== undefined)).toBe(true);
	});

	it('predicts each step from its bundle group’s last step, within 25% while the encounters cost alike', () => {
		for (const { estimate, truth } of replay(MEASURED.slice(0, 9), 3).filter(point => point.running >= 3)) {
			expect(Math.abs(estimate! - truth) / truth).toBeLessThanOrEqual(0.25);
		}
	});

	// The last encounter costs half of what the earlier ones did, which nothing before it shows, so the estimate
	// runs over by up to 18 seconds there and its relative error grows as the time left shrinks.
	it('stays within 20 seconds on the measured batch', () => {
		for (const { estimate, truth } of replay(MEASURED, 3).filter(point => point.running >= 3)) {
			expect(Math.abs(estimate! - truth)).toBeLessThanOrEqual(20);
		}
	});

	it('scales a bundle group’s measured time by the planned iterations of the step it predicts', () => {
		expect(batchSecondsRemaining({ groups: [0, 0], weights: [10_000, 30_000], seconds: [4], running: 1, progress: 0.5, projectedProgress: 0.5 })).toBe(6);
	});

	it('reads the running step against its projection, not the fraction the bar holds', () => {
		// 12 s planned for the step, a quarter of it done against a projection that rose while the bar holds a half.
		expect(batchSecondsRemaining({ groups: [0, 0], weights: [10_000, 30_000], seconds: [4], running: 1, progress: 0.5, projectedProgress: 0.25 })).toBe(9);
	});

	it('shows nothing for a single encounter or a Gear-mode batch, where no bundle group finishes before the last step', () => {
		expect(replay(MEASURED.slice(0, 3), 3).every(point => point.estimate === undefined)).toBe(true);
		expect(replay([12], 1).every(point => point.estimate === undefined)).toBe(true);
	});
});

describe('requestIterationsProgress', () => {
	it('reads the run’s completed iterations over its total and never falls', () => {
		const request = { expected: 93_600, fraction: 0 };
		expect(requestIterationsProgress(request, metrics({ completedIterations: 300, totalIterations: 1200 }))).toBe(0.25);
		// A total raised to the count, as the runner reports it when the run passes its projection.
		expect(requestIterationsProgress(request, metrics({ completedIterations: 400, totalIterations: 2000 }))).toBe(0.25);
		expect(requestIterationsProgress(request, metrics({ completedIterations: 1500, totalIterations: 2000 }))).toBe(0.75);
		expect(requestIterationsProgress(request, metrics({ totalIterations: 0 }))).toBe(0.75);
		expect(requestIterationsProgress(request, metrics({ completedIterations: 2000, totalIterations: 2000 }))).toBe(1);
	});
});
