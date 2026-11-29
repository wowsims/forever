import {
	ErrorOutcome,
	ErrorOutcomeType,
	PrecisionCheckRequest,
	PrecisionCheckResult,
	PrecisionMetric,
	PresimResolveResult,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
	SimOptions,
	SimPrecision,
} from '@generated/proto/api';
import { Encounter } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import type { WorkerPool } from '../workers/worker_pool';
import { runChunkedSim } from './chunked_sim';

const SEED = 1000n;

// A chunk's result, its metrics keyed by seed: dps avg is the seed, hps avg the seed plus 1, threat avg the seed plus 2.
const chunkResult = (request: RaidSimRequest) => {
	const seed = Number(request.simOptions!.randomSeed);
	const n = request.simOptions!.iterations;
	const metric = (avg: number) => ({ avg, aggregatorData: { n, sumSq: avg * avg * n } });
	return RaidSimResult.create({
		iterationsDone: n,
		raidMetrics: {
			dps: { avg: seed },
			hps: { avg: seed },
			parties: [{ players: [{ dps: metric(seed), hps: metric(seed + 1), threat: metric(seed + 2) }] }],
		},
	});
};

type HeldChunk = { request: RaidSimRequest; workerIndex?: number; signals: SimSignals; ended: boolean; end: (result?: RaidSimResult) => void };

// A pool whose chunks end when the test ends them, and whose check stops once the prefix holds stopAt chunks or the cap.
const makePool = (workers: number, stopAt: number) => {
	const held: HeldChunk[] = [];
	const aborted: string[] = [];
	const pool = {
		getNumWorkers: () => workers,
		resolvePresims: vi.fn(async (request: RaidSimRequest) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, _onProgress: unknown, signals: SimSignals, workerIndex?: number) =>
				new Promise<RaidSimResult>(resolve => {
					// As in the real pool, a chunk's abort subscription ends with the chunk.
					const unsubscribeAbort = signals.abort.onTrigger(async () => {
						aborted.push(request.requestId);
					});
					const chunk: HeldChunk = {
						request,
						workerIndex,
						signals,
						ended: false,
						end: result => {
							chunk.ended = true;
							unsubscribeAbort();
							resolve(result ?? chunkResult(request));
						},
					};
					held.push(chunk);
				}),
		),
		precisionCheck: vi.fn(async ({ prefix, maxIterations }: PrecisionCheckRequest, _workerIndex?: number) => {
			const done = prefix.reduce((total, chunk) => total + chunk.n, 0);
			return PrecisionCheckResult.create({
				stop: prefix.length >= stopAt || done >= maxIterations,
				errorPct: prefix.length / 20,
				projectedIterations: 100 * (stopAt + 2),
			});
		}),
		raidSimResultCombination: vi.fn(async ({ results }: RaidSimResultCombinationRequest) =>
			RaidSimResult.create({ iterationsDone: results.reduce((total, result) => total + result.iterationsDone, 0) }),
		),
	};
	return { pool, workerPool: pool as unknown as WorkerPool, held, aborted };
};

const targetRequest = (iterations: number, metric = PrecisionMetric.PrecisionMetricDps) =>
	RaidSimRequest.create({
		requestId: 'run',
		simOptions: SimOptions.create({
			iterations,
			randomSeed: SEED,
			debug: true,
			debugFirstIteration: true,
			precision: SimPrecision.create({ targetErrorPct: 0.1, metric }),
		}),
	});

// Every pending microtask and the timers due now run.
const settle = () => new Promise(resolve => setTimeout(resolve, 0));

// The pool's next check is held until the returned function returns it.
const holdNextCheck = (pool: ReturnType<typeof makePool>['pool']) => {
	let returnCheck = noop;
	pool.precisionCheck.mockImplementationOnce(() => new Promise(resolve => (returnCheck = () => resolve(PrecisionCheckResult.create()))));
	return () => returnCheck();
};

const seedsOf = (chunks: HeldChunk[]) => chunks.map(({ request }) => request.simOptions!.randomSeed);
const prefixLengths = (pool: ReturnType<typeof makePool>['pool']) => pool.precisionCheck.mock.calls.map(([request]) => request.prefix.length);

