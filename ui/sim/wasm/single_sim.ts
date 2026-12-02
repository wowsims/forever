import {
	ErrorOutcome,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationAddRequest,
	RaidSimResultCombinationCloseRequest,
	RaidSimResultCombinationOpenRequest,
} from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import { NO_SUMS, type Sums } from '../utils/sums';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes, sendErrorResult } from './round_runner';

// The worker that holds the combination session. A resize never removes worker 0.
const COMBINER_WORKER = 0;

/** What a single sim runs its one lane with, as singleSimOptions in sim/core/sim.go. */
interface SingleSimOptions {
	maxIterations: number;
	blockIterations?: number;
	/** Decides round `round` from its block, which holds no error; the lane combines the block unless the decision fails. */
	decide: (round: number, block: RaidSimResult, workerIndex: number) => Promise<LanesDecision>;
	/** The total the presim's messages show. */
	presimTotal: number;
	forecast?: (dps: Sums, hps: Sums) => number;
	/** The ± the last decision left and the target; none for a count. */
	precision?: () => { precisionError: number; precisionTarget: number };
}

/**
 * One request as the one lane of a run on runLanes, as runSingleSim in sim/core/sim.go runs it natively: each
 * decided round's block goes to a combination session that worker 0 holds for the run, and close returns the result.
 */
export const runSingleSim = async (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
	options: SingleSimOptions,
): Promise<RaidSimResult> => {
	const failure = (error: string | ErrorOutcome): RaidSimResult =>
		sendErrorResult(
			error,
			onProgress,
			error => RaidSimResult.create({ error }),
			finalRaidResult => ProgressMetrics.create({ finalRaidResult }),
		);
	const { maxIterations, precision } = options;
	// For display in the progress only, as decidedBlock in sim/core/sim.go: the raid's DPS and HPS averages.
	const decided: { dps: number; hps: number; iterations: number }[] = [];
	// The decided rounds' averages, with the blocks counted past them, summed in the order averages in sim/core/sim.go
	// sums them.
	const averages = (pendingDps = NO_SUMS, pendingHps = NO_SUMS) => {
		let iterations = pendingDps.n;
		let dps = pendingDps.sum;
		let hps = pendingHps.sum;
		for (const block of decided) {
			dps += block.dps * block.iterations;
			hps += block.hps * block.iterations;
			iterations += block.iterations;
		}
		return iterations ? { dps: dps / iterations, hps: hps / iterations } : { dps: 0, hps: 0 };
	};

	let session: string;
	try {
		({ session } = await workerPool.raidSimResultCombinationOpen(
			RaidSimResultCombinationOpenRequest.create({ debug: request.simOptions!.debug }),
			COMBINER_WORKER,
		));
	} catch (error) {
		return failure(messageOf(error));
	}
	// A block is sent as its round is decided and its answer is not awaited, as the session's worker answers between
	// blocks of its own. The sends keep block order; the first error ends the run.
	let addError: ErrorOutcome | undefined;
	let answered = Promise.resolve();
	const add = (result: RaidSimResult) => {
		// A literal: create would copy the block.
		const added: RaidSimResultCombinationAddRequest = { session, result };
		const answer = workerPool.raidSimResultCombinationAdd(added, COMBINER_WORKER).then(
			({ error }) => error,
			error => ErrorOutcome.create({ message: messageOf(error) }),
		);
		answered = answered.then(async () => {
			addError ??= await answer;
		});
	};

	const decide = async (round: number, _live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		if (addError) return { leave: [], end: true, projectedIterations: 0, error: addError };
		const [block] = blocks;
		const decision = await options.decide(round, block, workerIndex);
		if (decision.error) return decision;
		add(block);
		decided.push({ dps: block.raidMetrics!.dps!.avg, hps: block.raidMetrics!.hps!.avg, iterations: block.iterationsDone });
		return decision;
	};

	let closed = false;
	try {
		const error = await runLanes(
			{
				laneCount: 1,
				laneRequest: () => request,
				maxIterations,
				blockIterations: options.blockIterations,
				extract: (_, result) => result,
				// The cap: a fraction the blocks report against a lower total before the first decision would hold.
				initialTotal: maxIterations,
				decide,
				onPresim: presimRunning => onProgress(ProgressMetrics.create({ totalIterations: options.presimTotal, presimRunning })),
				forecast: options.forecast,
				// From the first block's count on. Until a round is decided a Target ± run has no ±, which reads 0, and its
				// total is the cap until the blocks' spread forecasts it, which projectedIterations then says. The averages read
				// every block counted, so they hold where the first rounds are decided behind many blocks.
				onProgress: ({ completed, total, lanesDone, lanes, pendingDps, pendingHps, isForecast, projected }) =>
					onProgress(
						ProgressMetrics.create({
							totalIterations: total,
							completedIterations: completed,
							completedSims: lanesDone,
							totalSims: lanes,
							projectedIterations: isForecast ? projected : 0,
							...averages(pendingDps, pendingHps),
							...precision?.(),
						}),
					),
			},
			workerPool,
			signals,
		);
		if (error) return failure(error);
		await answered;
		if (addError) return failure(addError);

		closed = true;
		const result = await workerPool.raidSimResultCombinationClose(RaidSimResultCombinationCloseRequest.create({ session }), COMBINER_WORKER);
		if (result.error) return failure(result.error);
		const finalPrecision = precision?.();
		if (finalPrecision) result.errorPct = finalPrecision.precisionError;
		onProgress(
			ProgressMetrics.create({
				totalIterations: result.iterationsDone,
				completedIterations: result.iterationsDone,
				...averages(),
				...finalPrecision,
				finalRaidResult: result,
			}),
		);
		return result;
	} catch (error) {
		return failure(messageOf(error));
	} finally {
		if (!closed)
			workerPool.raidSimResultCombinationClose(RaidSimResultCombinationCloseRequest.create({ session, drop: true }), COMBINER_WORKER).catch(noop);
	}
};
