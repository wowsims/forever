import { StatSweepResult } from '@generated/proto/api';
import { Spec, Stat } from '@generated/proto/common';
import { UnitStat } from '@sim/proto/stats';
import { Sim } from '@sim/sim';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { runStatSweep } from './run';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());
vi.mock('@sim/cache/stat_sweep_history', () => ({ saveRun: vi.fn(async () => {}) }));

beforeAll(() => serveDatabase());

describe('runStatSweep', () => {
	it('sizes a fixed sweep with no count of its own from the run precision, as Simulate does: the default count without power tools', async () => {
		const { sim } = await makeIndividualSim();
		sim.setIterations(3000);
		const statSweep = vi.spyOn(sim, 'statSweep').mockResolvedValue(StatSweepResult.create());
		const noop = () => {};

		await runStatSweep(
			{ sim, specId: Spec.SpecDpsWarrior },
			{
				stats: [{ unitStat: UnitStat.fromStat(Stat.StatStrength), label: 'Strength', baseStatValue: 100 }],
				range: 0,
				step: 10,
				metric: 'dps',
				precision: { precisionMode: 'iterations', iterations: 0, targetCi: 0, maxIterationMultiplier: 0 },
				firstColorSlot: 0,
				batchLabel: '',
			},
			{ onProgress: noop, onRunUpdate: noop, onRunEnd: noop },
		);

		expect(sim.getShowPowerTools()).toBe(false);
		expect(statSweep.mock.calls[0][0].baseRequest!.simOptions!.iterations).toBe(Sim.DEFAULT_ITERATIONS);
	});
});
