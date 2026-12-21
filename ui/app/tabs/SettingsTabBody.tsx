import { EncounterPicker, SavedEncounter, TargetsPicker } from '@features/encounter';
import { SelectorModal } from '@features/gear/components/SelectorModal';
import { OpenSelectorModalContext, useSelectorModalState } from '@features/gear/hooks/useSelectorModal';
import { CustomSection, OtherSettings, PlayerSettings, SavedSettings } from '@features/settings';
import i18n from '@i18n/config';
import { PresetConfigurationCategory } from '@sim/constants/preset_categories';
import { useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { TabPanelColumns } from '@ui-kit/TabPanelColumns';

import { PresetConfigurationPicker } from '../PresetConfigurationPicker';

const SETTINGS_PRESETS = [PresetConfigurationCategory.Settings];
const ENCOUNTER_PRESETS = [PresetConfigurationCategory.Encounter];

/** The settings presets of the Settings and the Buffs & Consumes tabs, which the narrow screen's presets dialog also shows. */
export const SettingsPresets = () => (
	<>
		<PresetConfigurationPicker categories={SETTINGS_PRESETS} />
		<SavedSettings />
	</>
);

/** The encounter presets of the Settings tab, which the narrow screen's presets dialog also shows. */
export const EncounterPresets = () => (
	<>
		<PresetConfigurationPicker categories={ENCOUNTER_PRESETS} />
		<SavedEncounter />
	</>
);

/**
 * The character besides its gear and talents, and the fight: the player, the spec's own sections and its other settings
 * in one column, the encounter in the next and its targets, each one's level, mob type and defenses, in the third. A gear
 * planner runs no encounter, so it shows the character alone.
 */
export const SettingsTabBody = () => {
	const host = useSimHost();
	const config = useSpecConfig();
	const ready = useSimReady();

	const itemSwapSlots = config.itemSwapSlots || [];
	const hasOtherSettings = config.otherInputs.inputs.length > 0 || itemSwapSlots.length > 0;
	const selector = useSelectorModalState();
	// With simulation disabled, only sections that change the character's stats are shown.
	const gearPlanner = host.simDisabled;
	const sections = gearPlanner ? [] : (config.sections ?? []);

	return (
		<OpenSelectorModalContext value={selector.openTab}>
			<TabPanelColumns.Left>
				<TabPanelColumns.Col>
					{ready && (
						<>
							<ContentBlock
								rootDataAttributes={{ 'data-block': 'player-settings' }}
								config={{ header: { title: i18n.t('settings_tab.player.title') } }}>
								<PlayerSettings iconInputs={config.playerIconInputs} inputs={config.playerInputs?.inputs ?? []} />
							</ContentBlock>
							{sections.map(section => (
								<CustomSection key={section.id} section={section} />
							))}
							{hasOtherSettings && (
								<ContentBlock
									rootDataAttributes={{ 'data-block': 'other-settings' }}
									config={{ header: { title: i18n.t('settings_tab.other.title') } }}>
									<OtherSettings inputs={config.otherInputs.inputs} itemSlots={itemSwapSlots} />
								</ContentBlock>
							)}
						</>
					)}
				</TabPanelColumns.Col>
				{!gearPlanner && (
					<TabPanelColumns.Col>
						{ready && (
							<ContentBlock
								rootDataAttributes={{ 'data-block': 'encounter-settings' }}
								config={{ header: { title: i18n.t('settings_tab.encounter.title') } }}>
								<EncounterPicker showExecuteProportion={config.encounterPicker.showExecuteProportion} />
							</ContentBlock>
						)}
					</TabPanelColumns.Col>
				)}
				{!gearPlanner && (
					<TabPanelColumns.Col>
						{ready && (
							<ContentBlock
								rootDataAttributes={{ 'data-block': 'targets-settings' }}
								config={{ header: { title: i18n.t('settings_tab.encounter.groups.targets') } }}>
								<TargetsPicker encounter={host.sim.encounter} />
							</ContentBlock>
						)}
					</TabPanelColumns.Col>
				)}
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="settings-presets">
				<SettingsPresets />
				{!gearPlanner && <EncounterPresets />}
			</TabPanelColumns.Right>
			<SelectorModal state={selector} id="item-swap-selector-modal" rail={false} />
		</OpenSelectorModalContext>
	);
};
