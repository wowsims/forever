import { PresimResolveResult, RaidSimRequest, RaidSimResult, SimOptions } from '@generated/proto/api';
import { Encounter } from '@generated/proto/common';
import { describe, expect, it, vi } from 'vitest';

import { newSignals } from '../sim_signal_manager';
import type { WorkerPool } from '../workers/worker_pool';
import { type LanesRun, runLanes } from './round_runner';

const laneRequest = (lane: number) =>
	RaidSimRequest.create({
		requestId: 'run',
		encounter: Encounter.create({ duration: 100 + lane }),
		simOptions: SimOptions.create({ iterations: 12_500, randomSeed: 77n }),
	});

// A pool that ends every block on the next tick and records it as sent. Its presim marks a lane's request by raising
// its duration by 1,000, and says a presim ran when `presims` is on.
const makePool = (presims: boolean) => {
	const sent: Uint8Array[] = [];
	const resolved: number[] = [];
	const pool = {
		getNumWorkers: () => 3,
		resolvePresims: vi.fn(async (request: RaidSimRequest) => {
			resolved.push(request.encounter!.duration);
			const presimmed = presims ? { ...request, encounter: { ...request.encounter!, duration: request.encounter!.duration + 1000 } } : request;
			return PresimResolveResult.create({ request: presimmed, hasPresim: presims });
		}),
		raidSimAsync: vi.fn(async (request: RaidSimRequest) => {
			sent.push(RaidSimRequest.toBinary({ ...request, requestId: '' }));
			await new Promise(resolve => setTimeout(resolve));
			return RaidSimResult.create({ iterationsDone: request.simOptions!.iterations, firstIterationDuration: request.encounter!.duration });
		}),
	};
	return { workerPool: pool as unknown as WorkerPool, sent, resolved };
};

const sortedHex = (blocks: Uint8Array[]) => blocks.map(block => Buffer.from(block).toString('hex')).sort();

describe('runLanes with lanes built when a block is sent', () => {
	it.each([false, true])('sends the blocks the same lanes given up front send, presims %s', async presims => {
		const runOf = (lazy: boolean): LanesRun => ({
			...(lazy ? { laneCount: 4, laneRequest: laneRequest } : { lanes: [0, 1, 2, 3].map(laneRequest) }),
			blockIterations: 100,
			maxIterations: 300,
			projectedIterations: 1200,
			step: async () => ({ leave: [], end: false, projectedIterations: 0 }),
			onProgress: () => {},
		});
		const eager = makePool(presims);
		const lazy = makePool(presims);
		const lazyRequests = vi.fn(laneRequest);

		expect(await runLanes(runOf(false), eager.workerPool, newSignals())).toBeUndefined();
		expect(await runLanes({ ...runOf(true), laneRequest: lazyRequests }, lazy.workerPool, newSignals())).toBeUndefined();

		expect(lazy.sent).toHaveLength(12);
		expect(sortedHex(lazy.sent)).toEqual(sortedHex(eager.sent));
		expect(lazy.resolved.sort()).toEqual(eager.resolved.sort());
		// Lane 0 once for the run, a presimmed lane once for its presim, and every other block once as it is sent.
		expect(lazyRequests).toHaveBeenCalledTimes(presims ? 1 + 3 : 1 + 9);
	});

	it('steps a round with what take keeps of each block', async () => {
		const { workerPool } = makePool(false);
		const kept: number[][] = [];
		await runLanes(
			{
				laneCount: 2,
				laneRequest,
				take: (lane, result) => RaidSimResult.create({ firstIterationDuration: lane + result.firstIterationDuration * 0 }),
				blockIterations: 100,
				maxIterations: 100,
				projectedIterations: 200,
				step: async (_round, _live, blocks) => {
					kept.push(blocks.map(block => block.firstIterationDuration));
					return { leave: [], end: true, projectedIterations: 0 };
				},
				onProgress: () => {},
			},
			workerPool,
			newSignals(),
		);
		expect(kept).toEqual([[0, 1]]);
	});
});
