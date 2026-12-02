import {
	ErrorOutcome,
	ErrorOutcomeType,
	PresimResolveResult,
	ProgressMetrics,
	Raid,
	RaidSimRequest,
	RaidSimResult,
	SimOptions,
	SimPrecision,
} from '@generated/proto/api';
import { Encounter } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import type { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { type LanesDecision, type LanesProgress, runLanes } from './round_runner';

const SEED = 1000n;

// A lane is told apart by its encounter's duration, a block's round by its seed.
const laneOf = (request: RaidSimRequest) => request.encounter!.duration;
const roundOf = (request: RaidSimRequest) => Number(request.simOptions!.randomSeed - SEED) / 100;

// A block's result carries lane·1000 + round in firstIterationDuration.
const blockResult = (request: RaidSimRequest) =>
	RaidSimResult.create({ iterationsDone: request.simOptions!.iterations, firstIterationDuration: laneOf(request) * 1000 + roundOf(request) });

type HeldBlock = {
	request: RaidSimRequest;
	workerIndex: number;
	ended: boolean;
	end: (result?: RaidSimResult) => void;
	/** Reports the block's finished iterations and its averages over them, as its sim's progress message does. */
	report: (completedIterations: number, dps?: number, hps?: number) => void;
	/** Sends the message a sim ends with, which carries its result and its whole count, ahead of the result itself. */
	finalReport: () => void;
};

// A pool whose blocks end when the test ends them. An aborted block ends at once with the aborted error, as a worker
// that hears abortById does, unless endOnAbort is off. With abortRejects, sending the abort fails.
const makePool = (workers: number, { endOnAbort = true, abortRejects = false } = {}) => {
	const held: HeldBlock[] = [];
	const aborted: string[] = [];
	const busy = new Set<number>();
	let overlaps = 0;
	const pool = {
		getNumWorkers: () => workers,
		resolvePresims: vi.fn(async (request: RaidSimRequest) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, onProgress: WorkerProgressCallback, signals: SimSignals, workerIndex: number) =>
				new Promise<RaidSimResult>(resolve => {
					if (busy.has(workerIndex)) overlaps++;
					busy.add(workerIndex);
					const block: HeldBlock = {
						request,
						workerIndex,
						ended: false,
						// A block at one value of each metric in every iteration.
						report: (completedIterations, dps = 0, hps = 0) =>
							onProgress(
								ProgressMetrics.create({
									totalIterations: request.simOptions!.iterations,
									completedIterations,
									dps,
									hps,
									dpsSumSq: completedIterations * dps * dps,
									hpsSumSq: completedIterations * hps * hps,
								}),
							),
						finalReport: () => {
							const iterations = request.simOptions!.iterations;
							onProgress(
								ProgressMetrics.create({ totalIterations: iterations, completedIterations: iterations, finalRaidResult: blockResult(request) }),
							);
						},
						end: result => {
							if (block.ended) return;
							block.ended = true;
							busy.delete(workerIndex);
							unsubscribeAbort();
							resolve(result ?? blockResult(request));
						},
					};
					const unsubscribeAbort = signals.abort.onTrigger(async () => {
						aborted.push(request.requestId);
						if (endOnAbort) block.end(RaidSimResult.create({ error: ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }) }));
						if (abortRejects) throw new Error('abortById failed');
					});
					held.push(block);
				}),
		),
	};
	return { pool, workerPool: pool as unknown as WorkerPool, held, aborted, busy, overlaps: () => overlaps };
};

const laneRequest = (lane: number, seed = SEED) =>
	RaidSimRequest.create({
		requestId: 'run',
		encounter: Encounter.create({ duration: lane }),
		simOptions: SimOptions.create({
			iterations: 100_000,
			randomSeed: seed,
			debugFirstIteration: true,
			precision: SimPrecision.create({ targetErrorPct: 0.1 }),
		}),
	});

type StepCall = { round: number; live: number[]; blocks: number[]; workerIndex: number; workerBusy: boolean };

// A step that records its calls and decides from the script, by round. A slow step answers a tick later, so blocks
// finish while it runs.
const makeStep = (script: Record<number, Partial<LanesDecision>>, busy: Set<number>, slow = false) => {
	const calls: StepCall[] = [];
	const step = vi.fn(async (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		calls.push({ round, live: [...live], blocks: blocks.map(block => block.firstIterationDuration), workerIndex, workerBusy: busy.has(workerIndex) });
		if (slow) await settle();
		return { leave: [], end: false, projectedIterations: 0, ...script[round] };
	});
	return { step, calls };
};

const run = (lanes: RaidSimRequest[], maxIterations: number, step: ReturnType<typeof makeStep>['step'], onProgress = vi.fn(), projectedIterations = 1000) => ({
	laneCount: lanes.length,
	laneRequest: (lane: number) => lanes[lane],
	maxIterations,
	projectedIterations,
	step,
	onProgress,
});

// Every pending microtask and the timers due now run.
const settle = () => new Promise(resolve => setTimeout(resolve, 0));

const seededRandom = (seed: number) => () => {
	seed = (seed + 0x6d2b79f5) | 0;
	let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
	t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
	return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};

