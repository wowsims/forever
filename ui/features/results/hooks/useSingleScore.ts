import type { ScoreWeights } from '@generated/proto/api';
import { useSimHost } from '@sim/context/SimHostContext';
import { useUiStore } from '@sim/hooks/useUiStore';
import { useStore } from 'zustand';

import { offersSingleScore, singleScoreWeights } from '../model/reference_score';

/** `offersSingleScore` and `singleScoreWeights`, read again when a display setting, the switch or the mix changes. */
export const useSingleScore = (): { offered: boolean; weights: ScoreWeights | undefined } => {
	const host = useSimHost();
	useUiStore('showThreatMetrics');
	useUiStore('showPowerTools');
	useStore(host.sim.store, state => state.bulk[host.player.storeKey]?.scoreWeights);
	useStore(host.sim.store, state => state.bulk[host.player.storeKey]?.scoreSlider);
	useStore(host.sim.store, state => state.bulk[host.player.storeKey]?.scoreCustom);
	useStore(host.sim.store, state => state.bulk[host.player.storeKey]?.singleScore);
	return { offered: offersSingleScore(host), weights: singleScoreWeights(host) };
};
