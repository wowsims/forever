import type { Player } from '@sim/player/player';
import { PlayerSpecs } from '@sim/player/specs';
import { seedBulkSettings } from '@sim/settings/bulk_settings';
import type { Sim } from '@sim/sim';
import { createSimStore, patchSlice, type SimSettingsSlice } from '@sim/state/sim_store';

import { memoryEnv } from './memory_env';

// No vitest import here: Storybook loads this module in the browser through the stories.

/** A Sim stand-in holding the iteration count and the precision settings in a real store. A run takes them as saved. */
export const makePrecisionSim = (settings: Partial<SimSettingsSlice> = {}): Sim => {
	const store = createSimStore();
	patchSlice(store, 'sim', settings);
	const read = () => store.getState().sim;
	const write = (patch: Partial<SimSettingsSlice>) => patchSlice(store, 'sim', patch);
	return {
		store,
		getRunPrecision: read,
		getIterations: () => read().iterations,
		setIterations: (iterations: number) => write({ iterations }),
		getPrecisionMode: () => read().precisionMode,
		setPrecisionMode: (precisionMode: SimSettingsSlice['precisionMode']) => write({ precisionMode }),
		getPrecisionTarget: () => read().target,
		setPrecisionTarget: (target: number) => write({ target }),
		getMaxIterationMultiplier: () => read().maxIterationMultiplier,
		setMaxIterationMultiplier: (maxIterationMultiplier: number) => write({ maxIterationMultiplier }),
		getShowThreatMetrics: () => store.getState().ui.showThreatMetrics,
		getShowPowerTools: () => store.getState().ui.showPowerTools,
	} as unknown as Sim;
};

/** The sim's player, a tank with its threat metrics and power tools shown or a spec without a Score. */
export const makePrecisionPlayer = (sim: Sim, tank = false): Player<any> => {
	const player = { sim, storeKey: 1, getPlayerSpec: () => (tank ? PlayerSpecs.ProtectionWarrior : PlayerSpecs.DpsWarrior) } as unknown as Player<any>;
	Object.assign(sim, { env: memoryEnv() });
	patchSlice(sim.store, 'ui', { showThreatMetrics: tank, showPowerTools: true });
	seedBulkSettings(player);
	return player;
};
