import {
	ErrorOutcome,
	ErrorOutcomeType,
	PrecisionCheckRequest,
	PrecisionCheckResult,
	PrecisionChunk,
	PrecisionMetric,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationRequest,
} from '@generated/proto/api';
import { SimRequest } from '@worker/types';

import { newSignals, SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import { generateRequestId, WorkerPool, WorkerProgressCallback } from '../workers/worker_pool';
import { PRECISION_CHUNK_ITERATIONS } from './precision_constants_auto_gen';
import { makeAndSendRaidSimError } from './sim';

const PROGRESS_INTERVAL_MS = 100;

const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

const precisionChunk = (result: RaidSimResult, metric: PrecisionMetric): PrecisionChunk => {
	const player = result.raidMetrics!.parties[0].players[0];
	const metrics = metric === PrecisionMetric.PrecisionMetricHps ? player.hps : metric === PrecisionMetric.PrecisionMetricTps ? player.threat : player.dps;
	return PrecisionChunk.create({ avg: metrics!.avg, n: metrics!.aggregatorData!.n, sumSq: metrics!.aggregatorData!.sumSq });
};

/**
 * A Target ± run, as sim/core/sim_chunked.go runs it natively: chunks of PRECISION_CHUNK_ITERATIONS at seeds randomSeed + k·C,
 * one at a time on each worker, combined up to the first prefix length the precision check stops at. The prefix is checked
 * one length at a time, in chunk order, so the run stops at the chunk the native runner stops at for the same seed.
 */
export const runChunkedSim = async (
	request: RaidSimRequest,
	workerPool: WorkerPool,
	onProgress: WorkerProgressCallback,
	signals: SimSignals,
): Promise<RaidSimResult> => {
	const C = PRECISION_CHUNK_ITERATIONS;
	// Every error ends the run with its result, even when onProgress throws on the way.
	const failure = (error: string | ErrorOutcome): RaidSimResult => {
		try {
			return makeAndSendRaidSimError(error, onProgress);
		} catch {
			return RaidSimResult.create({ error: typeof error === 'string' ? ErrorOutcome.create({ message: error }) : error });
		}
	};
	const aborted = () => failure(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted }));
	const { iterations: maxIterations, precision, debug } = request.simOptions!;
	if (maxIterations <= 0) return failure("Iterations can't be 0 or negative!");

	const base = RaidSimRequest.clone(request);
	base.simOptions!.precision = undefined;
	base.simOptions!.randomSeed ||= BigInt(Date.now());
	base.requestId ||= generateRequestId(SimRequest.raidSimAsync);

	let resolved: RaidSimRequest;
	try {
		const presim = await workerPool.resolvePresims(base);
		if (presim.error) return failure(presim.error);
		if (!presim.request) return failure('Resolving the presims returned no request.');
		resolved = presim.request;
	} catch (error) {
		return failure(messageOf(error));
	}
	if (signals.abort.isTriggered()) return aborted();

	return new Promise(resolve => {
		const numChunks = Math.ceil(maxIterations / C);
		const inFlight = new Map<number, SimSignals>();
		const waiting = new Map<number, RaidSimResult>();
		const prefix: RaidSimResult[] = [];
		const prefixChunks: PrecisionChunk[] = [];
		let next = 0;
		let settled = false;
		let checks = Promise.resolve();
		let lastProgress = 0;
		let shownCompleted = 0;
		let shownTotal = 0;
		let decision = PrecisionCheckResult.create();
		// For display in the progress only; the check reads the chunks.
		let prefixIterations = 0;
		let dpsSum = 0;
		let hpsSum = 0;

		// Aborts every chunk still running and issues no more.
		const settle = (result: RaidSimResult | Promise<RaidSimResult>) => {
			settled = true;
			unsubscribeAbort();
			for (const chunkSignals of inFlight.values()) chunkSignals.abort.trigger();
			resolve(result);
		};
		const fail = (error: unknown) => {
			if (!settled) settle(failure(messageOf(error)));
		};
		const unsubscribeAbort = signals.abort.onTrigger(async () => {
			if (!settled) settle(aborted());
		});

		const combine = async (): Promise<RaidSimResult> => {
			const result = await workerPool.raidSimResultCombination(RaidSimResultCombinationRequest.create({ results: prefix, debug }));
			if (result.error) return failure(result.error);
			result.errorPct = decision.errorPct;
			onProgress(
				ProgressMetrics.create({
					totalIterations: result.iterationsDone,
					completedIterations: result.iterationsDone,
					dps: dpsSum / prefixIterations,
					hps: hpsSum / prefixIterations,
					finalRaidResult: result,
				}),
			);
			return result;
		};

		// Runs the checks on workerIndex, whose chunk has just come back. The advances are chained, so each prefix length is
		// checked once, in order, whichever chunks finish first.
		const advance = async (workerIndex: number) => {
			try {
				while (!settled && waiting.has(prefix.length)) {
					const result = waiting.get(prefix.length)!;
					waiting.delete(prefix.length);
					// A chunk's error counts only once the chunk joins the prefix, so a chunk past the stop never fails the run.
					if (result.error) return settle(failure(result.error));
					prefix.push(result);
					prefixChunks.push(precisionChunk(result, precision!.metric));
					dpsSum += result.raidMetrics!.dps!.avg * result.iterationsDone;
					hpsSum += result.raidMetrics!.hps!.avg * result.iterationsDone;
					prefixIterations += result.iterationsDone;

					decision = await workerPool.precisionCheck(
						PrecisionCheckRequest.create({ targetErrorPct: precision!.targetErrorPct, maxIterations, prefix: prefixChunks }),
						workerIndex,
					);
					if (settled) return;
					if (decision.stop) return settle(combine().catch(error => failure(messageOf(error))));
				}

				if (!settled && prefix.length && Date.now() - lastProgress > PROGRESS_INTERVAL_MS) {
					let total = Math.min(decision.projectedIterations, maxIterations);
					const completed = Math.min((prefix.length + waiting.size) * C, total);
					// The bar only moves forward: a projection that rises holds the total at the last fraction shown.
					if (shownCompleted > 0) total = Math.min(total, Math.floor((completed * shownTotal) / shownCompleted));
					shownCompleted = completed;
					shownTotal = total;
					onProgress(
						ProgressMetrics.create({
							totalIterations: total,
							completedIterations: completed,
							dps: dpsSum / prefixIterations,
							hps: hpsSum / prefixIterations,
						}),
					);
					lastProgress = Date.now();
				}
			} catch (error) {
				fail(error);
			}
		};

		// A worker takes its next chunk once its checks return: a busy wasm worker answers no call until its chunk ends.
		const runWorker = async (workerIndex: number) => {
			while (!settled && next < numChunks) {
				const k = next++;
				const chunkSignals = newSignals();
				inFlight.set(k, chunkSignals);
				// Shares every nested message with resolved but simOptions, and nothing writes to a request it sends.
				const options = resolved.simOptions!;
				const chunk: RaidSimRequest = {
					...resolved,
					requestId: `${resolved.requestId}-${k}`,
					simOptions: {
						...options,
						iterations: Math.min(C, maxIterations - k * C),
						randomSeed: options.randomSeed + BigInt(k * C),
						debugFirstIteration: options.debugFirstIteration && k === 0,
					},
				};

				const result = await workerPool
					.raidSimAsync(chunk, noop, chunkSignals, workerIndex)
					.catch(error => RaidSimResult.create({ error: ErrorOutcome.create({ message: messageOf(error) }) }));
				inFlight.delete(k);
				if (settled) return;
				waiting.set(k, result);
				checks = checks.then(() => advance(workerIndex));
				await checks;
			}
		};

		for (let workerIndex = 0; workerIndex < workerPool.getNumWorkers(); workerIndex++) runWorker(workerIndex).catch(fail);
	});
};
