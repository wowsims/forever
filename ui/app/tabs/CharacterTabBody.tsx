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

/** The presets column of the Character and the Buffs & Consumes tabs, which the narrow screen's presets dialog also shows. */
export const SettingsPresets = () => (
	<>
		<PresetConfigurationPicker categories={SETTINGS_PRESETS} />
		<SavedSettings />
	</>
);

export const CharacterTabBody = () => {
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
				{/* The spec's own sections, such as the pet, sit under the player, and the other settings beside them. */}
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
						</>
					)}
				</TabPanelColumns.Col>
				{hasOtherSettings && (
					<TabPanelColumns.Col>
						{ready && (
							<ContentBlock
								rootDataAttributes={{ 'data-block': 'other-settings' }}
								config={{ header: { title: i18n.t('settings_tab.other.title') } }}>
								<OtherSettings inputs={config.otherInputs.inputs} itemSlots={itemSwapSlots} />
							</ContentBlock>
						)}
					</TabPanelColumns.Col>
				)}
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="character-presets">
				<SettingsPresets />
			</TabPanelColumns.Right>
			<SelectorModal state={selector} id="item-swap-selector-modal" rail={false} />
		</OpenSelectorModalContext>
	);
};
