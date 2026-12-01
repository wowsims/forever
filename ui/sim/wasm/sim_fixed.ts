import { RaidSimRequest, RaidSimResult } from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { ROUND_BLOCK_ITERATIONS } from './rounds_constants_auto_gen';
import { runSingleSimLane } from './single_sim_lane';

/**
 * A fixed count of one request, as runFixedSim in sim/core/sim.go runs it natively on rounds.Fixed: one lane on runLanes,
 * every block of the count kept in round order and combined once at the end, so any worker count gives the same result.
 */
export const runFixedSim = (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<RaidSimResult> => {
	const count = request.simOptions!.iterations;
	return runSingleSimLane(request, workerPool, onProgress, signals, {
		maxIterations: count,
		decide: async (round, block) => {
			if (block.error) return { leave: [], end: true, projectedIterations: 0, failed: block.error };
			return { leave: [], end: (round + 1) * ROUND_BLOCK_ITERATIONS >= count, projectedIterations: count };
		},
		presimTotal: count,
	});
};
