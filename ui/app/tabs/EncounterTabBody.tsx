import { EncounterPicker, SavedEncounter } from '@features/encounter';
import i18n from '@i18n/config';
import { PresetConfigurationCategory } from '@sim/constants/preset_categories';
import { useSpecConfig } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { TabPanelColumns } from '@ui-kit/TabPanelColumns';

import { PresetConfigurationPicker } from '../PresetConfigurationPicker';

const ENCOUNTER_PRESETS = [PresetConfigurationCategory.Encounter];

/** The tab's presets column, which the narrow screen's presets dialog also shows. */
export const EncounterPresets = () => (
	<>
		<PresetConfigurationPicker categories={ENCOUNTER_PRESETS} />
		<SavedEncounter />
	</>
);

// A gear planner runs no encounter, so it has no Encounter tab.
export const EncounterTabBody = () => {
	const config = useSpecConfig();
	const ready = useSimReady();

	return (
		<>
			<TabPanelColumns.Left variant="auto-columns">
				{ready && (
					<ContentBlock
						rootDataAttributes={{ 'data-block': 'encounter-settings' }}
						config={{ header: { title: i18n.t('settings_tab.encounter.title') } }}>
						<EncounterPicker showExecuteProportion={config.encounterPicker.showExecuteProportion} />
					</ContentBlock>
				)}
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="encounter-presets">
				<EncounterPresets />
			</TabPanelColumns.Right>
		</>
	);
};
