import {
	BulkRaceCloseRequest,
	BulkRaceOpenRequest,
	BulkRaceOpenResult,
	BulkRaceStepRequest,
	BulkRaceStepResult,
	BulkSimRequest,
	BulkSimResult,
	BulkSimStage,
	BulkSimTimings,
	ErrorOutcome,
	ErrorOutcomeType,
	PresimResolveResult,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	SimOptions,
} from '@generated/proto/api';
import { EquipmentSpec, ItemSpec } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../../sim_signal_manager';
import type { WorkerPool, WorkerProgressCallback } from '../../workers/worker_pool';
import { runConcurrentBulkSim } from './index';

const SEED = 5000n;
const gearOf = (id: number) => EquipmentSpec.create({ items: [ItemSpec.create({ id })] });
// The baseline wears item 100 and candidate i item 101 + i, so a block's lane is its item id less 100.
const laneOf = (request: RaidSimRequest) => request.raid!.parties[0].players[0].equipment!.items[0].id - 100;
const roundOf = (request: RaidSimRequest) => Number(request.simOptions!.randomSeed - SEED) / 100;
const valuesOf = (lane: number, round: number, iterations: number) => Array.from({ length: iterations }, (_, i) => lane * 1000 + round * 10 + i / 100);

const bulkRequest = (candidates: number, seed = SEED) =>
	BulkSimRequest.create({
		requestId: 'batch',
		baseRequest: RaidSimRequest.create({
			raid: { parties: [{ players: [{ class: 1, equipment: gearOf(100) }] }] },
			simOptions: SimOptions.create({ iterations: 12_500, randomSeed: seed, debug: true }),
		}),
		candidates: Array.from({ length: candidates }, (_, i) => ({ index: 40 + i, gear: gearOf(101 + i) })),
		topResults: 1,
	});

type Block = { request: RaidSimRequest; workerIndex: number; aborted: boolean };

// A pool whose blocks end on the next tick with values that name their lane and round, or, with hold, only when
// aborted. Its session answers each round from the script.
const makePool = (
	workers: number,
	script: (step: BulkRaceStepRequest) => Promise<Partial<BulkRaceStepResult>> | Partial<BulkRaceStepResult>,
	{ hold = false } = {},
) => {
	const blocks: Block[] = [];
	const steps: Array<{ request: BulkRaceStepRequest; workerIndex: number; blocksStarted: number }> = [];
	const opened: Array<{ request: BulkRaceOpenRequest; workerIndex: number }> = [];
	const closed: Array<{ request: BulkRaceCloseRequest; workerIndex: number }> = [];
	const pool = {
		getNumWorkers: () => workers,
		resolvePresims: vi.fn(async (request: RaidSimRequest) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, _onProgress: WorkerProgressCallback, signals: SimSignals, workerIndex: number) =>
				new Promise<RaidSimResult>(resolve => {
					const block: Block = { request, workerIndex, aborted: false };
					blocks.push(block);
					signals.abort.onTrigger(async () => {
						block.aborted = true;
						resolve(RaidSimResult.create({ error: ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }) }));
					});
					if (hold) return;
					const iterations = request.simOptions!.iterations;
					setTimeout(() =>
						resolve(
							RaidSimResult.create({
								iterationsDone: iterations,
								raidMetrics: {
									dps: { avg: 1, allValues: valuesOf(laneOf(request), roundOf(request), iterations) },
									parties: [{ players: [{ name: 'x' }] }],
								},
							}),
						),
					);
				}),
		),
		bulkRaceOpen: vi.fn(async (request: BulkRaceOpenRequest, workerIndex: number) => {
			opened.push({ request, workerIndex });
			return BulkRaceOpenResult.create({
				lanes: request.request!.candidates.length + 1,
				maxIterations: 300,
				projectedIterations: 1200n,
				stage: BulkSimStage.BulkSimStageRace,
			});
		}),
		bulkRaceStep: vi.fn(async (request: BulkRaceStepRequest, workerIndex: number) => {
			steps.push({ request, workerIndex, blocksStarted: blocks.length });
			return BulkRaceStepResult.create(await script(request));
		}),
		bulkRaceClose: vi.fn(async (request: BulkRaceCloseRequest, workerIndex: number) => {
			closed.push({ request, workerIndex });
		}),
	};
	return { workerPool: pool as unknown as WorkerPool, pool, blocks, steps, opened, closed };
};

