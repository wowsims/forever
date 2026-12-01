import { runningReadout } from '@features/results/model/target_precision';
import { ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { BulkSimProgressConfig } from '@sim/bulk/types';
import { timeRemainingAtRate } from '@sim/utils/math';

export interface BulkRequestIterations {
	/** What the request is expected to sim, `estimateBulkSimIterations` of its candidates. */
	expected: number;
	/** How far the request is, 0 to 1. */
	fraction: number;
}

/**
 * How far the request is, 0 to 1: its run's completed iterations over its total. The runner holds the fraction it
 * shows, and a tick that would read lower changes nothing, so this never falls.
 */
export const requestIterationsProgress = (request: BulkRequestIterations, metrics: ProgressMetrics): number => {
	if (metrics.totalIterations > 0) request.fraction = Math.max(request.fraction, Math.min(1, metrics.completedIterations / metrics.totalIterations));
	return request.fraction;
};

export interface BulkStepsTiming {
	/** Each step's bundle group, as its index in the batch's groups. */
	groups: readonly number[];
	/** The iterations each step's requests are expected to sim. */
	weights: readonly number[];
	/** How long each finished step took, in seconds, in step order. */
	seconds: readonly number[];
	/** 0-based index of the step in progress. */
	running: number;
	/** How far the running step is, 0 to 1, each of its requests weighted by the iterations it is expected to sim. It never moves back within a step. */
	progress: number;
	/** The running step's progress against its rule's projection, which falls when the projection rises: what the time left reads. */
	projectedProgress: number;
}

// A step costs what its bundle group cost under the latest encounter, scaled by their planned iterations: in a real
// batch one group took up to four times as long as another with the same plan.
/** The seconds left, or undefined until every bundle group has finished a step, which is after the first encounter. */
export const batchSecondsRemaining = ({ groups, weights, seconds, running, projectedProgress }: BulkStepsTiming): number | undefined => {
	const finished = seconds.length;
	if (!finished || running >= groups.length) return undefined;
	if (new Set(groups.slice(0, finished)).size < new Set(groups).size) return undefined;
	const predict = (step: number) => {
		const measured = groups.lastIndexOf(groups[step], finished - 1);
		return seconds[measured] * (weights[step] / weights[measured]);
	};
	let left = predict(running) * (1 - projectedProgress);
	for (let step = running + 1; step < groups.length; step++) left += predict(step);
	return left;
};

export interface BulkProgress {
	stage: string;
	title: string;
	current?: number;
	total?: number;
	/** The bar's text in place of current/total. */
	readout?: string;
	secondsRemaining?: number;
	/** Only the sim stages carry these; the candidate stages report a time estimate alone. */
	iterations?: { completed: number; total: number };
	/** With a Target ±, the finalist part's ± and its target, or without power tools how far the run is; shown in place of the iterations. */
	precision?: string;
}

export interface CandidateGearProgressInput {
	completed?: number;
	total?: number;
	title?: string;
	stage?: string;
	startedAt?: number;
	now: number;
}

export const candidateGearProgress = ({
	completed,
	total,
	title = i18n.t('bulk_tab.progress.building_candidate_gear_sets'),
	stage = 'preparing',
	startedAt,
	now,
}: CandidateGearProgressInput): BulkProgress => {
	if (completed === undefined || total === undefined) return { stage, title };

	const secondsRemaining = startedAt !== undefined ? timeRemainingAtRate((now - startedAt) / 1000, completed, total) : undefined;
	return { stage, title, current: completed, total, secondsRemaining };
};

/** Null where there is no update to report: an unusable estimate leaves the last frame up. */
export const simProgress = (
	progress: ProgressMetrics,
	config: BulkSimProgressConfig,
	simStart: number,
	now: number,
	powerTools: boolean,
): BulkProgress | null => {
	const stageCurrentRound = config.stageCurrentRound ?? config.currentRound;
	const stageRounds = config.stageRounds ?? config.totalRounds;
	const isBaselineRound = stageCurrentRound === 1;
	const totalElapsedSeconds = (now - (config.aggregateStartedAt ?? simStart)) / 1000;
	const completedIterations = config.aggregateCompletedIterations ?? progress.completedIterations;
	const totalIterations = config.aggregateTotalIterations ?? progress.totalIterations;
	const completedRounds = Math.max(
		0,
		config.aggregateTotalIterations && config.aggregateTotalIterations > 0
			? (completedIterations / config.aggregateTotalIterations) * stageRounds
			: stageCurrentRound - 1 + (progress.totalIterations > 0 ? progress.completedIterations / progress.totalIterations : 0),
	);
	// The runner lowers its total to hold the fraction shown while the rule's projection rises, so the time left reads the
	// projection itself.
	const secondsRemaining =
		(progress.projectedIterations > progress.completedIterations
			? timeRemainingAtRate(totalElapsedSeconds, progress.completedIterations, progress.projectedIterations)
			: timeRemainingAtRate(totalElapsedSeconds, completedRounds, stageRounds)) ?? 0;

	if (isNaN(Number(secondsRemaining))) return null;

	return {
		stage: 'sim',
		title: config.title ?? (isBaselineRound ? i18n.t('bulk_tab.progress.baseline_round') : i18n.t('bulk_tab.progress.refining_rounds')),
		current: completedRounds,
		total: stageRounds,
		secondsRemaining,
		iterations: { completed: completedIterations, total: totalIterations },
		precision: runningReadout(progress, stageRounds > 0 ? completedRounds / stageRounds : undefined, powerTools),
	};
};
