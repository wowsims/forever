import {
	ErrorOutcome,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
	RoundBlock,
	RoundRule,
	RoundState,
	RoundStepRequest,
	UnitMetrics,
} from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes } from './round_runner';
import { ROUND_FLOOR_ITERATIONS } from './rounds_constants_auto_gen';
import { makeAndSendRaidSimError } from './sim';

// The metrics a rule reads of a block, and the block's error.
const roundBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi, chanceOfDeath } = result.raidMetrics!.parties[0].players[0];
	return RoundBlock.create({ lane, player: UnitMetrics.create({ dps, hps, threat, dtps, tmi, chanceOfDeath }) });
};

/**
 * A Target ± run of one request, as runSimTarget in sim/core/sim.go runs it natively: one lane on runLanes, each
 * round stepped by the single sim's rule through roundStep, and the blocks of the stepped rounds combined once at the
 * stop.
 */
export const runSingleSim = async (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<RaidSimResult> => {
	// Every error ends the run with its result, even when onProgress throws on the way.
	const failure = (error: string | ErrorOutcome): RaidSimResult => {
		try {
			return makeAndSendRaidSimError(error, onProgress);
		} catch {
			return RaidSimResult.create({ error: typeof error === 'string' ? ErrorOutcome.create({ message: error }) : error });
		}
	};
	const { iterations: maxIterations, precision, debug } = request.simOptions!;
	const rule = RoundRule.create({ maxIterations, sim: precision });
	const results: RaidSimResult[] = [];
	let state: RoundState | undefined;
	let errorPct = 0;
	// For display in the progress only; the rule reads the blocks.
	let iterations = 0;
	let dpsSum = 0;
	let hpsSum = 0;
	// The stepped rounds' averages, with those of `ahead` iterations of blocks counted past them.
	const averages = (ahead = 0, aheadDps = 0, aheadHps = 0) => {
		const n = iterations + ahead;
		return n ? { dps: (dpsSum + aheadDps * ahead) / n, hps: (hpsSum + aheadHps * ahead) / n } : { dps: 0, hps: 0 };
	};

	const step = async (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number): Promise<LanesDecision> => {
		const stepped = await workerPool.roundStep(
			RoundStepRequest.create({ rule, state, round, live: [...live], blocks: blocks.map((block, i) => roundBlockOf(live[i], block)) }),
			workerIndex,
		);
		if (stepped.failed) return { leave: [], end: true, projectedIterations: 0, failed: stepped.failed };
		const [block] = blocks;
		results.push(block);
		iterations += block.iterationsDone;
		dpsSum += block.raidMetrics!.dps!.avg * block.iterationsDone;
		hpsSum += block.raidMetrics!.hps!.avg * block.iterationsDone;
		state = stepped.state;
		errorPct = stepped.error;
		return { leave: stepped.leave, end: stepped.end, projectedIterations: Number(stepped.projectedIterations) };
	};

	const failed = await runLanes(
		{
			laneCount: 1,
			laneRequest: () => request,
			maxIterations,
			// The cap: a fraction the blocks report against a lower total before the first step would hold.
			projectedIterations: maxIterations,
			step,
			onPresim: presimRunning => onProgress(ProgressMetrics.create({ totalIterations: Math.min(ROUND_FLOOR_ITERATIONS, maxIterations), presimRunning })),
			// From the first block's count on. Until a round is stepped there is no ±, which reads 0. The averages read
			// every block counted, so they hold where the first rounds are stepped behind many blocks.
			onProgress: ({ completed, total, lanesDone, lanes, ahead, aheadDps, aheadHps }) =>
				onProgress(
					ProgressMetrics.create({
						totalIterations: total,
						completedIterations: completed,
						completedSims: lanesDone,
						totalSims: lanes,
						...averages(ahead, aheadDps, aheadHps),
						precisionError: errorPct,
						precisionTarget: precision!.targetErrorPct,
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
		result.errorPct = errorPct;
		onProgress(
			ProgressMetrics.create({
				totalIterations: result.iterationsDone,
				completedIterations: result.iterationsDone,
				...averages(),
				precisionError: errorPct,
				precisionTarget: precision!.targetErrorPct,
				finalRaidResult: result,
			}),
		);
		return result;
	} catch (error) {
		return failure(messageOf(error));
	}
};
