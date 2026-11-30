import { ErrorOutcome, ErrorOutcomeType, PresimResolveResult, ProgressMetrics, RaidSimRequest, RaidSimResult } from '@generated/proto/api';
import { SimRequest } from '@worker/types';

import { newSignals, SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import { generateRequestId, WorkerPool } from '../workers/worker_pool';

const PROGRESS_INTERVAL_MS = 100;

export interface LanesDecision {
	/** Ascending. */
	leave: readonly number[];
	end: boolean;
	projectedIterations: number;
	/** Ends the run with this error. */
	failed?: ErrorOutcome;
}

export interface LanesProgress {
	/** Iterations, every lane together. */
	completed: number;
	total: number;
	/** Lanes that have left the run. */
	lanesDone: number;
	lanes: number;
}

export interface LanesRun {
	/** Lane 0 first. Every lane runs at the same seed; a seed of 0 is drawn once for the run. */
	lanes: RaidSimRequest[];
	blockIterations: number;
	/** Per lane. */
	maxIterations: number;
	/** The progress bar's total until the first decision: exact or an upper bound, as a fraction shown against a lower total is held. */
	projectedIterations: number;
	/**
	 * One call per completed round, rounds in order: block `round` of every live lane, in lane order, a block's error
	 * included. Go decides.
	 */
	step: (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number) => Promise<LanesDecision>;
	onProgress: (progress: LanesProgress) => void;
}

interface RunningBlock {
	lane: number;
	signals: SimSignals;
	/** The finished iterations the block's sim last reported. */
	done: number;
}

export const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));
const failedWith = (message: string) => ErrorOutcome.create({ message });
// A block's abort only asks its worker to stop; a failed request changes nothing for the run.
const abortBlock = (block: RunningBlock) => block.signals.abort.trigger().catch(noop);

/**
 * The browser twin of rounds.Run in sim/core/rounds/run.go: blocks are issued round first, one at a time on each pool
 * worker, and the next round's blocks of the lanes live now are taken while a round still runs. A round is stepped
 * once every live lane's block of it is in, on the worker whose block came in last, before that worker takes its next
 * block. A block of a lane that leaves is aborted, and every block still running is aborted when the run ends.
 */
