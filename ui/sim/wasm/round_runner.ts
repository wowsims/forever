import {
	DistributionMetrics,
	ErrorOutcome,
	ErrorOutcomeType,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RoundBlock,
	UnitMetrics,
} from '@generated/proto/api';
import { HealingModel } from '@generated/proto/common';
import { SimRequest } from '@worker/types';

import { MAX_ITERATIONS } from '../settings/precision';
import { newSignals, SimSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import { generateRequestId, WorkerPool } from '../workers/worker_pool';
import { ROUND_BLOCK_ITERATIONS } from './rounds_constants_auto_gen';

const PROGRESS_INTERVAL_MS = 100;

export interface LanesDecision {
	/** Ascending. */
	leave: readonly number[];
	end: boolean;
	/** Sizes the progress bar, and a one-lane run counts only the blocks that start below it; 0 counts every block. */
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
	/** The total as the rule projects it, before it is lowered to hold the fraction shown: what a time left reads. */
	projected: number;
	/**
	 * The raid's DPS and HPS sums over the counted blocks whose round is not stepped, which a one-lane run shows with
	 * those of its stepped rounds.
	 */
	aheadDps: Sums;
	aheadHps: Sums;
	/** `projectAhead` gave the total: no round is stepped and the blocks' spread forecasts it. */
	forecast: boolean;
}

/** A metric's count, sum and sum of squares over iterations, as rounds.Sums in sim/core/rounds/sums.go. */
export interface Sums {
	n: number;
	sum: number;
	sumSq: number;
}

const NO_SUMS: Sums = { n: 0, sum: 0, sumSq: 0 };
const plus = (a: Sums, b: Sums): Sums => ({ n: a.n + b.n, sum: a.sum + b.sum, sumSq: a.sumSq + b.sumSq });
const sumsOfMetric = ({ avg, aggregatorData }: DistributionMetrics): Sums => {
	const n = aggregatorData?.n ?? 0;
	return { n, sum: avg * n, sumSq: aggregatorData?.sumSq ?? 0 };
};

export interface LanesRun {
	laneCount: number;
	/**
	 * A lane's request, built when a block or a presim needs it, so the run holds no request per lane but lane 0's. Every
	 * lane runs at lane 0's seed; a seed of 0 is drawn once for the run.
	 */
	laneRequest: (lane: number) => RaidSimRequest;
	/** Per lane. */
	maxIterations: number;
	/** Block `k` runs this many iterations from iteration `k·blockIterations`; `ROUND_BLOCK_ITERATIONS` without it. */
	blockIterations?: number;
	/**
	 * The progress bar's total until the first decision: exact or an upper bound, as a fraction shown against a lower total
	 * is held. A one-lane run counts only the blocks that start below it; 0 counts every block.
	 */
	projectedIterations: number;
	/**
	 * Until round 0 is stepped, the bar's total as the sums of every block that has reported forecast it, counted or not;
	 * 0 keeps the total it had.
	 */
	projectAhead?: (dps: Sums, hps: Sums) => number;
	/**
	 * One call per completed round, rounds in order: block `round` of every live lane, in lane order, a block's error
	 * included. Go decides.
	 */
	step: (round: number, live: readonly number[], blocks: readonly RaidSimResult[], workerIndex: number) => Promise<LanesDecision>;
	onProgress: (progress: LanesProgress) => void;
	/** Hears true before lane 0's presim runs and false once it is done; nothing when there is nothing to presim. */
	onPresim?: (running: boolean) => void;
	/** What the run keeps of a finished block until its round is stepped; the whole result without it. */
	take?: (lane: number, result: RaidSimResult) => RaidSimResult;
	/**
	 * The worker every step goes to. Without it a step goes to the worker whose block completed the round, which waits
	 * for it before its next block. With it the step's worker waits for every pending step before its next block, as a
	 * block posted ahead of a step holds the step until the block yields, and the other workers go on with blocks of the
	 * lanes live meanwhile.
	 */
	stepWorker?: number;
}

interface RunningBlock {
	lane: number;
	round: number;
	signals: SimSignals;
	/** The finished iterations the block's sim last reported, and the sums of its raid DPS and HPS over them. */
	done: number;
	dps: Sums;
	hps: Sums;
}

type HealingModels = ReadonlyArray<ReadonlyArray<HealingModel | undefined>>;

interface LanePresim {
	error?: ErrorOutcome;
	models?: HealingModels;
}

// The request with each player's healing model where the models hold one. It shares every other nested message.
const withModels = (request: RaidSimRequest, models: HealingModels): RaidSimRequest => {
	if (!request.raid || !models.length) return request;
	const parties = request.raid.parties.map((party, p) => ({
		...party,
		players: party.players.map((player, i) => ({ ...player, healingModel: models[p]?.[i] ?? player.healingModel })),
	}));
	return { ...request, raid: { ...request.raid, parties } };
};

export const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

/**
 * The iteration counts a progress message of a run of many lanes carries, as laneProgressCounts in
 * sim/core/round_runner.go gives them: no total before a Target ± run's first step, and both counts scaled by one factor
 * past the int32 range.
 */
export const int32Counts = (completed: number, total: number, beforeFirstStep: boolean) => {
	if (beforeFirstStep) return { completedIterations: Math.min(completed, MAX_ITERATIONS), totalIterations: 0 };
	if (total <= MAX_ITERATIONS) return { completedIterations: completed, totalIterations: total };
	return { completedIterations: Math.trunc((completed * MAX_ITERATIONS) / total), totalIterations: MAX_ITERATIONS };
};

/**
 * What the stat weights and the stat sweep rules read of a block: the first player's per-iteration values in the five
 * metrics and the chance of death, which the sweep's rule does not read, and the block's error.
 */
export const valuesBlockOf = (lane: number, result: RaidSimResult): RoundBlock => {
	if (result.error) return RoundBlock.create({ lane, error: result.error });
	const { dps, hps, threat, dtps, tmi, chanceOfDeath } = result.raidMetrics!.parties[0].players[0];
	const values = (metric?: DistributionMetrics) => DistributionMetrics.create({ allValues: metric?.allValues });
	return RoundBlock.create({
		lane,
		player: UnitMetrics.create({ dps: values(dps), hps: values(hps), threat: values(threat), dtps: values(dtps), tmi: values(tmi), chanceOfDeath }),
	});
};

// Whether a player of the request presims its healing model, which only Go resolves: requestPresims and
// presimsHealingModel in sim/core, read here only so the presim is announced before the worker answers.
const requestPresims = (request: RaidSimRequest) =>
	request.raid?.parties.some(party =>
		party.players.some(({ healingModel }) => !!healingModel && !healingModel.presimmed && healingModel.hps === 0 && healingModel.cadenceSeconds !== 0),
	) ?? false;
const failedWith = (message: string) => ErrorOutcome.create({ message });
// A block's abort only asks its worker to stop; a failed request changes nothing for the run.
const abortBlock = (block: RunningBlock) => block.signals.abort.trigger().catch(noop);

/**
 * The browser twin of rounds.Run in sim/core/rounds/run.go: blocks are issued round first, one at a time on each pool
 * worker, and the next round's blocks of the lanes live now are taken while a round still runs. A round is stepped
 * once every live lane's block of it is in: on the worker whose block came in last, before that worker takes its next
 * block, or on `stepWorker` when the run names one. A block of a lane that leaves is aborted, and every block still
 * running is aborted when the run ends.
 */
export const runLanes = async (run: LanesRun, workerPool: WorkerPool, signals: SimSignals): Promise<ErrorOutcome | undefined> => {
	const { laneCount, maxIterations, blockIterations = ROUND_BLOCK_ITERATIONS } = run;
	if (laneCount <= 0) return failedWith('A run needs at least one lane.');
	if (maxIterations <= 0) return failedWith("Iterations can't be 0 or negative!");
	const firstLane = run.laneRequest(0);
	const seed = firstLane.simOptions!.randomSeed || BigInt(Date.now());
	const runId = firstLane.requestId || generateRequestId(SimRequest.raidSimAsync);
	// Shares every nested message with its lane but simOptions, and nothing writes to a request it sends.
	const prepare = (lane: RaidSimRequest): RaidSimRequest => ({ ...lane, simOptions: { ...lane.simOptions!, precision: undefined, randomSeed: seed } });
	let base = prepare(firstLane);
	const aborted = () => ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted });

	let presimRan = false;
	const announcesPresim = !!run.onPresim && requestPresims(base);
	if (announcesPresim) run.onPresim!(true);
	// Stop ends the run at once; the worker finishes the presim it holds, which takes no signal.
	let unsubscribePresimAbort = noop;
	const stopped = new Promise<undefined>(resolve => {
		unsubscribePresimAbort = signals.abort.onTrigger(async () => resolve(undefined));
	});
	try {
		const presim = await Promise.race([workerPool.resolvePresims(base), stopped]);
		if (!presim) return aborted();
		if (presim.error) return presim.error;
		if (!presim.request) return failedWith('Resolving the presims returned no request.');
		base = presim.request;
		presimRan = presim.hasPresim;
	} catch (error) {
		return failedWith(messageOf(error));
	} finally {
		unsubscribePresimAbort();
	}
	if (announcesPresim) run.onPresim!(false);
	if (signals.abort.isTriggered()) return aborted();

	// The lanes differ by gear or bonus stats alone, and the presims read only the healing model, so without a presim in
	// lane 0 no lane has one. With one, each other lane resolves once, on the worker that takes its first block, and its
	// later blocks wait for that. A presim writes only the healing model (ApplyToConfig in sim/core/health.go), so the
	// lane keeps the models it resolved to, by party and player, and builds its request for each block. A failed presim
	// fails each of the lane's blocks.
	const lanePresims = new Map<number, Promise<LanePresim>>();
	const presimOf = (lane: number, workerIndex: number) => {
		let presim = lanePresims.get(lane);
		if (!presim) {
			presim = workerPool
				.resolvePresims(prepare(run.laneRequest(lane)), workerIndex)
				.then((resolved): LanePresim => {
					if (resolved.error) return { error: resolved.error };
					if (!resolved.request) return { error: failedWith('Resolving the presims returned no request.') };
					return { models: resolved.request.raid?.parties.map(party => party.players.map(player => player.healingModel)) ?? [] };
				})
				.catch((error): LanePresim => ({ error: failedWith(messageOf(error)) }));
			lanePresims.set(lane, presim);
		}
		return presim;
	};

	const maxRounds = Math.ceil(maxIterations / blockIterations);
	let live = Array.from({ length: laneCount }, (_, lane) => lane);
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

	// The finished blocks that may still count, by block.
	const ran = new Map<string, { lane: number; round: number; iterations: number; dps: Sums; hps: Sums }>();
	// The finished blocks of stepped rounds that count.
	let counted = 0;
	// The round each lane that left was stepped last in.
	const leftIn = new Map<number, number>();
	let shownCompleted = 0;
	let shownTotal = 0;
	let projected = run.projectedIterations;
	let lastProgress = 0;
	let stepping = false;
	// As rounds.Run counts: a block counts, finished, failed, aborted or running as far as it reported, unless its lane
	// left before its round, so the last report reads the iterations the result keeps and a lane that leaves takes its
	// run-ahead blocks back out. A run of many lanes counts every other block and raises the total to its count. A
	// one-lane run counts the blocks of the rounds it stepped and, until it ends, those that start below the projection
	// (every block while there is none), so a projection that falls takes the count back with it.
	const counts = (lane: number, blockRound: number, end: boolean) => {
		const left = leftIn.get(lane);
		if (left !== undefined && blockRound > left) return false;
		return laneCount > 1 || blockRound < round || (!end && (projected <= 0 || blockRound * blockIterations < projected));
	};
	// At most one report every 100 ms, and one at the end that shows the run done. Completed never reads above total.
	// Nothing reports while a step is pending, as rounds.Run steps a round before it reports again.
	const reportProgress = (end = false) => {
		if (!end && (stepping || Date.now() - lastProgress < PROGRESS_INTERVAL_MS)) return;
		// Before a round is stepped the blocks' own spread forecasts the total, from every block that has reported: the
		// blocks counted depend on that total.
		let forecast = false;
		if (run.projectAhead && round === 0 && !end) {
			let dps = NO_SUMS;
			let hps = NO_SUMS;
			for (const block of [...ran.values(), ...running.values()]) {
				dps = plus(dps, block.dps);
				hps = plus(hps, block.hps);
			}
			const ahead = run.projectAhead(dps, hps);
			if (ahead > 0) {
				projected = ahead;
				forecast = true;
			}
		}
		let done = counted;
		let aheadDps = NO_SUMS;
		let aheadHps = NO_SUMS;
		const count = (blockRound: number, iterations: number, dps: Sums, hps: Sums) => {
			done += iterations;
			if (blockRound < round) return;
			aheadDps = plus(aheadDps, dps);
			aheadHps = plus(aheadHps, hps);
		};
		for (const block of ran.values()) if (counts(block.lane, block.round, end)) count(block.round, block.iterations, block.dps, block.hps);
		for (const block of running.values()) if (counts(block.lane, block.round, end)) count(block.round, block.done, block.dps, block.hps);
		if (done === 0) return;
		let total = end || projected <= 0 || (laneCount > 1 && done > projected) ? done : projected;
		done = Math.min(done, total);
		const unheld = total;
		// The bar only moves forward: where the fraction would fall, the total is held at the last fraction shown. The
		// products come before the division, so a fraction held with no new iterations keeps its total exactly.
		if (shownCompleted > 0 && done * shownTotal < total * shownCompleted) total = Math.max(done, Math.floor((done * shownTotal) / shownCompleted));
		shownCompleted = done;
		shownTotal = total;
		run.onProgress({
			completed: done,
			total,
			lanesDone: laneCount - live.length,
			lanes: laneCount,
			projected: unheld,
			aheadDps,
			aheadHps,
			forecast,
		});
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
			pending.get(blockRound)!.set(lane, run.take ? run.take(lane, result) : result);
			while (!settled) {
				const inRound = pending.get(round);
				if (!inRound || live.some(l => !inRound.has(l))) return;
				pending.delete(round);
				stepping = true;
				const decision = await run.step(
					round,
					live,
					live.map(l => inRound.get(l)!),
					run.stepWorker ?? workerIndex,
				);
				stepping = false;
				if (settled) return;
				if (decision.failed) return settle(decision.failed);
				if (decision.leave.some((leaving, i) => i > 0 && leaving <= decision.leave[i - 1])) {
					return settle(failedWith(`Round ${round}'s decision leaves lanes ${decision.leave.join(', ')}, which are not ascending.`));
				}
				for (const leaving of decision.leave) {
					leftIn.set(leaving, round);
					lanePresims.delete(leaving);
				}
				round++;
				const leaving = new Set(decision.leave);
				live = live.filter(l => !leaving.has(l));
				liveSet = new Set(live);
				if (decision.end || !live.length) {
					// A run that ends leaves with every lane it did not name.
					for (const l of live) if (!leftIn.has(l)) leftIn.set(l, round - 1);
					return settle();
				}
				projected = decision.projectedIterations;
				for (const [key, block] of ran) {
					const left = leftIn.get(block.lane);
					if (left !== undefined && block.round > left) ran.delete(key);
					else if (block.round < round) {
						counted += block.iterations;
						ran.delete(key);
					}
				}
				for (const block of running.values()) if (!liveSet.has(block.lane)) abortBlock(block);
			}
		};

		// Handles one finished block. The calls are chained, so blocks are handled one at a time in the order they finish.
		const finish = async (key: string, lane: number, blockRound: number, result: RaidSimResult, workerIndex: number) => {
			if (settled) return;
			// An aborted or failed block keeps what it reported.
			const reported = running.get(key)!;
			ran.set(key, {
				lane,
				round: blockRound,
				iterations: Math.max(result.iterationsDone, reported.done),
				dps: result.raidMetrics?.dps ? sumsOfMetric(result.raidMetrics.dps) : reported.dps,
				hps: result.raidMetrics?.hps ? sumsOfMetric(result.raidMetrics.hps) : reported.hps,
			});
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
				const block: RunningBlock = { lane, round: blockRound, signals: newSignals(), done: 0, dps: NO_SUMS, hps: NO_SUMS };
				running.set(key, block);
				let presim: LanePresim | undefined;
				if (presimRan && lane > 0) {
					presim = await presimOf(lane, workerIndex);
					if (settled) return;
				}
				const laneBase = lane === 0 ? base : withModels(prepare(run.laneRequest(lane)), presim?.models ?? []);
				const options = laneBase.simOptions!;
				const start = blockRound * blockIterations;
				const request: RaidSimRequest = {
					...laneBase,
					requestId: `${runId}-${key}`,
					simOptions: {
						...options,
						iterations: Math.min(blockIterations, maxIterations - start),
						randomSeed: seed + BigInt(start),
						debugFirstIteration: options.debugFirstIteration && lane === 0 && blockRound === 0,
					},
				};

				// A block's presim and abort messages report 0, so its count only rises. Its final message counts once finish
				// takes the block, as a Go block's reports stop one iteration short of its count. The pool calls this from its
				// message handler, where a throw would leave the block's request pending, so it ends the run instead.
				const onBlockProgress = ({ completedIterations, dps, hps, dpsSumSq, hpsSumSq, finalRaidResult }: ProgressMetrics) => {
					if (settled || finalRaidResult || completedIterations <= block.done) return;
					block.done = completedIterations;
					block.dps = { n: completedIterations, sum: dps * completedIterations, sumSq: dpsSumSq };
					block.hps = { n: completedIterations, sum: hps * completedIterations, sumSq: hpsSumSq };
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
				if (run.stepWorker === undefined || run.stepWorker === workerIndex) await handled;
			}
		};

		for (let workerIndex = 0; workerIndex < workerPool.getNumWorkers(); workerIndex++) {
			runWorker(workerIndex).catch(error => settle(failedWith(messageOf(error))));
		}
	});
};
