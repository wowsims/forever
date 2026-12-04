import { usePickableEncounters } from '@features/encounter/hooks/usePickableEncounters';
import type { Encounter } from '@generated/proto/common';
import { BulkEncounterRef } from '@generated/proto/ui';
import { useMemo } from 'react';

import type { BulkEncounterEntry } from '../model/builds/encounters';
import { useBulkState } from './useBulkState';

// The same sources the batch resolves when it starts: the spec's preset encounters, the user's saved ones and the live
// encounter.
export const useBulkEncounters = (): { current: Encounter; entries: BulkEncounterEntry[]; checked: readonly BulkEncounterRef[] } => {
	const { current, encounters } = usePickableEncounters();
	const checked = useBulkState(slice => slice.encounters);
	const entries = useMemo(
		() => encounters.map(({ name, preset, encounter }) => ({ ref: BulkEncounterRef.create({ name, preset }), name, encounter })),
		[encounters],
	);

	return { current, entries, checked };
};
