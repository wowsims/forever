import { enchantPresetPool } from '@features/enchant-presets/model/enchant_presets';
import { isLoadedEncounter } from '@features/encounter/model/encounter_list';
import { percentDone } from '@features/results/model/target_precision';
import { readSavedSettings } from '@features/settings/model/saved_settings';
import { BulkSettings, PrecisionMetric, ProgressMetrics } from '@generated/proto/api';
import { APLRotation } from '@generated/proto/apl';
import { Profession } from '@generated/proto/common';
import i18n from '@i18n/config';
import { BulkDropsCombined, BulkEncounterResults, BulkEncounterSetup, BulkScoreRun, BulkSimOverrides } from '@sim/bulk/types';
import type { Player } from '@sim/player/player';
import type { Gear } from '@sim/proto/gear';
import { gearIdentityKey } from '@sim/proto/items';
import { bulkState, patchBulkState } from '@sim/settings/bulk_settings';
import { SimError, withoutUserErrorMark } from '@sim/sim';
import type { IndividualSimHost } from '@sim/sim_host';
import { RequestTypes } from '@sim/sim_signal_manager';
import type { BulkMode, BulkSlice } from '@sim/state/sim_store';
import { BULK_SIM_DEFAULT_TOP_RESULTS } from '@sim/wasm/bulk_sim/constants_auto_gen';
import { estimateBulkSimIterations, estimateRankToBaselineIterations } from '@sim/wasm/bulk_sim/estimate';
import { messageOf } from '@sim/wasm/round_runner';
import { toastManager } from '@ui-kit/Toast';

import { reportSimError } from '../../../../tracking/sentry';
import { trackEvent, trackSimOutcome } from '../../../../tracking/utils';
import { bulkBuildPlan, type BulkBuildStep, bulkBuildStep, bulkBundlePlans, bulkGearSetSetups, bulkPlanRuns } from '../builds/builds';
import { bulkBundleRuns, pickableBulkBundleParts } from '../builds/bundles';
import { bulkEnchantPickEntries, bulkEnchantPickRuns } from '../builds/enchant_picks';
import { bulkEncounterRuns, pickableBulkEncounters } from '../builds/encounters';
import { dropsCacheHits, dropsUncachedRequest, dropsUncachedSettings, storeDropsRows, withDropsCachedRows } from '../drops/cache';
import { dropsCombinedCandidates, dropsCombinedGains, dropsCombinedSets } from '../drops/combined';
import { dropsRequest, dropsRequestKey } from '../drops/request';
import { dropsNamesOf, dropsZoneGroups } from '../drops/sources';
import { createBulkSettingsProto } from '../gear/settings';
import { BULK_MODE_FIELDS, bulkRunMode } from '../mode';
import { type BulkFinishedRequest, rankEncounterResults } from '../results/results';
import { type CoreBulkSimResult, runCoreBulkSim as runCoreBulkSimImpl } from './core_sim';
import { rankingMetricOf, rankingOverrides } from './metric';
import { BulkProgress, type BulkRequestIterations, type BulkStepsTiming, candidateGearProgress, requestIterationsProgress, simProgress } from './progress';
import { bulkTopResults } from './top_results';

/** The bar's total: the batch's fraction in thousandths, as the bar rounds its count up. */
const BAR_RESOLUTION = 1000;

// The stored settings plus the enchant pool, which is derived from the presets and never stored.
const gearRequestSettings = (player: Player<any>): BulkSettings => ({ ...createBulkSettingsProto(player), enchants: enchantPresetPool(player) });

/**
 * A batch in flight, per player. None of it belongs in the store: an abort controller and a
 * promise are not state a selector can compare, and the progress ticks are kept out on purpose,
 * so a tick renders the one leaf that shows it instead of every reader of the slice.
 */
interface BulkRun {
	simStart: number;
	isCancelling: boolean;
	abortController: AbortController | null;
	abortPromise: Promise<void> | null;
	combinationsRequestVersion: number;
	progress: BulkRunProgress | null;
	listeners: Set<(progress: BulkRunProgress) => void>;
	steps: BulkEncounterSteps;
	/** The request in flight, with the iterations its step's earlier requests and all its requests are expected to sim. */
	request: BulkRequestIterations & { before: number; stepExpected: number };
}

interface BulkEncounterSteps extends BulkStepsTiming {
	/** One per encounter and bundle group the batch runs, encounter outer, then a Drops run's Combined gain step. One array for the whole run. */
	rows: readonly BulkBuildStep[];
}

