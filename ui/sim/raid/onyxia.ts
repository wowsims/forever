import { AreaType, Encounter as EncounterProto } from '@generated/proto/common';

import { CURRENT_API_VERSION } from '../constants/other';
import type { PresetEncounter } from '../presets/types';
import { ONYXIA_HEALING_MODEL, onyxiaTargetProto } from '../proto/sim_tables_auto_gen';

// The database's "Onyxia's Lair/Onyxia" preset (sim/encounters/onyxia_ai.go) for the tank specs' preset lists, which
// are built before the database loads. Her first ground phase lasts 145 s, ±23 s, and ends at 65% health, so no
// execute phase is reached (EV-0294).
export const onyxiaEncounterProto = (): EncounterProto =>
	EncounterProto.create({
		duration: 145,
		durationVariation: 23,
		executeProportion20: 0,
		executeProportion35: 0,
		zoneId: 2159,
		areaTypes: [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic],
		targets: [onyxiaTargetProto()],
		apiVersion: CURRENT_API_VERSION,
	});

export const onyxiaPresetEncounter = (): PresetEncounter => ({
	name: 'Onyxia - P1',
	encounter: onyxiaEncounterProto(),
	healingModel: ONYXIA_HEALING_MODEL,
});
