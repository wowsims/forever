import { EncounterPicker, SavedEncounter, TargetsPicker } from '@features/encounter';
import { SelectorModal } from '@features/gear/components/SelectorModal';
import { OpenSelectorModalContext, useSelectorModalState } from '@features/gear/hooks/useSelectorModal';
import { CustomSection, OtherSettings, PlayerSettings, SavedSettings } from '@features/settings';
import { SETTINGS_GROUPS } from '@features/settings/model/settings_groups';
import i18n from '@i18n/config';
import { PresetConfigurationCategory } from '@sim/constants/preset_categories';
import { useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { TabPanelColumns } from '@ui-kit/TabPanelColumns';

import { PresetConfigurationPicker } from '../PresetConfigurationPicker';

const SETTINGS_PRESETS = [PresetConfigurationCategory.Settings];
const ENCOUNTER_PRESETS = [PresetConfigurationCategory.Encounter];
// One list for the tab, as a build that sets both the settings and the encounter would show in each list otherwise.
const SETTINGS_AND_ENCOUNTER_PRESETS = [PresetConfigurationCategory.Settings, PresetConfigurationCategory.Encounter];

/** The settings presets of the Settings and the Buffs & Consumes tabs, which the narrow screen's presets dialog also shows. */
export const SettingsPresets = () => (
	<>
		<PresetConfigurationPicker categories={SETTINGS_PRESETS} />
		{SETTINGS_GROUPS.map(group => (
			<SavedSettings key={group} group={group} />
		))}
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
 * in one column, and the encounter across the other two with its targets, each one's level, mob type and defenses,
 * under it. A gear planner runs no encounter, so it shows the character alone.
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
				{/* The encounter takes two of the three columns, and its targets the full width under it. */}
				{!gearPlanner && (
					<TabPanelColumns.Col className="lg:col-span-2">
						{ready && (
							<>
								<ContentBlock
									rootDataAttributes={{ 'data-block': 'encounter-settings' }}
									config={{ header: { title: i18n.t('settings_tab.encounter.title') } }}>
									<EncounterPicker showExecuteProportion={config.encounterPicker.showExecuteProportion} />
								</ContentBlock>
								<ContentBlock
									rootDataAttributes={{ 'data-block': 'targets-settings' }}
									config={{ header: { title: i18n.t('settings_tab.encounter.groups.targets') } }}>
									<TargetsPicker encounter={host.sim.encounter} />
								</ContentBlock>
							</>
						)}
					</TabPanelColumns.Col>
				)}
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="settings-presets">
				<PresetConfigurationPicker categories={gearPlanner ? SETTINGS_PRESETS : SETTINGS_AND_ENCOUNTER_PRESETS} />
				{SETTINGS_GROUPS.map(group => (
					<SavedSettings key={group} group={group} />
				))}
				{!gearPlanner && <SavedEncounter />}
			</TabPanelColumns.Right>
			<SelectorModal state={selector} id="item-swap-selector-modal" rail={false} />
		</OpenSelectorModalContext>
	);
};