/** A stage's progress with the batch's encounter steps. The run emits a first one before it is marked running. */
interface BulkRunProgress extends BulkProgress {
	steps: BulkEncounterSteps;
}

const runs = new WeakMap<Player<any>, BulkRun>();

const runOf = (player: Player<any>): BulkRun => {
	let run = runs.get(player);
	if (!run) {
		run = {
			simStart: 0,
			isCancelling: false,
			abortController: null,
			abortPromise: null,
			combinationsRequestVersion: 0,
			progress: null,
			listeners: new Set(),
			steps: { rows: [], groups: [], weights: [], seconds: [], running: 0, progress: 0, projectedProgress: 0 },
			request: { before: 0, expected: 0, stepExpected: 0, fraction: 0 },
		};
		runs.set(player, run);
	}
	return run;
};

export const bulkProgress = (player: Player<any>): BulkRunProgress | null => runOf(player).progress;

export const subscribeBulkProgress = (player: Player<any>, listener: (progress: BulkRunProgress) => void): (() => void) => {
	const { listeners } = runOf(player);
	listeners.add(listener);
	return () => {
		listeners.delete(listener);
	};
};

const emitProgress = (player: Player<any>, next: BulkProgress | null) => {
	if (!next) return;
	const run = runOf(player);
	const progress = { ...next, steps: run.steps };
	run.progress = progress;
	for (const listener of run.listeners) listener(progress);
};

const setCandidateGearProgress = (player: Player<any>) => {
	emitProgress(player, candidateGearProgress({ now: new Date().getTime() }));
};

const setSimProgress = (player: Player<any>, metrics: ProgressMetrics, title: string, powerTools: boolean) => {
	const run = runOf(player);
	const { request } = run;
	const stepProgress = (request.before + request.expected * requestIterationsProgress(request, metrics)) / request.stepExpected;
	if (stepProgress > run.steps.progress) run.steps = { ...run.steps, progress: stepProgress };
	if (metrics.projectedIterations > 0) {
		const projectedFraction = Math.min(1, metrics.completedIterations / metrics.projectedIterations);
		run.steps = { ...run.steps, projectedProgress: (request.before + request.expected * projectedFraction) / request.stepExpected };
	}
	const sim = simProgress(metrics, title, run.simStart, new Date().getTime(), powerTools);
	// The bar reads the whole batch, its finished steps and the running step's fraction, which never falls.
	const { running, progress, groups } = run.steps;
	const fraction = Math.min(1, (running + progress) / Math.max(1, groups.length));
	emitProgress(
		player,
		sim && {
			...sim,
			current: fraction * BAR_RESOLUTION,
			total: BAR_RESOLUTION,
			readout: percentDone(fraction),
		},
	);
};

// A reply to an older request writes nothing: the workers can answer two overlapping counts out of order. Drops counts
// the selected items the cache does not hold, read under the run's key, and the candidate rows it holds apart.
const calculateBulkCombinations = async (host: IndividualSimHost<any>, requestVersion: number) => {
	const { sim, player } = host;
	try {
		// Builds counts off its plan. The stored count stays Gear's.
		const drops = bulkRunMode(sim.getShowPowerTools(), bulkState(player).mode) === 'drops' ? dropsRequest(host) : null;
		// Written before the first await, so the outdated notice follows an edit without waiting for the count's reply.
		if (drops) patchBulkState(player, { dropsCurrentKey: dropsRequestKey(sim, drops) });
		const bulkSettings = drops?.bulkSettings ?? gearRequestSettings(player);
		const hits = drops ? await dropsCacheHits(sim, drops.bulkSettings, drops.overrides) : null;
		const combinationCountResult = await sim.getBulkCombinationCount(hits ? dropsUncachedSettings(bulkSettings, hits) : bulkSettings);
		if (requestVersion !== runOf(player).combinationsRequestVersion) return;
		const dropsCached = hits ? [...hits.rows.values()].reduce((sum, rows) => sum + rows.length, 0) : 0;

		// A selection that gives no combination is the user's to change, shown beside the count, not a crash: the count
		// runs again on every edit, so a crash here would alert on each one.
		if (combinationCountResult.error) {
			patchBulkState(player, {
				combinations: 0,
				combinationsError: combinationCountResult.error.message || i18n.t('bulk_tab.notifications.combinations_failed'),
				dropsCached,
			});
			return;
		}

		patchBulkState(player, {
			combinations: combinationCountResult.combinations,
			combinationsError: null,
			dropsCached,
		});
	} catch (e) {
		host.handleCrash(e);
	}
};

