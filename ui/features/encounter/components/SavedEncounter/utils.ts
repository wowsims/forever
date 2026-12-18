import type { SpecPresets } from '@features/hooks/useSavedPanel';
import { SavedEncounter } from '@generated/proto/ui';
import type { Encounter } from '@sim/raid/encounter';
import type { IndividualSimHost } from '@sim/sim_host';
import type { SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';

import { giveTankHealing, loadEncounter, presetEncounters } from '../../model/encounter_list';

// Saved without the My encounters mark, so loading the entry cannot tie the encounter to an entry of My encounters.
export const encounterData = (encounter: Encounter): SavedEncounter => SavedEncounter.create({ encounter: { ...encounter.toProto(), myEncounter: false } });

export const serializeEncounter = (data: SavedEncounter): string => JSON.stringify(SavedEncounter.toJson(data));

export const encounterPresets = (presets: SpecPresets, host: IndividualSimHost<any>): Array<SavedDataPanelEntry<SavedEncounter>> =>
	presetEncounters(presets.encounters).map(({ name, encounter, tooltip, healingModel }) => {
		const data = SavedEncounter.create({ encounter });
		return {
			name,
			data,
			json: serializeEncounter(data),
			tooltip,
			isPreset: true,
			afterLoad: () => giveTankHealing(host, healingModel),
		};
	});

export const loadEntry = ({ data }: SavedDataPanelEntry<SavedEncounter>, host: IndividualSimHost<any>) => loadEncounter(host, { encounter: data.encounter! });
