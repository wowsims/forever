import type { Encounter as EncounterProto, PresetEncounter } from '@generated/proto/common';
import type { Database } from '@sim/proto/database';
import { presetChanges } from '@sim/raid/encounter';

// The encounter applying the preset would leave: the current one with the preset's targets, plan and zone, and its
// duration and variation where it sets them.
export const presetPreview = (current: EncounterProto, preset: PresetEncounter, db: Database): EncounterProto => ({
	...current,
	...presetChanges(db, preset),
});
