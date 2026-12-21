import { Tabs } from '@base-ui/react/tabs';
import { BUFFS_TAB_ID, CHARACTER_TAB_ID, ENCOUNTER_TAB_ID, GEAR_TAB_ID, ROTATION_TAB_ID, TALENTS_TAB_ID } from '@features/hooks/useActivateTab';
import i18n from '@i18n/config';
import { PresetConfigurationCategory } from '@sim/constants/preset_categories';
import { useSimHost } from '@sim/context/SimHostContext';
import { Dialog } from '@ui-kit/Dialog';
import { TabNav } from '@ui-kit/TabNav';
import type { ComponentType } from 'react';

import { GearPresets } from './GearPresets';
import { PresetConfigurationPicker } from './PresetConfigurationPicker';
import { useActiveSimTab } from './SimTabs';
import { SettingsPresets } from './tabs/CharacterTabBody';
import { EncounterPresets } from './tabs/EncounterTabBody';
import { RotationSidebar } from './tabs/RotationTabBody';
import { TalentPresets } from './tabs/TalentsTabBody';

const ALL_CATEGORIES = Object.values(PresetConfigurationCategory);

const BuildPresets = () => <PresetConfigurationPicker categories={ALL_CATEGORIES} />;

interface PresetSection {
	id: string;
	/** The sim tabs whose presets column this is, which open the dialog on it. */
	tabs?: ReadonlyArray<string>;
	title: string;
	body: ComponentType;
}

const presetSections = (simDisabled: boolean): ReadonlyArray<PresetSection> => [
	{ id: 'presets-builds', title: i18n.t('sidebar.buttons.presets.builds'), body: BuildPresets },
	{ id: 'presets-gear', tabs: [GEAR_TAB_ID], title: i18n.t('gear_tab.title'), body: GearPresets },
	{ id: 'presets-settings', tabs: [CHARACTER_TAB_ID, BUFFS_TAB_ID], title: i18n.t('settings_tab.title'), body: SettingsPresets },
	...(simDisabled ? [] : [{ id: 'presets-encounter', tabs: [ENCOUNTER_TAB_ID], title: i18n.t('encounter_tab.title'), body: EncounterPresets }]),
	{ id: 'presets-talents', tabs: [TALENTS_TAB_ID], title: i18n.t('talents_tab.title'), body: TalentPresets },
	...(simDisabled ? [] : [{ id: 'presets-rotation', tabs: [ROTATION_TAB_ID], title: i18n.t('rotation_tab.title'), body: RotationSidebar }]),
];

// Mounted with each opening of the dialog, so it opens on the open sim tab's presets, and on the builds from any other.
const PresetSections = () => {
	const sections = presetSections(useSimHost().simDisabled);
	const activeTab = useActiveSimTab();
	return (
		<Tabs.Root className="contents" defaultValue={sections.find(section => activeTab !== null && section.tabs?.includes(activeTab))?.id ?? sections[0].id}>
			<TabNav tabs={sections.map(section => ({ id: section.id, label: section.title }))} />
			{sections.map(section => (
				<Tabs.Panel key={section.id} value={section.id} id={section.id} className="flex flex-col gap-section">
					<section.body />
				</Tabs.Panel>
			))}
		</Tabs.Root>
	);
};

export interface SimPresetsDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

/** Every presets column the tabs keep at their foot, in one dialog the narrow screen's dock opens. */
export const SimPresetsDialog = ({ open, onOpenChange }: SimPresetsDialogProps) => (
	<Dialog open={open} onOpenChange={onOpenChange} testId="sim-presets-dialog" title={i18n.t('sidebar.buttons.presets.title')}>
		<PresetSections />
	</Dialog>
);
