import { isBuildActive } from '@app/preset_build_state';
import { applyBuild } from '@features/settings/model/apply_build';
import { Spec } from '@generated/proto/common';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { PRESET_BUILD_COMBAT_BS, PRESET_BUILD_MUTILATE_ASN } from './presets';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(serveRealDatabase);

describe('a Rogue build', () => {
	it.each([
		['Asn Muti', PRESET_BUILD_MUTILATE_ASN],
		['Combat BS', PRESET_BUILD_COMBAT_BS],
	])('highlights %s after applying it', async (_name, build) => {
		const { host } = await makeIndividualSim({ spec: Spec.SpecRogue });
		applyBuild(build, host);

		expect(isBuildActive(build, host)).toBe(true);
	});
});