export const refreshBulkCombinations = async (host: IndividualSimHost<any>) => {
	const run = runOf(host.player);
	const requestVersion = ++run.combinationsRequestVersion;
	patchBulkState(host.player, { combinationsPending: true });
	await calculateBulkCombinations(host, requestVersion);
	if (requestVersion !== run.combinationsRequestVersion) {
		return;
	}
	patchBulkState(host.player, { combinationsPending: false });
};

const throwIfBulkAborted = (player: Player<any>, signal: AbortSignal) => {
	if (signal.aborted || runOf(player).isCancelling) {
		throw new Error(i18n.t('bulk_tab.notifications.bulk_sim_aborted'));
	}
};

const runWithBulkAbort = async <T>(player: Player<any>, promise: Promise<T>, signal: AbortSignal): Promise<T> => {
	throwIfBulkAborted(player, signal);

	let abortHandler: (() => void) | null = null;
	const abortPromise = new Promise<never>((_, reject) => {
		abortHandler = () => reject(new Error(i18n.t('bulk_tab.notifications.bulk_sim_aborted')));
		signal.addEventListener('abort', abortHandler, { once: true });
	});

	try {
		return await Promise.race([promise, abortPromise]);
	} finally {
		if (abortHandler) {
			signal.removeEventListener('abort', abortHandler);
		}
	}
};

// `title` names every step of the request on the progress bar in place of the step's own title.
const runCoreBulkSim = async (
	host: IndividualSimHost<any>,
	signal: AbortSignal,
	bulkSettings: BulkSettings,
	overrides: BulkSimOverrides,
	title?: string,
): Promise<CoreBulkSimResult> => {
	const { player } = host;
	return runCoreBulkSimImpl(
		{
			simUI: host,
			throwIfBulkAborted: abortSignal => throwIfBulkAborted(player, abortSignal),
			runWithBulkAbort: (promise, abortSignal) => runWithBulkAbort(player, promise, abortSignal),
			setSimProgress: (metrics, stepTitle) => setSimProgress(player, metrics, title ?? stepTitle, host.sim.getShowPowerTools()),
			debugOptimisationRound: (message, data) => console.debug(`[bulk-core] ${message}`, data ?? ''),
		},
		signal,
		bulkSettings,
		overrides,
	);
};

const abortBulkSimWork = async (host: IndividualSimHost<any>) => {
	const run = runOf(host.player);
	if (run.abortPromise) {
		return run.abortPromise;
	}

	const abortController = run.abortController;
	if (!abortController) return;

	run.abortController = null;
	if (!abortController.signal.aborted) {
		abortController.abort();
	}

	run.abortPromise = (async () => {
		// Narrower than `All`: cancelling a batch must not also cancel a stat-weights or enchants optimizer run.
		await host.sim.signalManager.abortType(RequestTypes.BulkSim);
	})();

	try {
		await run.abortPromise;
	} finally {
		run.abortPromise = null;
	}
};

export const cancelBulkBatch = async (host: IndividualSimHost<any>) => {
	const run = runOf(host.player);
	if (!bulkState(host.player).isRunning || run.isCancelling) return;

	run.isCancelling = true;
	await abortBulkSimWork(host);
};

/** A request as the run sends it, with the `title` `runCoreBulkSim` takes. */
interface BulkSentRequest {
	bulkSettings: BulkSettings;
	overrides: BulkSimOverrides;
	title?: string;
}

/** A request of an encounter's step, with what its result ranks as. */
interface BulkRequestPlan extends BulkSentRequest {
	request: Omit<BulkFinishedRequest, 'result'>;
}

const requestEstimates = (requests: readonly BulkSentRequest[]) =>
	requests.map(({ overrides }) => {
		const candidates = overrides.candidates?.length ?? 0;
		if (overrides.rankToBaseline) return estimateRankToBaselineIterations(candidates);
		return estimateBulkSimIterations(candidates, (overrides.topResults ?? BULK_SIM_DEFAULT_TOP_RESULTS) || candidates);
	});

const sumOf = (counts: readonly number[]) => counts.reduce((sum, count) => sum + count, 0);

/** `group` is the step's bundle group, as its index in the batch's groups. */
interface BulkStepRow {
	row: BulkBuildStep;
	group: number;
}

