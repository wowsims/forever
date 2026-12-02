import {
	ErrorOutcomeType,
	PresimResolveResult,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RoundState,
	RoundStepRequest,
	RoundStepResult,
	SimOptions,
	SimPrecision,
} from '@generated/proto/api';
import type { HealingModel } from '@generated/proto/common';
import { heldBlockPool, settle } from '@testing/sim/held_blocks';
import { describe, expect, it, vi } from 'vitest';

import { newSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import type { WorkerPool } from '../workers/worker_pool';
import { runFixedSim } from './sim_fixed';
import { runPrecisionTargetSim } from './sim_precision_target';

// A block's result: the raid's DPS and HPS and the player's DPS are its seed in every iteration.
const blockResult = (request: RaidSimRequest) => {
	const seed = Number(request.simOptions!.randomSeed);
	const n = request.simOptions!.iterations;
	const metric = { avg: seed, aggregatorData: { n, sumSq: seed * seed * n } };
	return RaidSimResult.create({ iterationsDone: n, raidMetrics: { dps: metric, hps: metric, parties: [{ players: [{ dps: metric }] }] } });
};

// Blocks that end when the test ends them, under a rule that never ends the run.
const makePool = (workers: number) => {
	const blocks = heldBlockPool(workers, { result: blockResult });
	const pool = {
		...blocks.pool,
		roundStep: vi.fn(async ({ round }: RoundStepRequest, _workerIndex?: number) =>
			RoundStepResult.create({ state: RoundState.create({ rounds: round + 1 }) }),
		),
		raidSimResultCombination: vi.fn(async () => RaidSimResult.create()),
	};
	return { ...blocks, pool, workerPool: pool as unknown as WorkerPool };
};

// Each run announces its presim against its total: the fixed run's count, the target's floor of 1,000 below its cap.
describe.each([
	['fixed', runFixedSim, SimOptions.create({ iterations: 500, randomSeed: 1000n }), 500],
	[
		'target',
		runPrecisionTargetSim,
		SimOptions.create({ iterations: 10_000, randomSeed: 1000n, precision: SimPrecision.create({ targetErrorPct: 0.1 }) }),
		1000,
	],
] as const)('the %s single sim', (_name, runSim, simOptions, presimTotal) => {
	const request = (healingModel?: Partial<HealingModel>) =>
		RaidSimRequest.create({ requestId: 'run', simOptions, raid: healingModel ? { parties: [{ players: [{ healingModel }] }] } : undefined });

	it('aborts the blocks in flight on abort, and combines nothing', async () => {
		const { pool, workerPool, held, aborted } = makePool(4);
		const signals = newSignals();

		const run = runSim(request(), workerPool, noop, signals);
		await vi.waitFor(() => expect(held).toHaveLength(4));
		held[0].end();
		await settle();
		await signals.abort.trigger();
		const result = await run;

		expect(result.error?.type).toBe(ErrorOutcomeType.ErrorOutcomeAborted);
		expect(aborted.sort()).toEqual(
			held
				.filter(({ ended }) => !ended)
				.map(({ request }) => request.requestId)
				.sort(),
		);
		expect(pool.raidSimResultCombination).not.toHaveBeenCalled();
	});

	it('resolves the presim once while announcing it, and announces none for a model already presimmed or a request with none', async () => {
		const { pool, workerPool, held } = makePool(2);
		let answer!: () => void;
		pool.resolvePresims.mockImplementationOnce(
			request => new Promise(resolve => (answer = () => resolve(PresimResolveResult.create({ request, hasPresim: true })))),
		);
		const onProgress = vi.fn();

		runSim(request({ hps: 0, cadenceSeconds: 2 }), workerPool, onProgress, newSignals());
		await vi.waitFor(() => expect(pool.resolvePresims).toHaveBeenCalledTimes(1));
		expect(onProgress.mock.calls.map(([pm]) => pm)).toEqual([ProgressMetrics.create({ totalIterations: presimTotal, presimRunning: true })]);
		answer();
		await vi.waitFor(() => expect(held).toHaveLength(2));
		expect(onProgress.mock.calls.map(([pm]) => pm)).toEqual([
			ProgressMetrics.create({ totalIterations: presimTotal, presimRunning: true }),
			ProgressMetrics.create({ totalIterations: presimTotal, presimRunning: false }),
		]);
		expect(pool.resolvePresims).toHaveBeenCalledTimes(1);

		for (const quiet of [request({ hps: 0, cadenceSeconds: 2, presimmed: true }), request()]) {
			const other = makePool(2);
			const otherProgress = vi.fn();
			runSim(quiet, other.workerPool, otherProgress, newSignals());
			await vi.waitFor(() => expect(other.held).toHaveLength(2));
			expect(otherProgress).not.toHaveBeenCalled();
		}
	});
});
