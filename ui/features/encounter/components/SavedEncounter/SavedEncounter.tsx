import { useSavedPanel } from '@features/hooks/useSavedPanel';
import { SavedDataTransfer } from '@features/saved-data-transfer/components/SavedDataTransfer';
import type { SavedEncounter as SavedEncounterProto } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { useSim } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { subscribeEncounterChange } from '@sim/state/subscriptions';
import { SavedDataPanel, type SavedDataPanelEntry } from '@ui-kit/SavedDataPanel';
import { useCallback } from 'react';

import { useSavedEncounter } from '../../hooks/useSavedEncounter';
import { zoneNameOf } from '../../model/encounter_card';
import { EncounterCard } from '../EncounterCard';
import { encounterData, encounterPresets, loadEncounter, serializeEncounter } from './utils';

export const SavedEncounter = () => {
	const sim = useSim();
	const { encounter } = sim;
	const storage = useSavedEncounter();
	const { threat: showThreat } = useDisplayMetrics(sim);
	const panel = useSavedPanel({
		label: i18n.t('settings_tab.saved_encounters.encounter'),
		storage,
		current: useStoreSubscribe(subscribeEncounterChange(encounter), () => encounterData(encounter)),
		serialize: serializeEncounter,
		load: loadEncounter,
		presets: encounterPresets,
	});

	const renderEntryTooltip = useCallback(
		(entry: SavedDataPanelEntry<SavedEncounterProto>) =>
			entry.data.encounter && (
				<EncounterCard
					name={entry.name}
					source={entry.isPreset ? 'preset' : 'saved'}
					encounter={entry.data.encounter}
					zoneName={zoneNameOf(sim.db, entry.data.encounter)}
					showAttacks={showThreat}
				/>
			),
		[sim, showThreat],
	);

	return (
		<SavedDataPanel
			title={i18n.t('settings_tab.saved_encounters.title')}
			nameLabel={i18n.t('settings_tab.saved_encounters.encounter_name')}
			saveButtonText={i18n.t('settings_tab.saved_encounters.save_encounter')}
			headerChildren={<SavedDataTransfer type="encounter" label={panel.label} storage={storage} presets={panel.presets} />}
			renderEntryTooltip={renderEntryTooltip}
			{...panel}
		/>
	);
};
