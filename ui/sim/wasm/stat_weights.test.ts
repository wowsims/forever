import {
	ActionMetrics,
	DistributionMetrics,
	ErrorOutcome,
	ErrorOutcomeType,
	PresimResolveResult,
	ProgressMetrics,
	Raid,
	RaidSimRequest,
	RaidSimResult,
	RoundRule,
	RoundState,
	RoundStepRequest,
	RoundStepResult,
	SimOptions,
	StatWeightRequestsData,
	StatWeightsCalcRequest,
	StatWeightsPrecision,
	StatWeightsRequest,
	StatWeightsResult,
	StatWeightsTarget,
	UnitMetrics,
} from '@generated/proto/api';
import { Encounter } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals, type SimSignals } from '../sim_signal_manager';
import type { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { runConcurrentStatWeights } from './stat_weights';

const SEED = 500n;
const INT32_MAX = 2 ** 31 - 1;

// A lane is told apart by its encounter's duration, a block's round by its seed.
const laneOf = (request: RaidSimRequest) => request.encounter!.duration;
const roundOf = (request: RaidSimRequest) => Number(request.simOptions!.randomSeed - SEED) / 100;

const laneRequest = (lane: number, iterations: number) =>
	RaidSimRequest.create({
		encounter: Encounter.create({ duration: lane }),
		simOptions: SimOptions.create({ iterations, randomSeed: SEED, saveAllValues: true, useLabeledRands: true }),
	});

// Go's requests: the baseline, a stat simmed on both sides, one above the baseline only and another on both sides,
// lanes 0 to 5 in the rule's order.
const STAT_DATA = [
	{ unitStat: 1, modLow: -10, modHigh: 10 },
	{ unitStat: 2, modHigh: 10 },
	{ unitStat: 3, modLow: -10, modHigh: 10 },
];
const statWeightRequests = (maxIterations: number, target?: StatWeightsTarget) =>
	StatWeightRequestsData.create({
		baseRequest: laneRequest(0, maxIterations),
		statSimRequests: [
			{ statData: STAT_DATA[0], requestLow: laneRequest(1, maxIterations), requestHigh: laneRequest(2, maxIterations) },
			{ statData: STAT_DATA[1], requestHigh: laneRequest(3, maxIterations) },
			{ statData: STAT_DATA[2], requestLow: laneRequest(4, maxIterations), requestHigh: laneRequest(5, maxIterations) },
		],
		rule: RoundRule.create({ maxIterations, weights: StatWeightsPrecision.create({ target, floorIterations: 500, stats: STAT_DATA }) }),
	});

// A block's values: lane·1000 + round·10 + metric + i/1000 at iteration i, beside a histogram, averages, a name and an
// action, which the rule does not read.
const blockResult = (request: RaidSimRequest) => {
	const n = request.simOptions!.iterations;
	const value = (metric: number) => (i: number) => laneOf(request) * 1000 + roundOf(request) * 10 + metric + i / 1000;
	const metric = (m: number) =>
		DistributionMetrics.create({ avg: m, stdev: 1, hist: { 1: 2 }, allValues: Array.from({ length: n }, (_, i) => value(m)(i)), aggregatorData: { n } });
	const player = UnitMetrics.create({
		name: 'player',
		dps: metric(1),
		hps: metric(2),
		threat: metric(3),
		dtps: metric(4),
		tmi: metric(5),
		chanceOfDeath: laneOf(request) / 100,
		actions: [ActionMetrics.create()],
	});
	return RaidSimResult.create({ iterationsDone: n, raidMetrics: { dps: { avg: 1 }, parties: [{ players: [player] }] } });
};

// What the rule reads of that block, and nothing else.
const sentPlayer = (lane: number, round: number, n: number) => {
	const metric = (m: number) => DistributionMetrics.create({ allValues: Array.from({ length: n }, (_, i) => lane * 1000 + round * 10 + m + i / 1000) });
	return UnitMetrics.create({ dps: metric(1), hps: metric(2), threat: metric(3), dtps: metric(4), tmi: metric(5), chanceOfDeath: lane / 100 });
};

type HeldBlock = {
	request: RaidSimRequest;
	workerIndex?: number;
	ended: boolean;
	end: (result?: RaidSimResult) => void;
	report: (completedIterations: number) => void;
};

// A pool over Go's requests whose blocks end at once, or when the test ends them with hold, and whose step decides
// from decide, by its request. The step's state is an opaque marker of the round it followed.
const makePool = (
	workers: number,
	requests: StatWeightRequestsData,
	decide: (request: RoundStepRequest) => Partial<RoundStepResult>,
	{ hold = false } = {},
) => {
	const held: HeldBlock[] = [];
	const weights = StatWeightsResult.create({ sampleCounts: { stats: [1, 2, 3] } });
	const pool = {
		getNumWorkers: () => workers,
		statWeightRequests: vi.fn(async (_request: StatWeightsRequest) => StatWeightRequestsData.clone(requests)),
		resolvePresims: vi.fn(async (request: RaidSimRequest, _workerIndex?: number) => PresimResolveResult.create({ request })),
		raidSimAsync: vi.fn(
			(request: RaidSimRequest, onProgress: WorkerProgressCallback, signals: SimSignals, workerIndex?: number) =>
				new Promise<RaidSimResult>(resolve => {
					const block: HeldBlock = {
						request,
						workerIndex,
						ended: false,
						report: completedIterations => onProgress(ProgressMetrics.create({ completedIterations })),
						end: result => {
							if (block.ended) return;
							block.ended = true;
							unsubscribeAbort();
							resolve(result ?? blockResult(request));
						},
					};
					const unsubscribeAbort = signals.abort.onTrigger(async () =>
						block.end(RaidSimResult.create({ error: ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }) })),
					);
					held.push(block);
					if (!hold) setTimeout(() => block.end(), 0);
				}),
		),
		roundStep: vi.fn(async (request: RoundStepRequest, _workerIndex?: number) =>
			RoundStepResult.create({ state: RoundState.create({ rounds: request.round + 1, iterations: 7 * request.round }), ...decide(request) }),
		),
		statWeightCompute: vi.fn(async (_calc: StatWeightsCalcRequest) => weights),
	};
	return { pool, workerPool: pool as unknown as WorkerPool, held, weights };
};