// An encounter and its steps, in run order. A step's requests are one run's splits.
interface BulkEncounterPlan {
	encounter: BulkEncounterSetup;
	steps: Array<BulkStepRow & { requests: BulkRequestPlan[] }>;
}

type SendRequest = (request: BulkSentRequest) => Promise<CoreBulkSimResult>;

/** Runs requests as one step of the batch and gives their results in order. */
type RunStep = (requests: readonly BulkSentRequest[]) => Promise<CoreBulkSimResult[]>;

/** What a mode adds to the run every mode shares. */
interface BulkModeRun {
	plan: BulkEncounterPlan[];
	/** The rows each encounter ranks, 0 for every row. */
	topResults: number;
	/** A step after the plan's encounters, listed from the start, whose requests it builds from their results. */
	lastStep?: BulkStepRow & { run: (entries: readonly BulkEncounterResults[], runStep: RunStep) => Promise<void> };
	/** Wraps how the plan's requests are sent, from the gear the run starts on. */
	sendWith?: (send: SendRequest, baseGear: Gear) => SendRequest;
	/** Sends the mode's own analytics events once the run starts. */
	track?: () => void;
	/** The mode's own fields beside its results. */
	fields?: () => Partial<Omit<BulkSlice, 'v'>>;
}

interface CurrentBuild {
	talentsString: string;
	rotation: APLRotation;
}

// The loaded encounter under the name the run card's picker shows: the first preset or saved encounter it equals, else Custom.
const loadedEncounterSetup = (host: IndividualSimHost<any>): BulkEncounterSetup => {
	const encounter = host.sim.encounter.toProto();
	const loaded = pickableBulkEncounters(host).find(entry => isLoadedEncounter(entry.encounter, encounter));
	return { name: loaded?.name ?? i18n.t('common.custom'), isCurrent: false, encounter };
};

const gearModePlan = (
	host: IndividualSimHost<any>,
	{ talentsString, rotation }: CurrentBuild,
	{ bulkSettings, overrides }: BulkSentRequest,
): BulkEncounterPlan[] => {
	const encounter = loadedEncounterSetup(host);
	const bundle = {
		talents: { name: '', talentsString, isCurrent: true },
		rotation: { name: '', isCurrent: true, rotation },
		settings: { name: '', isCurrent: true, settings: null },
	};
	return [
		{
			encounter,
			steps: [
				{
					row: bulkBuildStep({ encounter, bundle }),
					group: 0,
					requests: [
						{
							request: { reference: true, talents: bundle.talents, rotation: bundle.rotation, settings: null, setups: null },
							bulkSettings,
							overrides: { encounter: encounter.encounter, ...overrides },
						},
					],
				},
			],
		},
	];
};

// A request's setups are keyed by the gear as sent, which is the gear the sim's rows carry. Every request sends its
// candidates, an empty list too: given a baseline gear and no candidates, the sim would generate them. Every request asks
// for the batch's top results, every candidate with All, so a cap that covers a request's candidates shows them all and
// culls none. No request sends bulk settings: its gear setups already carry its enchant presets, so Gear-mode picks stay
// out of its seed.
const buildsModePlan = (host: IndividualSimHost<any>, current: CurrentBuild, topResults: number, rankingMetric: PrecisionMetric): BulkEncounterPlan[] => {
	const { sim, player } = host;
	const slice = bulkState(player);
	const reference = {
		gear: player.getGear(),
		bonusStats: player.getBonusStats(),
		isEnchanter: player.hasProfession(Profession.Enchanting),
		settings: readSavedSettings(host),
	};
	const bundles = bulkBundleRuns(
		{ gear: reference.gear, bonusStats: reference.bonusStats, ...current, settings: reference.settings },
		pickableBulkBundleParts(host),
		slice.bundles,
		slice.currentBundleChecked,
	);
	const enchantPicks = bulkEnchantPickRuns(bulkEnchantPickEntries(slice.enchantPresets), slice.buildEnchantPresets);
	const plans = bulkBundlePlans(bundles, bulkGearSetSetups(player, enchantPicks));
	const encounters = bulkEncounterRuns(sim.encounter.toProto(), pickableBulkEncounters(host), slice.encounters, player.getHealingModel());
	const runs = bulkPlanRuns(
		bulkBuildPlan(plans, reference, build => player.getResolvedAplRotationForBuild(build)),
		encounters,
	);
	return encounters.flatMap(encounter => {
		const steps = runs
			.filter(run => run.encounter === encounter)
			.map(run => ({
				row: bulkBuildStep(run),
				group: run.group,
				requests: run.requests.map((request): BulkRequestPlan => ({
					request: {
						reference: request.baselineGear === null,
						talents: run.bundle.talents,
						rotation: run.bundle.rotation,
						settings: run.bundle.settings,
						setups: {
							byGearKey: new Map(request.candidates.map(setup => [gearIdentityKey(setup.gear), setup])),
							baseline: request.baselineSetup,
						},
					},
					bulkSettings: BulkSettings.create(),
					overrides: {
						encounter: encounter.encounter,
						healingModel: encounter.healingModel,
						settings: run.bundle.settings.settings ?? undefined,
						build: request.override,
						candidates: request.candidates.map(setup => setup.gear),
						baselineGear: request.baselineGear ?? undefined,
						topResults,
						rankingMetric,
					},
				})),
			}));
		return steps.length ? [{ encounter, steps }] : [];
	});
};

