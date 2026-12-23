// The Retribution builds load what their .siml files state.
import { isBuildActive } from '@app/preset_build_state';
import { applyBuild } from '@features/settings/model/apply_build';
import { ItemSlot, Spec } from '@generated/proto/common';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { DefaultBuild, HolyShockBuild, HolyShockItemSwap } from './presets';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

// The real database, so the gear sets and the swap set find their items.
beforeAll(serveRealDatabase);

describe('a Retribution build', () => {
	it('fills the swap set for Holy Shock', async () => {
		const { player, host } = await makeIndividualSim({ spec: Spec.SpecRetributionPaladin });

		applyBuild(HolyShockBuild, host);

		expect(player.itemSwapSettings.getItem(ItemSlot.ItemSlotMainHand)?.item.id).toBe(HolyShockItemSwap.itemSwap.items[ItemSlot.ItemSlotMainHand].id);
	});

	it.each([DefaultBuild, HolyShockBuild])('turns item swap off, leaves "in front of target" on and is active once $name loads', async build => {
		const { player, host } = await makeIndividualSim({ spec: Spec.SpecRetributionPaladin });
		player.itemSwapSettings.setEnableItemSwap(true);
		player.setInFrontOfTarget(true);

		applyBuild(build, host);

		expect(player.itemSwapSettings.getEnableItemSwap()).toBe(false);
		expect(player.getInFrontOfTarget()).toBe(true);
		expect(isBuildActive(build, host)).toBe(true);
	});

	it('is no longer active once item swap is turned on after Holy Shock loads', async () => {
		const { player, host } = await makeIndividualSim({ spec: Spec.SpecRetributionPaladin });

		applyBuild(HolyShockBuild, host);
		player.itemSwapSettings.setEnableItemSwap(true);

		expect(isBuildActive(HolyShockBuild, host)).toBe(false);
	});
});
