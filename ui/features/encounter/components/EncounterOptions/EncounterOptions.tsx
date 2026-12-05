import i18n from '@i18n/config';
import type { Encounter } from '@sim/raid/encounter';
import { FieldSection } from '@ui-kit/FieldSection';

import { useShownTargetInputs } from '../../hooks/useTargetInputs';
import { TargetInputsPicker } from '../TargetsPicker';

export interface EncounterOptionsProps {
	encounter: Encounter;
}

export const EncounterOptions = ({ encounter }: EncounterOptionsProps) => {
	const inputs = useShownTargetInputs(encounter, 0);
	if (!inputs.length) return null;

	return (
		<FieldSection title={i18n.t('settings_tab.encounter.groups.target_options', { name: encounter.getTargets()[0].name })} testId="encounter-options">
			<TargetInputsPicker encounter={encounter} targetIndex={0} inputs={inputs} />
		</FieldSection>
	);
};
