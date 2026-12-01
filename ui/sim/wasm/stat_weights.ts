import {
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimResult,
	RoundState,
	RoundStepRequest,
	StatWeightsCalcRequest,
	StatWeightsRequest,
	StatWeightsResult,
	StatWeightsStatProgress,
} from '@generated/proto/api';

import { statWeightsTargeted } from '../settings/precision';
import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { int32Counts, LanesDecision, messageOf, runLanes, valuesBlockOf } from './round_runner';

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
	if (requests.error) return failure(requests.error);
	if (signals.abort.isTriggered()) return failure(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }));
	const rule = requests.rule!;
	// The rule's lane order: the baseline, then each stat's run below the baseline where it has one and its run above.
	const lanes = [
		requests.baseRequest!,
		...requests.statSimRequests.flatMap(({ requestLow, requestHigh }) => (requestLow ? [requestLow, requestHigh!] : [requestHigh!])),
	];
	let state: RoundState | undefined;
	let calc: StatWeightsCalcRequest | undefined;
	let precisionError = 0;
	// Every stat as the last step left it, as the native run's progress names them: at no progress before the first.
	let weightStats = rule.weights!.stats.map(({ unitStat }) => StatWeightsStatProgress.create({ unitStat }));

	const step = async (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		const result = await workerPool.roundStep(
			RoundStepRequest.create({ rule, state, round, live: [...live], blocks: blocks.map((block, i) => valuesBlockOf(live[i], block)) }),
			workerIndex,
		);
		if (result.failed) return { leave: [], end: true, projectedIterations: 0, failed: result.failed };
		state = result.state;
		calc = result.weightsCalc;
		precisionError = result.error;
		weightStats = result.weightStats;
		return { leave: result.leave, end: result.end, projectedIterations: Number(result.projectedIterations) };
	};

	const failed = await runLanes(
		{
			laneCount: lanes.length,
			laneRequest: lane => lanes[lane],
			maxIterations: rule.maxIterations,
			// Every lane at the cap, the most the run can reach.
			projectedIterations: lanes.length * rule.maxIterations,
			step,
			onProgress: ({ completed, total, lanesDone, lanes }) =>
				onProgress(
					ProgressMetrics.create({
						...int32Counts(completed, total, statWeightsTargeted(request) && !state),
						completedSims: lanesDone,
						totalSims: lanes,
						precisionError,
						precisionTarget: rule.weights?.target?.epCi ?? 0,
						weightStats,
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
