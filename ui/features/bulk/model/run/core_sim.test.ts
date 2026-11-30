import { BulkSimStage, ProgressMetrics } from '@generated/proto/api';
import { APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import { Encounter, UnitStats } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Gear } from '@sim/proto/gear';
import { describe, expect, it, vi } from 'vitest';

import { bulkSimStageTitle, type CoreBulkSimContext, runCoreBulkSim } from './core_sim';

const RESULT = { baseline: { dpsMetrics: { avg: 1000, stdev: 1 } }, topResults: [], stageMetrics: [] };

const context = (runBulkSim: ReturnType<typeof vi.fn>, setSimProgress = vi.fn()) =>
	({
		simUI: { sim: { runBulkSim, db: { lookupEquipmentSpec: vi.fn() } } },
		throwIfBulkAborted: () => {},
		runWithBulkAbort: <T>(promise: Promise<T>) => promise,
		setSimProgress,
		debugOptimisationRound: () => {},
	}) as unknown as CoreBulkSimContext;

describe('runCoreBulkSim', () => {
	it('passes the encounter to the sim as its override', async () => {
		const runBulkSim = vi.fn(async (..._args: unknown[]) => RESULT);
		const signal = new AbortController().signal;
		const encounter = Encounter.create({ duration: 90, durationVariation: 10 });

		await runCoreBulkSim(context(runBulkSim), signal, {} as never, { encounter });

		expect(runBulkSim.mock.calls[0].slice(2)).toEqual([signal, { encounter }]);
	});

	it('passes the build override to the sim', async () => {
		const runBulkSim = vi.fn(async (..._args: unknown[]) => RESULT);
		const signal = new AbortController().signal;
		const encounter = Encounter.create();
		const build = { talentsString: '05-3', rotation: APLRotation.create({ type: APLRotationType.TypeAuto }), bonusStats: UnitStats.create() };

		await runCoreBulkSim(context(runBulkSim), signal, {} as never, { encounter, build });

		expect(runBulkSim.mock.calls[0].slice(2)).toEqual([signal, { encounter, build }]);
	});

	it('passes the candidates to the sim as they are', async () => {
		const runBulkSim = vi.fn(async (..._args: unknown[]) => RESULT);
		const candidates = [new Gear({})];

		await runCoreBulkSim(context(runBulkSim), new AbortController().signal, {} as never, { encounter: Encounter.create(), candidates });

		expect((runBulkSim.mock.calls[0][3] as { candidates: Gear[] }).candidates).toBe(candidates);
	});
});

describe('bulkSimStageTitle', () => {
	// i18n is not mocked: the test loader has no resources, so a title reads as its key.
	it('names the race while candidates outside the shown rows run, then the shown rows being settled', () => {
		const t = vi.spyOn(i18n, 't');
		bulkSimStageTitle(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageRace, totalSims: 101, completedSims: 61 }));
		expect(t).toHaveBeenLastCalledWith('bulk_tab.progress.race_rounds', { left: 39, count: 100 });
		bulkSimStageTitle(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageFinalist, totalSims: 101, completedSims: 95 }));
		expect(t).toHaveBeenLastCalledWith('bulk_tab.progress.finalist_rounds', { count: 5 });
		// A request with no candidate runs its baseline alone.
		bulkSimStageTitle(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageFinalist, totalSims: 1 }));
		expect(t).toHaveBeenLastCalledWith('bulk_tab.progress.baseline_round');
		t.mockRestore();
	});
});
