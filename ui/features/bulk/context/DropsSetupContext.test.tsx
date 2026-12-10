import { SimHostProvider } from '@sim/context/SimHostContext';
import { Gear } from '@sim/proto/gear';
import { patchBulkState } from '@sim/settings/bulk_settings';
import { makeDropsPlayer } from '@testing/sim/bulk_player';
import { dropsDbFixture } from '@testing/storybook/fixtures/bulk-drops';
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
	const player = makeDropsPlayer({ db: dropsDbFixture(), slice: { gear: new Gear({}) }, getGear: () => new Gear({}) });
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
