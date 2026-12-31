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
import { EVERY_SPEC_STATS, Stats, UnitStat } from '@sim/proto/stats';
import { precisionRunnable } from '@sim/settings/precision';
import { STAT_WEIGHTS_PRECISION_DEFAULTS, type StatWeightActionSettings } from '@sim/settings/stat_weight_settings';
import { SimError, withoutUserErrorMark } from '@sim/sim';
import { subscribeAll, subscribePlayerField, subscribeStatWeightsChange } from '@sim/state/subscriptions';
import { distinct } from '@sim/utils/collections';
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

import { reportSimError } from '../../../../tracking/sentry';
import { trackEvent, trackSimOutcome } from '../../../../tracking/utils';
import {
	calculateEp,
	combineScaledEpValues,
	combineScaledWeights,
	emptyStatWeightsResult,
	epWeightsWithoutExcluded,
	precisionRunOptions,
	withWeighedStats,
} from '../../model/ep_math';
import { epFilterScope, type EpStatSet, withWeaponSkillEpPseudoStats } from '../../model/ep_unit_stats';
import { type StatsTableColumn, statsTableColumns } from '../../model/stats_table';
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
	readout: runningReadout(metrics, powerTools, i18n.t('sidebar.buttons.stat_weights.modal.ep')),
});

export interface EpWeightsDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	settings: StatWeightActionSettings;
}

// An EP column divides by its reference's weight. When that weight is 0, or the run dropped the metric, the
// reference's own EP reads 0 and so does every EP in the column, so the column is not written.
const epColumnMeasured = (column: StatsTableColumn) =>
	column.type !== 'ep' || UnitStat.fromStat(column.getEpRefStat!()).getProtoValue(column.getWeights()!) !== 0;

