import {
	BulkRaceBlock,
	BulkRaceCloseRequest,
	BulkRaceOpenRequest,
	BulkRaceStepRequest,
	BulkSimRequest,
	BulkSimResult,
	BulkSimStage,
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
} from '@generated/proto/api';
import { EquipmentSpec, ItemSlot } from '@generated/proto/common';
import { SimRequest } from '@worker/types';

import { Database } from '../../proto/database';
import { adjustImbues } from '../../proto/utils';
import { SimSignals } from '../../sim_signal_manager';
import { noop } from '../../utils/misc';
import { generateRequestId, WorkerPool, WorkerProgressCallback } from '../../workers/worker_pool';
import { LanesDecision, messageOf, runLanes } from '../round_runner';
import { BULK_RACE_BLOCK_ITERATIONS } from './constants_auto_gen';

const INT32_MAX = 2 ** 31 - 1;
// The worker that holds the session. A resize never removes worker 0.
const SESSION_WORKER = 0;

const makeAndSendBulkSimError = (err: string | ErrorOutcome, onProgress: WorkerProgressCallback): BulkSimResult => {
	const errRes = BulkSimResult.create({ error: typeof err === 'string' ? ErrorOutcome.create({ message: err }) : err });
	if (errRes.error?.message) console.error(errRes.error.message);
	try {
		onProgress(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageError, finalBulkSimResult: errRes }));
	} catch (error) {
		console.error(messageOf(error));
	}
	return errRes;
};

const validateBulkSimRequest = (request: BulkSimRequest): string => {
	if (!request) return '[Bulk sim] Request is empty';
	if (!request.baseRequest) return '[Bulk sim] Base request is empty';
	if (!request.baseRequest.raid) return '[Bulk sim] Raid is empty';
	if (!request.baseRequest.simOptions) return '[Bulk sim] Sim options are empty';
	const player = request.baseRequest.raid.parties[0]?.players[0];
	if (!player || !player.class) return '[Bulk Sim] First player is empty';
	if (!player.equipment) return '[Bulk sim] Baseline gear is empty';
	return '';
};

// A lane's request: the base request in the lane's gear, its imbues fitted to the gear's weapons. It shares every
// nested message with the base request but the first player's, which shares its own but the gear and consumables.
const laneRequestOf = (base: RaidSimRequest, gear: EquipmentSpec | undefined): RaidSimRequest => {
	const raid = base.raid!;
	const [party, ...parties] = raid.parties;
	const [player, ...players] = party.players;
	let consumables = player.consumables;
	if (consumables && (consumables.mhImbueId || consumables.ohImbueId)) {
		const db = Database.getSync();
		const weapon = (slot: ItemSlot) => {
			const itemSpec = gear?.items[slot];
			return itemSpec ? db.getItemById(itemSpec.id) : undefined;
		};
		consumables = adjustImbues(consumables, weapon(ItemSlot.ItemSlotMainHand), weapon(ItemSlot.ItemSlotOffHand));
	}
	return { ...base, raid: { ...raid, parties: [{ ...party, players: [{ ...player, equipment: gear, consumables }, ...players] }, ...parties] } };
};

// What the race reads of a block: the raid's DPS by iteration, or the block's error.
const raceBlockOf = (lane: number, result: RaidSimResult): BulkRaceBlock =>
	BulkRaceBlock.create({ lane, values: result.error ? [] : result.raidMetrics?.dps?.allValues, error: result.error });

/**
 * Batch in the browser, as runBulkRace in sim/core/bulk/bulk_sim.go runs it natively: the baseline and every candidate
 * as lanes of one run on runLanes, each round stepped by the race in a session that worker 0 holds for the run. The
 * session gets each block's values alone, and the round that ends the race carries the result.
 */
