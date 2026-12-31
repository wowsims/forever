import { applyIndividualDefaults, type DefaultsHost } from '@features/settings/model/apply_defaults';
import { AreaType, Spec } from '@generated/proto/common';
import type { SpecDefinition } from '@sim/spec_config';
import { makeIndividualSim, serveRealDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

const specs = Object.entries(import.meta.glob<SpecDefinition<any>>('./*/*/spec.ts', { eager: true, import: 'default' }));

beforeAll(() => serveRealDatabase());

const applyDefaults = async (spec: SpecDefinition<any>) => {
	const { host, player, sim } = await makeIndividualSim({ spec: spec.spec, config: spec });
	const defaultsHost = Object.assign(host, {
		statWeightActionSettings: { applyDefaults: () => {} },
		statSweepSettings: { applyDefaults: () => {} },
	}) as unknown as DefaultsHost<typeof spec.spec>;
	applyIndividualDefaults(defaultsHost);
	return { player, sim };
};

describe('default swap consumables', () => {
	it.each(specs.filter(([, spec]) => spec.defaults.consumables.swapMhImbueId))('%s retains its swap imbue when applying defaults', async (_file, spec) => {
		const { player } = await applyDefaults(spec);
		expect(player.getConsumes().swapMhImbueId).toBe(spec.defaults.consumables.swapMhImbueId);
	});
});

describe('default encounter zone', () => {
	it.each(specs)('%s starts in a zone with the expected area types', async (_file, spec) => {
		const { sim } = await applyDefaults(spec);
		const zone = sim.db.getZone(sim.encounter.getZoneId());
		expect(zone).toBeTruthy();
		const extraAreas = spec.spec === Spec.SpecFeralCatDruid ? [AreaType.AreaTypeHaunted] : [];
		expect(sim.encounter.getAreaTypes()).toEqual([...zone!.areaTypes, ...extraAreas]);
	});
});
