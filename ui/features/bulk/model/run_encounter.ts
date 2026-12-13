import type { PickableEncounter } from '@features/encounter/model/encounter_list';
import type { BulkEncounterRef } from '@generated/proto/ui';
import type { BulkEncounterSetup } from '@sim/bulk/types';
import type { Player } from '@sim/player/player';
import { bulkState, patchBulkState, storeBulkRunEncounter } from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';

import { pickableBulkEncounters } from './builds/encounters';
import { sameRef, type SavedRef } from './builds/saved_refs';

// Undefined for the empty ref, which is the Current encounter, and for a ref no entry holds.
export const bulkRunEncounterEntry = (entries: readonly PickableEncounter[], ref: SavedRef): PickableEncounter | undefined =>
	entries.find(entry => sameRef(entry, ref));

// The picked encounter, or the Encounter tab's when none is picked or the pick is gone.
export const bulkRunEncounterSetup = (host: IndividualSimHost<any>): BulkEncounterSetup => {
	const picked = bulkRunEncounterEntry(pickableBulkEncounters(host), bulkState(host.player).runEncounter);
	return picked
		? { name: picked.name, isCurrent: false, encounter: picked.encounter, healingModel: picked.healingModel }
		: { name: '', isCurrent: true, encounter: host.sim.encounter.toProto() };
};

// Bumps `settings`: the Drops count leaves out the selected items the cache holds for the encounter.
export const setBulkRunEncounter = (player: Player<any>, ref: BulkEncounterRef) => {
	patchBulkState(player, { runEncounter: ref }, ['settings']);
	storeBulkRunEncounter(player, ref);
};