const gearModeRun = (host: IndividualSimHost<any>, current: CurrentBuild, topResults: number): BulkModeRun => ({
	plan: gearModePlan(host, current, { bulkSettings: gearRequestSettings(host.player), overrides: { topResults, ...rankingOverrides(host, 'gear') } }),
	topResults,
});

// Gear's one step on the Drops request, which sims only the selected items the cache does not hold, by its own read
// rather than the count's, and ranks every row. Combined gain is the step after it.
const dropsModeRun = (host: IndividualSimHost<any>, current: CurrentBuild, runMetric: PrecisionMetric): BulkModeRun => {
	const { sim, player } = host;
	const slice = bulkState(player);
	const drops = dropsRequest(host);
	const plan = gearModePlan(host, current, drops);
	// The selected sources and items, the request's key and the side the request was built from. Its results group by the
	// sources and the side.
	const runSources = slice.dropsSources;
	const runSelected = drops.bulkSettings.items;
	const runKey = dropsRequestKey(sim, drops);
	const runFaction = player.getFaction();
	let combined: ReadonlyMap<string, BulkDropsCombined> | null = null;

	// One request for every card's combined set, on the Drops request's encounter, target and metric. It ranks to the
	// baseline, so every set is a row and none is culled.
	const runCombined = async (entries: readonly BulkEncounterResults[], runStep: RunStep) => {
		const { results } = entries[0];
		const sets = dropsCombinedSets(player.sim.db, results, runSources, runFaction, runMetric);
		const candidates = dropsCombinedCandidates(sets);
		if (!candidates.length) return;
		const { encounter, targetErrorPct, rankingMetric, scoreWeights } = drops.overrides;
		const [result] = await runStep([
			{
				bulkSettings: BulkSettings.create(),
				overrides: { encounter, candidates, rankToBaseline: true, targetErrorPct, rankingMetric, scoreWeights },
				title: i18n.t('bulk_tab.progress.combined_gain_rounds'),
			},
		]);
		combined = dropsCombinedGains(sets, result, results.currentGear);
	};

	// The Combined gain step is a group of its own, so the time left never predicts it from the Drops request.
	return {
		plan,
		topResults: 0,
		track: () => {
			const groups = dropsZoneGroups(runSources, dropsNamesOf(player.sim.db));
			trackEvent({
				action: 'sim',
				category: 'drops',
				label: 'run',
				value: runSelected.length,
				additionalData: {
					item_count: runSelected.length,
					sources: runSources.length,
					zones: groups.length,
					combined_gain: String(slice.dropsCombinedGain),
				},
			});
			for (const group of groups)
				trackEvent({
					action: 'sim',
					category: 'drops_zone',
					label: group.name,
					additionalData: { source_type: group.sourceType, sources: group.keys.length },
				});
		},
		lastStep: slice.dropsCombinedGain ? { row: plan[0].steps[0].row, group: 1, run: runCombined } : undefined,
		// The recount after the store moves the cached rows from the count to the held count.
		sendWith: (send, baseGear) => async request => {
			const hits = await dropsCacheHits(sim, request.bulkSettings, request.overrides);
			if (!hits) return send(request);
			const uncached = dropsUncachedRequest(request.bulkSettings, request.overrides, hits);
			trackEvent({
				action: 'sim',
				category: 'drops',
				label: 'cache',
				value: hits.rows.size,
				additionalData: {
					cached: sumOf([...hits.rows.values()].map(rows => rows.length)),
					simmed: uncached.bulkSettings.items.length,
				},
			});
			const result = await send(uncached);
			await storeDropsRows(hits, uncached.bulkSettings, result, baseGear);
			await refreshBulkCombinations(host);
			return withDropsCachedRows(sim, result, hits);
		},
		fields: () => ({
			dropsRunSources: runSources,
			dropsRunSelected: runSelected,
			dropsRunKey: runKey,
			dropsRunFaction: runFaction,
			dropsCombined: combined,
		}),
	};
};

