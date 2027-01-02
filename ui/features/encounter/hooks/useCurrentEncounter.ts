import type { SavedEncounter } from '@generated/proto/ui';
import { useSimHost } from '@sim/context/SimHostContext';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { useCallback } from 'react';

import { encounterData, isActiveEncounter } from '../components/SavedEncounter/utils';
import { repairedEncounter } from '../model/target_inputs';

export const useCurrentEncounter = () => {
	const host = useSimHost();
	const current = useStoreSubscribe(useStoreField(['encounter:*', 'healingModel'])!, () => encounterData(host.sim.encounter, host));
	// Compared as a load would leave the entry.
	const isActive = useCallback(
		({ data }: { data: SavedEncounter }) =>
			isActiveEncounter({ ...data, encounter: data.encounter && repairedEncounter(data.encounter, host.sim.db) }, current),
		[current, host],
	);
	return { current, isActive };
};
