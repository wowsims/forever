import { ErrorOutcome, ProgressMetrics, RaidSimRequest, RaidSimResult, RaidSimResultCombinationRequest } from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { NO_SUMS, type Sums } from '../utils/sums';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes, sendErrorResult } from './round_runner';

/** What a single sim runs its one lane with, as singleSimLane in sim/core/sim.go. */
interface SingleSimLane {
	maxIterations: number;
	blockIterations?: number;
	/** Decides round `round` from its block, which holds no error; the lane keeps the block unless the decision fails. */
	decide: (round: number, block: RaidSimResult, workerIndex: number) => Promise<LanesDecision>;
	/** The total the presim's messages show. */
	presimTotal: number;
	projectAhead?: (dps: Sums, hps: Sums) => number;
	/** The ± the last step left and the target; none for a count. */
	precision?: () => { precisionError: number; precisionTarget: number };
}

/**
 * One request as the one lane of a run on runLanes, its blocks combined once at the end, as runSingleSimLane in
 * sim/core/sim.go runs it natively.
 */
export const runSingleSimLane = async (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
	lane: SingleSimLane,
): Promise<RaidSimResult> => {
	const failure = (error: string | ErrorOutcome): RaidSimResult =>
		sendErrorResult(
			error,
			onProgress,
			error => RaidSimResult.create({ error }),
			finalRaidResult => ProgressMetrics.create({ finalRaidResult }),
		);
	const { maxIterations, precision } = lane;
	const { debug } = request.simOptions!;
	const results: RaidSimResult[] = [];
	// For display in the progress only; the rule reads the blocks.
	let iterations = 0;
	let dpsSum = 0;
	let hpsSum = 0;
	// The stepped rounds' averages, with the blocks counted past them.
	const averages = (aheadDps = NO_SUMS, aheadHps = NO_SUMS) => {
		const n = iterations + aheadDps.n;
		return n ? { dps: (dpsSum + aheadDps.sum) / n, hps: (hpsSum + aheadHps.sum) / n } : { dps: 0, hps: 0 };
	};

	const step = async (round: number, _live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		const [block] = blocks;
		const decision = await lane.decide(round, block, workerIndex);
		if (decision.failed) return decision;
		results.push(block);
		iterations += block.iterationsDone;
		dpsSum += block.raidMetrics!.dps!.avg * block.iterationsDone;
		hpsSum += block.raidMetrics!.hps!.avg * block.iterationsDone;
		return decision;
	};

	const failed = await runLanes(
		{
			laneCount: 1,
			laneRequest: () => request,
			maxIterations,
			blockIterations: lane.blockIterations,
			extract: (_, result) => result,
			// The cap: a fraction the blocks report against a lower total before the first step would hold.
			projectedIterations: maxIterations,
			step,
			onPresim: presimRunning => onProgress(ProgressMetrics.create({ totalIterations: lane.presimTotal, presimRunning })),
			projectAhead: lane.projectAhead,
			// From the first block's count on. Until a round is stepped a Target ± run has no ±, which reads 0, and its total
			// is the cap until the blocks' spread forecasts it, which projectedIterations then says. The averages read every
			// block counted, so they hold where the first rounds are stepped behind many blocks.
			onProgress: ({ completed, total, lanesDone, lanes, aheadDps, aheadHps, forecast, projected }) =>
				onProgress(
					ProgressMetrics.create({
						totalIterations: total,
						completedIterations: completed,
						completedSims: lanesDone,
						totalSims: lanes,
						projectedIterations: forecast ? projected : 0,
						...averages(aheadDps, aheadHps),
						...precision?.(),
					}),
				),
		},
		workerPool,
		signals,
	);
	if (failed) return failure(failed);

	try {
		const result = await workerPool.raidSimResultCombination(RaidSimResultCombinationRequest.create({ results, debug }));
		if (result.error) return failure(result.error);
		const stepped = precision?.();
		if (stepped) result.errorPct = stepped.precisionError;
		onProgress(
			ProgressMetrics.create({
				totalIterations: result.iterationsDone,
				completedIterations: result.iterationsDone,
				...averages(),
				...stepped,
				finalRaidResult: result,
			}),
		);
		return result;
	} catch (error) {
		return failure(messageOf(error));
	}
};
