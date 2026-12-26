import { AreaType, Encounter as EncounterProto, EncounterPlan } from '@generated/proto/common';

import { CURRENT_API_VERSION } from '../constants/other';
import { ONYXIA_DURATION, ONYXIA_KILL_DURATION, onyxiaPlan, onyxiaTargetProto } from '../proto/sim_tables_auto_gen';

const ONYXIA_ZONE_ID = 2159;
const ONYXIA_AREA_TYPES = [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic];

// The database's "Onyxia's Lair/Onyxia" preset (sim/encounters/onyxia_ai.go) for the tank specs' preset lists, which
// are built before the database loads. The plan's boss health keeps her above every execute phase (EV-0294).
export const onyxiaEncounterProto = (): EncounterProto =>
	EncounterProto.create({
		...ONYXIA_DURATION,
		executeProportion20: 0,
		executeProportion35: 0,
		zoneId: ONYXIA_ZONE_ID,
		areaTypes: ONYXIA_AREA_TYPES,
		targets: [onyxiaTargetProto()],
		plan: onyxiaPlan(),
		apiVersion: CURRENT_API_VERSION,
	});

// The database's "Onyxia - Melee" and "Onyxia - Ranged" presets (sim/encounters/onyxia_dps.go) for the DPS specs'
// preset lists. The plan's boss health sets her execute phases (EV-0312).
export const onyxiaDPSEncounterProto = (plan: EncounterPlan): EncounterProto =>
	EncounterProto.create({
		...ONYXIA_KILL_DURATION,
		executeProportion20: 0.164,
		executeProportion35: 0.3,
		zoneId: ONYXIA_ZONE_ID,
		areaTypes: ONYXIA_AREA_TYPES,
		targets: [onyxiaTargetProto()],
		plan,
		apiVersion: CURRENT_API_VERSION,
	});
