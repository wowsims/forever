import { Encounter } from '@generated/proto/common';
import { useSimHost, useSpecPresets } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import { useMemo } from 'react';
import { useStore } from 'zustand';

import { type PickableEncounter, pickableEncounters } from '../model/encounter_list';
import { useMyEncounters } from './useMyEncounters';
import { useSavedEncounter } from './useSavedEncounter';

// The live encounter, and the spec's preset encounters, My encounters and the user's saved ones that can run.
export const usePickableEncounters = (): { current: Encounter; encounters: PickableEncounter[] } => {
	const { sim } = useSimHost();
	const presets = useSpecPresets();
	const { entries: mine } = useMyEncounters();
	const { entries: saved } = useSavedEncounter();
	// The presets join the list once the database has loaded, as some take their targets from it.
	const ready = useSimReady();
	const live = useStore(sim.store, state => state.encounter);

	const current = useMemo(() => Encounter.create(live), [live]);
	const encounters = useMemo(() => pickableEncounters(ready ? presets.encounters : undefined, mine, saved, sim), [presets, mine, saved, sim, ready]);
	return { current, encounters };
};
