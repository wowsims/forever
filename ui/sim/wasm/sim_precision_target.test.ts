import {
	ErrorOutcome,
	ErrorOutcomeType,
	PrecisionMetric,
	PresimResolveResult,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
	RoundState,
	RoundStepRequest,
	RoundStepResult,
	SimOptions,
	SimPrecision,
} from '@generated/proto/api';
import { Encounter } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import type { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { projectAhead, runPrecisionTargetSim } from './sim_precision_target';

const SEED = 1000n;

// A block's result, its metrics keyed by seed: dps avg is the seed, hps avg the seed plus 1, threat avg the seed plus 2.
// The raid's DPS and HPS are the seed in every iteration.
const blockResult = (request: RaidSimRequest) => {
	const seed = Number(request.simOptions!.randomSeed);
	const n = request.simOptions!.iterations;
	const metric = (avg: number) => ({ avg, aggregatorData: { n, sumSq: avg * avg * n } });
	return RaidSimResult.create({
		iterationsDone: n,
		raidMetrics: {
			dps: metric(seed),
			hps: metric(seed),
			parties: [{ players: [{ name: 'player', actions: [{}], dps: metric(seed), hps: metric(seed + 1), threat: metric(seed + 2) }] }],
		},
	});
};

type HeldBlock = {
	request: RaidSimRequest;
	workerIndex?: number;
	signals: SimSignals;
	ended: boolean;
	end: (result?: RaidSimResult) => void;
	/** Reports the block's finished iterations and its averages over them, as its sim's progress message does. */
	report: (completedIterations: number, dps?: number, hps?: number, dpsSumSq?: number) => void;
};

// A pool whose blocks end when the test ends them, and whose step ends the run once stopAt rounds or the cap are in. A
// round with a block's error fails, as RoundStep does.
const makePool = (workers: number, stopAt: number) => {
	const held: HeldBlock[] = [];
	const aborted: string[] = [];
	const pool = {
		getNumWorkers: () => workers,
		resolvePresims: vi.fn(async (request: RaidSimRequest) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, onProgress: WorkerProgressCallback, signals: SimSignals, workerIndex?: number) =>
				new Promise<RaidSimResult>(resolve => {
					// As in the real pool, a block's abort subscription ends with the block.
					const unsubscribeAbort = signals.abort.onTrigger(async () => {
						aborted.push(request.requestId);
					});
					const block: HeldBlock = {
						request,
						workerIndex,
						signals,
						ended: false,
						report: (completedIterations, dps = 0, hps = 0, dpsSumSq = 0) =>
							onProgress(ProgressMetrics.create({ totalIterations: request.simOptions!.iterations, completedIterations, dps, hps, dpsSumSq })),
						end: result => {
							block.ended = true;
							unsubscribeAbort();
							resolve(result ?? blockResult(request));
						},
					};
					held.push(block);
				}),
		),
		roundStep: vi.fn(async ({ rule, round, blocks }: RoundStepRequest, _workerIndex?: number) => {
			const failed = blocks.find(block => block.error)?.error;
			if (failed) return RoundStepResult.create({ failed });
			return RoundStepResult.create({
				state: RoundState.create({ rounds: round + 1 }),
				end: round + 1 >= stopAt || (round + 1) * 100 >= rule!.maxIterations,
				error: (round + 1) / 20,
				projectedIterations: BigInt(100 * (stopAt + 2)),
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

// A tank whose healing model has no rate of its own, which the presim works out.
const presimRequest = (iterations: number) =>
	RaidSimRequest.create({ ...targetRequest(iterations), raid: { parties: [{ players: [{ healingModel: { hps: 0, cadenceSeconds: 2 } }] }] } });

// Every pending microtask and the timers due now run.
const settle = () => new Promise(resolve => setTimeout(resolve, 0));

// The pool's next step is held until the returned function returns it.
const holdNextStep = (pool: ReturnType<typeof makePool>['pool']) => {
	let returnStep = noop;
	pool.roundStep.mockImplementationOnce(
		({ round }) => new Promise(resolve => (returnStep = () => resolve(RoundStepResult.create({ state: RoundState.create({ rounds: round + 1 }) })))),
	);
	return () => returnStep();
};

const seedsOf = (blocks: HeldBlock[]) => blocks.map(({ request }) => request.simOptions!.randomSeed);
const steppedRounds = (pool: ReturnType<typeof makePool>['pool']) => pool.roundStep.mock.calls.map(([request]) => request.round);

describe('runPrecisionTargetSim', () => {
	it('hands a target that cannot run whole to one worker, with its precision, and runs no block or presim of its own', async () => {
		for (const targetErrorPct of [0, -0.5, NaN]) {
			const { pool, workerPool, held } = makePool(8, 20);
			const request = presimRequest(10_000);
			request.simOptions!.precision!.targetErrorPct = targetErrorPct;
			const refused = RaidSimResult.create({ error: ErrorOutcome.create({ message: 'refused' }) });

			const run = runPrecisionTargetSim(request, workerPool, noop, newSignals());
			await vi.waitFor(() => expect(held).toHaveLength(1));
			held[0].end(refused);

			expect(await run).toBe(refused);
			expect(held[0].request).toBe(request);
			expect(held[0].workerIndex).toBeUndefined();
			expect(pool.resolvePresims).not.toHaveBeenCalled();
			expect(pool.roundStep).not.toHaveBeenCalled();
		}
	});

	it('keeps every worker busy, each taking its next block once its step returns', async () => {
		const { pool, workerPool, held } = makePool(8, 20);
		const returnStep = holdNextStep(pool);

		runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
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
		expect(pool.roundStep).not.toHaveBeenCalled();
		held[0].end();
		await vi.waitFor(() => expect(pool.roundStep).toHaveBeenCalledTimes(1));
		expect(pool.roundStep.mock.calls[0][1]).toBe(0);
		await settle();
		expect(held).toHaveLength(9);

		returnStep();
		await vi.waitFor(() => expect(held).toHaveLength(10));
		expect(held[9]).toMatchObject({ workerIndex: 0, request: { simOptions: { randomSeed: SEED + 900n } } });
	});

	it("ends one worker's steps before the next worker's begin, each round on the worker whose block completed it", async () => {
		const { pool, workerPool, held } = makePool(3, 20);
		const returnStep = holdNextStep(pool);

		runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[0].end();
		await vi.waitFor(() => expect(pool.roundStep).toHaveBeenCalledTimes(1));
		held[1].end();
		await settle();
		expect(pool.roundStep).toHaveBeenCalledTimes(1);
		expect(held).toHaveLength(3);

		returnStep();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(steppedRounds(pool)).toEqual([0, 1]);
		expect(pool.roundStep.mock.calls.map(([, workerIndex]) => workerIndex)).toEqual([0, 1]);
	});

	it('steps the rounds in block order, each with the last state and the metrics the rule reads', async () => {
		const { pool, workerPool, held } = makePool(3, 20);

		runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end();
		await vi.waitFor(() => expect(held).toHaveLength(4));
		expect(pool.roundStep).not.toHaveBeenCalled();
		held[0].end();
		await vi.waitFor(() => expect(pool.roundStep).toHaveBeenCalledTimes(2));
		held[2].end();
		await vi.waitFor(() => expect(pool.roundStep).toHaveBeenCalledTimes(3));

		expect(steppedRounds(pool)).toEqual([0, 1, 2]);
		expect(pool.roundStep.mock.calls.map(([request]) => request.state?.rounds)).toEqual([undefined, 1, 2]);
		const last = pool.roundStep.mock.calls[2][0];
		expect(last).toMatchObject({ live: [0], rule: { maxIterations: 10_000, sim: { targetErrorPct: 0.1 } } });
		const { player } = last.blocks[0];
		expect(last.blocks[0].lane).toBe(0);
		expect(player).toMatchObject({ dps: { avg: 1200, aggregatorData: { n: 100, sumSq: 1200 * 1200 * 100 } }, hps: { avg: 1201 }, threat: { avg: 1202 } });
		expect(player).toMatchObject({ name: '', actions: [] });
	});

	it('caps the rule at Max thousand iterations for a request with a Max and no count', async () => {
		const { pool, workerPool, held } = makePool(2, 1);
		const request = targetRequest(0);
		request.simOptions!.precision!.maxIterationMultiplier = 5;

		const run = runPrecisionTargetSim(request, workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));
		held.forEach(block => block.end());
		await run;

		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([100, 100]);
		expect(pool.roundStep.mock.calls[0][0].rule!.maxIterations).toBe(5000);
	});

	it('sends the metric the precision names with the rule', async () => {
		const { pool, workerPool, held } = makePool(1, 1);
		const run = runPrecisionTargetSim(targetRequest(10_000, PrecisionMetric.PrecisionMetricHps), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(1));
		held[0].end();
		await run;
		expect(pool.roundStep.mock.calls[0][0].rule!.sim).toMatchObject({ metric: PrecisionMetric.PrecisionMetricHps, targetErrorPct: 0.1 });
	});

	it('stops and combines only the stepped rounds, and ends its progress on their count', async () => {
		const { pool, workerPool, held } = makePool(8, 6);
		const onProgress = vi.fn();

		const run = runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(8));
		held[6].report(100);
		held[7].report(100);
		for (const k of [5, 4, 3, 2, 1, 0, 6]) held[k].end();
		const result = await run;

		expect(steppedRounds(pool)).toEqual([0, 1, 2, 3, 4, 5]);
		expect(pool.raidSimResultCombination).toHaveBeenCalledTimes(1);
		const { results, debug } = pool.raidSimResultCombination.mock.calls[0][0];
		expect(results.map(block => block.raidMetrics!.dps!.avg)).toEqual([1000, 1100, 1200, 1300, 1400, 1500]);
		expect(debug).toBe(true);
		expect(result).toMatchObject({ iterationsDone: 600, errorPct: 0.3 });
		expect(onProgress.mock.calls.at(-2)![0]).toMatchObject({ completedIterations: 600, totalIterations: 600, precisionError: 0.3, precisionTarget: 0.1 });
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({ finalRaidResult: result, precisionError: 0.3, precisionTarget: 0.1 });
	});

	it('runs the last block to the cap and no block past it', async () => {
		const { pool, workerPool, held } = makePool(8, 20);

		const run = runPrecisionTargetSim(targetRequest(250), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held.forEach(block => block.end());
		const result = await run;

		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([100, 100, 50]);
		expect(pool.raidSimAsync).toHaveBeenCalledTimes(3);
		expect(result.iterationsDone).toBe(250);
	});

	it('reports the count against the cap with the target alone until block 0 is stepped, then the last round’s ±, and throughout the average of every block counted', async () => {
		const { pool, workerPool, held } = makePool(4, 20);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[2].report(40, 900, 90);
		expect(onProgress.mock.calls.at(-1)![0]).toEqual(
			ProgressMetrics.create({ completedIterations: 40, totalIterations: 10_000, totalSims: 1, dps: 900, hps: 90, precisionTarget: 0.1 }),
		);
		held[1].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		await settle();
		// Block 1's 100 at its result's 1100 and block 2's 40 as it reported them.
		const beforeFirstStep: ProgressMetrics = onProgress.mock.calls.at(-1)![0];
		expect(beforeFirstStep).toMatchObject({ completedIterations: 140, totalIterations: 10_000, precisionError: 0 });
		expect(beforeFirstStep.dps).toBeCloseTo((100 * 1100 + 40 * 900) / 140);
		expect(beforeFirstStep.hps).toBeCloseTo((100 * 1100 + 40 * 90) / 140);
		const beforeStep = onProgress.mock.calls.length;
		held[0].end();
		await vi.waitFor(() => expect(pool.roundStep).toHaveBeenCalledTimes(2));
		await vi.waitFor(() => expect(onProgress).toHaveBeenCalledTimes(beforeStep + 1));
		clock.mockRestore();

		// The pool's rule projects 2200; block 2's 40 counts as it ran, at the averages it reported.
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({
			completedIterations: 240,
			totalIterations: 2200,
			completedSims: 0,
			totalSims: 1,
			dps: (100 * 1000 + 100 * 1100 + 40 * 900) / 240,
			hps: (100 * 1000 + 100 * 1100 + 40 * 90) / 240,
			precisionError: 0.1,
			precisionTarget: 0.1,
		});
	});

	it('forecasts its total from the spread the running blocks report, before block 0 is stepped, and says so', async () => {
		const { workerPool, held } = makePool(4, 20);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		// 80 iterations at a mean of 1000 and a spread of 10: three such blocks pass the ahead floor of 200.
		const sumSq = 80 * (10 * 10 + 1000 * 1000);
		held[1].report(80, 1000, 0, sumSq);
		held[2].report(80, 1000, 0, sumSq);
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({ completedIterations: 160, totalIterations: 10_000, projectedIterations: 0 });
		held[3].report(80, 1000, 0, sumSq);
		clock.mockRestore();

		// ±0.127 % over 240 iterations against 0.1 % asks for 400, which the floor of 1,000 holds.
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({
			completedIterations: 240,
			totalIterations: 1000,
			projectedIterations: 1000,
			precisionError: 0,
			dps: 1000,
		});
	});

	// The runner holds any fraction it has shown, so one shown against the floor while 16 blocks report would hold.
	it('shows the first step against what the rule projects, however much the running blocks reported against the cap before it', async () => {
		const { workerPool, held } = makePool(16, 37);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(16));
		for (const block of held.slice(1)) block.report(90);
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({ completedIterations: 1350, totalIterations: 10_000 });
		const beforeStep = onProgress.mock.calls.length;
		held[0].end();
		await vi.waitFor(() => expect(onProgress).toHaveBeenCalledTimes(beforeStep + 1));
		clock.mockRestore();

		// Block 0's 100 and the 15 running blocks' 90 each, of the 3900 the pool's rule projects.
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({ completedIterations: 1450, totalIterations: 3900 });
	});

	it('only moves the progress forward when the projection rises', async () => {
		const { pool, workerPool, held } = makePool(1, 20);
		for (const projectedIterations of [1000n, 400n, 6000n, 500n])
			pool.roundStep.mockImplementationOnce(async ({ round }) =>
				RoundStepResult.create({ state: RoundState.create({ rounds: round + 1 }), projectedIterations }),
			);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const onProgress = vi.fn();

		runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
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

	it('runs the blocks on the request with its presims resolved', async () => {
		const { pool, workerPool, held } = makePool(2, 20);
		pool.resolvePresims.mockImplementation(async request => {
			const resolved = RaidSimRequest.clone(request);
			resolved.encounter = Encounter.create({ duration: 77 });
			return PresimResolveResult.create({ request: resolved });
		});

		runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));

		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);
		expect(pool.resolvePresims.mock.calls[0][0].simOptions!.precision).toBeUndefined();
		expect(held.map(({ request }) => request.encounter?.duration)).toEqual([77, 77]);
	});

	it('announces the presim while the worker resolves it, as the native run does, and nothing for a request with none', async () => {
		const { pool, workerPool, held } = makePool(2, 20);
		let answer!: () => void;
		pool.resolvePresims.mockImplementationOnce(
			request => new Promise(resolve => (answer = () => resolve(PresimResolveResult.create({ request, hasPresim: true })))),
		);
		const onProgress = vi.fn();

		runPrecisionTargetSim(presimRequest(10_000), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(pool.resolvePresims).toHaveBeenCalledTimes(1));
		expect(onProgress.mock.calls.map(([pm]) => pm)).toEqual([ProgressMetrics.create({ totalIterations: 1000, presimRunning: true })]);
		answer();
		await vi.waitFor(() => expect(held).toHaveLength(2));
		expect(onProgress.mock.calls.map(([pm]) => pm.presimRunning)).toEqual([true, false]);

		const plain = makePool(2, 20);
		const plainProgress = vi.fn();
		runPrecisionTargetSim(targetRequest(10_000), plain.workerPool, plainProgress, newSignals());
		await vi.waitFor(() => expect(plain.held).toHaveLength(2));
		expect(plainProgress).not.toHaveBeenCalled();
	});

	it('returns the presim error and runs no block', async () => {
		const { pool, workerPool } = makePool(2, 20);
		const failure = ErrorOutcome.create({ message: 'presim failed' });
		pool.resolvePresims.mockResolvedValue(PresimResolveResult.create({ error: failure }));
		const onProgress = vi.fn();

		const result = await runPrecisionTargetSim(presimRequest(10_000), workerPool, onProgress, newSignals());

		expect(result.error).toEqual(failure);
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
		// As natively, a presim that fails is never announced done: the error's message follows the announcement.
		expect(onProgress.mock.calls.map(([pm]) => [pm.presimRunning, pm.finalRaidResult?.error])).toEqual([
			[true, undefined],
			[false, failure],
		]);
	});

	it('ends with an error when resolving the presims returns no request', async () => {
		const { pool, workerPool } = makePool(2, 20);
		pool.resolvePresims.mockResolvedValue(PresimResolveResult.create());

		const result = await runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());

		expect(result.error?.message).toBe('Resolving the presims returned no request.');
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
	});

	it('ends with an error when the progress callback throws', async () => {
		const { workerPool, held, aborted } = makePool(2, 20);
		const onProgress = vi.fn(() => {
			throw new Error('progress failed');
		});

		const run = runPrecisionTargetSim(targetRequest(10_000), workerPool, onProgress, newSignals());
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

		runPrecisionTargetSim(request, workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));

		const [first, second] = seedsOf(held);
		expect(first).not.toBe(0n);
		expect(second).toBe(first + 100n);
	});

	it('aborts the blocks in flight on stop', async () => {
		const { workerPool, held, aborted } = makePool(4, 2);

		const run = runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[2].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[0].end();
		held[1].end();
		await run;

		// Worker 0 takes round 5 once its step of round 0 returns, before worker 1's block of round 1 stops the run.
		const running = held.filter(block => !block.ended).map(({ request }) => request.requestId);
		expect(running).toHaveLength(3);
		expect(aborted.sort()).toEqual(running.sort());
	});

	it('aborts the blocks in flight on abort', async () => {
		const { pool, workerPool, held, aborted } = makePool(4, 20);
		const signals = newSignals();

		const run = runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, signals);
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

	it('returns the first block error once its round is stepped', async () => {
		const { pool, workerPool, held } = makePool(3, 20);
		const failure = ErrorOutcome.create({ message: 'block failed' });

		const run = runPrecisionTargetSim(targetRequest(10_000), workerPool, noop, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end(RaidSimResult.create({ error: failure }));
		held[2].end(RaidSimResult.create({ error: ErrorOutcome.create({ message: 'later block failed' }) }));
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(pool.roundStep).not.toHaveBeenCalled();
		held[0].end();
		const result = await run;

		expect(result.error).toEqual(failure);
		expect(steppedRounds(pool)).toEqual([0, 1]);
		expect(pool.roundStep.mock.calls[1][0].blocks[0]).toMatchObject({ lane: 0, error: failure });
		expect(pool.raidSimResultCombination).not.toHaveBeenCalled();
	});
});

// The cases of TestSingleProjectsAheadFromTheSumsOfTheBlocks in sim/core/rounds/single_test.go.
describe('projectAhead', () => {
	const NONE = { n: 0, sum: 0, sumSq: 0 };
	// n iterations at a mean of 1000 and the given spread.
	const spread = (n: number, stdev: number) => ({ n, sum: n * 1000, sumSq: n * (stdev * stdev + 1000 * 1000) });
	const precision = (metric: PrecisionMetric) => SimPrecision.create({ targetErrorPct: 0.2, metric });

	it.each([
		['the projection in whole blocks', PrecisionMetric.PrecisionMetricDps, 100_000, spread(400, 100), NONE, 9700],
		['held at the cap', PrecisionMetric.PrecisionMetricDps, 5000, spread(400, 100), NONE, 5000],
		['held at the floor', PrecisionMetric.PrecisionMetricDps, 100_000, spread(400, 1), NONE, 1000],
		['none under the ahead floor', PrecisionMetric.PrecisionMetricDps, 100_000, spread(199, 100), NONE, 0],
		['none with no spread', PrecisionMetric.PrecisionMetricDps, 100_000, spread(400, 0), NONE, 0],
		['the healing sums for HPS', PrecisionMetric.PrecisionMetricHps, 100_000, spread(400, 1), spread(400, 100), 9700],
		['none for a metric not reported', PrecisionMetric.PrecisionMetricTps, 100_000, spread(400, 100), spread(400, 100), 0],
	])('%s', (_name, metric, maxIterations, dps, hps, want) => {
		expect(projectAhead(precision(metric), maxIterations, dps, hps)).toBe(want);
	});
});
