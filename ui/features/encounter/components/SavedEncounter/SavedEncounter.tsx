import { useSavedPanel } from '@features/hooks/useSavedPanel';
import { SavedDataTransfer } from '@features/saved-data-transfer/components/SavedDataTransfer';
import type { SavedEncounter as SavedEncounterProto } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { subscribeAll, subscribeEncounterChange, subscribePlayerField } from '@sim/state/subscriptions';
import { SavedDataPanel, type SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';
import { useCallback } from 'react';

import { useSavedEncounter } from '../../hooks/useSavedEncounter';
import { ConnectedEncounterCard } from '../EncounterCard';
import { encounterData, encounterPresets, isActiveEncounter, loadEntry, serializeEncounter } from './utils';

const renderEntryTooltip = ({ name, isPreset, data }: SavedDataPanelEntry<SavedEncounterProto>) =>
	data.encounter && <ConnectedEncounterCard name={name} preset={!!isPreset} encounter={data.encounter} />;

export interface SavedEncounterProps {
	/** Called with the name of the entry just loaded or saved. */
	onUse?: (name: string) => void;
}

export const SavedEncounter = ({ onUse }: SavedEncounterProps) => {
	const host = useSimHost();
	const { player } = host;
	const { encounter } = host.sim;
	const storage = useSavedEncounter();
	const current = useStoreSubscribe(subscribeAll([subscribeEncounterChange(encounter), subscribePlayerField(player, 'healingModel')]), () =>
		encounterData(encounter, host),
	);
	const panel = useSavedPanel({
		label: i18n.t('settings_tab.saved_encounters.encounter'),
		storage,
		current,
		serialize: serializeEncounter,
		load: loadEntry,
		presets: encounterPresets,
		onUse,
	});

	const isActive = useCallback(
		({ data }: SavedDataPanelEntry<SavedEncounterProto>) => isActiveEncounter(data, current.encounter!, current.healingModel, player.playerSpec.isTankSpec),
		[current, player],
	);

	return (
		<SavedDataPanel
			title={i18n.t('settings_tab.saved_encounters.title')}
			nameLabel={i18n.t('settings_tab.saved_encounters.encounter_name')}
			saveButtonText={i18n.t('settings_tab.saved_encounters.save_encounter')}
			isActive={isActive}
			headerChildren={<SavedDataTransfer type="encounter" label={panel.label} storage={storage} presets={panel.presets} />}
			renderEntryTooltip={renderEntryTooltip}
			{...panel}
		/>
	);
};
