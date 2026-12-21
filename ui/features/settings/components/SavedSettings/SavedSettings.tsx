import { useSavedPanel } from '@features/hooks/useSavedPanel';
import { SavedDataTransfer } from '@features/saved-data-transfer/components/SavedDataTransfer';
import type { SettingsGroup } from '@features/settings/model/settings_groups';
import type { SavedSettings as SavedSettingsProto } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { withLiveSpecOptions } from '@sim/proto/spec_functions';
import type { SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';
import { SavedDataPanel } from '@ui-kit/SavedDataPanel';
import { useCallback } from 'react';

import { useCurrentGroup } from '../../hooks/useCurrentSettings';
import { useSavedGroup } from '../../hooks/useSavedSettings';
import { groupPresets, loadGroup, serializeSettings } from './utils';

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
}

export const SavedSettings = ({ group }: SavedSettingsProps) => {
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
	});

	// A Character entry without spec options for the live spec matches on everything else, as loading it keeps the live ones.
	const { currentJson } = panel;
	const isActive = useCallback(
		(entry: SavedDataPanelEntry<SavedSettingsProto>) =>
			group === 'character'
				? settings !== null && serializeSettings(withLiveSpecOptions(entry.data, settings)) === currentJson
				: entry.json === currentJson,
		[group, settings, currentJson],
	);

	return (
		<SavedDataPanel
			title={title}
			nameLabel={nameLabel}
			saveButtonText={saveButtonText}
			isActive={isActive}
			headerChildren={<SavedDataTransfer type="settings" label={panel.label} storage={storage} presets={panel.presets} />}
			{...panel}
		/>
	);
};
