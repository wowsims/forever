import { AreaType, Encounter as EncounterProto, EncounterPlan } from '@generated/proto/common';

import { CURRENT_API_VERSION } from '../constants/other';
import { onyxiaTargetProto } from '../proto/sim_tables_auto_gen';

const ONYXIA_ZONE_ID = 2159;
const ONYXIA_AREA_TYPES = [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic];

// The database's "Onyxia's Lair/Onyxia" preset (sim/encounters/onyxia_ai.go) for the tank specs' preset lists, which
// are built before the database loads. Her first ground phase lasts 145 s, ±23 s, and ends at 65% health, so no
// execute phase is reached (EV-0294).
export const onyxiaEncounterProto = (): EncounterProto =>
	EncounterProto.create({
		duration: 145,
		durationVariation: 23,
		executeProportion20: 0,
		executeProportion35: 0,
		zoneId: ONYXIA_ZONE_ID,
		areaTypes: ONYXIA_AREA_TYPES,
		targets: [onyxiaTargetProto()],
		apiVersion: CURRENT_API_VERSION,
	});

// The database's "Onyxia - Melee" and "Onyxia - Ranged" presets (sim/encounters/onyxia_dps.go) for the DPS specs'
// preset lists. Her kill lasts 713 s, ±215 s, and the plan's boss health sets her execute phases (EV-0309).
export const onyxiaDPSEncounterProto = (plan: EncounterPlan): EncounterProto =>
	EncounterProto.create({
		duration: 713,
		durationVariation: 215,
		executeProportion20: 0.164,
		executeProportion35: 0.3,
		zoneId: ONYXIA_ZONE_ID,
		areaTypes: ONYXIA_AREA_TYPES,
		targets: [onyxiaTargetProto()],
		plan,
		apiVersion: CURRENT_API_VERSION,
	});
