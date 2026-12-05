import { Encounter as EncounterProto, PresetEncounter, Target as TargetProto } from '@generated/proto/common';
import type { Database } from '@sim/proto/database';
import { areaTypeSet, presetZoneId } from '@sim/raid/encounter';

// The encounter applying the preset would leave: the current one with the preset's targets and zone.
export const presetPreview = (current: EncounterProto, preset: PresetEncounter, db: Database): EncounterProto => {
	const preview = EncounterProto.clone(current);
	preview.targets = preset.targets.map(presetTarget => (presetTarget.target ? TargetProto.clone(presetTarget.target) : TargetProto.create()));
	const zoneId = presetZoneId(db, preset);
	if (zoneId) {
		preview.zoneId = zoneId;
		preview.areaTypes = areaTypeSet(db.getZone(zoneId)?.areaTypes ?? []);
	}
	return preview;
};