const finalResult = () => BulkSimResult.create({ topResults: [{ candidateIndex: 41 }], timings: BulkSimTimings.create({ simmingSeconds: 1 }) });

// Round 0 drops candidate 2 (lane 3), round 1 settles, round 2 ends with the result.
const threeRounds = (step: BulkRaceStepRequest): Partial<BulkRaceStepResult> =>
	[
		{ leave: [3], projectedIterations: 1100n, stage: BulkSimStage.BulkSimStageRace, baselineDps: 7 },
		{ projectedIterations: 900n, stage: BulkSimStage.BulkSimStageFinalist, baselineDps: 8 },
		{ leave: [0, 1, 2], end: true, projectedIterations: 900n, stage: BulkSimStage.BulkSimStageFinalist, result: finalResult() },
	][step.round];

describe('runConcurrentBulkSim', () => {
	it('runs every lane in blocks and steps each round in the session on worker 0 with the blocks’ values alone', async () => {
		const { workerPool, blocks, steps, opened, closed } = makePool(3, threeRounds);
		const progress: ProgressMetrics[] = [];
		const result = await runConcurrentBulkSim(bulkRequest(3), workerPool, pm => progress.push(pm), newSignals());

		expect(result.error).toBeUndefined();
		expect(result.topResults).toEqual(finalResult().topResults);
		expect(result.timings!.totalSeconds).toBeGreaterThanOrEqual(0);

		expect(opened).toHaveLength(1);
		expect(opened[0].workerIndex).toBe(0);
		const sent = opened[0].request;
		expect(sent.workers).toBe(3);
		expect(sent.request!.baseRequest!.simOptions).toMatchObject({ randomSeed: SEED, saveAllValues: true, debug: false });
		expect(closed).toEqual([{ request: BulkRaceCloseRequest.create({ session: sent.session }), workerIndex: 0 }]);

		expect(steps.map(({ request, workerIndex }) => [request.session, request.round, workerIndex])).toEqual([
			[sent.session, 0, 0],
			[sent.session, 1, 0],
			[sent.session, 2, 0],
		]);
		expect(steps.map(({ request }) => request.blocks.map(block => block.lane))).toEqual([
			[0, 1, 2, 3],
			[0, 1, 2],
			[0, 1, 2],
		]);
		for (const { request } of steps) {
			for (const block of request.blocks) {
				expect(block).toEqual({ lane: block.lane, values: valuesOf(block.lane, request.round, 100) });
			}
		}

		// Each block is its lane's gear at the run's seed, with its values kept.
		for (const { request } of blocks) {
			expect(request.raid!.parties[0].players[0].equipment).toEqual(gearOf(100 + laneOf(request)));
			expect(request.simOptions).toMatchObject({ iterations: 100, saveAllValues: true });
			expect(request.simOptions!.precision).toBeUndefined();
		}
		expect(new Set(blocks.map(({ request }) => request.requestId)).size).toBe(blocks.length);

		const stages = progress.map(pm => pm.bulkStage);
		expect(stages.at(-1)).toBe(BulkSimStage.BulkSimStageComplete);
		expect(progress.at(-1)!.finalBulkSimResult).toEqual(result);
		expect(stages.slice(0, -1).every(stage => stage === BulkSimStage.BulkSimStageRace || stage === BulkSimStage.BulkSimStageFinalist)).toBe(true);
		const fractions = progress.slice(0, -1).map(pm => pm.completedIterations / pm.totalIterations);
		expect(fractions.every((fraction, i) => i === 0 || fraction >= fractions[i - 1])).toBe(true);
		// The last report reads what the race kept: the four lanes' round 0, then the three left in rounds 1 and 2, and none
		// of the blocks lane 3 ran ahead of its drop.
		expect(progress.at(-2)).toMatchObject({ completedIterations: 1000, totalIterations: 1000, projectedIterations: 1000, completedSims: 4, totalSims: 4 });
		for (const pm of progress.slice(0, -1)) expect(pm.projectedIterations).toBeGreaterThanOrEqual(pm.totalIterations);
		// The session opened with a count, so no report carries a ± or a target.
		for (const pm of progress) expect(pm).toMatchObject({ precisionError: 0, precisionTarget: 0 });
	});

	it('carries the finalist part’s ± from the last step and the target the session opened with, and none in the race part', async () => {
		const { workerPool, pool } = makePool(3, step => ({ ...threeRounds(step), errorPct: [0, 0.35, 0.18][step.round] }));
		pool.bulkRaceOpen.mockResolvedValueOnce(
			BulkRaceOpenResult.create({ lanes: 4, maxIterations: 300, projectedIterations: 1200n, stage: BulkSimStage.BulkSimStageRace, targetErrorPct: 0.2 }),
		);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const progress: ProgressMetrics[] = [];
		await runConcurrentBulkSim(bulkRequest(3), workerPool, pm => progress.push(pm), newSignals());
		clock.mockRestore();

		const running = progress.slice(0, -1);
		const racing = running.filter(pm => pm.bulkStage === BulkSimStage.BulkSimStageRace);
		const finalist = running.filter(pm => pm.bulkStage === BulkSimStage.BulkSimStageFinalist);
		expect(racing.length).toBeGreaterThan(0);
		expect(finalist.length).toBeGreaterThan(0);
		for (const pm of racing) expect(pm).toMatchObject({ precisionError: 0, precisionTarget: 0 });
		for (const pm of finalist) {
			expect([0.35, 0.18]).toContain(pm.precisionError);
			expect(pm.precisionTarget).toBe(0.2);
		}
		expect(finalist.at(-1)!.precisionError).toBe(0.18);
	});

	it('takes blocks of the next round for the lanes live while a step waits on worker 0', async () => {
		let release!: () => void;
		const firstStep = new Promise<void>(resolve => (release = resolve));
		const { workerPool, blocks, steps } = makePool(2, async step => {
			if (step.round === 0) await firstStep;
			return threeRounds(step);
		});
		const running = runConcurrentBulkSim(bulkRequest(3), workerPool, () => {}, newSignals());
		await vi.waitFor(() => expect(steps).toHaveLength(1));
		// Every block of the three rounds starts while round 0's step waits: no worker waits for it.
		await vi.waitFor(() => expect(blocks).toHaveLength(12));
		release();
		expect((await running).error).toBeUndefined();
		expect(steps[0].blocksStarted).toBeGreaterThanOrEqual(4);
	});

	// Worker 0 serves its messages in the order they arrive, and a block shorter than a progress report runs to its end
	// before the next one, so a step posted behind one of its blocks waits for that block.
	it('keeps the session’s worker off new blocks while a step waits, which holds the others’ run-ahead', async () => {
		const events: Array<{ kind: 'block' | 'stepStart' | 'stepEnd'; worker?: number; round: number }> = [];
		let worker0 = Promise.resolve();
		const onWorker0 = <T>(work: () => Promise<T>) =>
			new Promise<T>(resolve => {
				worker0 = worker0.then(async () => resolve(await work()));
			});
		const blockOf = (request: RaidSimRequest) =>
			new Promise<RaidSimResult>(resolve =>
				setTimeout(
					() =>
						resolve(
							RaidSimResult.create({
								iterationsDone: 100,
								raidMetrics: { dps: { allValues: valuesOf(laneOf(request), roundOf(request), 100) } },
							}),
						),
					2,
				),
			);
		const lastRound = 15;
		const { workerPool, pool } = makePool(8, step =>
			step.round < lastRound ? { stage: BulkSimStage.BulkSimStageFinalist } : { leave: [0, 1, 2], end: true, result: finalResult() },
		);
		pool.bulkRaceOpen.mockResolvedValueOnce(BulkRaceOpenResult.create({ lanes: 3, maxIterations: 5000, projectedIterations: 1600n }));
		pool.raidSimAsync.mockImplementation((request: RaidSimRequest, _onProgress: WorkerProgressCallback, _signals: SimSignals, workerIndex: number) => {
			events.push({ kind: 'block', worker: workerIndex, round: roundOf(request) });
			return workerIndex === 0 ? onWorker0(() => blockOf(request)) : blockOf(request);
		});
		const script = pool.bulkRaceStep.getMockImplementation()!;
		pool.bulkRaceStep.mockImplementation((step: BulkRaceStepRequest, workerIndex: number) => {
			events.push({ kind: 'stepStart', round: step.round });
			return onWorker0(async () => {
				const stepped = await script(step, workerIndex);
				events.push({ kind: 'stepEnd', round: step.round });
				return stepped;
			});
		});

		const result = await runConcurrentBulkSim(bulkRequest(2), workerPool, () => {}, newSignals());
		expect(result.error).toBeUndefined();

		let pending = false;
		let stepped = 0;
		let runAhead = 0;
		for (const event of events) {
			if (event.kind === 'stepStart') pending = true;
			if (event.kind === 'stepEnd') [pending, stepped] = [false, event.round + 1];
			if (event.kind !== 'block') continue;
			expect(pending && event.worker === 0).toBe(false);
			runAhead = Math.max(runAhead, event.round - stepped);
		}
		expect(stepped).toBe(lastRound + 1);
		// Seven workers go on while a step waits at most one block of worker 0: a few rounds of three lanes ahead (5, and 55
		// blocks for the 48 kept; with worker 0 taking blocks while its steps wait, 32 rounds and 144 blocks).
		expect(runAhead).toBeLessThanOrEqual(6);
		expect(events.filter(event => event.kind === 'block').length).toBeLessThanOrEqual(3 * (lastRound + 1) + 12);
	});

	it('draws a seed for a request without one and runs every block and the session on it', async () => {
		const { workerPool, blocks, opened } = makePool(2, threeRounds);
		await runConcurrentBulkSim(bulkRequest(3, 0n), workerPool, () => {}, newSignals());
		const seed = opened[0].request.request!.baseRequest!.simOptions!.randomSeed;
		expect(seed).not.toBe(0n);
		expect(blocks.every(({ request }) => (request.simOptions!.randomSeed - seed) % 100n === 0n)).toBe(true);
	});

	it.each([
		['answers that the session is not open', async () => ({ failed: ErrorOutcome.create({ message: 'Batch session "x" is not open in this worker.' }) })],
		[
			'stops before answering',
			async (): Promise<Partial<BulkRaceStepResult>> => {
				throw new Error('Worker 0 stopped before answering bulkRaceStep-1: the runtime exited.');
			},
		],
	])('ends the run with a plain error and frees the session when worker 0 %s', async (_, script) => {
		const { workerPool, blocks, closed } = makePool(3, script);
		const progress: ProgressMetrics[] = [];
		const result = await runConcurrentBulkSim(bulkRequest(3), workerPool, pm => progress.push(pm), newSignals());

		expect(result.error?.message).toMatch(/not open|stopped before answering/);
		expect(progress.at(-1)!.bulkStage).toBe(BulkSimStage.BulkSimStageError);
		expect(closed).toHaveLength(1);
		await vi.waitFor(() => expect(blocks.every(block => block.aborted || block.request.simOptions!.iterations > 0)).toBe(true));
	});

	it('stops at once on Stop, with every block aborted and the session freed', async () => {
		const { workerPool, blocks, closed } = makePool(3, threeRounds, { hold: true });
		const signals = newSignals();
		const running = runConcurrentBulkSim(bulkRequest(5), workerPool, () => {}, signals);
		await vi.waitFor(() => expect(blocks).toHaveLength(3));
		await signals.abort.trigger();
		const result = await running;

		expect(result.error?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(blocks.every(block => block.aborted)).toBe(true);
		expect(closed).toHaveLength(1);
	});

	it('fails a request the session cannot open, and frees it', async () => {
		const { workerPool, pool, closed } = makePool(2, threeRounds);
		pool.bulkRaceOpen.mockResolvedValueOnce(
			BulkRaceOpenResult.create({ failed: ErrorOutcome.create({ message: 'A Batch session needs the run’s seed.' }) }),
		);
		const result = await runConcurrentBulkSim(bulkRequest(2), workerPool, () => {}, newSignals());
		expect(result.error?.message).toBe('A Batch session needs the run’s seed.');
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
		expect(closed).toHaveLength(1);
	});
});