export const runLanes = async (run: LanesRun, workerPool: WorkerPool, signals: SimSignals): Promise<ErrorOutcome | undefined> => {
	const { lanes, blockIterations, maxIterations } = run;
	if (!lanes.length) return failedWith('A run needs at least one lane.');
	if (maxIterations <= 0) return failedWith("Iterations can't be 0 or negative!");
	let seed = 0n;
	for (const lane of lanes) {
		const laneSeed = lane.simOptions!.randomSeed;
		if (laneSeed && seed && laneSeed !== seed) return failedWith('Every lane of a run takes the same seed.');
		if (laneSeed) seed = laneSeed;
	}
	seed ||= BigInt(Date.now());
	const runId = lanes[0].requestId || generateRequestId(SimRequest.raidSimAsync);
	// Shares every nested message with its lane but simOptions, and nothing writes to a request it sends.
	const bases = lanes.map((lane): RaidSimRequest => ({ ...lane, simOptions: { ...lane.simOptions!, precision: undefined, randomSeed: seed } }));
	const aborted = () => ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted });

	let presimRan = false;
	try {
		const presim = await workerPool.resolvePresims(bases[0]);
		if (presim.error) return presim.error;
		if (!presim.request) return failedWith('Resolving the presims returned no request.');
		bases[0] = presim.request;
		presimRan = presim.hasPresim;
	} catch (error) {
		return failedWith(messageOf(error));
	}
	if (signals.abort.isTriggered()) return aborted();

	// The lanes differ by gear or bonus stats alone, and the presims read only the healing model, so without a presim in
	// lane 0 no lane has one. With one, each other lane resolves once, on the worker that takes its first block, and its
	// later blocks wait for that and use the resolved request. A failed presim fails each of the lane's blocks.
	const lanePresims = new Map<number, Promise<PresimResolveResult>>();
	const presimOf = (lane: number, workerIndex: number) => {
		let presim = lanePresims.get(lane);
		if (!presim) {
			presim = workerPool
				.resolvePresims(bases[lane], workerIndex)
				.then(resolved =>
					resolved.error || resolved.request
						? resolved
						: PresimResolveResult.create({ error: failedWith('Resolving the presims returned no request.') }),
				)
				.catch(error => PresimResolveResult.create({ error: failedWith(messageOf(error)) }));
			lanePresims.set(lane, presim);
		}
		return presim;
	};

	const maxRounds = Math.ceil(maxIterations / blockIterations);
	let live = lanes.map((_, lane) => lane);
	let liveSet = new Set(live);
	let round = 0;
	const pending = new Map<number, Map<number, RaidSimResult>>();
	const running = new Map<string, RunningBlock>();

	let issueRound = 0;
	let lastIssued = -1;
	const peekBlock = (): [number, number] | undefined => {
		for (let r = issueRound, after = lastIssued; r < maxRounds; r++, after = -1) {
			const lane = live.find(l => l > after);
			if (lane !== undefined) return [lane, r];
		}
		return undefined;
	};
	const takeBlock = () => {
		const next = peekBlock();
		if (next) [lastIssued, issueRound] = next;
		return next;
	};

	let completed = 0;
	let shownCompleted = 0;
	let shownTotal = 0;
	let projected = run.projectedIterations;
	let lastProgress = 0;
	// At most one report every 100 ms, and one at the end that shows the run done.
	const reportProgress = (end = false) => {
		if (!end && Date.now() - lastProgress < PROGRESS_INTERVAL_MS) return;
		let done = completed;
		for (const block of running.values()) done += block.done;
		if (done === 0) return;
		let total = end ? done : Math.max(projected, done);
		// The bar only moves forward: when the projection rises, the total is held at the last fraction shown. The
		// products come before the division, so a fraction held with no new iterations keeps its total exactly.
		if (shownCompleted > 0 && done * shownTotal < total * shownCompleted) total = Math.max(done, Math.floor((done * shownTotal) / shownCompleted));
		shownCompleted = done;
		shownTotal = total;
		run.onProgress({ completed: done, total, lanesDone: lanes.length - live.length, lanes: lanes.length });
		lastProgress = Date.now();
	};

	return new Promise(resolve => {
		let settled = false;
		const settle = (outcome?: ErrorOutcome) => {
			if (settled) return;
			if (!outcome) reportProgress(true);
			settled = true;
			unsubscribeAbort();
			for (const block of running.values()) abortBlock(block);
			resolve(outcome);
		};
		const unsubscribeAbort = signals.abort.onTrigger(async () => settle(aborted()));

		// Steps every round the block completes, as the Ledger does. A block of a lane that has left is dropped.
		const add = async (lane: number, blockRound: number, result: RaidSimResult, workerIndex: number) => {
			if (!liveSet.has(lane) || blockRound < round) return;
			if (!pending.has(blockRound)) pending.set(blockRound, new Map());
			pending.get(blockRound)!.set(lane, result);
			while (!settled) {
				const inRound = pending.get(round);
				if (!inRound || live.some(l => !inRound.has(l))) return;
				pending.delete(round);
				const decision = await run.step(
					round,
					live,
					live.map(l => inRound.get(l)!),
					workerIndex,
				);
				if (settled) return;
				if (decision.failed) return settle(decision.failed);
				if (decision.leave.some((leaving, i) => i > 0 && leaving <= decision.leave[i - 1])) {
					return settle(failedWith(`Round ${round}'s decision leaves lanes ${decision.leave.join(', ')}, which are not ascending.`));
				}
				round++;
				const leaving = new Set(decision.leave);
				live = live.filter(l => !leaving.has(l));
				liveSet = new Set(live);
				if (decision.end || !live.length) return settle();
				projected = decision.projectedIterations;
				for (const block of running.values()) if (!liveSet.has(block.lane)) abortBlock(block);
			}
		};

		// Handles one finished block. The calls are chained, so blocks are handled one at a time in the order they finish.
		const finish = async (key: string, lane: number, blockRound: number, result: RaidSimResult, workerIndex: number) => {
			if (settled) return;
			// An aborted or failed block keeps what it reported, so Completed never falls.
			completed += Math.max(result.iterationsDone, running.get(key)!.done);
			running.delete(key);
			await add(lane, blockRound, result, workerIndex);
			if (settled) return;
			reportProgress();
			if (!running.size && !peekBlock()) settle();
		};

		let handled = Promise.resolve();
		const runWorker = async (workerIndex: number) => {
			for (let next = takeBlock(); next && !settled; next = takeBlock()) {
				const [lane, blockRound] = next;
				const key = `${lane}-${blockRound}`;
				const block: RunningBlock = { lane, signals: newSignals(), done: 0 };
				running.set(key, block);
				let presim: PresimResolveResult | undefined;
				if (presimRan && lane > 0) {
					presim = await presimOf(lane, workerIndex);
					if (settled) return;
				}
				const base = presim?.request ?? bases[lane];
				const options = base.simOptions!;
				const start = blockRound * blockIterations;
				const request: RaidSimRequest = {
					...base,
					requestId: `${runId}-${key}`,
					simOptions: {
						...options,
						iterations: Math.min(blockIterations, maxIterations - start),
						randomSeed: seed + BigInt(start),
						debugFirstIteration: options.debugFirstIteration && lane === 0 && blockRound === 0,
					},
				};

				// A block's presim and abort messages report 0, so its count only rises. The pool calls this from its message
				// handler, where a throw would leave the block's request pending, so it ends the run instead.
				const onBlockProgress = ({ completedIterations }: ProgressMetrics) => {
					if (settled || completedIterations <= block.done) return;
					block.done = completedIterations;
					try {
						reportProgress();
					} catch (error) {
						settle(failedWith(messageOf(error)));
					}
				};
				const result = presim?.error
					? RaidSimResult.create({ error: presim.error })
					: await workerPool
							.raidSimAsync(request, onBlockProgress, block.signals, workerIndex)
							.catch(error => RaidSimResult.create({ error: failedWith(messageOf(error)) }));
				if (settled) return;
				handled = handled.then(() => finish(key, lane, blockRound, result, workerIndex)).catch(error => settle(failedWith(messageOf(error))));
				await handled;
			}
		};

		for (let workerIndex = 0; workerIndex < workerPool.getNumWorkers(); workerIndex++) {
			runWorker(workerIndex).catch(error => settle(failedWith(messageOf(error))));
		}
	});
};
