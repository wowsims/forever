import type { Encounter } from '@sim/raid/encounter';
import type { ChoiceOption } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { zoneNameOf } from '../../../model/encounter_card';
import { presetPreview } from '../../../model/preset_preview';
import { EncounterCard } from '../../EncounterCard';

// The card for a preset option as applying it would leave the encounter; Custom (-1) has none.
export const presetEncounterCard = (encounter: Encounter, showAttacks: boolean) => {
	const db = encounter.sim.db;
	const presets = db.getAllPresetEncounters();
	return (option: ChoiceOption<number>): ReactNode => {
		const preset = presets[option.value];
		if (!preset) return null;
		const preview = presetPreview(encounter.toProto(), preset, db);
		return <EncounterCard name={preset.path} source="preset" encounter={preview} zoneName={zoneNameOf(db, preview)} showAttacks={showAttacks} />;
	};
};
