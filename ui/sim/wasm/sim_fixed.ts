import { RaidSimRequest, RaidSimResult } from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { runSingleSimLane } from './single_sim_lane';

/**
 * A fixed count of one request, as runFixedSim in sim/core/sim.go runs it natively on rounds.Fixed: one lane on runLanes
 * in one block per worker, the count split evenly and the last block shorter where it does not divide, every block kept
 * in round order and combined once at the end.
 */
export const runFixedSim = (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<RaidSimResult> => {
	const count = request.simOptions!.iterations;
	const blockIterations = Math.ceil(count / workerPool.getNumWorkers());
	return runSingleSimLane(request, workerPool, onProgress, signals, {
		maxIterations: count,
		blockIterations,
		decide: async (round, block) => {
			if (block.error) return { leave: [], end: true, projectedIterations: 0, failed: block.error };
			return { leave: [], end: (round + 1) * blockIterations >= count, projectedIterations: count };
		},
		presimTotal: count,
	});
};
