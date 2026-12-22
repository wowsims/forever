import { encounterData, encounterPresets, isActiveEncounter } from '@features/encounter/components/SavedEncounter/utils';
import { useSavedEncounter } from '@features/encounter/hooks/useSavedEncounter';
import { cardTag } from '@features/settings/model/card_summaries';
import { useSimHost, useSpecPresets } from '@sim/context/SimHostContext';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { useMemo } from 'react';

/** The name of the saved encounter or encounter preset that the Saved Encounters panel marks as loaded. */
export const useEncounterTag = (lastUsed: string | undefined): string | undefined => {
	const host = useSimHost();
	const specPresets = useSpecPresets();
	const { entries } = useSavedEncounter();
	const { isTankSpec } = host.player.playerSpec;
	const current = useStoreSubscribe(useStoreField(['encounter:*', 'healingModel'])!, () => encounterData(host.sim.encounter, host));
	const presets = useMemo(() => encounterPresets(specPresets), [specPresets]);
	return useMemo(
		() => cardTag(lastUsed, entries, presets, ({ data }) => isActiveEncounter(data, current.encounter!, current.healingModel, isTankSpec)),
		[lastUsed, entries, presets, current, isTankSpec],
	);
};
