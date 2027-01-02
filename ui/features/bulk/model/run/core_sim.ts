import { type BulkMetricResult, BulkSettings, DistributionMetrics, ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import { BulkSimOverrides, TopGearResult } from '@sim/bulk/types';
import { bulkRankingStepName, cleanBulkDpsMetrics, getCoreBulkSimTrackingMetrics } from '@sim/bulk/utils';
import type { IndividualSimHost } from '@sim/sim_host';
import { BULK_SIM_DEFAULT_TOP_RESULTS } from '@sim/wasm/bulk_sim/constants_auto_gen';

export interface CoreBulkSimContext {
	simUI: IndividualSimHost<any>;
	throwIfBulkAborted: (signal: AbortSignal) => void;
	runWithBulkAbort: <T>(promise: Promise<T>, signal: AbortSignal) => Promise<T>;
	setSimProgress: (progress: ProgressMetrics, title: string) => void;
	debugOptimisationRound: (message: string, data?: unknown) => void;
}

export interface CoreBulkSimResult {
	referenceDpsMetrics: DistributionMetrics;
	/** The baseline's metrics but the ranked one. */
	referenceOtherMetrics?: BulkMetricResult[];
	topGearResults: TopGearResult[];
	/**
	 * Iterations per displayed result, the count the ranking's last step ran to, or 0 when no step ran.
	 * Each row's own count is its `dpsMetrics.aggregatorData.n`.
	 */
	iterations: number;
	metrics: Record<string, string | number>;
}

/**
 * The progress dialog's title: the candidates still in the narrow step and the shown rows they narrow to, then the shown
 * rows being sorted. It reads sorting once a report of the run carried order counts (`sorting`), while candidates
 * outside the shown rows still run: those count as open pairs. Go sends the counts only while the rows meet the target,
 * so the title keeps sorting when they fall back to 0. A narrow-step report with no more candidates left than the
 * shown rows, as at the cap, reads sorting too. A rank to the baseline names the selected items it compares with the
 * current gear, which a ring or a one-hander makes two candidates of, and its candidates on a request with no items.
 * Lane 0 is the baseline.
 */
const bulkRankingStepTitle = (
	{ rankingStep, totalSims, completedSims }: ProgressMetrics,
	sorting: boolean,
	bulkSettings: BulkSettings,
	{ topResults = BULK_SIM_DEFAULT_TOP_RESULTS, rankToBaseline }: BulkSimOverrides,
): string => {
	const candidates = Math.max(0, totalSims - 1);
	const left = Math.max(0, totalSims - completedSims - 1);
	if (!candidates) return i18n.t('bulk_tab.progress.baseline_round');
	if (rankToBaseline) return i18n.t('bulk_tab.progress.drops_step', { count: bulkSettings.items.length || candidates });
	const goal = Math.min(topResults || candidates, candidates);
	switch (bulkRankingStepName(rankingStep)) {
		case 'narrow':
			return sorting || left <= goal ? i18n.t('bulk_tab.progress.sort_step', { count: goal }) : i18n.t('bulk_tab.progress.narrow_step', { left, goal });
		case 'sort':
			return i18n.t('bulk_tab.progress.sort_step', { count: goal });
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

	let sorting = false;
	const updateProgress = (progress: ProgressMetrics) => {
		sorting ||= progress.totalPairs > 0;
		if (progress.totalIterations <= 0) return;
		context.setSimProgress(progress, bulkRankingStepTitle(progress, sorting, bulkSettings, overrides));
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
		.map(topResult => ({
			gear: context.simUI.sim.db.lookupEquipmentSpec(topResult.gear!),
			dpsMetrics: cleanBulkDpsMetrics(topResult.dpsMetrics!),
			pairedErrorToBaseline: topResult.pairedErrorToBaseline,
			pairedDiffToBaseline: topResult.pairedDiffToBaseline,
			tieGroup: topResult.tieGroup,
			scoreTargetErrorPct: topResult.scoreTargetErrorPct,
			otherMetrics: topResult.otherMetrics,
		}));

	context.debugOptimisationRound('core bulk sim complete', {
		durationSeconds: result.timings?.totalSeconds ?? 0,
		stepMetrics: result.stepMetrics,
		topGearResults: topGearResults.map((topResult, index) => ({
			rank: index + 1,
			avg: topResult.dpsMetrics.avg,
			stdev: topResult.dpsMetrics.stdev,
		})),
	});

	return {
		referenceDpsMetrics: result.baseline.dpsMetrics,
		referenceOtherMetrics: result.baseline.otherMetrics,
		topGearResults,
		iterations: result.stepMetrics.at(-1)?.iterations ?? 0,
		metrics: getCoreBulkSimTrackingMetrics(result),
	};
}
