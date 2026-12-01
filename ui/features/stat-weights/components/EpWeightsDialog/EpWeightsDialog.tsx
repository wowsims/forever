import { PrecisionOptions } from '@features/components/PrecisionOptions';
import { showsEpRatios } from '@features/results/model/sim_results';
import { runningReadout } from '@features/results/model/target_precision';
import { StatFilterPopover, useStatFilter } from '@features/stat-filters';
import { ErrorOutcomeType, type ProgressMetrics, type StatWeightsResult } from '@generated/proto/api';
import { ItemSlot, Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useSimStore } from '@sim/hooks/useSimStore';
import { useStatWeights } from '@sim/hooks/useStatWeights';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { useUiStore } from '@sim/hooks/useUiStore';
import { Stats, UnitStat } from '@sim/proto/stats';
import { precisionRunnable } from '@sim/settings/precision';
import { STAT_WEIGHTS_PRECISION_DEFAULTS, type StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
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
import { useCallback, useMemo, useRef, useState } from 'react';

import { trackEvent } from '../../../../tracking/utils';
import {
	calculateEp,
	combineScaledEpValues,
	combineScaledWeights,
	emptyStatWeightsResult,
	epWeightsWithoutExcluded,
	precisionRunOptions,
	withUnmeasuredWeaponSkillsKept,
} from '../../model/ep_math';
import { epFilterScope, withWeaponSkillEpPseudoStats } from '../../model/ep_unit_stats';
import { statsTableColumns } from '../../model/stats_table';
import { SavedEpWeights } from '../SavedEpWeights';
import { EpReferenceOptions } from './EpReferenceOptions';
import { type EpStatProgressHandle, HandleEpStatProgress } from './EpStatProgress';
import { EpWeightsOptions } from './EpWeightsOptions';
import { EpWeightsTable } from './EpWeightsTable';
import { StatsType } from './types';
import { buildEpColumns, EP_TOOLTIP_ID } from './utils';

const precisionText = (key: string) => i18n.t(`sidebar.buttons.stat_weights.precision.${key}`);

const trackerProgress = (metrics: ProgressMetrics, powerTools: boolean): ProgressTrackerProgress => ({
	current: metrics.completedIterations,
	total: metrics.totalIterations,
	readout: runningReadout(
		metrics,
		metrics.totalIterations > 0 ? metrics.completedIterations / metrics.totalIterations : undefined,
		powerTools,
		i18n.t('sidebar.buttons.stat_weights.modal.ep'),
	),
});

export interface EpWeightsDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	settings: StatWeightActionSettings;
}

