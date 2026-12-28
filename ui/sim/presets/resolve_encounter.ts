import { Encounter } from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import { presetChanges } from '../raid/encounter';
import type { Sim } from '../sim';
import type { PresetEncounter } from './types';

export function resolvePresetEncounter(encounter: PresetEncounter | undefined, sim: Sim): PresetEncounter | undefined {
	if (!encounter?.presetPath) return encounter;
	const { db } = sim;
	const preset = db?.getPresetEncounter(encounter.presetPath);
	if (!preset) return undefined;

	return {
		...encounter,
		encounter: Encounter.create({ ...ENCOUNTER_DEFAULTS, ...encounter.encounter, ...presetChanges(db, preset) }),
		healingModel: encounter.healingModel ?? preset.healingModel,
	};
}
