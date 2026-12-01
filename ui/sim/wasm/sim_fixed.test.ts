import {
	ErrorOutcome,
	ErrorOutcomeType,
	PresimResolveResult,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
	SimOptions,
} from '@generated/proto/api';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import type { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { runFixedSim } from './sim_fixed';

const SEED = 1000n;

// A block's result: the raid's DPS and HPS are its seed in every iteration.
const blockResult = (request: RaidSimRequest) => {
	const seed = Number(request.simOptions!.randomSeed);
	const n = request.simOptions!.iterations;
	const metric = { avg: seed, aggregatorData: { n, sumSq: seed * seed * n } };
	return RaidSimResult.create({ iterationsDone: n, raidMetrics: { dps: metric, hps: metric, parties: [{ players: [{ dps: metric }] }] } });
};

type HeldBlock = {
	request: RaidSimRequest;
	ended: boolean;
	end: (result?: RaidSimResult) => void;
	/** Reports the block's finished iterations and its averages over them, as its sim's progress message does. */
	report: (completedIterations: number, dps?: number, hps?: number) => void;
};

// A pool whose blocks end when the test ends them, or after `endAfter` milliseconds when it gives one.
const makePool = (workers: number, endAfter?: (request: RaidSimRequest) => number) => {
	const held: HeldBlock[] = [];
	const aborted: string[] = [];
	const pool = {
		getNumWorkers: () => workers,
		resolvePresims: vi.fn(async (request: RaidSimRequest, _workerIndex?: number) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, onProgress: WorkerProgressCallback, signals: SimSignals, _workerIndex?: number) =>
				new Promise<RaidSimResult>(resolve => {
					const unsubscribeAbort = signals.abort.onTrigger(async () => {
						aborted.push(request.requestId);
					});
					const block: HeldBlock = {
						request,
						ended: false,
						report: (completedIterations, dps = 0, hps = 0) => onProgress(ProgressMetrics.create({ completedIterations, dps, hps })),
						end: result => {
							block.ended = true;
							unsubscribeAbort();
							resolve(result ?? blockResult(request));
						},
					};
					held.push(block);
					if (endAfter) setTimeout(() => block.end(), endAfter(request));
				}),
		),
		roundStep: vi.fn(),
		raidSimResultCombination: vi.fn(async ({ results }: RaidSimResultCombinationRequest) =>
			RaidSimResult.create({ iterationsDone: results.reduce((total, result) => total + result.iterationsDone, 0) }),
		),
	};
	return { pool, workerPool: pool as unknown as WorkerPool, held, aborted };
};

const countRequest = (iterations: number) =>
	RaidSimRequest.create({ requestId: 'run', simOptions: SimOptions.create({ iterations, randomSeed: SEED, debug: true, debugFirstIteration: true }) });

const seedsOf = (requests: RaidSimRequest[]) => requests.map(request => request.simOptions!.randomSeed);
const combinedSeeds = (pool: ReturnType<typeof makePool>['pool']) =>
	pool.raidSimResultCombination.mock.calls[0][0].results.map(block => block.raidMetrics!.dps!.avg);

