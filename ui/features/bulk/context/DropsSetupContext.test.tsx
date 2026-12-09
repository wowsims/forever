import { Race } from '@generated/proto/common';
import { ContentPhase } from '@generated/proto/ui';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { PlayerSpecs } from '@sim/player/specs';
import { Gear } from '@sim/proto/gear';
import { raceToFaction } from '@sim/proto/utils';
import { patchBulkState } from '@sim/settings/bulk_settings';
import { patchSlice, PLAYER_FIELDS, seedKeyed, type SimStore, zeroVersions } from '@sim/state/sim_store';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { dropsItemsFixture, dropsNamesFixture } from '@testing/storybook/fixtures/bulk-drops';
import { act, render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { useBulkMode } from '../hooks/useBulkMode';
import { setBulkMode } from '../model/mode';
import { DropsSetupProvider, useDropsSetup } from './DropsSetupContext';

vi.mock('@sim/hooks/useSimReady', () => ({ useSimReady: () => true }));

// Each render's mode and the size of the source tree it was given, in order.
const renders: Array<{ drops: boolean; sources: number }> = [];
const Probe = () => {
	const { drops } = useBulkMode();
	renders.push({ drops, sources: useDropsSetup().tree.length });
	return null;
};

const mount = () => {
	const items = dropsItemsFixture();
	const names = dropsNamesFixture();
	const player = makeBulkPlayer({
		getGear: () => new Gear({}),
		getFaction: () => raceToFaction[Race.RaceHuman],
		getSpec: () => PlayerSpecs.DpsWarrior.specID,
		getClass: () => PlayerSpecs.DpsWarrior.classID,
		sim: {
			getPhase(this: { store: SimStore }) {
				return this.store.getState().sim.phase;
			},
			db: {
				getAllItems: () => items,
				getZone: (id: number) => ({ name: names.zone(id) }),
				getNpc: (id: number) => ({ name: names.npc(id) }),
				getRepFaction: () => undefined,
			},
		},
	});
	patchSlice(player.sim.store, 'sim', { phase: ContentPhase.ContentPhase1 });
	seedKeyed(player.sim.store, 'players', player.storeKey, { race: Race.RaceHuman, gear: new Gear({}), v: zeroVersions(PLAYER_FIELDS) } as never);
	patchBulkState(player, { mode: 'gear' });
	render(
		<SimHostProvider host={{ player, sim: player.sim } as never}>
			<DropsSetupProvider>
				<Probe />
			</DropsSetupProvider>
		</SimHostProvider>,
	);
	return player;
};

describe('DropsSetupProvider', () => {
	it('reads nothing in Gear and holds the source tree from the first render after a switch to Drops', () => {
		const player = mount();
		act(() => setBulkMode(player, 'drops'));

		expect(renders[0]).toEqual({ drops: false, sources: 0 });
		expect(renders.find(entry => entry.drops)?.sources).toBeGreaterThan(0);
	});
});