// Ends up to `perTurn` random running blocks a turn until the run returns, each with resultOf's result when it gives one.
const driveShuffled = async (
	held: HeldBlock[],
	running: Promise<unknown>,
	random: () => number,
	perTurn = 1,
	resultOf: (request: RaidSimRequest) => RaidSimResult | undefined = () => undefined,
) => {
	let returned = false;
	running.then(() => (returned = true));
	for (let turn = 0; !returned; turn++) {
		if (turn > 10_000) throw new Error('the run did not return');
		await settle();
		for (let ends = 1 + Math.floor(random() * perTurn); ends > 0; ends--) {
			const open = held.filter(block => !block.ended);
			if (!open.length) break;
			const block = open[Math.floor(random() * open.length)];
			block.end(resultOf(block.request));
		}
	}
};

describe('runLanes', () => {
	// The vectors of TestLedgerStepsInOrderUnderShuffle in sim/core/rounds/ledger_test.go.
	const script = { 1: { leave: [2] }, 3: { leave: [1] }, 5: { end: true } };
	const leavingSteps = [
		'0 [0 1 2 3] [0 1000 2000 3000]',
		'1 [0 1 2 3] [1 1001 2001 3001]',
		'2 [0 1 3] [2 1002 3002]',
		'3 [0 1 3] [3 1003 3003]',
		'4 [0 3] [4 3004]',
		'5 [0 3] [5 3005]',
	];
	const pastItsLane = (request: RaidSimRequest) =>
		[
			[2, 3],
			[1, 4],
			[0, 6],
		].some(([lane, round]) => laneOf(request) === lane && roundOf(request) === round)
			? RaidSimResult.create({ error: ErrorOutcome.create({ message: "past its lane's last round" }) })
			: undefined;

	it('steps rounds in order, live lanes in lane order, whatever order the blocks finish in', async () => {
		for (const [shuffle, workers, slow, perTurn] of [
			[1, 3, false, 1],
			[2, 3, true, 3],
			[3, 8, false, 1],
			[4, 8, true, 3],
			[5, 1, false, 1],
			[6, 5, true, 2],
			[7, 32, true, 3],
		] as const) {
			const { workerPool, held, busy, overlaps } = makePool(workers);
			const { step, calls } = makeStep(script, busy, slow);
			const lanes = [0, 1, 2, 3].map(lane => laneRequest(lane));

			const running = runLanes(run(lanes, 800, step), workerPool, newSignals());
			await driveShuffled(held, running, seededRandom(shuffle), perTurn, pastItsLane);

			expect(await running).toBeUndefined();
			expect(calls.map(({ round, live, blocks }) => `${round} [${live.join(' ')}] [${blocks.join(' ')}]`)).toEqual(leavingSteps);
			// The worker that steps a round is free, so the call does not wait behind a block.
			expect(calls.filter(({ workerBusy }) => workerBusy)).toEqual([]);
			expect(overlaps()).toBe(0);
			const issued = held.map(({ request }) => `${laneOf(request)}-${roundOf(request)}`);
			expect(new Set(issued).size).toBe(issued.length);
		}
	});

	it('ends the run when a decision leaves lanes out of order or twice', async () => {
		for (const leave of [
			[2, 1],
			[1, 1],
		]) {
			const { workerPool, held } = makePool(3);
			const { step } = makeStep({ 0: { leave } }, new Set());

			const running = runLanes(
				run(
					[0, 1, 2].map(lane => laneRequest(lane)),
					1000,
					step,
				),
				workerPool,
				newSignals(),
			);
			await vi.waitFor(() => expect(held).toHaveLength(3));
			held.forEach(block => block.end());

			expect((await running)?.message).toContain('not ascending');
		}
	});

	it('aborts while a step is pending and takes nothing from it', async () => {
		const { workerPool, held, aborted } = makePool(2);
		const { step } = makeStep({}, new Set());
		let answer = (_decision: LanesDecision) => {};
		step.mockImplementationOnce(() => new Promise(resolve => (answer = resolve)));
		const signals = newSignals();

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, signals);
		await vi.waitFor(() => expect(held).toHaveLength(2));
		held[0].end();
		await vi.waitFor(() => expect(step).toHaveBeenCalledTimes(1));
		await signals.abort.trigger();

		expect((await running)?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(aborted).toEqual([held[1].request.requestId]);
		answer({ leave: [], end: false, projectedIterations: 0 });
		await settle();
		expect(held).toHaveLength(2);
		expect(step).toHaveBeenCalledTimes(1);
	});

	it('runs no block when the run is aborted before it starts', async () => {
		const { pool, workerPool } = makePool(2);
		const signals = newSignals();
		await signals.abort.trigger();

		const outcome = await runLanes(run([laneRequest(0)], 10_000, makeStep({}, new Set()).step), workerPool, signals);

		expect(outcome?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
	});

	it("hands a rejected block to step as that block's error", async () => {
		const { pool, workerPool, held } = makePool(2);
		pool.raidSimAsync.mockImplementationOnce(async () => {
			throw new Error('worker stopped');
		});
		const { step } = makeStep({}, new Set());
		step.mockImplementation(async (_round, _live, blocks) => ({ leave: [], end: false, projectedIterations: 0, failed: blocks[0].error }));

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, newSignals());

		expect((await running)?.message).toBe('worker stopped');
		expect(step).toHaveBeenCalledTimes(1);
		expect(held.every(({ ended }) => ended)).toBe(true);
	});

	it('drops an errored block of a lane that has left: it is never stepped and never fails the run', async () => {
		const { workerPool, held } = makePool(4, { endOnAbort: false });
		const { step, calls } = makeStep({ 0: { leave: [1] }, 1: { end: true } }, new Set());

		const running = runLanes(run([laneRequest(0), laneRequest(1)], 1000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[0].end();
		held[1].end();
		await vi.waitFor(() => expect(calls).toHaveLength(1));
		held[3].end(RaidSimResult.create({ error: ErrorOutcome.create({ message: 'lane 1 failed after it left' }) }));
		held[2].end();

		expect(await running).toBeUndefined();
		expect(calls.map(({ round, live, blocks }) => [round, live, blocks])).toEqual([
			[0, [0, 1], [0, 1000]],
			[1, [0], [1]],
		]);
	});

	it('never lets a rejected abort escape the run', async () => {
		const { workerPool, held } = makePool(3, { abortRejects: true });
		const { step } = makeStep({ 0: { end: true } }, new Set());

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[0].end();

		expect(await running).toBeUndefined();
		await settle();
	});

	it('takes the next rounds while a round runs, one block per worker, round first', async () => {
		const { workerPool, held } = makePool(5);
		const { step } = makeStep({}, new Set());

		runLanes(run([laneRequest(0), laneRequest(1)], 1000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(5));

		expect(held.map(({ request }) => [laneOf(request), roundOf(request)])).toEqual([
			[0, 0],
			[1, 0],
			[0, 1],
			[1, 1],
			[0, 2],
		]);
		expect(held.map(({ workerIndex }) => workerIndex)).toEqual([0, 1, 2, 3, 4]);
		held[3].end();
		await vi.waitFor(() => expect(held).toHaveLength(6));
		expect(held[5]).toMatchObject({ workerIndex: 3, request: { simOptions: { randomSeed: SEED + 200n } } });
		expect(laneOf(held[5].request)).toBe(1);
		expect(step).not.toHaveBeenCalled();
	});

	it('runs each block at its seed, the last one short, with precision off and the first iteration logged once', async () => {
		const { workerPool, held } = makePool(3);
		const { step } = makeStep({}, new Set());

		const running = runLanes(run([laneRequest(0)], 250, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held.forEach(block => block.end());

		expect(await running).toBeUndefined();
		expect(held.map(({ request }) => request.simOptions!.randomSeed)).toEqual([SEED, SEED + 100n, SEED + 200n]);
		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([100, 100, 50]);
		expect(held.map(({ request }) => request.simOptions!.debugFirstIteration)).toEqual([true, false, false]);
		expect(held.every(({ request }) => request.simOptions!.precision === undefined)).toBe(true);
		expect(new Set(held.map(({ request }) => request.requestId)).size).toBe(3);
		expect(step).toHaveBeenCalledTimes(3);
	});

	it("runs blocks of the run's block size at the seed plus that size per block, the last one short, and counts the blocks that start below the projection by it", async () => {
		const { workerPool, held } = makePool(4);
		const { step } = makeStep({}, new Set());
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];

		const running = runLanes(
			{
				...run(
					[laneRequest(0)],
					900,
					step,
					vi.fn(progress => reports.push(progress)),
					500,
				),
				blockIterations: 250,
			},
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held.forEach(block => block.report(90));
		expect(reports.at(-1)).toMatchObject({ completed: 180, total: 500 });
		held.forEach(block => block.end());
		expect(await running).toBeUndefined();
		clock.mockRestore();

		expect(held.map(({ request }) => request.simOptions!.randomSeed)).toEqual([SEED, SEED + 250n, SEED + 500n, SEED + 750n]);
		expect(held.map(({ request }) => request.simOptions!.iterations)).toEqual([250, 250, 250, 150]);
		expect(step).toHaveBeenCalledTimes(4);
	});

	it('aborts the running blocks of a lane that leaves and drops its finished ones', async () => {
		const { workerPool, held, aborted } = makePool(4);
		const { step, calls } = makeStep({ 0: { leave: [1] } }, new Set());

		runLanes(run([laneRequest(0), laneRequest(1)], 1000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));
		// Lane 1's round 1 finishes before the lane leaves.
		held[3].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[0].end();
		held[1].end();
		await vi.waitFor(() => expect(calls).toHaveLength(1));

		const laneOneRunning = held.filter(({ request }) => laneOf(request) === 1 && roundOf(request) >= 2);
		expect(laneOneRunning.length).toBeGreaterThan(0);
		expect(aborted).toEqual(laneOneRunning.map(({ request }) => request.requestId));
		held[2].end();
		await vi.waitFor(() => expect(calls).toHaveLength(2));
		expect(calls[1]).toMatchObject({ round: 1, live: [0], blocks: [1] });
		expect(held.filter(({ request }) => laneOf(request) === 1)).toHaveLength(2 + laneOneRunning.length);
	});

	it('aborts every running block and steps no more on abort', async () => {
		const { workerPool, held, aborted } = makePool(4);
		const { step } = makeStep({}, new Set());
		const signals = newSignals();

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, signals);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		await signals.abort.trigger();

		expect((await running)?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(aborted.sort()).toEqual(
			held
				.slice(1)
				.map(({ request }) => request.requestId)
				.sort(),
		);
		held[1].end();
		await settle();
		expect(step).toHaveBeenCalledTimes(1);
	});

	it("hands a block's error to step only with its round, and ends the run with what step returns", async () => {
		const { workerPool, held } = makePool(3);
		const failure = ErrorOutcome.create({ message: 'block failed' });
		const { step, calls } = makeStep({}, new Set());
		step.mockImplementation(async (round, live, blocks) => {
			calls.push({ round, live: [...live], blocks: blocks.map(block => block.firstIterationDuration), workerIndex: 0, workerBusy: false });
			const error = blocks.find(block => block.error)?.error;
			return { leave: [], end: false, projectedIterations: 0, failed: error };
		});

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[2].end(RaidSimResult.create({ error: failure }));
		held[1].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(step).not.toHaveBeenCalled();
		held[0].end();

		expect(await running).toEqual(failure);
		expect(calls.map(({ round }) => round)).toEqual([0, 1, 2]);
	});

	it('never fails on an error past the stop', async () => {
		const { workerPool, held } = makePool(3);
		const { step } = makeStep({ 0: { end: true } }, new Set());

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].end(RaidSimResult.create({ error: ErrorOutcome.create({ message: 'later block failed' }) }));
		held[0].end();

		expect(await running).toBeUndefined();
		expect(step).toHaveBeenCalledTimes(1);
	});

	it('ends with the error when step throws', async () => {
		const { workerPool, held, aborted } = makePool(2);
		const { step } = makeStep({}, new Set());
		step.mockRejectedValueOnce(new Error('step failed'));

		const running = runLanes(run([laneRequest(0)], 10_000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));
		held[0].end();

		expect((await running)?.message).toBe('step failed');
		expect(aborted).toEqual([held[1].request.requestId]);
	});

	it('returns once the last round is stepped when no decision ends the run', async () => {
		const { workerPool, held } = makePool(2);
		const { step, calls } = makeStep({}, new Set());

		const running = runLanes(run([laneRequest(0), laneRequest(1)], 300, step), workerPool, newSignals());
		await driveShuffled(held, running, seededRandom(9));

		expect(await running).toBeUndefined();
		expect(calls.map(({ round }) => round)).toEqual([0, 1, 2]);
	});

	it('reports progress that never falls, from the first projection on, as lanes leave and the projection moves', async () => {
		const { workerPool, held, busy } = makePool(3);
		const projections = [400, 6000, 900, 5000, 3000, 7000, 2000, 8000];
		const { step } = makeStep(
			Object.fromEntries(projections.map((projectedIterations, round) => [round, { projectedIterations, leave: round === 2 ? [1] : [] }])),
			busy,
		);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];

		const running = runLanes(
			run(
				[laneRequest(0), laneRequest(1)],
				1000,
				step,
				vi.fn(progress => reports.push(progress)),
				1500,
			),
			workerPool,
			newSignals(),
		);
		await driveShuffled(held, running, seededRandom(4));
		clock.mockRestore();

		expect(reports[0]).toMatchObject({ completed: 100, total: 1500, lanesDone: 0, lanes: 2 });
		for (const [i, { completed, total }] of reports.entries()) {
			expect(completed).toBeLessThanOrEqual(total);
			if (i) expect(completed / total).toBeGreaterThanOrEqual(reports[i - 1].completed / reports[i - 1].total);
		}
		expect(reports.at(-1)!.lanesDone).toBe(1);
	});

	it("resolves lane 0's presims once and runs its blocks on the resolved request", async () => {
		const { pool, workerPool, held } = makePool(4);
		pool.resolvePresims.mockImplementation(async request => {
			const resolved = RaidSimRequest.clone(request);
			resolved.raid = Raid.create({ targetDummies: 77 });
			return PresimResolveResult.create({ request: resolved });
		});
		const { step } = makeStep({}, new Set());

		runLanes(run([laneRequest(0), laneRequest(1)], 10_000, step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(4));

		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);
		expect(laneOf(pool.resolvePresims.mock.calls[0][0])).toBe(0);
		expect(pool.resolvePresims.mock.calls[0][0].simOptions!.precision).toBeUndefined();
		expect(held.map(({ request }) => [laneOf(request), request.raid?.targetDummies])).toEqual([
			[0, 77],
			[1, undefined],
			[0, 77],
			[1, undefined],
		]);
	});

	it('builds a lane above 0 for each block with the healing model its presim resolved to, and takes nothing else of the resolved request', async () => {
		const { pool, workerPool, held } = makePool(2);
		const tankLane = (lane: number) => ({
			...laneRequest(lane),
			raid: Raid.create({ parties: [{ players: [{ healingModel: { hps: 0, cadenceSeconds: 2 } }] }] }),
		});
		pool.resolvePresims.mockImplementation(async request => {
			const resolved = RaidSimRequest.clone(request);
			resolved.raid!.targetDummies = 77;
			resolved.raid!.parties[0].players[0].healingModel!.hps = 100 + laneOf(request);
			return PresimResolveResult.create({ request: resolved, hasPresim: true });
		});
		const lanes = [tankLane(0), tankLane(1)];
		const laneRequests = vi.fn((lane: number) => lanes[lane]);
		const { step } = makeStep({}, new Set());

		const running = runLanes({ ...run(lanes, 200, step), laneRequest: laneRequests }, workerPool, newSignals());
		for (let block = 0; block < 4; block++) {
			await vi.waitFor(() => expect(held.length).toBeGreaterThan(block));
			held[block].end();
		}

		expect(await running).toBeUndefined();
		const sent = held.map(({ request }) => [
			laneOf(request),
			roundOf(request),
			request.raid!.parties[0].players[0].healingModel!.hps,
			request.raid!.targetDummies,
		]);
		expect(sent.sort()).toEqual([
			[0, 0, 100, 77],
			[0, 1, 100, 77],
			[1, 0, 101, 0],
			[1, 1, 101, 0],
		]);
		// Lane 0 once for the run, lane 1 once for its presim and once for each of its blocks.
		expect(laneRequests.mock.calls.map(([lane]) => lane).sort()).toEqual([0, 1, 1, 1]);
	});

	it('steps a round with what take keeps of each block', async () => {
		const { workerPool, held } = makePool(2);
		const kept: number[][] = [];
		const running = runLanes(
			{
				...run([laneRequest(0), laneRequest(1)], 100, makeStep({}, new Set()).step),
				take: (lane, result) => RaidSimResult.create({ firstIterationDuration: lane + result.firstIterationDuration * 0 }),
				step: async (_round, _live, blocks) => {
					kept.push(blocks.map(block => block.firstIterationDuration));
					return { leave: [], end: true, projectedIterations: 0 };
				},
			},
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(2));
		for (const block of held) block.end();

		expect(await running).toBeUndefined();
		expect(kept).toEqual([[0, 1]]);
	});

	it("hands a lane's failed presim to step as each of its blocks' error, resolving it once and sending none of its blocks", async () => {
		for (const failed of [PresimResolveResult.create({ error: ErrorOutcome.create({ message: 'lane presim failed' }) }), 'rejected'] as const) {
			const { pool, workerPool, held } = makePool(2);
			pool.resolvePresims.mockImplementation(async request => {
				if (laneOf(request) === 0) return PresimResolveResult.create({ request, hasPresim: true });
				if (typeof failed === 'string') throw new Error(failed);
				return failed;
			});
			const errors: string[][] = [];
			const step = vi.fn(async (round: number, _live: readonly number[], blocks: readonly RaidSimResult[]): Promise<LanesDecision> => {
				errors.push(blocks.map(block => block.error?.message ?? ''));
				return { leave: [], end: round === 1, projectedIterations: 0 };
			});

			const running = runLanes(run([laneRequest(0), laneRequest(1)], 10_000, step), workerPool, newSignals());
			for (let round = 0; round < 2; round++) {
				await vi.waitFor(() => expect(held.length).toBeGreaterThan(round));
				held[round].end();
			}

			expect(await running).toBeUndefined();
			const message = typeof failed === 'string' ? failed : 'lane presim failed';
			expect(errors).toEqual([
				['', message],
				['', message],
			]);
			expect(pool.resolvePresims.mock.calls.map(([request]) => laneOf(request))).toEqual([0, 1]);
			expect(held.every(({ request }) => laneOf(request) === 0)).toBe(true);
		}
	});

	it("settles on Stop while a lane's presim runs, and sends no block of that lane when the presim ends or fails after", async () => {
		for (const ends of ['resolves', 'rejects'] as const) {
			const { pool, workerPool, held } = makePool(2);
			let endPresim = noop;
			pool.resolvePresims.mockImplementation(async request => {
				if (laneOf(request) === 0) return PresimResolveResult.create({ request, hasPresim: true });
				return new Promise<PresimResolveResult>((resolve, reject) => {
					endPresim = () => (ends === 'resolves' ? resolve(PresimResolveResult.create({ request })) : reject(new Error('presim failed')));
				});
			});
			const signals = newSignals();

			const running = runLanes(run([laneRequest(0), laneRequest(1)], 10_000, makeStep({}, new Set()).step), workerPool, signals);
			await vi.waitFor(() => expect(pool.resolvePresims).toHaveBeenCalledTimes(2));
			await signals.abort.trigger();
			expect((await running)?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
			endPresim();
			await settle();

			expect(held.some(({ request }) => laneOf(request) === 1)).toBe(false);
			expect(held.every(({ ended }) => ended)).toBe(true);
		}
	});

	it("settles on Stop while lane 0's presim runs, and sends no block when the presim ends after", async () => {
		const { pool, workerPool, held } = makePool(2);
		let endPresim = noop;
		pool.resolvePresims.mockImplementation(
			request =>
				new Promise<PresimResolveResult>(resolve => {
					endPresim = () => resolve(PresimResolveResult.create({ request, hasPresim: true }));
				}),
		);
		const signals = newSignals();

		const running = runLanes(run([laneRequest(0), laneRequest(1)], 10_000, makeStep({}, new Set()).step), workerPool, signals);
		await vi.waitFor(() => expect(pool.resolvePresims).toHaveBeenCalledTimes(1));
		await signals.abort.trigger();
		expect((await running)?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		endPresim();
		await settle();

		expect(held).toHaveLength(0);
	});

	it('returns the presim error and runs no block', async () => {
		for (const [presim, message] of [
			[PresimResolveResult.create({ error: ErrorOutcome.create({ message: 'presim failed' }) }), 'presim failed'],
			[PresimResolveResult.create(), 'Resolving the presims returned no request.'],
		] as const) {
			const { pool, workerPool } = makePool(2);
			pool.resolvePresims.mockResolvedValue(presim);

			const outcome = await runLanes(run([laneRequest(0)], 10_000, makeStep({}, new Set()).step), workerPool, newSignals());

			expect(outcome?.message).toBe(message);
			expect(pool.raidSimAsync).not.toHaveBeenCalled();
		}
	});

	it("draws one seed for lanes that have none, runs every lane at lane 0's seed and rejects a run with no lane or no iterations", async () => {
		const { workerPool, held } = makePool(2);
		runLanes(run([laneRequest(0, 0n), laneRequest(1, 0n)], 10_000, makeStep({}, new Set()).step), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));
		const [first, second] = held.map(({ request }) => request.simOptions!.randomSeed);
		expect(first).not.toBe(0n);
		expect(second).toBe(first);

		const paired = makePool(2);
		runLanes(run([laneRequest(0), laneRequest(1, 7n)], 10_000, makeStep({}, new Set()).step), paired.workerPool, newSignals());
		await vi.waitFor(() => expect(paired.held).toHaveLength(2));
		expect(paired.held.map(({ request }) => request.simOptions!.randomSeed)).toEqual([SEED, SEED]);

		for (const [lanes, maxIterations] of [
			[[], 1000],
			[[laneRequest(0)], 0],
		] as const) {
			const outcome = await runLanes(run([...lanes], maxIterations, makeStep({}, new Set()).step), makePool(1).workerPool, newSignals());
			expect(outcome?.message).toBeTruthy();
		}
	});

	// The fraction never falls; the count steps back as a lane leaves with blocks run ahead, or with a one-lane run's
	// projection that falls.
	const expectForward = (reports: LanesProgress[]) => {
		for (const [i, { completed, total }] of reports.entries()) {
			expect(completed).toBeLessThanOrEqual(total);
			if (!i) continue;
			const last = reports[i - 1];
			expect(completed / total).toBeGreaterThanOrEqual(last.completed / last.total);
		}
		const end = reports.at(-1)!;
		expect(end.completed).toBe(end.total);
	};

	it('ends on the kept count when lanes leave in different rounds while workers have run ahead', async () => {
		const { workerPool, held, busy } = makePool(6);
		const { step } = makeStep({ 0: { leave: [2], projectedIterations: 1000 }, 2: { leave: [1], projectedIterations: 900 } }, busy);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[0, 1, 2].map(lane => laneRequest(lane)),
				500,
				step,
				vi.fn(progress => reports.push(progress)),
				1500,
			),
			workerPool,
			newSignals(),
		);
		// Every block but lane 0's first ends as it starts, so the workers run all 14 others before round 0 is stepped.
		const first = (block: HeldBlock) => laneOf(block.request) === 0 && roundOf(block.request) === 0;
		for (let turn = 0; held.length < 15 || held.some(block => !block.ended && !first(block)); turn++) {
			if (turn > 1000) throw new Error('the blocks were never issued');
			await settle();
			held.find(block => !block.ended && !first(block))?.end();
		}
		await settle();
		const ahead = reports.at(-1)!.completed;
		held.find(first)!.end();
		expect(await running).toBeUndefined();
		clock.mockRestore();

		expect(ahead).toBe(1400);
		expectForward(reports);
		// Lane 2 keeps round 0, lane 1 rounds 0 to 2, lane 0 all five.
		expect(reports.at(-1)).toMatchObject({ completed: 900, total: 900 });
	});

	it("counts what running blocks report, takes a left lane's run-ahead blocks back out, and ends on the kept count shown done", async () => {
		for (const [shuffle, workers] of [
			[1, 1],
			[2, 3],
			[3, 8],
		]) {
			const { workerPool, held, busy } = makePool(workers);
			const { step } = makeStep(
				{ ...script, 0: { projectedIterations: 1200 }, 1: { ...script[1], projectedIterations: 4000 }, 2: { projectedIterations: 900 } },
				busy,
			);
			let now = 0;
			const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
			const reports: LanesProgress[] = [];
			const running = runLanes(
				run(
					[0, 1, 2, 3].map(lane => laneRequest(lane)),
					800,
					step,
					vi.fn(progress => reports.push(progress)),
				),
				workerPool,
				newSignals(),
			);
			const random = seededRandom(shuffle);
			const reported = new Map<HeldBlock, number>();
			let returned = false;
			running.then(() => (returned = true));
			for (let turn = 0; !returned; turn++) {
				if (turn > 10_000) throw new Error('the run did not return');
				await settle();
				const open = held.filter(block => !block.ended);
				if (!open.length) continue;
				const block = open[Math.floor(random() * open.length)];
				const done = reported.get(block) ?? 0;
				if (done < 90 && random() < 0.7) {
					reported.set(block, done + 30);
					block.report(done + 30);
					// The presim and abort messages of a block report 0.
					block.report(0);
				} else block.end();
			}
			clock.mockRestore();

			expect(await running).toBeUndefined();
			expectForward(reports);
			// The six stepped rounds keep 4, 4, 3, 3, 2 and 2 blocks; the blocks run ahead of a lane's leave never count.
			expect(reports.at(-1)!.completed).toBe(1800);
			expect(reports.some(({ completed }) => completed % 100)).toBe(true);
		}
	});

	// The pool calls a block's progress callback from its message handler, where a throw would leave the block pending.
	it("ends the run with the error the progress callback throws on a block's report, and leaves no block running", async () => {
		const { workerPool, held } = makePool(2);
		const onProgress = vi.fn(() => {
			throw new Error('progress failed');
		});
		const running = runLanes(run([laneRequest(0)], 1000, makeStep({}, new Set()).step, onProgress), workerPool, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));

		expect(() => held[0].report(40)).not.toThrow();
		expect((await running)?.message).toBe('progress failed');
		expect(held.every(block => block.ended)).toBe(true);
	});

	it('reports at most once every 100 ms, and once at the end', async () => {
		const { workerPool, held, busy } = makePool(1);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => now);
		const reports: { at: number; progress: LanesProgress }[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				200,
				makeStep({}, busy).step,
				vi.fn(progress => reports.push({ at: now, progress })),
			),
			workerPool,
			newSignals(),
		);
		for (let round = 0; round < 2; round++) {
			await vi.waitFor(() => expect(held).toHaveLength(round + 1));
			for (let done = 1; done < 100; done++) {
				now += 7;
				held[round].report(done);
			}
			held[round].end();
		}
		expect(await running).toBeUndefined();
		clock.mockRestore();

		expect(reports.length).toBeGreaterThan(5);
		for (let i = 1; i < reports.length - 1; i++) expect(reports[i].at - reports[i - 1].at).toBeGreaterThanOrEqual(100);
		expect(reports.at(-1)!.progress).toMatchObject({ completed: 200, total: 200 });
		expectForward(reports.map(({ progress }) => progress));
	});

	it('reports as each round is stepped when blocks on two workers end without a message of their own', async () => {
		const { workerPool, held, busy } = makePool(2);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => now);
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				600,
				makeStep({}, busy).step,
				vi.fn(progress => reports.push(progress)),
				600,
			),
			workerPool,
			newSignals(),
		);
		const seen: number[] = [];
		for (let block = 0; block < 6; block++) {
			await vi.waitFor(() => expect(held.length).toBeGreaterThan(block));
			now += 150;
			held[block].end();
			await settle();
			seen.push(reports.length);
		}
		expect(await running).toBeUndefined();
		clock.mockRestore();

		// A report follows every block but the last, before the run ends.
		expect(seen.slice(0, 5)).toEqual([1, 2, 3, 4, 5]);
		expect(reports.slice(0, 5).map(({ completed }) => completed)).toEqual([100, 200, 300, 400, 500]);
	});

	// A total recomputed from the fraction as a float lands one under for these counts.
	it('holds the total it showed to the iteration when the projection rises with no new iteration, and reports the risen projection beside it', async () => {
		for (const [shown, total] of [
			[900, 3700],
			[1700, 3700],
			[6100, 12500],
			[10300, 12500],
		]) {
			const { workerPool, held, busy } = makePool(1);
			const { step } = makeStep({ 0: { projectedIterations: total }, 1: { projectedIterations: 4 * total } }, busy);
			let now = 0;
			const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
			const reports: LanesProgress[] = [];
			const half = shown / 2;
			const running = runLanes(
				run(
					[laneRequest(0)],
					300,
					step,
					vi.fn(progress => reports.push(progress)),
					total,
				),
				workerPool,
				newSignals(),
			);
			await vi.waitFor(() => expect(held).toHaveLength(1));
			held[0].end(RaidSimResult.create({ iterationsDone: half }));
			await vi.waitFor(() => expect(held).toHaveLength(2));
			// All of round 1 is reported before it ends, so its end adds nothing.
			held[1].report(half);
			held[1].end(RaidSimResult.create({ iterationsDone: half }));
			await vi.waitFor(() => expect(held).toHaveLength(3));
			held[2].end();
			expect(await running).toBeUndefined();
			clock.mockRestore();

			const atShown = reports.filter(({ completed }) => completed === shown);
			expect(atShown.length).toBeGreaterThanOrEqual(2);
			for (const report of atShown) expect(report.total).toBe(total);
			expect(atShown.at(-1)!.projected).toBe(4 * total);
			expectForward(reports);
		}
	});

	it('counts a one-lane run only below the projected stop: the count steps back, blocks past it run uncounted, and the end reads the kept rounds', async () => {
		const { workerPool, held, busy } = makePool(4);
		const { step } = makeStep({ 0: { projectedIterations: 200 }, 1: { end: true } }, busy);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				10_000,
				step,
				vi.fn(progress => reports.push(progress)),
				10_000,
			),
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		for (const block of held.slice(1)) block.report(90);
		expect(reports.at(-1)).toMatchObject({ completed: 270, total: 10_000 });

		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		held[4].report(100);
		expect(reports.at(-1)).toMatchObject({ completed: 190, total: 200 });

		for (const block of held.slice(1, 4)) block.end();
		expect(await running).toBeUndefined();
		clock.mockRestore();

		expect(reports.at(-1)).toMatchObject({ completed: 200, total: 200 });
		expectForward(reports);
	});

	it('reports the raid sums of the counted blocks whose round is not stepped: a running block at its last report, a finished one at its result', async () => {
		const { workerPool, held, busy } = makePool(3);
		const { step } = makeStep({ 0: { projectedIterations: 10_000 }, 1: { end: true } }, busy);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				10_000,
				step,
				vi.fn(progress => reports.push(progress)),
				10_000,
			),
			workerPool,
			newSignals(),
		);
		const flat = (n: number, value: number) => ({ n, sum: n * value, sumSq: n * value * value });
		const averaging = (dps: number, hps: number) =>
			RaidSimResult.create({
				iterationsDone: 100,
				raidMetrics: {
					dps: { avg: dps, aggregatorData: { n: 100, sumSq: 100 * dps * dps } },
					hps: { avg: hps, aggregatorData: { n: 100, sumSq: 100 * hps * hps } },
				},
			});
		const ahead = { n: 150, sum: 50 * 800 + 100 * 1100, sumSq: 50 * 800 * 800 + 100 * 1100 * 1100 };
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[1].report(50, 800, 80);
		expect(reports.at(-1)).toMatchObject({ completed: 50, aheadDps: flat(50, 800), aheadHps: flat(50, 80), forecast: false });

		held[2].end(averaging(1100, 20));
		await vi.waitFor(() => expect(held).toHaveLength(4));
		await settle();
		expect(reports.at(-1)).toMatchObject({ completed: 150, aheadDps: ahead });
		expect(reports.at(-1)!.aheadHps.sum / 150).toBe(40);

		// Round 0 is stepped, so block 0 counts and its sums are the rule's to show.
		held[0].end(averaging(5000, 5000));
		await vi.waitFor(() => expect(step).toHaveBeenCalledTimes(1));
		await settle();
		expect(reports.at(-1)).toMatchObject({ completed: 250, aheadDps: ahead });

		held[1].end(averaging(800, 80));
		expect(await running).toBeUndefined();
		clock.mockRestore();
		expect(reports.at(-1)).toMatchObject({ completed: 200, total: 200, aheadDps: { n: 0, sum: 0, sumSq: 0 } });
	});

	it('forecasts the total from the sums of every block that has reported until round 0 is stepped, then takes the rule’s projection', async () => {
		const { workerPool, held, busy } = makePool(4);
		const { step } = makeStep({ 0: { projectedIterations: 700 }, 1: { end: true } }, busy);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const asked: number[] = [];
		const running = runLanes(
			{
				...run(
					[laneRequest(0)],
					10_000,
					step,
					vi.fn(progress => reports.push(progress)),
					10_000,
				),
				// Blocks 1 to 3 start at 100, 200 and 300; a total of 300 counts the first two of them.
				projectAhead: dps => {
					asked.push(dps.n);
					return dps.n < 180 ? 0 : 300;
				},
			},
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[1].report(60, 1);
		expect(reports.at(-1)).toMatchObject({ completed: 60, total: 10_000, forecast: false });
		held[2].report(60, 1);
		expect(reports.at(-1)).toMatchObject({ completed: 120, total: 10_000, forecast: false });
		held[3].report(60, 1);
		expect(asked.at(-1)).toBe(180);
		expect(reports.at(-1)).toMatchObject({ completed: 120, total: 300, projected: 300, forecast: true });

		held[0].end();
		await vi.waitFor(() => expect(step).toHaveBeenCalledTimes(1));
		await settle();
		expect(reports.at(-1)).toMatchObject({ projected: 700, forecast: false });

		for (const block of held) block.end();
		await vi.waitFor(() => expect(step).toHaveBeenCalledTimes(2));
		expect(await running).toBeUndefined();
		clock.mockRestore();
		expectForward(reports);
	});

	it('reports nothing while a step is pending, so a finished block counts with its round decided', async () => {
		const { workerPool, held } = makePool(3);
		let returnStep = noop;
		const step = vi.fn(async (round: number): Promise<LanesDecision> => {
			if (round === 1) await new Promise<void>(resolve => (returnStep = resolve));
			return { leave: [], end: round === 2, projectedIterations: [200, 400][round] ?? 0 };
		});
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				10_000,
				step,
				vi.fn(progress => reports.push(progress)),
				10_000,
			),
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[1].end();
		await vi.waitFor(() => expect(step).toHaveBeenCalledTimes(2));
		const shown = reports.length;
		held[2].report(50);
		expect(reports).toHaveLength(shown);

		returnStep();
		await vi.waitFor(() => expect(held).toHaveLength(5));
		expect(reports.at(-1)).toMatchObject({ completed: 250, total: 400 });
		for (const block of held) block.end();
		expect(await running).toBeUndefined();
		clock.mockRestore();
		expectForward(reports);
	});

	it("takes no count from a block's final message: the block counts once it is handed in", async () => {
		const { workerPool, held, busy } = makePool(3);
		const { step } = makeStep({ 0: { projectedIterations: 200 }, 1: { projectedIterations: 400 }, 2: { end: true } }, busy);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: LanesProgress[] = [];
		const running = runLanes(
			run(
				[laneRequest(0)],
				10_000,
				step,
				vi.fn(progress => reports.push(progress)),
				10_000,
			),
			workerPool,
			newSignals(),
		);
		await vi.waitFor(() => expect(held).toHaveLength(3));
		held[0].end();
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[1].report(90);
		expect(reports.at(-1)).toMatchObject({ completed: 190, total: 200 });
		held[1].finalReport();
		expect(reports.at(-1)).toMatchObject({ completed: 190, total: 200 });

		for (const block of held) block.end();
		expect(await running).toBeUndefined();
		clock.mockRestore();
		expect(reports.slice(0, -1).every(({ completed, total }) => completed < total)).toBe(true);
		expectForward(reports);
	});
});
