import { PrecisionOptions } from '@features/components/PrecisionOptions';
import { resultInputsKey } from '@features/results/model/result_freshness';
import { showsEpRatios } from '@features/results/model/sim_results';
import { runningReadout } from '@features/results/model/target_precision';
import { StatFilterPopover, useStatFilter } from '@features/stat-filters';
import {
	type EpMetric,
	type EpMetricResult,
	EpMetricStatus,
	EpPlanMetric,
	ErrorOutcomeType,
	type ProgressMetrics,
	type StatWeightsResult,
} from '@generated/proto/api';
import { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { type DisplayMetrics, useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useReadyStoreSubscribe } from '@sim/hooks/useReadyStoreSubscribe';
import { useSimStore } from '@sim/hooks/useSimStore';
import { useStatWeights } from '@sim/hooks/useStatWeights';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { useUiStore } from '@sim/hooks/useUiStore';
import { UnitStat } from '@sim/proto/stats';
import { precisionRunnable } from '@sim/settings/precision';
import {
	EP_REFERENCE_FIELDS,
	type EpReferenceGroup,
	epReferencePicks,
	STAT_WEIGHTS_PRECISION_DEFAULTS,
	type StatWeightActionSettings,
} from '@sim/settings/stat_weight_settings';
import { subscribeGated } from '@sim/state/batch';
import { shallowArrayEquals, type StoreSubscribe, subscribeAll, subscribePlayerField, subscribeStatWeightsChange } from '@sim/state/subscriptions';
import { formatToNumber } from '@sim/utils/format';
import { timeRemainingAtRate } from '@sim/utils/math';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { Dialog } from '@ui-kit/Dialog';
import { DialogColumns } from '@ui-kit/DialogColumns';
import {
	ProgressTrackerDialog,
	type ProgressTrackerHandle,
	type ProgressTrackerProgress,
	type ProgressTrackerState,
	TimeLeft,
} from '@ui-kit/ProgressTrackerDialog';
import { toastManager } from '@ui-kit/Toast';
import { Tooltip } from '@ui-kit/Tooltip';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { trackEvent } from '../../../../tracking/utils';
import { epWeightsWithoutExcluded } from '../../model/ep_math';
import { buildEpPlan, EP_METRICS, epReferenceChoices, epReferences, shownEpMetrics, weighableStats } from '../../model/ep_plan';
import { columnEntries, combineEp, type EpEntry, epMetricResult, widestEntry, withEpEntries } from '../../model/ep_result';
import { epFilterScope, isEpStat, withWeaponSkillEpPseudoStats } from '../../model/ep_unit_stats';
import { currentEpColumn, metricColumns } from '../../model/stats_table';
import { SavedEpWeights } from '../SavedEpWeights';
import { EpFormulaStrip } from './EpFormulaStrip';
import { EpHiddenColumns } from './EpHiddenColumns';
import { type EpLastRun, EpRunSummary } from './EpRunSummary';
import { type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';
import { EpWeightsOptions } from './EpWeightsOptions';
import { EpWeightsTable } from './EpWeightsTable';
import { type ApplyEpAction, type EpColumn, type EpColumnReference, type EpReferencePick, StatsType } from './types';
import { buildMetricColumns, droppedMetricText, EP_TOOLTIP_ID, metricName, missingValuesReason, modalText, statName, targetText } from './utils';

const precisionText = (key: string) => i18n.t(`sidebar.buttons.stat_weights.precision.${key}`);
const listOf = (names: string[]) => new Intl.ListFormat(i18n.language, { type: 'conjunction' }).format(names);

// In the order the reference rows pin to the top.
const REFERENCE_TAG_KEYS: ReadonlyArray<[EpReferenceGroup, string]> = [
	['damage', 'dps_tps_reference'],
	['healing', 'healing_reference'],
	['mitigation', 'mitigation_reference'],
];

interface RunFacts {
	iterations: number;
	seconds: number;
	/** The sim inputs as Calculate found them. */
	inputsKey: unknown[];
}

const trackerProgress = (metrics: ProgressMetrics, powerTools: boolean): ProgressTrackerProgress => ({
	current: metrics.completedIterations,
	total: metrics.totalIterations,
	readout: runningReadout(metrics, powerTools, i18n.t('sidebar.buttons.stat_weights.modal.ep')),
});

const showError = (error: any) => {
	console.error(error);
	toastManager.add({
		variant: 'error',
		body: error?.message || i18n.t('sidebar.buttons.stat_weights.modal.notifications.failed'),
	});
};

export interface EpWeightsDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	settings: StatWeightActionSettings;
}

export const EpWeightsDialog = ({ open, onOpenChange, settings }: EpWeightsDialogProps) => {
	const host = useSimHost();
	const { player, sim } = host;
	const individualConfig = useSpecConfig();

	const gearChange = subscribeAll([subscribePlayerField(player, 'gear'), subscribePlayerField(player, 'itemSwap')]);
	const mainHandArmed = useStoreSubscribe(gearChange, () => player.holdsWeaponIn(ItemSlot.ItemSlotMainHand));
	const offHandArmed = useStoreSubscribe(gearChange, () => player.holdsWeaponIn(ItemSlot.ItemSlotOffHand));
	const epPseudoStats = useMemo(
		() =>
			withWeaponSkillEpPseudoStats(individualConfig.epPseudoStats || [], individualConfig.displayWeaponSkillGroups, slot =>
				slot === ItemSlot.ItemSlotMainHand ? mainHandArmed : offHandArmed,
			),
		[individualConfig, mainHandArmed, offHandArmed],
	);

	const [statsType, setStatsType] = useState<StatsType>(StatsType.Ep);
	const [result, setResult] = useState<StatWeightsResult | null>(null);
	const [runFacts, setRunFacts] = useState<RunFacts | null>(null);
	const [progress, setProgress] = useState<ProgressTrackerState>({ stage: 'initializing' });
	const progressRef = useRef<ProgressTrackerHandle>(null);
	const statProgressRef = useRef<EpStatProgressHandle>(null);
	const powerTools = useUiStore('showPowerTools');
	// When the run started and its iterations as last reported. Target ± moves the total as each round projects it.
	const runCounts = useRef({ startedAt: 0, completed: 0, total: 0 });
	const {
		isRunning,
		isAborting,
		abort,
		start: startStatWeights,
	} = useStatWeights({
		onProgress: metrics => {
			// The result's message carries no counts and no ±, so the bar keeps the last report until the dialog closes.
			if (!metrics.finalWeightResult) {
				progressRef.current?.setProgress(trackerProgress(metrics, powerTools));
				statProgressRef.current?.setProgress(metrics.weightStats, metrics.weightDroppedMetrics);
			}
			// The result and error reports carry no counts.
			if (metrics.totalIterations) Object.assign(runCounts.current, { completed: metrics.completedIterations, total: metrics.totalIterations });
		},
	});
	const secondsRemaining = () => {
		const { startedAt, completed, total } = runCounts.current;
		return timeRemainingAtRate((Date.now() - startedAt) / 1000, completed, total);
	};

	const simDisplayMetrics = useDisplayMetrics(sim);
	// A gear planner never computes weights, so none of the computed columns apply: only the
	// editable Current EP column is left.
	const editOnly = !!host.simDisabled;
	const isHealingSpec = player.playerSpec.isHealingSpec;
	const metrics = useMemo(() => (editOnly ? [] : shownEpMetrics(simDisplayMetrics, isHealingSpec)), [editOnly, simDisplayMetrics, isHealingSpec]);
	const shows = (group: keyof DisplayMetrics) => metrics.some(metric => metric.group === group);
	const showThreatMetrics = shows('threat');
	const showEpRatios = showsEpRatios({ damage: shows('damage'), healing: shows('healing'), threat: showThreatMetrics });

	const picks = useStoreSubscribe(subscribePlayerField(player, 'epRefStat'), () => epReferencePicks(player));
	const references = useMemo(() => epReferences(individualConfig, picks), [individualConfig, picks]);
	const epStatSet = useMemo(
		() => ({ epStats: weighableStats(individualConfig, metrics, references), epPseudoStats }),
		[individualConfig, metrics, references, epPseudoStats],
	);
	const scope = useMemo(() => epFilterScope(epStatSet), [epStatSet]);
	const statFilter = useStatFilter('ep', scope);
	const epWeights = usePlayerStore('epWeights');
	const saved = useStoreSubscribe(subscribeStatWeightsChange(settings), () => ({
		excludedStats: settings.excludedStats,
		excludedPseudoStats: settings.excludedPseudoStats,
		precision: settings.precision,
	}));
	// The precision block is a power tool. Without it a calculation takes the defaults and leaves the saved precision
	// alone.
	const precision = powerTools ? saved.precision : STAT_WEIGHTS_PRECISION_DEFAULTS;
	const defaultIterations = useSimStore('iterations');

	// The key is built on every store write, so it is tracked only while the open dialog shows a run.
	const inputsSource = useMemo<StoreSubscribe>(() => onChange => subscribeGated(sim.store.subscribe, resultInputsKey, onChange, shallowArrayEquals), [sim]);
	const liveInputsKey = useReadyStoreSubscribe(inputsSource, () => resultInputsKey(sim.store.getState()), open && runFacts !== null);
	const setupChanged = !!runFacts && !!liveInputsKey && !shallowArrayEquals(runFacts.inputsKey, liveInputsKey);

	const plan = useMemo(
		() => buildEpPlan({ ...epStatSet, metrics, references, excluded: saved, precision }),
		[epStatSet, metrics, references, saved, precision],
	);
	const lockedReason = useCallback(
		(stat: UnitStat) => {
			const measured = plan.metrics.filter(({ reference }) => stat.isStat() && reference === stat.getStat());
			return measured.length
				? modalText('weigh.locked', { metric: listOf(measured.map(({ metric }) => metricName(metric))), reference: statName(stat.getStat()) })
				: undefined;
		},
		[plan],
	);
	const isReferenceStat = useCallback((stat: UnitStat) => lockedReason(stat) !== undefined, [lockedReason]);
	const isExcluded = useCallback(
		(stat: UnitStat) =>
			stat.isStat() ? saved.excludedStats.includes(stat.getStat()) && !isReferenceStat(stat) : saved.excludedPseudoStats.includes(stat.getPseudoStat()),
		[saved, isReferenceStat],
	);

	// A failed answer leaves the result as it is and is not asked for again until a reference or the result changes.
	useEffect(() => {
		if (!result?.measurement) return;
		const wanted = result.metrics.map(({ metric }) => EpPlanMetric.create({ metric, reference: references[EP_METRICS[metric].reference] }));
		if (wanted.every(({ reference }, index) => reference === result.metrics[index].reference)) return;
		let stale = false;
		sim.recomputeStatWeights(result.measurement, wanted).then(
			recomputed => {
				if (!stale) setResult(recomputed);
			},
			error => {
				if (!stale) showError(error);
			},
		);
		return () => {
			stale = true;
		};
	}, [sim, result, references]);

	const writeEntries = useCallback((entries: EpEntry[]) => player.setEpWeights(withEpEntries(player.getEpWeights(), entries)), [player]);
	// A stat the run weighed without a row of its own, such as Armor without modifiers, keeps its saved EP.
	const included = useCallback((entries: EpEntry[]) => entries.filter(({ stat }) => isEpStat(stat, epStatSet) && !isExcluded(stat)), [epStatSet, isExcluded]);
	const restoreDefaults = useCallback(
		() =>
			player.setEpWeights(
				epWeightsWithoutExcluded(individualConfig.defaults.epWeights, player.getEpWeights(), {
					excludedStats: saved.excludedStats.filter(stat => isExcluded(UnitStat.fromStat(stat))),
					excludedPseudoStats: saved.excludedPseudoStats,
				}),
			),
		[player, individualConfig, saved, isExcluded],
	);

	const savedEpRatios = useStoreSubscribe(subscribePlayerField(player, 'epRatios'), () => player.getEpRatios());
	// A metric the display toggles leave out weighs nothing here. The saved ratios keep it.
	const epRatios = useMemo(() => savedEpRatios.map((ratio, index) => (metrics.some(({ metric }) => metric === index) ? ratio : 0)), [savedEpRatios, metrics]);
	const setEpRatio = useCallback(
		(metric: EpMetric, ratio: number) => {
			const next = player.getEpRatios();
			next[metric] = ratio;
			player.setEpRatios(next);
		},
		[player],
	);

	// Only the table drops a metric with ratio 0. The run still weighs it, so its column can be shown again with no new run.
	const [zeroRatioColumnsShown, setZeroRatioColumnsShown] = useState(false);
	const zeroRatioMetrics = useMemo(() => (showEpRatios ? metrics.filter(({ metric }) => !epRatios[metric]) : []), [showEpRatios, metrics, epRatios]);
	const tableMetrics = useMemo(
		() => (zeroRatioColumnsShown ? metrics : metrics.filter(entry => !zeroRatioMetrics.includes(entry))),
		[zeroRatioColumnsShown, metrics, zeroRatioMetrics],
	);
	const shownMetricColumns = useMemo(() => metricColumns(metrics), [metrics]);
	const tableMetricColumns = useMemo(
		() => shownMetricColumns.filter(({ metric }) => tableMetrics.some(entry => entry.metric === metric)),
		[shownMetricColumns, tableMetrics],
	);
	const columnLabel = useCallback(
		(metric: EpMetric) => shownMetricColumns.find(column => column.metric === metric && column.type === statsType)?.label ?? '',
		[shownMetricColumns, statsType],
	);

	// One pick per group: its heading names the group's EP columns among all the shown metrics, folded or not.
	const groupPick = useCallback(
		(group: EpReferenceGroup): EpReferencePick => ({
			stat: references[group],
			heading: modalText('reference_pick.heading', {
				columns: listOf(
					shownMetricColumns.filter(column => column.type === 'ep' && EP_METRICS[column.metric].reference === group).map(({ label }) => label),
				),
			}),
			choices: epReferenceChoices(individualConfig, group).map(stat => ({ stat, name: statName(stat) })),
			onPick: stat => player.setRefStat(EP_REFERENCE_FIELDS[group], stat),
		}),
		[shownMetricColumns, references, individualConfig, player],
	);
	const referencePick = useCallback(
		(metric: EpMetric): EpColumnReference => {
			// The values divide by the result's reference until the result is computed again.
			const shown = (result && epMetricResult(result, metric)?.reference) ?? references[EP_METRICS[metric].reference];
			return { label: modalText('reference_pick.per', { reference: statName(shown) }), pick: groupPick(EP_METRICS[metric].reference) };
		},
		[result, references, groupPick],
	);

	const columns = useMemo(
		(): EpColumn[] => [
			...buildMetricColumns(
				tableMetricColumns,
				plan,
				result,
				({ metric, type }) => result && writeEntries(included(columnEntries(result, metric, type))),
				referencePick,
			),
			{ ...currentEpColumn(), id: 'current-ep', onCopy: restoreDefaults },
		],
		[tableMetricColumns, plan, result, included, writeEntries, referencePick, restoreDefaults],
	);

	const referenceRows = useMemo(
		() =>
			REFERENCE_TAG_KEYS.filter(([group]) => metrics.some(({ reference }) => reference === group)).map(([group, key]) => ({
				stat: references[group],
				tag: { text: modalText(key), pick: groupPick(group) },
			})),
		[metrics, references, groupPick],
	);
	const referenceTags = useCallback(
		(stat: UnitStat) => referenceRows.filter(row => stat.isStat() && stat.getStat() === row.stat).map(({ tag }) => tag),
		[referenceRows],
	);
	const tableStats = useMemo(() => {
		const pinned = [...new Set(referenceRows.map(({ stat }) => stat))].flatMap(reference =>
			statFilter.shown.filter(stat => stat.isStat() && stat.getStat() === reference),
		);
		return [...pinned, ...statFilter.shown.filter(stat => !pinned.includes(stat))];
	}, [referenceRows, statFilter.shown]);

	// A spec with one metric applies that metric's column, whatever its saved ratios.
	const applyRatios = useMemo(
		() => (showEpRatios || !metrics[0] ? epRatios : epRatios.map((_, index) => (index === metrics[0].metric ? 1 : 0))),
		[showEpRatios, metrics, epRatios],
	);
	// With every shown ratio at 0 there is nothing to apply, and the sum would only write 0.
	const noTerms = showEpRatios && !metrics.some(({ metric }) => applyRatios[metric]);
	const combinedEp = useMemo(() => result && combineEp(result, applyRatios, 'ep'), [result, applyRatios]);
	// What Apply writes and New EP shows, in the shown kind.
	const combined = useMemo(
		() => (result ? (statsType === StatsType.Ep ? combinedEp : combineEp(result, applyRatios, 'weight')) : null),
		[result, statsType, combinedEp, applyRatios],
	);
	const applyEntries = useMemo(
		() => (combined && !noTerms && combined.blockedBy === undefined ? included(combined.entries) : []),
		[combined, noTerms, included],
	);
	const apply = useMemo((): ApplyEpAction | undefined => {
		if (!metrics.length) return undefined;
		const blockedBy = !result ? metrics[0].metric : combined?.blockedBy;
		const blockedReason =
			noTerms && result ? modalText('formula.no_terms') : blockedBy === undefined ? undefined : missingValuesReason(result, blockedBy, statsType);
		const widest = widestEntry(applyEntries);
		return {
			label: showEpRatios ? modalText('formula.apply') : modalText('formula.apply_metric', { metric: columnLabel(metrics[0].metric) }),
			disabled: !!blockedReason,
			note:
				blockedReason ??
				(widest &&
					modalText('formula.widest', {
						ci: widest.stat.storedEpToShown(widest.ci).toFixed(2),
						stat: widest.stat.getWeightName(player.getClass()),
					})),
			onClick: () => writeEntries(applyEntries),
		};
	}, [metrics, result, showEpRatios, noTerms, combined, statsType, applyEntries, columnLabel, player, writeEntries]);

	const handleOpenChange = useCallback(
		(next: boolean) => {
			onOpenChange(next);
			if (!next) abort().catch(console.error);
		},
		[onOpenChange, abort],
	);

	const onCancel = useCallback(() => {
		if (isAborting) return;
		abort().catch(error => {
			console.error('Error on stat weight abort!');
			console.error(error);
		});
	}, [abort, isAborting]);

	const onCalculate = useCallback(async () => {
		trackEvent({ action: 'sim', category: 'stat_weights', label: 'calculate' });
		if (isRunning) return;
		setProgress({ stage: 'running' });
		const inputsKey = resultInputsKey(sim.store.getState());
		runCounts.current = { startedAt: Date.now(), completed: 0, total: 0 };

		try {
			const next = await startStatWeights({ plan, iterations: plan.target ? undefined : precision.iterations || undefined });
			if (!next.error) {
				const { startedAt, completed } = runCounts.current;
				setResult(next);
				setRunFacts({ iterations: completed, seconds: (Date.now() - startedAt) / 1000, inputsKey });
			} else if (next.error.type === ErrorOutcomeType.ErrorOutcomeAborted)
				toastManager.add({ variant: 'info', body: i18n.t('sidebar.buttons.stat_weights.modal.notifications.cancelled') });
		} catch (error) {
			showError(error);
		}
	}, [plan, precision, isRunning, startStatWeights, sim]);

	// A fixed count needs power tools, and with them a count of 0 runs the sim's iteration setting.
	const calculateLabel = useMemo(() => {
		if (!plan.target) return modalText('run.calculate_iterations', { iterations: formatToNumber(precision.iterations || defaultIterations) });
		const targeted = plan.metrics.filter(({ targeted }) => targeted).map(({ metric }) => metricName(metric));
		if (!targeted.length || !(plan.target.epCi > 0)) return modalText('calculate');
		return modalText('run.calculate_target', { metric: listOf(targeted), target: targetText(plan.target.epCi) });
	}, [plan, precision, defaultIterations]);

	const lastRun = useMemo((): EpLastRun | undefined => {
		if (!runFacts || !result) return undefined;
		const target = result.plan?.target;
		const measured = metrics.flatMap(({ metric }) => epMetricResult(result, metric) ?? []);
		const isTargeted = (entry: EpMetricResult) => entry.targeted && entry.status === EpMetricStatus.EpMetricStatusMeasured;
		const namesOf = (targeted: boolean) => measured.filter(entry => isTargeted(entry) === targeted).map(({ metric }) => metricName(metric));
		return {
			iterations: runFacts.iterations,
			seconds: runFacts.seconds,
			target: target && { ci: targetText(target.epCi), targeted: namesOf(true), notTargeted: namesOf(false) },
			setupChanged,
		};
	}, [runFacts, result, metrics, setupChanged]);

	return (
		<Dialog
			open={open}
			onOpenChange={handleOpenChange}
			testId="ep-weights-menu"
			size="xl"
			scrollContents
			title={i18n.t('sidebar.buttons.stat_weights.modal.title')}>
			<DialogColumns.Root>
				<DialogColumns.Main>
					<p>
						{i18n.t('sidebar.buttons.stat_weights.modal.current_ep_description')}
						{!editOnly && (
							<>
								<br />
								{i18n.t('sidebar.buttons.stat_weights.modal.copy_icon_description')}
							</>
						)}
					</p>
					{!editOnly && (
						<EpRunSummary
							lastRun={lastRun}
							calculate={{
								label: calculateLabel,
								disabled: isRunning || !precisionRunnable(precision) || !metrics.length,
								onClick: () => void onCalculate(),
							}}
						/>
					)}
					{apply && (
						<EpFormulaStrip
							formula={
								showEpRatios
									? {
											terms: metrics
												.filter(({ metric }) => epRatios[metric])
												.map(({ metric }) => ({
													metric,
													label: columnLabel(metric),
													ratio: epRatios[metric],
													blocked: !!result && missingValuesReason(result, metric, statsType) !== undefined,
												})),
											addable: zeroRatioMetrics.map(({ metric }) => ({ metric, label: columnLabel(metric) })),
											onRatioChange: setEpRatio,
											onAdd: metric => setEpRatio(metric, 1),
										}
									: undefined
							}
							apply={apply}
						/>
					)}
					{zeroRatioMetrics.length > 0 && (
						<EpHiddenColumns
							zeroRatioMetricNames={zeroRatioMetrics.map(({ metric }) => metricName(metric))}
							columnsShown={zeroRatioColumnsShown}
							onColumnsShownChange={setZeroRatioColumnsShown}
						/>
					)}
					<EpWeightsTable
						columns={columns}
						metrics={tableMetrics}
						stats={tableStats}
						referenceTags={referenceTags}
						statsType={statsType}
						result={result}
						epRatios={applyRatios}
						combinedEp={combinedEp}
						newEpEntries={applyEntries}
						epWeights={epWeights}
						settings={settings}
						player={player}
						epStatSet={epStatSet}
						lockedReason={lockedReason}
						isExcluded={isExcluded}
						showThreatMetrics={showThreatMetrics}
						showUpdateColumn={!editOnly}
						showNewEp={showEpRatios}
						statAction={<StatFilterPopover {...statFilter} ariaLabel={i18n.t('stat_filters.triggers.ep')} testId="ep-stat-filter" />}
					/>
					<p className="mt-2 mb-0 text-muted">
						{i18n.t('sidebar.buttons.stat_weights.modal.percent_weights_description')}
						{!editOnly && (
							<>
								<br />
								{i18n.t('sidebar.buttons.stat_weights.modal.simulated_step_description')}
							</>
						)}
					</p>
				</DialogColumns.Main>
				<DialogColumns.Sidebar className="ui-ep-weights-sidebar">
					<SavedEpWeights />
					<ContentBlock config={{ header: { title: i18n.t('sidebar.buttons.stat_weights.modal.settings') } }}>
						<div className="flex flex-col gap-4">
							<div className="ui-ep-weights-settings-grid">
								<EpWeightsOptions statsType={statsType} onStatsTypeChange={setStatsType} />
							</div>
							{!editOnly && powerTools && (
								<PrecisionOptions
									value={precision}
									onChange={patch => settings.setPrecision(patch)}
									defaultIterations={defaultIterations}
									idPrefix="ep-precision"
									text={precisionText}
									maxDecimalDigits={4}
									disabled={isRunning}
								/>
							)}
						</div>
					</ContentBlock>
				</DialogColumns.Sidebar>
			</DialogColumns.Root>
			<Tooltip id={EP_TOOLTIP_ID} />
			{isRunning && (
				<ProgressTrackerDialog
					ref={progressRef}
					open
					testId="progress-tracker-dialog"
					title={i18n.t('sidebar.buttons.stat_weights.modal.title')}
					state={progress}
					hasProgressBar
					belowBar={
						<HandleEpStatProgress
							ref={statProgressRef}
							nameOf={unitStat => UnitStat.fromIndex(unitStat).getWeightName(player.getClass())}
							droppedText={metric => droppedMetricText(plan, metric)}
						/>
					}
					afterElapsed={<TimeLeft secondsRemaining={secondsRemaining} />}
					onCancel={onCancel}
				/>
			)}
		</Dialog>
	);
};
