import { isBuildActive } from '@app/preset_build_state';
import { applyBuild } from '@features/settings/model/apply_build';
import { Spec } from '@generated/proto/common';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, expect, it, vi } from 'vitest';

import { BalancedBisBuild, BalancedBisEpWeights, BalancedPreBisBuild, BalancedPreBisEpWeights } from './presets';
import config from './spec';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(serveRealDatabase);

it('switches gear and EP weights together between the two Balanced builds', async () => {
	const { host, player } = await makeIndividualSim({ spec: Spec.SpecProtectionPaladin, config });

	applyBuild(BalancedPreBisBuild, host);
	expect(isBuildActive(BalancedPreBisBuild, host)).toBe(true);
	expect(player.getEpWeights().equals(BalancedPreBisEpWeights.epWeights)).toBe(true);

	applyBuild(BalancedBisBuild, host);
	expect(isBuildActive(BalancedBisBuild, host)).toBe(true);
	expect(isBuildActive(BalancedPreBisBuild, host)).toBe(false);
	expect(player.getEpWeights().equals(BalancedBisEpWeights.epWeights)).toBe(true);
	expect(player.getGear().asSpec()).toEqual(config.defaults.gear);
});
