import { applyIndividualDefaults, type DefaultsHost } from '@features/settings/model/apply_defaults';
import type { SpecDefinition } from '@sim/spec_config';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const specs = Object.entries(import.meta.glob<SpecDefinition<any>>('./*/*/spec.ts', { eager: true, import: 'default' }));

beforeAll(() => serveRealDatabase());

describe('default swap consumables', () => {
	it.each(specs.filter(([, spec]) => spec.defaults.consumables.swapMhImbueId))('%s retains its swap imbue when applying defaults', async (_file, spec) => {
		const { host, player } = await makeIndividualSim({ spec: spec.spec, config: spec });
		const defaultsHost = Object.assign(host, {
			statWeightActionSettings: { applyDefaults: () => {} },
			statSweepSettings: { applyDefaults: () => {} },
		}) as unknown as DefaultsHost<typeof spec.spec>;
		applyIndividualDefaults(defaultsHost);
		expect(player.getConsumes().swapMhImbueId).toBe(spec.defaults.consumables.swapMhImbueId);
	});
});
