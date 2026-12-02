import {
	PrecisionMetric,
	RaidSimRequest,
	RaidSimResult,
	RoundBlock,
	RoundRule,
	RoundState,
	RoundStepRequest,
	type SimPrecision,
	UnitMetrics,
} from '@generated/proto/api';

import { simTargetCap } from '../settings/precision';
import { SimSignals } from '../sim_signal_manager';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { type Sums } from './round_runner';
import { ROUND_AHEAD_FLOOR_ITERATIONS, ROUND_BLOCK_ITERATIONS, ROUND_FLOOR_ITERATIONS, ROUND_Z95 } from './rounds_constants_auto_gen';
import { runSingleSimLane } from './single_sim_lane';

// The metrics a rule reads of a block, and the block's error.
const roundBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi, chanceOfDeath } = result.raidMetrics!.parties[0].players[0];
	return RoundBlock.create({ lane, player: UnitMetrics.create({ dps, hps, threat, dtps, tmi, chanceOfDeath }) });
};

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
 * A Target ± run of one request, as runPrecisionTargetSim in sim/core/sim.go runs it natively: one lane on runLanes,
 * each round stepped by the single sim's rule through roundStep, and the blocks of the stepped rounds combined once at
 * the stop.
 */
export const runPrecisionTargetSim = (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<RaidSimResult> => {
	const { precision } = request.simOptions!;
	// A target that cannot run goes whole to one worker, whose sim refuses it before any work, with its own message.
	if (!(precision!.targetErrorPct > 0)) return workerPool.raidSimAsync(request, onProgress, signals);
	const maxIterations = simTargetCap(request.simOptions!);
	const rule = RoundRule.create({ maxIterations, sim: precision });
	let state: RoundState | undefined;
	let errorPct = 0;

	return runSingleSimLane(request, workerPool, onProgress, signals, {
		maxIterations,
		decide: async (round, block, workerIndex) => {
			const stepped = await workerPool.roundStep(
				RoundStepRequest.create({ rule, state, round, live: [0], blocks: [roundBlockOf(0, block)] }),
				workerIndex,
			);
			if (stepped.failed) return { leave: [], end: true, projectedIterations: 0, failed: stepped.failed };
			state = stepped.state;
			errorPct = stepped.error;
			return { leave: stepped.leave, end: stepped.end, projectedIterations: Number(stepped.projectedIterations) };
		},
		presimTotal: Math.min(ROUND_FLOOR_ITERATIONS, maxIterations),
		projectAhead: (dps, hps) => projectAhead(precision!, maxIterations, dps, hps),
		precision: () => ({ precisionError: errorPct, precisionTarget: precision!.targetErrorPct }),
	});
};
