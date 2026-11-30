import {
	DistributionMetrics,
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimResult,
	RoundBlock,
	RoundState,
	RoundStepRequest,
	StatSweepRequest,
	StatSweepResult,
	UnitMetrics,
} from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes } from './round_runner';
import { ROUND_BLOCK_ITERATIONS } from './rounds_constants_auto_gen';

const INT32_MAX = 2 ** 31 - 1;

// What the stat sweep rule reads of a block: the first player's per-iteration values in the five metrics, and the
// block's error.
const sweepBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi } = result.raidMetrics!.parties[0].players[0];
	const values = (metric?: DistributionMetrics) => DistributionMetrics.create({ allValues: metric?.allValues });
	return RoundBlock.create({
		lane,
		player: UnitMetrics.create({ dps: values(dps), hps: values(hps), threat: values(threat), dtps: values(dtps), tmi: values(tmi) }),
	});
};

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
			RoundStepRequest.create({ rule, state, round, live: [...live], blocks: blocks.map((block, i) => sweepBlockOf(live[i], block)) }),
			workerIndex,
		);
		if (result.failed) return { leave: [], end: true, projectedIterations: 0, failed: result.failed };
		state = result.state;
		lanes = result.sweep?.lanes ?? lanes;
		precisionError = result.error;
		return { leave: result.leave, end: result.end, projectedIterations: Number(result.projectedIterations) };
	};

	// Until the first round is stepped, a Target ± run's total is the cap, the int32 range without a Max, so the run
	// reports its count with no total. Past the int32 range both counts scale by one factor, as statWeightProgressCounts
	// in sim/core/statweight.go scales them.
	const iterationCounts = (completed: number, total: number) => {
		if (rule.sweep!.targetCi > 0 && !state) return { completedIterations: Math.min(completed, INT32_MAX), totalIterations: 0 };
		if (total <= INT32_MAX) return { completedIterations: completed, totalIterations: total };
		return { completedIterations: Math.trunc((completed * INT32_MAX) / total), totalIterations: INT32_MAX };
	};

	const failed = await runLanes(
		{
			lanes: data.lanes,
			blockIterations: ROUND_BLOCK_ITERATIONS,
			maxIterations: rule.maxIterations,
			// Every lane at the cap, the most the run can reach.
			projectedIterations: data.lanes.length * rule.maxIterations,
			step,
			onProgress: ({ completed, total, lanesDone, lanes: laneCount }) =>
				onProgress(
					ProgressMetrics.create({
						...iterationCounts(completed, total),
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
