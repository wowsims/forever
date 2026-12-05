import type { Encounter as EncounterProto } from '@generated/proto/common';
import type { Database } from '@sim/proto/database';
import type { Encounter } from '@sim/raid/encounter';
import type { ChoiceOption } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { presetPreview } from '../../../model/preset_preview';
import { EncounterCard } from '../../EncounterCard';

export const zoneNameOf = (db: Database, proto: EncounterProto): string | undefined => db.getZone(proto.zoneId)?.name;

// The card for a preset option as applying it would leave the encounter; Custom (-1) has none.
export const presetEncounterCard = (encounter: Encounter) => {
	const db = encounter.sim.db;
	const presets = db.getAllPresetEncounters();
	return (option: ChoiceOption<number>): ReactNode => {
		const preset = presets[option.value];
		if (!preset) return null;
		const preview = presetPreview(encounter.toProto(), preset, db);
		return <EncounterCard name={preset.path} source="preset" encounter={preview} zoneName={zoneNameOf(db, preview)} />;
	};
};
