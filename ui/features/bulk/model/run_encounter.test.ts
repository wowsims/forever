import { pickableEncounters } from '@features/encounter/model/encounter_list';
import { Encounter, Target } from '@generated/proto/common';
import { BulkEncounterRef, SavedEncounter } from '@generated/proto/ui';
import { bulkState, loadStoredBulkRunEncounter } from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { describe, expect, it, vi } from 'vitest';

import { CURRENT_ENCOUNTER_REF } from './builds/encounters';
import { bulkRunEncounterEntry, bulkRunEncounterSetup, setBulkRunEncounter } from './run_encounter';

vi.mock('@i18n/config', () => ({
	default: { t: (key: string) => key },
}));

const encounter = (duration: number) => Encounter.create({ duration, durationVariation: 5, targets: [Target.create()] });

const PATCHWERK = encounter(180);
const COUNCIL = encounter(240);
const ENTRIES = pickableEncounters([{ name: 'Patchwerk', encounter: PATCHWERK }], [{ name: 'Patchwerk', data: SavedEncounter.create({ encounter: COUNCIL }) }]);

const ref = (name: string, preset = false) => BulkEncounterRef.create({ name, preset });

describe('bulkRunEncounterEntry', () => {
	it('reads the empty ref as Current encounter', () => expect(bulkRunEncounterEntry(ENTRIES, CURRENT_ENCOUNTER_REF)).toBeUndefined());
	it('tells a preset from a saved encounter of the same name', () => {
		expect(bulkRunEncounterEntry(ENTRIES, ref('Patchwerk', true))?.encounter).toEqual(PATCHWERK);
		expect(bulkRunEncounterEntry(ENTRIES, ref('Patchwerk'))?.encounter).toEqual(COUNCIL);
	});
	it('reads a ref no entry holds as Current encounter', () => expect(bulkRunEncounterEntry(ENTRIES, ref('Gone'))).toBeUndefined());
});

describe('setBulkRunEncounter', () => {
	it('stores the pick per spec and bumps the settings counter, so the Drops count rereads the cache', () => {
		const player = makeBulkPlayer();
		setBulkRunEncounter(player, ref('Council'));
		expect(bulkState(player).runEncounter).toEqual(ref('Council'));
		expect(loadStoredBulkRunEncounter(player)).toEqual(ref('Council'));
		expect(bulkState(player).v.settings).toBe(1);
	});
});

describe('bulkRunEncounterSetup', () => {
	const SAVED_KEY = 'saved-encounters';
	const current = encounter(60);
	const hostWith = (saved: Record<string, Encounter>) => {
		const player = makeBulkPlayer();
		const record = Object.fromEntries(
			Object.entries(saved).map(([name, proto]) => [name, SavedEncounter.toJson(SavedEncounter.create({ encounter: proto }))]),
		);
		player.sim.env.storage.setItem(SAVED_KEY, JSON.stringify(record));
		return {
			player,
			sim: Object.assign(player.sim, { encounter: { toProto: () => current } }),
			individualConfig: { presets: { encounters: [{ name: 'Patchwerk', encounter: PATCHWERK }] } },
			getSavedEncounterStorageKey: () => SAVED_KEY,
		} as unknown as IndividualSimHost<any>;
	};

	it('runs the picked encounter under its name', () => {
		const host = hostWith({});
		setBulkRunEncounter(host.player, ref('Patchwerk', true));
		expect(bulkRunEncounterSetup(host)).toEqual({ name: 'Patchwerk', isCurrent: false, encounter: PATCHWERK });
	});

	it('runs the Encounter tab on Current encounter or when the pick is gone, and the pick returns once it is saved again', () => {
		const host = hostWith({});
		expect(bulkRunEncounterSetup(host)).toEqual({ name: '', isCurrent: true, encounter: current });
		setBulkRunEncounter(host.player, ref('Council'));
		expect(bulkRunEncounterSetup(host)).toEqual({ name: '', isCurrent: true, encounter: current });
		expect(bulkState(host.player).runEncounter).toEqual(ref('Council'));

		const again = hostWith({ Council: COUNCIL });
		setBulkRunEncounter(again.player, ref('Council'));
		expect(bulkRunEncounterSetup(again)).toEqual({ name: 'Council', isCurrent: false, encounter: COUNCIL });
	});
});