// Ends the run in the last round of a lane's count, as the rule does at the cap.
const endAtTheCap =
	(maxIterations: number, decide: (request: RoundStepRequest) => Partial<RoundStepResult> = () => ({})) =>
	(request: RoundStepRequest): Partial<RoundStepResult> => {
		const end = (request.round + 1) * 100 >= maxIterations;
		return {
			projectedIterations: BigInt(6 * maxIterations),
			...decide(request),
			...(end ? { end, leave: request.live, weightsCalc: StatWeightsCalcRequest.create({ baselineIterations: maxIterations }) } : {}),
		};
	};

const expectForward = (reports: ProgressMetrics[]) => {
	for (const [i, { completedIterations, totalIterations }] of reports.entries()) {
		expect(completedIterations).toBeLessThanOrEqual(totalIterations);
		if (i) expect(completedIterations / totalIterations).toBeGreaterThanOrEqual(reports[i - 1].completedIterations / reports[i - 1].totalIterations);
	}
};

// Every pending microtask and the timers due now run.
const settle = () => new Promise(resolve => setTimeout(resolve, 0));

describe('runConcurrentStatWeights', () => {
	it("runs Go's lanes at one seed in blocks of 100, and steps each round with Go's rule, the last state and only the values the rule reads", async () => {
		const requests = statWeightRequests(450);
		const { pool, workerPool, held, weights } = makePool(4, requests, endAtTheCap(450));
		const onProgress = vi.fn();

		const result = await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, onProgress, newSignals());

		expect(result).toBe(weights);
		expect(onProgress.mock.calls.at(-1)![0]).toMatchObject({ finalWeightResult: weights });
		for (const { request } of held) {
			expect(request.simOptions).toMatchObject({ randomSeed: SEED + BigInt(100 * roundOf(request)), saveAllValues: true, useLabeledRands: true });
			expect(request.simOptions!.iterations).toBe(roundOf(request) === 4 ? 50 : 100);
		}
		expect(held.map(({ request }) => `${laneOf(request)}-${roundOf(request)}`).sort()).toEqual(
			[0, 1, 2, 3, 4, 5].flatMap(lane => [0, 1, 2, 3, 4].map(round => `${lane}-${round}`)).sort(),
		);

		const calls = pool.roundStep.mock.calls.map(([request]) => request);
		expect(calls.map(({ round }) => round)).toEqual([0, 1, 2, 3, 4]);
		for (const [round, call] of calls.entries()) {
			expect(call.rule).toEqual(requests.rule);
			expect(call.live).toEqual([0, 1, 2, 3, 4, 5]);
			expect(call.blocks).toEqual([0, 1, 2, 3, 4, 5].map(lane => ({ lane, player: sentPlayer(lane, round, round === 4 ? 50 : 100) })));
		}
		const states = await Promise.all(pool.roundStep.mock.results.map(({ value }) => value as Promise<RoundStepResult>));
		for (const [round, call] of calls.entries()) expect(call.state).toEqual(round ? states[round - 1].state : undefined);
		expect(pool.statWeightCompute).toHaveBeenCalledTimes(1);
		expect(pool.statWeightCompute.mock.calls[0][0]).toBe(states[4].weightsCalc);
	});

	it('takes no block of a lane after the round a step lets it leave', async () => {
		const { pool, workerPool, held } = makePool(
			2,
			statWeightRequests(1000),
			endAtTheCap(1000, ({ round }) => ({ leave: { 1: [3], 4: [1, 2] }[round] ?? [] })),
		);

		await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, vi.fn(), newSignals());

		expect(pool.roundStep.mock.calls.map(([{ live }]) => live.join(''))).toEqual([
			'012345',
			'012345',
			'01245',
			'01245',
			'01245',
			'045',
			'045',
			'045',
			'045',
			'045',
		]);
		const ran = (lane: number) => held.filter(({ request, ended }) => ended && laneOf(request) === lane).map(({ request }) => roundOf(request));
		expect(Math.max(...ran(3))).toBeLessThanOrEqual(2);
		expect(Math.max(...ran(1))).toBeLessThanOrEqual(5);
	});

	it("reports the iterations run with no total, the target with no ± and every stat of the rule at no progress until the first step of a Target ± run, then the runner's fraction with the lanes that left and the last step's ± and stats", async () => {
		const target = StatWeightsTarget.create({ epCi: 0.05 });
		const requests = statWeightRequests(INT32_MAX, target);
		// The stat above the baseline only is done in round 1, the others in the last.
		const statsAfter = (round: number) => [
			{ unitStat: 1, progress: [0.1, 0.4, 1][round], done: round === 2 },
			{ unitStat: 2, progress: [0.5, 1, 1][round], done: round > 0 },
			{ unitStat: 3, progress: [0.2, 0.6, 1][round], done: round === 2 },
		];
		const { workerPool, held } = makePool(
			6,
			requests,
			({ round, live }) =>
				round < 2
					? { projectedIterations: BigInt([9000, 6000][round]), leave: round ? [3] : [], error: [0.4, 0.2][round], weightStats: statsAfter(round) }
					: { end: true, leave: live, weightsCalc: StatWeightsCalcRequest.create(), error: 0.04, weightStats: statsAfter(2) },
			{ hold: true },
		);
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		const reports: ProgressMetrics[] = [];

		const running = runConcurrentStatWeights(StatWeightsRequest.create({ target }), workerPool, progress => reports.push(progress), newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(6));
		held[0].report(40);
		expect(reports.at(-1)).toMatchObject({
			completedIterations: 40,
			totalIterations: 0,
			completedSims: 0,
			totalSims: 6,
			precisionError: 0,
			precisionTarget: 0.05,
			weightStats: [1, 2, 3].map(unitStat => ({ unitStat, progress: 0, done: false })),
		});
		for (let block = 0; !held.every(({ ended }) => ended) || held.length < 17; block++) {
			if (block > 100) throw new Error('the run never ends');
			await settle();
			held.find(({ ended }) => !ended)?.end();
		}
		await running;
		clock.mockRestore();

		const measured = reports.filter(({ finalWeightResult, totalIterations }) => !finalWeightResult && totalIterations);
		expect(measured[0].totalIterations).toBeLessThanOrEqual(9000);
		expectForward(measured);
		expect(measured.some(({ completedSims }) => completedSims === 1)).toBe(true);
		expect(measured.at(-1)).toMatchObject({ completedSims: 6, totalSims: 6, precisionError: 0.04, precisionTarget: 0.05, weightStats: statsAfter(2) });
		for (const { precisionError, precisionTarget, weightStats } of measured) {
			const round = [0.4, 0.2, 0.04].indexOf(precisionError);
			expect(round).toBeGreaterThanOrEqual(0);
			expect(precisionTarget).toBe(0.05);
			expect(weightStats).toEqual(statsAfter(round));
		}
	});

	it('reports a fixed run against its count from the first message, scaled past the int32 range', async () => {
		for (const [maxIterations, projected, total] of [
			[300, 1800, 1800],
			[INT32_MAX, 3 * INT32_MAX, INT32_MAX],
		]) {
			// Every stat is as far as the count is run.
			const statsAt = (progress: number) => [1, 2, 3].map(unitStat => ({ unitStat, progress, done: false }));
			const { workerPool, held } = makePool(
				6,
				statWeightRequests(maxIterations),
				() => ({ projectedIterations: BigInt(projected), weightStats: statsAt(100 / maxIterations) }),
				{ hold: true },
			);
			let now = 0;
			const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
			const reports: ProgressMetrics[] = [];
			const signals = newSignals();

			const running = runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, progress => reports.push(progress), signals);
			await vi.waitFor(() => expect(held).toHaveLength(6));
			held[0].report(60);
			const first = reports.at(-1)!;
			for (const block of held.slice(0, 6)) block.end();
			await vi.waitFor(() => expect(held).toHaveLength(12));
			const stepped = reports.at(-1)!;
			await signals.abort.trigger();
			await running;
			clock.mockRestore();

			const all = 6 * maxIterations;
			expect(first.totalIterations).toBe(total === INT32_MAX ? INT32_MAX : all);
			expect(first.completedIterations).toBe(total === INT32_MAX ? Math.trunc((60 * INT32_MAX) / all) : 60);
			expect(stepped.totalIterations).toBe(total);
			expect(stepped.completedIterations).toBe(total === INT32_MAX ? Math.trunc((600 * INT32_MAX) / projected) : 600);
			for (const report of [first, stepped]) expect(report).toMatchObject({ precisionError: 0, precisionTarget: 0 });
			expect(first.weightStats).toEqual(statsAt(0));
			expect(stepped.weightStats).toEqual(statsAt(100 / maxIterations));
		}
	});

	it("resolves each other lane's presims once when lane 0 has one, on the worker that takes its first block", async () => {
		const requests = statWeightRequests(300);
		for (const lane of [requests.baseRequest!, ...requests.statSimRequests.flatMap(({ requestLow, requestHigh }) => [requestLow, requestHigh])]) {
			if (lane) lane.raid = Raid.create({ parties: [{ players: [{ healingModel: { hps: 0, cadenceSeconds: 2 } }] }] });
		}
		const { pool, workerPool, held } = makePool(3, requests, endAtTheCap(300));
		pool.resolvePresims.mockImplementation(async request => {
			const resolved = RaidSimRequest.clone(request);
			resolved.raid!.parties[0].players[0].healingModel!.hps = 10 + laneOf(request);
			return PresimResolveResult.create({ request: resolved, hasPresim: laneOf(request) === 0 });
		});

		await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, vi.fn(), newSignals());

		expect(pool.resolvePresims.mock.calls.map(([request]) => laneOf(request))).toEqual([0, 1, 2, 3, 4, 5]);
		for (const [request, workerIndex] of pool.resolvePresims.mock.calls.slice(1)) {
			const first = held.find(block => laneOf(block.request) === laneOf(request) && roundOf(block.request) === 0)!;
			expect(workerIndex).toBe(first.workerIndex);
		}
		for (const { request } of held) expect(request.raid!.parties[0].players[0].healingModel!.hps).toBe(10 + laneOf(request));
	});

	it('resolves nothing past lane 0 when lane 0 has nothing to presim', async () => {
		const { pool, workerPool } = makePool(3, statWeightRequests(300), endAtTheCap(300));

		await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, vi.fn(), newSignals());

		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);
	});

	it("ends with the step's failure, a block's error with its round, or the compute's error, and sends it", async () => {
		const failure = ErrorOutcome.create({ message: 'step failed' });
		const blockError = ErrorOutcome.create({ message: 'block failed' });
		const computeError = ErrorOutcome.create({ message: 'compute failed' });
		for (const [name, want] of [
			['step', failure],
			['block', blockError],
			['compute', computeError],
		] as const) {
			const { pool, workerPool } = makePool(2, statWeightRequests(300), request =>
				name === 'step' && request.round === 1
					? { failed: failure }
					: name === 'block' && request.blocks.some(({ error }) => error)
						? { failed: request.blocks.find(({ error }) => error)!.error }
						: endAtTheCap(300)(request),
			);
			if (name === 'block') pool.raidSimAsync.mockImplementationOnce(async () => RaidSimResult.create({ error: blockError }));
			if (name === 'compute') pool.statWeightCompute.mockResolvedValueOnce(StatWeightsResult.create({ error: computeError }));
			const onProgress = vi.fn();
			vi.spyOn(console, 'error').mockImplementation(() => {});

			const result = await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, onProgress, newSignals());

			expect(result.error).toEqual(want);
			expect(onProgress.mock.calls.at(-1)![0].finalWeightResult.error).toEqual(want);
			if (name !== 'compute') expect(pool.statWeightCompute).not.toHaveBeenCalled();
			vi.mocked(console.error).mockRestore();
		}
	});

	it('ends with the error of a request that cannot run, and runs no block', async () => {
		const failure = ErrorOutcome.create({ message: 'A Target ± stat weights run needs a StatWeightsTarget.ep_ci above 0, not 0.' });
		const { pool, workerPool } = makePool(2, StatWeightRequestsData.create({ error: failure }), endAtTheCap(300));
		const onProgress = vi.fn();
		vi.spyOn(console, 'error').mockImplementation(() => {});

		const result = await runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, onProgress, newSignals());

		expect(result.error).toEqual(failure);
		expect(onProgress.mock.calls.at(-1)![0].finalWeightResult.error).toEqual(failure);
		expect(pool.raidSimAsync).not.toHaveBeenCalled();
		vi.mocked(console.error).mockRestore();
	});

	it('settles on Stop with the aborted outcome and leaves no block running and nothing to compute', async () => {
		const { pool, workerPool, held } = makePool(3, statWeightRequests(1000), endAtTheCap(1000), { hold: true });
		const signals = newSignals();
		const onProgress = vi.fn();

		const running = runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, onProgress, signals);
		await vi.waitFor(() => expect(held).toHaveLength(3));
		for (const block of held.slice(0, 3)) block.end();
		await vi.waitFor(() => expect(held).toHaveLength(6));
		await signals.abort.trigger();
		const result = await running;
		await settle();

		expect(result.error?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(onProgress.mock.calls.at(-1)![0].finalWeightResult.error.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(held.every(({ ended }) => ended)).toBe(true);
		expect(pool.statWeightCompute).not.toHaveBeenCalled();
	});

	it('ends the run with the error a progress callback throws', async () => {
		const { workerPool, held } = makePool(2, statWeightRequests(1000), endAtTheCap(1000), { hold: true });
		let now = 0;
		const clock = vi.spyOn(Date, 'now').mockImplementation(() => (now += 1000));
		vi.spyOn(console, 'error').mockImplementation(() => {});
		const onProgress = vi.fn((progress: ProgressMetrics) => {
			if (!progress.finalWeightResult) throw new Error('progress failed');
		});

		const running = runConcurrentStatWeights(StatWeightsRequest.create(), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(held).toHaveLength(2));
		held[0].report(30);
		const result = await running;
		clock.mockRestore();
		vi.mocked(console.error).mockRestore();

		expect(result.error?.message).toBe('progress failed');
		expect(held.every(({ ended }) => ended)).toBe(true);
	});
});