// Moves the step model to `step` as each request starts, and stores the step's weight and time.
const runBatchStep = async (
	host: IndividualSimHost<any>,
	signal: AbortSignal,
	step: number,
	requests: readonly BulkSentRequest[],
	send: SendRequest,
): Promise<CoreBulkSimResult[]> => {
	const { player } = host;
	const run = runOf(player);
	const expected = requestEstimates(requests);
	const stepExpected = sumOf(expected);
	const stepStartedAt = Date.now();
	run.steps = { ...run.steps, weights: run.steps.weights.map((weight, index) => (index === step ? stepExpected : weight)) };
	const results: CoreBulkSimResult[] = [];
	let before = 0;
	for (const [index, request] of requests.entries()) {
		throwIfBulkAborted(player, signal);
		run.steps = { ...run.steps, running: step, progress: before / stepExpected, projectedProgress: before / stepExpected };
		run.request = { before, expected: expected[index], stepExpected, fraction: 0 };
		before += expected[index];
		// The last frame with the moved steps, not a reset: an unmeasured frame drops the bar's readout line until
		// the request's first tick, which moves the dialog at every request.
		emitProgress(player, run.progress);
		run.simStart = new Date().getTime();
		results.push(await send(request));
	}
	run.steps = { ...run.steps, seconds: [...run.steps.seconds, (Date.now() - stepStartedAt) / 1000] };
	return results;
};

// What a run that ranks on the Score weighs. Gear's rows all run to the Target ±. Drops' leave on their own.
const scoreRunOf = (host: IndividualSimHost<any>, runMode: BulkMode): BulkScoreRun | undefined => {
	const { scoreWeights } = rankingOverrides(host, runMode);
	if (!scoreWeights) return undefined;
	const { precisionMode, target } = host.sim.getRunPrecision();
	return { weights: scoreWeights, targetErrorPct: runMode === 'gear' && precisionMode === 'target' ? target : 0 };
};