export const EpWeightsDialog = ({ open, onOpenChange, settings }: EpWeightsDialogProps) => {
	const host = useSimHost();
	const { player, sim } = host;
	const individualConfig = useSpecConfig();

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

	const [statsType, setStatsType] = useState<StatsType>(StatsType.Ep);
	const [iterations, setIterations] = useState(0);
	const [lastRun, setLastRun] = useState<{ result: StatWeightsResult; weighed: EpStatSet } | null>(null);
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
	// The dialog weighs healing only for a healing spec, while the results still show a tank's healing.
	const weighsHealing = player.playerSpec.isHealingSpec;
	const displayMetrics = useMemo(
		() => (editOnly ? { damage: false, healing: false, threat: false } : { ...simDisplayMetrics, healing: simDisplayMetrics.healing && weighsHealing }),
		[editOnly, simDisplayMetrics, weighsHealing],
	);
	const { threat: showThreatMetrics } = displayMetrics;
	const showEpRatios = !editOnly && showsEpRatios(displayMetrics);
	const refStats = useStoreSubscribe(subscribePlayerField(player, 'epRefStat'), () => ({
		dps: player.getRefStat('dpsRefStat'),
		heal: player.getRefStat('healRefStat'),
		tank: player.getRefStat('tankRefStat'),
	}));
	const usesDpsReference = displayMetrics.damage || displayMetrics.threat;
	const dpsReferenceStat = refStats.dps ?? individualConfig.dpsRefStat ?? epReferenceStat;
	const hpsReferenceStat = refStats.heal ?? epReferenceStat;
	const tankReferenceStat = refStats.tank ?? Stat.StatArmor;
	// The shown metrics' reference stats. The run measures them, so each counts as included whatever the saved
	// exclusions say.
	const referenceStats = useMemo(
		() => [
			...(usesDpsReference ? [dpsReferenceStat] : []),
			...(displayMetrics.healing ? [hpsReferenceStat] : []),
			...(displayMetrics.threat ? [tankReferenceStat] : []),
		],
		[usesDpsReference, dpsReferenceStat, displayMetrics.healing, hpsReferenceStat, displayMetrics.threat, tankReferenceStat],
	);
	const isReferenceStat = useCallback((stat: UnitStat) => stat.isStat() && referenceStats.includes(stat.getStat()), [referenceStats]);
	const isExcluded = useCallback((stat: UnitStat) => !isReferenceStat(stat) && settings.isUnitStatExcludedFromCalc(stat), [isReferenceStat, settings]);
	// The spec's DPS reference stat outside its list, such as a healer's Spell Damage, gets a row, is weighed and can be
	// picked.
	const dpsEpStats = useMemo(() => {
		const { epStats: specEpStats, dpsRefStat } = individualConfig;
		return usesDpsReference && dpsRefStat !== undefined && !specEpStats.includes(dpsRefStat) ? [...specEpStats, dpsRefStat] : specEpStats;
	}, [usesDpsReference, individualConfig]);
	// Every spec gets a row for each of EVERY_SPEC_STATS, which `StatWeightActionSettings` leaves unchecked where the
	// spec does not weigh it. The reference stat pickers do not offer them.
	const epStats = useMemo(() => distinct([...dpsEpStats, ...EVERY_SPEC_STATS]), [dpsEpStats]);
	const epStatSet = useMemo(() => ({ epStats, epPseudoStats }), [epStats, epPseudoStats]);
	const scope = useMemo(() => epFilterScope(epStatSet), [epStatSet]);
	const statFilter = useStatFilter('ep', scope);
	const epWeights = usePlayerStore('epWeights');
	const savedPrecision = useStoreSubscribe(subscribeStatWeightsChange(settings), () => settings.precision);
	// The precision block is a power tool. Without it a calculation takes the defaults and leaves the saved precision
	// alone.
	const precision = powerTools ? savedPrecision : STAT_WEIGHTS_PRECISION_DEFAULTS;
	const defaultIterations = useSimStore('iterations');

	// The run divides by the reference it was sent, which need not be the one shown now. `calculateEp` writes `epValues`
	// and leaves `weights` alone.
	const result = useMemo(
		() => (lastRun ? calculateEp(lastRun.result, { dps: dpsReferenceStat, heal: hpsReferenceStat, tank: tankReferenceStat }) : null),
		[lastRun, dpsReferenceStat, hpsReferenceStat, tankReferenceStat],
	);
	const prevSimResult = useMemo(() => result ?? emptyStatWeightsResult(), [result]);

	const applyWeights = useCallback(
		(newWeights: Stats) =>
			player.setEpWeights(
				epWeightsWithoutExcluded(newWeights, player.getEpWeights(), {
					excludedStats: settings.excludedStats.filter(stat => isExcluded(UnitStat.fromStat(stat))),
					excludedPseudoStats: [
						...settings.excludedPseudoStats,
						...epPseudoStats.filter(pseudoStat => settings.isPseudoStatExcludedFromCalc(pseudoStat)),
					],
				}),
			),
		[player, settings, isExcluded, epPseudoStats],
	);
	const applyResultWeights = useCallback(
		(newWeights: Stats) => lastRun && applyWeights(withWeighedStats(newWeights, player.getEpWeights(), lastRun.weighed)),
		[player, lastRun, applyWeights],
	);

	const columns = useMemo(
		() =>
			buildEpColumns(
				statsTableColumns({
					getPrevSimResult: () => prevSimResult,
					getDefaultEpWeights: () => individualConfig.defaults.epWeights.toProto(),
					getDpsEpRefStat: () => dpsReferenceStat,
					getHealEpRefStat: () => hpsReferenceStat,
					getTankEpRefStat: () => tankReferenceStat,
				}),
				(weights, column) =>
					column.type === 'action'
						? applyWeights(Stats.fromProto(weights))
						: epColumnMeasured(column) && applyResultWeights(Stats.fromProto(weights)),
			),
		[prevSimResult, individualConfig, dpsReferenceStat, hpsReferenceStat, tankReferenceStat, applyWeights, applyResultWeights],
	);
	const visibleColumns = useMemo(() => columns.filter(column => !column.metric || displayMetrics[column.metric]), [columns, displayMetrics]);
	const savedEpRatios = useStoreSubscribe(subscribePlayerField(player, 'epRatios'), () => player.getEpRatios());
	// A hidden column's ratio weighs nothing here. The saved ratios keep it.
	const epRatios = useMemo(
		() => savedEpRatios.map((ratio, index) => (visibleColumns.some(column => column.type === 'ep' && column.ratioIndex === index) ? ratio : 0)),
		[savedEpRatios, visibleColumns],
	);

	const onComputeEp = useCallback(() => {
		if (
			statsType === StatsType.Ep &&
			visibleColumns.some(column => column.type === 'ep' && epRatios[column.ratioIndex!] !== 0 && !epColumnMeasured(column))
		)
			return;
		const combine = statsType === StatsType.Ep ? combineScaledEpValues : combineScaledWeights;
		applyResultWeights(combine(prevSimResult, epRatios));
	}, [statsType, visibleColumns, prevSimResult, epRatios, applyResultWeights]);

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
		let outcome: 'complete' | 'cancel' | 'error' = 'complete';
		let failure: string | undefined;
		const weighed = {
			epStats: epStats.filter(stat => !isExcluded(UnitStat.fromStat(stat))),
			epPseudoStats: epPseudoStats.filter(pseudoStat => !settings.isPseudoStatExcludedFromCalc(pseudoStat)),
		};
		try {
			runIterations = precision.iterations || sim.getRunPrecision().iterations;
			setProgress({ stage: 'running' });
			result = await startStatWeights({
				...weighed,
				// A target is measured against these stats' weights, so they have to be the ones the shown ± divides by.
				epReferenceStat: displayMetrics.healing && !usesDpsReference ? hpsReferenceStat : dpsReferenceStat,
				options: { ...precisionRunOptions(precision, displayMetrics), hpsReferenceStat },
			});
			if (result.error) {
				if (result.error.type === ErrorOutcomeType.ErrorOutcomeAborted) {
					outcome = 'cancel';
					toastManager.add({ variant: 'info', body: i18n.t('sidebar.buttons.stat_weights.modal.notifications.cancelled') });
				} else {
					outcome = 'error';
					failure = result.error.message;
				}
				result = null;
			}
		} catch (error: any) {
			console.error(error);
			if (error instanceof SimError) reportSimError(error, sim.getLastUsedRngSeed());
			outcome = 'error';
			failure = String(error?.message ?? error);
			toastManager.add({
				variant: 'error',
				body: withoutUserErrorMark(error?.message ?? '') || i18n.t('sidebar.buttons.stat_weights.modal.notifications.failed'),
			});
			result = null;
		}

		trackSimOutcome('stat_weights', outcome, runCounts.current.startedAt, failure);
		if (!result) return;
		setIterations(runIterations);
		setLastRun({ result, weighed });
	}, [
		sim,
		settings,
		precision,
		displayMetrics,
		usesDpsReference,
		dpsReferenceStat,
		hpsReferenceStat,
		isExcluded,
		epStats,
		epPseudoStats,
		isRunning,
		startStatWeights,
	]);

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
						weighed={lastRun?.weighed}
						iterations={iterations || 1}
						epRatios={epRatios}
						epWeights={epWeights}
						settings={settings}
						player={player}
						epStatSet={epStatSet}
						isReferenceStat={isReferenceStat}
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
									<EpReferenceOptions
										dpsEpStats={dpsEpStats}
										epReferenceStat={epReferenceStat}
										dpsReferenceStat={dpsReferenceStat}
										displayMetrics={displayMetrics}
									/>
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
					belowBar={<HandleEpStatProgress ref={statProgressRef} nameOf={unitStat => UnitStat.fromIndex(unitStat).getWeightName(player.getClass())} />}
					afterElapsed={<TimeLeft secondsRemaining={secondsRemaining} />}
					onCancel={onCancel}
				/>
			)}
		</Dialog>
	);
};
