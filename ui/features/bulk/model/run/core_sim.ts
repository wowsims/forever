import { BulkSettings, DistributionMetrics, ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import { BulkSimOverrides, BulkSimProgressConfig, TopGearResult } from '@sim/bulk/types';
import { bulkSimStageName, cleanBulkDpsMetrics, getCoreBulkSimTrackingMetrics } from '@sim/bulk/utils';
import type { IndividualSimHost } from '@sim/sim_host';

export interface CoreBulkSimContext {
	simUI: IndividualSimHost<any>;
	throwIfBulkAborted: (signal: AbortSignal) => void;
	runWithBulkAbort: <T>(promise: Promise<T>, signal: AbortSignal) => Promise<T>;
	setSimProgress: (progress: ProgressMetrics, config: BulkSimProgressConfig) => void;
	debugOptimisationRound: (message: string, data?: unknown) => void;
}

export interface CoreBulkSimResult {
	referenceDpsMetrics: DistributionMetrics;
	topGearResults: TopGearResult[];
	/** Iterations per displayed result, the count the race's last part ran to; 0 when no stage ran. Each row's own count is its `dpsMetrics.aggregatorData.n`. */
	iterations: number;
	metrics: Record<string, string | number>;
}

/** The progress dialog's title: the candidates still racing, then the shown rows being settled. Lane 0 is the baseline. */
const bulkSimStageTitle = ({ bulkStage, totalSims, completedSims }: ProgressMetrics): string => {
	const candidates = Math.max(0, totalSims - 1);
	const left = Math.max(0, totalSims - completedSims - 1);
	if (!candidates) return i18n.t('bulk_tab.progress.baseline_round');
	switch (bulkSimStageName(bulkStage)) {
		case 'race':
			return i18n.t('bulk_tab.progress.race_rounds', { left, count: candidates });
		case 'finalist':
			return i18n.t('bulk_tab.progress.finalist_rounds', { count: left });
		default:
			return i18n.t('bulk_tab.progress.refining_rounds');
	}
};

export async function runCoreBulkSim(
	context: CoreBulkSimContext,
	signal: AbortSignal,
	bulkSettings: BulkSettings,
	overrides: BulkSimOverrides,
): Promise<CoreBulkSimResult> {
	context.throwIfBulkAborted(signal);
	context.debugOptimisationRound('core bulk sim started');

	// The bar and its time left follow the run's iterations from its start, as lanes leave the race long before its
	// iterations are run.
	const startedAt = new Date().getTime();
	const updateProgress = (progress: ProgressMetrics) => {
		if (progress.totalIterations <= 0) return;
		context.setSimProgress(progress, { currentRound: 1, totalRounds: 1, title: bulkSimStageTitle(progress), aggregateStartedAt: startedAt });
	};

	const result = await context.runWithBulkAbort(context.simUI.sim.runBulkSim(updateProgress, bulkSettings, signal, overrides), signal);
	if (!result || (result && 'type' in result)) {
		throw new Error(result?.message);
	}
	if (!result.baseline?.dpsMetrics) {
		throw new Error(i18n.t('bulk_tab.notifications.no_baseline_results'));
	}

	const topGearResults = result.topResults
		.filter(topResult => topResult.gear && topResult.dpsMetrics)
		.map((topResult, backendRank) => ({
			gear: context.simUI.sim.db.lookupEquipmentSpec(topResult.gear!),
			dpsMetrics: cleanBulkDpsMetrics(topResult.dpsMetrics!),
			backendRank,
			pairedErrorToNextResult: topResult.pairedErrorToNextResult,
			pairedErrorToBaseline: topResult.pairedErrorToBaseline,
			tiedWithNextResult: topResult.tiedWithNextResult,
		}));

	context.debugOptimisationRound('core bulk sim complete', {
		durationSeconds: result.timings?.totalSeconds ?? 0,
		stageMetrics: result.stageMetrics,
		topGearResults: topGearResults.map((topResult, index) => ({
			rank: index + 1,
			avg: topResult.dpsMetrics.avg,
			stdev: topResult.dpsMetrics.stdev,
		})),
	});

	return {
		referenceDpsMetrics: result.baseline.dpsMetrics,
		topGearResults,
		iterations: result.stageMetrics.at(-1)?.iterations ?? 0,
		metrics: getCoreBulkSimTrackingMetrics(result),
	};
}
