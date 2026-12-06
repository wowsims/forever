import type { Encounter } from '@sim/raid/encounter';
import type { ChoiceOption } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import { presetPreview } from '../../model/preset_preview';
import { presetChoice } from '../EncounterPicker/utils/configs';
import { ConnectedEncounterCard } from './EncounterCard';

// The card for a preset option as applying it would leave the encounter; Custom and My encounters have none.
export const presetEncounterCard = (encounter: Encounter) => {
	const db = encounter.sim.db;
	const presets = db.getAllPresetEncounters();
	return (option: ChoiceOption<string>): ReactNode => {
		const preset = presets.find((_, index) => presetChoice(index) === option.value);
		if (!preset) return null;
		return <ConnectedEncounterCard name={preset.path} source="preset" encounter={presetPreview(encounter.toProto(), preset, db)} />;
	};
};