export const runConcurrentBulkSim = async (
	request: BulkSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<BulkSimResult> => {
	const validationError = validateBulkSimRequest(request);
	if (validationError) return makeAndSendBulkSimError(validationError, onProgress);
	const startedAt = Date.now();

	// The session reads the run's seed from the request, so a seed of 0 is drawn here, once.
	const simOptions = request.baseRequest!.simOptions!;
	const base: RaidSimRequest = {
		...request.baseRequest!,
		requestId: request.requestId,
		simOptions: { ...simOptions, randomSeed: simOptions.randomSeed || BigInt(Date.now()), debug: false, debugFirstIteration: false, saveAllValues: true },
	};
	const gears = [base.raid!.parties[0].players[0].equipment, ...request.candidates.flatMap(candidate => (candidate.gear ? [candidate.gear] : []))];
	const session = generateRequestId(SimRequest.bulkRaceOpen);
	const close = () => workerPool.bulkRaceClose(BulkRaceCloseRequest.create({ session }), SESSION_WORKER).catch(noop);

	try {
		const opened = await workerPool.bulkRaceOpen(
			BulkRaceOpenRequest.create({ session, request: { ...request, baseRequest: base }, workers: workerPool.getNumWorkers() }),
			SESSION_WORKER,
		);
		if (opened.failed) return makeAndSendBulkSimError(opened.failed, onProgress);
		if (opened.lanes !== gears.length)
			return makeAndSendBulkSimError(`The session opened ${opened.lanes} lanes for ${gears.length} gear sets.`, onProgress);
		if (signals.abort.isTriggered()) return makeAndSendBulkSimError(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }), onProgress);

		let stage = opened.stage;
		let baselineDps = 0;
		let errorPct = 0;
		let result: BulkSimResult | undefined;
		const step = async (round: number, live: readonly number[], blocks: readonly RaidSimResult[]): Promise<LanesDecision> => {
			const stepped = await workerPool.bulkRaceStep(
				BulkRaceStepRequest.create({ session, round, blocks: blocks.map((block, i) => raceBlockOf(live[i], block)) }),
				SESSION_WORKER,
			);
			if (stepped.failed) return { leave: [], end: true, projectedIterations: 0, failed: stepped.failed };
			stage = stepped.stage;
			baselineDps = stepped.baselineDps;
			errorPct = stepped.errorPct;
			result = stepped.result;
			return { leave: stepped.leave, end: stepped.end, projectedIterations: Number(stepped.projectedIterations) };
		};

		const failed = await runLanes(
			{
				laneCount: gears.length,
				laneRequest: lane => laneRequestOf(base, gears[lane]),
				take: (_, block) =>
					RaidSimResult.create({
						error: block.error,
						raidMetrics: block.error ? undefined : { dps: { allValues: block.raidMetrics?.dps?.allValues ?? [] } },
					}),
				blockIterations: BULK_RACE_BLOCK_ITERATIONS,
				maxIterations: opened.maxIterations,
				projectedIterations: Number(opened.projectedIterations),
				step,
				stepWorker: SESSION_WORKER,
				onProgress: ({ completed, total, lanesDone, lanes, projected }) => {
					const largest = Math.max(total, projected);
					const scale = largest > INT32_MAX ? INT32_MAX / largest : 1;
					// As the race's precisionProgress gives them natively: the finalist part's ± and target, none in the race part.
					const finalist = stage === BulkSimStage.BulkSimStageFinalist;
					onProgress(
						ProgressMetrics.create({
							bulkStage: stage,
							completedIterations: Math.trunc(completed * scale),
							totalIterations: Math.trunc(total * scale),
							projectedIterations: Math.trunc(projected * scale),
							completedSims: lanesDone,
							totalSims: lanes,
							dps: baselineDps,
							precisionError: finalist ? errorPct : 0,
							precisionTarget: finalist ? opened.targetErrorPct : 0,
						}),
					);
				},
			},
			workerPool,
			signals,
		);
		if (failed) return makeAndSendBulkSimError(failed, onProgress);
		if (!result) return makeAndSendBulkSimError('The race ended with no result.', onProgress);
		result.timings!.totalSeconds = (Date.now() - startedAt) / 1000;
		onProgress(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageComplete, finalBulkSimResult: result }));
		return result;
	} catch (error) {
		return makeAndSendBulkSimError(messageOf(error), onProgress);
	} finally {
		close();
	}
};
