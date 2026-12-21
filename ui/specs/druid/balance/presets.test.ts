import { isBuildActive } from '@app/preset_build_state';
import { applyBuild } from '@features/settings/model/apply_build';
import { applyDefaultRotation } from '@features/settings/model/apply_defaults';
import { APLRotation_Type } from '@generated/proto/apl';
import { Spec } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, expect, it, vi } from 'vitest';

import { DefaultBuild } from './presets';
import config from './spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(serveRealDatabase);

it('is active once the Default build loads, and on the Auto rotation the page starts with', async () => {
	const { player, host } = await makeIndividualSim({ spec: Spec.SpecBalanceDruid, config });

	applyBuild(DefaultBuild, host);
	expect(isBuildActive(DefaultBuild, host)).toBe(true);

	applyDefaultRotation(player as Player<Spec.SpecBalanceDruid>, config);
	expect(player.getRotationType()).toBe(APLRotation_Type.TypeAuto);
	expect(isBuildActive(DefaultBuild, host)).toBe(true);
});
