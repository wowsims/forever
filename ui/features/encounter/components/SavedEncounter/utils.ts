import type { SpecPresets } from '@features/hooks/useSavedPanel';
import { SavedEncounter } from '@generated/proto/ui';
import type { Encounter } from '@sim/raid/encounter';
import type { IndividualSimHost } from '@sim/sim_host';
import type { SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';

import { loadEncounter, presetEncounters } from '../../model/encounter_list';

export const encounterData = (encounter: Encounter): SavedEncounter => SavedEncounter.create({ encounter: encounter.toProto() });

export const serializeEncounter = (data: SavedEncounter): string => JSON.stringify(SavedEncounter.toJson(data));

export const encounterPresets = (presets: SpecPresets): Array<SavedDataPanelEntry<SavedEncounter>> =>
	presetEncounters(presets.encounters).map(({ name, encounter }) => {
		const data = SavedEncounter.create({ encounter });
		return { name, data, json: serializeEncounter(data), isPreset: true };
	});

export const loadEntry = ({ data }: SavedDataPanelEntry<SavedEncounter>, host: IndividualSimHost<any>) => loadEncounter(host, data.encounter!);
