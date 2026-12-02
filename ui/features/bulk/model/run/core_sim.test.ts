import { BulkSimStage, ProgressMetrics } from '@generated/proto/api';
import { APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import { Encounter, UnitStats } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Gear } from '@sim/proto/gear';
import { describe, expect, it, vi } from 'vitest';

import { type CoreBulkSimContext, runCoreBulkSim } from './core_sim';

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

	it("keeps each top result's backend rank, paired errors and tie with the next result", async () => {
		const gear = {};
		const runBulkSim = vi.fn(async (..._args: unknown[]) => ({
			...RESULT,
			topResults: [
				{ gear, dpsMetrics: { avg: 1010, stdev: 1 }, pairedErrorToNextResult: 4, pairedErrorToBaseline: 2, tiedWithNextResult: true },
				{ gear, dpsMetrics: { avg: 1000, stdev: 1 }, pairedErrorToNextResult: 0, pairedErrorToBaseline: 3, tiedWithNextResult: false },
			],
		}));

		const { topGearResults } = await runCoreBulkSim(context(runBulkSim), new AbortController().signal, {} as never, { encounter: Encounter.create() });

		expect(topGearResults.map(row => [row.backendRank, row.pairedErrorToNextResult, row.pairedErrorToBaseline, row.tiedWithNextResult])).toEqual([
			[0, 4, 2, true],
			[1, 0, 3, false],
		]);
	});
});

describe('the progress title', () => {
	// i18n is not mocked: the test loader has no resources, so the spy reads which title each report takes.
	it('names the cull stage while candidates outside the shown rows run, then the shown rows being settled', async () => {
		const t = vi.spyOn(i18n, 't');
		const titles: unknown[][] = [];
		const setSimProgress = vi.fn(() => titles.push(t.mock.lastCall!));
		const runBulkSim = vi.fn(async (onProgress: (progress: ProgressMetrics) => void) => {
			onProgress(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageCull, totalSims: 101, completedSims: 61, totalIterations: 1 }));
			onProgress(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageFinalist, totalSims: 101, completedSims: 95, totalIterations: 1 }));
			// A request with no candidate runs its baseline alone.
			onProgress(ProgressMetrics.create({ bulkStage: BulkSimStage.BulkSimStageFinalist, totalSims: 1, totalIterations: 1 }));
			return RESULT;
		});

		await runCoreBulkSim(context(runBulkSim, setSimProgress), new AbortController().signal, {} as never, { encounter: Encounter.create() });

		expect(titles).toEqual([
			['bulk_tab.progress.cull_rounds', { left: 39, count: 100 }],
			['bulk_tab.progress.finalist_rounds', { count: 5 }],
			['bulk_tab.progress.baseline_round'],
		]);
		t.mockRestore();
	});
});
