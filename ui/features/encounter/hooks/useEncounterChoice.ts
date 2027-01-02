import { useSimHost } from '@sim/context/SimHostContext';
import { useMemo } from 'react';

import { trackEvent } from '../../../tracking/utils';
import { encounterOptionCard } from '../components/EncounterCard';
import { encounterPick, loadEncounter } from '../model/encounter_list';
import { usePickableEncounters } from './usePickableEncounters';

// The encounter choice the sidebar, the Settings tab and the planner share. `onLoad` runs once a pick has loaded an
// entry, which Custom never does.
export const useEncounterChoice = (onLoad?: () => void) => {
	const host = useSimHost();
	const { current, encounters } = usePickableEncounters();
	const pick = useMemo(() => encounterPick(current, encounters), [current, encounters]);
	const renderOptionTooltip = useMemo(() => encounterOptionCard(encounters), [encounters]);
	const onPick = (value: number) => {
		const entry = encounters[value];
		if (!entry) return;
		if (entry.preset) trackEvent({ action: 'settings', category: 'encounter', label: 'preset', value: entry.name });
		loadEncounter(host, entry);
		onLoad?.();
	};
	return { current, encounters, ...pick, renderOptionTooltip, onPick };
};