describe('runChunkedSim', () => {
	it('keeps every worker busy, each taking its next chunk once its check returns', async () => {
		const { pool, workerPool, held } = makePool(8, 20);
		const returnCheck = holdNextCheck(pool);

		runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(8));
		expect(seedsOf(held)).toEqual([0, 1, 2, 3, 4, 5, 6, 7].map(k => SEED + BigInt(100 * k)));
		expect(held.map(({ workerIndex }) => workerIndex)).toEqual([0, 1, 2, 3, 4, 5, 6, 7]);
		expect(new Set(held.map(({ request }) => request.requestId)).size).toBe(8);
		for (const { request } of held) {
			expect(request.simOptions!.iterations).toBe(100);
			expect(request.simOptions!.precision).toBeUndefined();
		}
		expect(held.map(({ request }) => request.simOptions!.debugFirstIteration)).toEqual([true, false, false, false, false, false, false, false]);

		held[3].end();
		await vi.waitFor(() => expect(held).toHaveLength(9));
		expect(held[8]).toMatchObject({ workerIndex: 3, request: { simOptions: { randomSeed: SEED + 800n } } });
		expect(pool.precisionCheck).not.toHaveBeenCalled();
		held[0].end();
		await vi.waitFor(() => expect(pool.precisionCheck).toHaveBeenCalledTimes(1));
		expect(pool.precisionCheck.mock.calls[0][1]).toBe(0);
		await settle();
		expect(held).toHaveLength(9);

		returnCheck();
		await vi.waitFor(() => expect(held).toHaveLength(10));
		expect(held[9]).toMatchObject({ workerIndex: 0, request: { simOptions: { randomSeed: SEED + 900n } } });
	});

	it("ends one worker's checks before the next worker's begin", async () => {
		const { pool, workerPool, held } = makePool(3, 20);
		const returnCheck = holdNextCheck(pool);

		runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[0].end();
		await vi.waitFor(() => expect(pool.precisionCheck).toHaveBeenCalledTimes(1));
		held[1].end();
		await settle();
		expect(pool.precisionCheck).toHaveBeenCalledTimes(1);
		expect(held).toHaveLength(3);

		returnCheck();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(prefixLengths(pool)).toEqual([1, 2]);
		expect(pool.precisionCheck.mock.calls.map(([, workerIndex]) => workerIndex)).toEqual([0, 0]);
	});

	it('checks the prefix in chunk order', async () => {
		const { pool, workerPool, held } = makePool(3, 20);

		runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end();
		await vi.waitFor(() => expect(held).toHaveLength(4));
		expect(pool.precisionCheck).not.toHaveBeenCalled();
		held[0].end();
		await vi.waitFor(() => expect(pool.precisionCheck).toHaveBeenCalledTimes(2));
		held[2].end();
		await vi.waitFor(() => expect(pool.precisionCheck).toHaveBeenCalledTimes(3));

		expect(prefixLengths(pool)).toEqual([1, 2, 3]);
		const last = pool.precisionCheck.mock.calls[2][0];
		expect(last.prefix.map(chunk => chunk.avg)).toEqual([1000, 1100, 1200]);
		expect(last.prefix[0]).toMatchObject({ n: 100, sumSq: 1000 * 1000 * 100 });
		expect(last).toMatchObject({ targetErrorPct: 0.1, maxIterations: 10_000 });
	});

	it('reads the metric the precision names', async () => {
		for (const [metric, avg] of [
			[PrecisionMetric.PrecisionMetricHps, 1001],
			[PrecisionMetric.PrecisionMetricTps, 1002],
		]) {
			const { pool, workerPool, held } = makePool(1, 1);
			const run = runChunkedSim(targetRequest(10_000, metric), workerPool, noop, newSignals());
			await vi.waitFor(() => expect(held).toHaveLength(1));
			held[0].end();
			await run;
			expect(pool.precisionCheck.mock.calls[0][0].prefix[0].avg).toBe(avg);
		}
	});

	it('stops and combines only the prefix', async () => {
		const { pool, workerPool, held } = makePool(8, 6);
		const onProgress = vi.fn();

		const run = runChunkedSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(8));
		for (const k of [5, 4, 3, 2, 1, 0, 6]) held[k].end();
		const result = await run;

		expect(prefixLengths(pool)).toEqual([1, 2, 3, 4, 5, 6]);
		expect(pool.raidSimResultCombination).toHaveBeenCalledTimes(1);
		const { results, debug } = pool.raidSimResultCombination.mock.calls[0][0];
		expect(results.map(chunk => chunk.raidMetrics!.dps!.avg)).toEqual([1000, 1100, 1200, 1300, 1400, 1500]);
		expect(debug).toBe(true);
		expect(result).toMatchObject({ iterationsDone: 600, errorPct: 0.3 });
		expect(onProgress.mock.calls.at(-1)![0].finalRaidResult).toEqual(result);
	});

	it('runs the last chunk to the cap and no chunk past it', async () => {
		const { pool, workerPool, held } = makePool(8, 20);

		const run = runChunkedSim(targetRequest(250), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held.forEach(chunk => chunk.end());
		const result = await run;

		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([100, 100, 50]);
		expect(pool.raidSimAsync).toHaveBeenCalledTimes(3);
		expect(result.iterationsDone).toBe(250);
	});

	it('reports the projected total as progress', async () => {
		const { workerPool, held } = makePool(4, 20);
		const onProgress = vi.fn();

		runChunkedSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[1].end();
		held[0].end();
		await vi.waitFor(() => expect(onProgress).toHaveBeenCalled());

		expect(onProgress.mock.calls[0][0]).toMatchObject({ totalIterations: 2200, completedIterations: 200 });
	});

	it('only moves the progress forward when the projection rises', async () => {
		const { pool, workerPool, held } = makePool(1, 20);
		for (const projectedIterations of [1000, 400, 6000, 500])
			pool.precisionCheck.mockResolvedValueOnce(PrecisionCheckResult.create({ projectedIterations }));
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		runChunkedSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		for (let k = 0; k < 4; k++) {
			await vi.waitFor(() => expect(held).toHaveLength(k + 1));
			held[k].end();
			await vi.waitFor(() => expect(onProgress).toHaveBeenCalledTimes(k + 1));
		}
		clock.mockRestore();

		const shown = onProgress.mock.calls.map(([{ completedIterations, totalIterations }]) => [completedIterations, totalIterations]);
		expect(shown).toEqual([
			[100, 1000],
			[200, 400],
			[300, 600],
			[400, 500],
		]);
	});

	it('runs the chunks on the request with its presims resolved', async () => {
		const { pool, workerPool, held } = makePool(2, 20);
		pool.resolvePresims.mockImplementation(async request => {
			const resolved = RaidSimRequest.clone(request);
			resolved.encounter = Encounter.create({ duration: 77 });
			return PresimResolveResult.create({ request: resolved });
		});

		runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));

		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);
		expect(pool.resolvePresims.mock.calls[0][0].simOptions!.precision).toBeUndefined();
		expect(held.map(({ request }) => request.encounter?.duration)).toEqual([77, 77]);
	});

	it('returns the presim error and runs no chunk', async () => {
		const { pool, workerPool } = makePool(2, 20);
		const failure = ErrorOutcome.create({ message: 'presim failed' });
		pool.resolvePresims.mockResolvedValue(PresimResolveResult.create({ error: failure }));

		const result = await runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());

		expect(result.error).toEqual(failure);
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
	});

	it('ends with an error when resolving the presims returns no request', async () => {
		const { pool, workerPool } = makePool(2, 20);
		pool.resolvePresims.mockResolvedValue(PresimResolveResult.create());

		const result = await runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());

		expect(result.error?.message).toBe('Resolving the presims returned no request.');
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
	});

	it('ends with an error when the progress callback throws', async () => {
		const { workerPool, held, aborted } = makePool(2, 20);
		const onProgress = vi.fn(() => {
			throw new Error('progress failed');
		});

		const run = runChunkedSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));
		held[0].end();
		const result = await run;

		expect(result.error?.message).toBe('progress failed');
		expect(aborted).toEqual([held[1].request.requestId]);
	});

	it('fixes a seed when the request has none', async () => {
		const { workerPool, held } = makePool(2, 20);
		const request = targetRequest(10_000);
		request.simOptions!.randomSeed = 0n;

		runChunkedSim(request, workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));

		const [first, second] = seedsOf(held);
		expect(first).not.toBe(0n);
		expect(second).toBe(first + 100n);
	});

	it('aborts the chunks in flight on stop', async () => {
		const { workerPool, held, aborted } = makePool(4, 2);

		const run = runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[2].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[0].end();
		held[1].end();
		await run;

		const running = held.filter(chunk => !chunk.ended).map(({ request }) => request.requestId);
		expect(running).toHaveLength(2);
		expect(aborted.sort()).toEqual(running.sort());
	});

	it('aborts the chunks in flight on abort', async () => {
		const { pool, workerPool, held, aborted } = makePool(4, 20);
		const signals = newSignals();

		const run = runChunkedSim(targetRequest(10_000), workerPool, noop, signals);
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

	it('returns the first chunk error', async () => {
		const { pool, workerPool, held } = makePool(3, 20);
		const failure = ErrorOutcome.create({ message: 'chunk failed' });

		const run = runChunkedSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end(RaidSimResult.create({ error: failure }));
		held[2].end(RaidSimResult.create({ error: ErrorOutcome.create({ message: 'later chunk failed' }) }));
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(pool.precisionCheck).not.toHaveBeenCalled();
		held[0].end();
		const result = await run;

		expect(result.error).toEqual(failure);
		expect(prefixLengths(pool)).toEqual([1]);
		expect(pool.raidSimResultCombination).not.toHaveBeenCalled();
	});
});
