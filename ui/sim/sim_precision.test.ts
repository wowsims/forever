import { PrecisionMetric, RaidSimRequest, SimPrecision } from '@generated/proto/api';
import { Spec } from '@generated/proto/common';
import { PrecisionMode, SimSettings } from '@generated/proto/ui';
import { makeIndividualSim, serveDatabase } from '@testing/sim/individual_sim';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { simMaxIterations } from './settings/precision';
import { Sim } from './sim';

vi.mock('@sim/workers/worker_pool', async () => (await import('@testing/sim/worker_pool')).idleWorkerPool());

beforeAll(() => serveDatabase());

const loaded = async (saved: Partial<SimSettings>) => {
	const { sim } = await makeIndividualSim();
	sim.fromProto(SimSettings.create(saved));
	return { mode: sim.getPrecisionMode(), target: sim.getPrecisionTarget(), max: sim.getMaxIterationMultiplier(), iterations: sim.getIterations() };
};

describe('Sim precision settings', () => {
	it('keeps the mode, the target and Max through toProto and fromProto', async () => {
		const { sim } = await makeIndividualSim();
		sim.setPrecisionMode('iterations');
		sim.setPrecisionTarget(0.35);
		sim.setMaxIterationMultiplier(5);

		const { sim: loadedSim } = await makeIndividualSim();
		loadedSim.fromProto(sim.toProto());

		expect([loadedSim.getPrecisionMode(), loadedSim.getPrecisionTarget(), loadedSim.getMaxIterationMultiplier()]).toEqual(['iterations', 0.35, 5]);
	});

	it('loads settings saved without a mode at no count, the default count or 25,000 as Target ± 0.2 %', async () => {
		for (const iterations of [0, Sim.DEFAULT_ITERATIONS, 25000]) {
			expect(await loaded({ precisionMode: PrecisionMode.PrecisionModeUnknown, iterations })).toMatchObject({ mode: 'target', target: 0.2, max: 0 });
		}
	});

	it('loads settings saved without a mode at any other count as that many iterations', async () => {
		expect(await loaded({ precisionMode: PrecisionMode.PrecisionModeUnknown, iterations: 3000 })).toMatchObject({ mode: 'iterations', iterations: 3000 });
	});

	it('loads a saved mode as saved, and a target of 0 or less as 0.2 %', async () => {
		expect(await loaded({ precisionMode: PrecisionMode.PrecisionModeIterations, iterations: 12500, targetErrorPct: 0.5 })).toMatchObject({
			mode: 'iterations',
			target: 0.5,
		});
		expect(await loaded({ precisionMode: PrecisionMode.PrecisionModeTarget, targetErrorPct: 0, maxIterationMultiplier: 4 })).toMatchObject({
			mode: 'target',
			target: 0.2,
			max: 4,
		});
		expect(await loaded({ precisionMode: PrecisionMode.PrecisionModeTarget, targetErrorPct: -0.5 })).toMatchObject({ target: 0.2 });
	});

	it('defaults to Target ± 0.2 % with no Max', async () => {
		const { sim } = await makeIndividualSim();
		sim.setPrecisionMode('iterations');
		sim.applyDefaults(false, false);

		expect([sim.getPrecisionMode(), sim.getPrecisionTarget(), sim.getMaxIterationMultiplier()]).toEqual(['target', 0.2, 0]);
	});
});

const simWithPowerTools = async (spec?: Spec) => {
	const { sim } = await makeIndividualSim({ spec });
	sim.setShowPowerTools(true);
	return sim;
};

describe('Sim.makeRaidSimRequest precision', () => {
	it('sends no precision unless asked, even in Target ± mode', async () => {
		const sim = await simWithPowerTools();
		sim.setPrecisionMode('target');

		const { simOptions } = sim.makeRaidSimRequest();

		expect(simOptions!.precision).toBeUndefined();
		expect(simOptions!.iterations).toBe(Sim.DEFAULT_ITERATIONS);
	});

	it('runs Target ± with its Max in the precision and no count, up to the largest count with no Max and up to Max thousand with one', async () => {
		const sim = await simWithPowerTools();
		sim.setPrecisionMode('target');
		sim.setPrecisionTarget(0.3);

		const uncapped = sim.makeRaidSimRequest({ precision: true }).simOptions!;
		sim.setMaxIterationMultiplier(5);
		const capped = sim.makeRaidSimRequest({ precision: true }).simOptions!;

		expect(uncapped.precision).toEqual(SimPrecision.create({ targetErrorPct: 0.3, metric: PrecisionMetric.PrecisionMetricDps }));
		expect(uncapped.iterations).toBe(0);
		expect(simMaxIterations(uncapped)).toBe(2147483647);
		expect(capped.precision!.maxIterationMultiplier).toBe(5);
		expect(capped.iterations).toBe(0);
		expect(simMaxIterations(capped)).toBe(5000);
	});

	it('holds a Max past the largest count at the largest count', async () => {
		const sim = await simWithPowerTools();
		sim.setMaxIterationMultiplier(3_000_000_000);

		const request = sim.makeRaidSimRequest({ precision: true });

		expect(simMaxIterations(request.simOptions!)).toBe(2147483647);
		expect(() => RaidSimRequest.toBinary(request)).not.toThrow();
	});

	it('targets TPS for a tank spec and HPS for a healing spec', async () => {
		const metricOf = async (spec: Spec) => {
			const sim = await simWithPowerTools(spec);
			sim.setPrecisionMode('target');
			return sim.makeRaidSimRequest({ precision: true }).simOptions!.precision!.metric;
		};

		expect(await metricOf(Spec.SpecProtectionWarrior)).toBe(PrecisionMetric.PrecisionMetricTps);
		expect(await metricOf(Spec.SpecHealerPriest)).toBe(PrecisionMetric.PrecisionMetricHps);
	});

	it('keeps a fixed count in Iterations mode', async () => {
		const sim = await simWithPowerTools();
		sim.setPrecisionMode('iterations');
		sim.setIterations(3000);

		const { precision, iterations } = sim.makeRaidSimRequest({ precision: true }).simOptions!;

		expect([precision, iterations]).toEqual([undefined, 3000]);
	});

	it('takes the defaults without power tools, up to 100,000 iterations, whatever is saved, and the saved precision again with them', async () => {
		const sim = await simWithPowerTools();
		sim.setPrecisionMode('iterations');
		sim.setIterations(3000);
		sim.setPrecisionTarget(0.05);
		sim.setMaxIterationMultiplier(5);
		const sent = () => {
			const options = sim.makeRaidSimRequest({ precision: true }).simOptions!;
			return [
				options.precision?.targetErrorPct,
				options.precision ? simMaxIterations(options) : options.iterations,
				sim.makeRaidSimRequest().simOptions!.iterations,
			];
		};

		sim.setShowPowerTools(false);
		expect(sent()).toEqual([0.2, 100_000, Sim.DEFAULT_ITERATIONS]);
		expect([sim.getPrecisionMode(), sim.getIterations(), sim.getPrecisionTarget(), sim.getMaxIterationMultiplier()]).toEqual(['iterations', 3000, 0.05, 5]);

		sim.setShowPowerTools(true);
		expect(sent()).toEqual([undefined, 3000, 3000]);
	});
});
