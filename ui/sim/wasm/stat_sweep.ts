import {
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimResult,
	RoundState,
	RoundStepRequest,
	StatSweepRequest,
	StatSweepResult,
} from '@generated/proto/api';

import { statSweepTargeted } from '../settings/precision';
import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { int32Counts, LanesDecision, messageOf, runLanes, valuesBlockOf } from './round_runner';

/**
 * One stat's sweep on two or more workers, as runStatSweep in sim/core/statsweep.go runs it natively: the steps as lanes
 * of one run on runLanes, each round stepped by the stat sweep rule through roundStep. Each progress message and the
 * result carry the lanes Go reported as left, an aborted run's included.
 */
export const runConcurrentStatSweep = async (
	request: StatSweepRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<StatSweepResult> => {
	let lanes: StatSweepResult['lanes'] = [];
	// The run ends with the lanes that left, an error's included, even when onProgress throws on the way.
	const finish = (error?: ErrorOutcome): StatSweepResult => {
		const result = StatSweepResult.create({ lanes, error });
		try {
			onProgress(ProgressMetrics.create({ finalSweepResult: result }));
		} catch (thrown) {
			console.error(thrown);
		}
		return result;
	};

	let data;
	try {
		data = await workerPool.statSweepRequests(request);
	} catch (error) {
		return finish(ErrorOutcome.create({ message: messageOf(error) }));
	}
	if (data.error) return finish(data.error);
	if (signals.abort.isTriggered()) return finish(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }));
	const rule = data.rule!;
	let state: RoundState | undefined;
	let precisionError = 0;

	const step = async (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		const result = await workerPool.roundStep(
			RoundStepRequest.create({ rule, state, round, live: [...live], blocks: blocks.map((block, i) => valuesBlockOf(live[i], block)) }),
			workerIndex,
		);
		if (result.failed) return { leave: [], end: true, projectedIterations: 0, failed: result.failed };
		state = result.state;
		lanes = result.sweep?.lanes ?? lanes;
		precisionError = result.error;
		return { leave: result.leave, end: result.end, projectedIterations: Number(result.projectedIterations) };
	};

	const failed = await runLanes(
		{
			laneCount: data.lanes.length,
			laneRequest: lane => data.lanes[lane],
			maxIterations: rule.maxIterations,
			// Every lane at the cap, the most the run can reach.
			projectedIterations: data.lanes.length * rule.maxIterations,
			step,
			onProgress: ({ completed, total, lanesDone, lanes: laneCount }) =>
				onProgress(
					ProgressMetrics.create({
						...int32Counts(completed, total, statSweepTargeted(request) && !state),
						completedSims: lanesDone,
						totalSims: laneCount,
						sweepLanes: StatSweepResult.create({ lanes }),
						precisionError,
						precisionTarget: rule.sweep!.targetCi,
					}),
				),
		},
		workerPool,
		signals,
	);
	return finish(failed);
};
