import type { ChoiceOption } from '@ui-kit/ChoiceField';
import type { ReactNode } from 'react';

import type { PickableEncounter } from '../../model/encounter_list';
import { ConnectedEncounterCard } from './EncounterCard';

// The card of an encounter picker's option, the entry picking it loads. Custom has none.
export const encounterOptionCard =
	(encounters: readonly PickableEncounter[]) =>
	({ value }: ChoiceOption<number>): ReactNode => {
		const entry = encounters[value];
		return entry && <ConnectedEncounterCard {...entry} />;
	};
