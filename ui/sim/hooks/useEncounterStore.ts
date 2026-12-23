import { useStore } from 'zustand';
import { useShallow } from 'zustand/react/shallow';

import { useSim } from '../context/SimHostContext';
import { encounterAreaTypes, encounterMobTypes } from '../raid/encounter';
import type { EncounterSlice } from '../state/sim_store';

export type EncounterStoreField = keyof EncounterSlice;

/** For the areas an effect can name, read `useEncounterAreaTypes`: the `areaTypes` field holds the terrain alone. */
export const useEncounterStore = <F extends EncounterStoreField>(field: F): EncounterSlice[F] => {
	const sim = useSim();
	return useStore(sim.store, s => s.encounter[field]);
};

export const useEncounterAreaTypes = () => {
	const sim = useSim();
	return useStore(
		sim.store,
		useShallow(s => encounterAreaTypes(s.encounter)),
	);
};

export const useEncounterMobTypes = () => {
	const sim = useSim();
	return useStore(
		sim.store,
		useShallow(s => encounterMobTypes(s.encounter)),
	);
};
