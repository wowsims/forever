import { Encounter } from '@generated/proto/common';
import { useSimHost, useSpecPresets } from '@sim/context/SimHostContext';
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
	const live = useStore(sim.store, state => state.encounter);

	const current = useMemo(() => Encounter.create(live), [live]);
	const encounters = useMemo(() => pickableEncounters(presets.encounters, mine, saved), [presets, mine, saved]);
	return { current, encounters };
};
