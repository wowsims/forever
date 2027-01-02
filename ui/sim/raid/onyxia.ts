import { Encounter as EncounterProto } from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import type { PresetEncounter } from '../presets/types';

// One of the database's Onyxia presets, which gives its targets, plan, duration and healing model once loaded. The plan's
// boss health sets her execute phases, so the proportions only state them.
const onyxiaPresetEncounter = (name: string, path: string, executeProportion20: number, executeProportion35: number): PresetEncounter => ({
	name,
	presetPath: `Onyxia's Lair/${path}`,
	encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, executeProportion20, executeProportion35 }),
});

/** Her first ground phase for the tank specs, which ends above every execute phase (EV-0294). */
export const onyxiaTankEncounter = () => onyxiaPresetEncounter('Onyxia - P1', 'Onyxia', 0, 0);
/** Her whole kill as melee and ranged DPS see it (EV-0312). */
export const onyxiaMeleeEncounter = () => onyxiaPresetEncounter('Onyxia - Melee', 'Onyxia - Melee', 0.164, 0.3);
export const onyxiaRangedEncounter = () => onyxiaPresetEncounter('Onyxia - Ranged', 'Onyxia - Ranged', 0.164, 0.3);
