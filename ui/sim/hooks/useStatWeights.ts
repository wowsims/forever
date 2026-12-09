import type { EpPlan, ProgressMetrics, StatWeightsResult } from '@generated/proto/api';
import { useCallback, useRef } from 'react';

import { usePlayer, useSim } from '../context/SimHostContext';
import { SimRunKind } from '../state/sim_store';
import { type SimRunState, useSimRun } from './useSimRun';

export interface StatWeightsArgs {
	plan: EpPlan;
	/** Unset uses the sim's iteration setting. A plan with a target ignores it. */
	iterations?: number;
}

export interface UseStatWeightsOptions {
	onProgress?: (metrics: ProgressMetrics) => void;
}

export interface UseStatWeightsResult extends SimRunState {
	start: (args: StatWeightsArgs) => Promise<StatWeightsResult>;
}

export const useStatWeights = ({ onProgress }: UseStatWeightsOptions = {}): UseStatWeightsResult => {
	const sim = useSim();
	const player = usePlayer();
	const run = useSimRun(SimRunKind.StatWeights);

	// Read at emit time, so a caller may pass a fresh closure every render without restarting.
	const progressRef = useRef(onProgress);
	progressRef.current = onProgress;

	const start = useCallback(
		({ plan, iterations }: StatWeightsArgs) =>
			sim.runs.start<StatWeightsResult, ProgressMetrics>(SimRunKind.StatWeights, ctx =>
				player.computeStatWeights(
					plan,
					metrics => {
						ctx.emit(metrics);
						progressRef.current?.(metrics);
					},
					iterations,
				),
			),
		[sim, player],
	);

	return { ...run, start };
};
