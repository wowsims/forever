import { usePlayer } from '@sim/context/SimHostContext';
import { useUiStore } from '@sim/hooks/useUiStore';
import type { StatSweepMetric } from '@sim/state/sim_store';

import { dropsOfferedMetrics, dropsShownMetric } from '../model/drops/settings';
import { useBulkState } from './useBulkState';

export const useDropsMetric = (): { offered: StatSweepMetric[]; shown: StatSweepMetric } => {
	const healingSpec = usePlayer().getPlayerSpec().isHealingSpec;
	const healing = useUiStore('showHealingMetrics');
	const threat = useUiStore('showThreatMetrics');
	const stored = useBulkState(slice => slice.dropsMetric);
	const offered = dropsOfferedMetrics({ healing, threat, healingSpec });
	return { offered, shown: dropsShownMetric(stored, offered) };
};
