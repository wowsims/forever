import { PrecisionOptions } from '@features/components/PrecisionOptions';
import { showsEpRatios } from '@features/results/model/sim_results';
import { runningReadout } from '@features/results/model/target_precision';
import { StatFilterPopover, useStatFilter } from '@features/stat-filters';
import { EpPlanMetric, ErrorOutcomeType, type ProgressMetrics, type StatWeightsResult } from '@generated/proto/api';
import { ItemSlot } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { type DisplayMetrics, useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useSimStore } from '@sim/hooks/useSimStore';
import { useStatWeights } from '@sim/hooks/useStatWeights';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { useUiStore } from '@sim/hooks/useUiStore';
import { UnitStat } from '@sim/proto/stats';
import { precisionRunnable } from '@sim/settings/precision';
import { epReferencePicks, STAT_WEIGHTS_PRECISION_DEFAULTS, type StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { subscribeAll, subscribePlayerField, subscribeStatWeightsChange } from '@sim/state/subscriptions';
import { timeRemainingAtRate } from '@sim/utils/math';
import { Button } from '@ui-kit/Button';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { Dialog } from '@ui-kit/Dialog';
import { DialogColumns } from '@ui-kit/DialogColumns';
import { Icon } from '@ui-kit/Icon';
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
import { buildEpPlan, EP_METRICS, epReferences, shownEpMetrics, weighableStats } from '../../model/ep_plan';
import { columnEntries, combineEp, type EpEntry, widestEntry, withEpEntries } from '../../model/ep_result';
import { epFilterScope, isEpStat, withWeaponSkillEpPseudoStats } from '../../model/ep_unit_stats';
import { currentEpColumn, metricColumns } from '../../model/stats_table';
import { SavedEpWeights } from '../SavedEpWeights';
import { EpReferenceOptions } from './EpReferenceOptions';
import { type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';
import { EpWeightsOptions } from './EpWeightsOptions';
import { EpWeightsTable } from './EpWeightsTable';
import { type EpColumn, StatsType } from './types';
import { buildMetricColumns, droppedMetricText, EP_TOOLTIP_ID, missingValuesReason } from './utils';

const precisionText = (key: string) => i18n.t(`sidebar.buttons.stat_weights.precision.${key}`);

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

	const plan = useMemo(
		() => buildEpPlan({ ...epStatSet, metrics, references, excluded: saved, precision }),
		[epStatSet, metrics, references, saved, precision],
	);
	const isReferenceStat = useCallback((stat: UnitStat) => stat.isStat() && plan.metrics.some(({ reference }) => reference === stat.getStat()), [plan]);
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

	const columns = useMemo(
		(): EpColumn[] => [
			...buildMetricColumns(
				metricColumns(metrics),
				plan,
				result,
				({ metric, type }) => result && writeEntries(included(columnEntries(result, metric, type))),
			),
			{ ...currentEpColumn(), id: 'current-ep', onCopy: restoreDefaults },
		],
		[metrics, plan, result, included, writeEntries, restoreDefaults],
	);
	const savedEpRatios = useStoreSubscribe(subscribePlayerField(player, 'epRatios'), () => player.getEpRatios());
	// A hidden column's ratio weighs nothing here. The saved ratios keep it.
	const epRatios = useMemo(() => savedEpRatios.map((ratio, index) => (metrics.some(({ metric }) => metric === index) ? ratio : 0)), [savedEpRatios, metrics]);

	const combinedEp = useMemo(() => result && combineEp(result, epRatios, 'ep'), [result, epRatios]);
	const computeEp = useMemo(() => {
		const combined = statsType === StatsType.Ep ? combinedEp : result && combineEp(result, epRatios, 'weight');
		const entries = included(combined?.entries ?? []);
		const widest = widestEntry(entries);
		const blockedBy = result ? combined?.blockedBy : metrics[0]?.metric;
		const blockedReason = blockedBy === undefined ? undefined : missingValuesReason(result, blockedBy, statsType);
		return {
			disabled: !!blockedReason,
			tooltip:
				blockedReason ??
				(widest
					? i18n.t('sidebar.buttons.stat_weights.modal.tooltips.compute_weighted_ep_widest', {
							ci: widest.stat.storedEpToShown(widest.ci).toFixed(2),
							stat: widest.stat.getWeightName(player.getClass()),
						})
					: i18n.t('sidebar.buttons.stat_weights.modal.tooltips.compute_weighted_ep')),
			onClick: () => writeEntries(entries),
		};
	}, [statsType, combinedEp, result, epRatios, metrics, included, writeEntries, player]);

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
		runCounts.current = { startedAt: Date.now(), completed: 0, total: 0 };

		try {
			const next = await startStatWeights({ plan, iterations: plan.target ? undefined : precision.iterations || undefined });
			if (!next.error) setResult(next);
			else if (next.error.type === ErrorOutcomeType.ErrorOutcomeAborted)
				toastManager.add({ variant: 'info', body: i18n.t('sidebar.buttons.stat_weights.modal.notifications.cancelled') });
		} catch (error) {
			showError(error);
		}
	}, [plan, precision, isRunning, startStatWeights]);

	return (
		<Dialog
			open={open}
			onOpenChange={handleOpenChange}
			testId="ep-weights-menu"
			size="xl"
			scrollContents
			title={i18n.t('sidebar.buttons.stat_weights.modal.title')}
			footer={
				// A gear planner keeps the editor and drops the calculation: there is no sim to run it on.
				host.simDisabled ? undefined : (
					<Button
						data-testid="calc-weights"
						disabled={isRunning || !precisionRunnable(precision) || !metrics.length}
						onClick={() => void onCalculate()}>
						<Icon name="calculator" />
						{i18n.t('sidebar.buttons.stat_weights.modal.calculate')}
					</Button>
				)
			}>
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
					<EpWeightsTable
						columns={columns}
						metrics={metrics}
						stats={statFilter.shown}
						statsType={statsType}
						result={result}
						epRatios={epRatios}
						combinedEp={combinedEp}
						epWeights={epWeights}
						settings={settings}
						player={player}
						epStatSet={epStatSet}
						isReferenceStat={isReferenceStat}
						isExcluded={isExcluded}
						computeEp={computeEp}
						showThreatMetrics={showThreatMetrics}
						showEpRatios={showEpRatios}
						showUpdateColumn={!editOnly}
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
							{!editOnly && (
								<>
									<EpReferenceOptions metrics={metrics} />
									{powerTools && (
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
								</>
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
