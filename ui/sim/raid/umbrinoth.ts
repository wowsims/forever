import { Encounter as EncounterProto, UnitReference_Type } from '@generated/proto/common';

import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import type { PresetEncounter } from '../presets/types';

// The database's "Barrow Deeps/Umbrinoth" preset (sim/encounters/umbrinoth_ai.go), the tank specs' default encounter.
// Applying it takes the boss, its adds and its healing model from the database once loaded. The fight lasts the
// midpoint and half-range of the logged kill times (EV-0317).
export const umbrinothPresetEncounter = (): PresetEncounter => ({
	name: 'Umbrinoth - P1',
	presetPath: 'Barrow Deeps/Umbrinoth',
	encounter: EncounterProto.create({ ...ENCOUNTER_DEFAULTS, duration: 493, durationVariation: 22 }),
	tanks: [{ type: UnitReference_Type.Player, index: 0 }],
	targetDummies: 0,
});
