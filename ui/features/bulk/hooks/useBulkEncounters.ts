import { usePickableEncounters } from '@features/encounter/hooks/usePickableEncounters';
import type { PickableEncounter } from '@features/encounter/model/encounter_list';
import type { Encounter } from '@generated/proto/common';
import type { BulkEncounterRef } from '@generated/proto/ui';
import { useSimHost } from '@sim/context/SimHostContext';
import { useMemo } from 'react';

import { bulkEncounterEntries } from '../model/builds/encounters';
import { useBulkState } from './useBulkState';

// The same sources the batch resolves when it starts: the spec's preset encounters, My encounters, the user's saved ones and
// the live encounter.
export const useBulkEncounters = (): { current: Encounter; entries: PickableEncounter[]; checked: readonly BulkEncounterRef[] } => {
	const { player } = useSimHost();
	const { current, encounters } = usePickableEncounters();
	const entries = useMemo(() => bulkEncounterEntries(player, encounters), [player, encounters]);
	const checked = useBulkState(slice => slice.encounters);

	return { current, entries, checked };
};