describe('runFixedSim', () => {
	it('issues blocks of 100 at the seed plus 100 per block, the last one shorter, and none past the count', async () => {
		const { pool, workerPool, held } = makePool(8);

		const run = runFixedSim(countRequest(250), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held.forEach(block => block.end());
		const result = await run;

		expect(seedsOf(held.map(({ request }) => request))).toEqual([SEED, SEED + 100n, SEED + 200n]);
		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([100, 100, 50]);
		expect(held.map(({ request }) => request.simOptions!.precision)).toEqual([undefined, undefined, undefined]);
		expect(pool.raidSimAsync).toHaveBeenCalledTimes(3);
		expect(result.iterationsDone).toBe(250);
	});

	it('ends at the count and combines every block once, in round order, with no round step', async () => {
		const { pool, workerPool, held } = makePool(3);

		const run = runFixedSim(countRequest(500), workerPool, noop, newSignals());
		for (const k of [2, 1, 0, 4, 3]) {
			await vi.waitFor(() => expect(held.length).toBeGreaterThan(k));
			held[k].end();
		}
		const result = await run;

		expect(pool.raidSimResultCombination).toHaveBeenCalledTimes(1);
		expect(combinedSeeds(pool)).toEqual([1000, 1100, 1200, 1300, 1400]);
		expect(pool.raidSimResultCombination.mock.calls[0][0].debug).toBe(true);
		expect(result.iterationsDone).toBe(500);
		expect(pool.roundStep).not.toHaveBeenCalled();
	});

	it('runs the same blocks and combines them in the same order on any worker count', async () => {
		const runOn = async (workers: number) => {
			// Later blocks end first, so the order they finish in differs with the worker count.
			const { pool, workerPool } = makePool(workers, request => 20 - Number(request.simOptions!.randomSeed - SEED) / 100);
			await runFixedSim(countRequest(1150), workerPool, noop, newSignals());
			return { blocks: seedsOf(pool.raidSimAsync.mock.calls.map(([request]) => request)).sort(), combined: combinedSeeds(pool) };
		};

		const one = await runOn(1);
		expect(one.combined).toEqual(Array.from({ length: 12 }, (_, k) => 1000 + 100 * k));
		expect(await runOn(3)).toEqual(one);
		expect(await runOn(8)).toEqual(one);
	});

	it('reports from the first block report on against the count, never falling, with the average of every block counted', async () => {
		const { workerPool, held } = makePool(3);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		const run = runFixedSim(countRequest(500), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		expect(onProgress).not.toHaveBeenCalled();
		held[2].report(40, 900, 90);
		expect(onProgress.mock.calls[0][0]).toEqual(ProgressMetrics.create({ completedIterations: 40, totalIterations: 500, totalSims: 1, dps: 900, hps: 90 }));
		held[1].end();
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[2].end();
		held[3].end();
		held[4].end();
		const result = await run;
		clock.mockRestore();

		const reports: ProgressMetrics[] = onProgress.mock.calls.map(([pm]) => pm);
		const running = reports.slice(0, -1);
		for (const [i, { completedIterations, totalIterations, precisionTarget }] of running.entries()) {
			expect(totalIterations).toBe(500);
			expect(precisionTarget).toBe(0);
			if (i) expect(completedIterations).toBeGreaterThanOrEqual(running[i - 1].completedIterations);
		}
		expect(running.at(-1)).toMatchObject({ completedIterations: 500, totalIterations: 500, dps: 1200, hps: 1200 });
		expect(reports.at(-1)).toMatchObject({ completedIterations: 500, totalIterations: 500, dps: 1200, finalRaidResult: result });
		expect(result.errorPct).toBe(0);
	});

	it('aborts the blocks in flight on stop, and combines nothing', async () => {
		const { pool, workerPool, held, aborted } = makePool(4);
		const signals = newSignals();

		const run = runFixedSim(countRequest(1000), workerPool, noop, signals);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		await signals.abort.trigger();
		const result = await run;

		expect(result.error?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(aborted.sort()).toEqual(
			held
				.slice(1)
				.map(({ request }) => request.requestId)
				.sort(),
		);
		expect(pool.raidSimResultCombination).not.toHaveBeenCalled();
	});

	it('fails with the first block error once the rounds before it are in, and aborts the blocks in flight', async () => {
		const { pool, workerPool, held, aborted } = makePool(3);
		const failure = ErrorOutcome.create({ message: 'block failed' });
		const onProgress = vi.fn();
		vi.spyOn(console, 'error').mockImplementation(() => {});

		const run = runFixedSim(countRequest(1000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end(RaidSimResult.create({ error: failure }));
		held[2].end(RaidSimResult.create({ error: ErrorOutcome.create({ message: 'later block failed' }) }));
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[0].end();
		const result = await run;
		vi.mocked(console.error).mockRestore();

		expect(result.error).toEqual(failure);
		expect(onProgress.mock.calls.at(-1)![0].finalRaidResult.error).toEqual(failure);
		expect(aborted.sort()).toEqual(
			held
				.filter(block => !block.ended)
				.map(({ request }) => request.requestId)
				.sort(),
		);
		expect(pool.raidSimResultCombination).not.toHaveBeenCalled();
	});

	it('resolves the presim once and announces it against the count, and announces none for a model already presimmed', async () => {
		const { pool, workerPool, held } = makePool(2);
		let answer!: () => void;
		pool.resolvePresims.mockImplementationOnce(
			request => new Promise(resolve => (answer = () => resolve(PresimResolveResult.create({ request, hasPresim: true })))),
		);
		const onProgress = vi.fn();
		const withModel = (presimmed: boolean) =>
			RaidSimRequest.create({ ...countRequest(500), raid: { parties: [{ players: [{ healingModel: { hps: 0, cadenceSeconds: 2, presimmed } }] }] } });

		runFixedSim(withModel(false), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(pool.resolvePresims).toHaveBeenCalledTimes(1));
		expect(onProgress.mock.calls.map(([pm]) => pm)).toEqual([ProgressMetrics.create({ totalIterations: 500, presimRunning: true })]);
		answer();
		await vi.waitFor(() => expect(held).toHaveLength(2));
		expect(onProgress.mock.calls.map(([pm]) => pm)).toEqual([
			ProgressMetrics.create({ totalIterations: 500, presimRunning: true }),
			ProgressMetrics.create({ totalIterations: 500, presimRunning: false }),
		]);
		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);

		const presimmed = makePool(2);
		const presimmedProgress = vi.fn();
		runFixedSim(withModel(true), presimmed.workerPool, presimmedProgress, newSignals());
		await vi.waitFor(() => expect(presimmed.held).toHaveLength(2));
		expect(presimmedProgress).not.toHaveBeenCalled();
	});
});
