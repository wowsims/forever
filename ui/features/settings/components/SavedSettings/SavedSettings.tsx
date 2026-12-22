import { useSavedPanel } from '@features/hooks/useSavedPanel';
import { SavedDataTransfer } from '@features/saved-data-transfer/components/SavedDataTransfer';
import type { SettingsGroup } from '@features/settings/model/settings_groups';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { SavedDataPanel } from '@ui-kit/SavedDataPanel';
import { useMemo } from 'react';

import { useCurrentGroup } from '../../hooks/useCurrentSettings';
import { useSavedGroup } from '../../hooks/useSavedSettings';
import { groupPresets, isActiveSettings, loadGroup, serializeSettings } from './utils';

interface PanelText {
	label: string;
	title: string;
	nameLabel: string;
	saveButtonText: string;
}

const PANEL_TEXT: Record<SettingsGroup, (gearPlanner: boolean) => PanelText> = {
	character: () => ({
		label: i18n.t('settings_tab.saved_character.settings'),
		title: i18n.t('settings_tab.saved_character.title'),
		nameLabel: i18n.t('settings_tab.saved_character.settings_name'),
		saveButtonText: i18n.t('settings_tab.saved_character.save_settings'),
	}),
	consumables: () => ({
		label: i18n.t('settings_tab.saved_consumables.settings'),
		title: i18n.t('settings_tab.saved_consumables.title'),
		nameLabel: i18n.t('settings_tab.saved_consumables.settings_name'),
		saveButtonText: i18n.t('settings_tab.saved_consumables.save_settings'),
	}),
	// A gear planner shows no debuffs.
	buffs: gearPlanner => ({
		label: i18n.t('settings_tab.saved_buffs.settings'),
		title: gearPlanner ? i18n.t('settings_tab.saved_buffs.title_planner') : i18n.t('settings_tab.saved_buffs.title'),
		nameLabel: i18n.t('settings_tab.saved_buffs.settings_name'),
		saveButtonText: i18n.t('settings_tab.saved_buffs.save_settings'),
	}),
};

export interface SavedSettingsProps {
	group: SettingsGroup;
	/** Called with the name of the entry just loaded or saved. */
	onUse?: (name: string) => void;
}

export const SavedSettings = ({ group, onUse }: SavedSettingsProps) => {
	const settings = useCurrentGroup(group);
	const storage = useSavedGroup(group);
	const { label, title, nameLabel, saveButtonText } = PANEL_TEXT[group](useSimHost().simDisabled);

	const panel = useSavedPanel({
		label,
		storage,
		current: settings,
		serialize: serializeSettings,
		load: loadGroup(group),
		presets: groupPresets(group),
		onUse,
	});

	const isActive = useMemo(() => isActiveSettings(group, settings), [group, settings]);

	return (
		<SavedDataPanel
			title={title}
			nameLabel={nameLabel}
			saveButtonText={saveButtonText}
			isActive={isActive}
			headerChildren={<SavedDataTransfer type={group} label={panel.label} storage={storage} presets={panel.presets} />}
			{...panel}
		/>
	);
};
