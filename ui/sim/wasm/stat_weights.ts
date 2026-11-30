import {
	DistributionMetrics,
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimResult,
	RoundBlock,
	RoundState,
	RoundStepRequest,
	StatWeightsCalcRequest,
	StatWeightsRequest,
	StatWeightsResult,
	UnitMetrics,
} from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes } from './round_runner';
import { ROUND_BLOCK_ITERATIONS } from './rounds_constants_auto_gen';

const INT32_MAX = 2 ** 31 - 1;

const makeAndSendWeightsError = (err: string | ErrorOutcome, onProgress: WorkerProgressCallback): StatWeightsResult => {
	const errRes = StatWeightsResult.create();
	if (typeof err === 'string') {
		console.error(err);
		errRes.error = ErrorOutcome.create({ message: err });
	} else {
		if (err.message) console.error(err.message);
		errRes.error = err;
	}
	onProgress(ProgressMetrics.create({ finalWeightResult: errRes }));
	return errRes;
};

// What the stat weights rule reads of a block: the first player's per-iteration values in the five metrics and the
// chance of death, and the block's error.
const weightsBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi, chanceOfDeath } = result.raidMetrics!.parties[0].players[0];
	const values = (metric?: DistributionMetrics) => DistributionMetrics.create({ allValues: metric?.allValues });
	return RoundBlock.create({
		lane,
		player: UnitMetrics.create({ dps: values(dps), hps: values(hps), threat: values(threat), dtps: values(dtps), tmi: values(tmi), chanceOfDeath }),
	});
};

/**
 * Stat weights on two or more workers, as runStatWeights in sim/core/statweight.go runs them natively: the baseline and
 * every stat's runs as lanes of one run on runLanes, each round stepped by the stat weights rule through roundStep, and
 * the weights computed from the inputs the round that ends the run carries.
 */
export const runConcurrentStatWeights = async (
	request: StatWeightsRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<StatWeightsResult> => {
	// An error of the run ends it with its result, even when onProgress throws on the way.
	const failure = (error: string | ErrorOutcome): StatWeightsResult => {
		try {
			return makeAndSendWeightsError(error, onProgress);
		} catch {
			return StatWeightsResult.create({ error: typeof error === 'string' ? ErrorOutcome.create({ message: error }) : error });
		}
	};

	const requests = await workerPool.statWeightRequests(request);
	if (signals.abort.isTriggered()) return failure(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }));
	const rule = requests.rule!;
	// The rule's lane order: the baseline, then each stat's run below the baseline where it has one and its run above.
	const lanes = [
		requests.baseRequest!,
		...requests.statSimRequests.flatMap(({ requestLow, requestHigh }) => (requestLow ? [requestLow, requestHigh!] : [requestHigh!])),
	];
	let state: RoundState | undefined;
	let calc: StatWeightsCalcRequest | undefined;
	let stepped = false;
	let precisionError = 0;

	const step = async (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		const result = await workerPool.roundStep(
			RoundStepRequest.create({ rule, state, round, live: [...live], blocks: blocks.map((block, i) => weightsBlockOf(live[i], block)) }),
			workerIndex,
		);
		if (result.failed) return { leave: [], end: true, projectedIterations: 0, failed: result.failed };
		state = result.state;
		calc = result.weightsCalc;
		stepped = true;
		precisionError = result.error;
		return { leave: result.leave, end: result.end, projectedIterations: Number(result.projectedIterations) };
	};

	// Until the first round is stepped, a Target ± run's total is the cap, the int32 range without a Max, so the run
	// reports its count with no total. Past the int32 range both counts scale by one factor, as statWeightProgressCounts
	// in sim/core/statweight.go scales them.
	const iterationCounts = (completed: number, total: number) => {
		if (rule.weights?.target && !stepped) return { completedIterations: Math.min(completed, INT32_MAX), totalIterations: 0 };
		if (total <= INT32_MAX) return { completedIterations: completed, totalIterations: total };
		return { completedIterations: Math.trunc((completed * INT32_MAX) / total), totalIterations: INT32_MAX };
	};

	const failed = await runLanes(
		{
			lanes,
			blockIterations: ROUND_BLOCK_ITERATIONS,
			maxIterations: rule.maxIterations,
			// Every lane at the cap, the most the run can reach.
			projectedIterations: lanes.length * rule.maxIterations,
			step,
			onProgress: ({ completed, total, lanesDone, lanes }) =>
				onProgress(
					ProgressMetrics.create({
						...iterationCounts(completed, total),
						completedSims: lanesDone,
						totalSims: lanes,
						precisionError,
						precisionTarget: rule.weights?.target?.epCi ?? 0,
					}),
				),
		},
		workerPool,
		signals,
	);
	if (failed) return failure(failed);
	if (!calc) return failure('The run ended with no weights to compute.');

	try {
		const result = await workerPool.statWeightCompute(calc);
		if (result.error) return failure(result.error);
		onProgress(ProgressMetrics.create({ finalWeightResult: result }));
		return result;
	} catch (error) {
		return failure(messageOf(error));
	}
};
