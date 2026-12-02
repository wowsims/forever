import {
	DistributionMetrics,
	PrecisionMetric,
	RaidSimRequest,
	RaidSimResult,
	RoundBlock,
	RoundRule,
	type SimPrecision,
	UnitMetrics,
} from '@generated/proto/api';

import { simTargetCap } from '../settings/precision';
import { SimSignals } from '../sim_signal_manager';
import { halfWidthOf, meanOf, stdevOf, type Sums } from '../utils/sums';
import { WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { roundDecider } from './round_runner';
import { ROUND_AHEAD_FLOOR_ITERATIONS, ROUND_BLOCK_ITERATIONS, ROUND_FLOOR_ITERATIONS, ROUND_Z95 } from './rounds_constants_auto_gen';
import { runSingleSimLane } from './single_sim_lane';

// The first player's metric the precision names, at the index MetricIndex in sim/core/rounds/metrics.go gives it.
const metricField = (metric: PrecisionMetric) => {
	switch (metric) {
		case PrecisionMetric.PrecisionMetricHps:
			return 'hps';
		case PrecisionMetric.PrecisionMetricTps:
			return 'threat';
		case PrecisionMetric.PrecisionMetricDtps:
			return 'dtps';
		case PrecisionMetric.PrecisionMetricTmi:
			return 'tmi';
	}
	return 'dps';
};

// What the single sim's rule reads of a block: the named metric's average and aggregator data.
const roundBlockOf = (metric: PrecisionMetric, lane: number, result: RaidSimResult): RoundBlock => {
	const field = metricField(metric);
	const read = result.raidMetrics!.parties[0].players[0][field];
	return RoundBlock.create({
		lane,
		player: UnitMetrics.create({ [field]: read && DistributionMetrics.create({ avg: read.avg, aggregatorData: read.aggregatorData }) }),
	});
};

// The 95 % ± of the mean in percent of the mean, as ErrorPct in sim/core/rounds/single.go.
const errorPct = (sums: Sums) => {
	if (sums.n === 0) return 0;
	const mean = meanOf(sums);
	const sd = stdevOf(sums);
	if (mean > 0 && sd > 0) return (halfWidthOf(ROUND_Z95, sums) / mean) * 100;
	return 0;
};

// As ProjectedIterations in sim/core/rounds/single.go.
const projectedIterations = (sums: Sums, target: number, maxIterations: number) => {
	const ratio = errorPct(sums) / target;
	const needed = Math.ceil(sums.n * ratio * ratio);
	return Math.min(Math.ceil(needed / ROUND_BLOCK_ITERATIONS) * ROUND_BLOCK_ITERATIONS, maxIterations);
};

/**
 * The run's total as the blocks that have reported forecast it before a round is stepped, as Single.ProjectAhead in
 * sim/core/rounds/single.go does natively: the rule's projection over the raid's DPS or HPS sums, held between the
 * floor and the cap. 0 for no forecast: under the ahead floor, with no spread, or for a metric the blocks do not report
 * while they run. It sizes the bar only; Go decides every round.
 */
const projectAhead = ({ targetErrorPct, metric }: SimPrecision, maxIterations: number, dps: Sums, hps: Sums): number => {
	if (metric !== PrecisionMetric.PrecisionMetricDps && metric !== PrecisionMetric.PrecisionMetricHps) return 0;
	const sums = metric === PrecisionMetric.PrecisionMetricDps ? dps : hps;
	if (sums.n < ROUND_AHEAD_FLOOR_ITERATIONS || errorPct(sums) === 0) return 0;
	return Math.min(Math.max(ROUND_FLOOR_ITERATIONS, projectedIterations(sums, targetErrorPct, maxIterations)), maxIterations);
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
	let lastErrorPct = 0;
	const decide = roundDecider(workerPool, RoundRule.create({ maxIterations, sim: precision }), result => {
		lastErrorPct = result.error;
	});

	return runSingleSimLane(request, workerPool, onProgress, signals, {
		maxIterations,
		decide: (round, block, workerIndex) => decide(round, [0], [roundBlockOf(precision!.metric, 0, block)], workerIndex),
		presimTotal: Math.min(ROUND_FLOOR_ITERATIONS, maxIterations),
		projectAhead: (dps, hps) => projectAhead(precision!, maxIterations, dps, hps),
		precision: () => ({ precisionError: lastErrorPct, precisionTarget: precision!.targetErrorPct }),
	});
};
