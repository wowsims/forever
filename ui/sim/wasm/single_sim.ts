import {
	ErrorOutcome,
	PrecisionMetric,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
	RoundBlock,
	RoundRule,
	RoundState,
	RoundStepRequest,
	type SimPrecision,
	UnitMetrics,
} from '@generated/proto/api';

import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { LanesDecision, messageOf, runLanes, type Sums } from './round_runner';
import { ROUND_AHEAD_FLOOR_ITERATIONS, ROUND_BLOCK_ITERATIONS, ROUND_FLOOR_ITERATIONS, ROUND_Z95 } from './rounds_constants_auto_gen';
import { makeAndSendRaidSimError } from './sim';

// The metrics a rule reads of a block, and the block's error.
const roundBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi, chanceOfDeath } = result.raidMetrics!.parties[0].players[0];
	return RoundBlock.create({ lane, player: UnitMetrics.create({ dps, hps, threat, dtps, tmi, chanceOfDeath }) });
};

const NO_SUMS: Sums = { n: 0, sum: 0, sumSq: 0 };

/**
 * The run's total as the blocks that have reported forecast it before a round is stepped, as Single.ProjectAhead in
 * sim/core/rounds/single.go does natively: the rule's projection over the raid's DPS or HPS sums, held between the
 * floor and the cap. 0 for no forecast: under the ahead floor, with no spread, or for a metric the blocks do not report
 * while they run. It sizes the bar only; Go decides every round.
 */
export const projectAhead = ({ targetErrorPct, metric }: SimPrecision, maxIterations: number, dps: Sums, hps: Sums): number => {
	if (metric !== PrecisionMetric.PrecisionMetricDps && metric !== PrecisionMetric.PrecisionMetricHps) return 0;
	const { n, sum, sumSq } = metric === PrecisionMetric.PrecisionMetricDps ? dps : hps;
	if (n < ROUND_AHEAD_FLOOR_ITERATIONS) return 0;
	const mean = sum / n;
	const stdev = Math.sqrt(Math.max(0, sumSq / n - mean * mean));
	if (!(mean > 0 && stdev > 0)) return 0;
	const ratio = (((ROUND_Z95 * stdev) / Math.sqrt(n) / mean) * 100) / targetErrorPct;
	const needed = Math.ceil(n * ratio * ratio);
	const projected = Math.min(Math.ceil(needed / ROUND_BLOCK_ITERATIONS) * ROUND_BLOCK_ITERATIONS, maxIterations);
	return Math.min(Math.max(ROUND_FLOOR_ITERATIONS, projected), maxIterations);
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
	// The stepped rounds' averages, with the blocks counted past them.
	const averages = (aheadDps = NO_SUMS, aheadHps = NO_SUMS) => {
		const n = iterations + aheadDps.n;
		return n ? { dps: (dpsSum + aheadDps.sum) / n, hps: (hpsSum + aheadHps.sum) / n } : { dps: 0, hps: 0 };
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
			projectAhead: (dps, hps) => projectAhead(precision!, maxIterations, dps, hps),
			// From the first block's count on. Until a round is stepped there is no ±, which reads 0, and the total is
			// the cap until the blocks' spread forecasts it, which projectedIterations then says. The averages read every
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
