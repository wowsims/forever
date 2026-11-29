import type { Sim } from '@sim/sim';
import { createSimStore, patchSlice, type SimSettingsSlice } from '@sim/state/sim_store';

// No vitest import here: Storybook loads this module in the browser through the stories.

/** A Sim stand-in holding the iteration count and the precision settings in a real store; a run takes them as saved. */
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
		getTargetErrorPct: () => read().targetErrorPct,
		setTargetErrorPct: (targetErrorPct: number) => write({ targetErrorPct }),
		getMaxIterationMultiplier: () => read().maxIterationMultiplier,
		setMaxIterationMultiplier: (maxIterationMultiplier: number) => write({ maxIterationMultiplier }),
	} as unknown as Sim;
};