export const runBulkBatch = async (host: IndividualSimHost<any>) => {
	const { sim, player } = host;
	const run = runOf(player);
	if (bulkState(player).isRunning) return;

	const powerTools = sim.getShowPowerTools();
	const runMode = bulkRunMode(powerTools, bulkState(player).mode);
	const builds = runMode === 'builds';
	const topResults = bulkTopResults(powerTools, bulkState(player));
	const metric = rankingMetricOf(host, runMode);
	const current = { talentsString: player.getTalentsString(), rotation: APLRotation.clone(player.aplRotation) };
	// Read before `waitForInit`: Simulate is enabled only once the sim is ready, so the database is loaded.
	const mode: BulkModeRun = builds
		? { plan: buildsModePlan(host, current, topResults, metric), topResults }
		: runMode === 'drops'
			? dropsModeRun(host, current, metric)
			: gearModeRun(host, current, topResults);
	const score = scoreRunOf(host, runMode);
	const { plan, lastStep } = mode;
	if (!plan.length) return;

	trackEvent({
		action: 'sim',
		category: 'simulate',
		label: 'batch',
		value: builds ? plan.flatMap(encounterPlan => encounterPlan.steps.flatMap(step => step.requests)).length : bulkState(player).combinations,
		additionalData: { mode: runMode },
	});
	mode.track?.();
	const startedAt = Date.now();

	run.isCancelling = false;
	const planSteps = plan.flatMap(encounterPlan => encounterPlan.steps);
	const stepRows: BulkStepRow[] = lastStep ? [...planSteps, lastStep] : planSteps;
	run.steps = {
		rows: stepRows.map(step => step.row),
		groups: stepRows.map(step => step.group),
		// The last step's weight is set once its requests are built.
		weights: stepRows.map((_, index) => (index < planSteps.length ? sumOf(requestEstimates(planSteps[index].requests)) : 0)),
		seconds: [],
		running: 0,
		progress: 0,
		projectedProgress: 0,
	};
	// The progress dialog mounts on `isRunning` and takes the steps from the progress there, before the first stage reports.
	setCandidateGearProgress(player);
	const modeFields = BULK_MODE_FIELDS[runMode];
	patchBulkState(player, { isRunning: true });
	run.abortController = new AbortController();
	run.abortPromise = null;
	const abortSignal = run.abortController.signal;

	await sim.waitForInit();
	const resultsPatch = (results: BulkEncounterResults[] | null) => {
		const patch: Partial<Omit<BulkSlice, 'v'>> = { ...mode.fields?.() };
		patch[modeFields.results] = results;
		return patch;
	};
	const entries: BulkEncounterResults[] = [];
	let runError: unknown = null;

	try {
		// This has to name both: a batch replaces an in-flight single sim, and it replaces a previous
		// batch, which naming one would drop.
		await sim.signalManager.abortType(RequestTypes.IndividualSim | RequestTypes.BulkSim);
		run.simStart = new Date().getTime();
		const baseGear = player.getGear();
		patchBulkState(player, { runGear: baseGear, ...resultsPatch(null) });

		if (!builds) await refreshBulkCombinations(host);

		const send: SendRequest = ({ bulkSettings, overrides, title }) => runCoreBulkSim(host, abortSignal, bulkSettings, overrides, title);
		const sendPlanned = mode.sendWith?.(send, baseGear) ?? send;
		let stepIndex = 0;
		for (const encounterPlan of plan) {
			const finished: BulkFinishedRequest[] = [];
			for (const { requests } of encounterPlan.steps) {
				const results = await runBatchStep(host, abortSignal, stepIndex++, requests, sendPlanned);
				finished.push(...requests.map(({ request }, index) => ({ ...request, result: results[index] })));
			}
			// Pushed only once every request finished, so a cancel or error mid-encounter drops the encounter.
			entries.push({
				name: encounterPlan.encounter.name,
				isCurrent: encounterPlan.encounter.isCurrent,
				duration: encounterPlan.encounter.encounter.duration,
				durationVariation: encounterPlan.encounter.encounter.durationVariation,
				results: rankEncounterResults(finished, baseGear, mode.topResults, metric, score),
			});
		}
		// After the push, so a cancel or error here keeps the run's own results. Its requests go out as they are, as the
		// Drops cache stores the Drops request alone.
		await lastStep?.run(entries, requests => runBatchStep(host, abortSignal, stepIndex, requests, send));
		// A last step with nothing to send still ends the bar at the batch's end.
		if (lastStep && run.steps.running < stepIndex && run.progress) {
			emitProgress(player, { ...run.progress, current: BAR_RESOLUTION, total: BAR_RESOLUTION, readout: percentDone(1) });
		}
	} catch (error) {
		runError = error;
		console.error(error);
		if (error instanceof SimError) reportSimError(error, sim.getLastUsedRngSeed());
		const errorMessage = error instanceof Error ? error.message : typeof error === 'string' ? error : undefined;
		if (!run.isCancelling && errorMessage) {
			toastManager.add({
				variant: 'error',
				body: withoutUserErrorMark(errorMessage),
			});
		}
	} finally {
		const wasCancelling = run.isCancelling;
		// Tracking reports the error that the toast's generic message wraps.
		const failure = runError === null ? undefined : messageOf(runError instanceof Error ? (runError.cause ?? runError) : runError);
		// Stat weights and the stat sweep abort every request. The batch then ends on an aborted outcome, which `runCoreBulkSim` throws with no message.
		const cancelled = wasCancelling || failure === '';
		trackSimOutcome(
			'simulate',
			cancelled ? 'batch_cancel' : failure !== undefined ? 'batch_error' : 'batch_complete',
			startedAt,
			cancelled ? undefined : failure,
			{
				mode: runMode,
			},
		);
		if (wasCancelling || runError) {
			await abortBulkSimWork(host);
		}
		await player.setGearAsync(bulkState(player).runGear!);
		if (wasCancelling) {
			toastManager.add({
				variant: 'error',
				body: i18n.t('bulk_tab.notifications.bulk_sim_cancelled'),
			});
		}
		run.isCancelling = false;
		patchBulkState(player, entries.length ? { isRunning: false, ...resultsPatch(entries) } : { isRunning: false });
	}
};