export const EpWeightsDialog = ({ open, onOpenChange, settings }: EpWeightsDialogProps) => {
	const host = useSimHost();
	const { player, sim } = host;
	const individualConfig = useSpecConfig();

	const epStats = individualConfig.epStats;
	const epReferenceStat = individualConfig.epReferenceStat;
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
	const epStatSet = useMemo(() => ({ epStats, epPseudoStats }), [epStats, epPseudoStats]);
	const scope = useMemo(() => epFilterScope(epStatSet), [epStatSet]);
	const statFilter = useStatFilter('ep', scope);

	const [statsType, setStatsType] = useState<StatsType>(StatsType.Ep);
	const [iterations, setIterations] = useState(0);
	const [simResult, setSimResult] = useState<StatWeightsResult | null>(null);
	const [progress, setProgress] = useState<ProgressTrackerState>({ stage: 'initializing' });
	const progressRef = useRef<ProgressTrackerHandle>(null);
	const statProgressRef = useRef<EpStatProgressHandle>(null);
	const powerTools = useUiStore('showPowerTools');
	// When the run started and its iterations as last reported; Target ± moves the total as each round projects it.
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
				statProgressRef.current?.setStats(metrics.weightStats);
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
	const displayMetrics = useMemo(() => (editOnly ? { damage: false, healing: false, threat: false } : simDisplayMetrics), [editOnly, simDisplayMetrics]);
	const { threat: showThreatMetrics } = displayMetrics;
	const showEpRatios = !editOnly && showsEpRatios(displayMetrics);
	const refStats = useStoreSubscribe(subscribePlayerField(player, 'epRefStat'), () => ({
		dps: player.getRefStat('dpsRefStat'),
		heal: player.getRefStat('healRefStat'),
		tank: player.getRefStat('tankRefStat'),
	}));
	const dpsReferenceStat = refStats.dps ?? epReferenceStat;
	const hpsReferenceStat = refStats.heal ?? epReferenceStat;
	const epRatios = useStoreSubscribe(subscribePlayerField(player, 'epRatios'), () => player.getEpRatios());
	const epWeights = usePlayerStore('epWeights');
	const savedPrecision = useStoreSubscribe(subscribeStatWeightsChange(settings), () => settings.precision);
	// The precision block is a power tool; without it a calculation takes the defaults and leaves the saved precision alone.
	const precision = powerTools ? savedPrecision : STAT_WEIGHTS_PRECISION_DEFAULTS;
	const defaultIterations = useSimStore('iterations');

	// `calculateEp` writes `epValues` from `weights`, which normalisation leaves alone.
	const result = useMemo(() => (simResult ? calculateEp(simResult, refStats) : null), [simResult, refStats]);
	const prevSimResult = useMemo(() => result ?? emptyStatWeightsResult(), [result]);

	const applyWeights = useCallback(
		(newWeights: Stats) => player.setEpWeights(epWeightsWithoutExcluded(newWeights, player.getEpWeights(), settings)),
		[player, settings],
	);
	const applyResultWeights = useCallback(
		(newWeights: Stats) => applyWeights(withUnmeasuredWeaponSkillsKept(newWeights, player.getEpWeights(), prevSimResult)),
		[player, prevSimResult, applyWeights],
	);

	const columns = useMemo(
		() =>
			buildEpColumns(
				statsTableColumns({
					getPrevSimResult: () => prevSimResult,
					getDefaultEpWeights: () => individualConfig.defaults.epWeights.toProto(),
					getDpsEpRefStat: () => dpsReferenceStat,
					getHealEpRefStat: () => hpsReferenceStat,
					getTankEpRefStat: () => refStats.tank ?? Stat.StatArmor,
				}),
				(weights, column) => (column.type === 'action' ? applyWeights : applyResultWeights)(Stats.fromProto(weights)),
			),
		[prevSimResult, individualConfig, dpsReferenceStat, hpsReferenceStat, refStats, applyWeights, applyResultWeights],
	);
	const visibleColumns = useMemo(() => columns.filter(column => !column.metric || displayMetrics[column.metric]), [columns, displayMetrics]);

	const onComputeEp = useCallback(() => {
		const combine = statsType === StatsType.Ep ? combineScaledEpValues : combineScaledWeights;
		applyResultWeights(combine(prevSimResult, player.getEpRatios()));
	}, [statsType, prevSimResult, player, applyResultWeights]);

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
		setProgress({ stage: 'initializing' });
		runCounts.current = { startedAt: Date.now(), completed: 0, total: 0 };

		let result: StatWeightsResult | null = null;
		let runIterations = 0;
		try {
			runIterations = precision.iterations || sim.getRunPrecision().iterations;
			setProgress({ stage: 'running' });
			result = await startStatWeights({
				epStats: epStats.filter(stat => !settings.isStatExcludedFromCalc(stat)),
				epPseudoStats: epPseudoStats.filter(pseudoStat => !settings.isPseudoStatExcludedFromCalc(pseudoStat)),
				// A target is measured against these stats' weights, so they have to be the ones the shown ± divides by.
				epReferenceStat: dpsReferenceStat,
				options: { ...precisionRunOptions(precision, displayMetrics), hpsReferenceStat },
			});
			if (result.error) {
				if (result.error.type === ErrorOutcomeType.ErrorOutcomeAborted)
					toastManager.add({ variant: 'info', body: i18n.t('sidebar.buttons.stat_weights.modal.notifications.cancelled') });
				result = null;
			}
		} catch (error: any) {
			console.error(error);
			toastManager.add({
				variant: 'error',
				body: error?.message || i18n.t('sidebar.buttons.stat_weights.modal.notifications.failed'),
			});
			result = null;
		}

		if (!result) return;
		setIterations(runIterations);
		setSimResult(result);
	}, [sim, settings, precision, displayMetrics, dpsReferenceStat, hpsReferenceStat, epStats, epPseudoStats, isRunning, startStatWeights]);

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
					<Button data-testid="calc-weights" disabled={isRunning || !precisionRunnable(precision)} onClick={() => void onCalculate()}>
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
						columns={visibleColumns}
						stats={statFilter.shown}
						statsType={statsType}
						result={result}
						iterations={iterations || 1}
						epRatios={epRatios}
						epWeights={epWeights}
						settings={settings}
						player={player}
						epStatSet={epStatSet}
						epReferenceStat={epReferenceStat}
						onComputeEp={onComputeEp}
						showThreatMetrics={showThreatMetrics}
						showEpRatios={showEpRatios}
						displayMetrics={displayMetrics}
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
									<EpReferenceOptions epStats={epStats} epReferenceStat={epReferenceStat} displayMetrics={displayMetrics} />
									{powerTools && (
										<PrecisionOptions
											value={precision}
											onChange={patch => settings.setPrecision(patch)}
											defaultIterations={defaultIterations}
											idPrefix="ep-precision"
											targetLabel={precisionText('target_ci')}
											targetTooltip={precisionText('target_ci_tooltip')}
											iterationsTooltip={precisionText('iterations_tooltip')}
											maxMultiplierTooltip={precisionText('max_multiplier_tooltip')}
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
					belowBar={<HandleEpStatProgress ref={statProgressRef} nameOf={unitStat => UnitStat.fromIndex(unitStat).getWeightName(player.getClass())} />}
					afterElapsed={<TimeLeft secondsRemaining={secondsRemaining} />}
					onCancel={onCancel}
				/>
			)}
		</Dialog>
	);
};
