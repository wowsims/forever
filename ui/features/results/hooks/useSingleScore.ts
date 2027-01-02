import type { ScoreWeights } from '@generated/proto/api';
import { useSimHost } from '@sim/context/SimHostContext';
import { useStore } from 'zustand';

import { offersSingleScore, singleScoreWeights } from '../model/reference_score';

/** `offersSingleScore` and `singleScoreWeights`, which read the store alone. */
export const useSingleScore = (): { offered: boolean; weights: ScoreWeights | undefined } => {
	const host = useSimHost();
	const offered = useStore(host.sim.store, () => offersSingleScore(host));
	const weights = useStore(host.sim.store, () => singleScoreWeights(host));
	return { offered, weights };
};
