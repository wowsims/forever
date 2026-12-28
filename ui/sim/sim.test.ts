import {
	BulkCandidatesResult,
	BulkEnchantSlotOptions,
	BulkSettings,
	BulkSimRequest,
	BulkSimResult,
	ErrorOutcome,
	ErrorOutcomeType,
	Player as PlayerProto,
	PrecisionMetric,
	Raid as RaidProto,
	RaidSimRequest,
	RaidSimResult,
	ReforgeOptimizeResult,
	ReforgeSettings,
	SimPrecision,
	StatSweepRequest,
	StatSweepResult,
	StatWeightsResult,
} from '@generated/proto/api';
import { APLListItem, APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import {
	ConsumableType,
	Cooldowns,
	EnchantType,
	Encounter as EncounterProto,
	EquipmentSpec,
	ItemRandomSuffix,
	ItemSlot,
	ItemSpec,
	ItemType,
	Profession,
	PseudoStat,
	Stat,
	Target,
	UnitReference,
	UnitReference_Type as UnitType,
	UnitStats,
} from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import { ContentPhase, SimSettings, UIEnchant, UIItem } from '@generated/proto/ui';
import { makeEquippedItem } from '@testing/storybook/fixtures/gear';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import type { BulkSimOverrides } from './bulk/types';
import { EquippedItem } from './proto/equipped_item';
import { Gear } from './proto/gear';
import { Stats } from './proto/stats';
import { Sim, SimError } from './sim';
import { RequestTypes } from './sim_signal_manager';
import type { Env } from './state/env';
import { hashString } from './utils/misc';

const mocks = vi.hoisted(() => ({
	raidSimAsync: vi.fn(),
	runFixedSim: vi.fn(),
	runPrecisionTargetSim: vi.fn(),
	isWasm: vi.fn(() => Promise.resolve(false)),
	getNumWorkers: vi.fn(() => 1),
	computeStats: vi.fn(() => new Promise(() => {})),
	reforgeOptimizeAsync: vi.fn(),
	runConcurrentBulkSim: vi.fn(),
	bulkSimAsync: vi.fn(),
	bulkCandidates: vi.fn(),
	bulkCombinationCount: vi.fn(),
	statSweepAsync: vi.fn(),
	runConcurrentStatSweep: vi.fn(),
	statWeightsAsync: vi.fn(),
	db: {} as Record<string, unknown>,
}));

vi.mock('./workers/worker_pool', () => ({
	generateRequestId: () => 'test-request',
	WorkerPool: class {
		setNumWorkers() {}
		getNumWorkers = mocks.getNumWorkers;
		isWasm = mocks.isWasm;
		raidSimAsync = mocks.raidSimAsync;
		computeStats = mocks.computeStats;
		reforgeOptimizeAsync = mocks.reforgeOptimizeAsync;
		bulkSimAsync = mocks.bulkSimAsync;
		bulkCandidates = mocks.bulkCandidates;
		bulkCombinationCount = mocks.bulkCombinationCount;
		statSweepAsync = mocks.statSweepAsync;
		statWeightsAsync = mocks.statWeightsAsync;
	},
}));

beforeEach(() => {
	mocks.isWasm.mockReset().mockResolvedValue(false);
	for (const key of Object.keys(mocks.db)) delete mocks.db[key];
});

vi.mock('./wasm', () => ({
	runConcurrentBulkSim: mocks.runConcurrentBulkSim,
	runFixedSim: mocks.runFixedSim,
	runPrecisionTargetSim: mocks.runPrecisionTargetSim,
	runConcurrentStatWeights: vi.fn(),
	runConcurrentStatSweep: mocks.runConcurrentStatSweep,
}));

vi.mock('./proto/database', () => ({
	Database: { get: () => Promise.resolve(mocks.db) },
}));

const makeEnv = (): Env => ({
	storage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
	location: { hash: '', search: '', href: 'http://localhost/', hostname: 'localhost', setHash: () => {} },
	hardwareConcurrency: 1,
	onPageHide: () => () => {},
});

// A stand-in for the request `makeRaidSimRequest` builds.
const makeRequest = (iterations: number, profession = Profession.ProfessionUnknown) =>
	RaidSimRequest.create({
		raid: { parties: [{ players: [{ profession1: profession }] }] },
		simOptions: { iterations },
	});

const makeGear = (label: string) =>
	({
		withoutEnchanting: vi.fn(() => makeGear(`${label}-stripped`)),
		toDatabase: vi.fn(() => ({ label })),
		asSpec: vi.fn(() => ({ label })),
		adjustImbues: vi.fn((consumables: unknown) => consumables),
	}) as unknown as Gear;

const runningSignals = (sim: Sim) => (sim.signalManager as unknown as { running: Map<unknown, unknown> }).running;

const makeSim = ({ iterations = 100, profession = Profession.ProfessionUnknown, concurrent = false } = {}) => {
	const sim = new Sim({ env: makeEnv() });
	vi.spyOn(sim.raid, 'isEmpty').mockReturnValue(false);
	vi.spyOn(sim.encounter, 'getTargets').mockReturnValue([{}] as any);
	vi.spyOn(sim, 'waitForInit').mockResolvedValue();
	vi.spyOn(sim, 'shouldUseWasmConcurrency').mockResolvedValue(concurrent);
	vi.spyOn(sim, 'makeRaidSimRequest').mockImplementation(() => makeRequest(iterations, profession));
	return sim;
};

describe('Sim worker count', () => {
	const makeSimWith = (hardwareConcurrency: number, stored: string | null = null) =>
		new Sim({ env: { ...makeEnv(), hardwareConcurrency, storage: { getItem: () => stored, setItem: () => {}, removeItem: () => {} } } });

	it.each([
		[1, 0],
		[2, 2],
		[3, 3],
		[4, 4],
		[8, 4],
		[12, 6],
		[20, 10],
		[32, 16],
		[64, 16],
	])('starts a profile with %i logical cores at %i workers', (cores, workers) => {
		expect(makeSimWith(cores).getWasmConcurrency()).toBe(workers);
	});

	it('keeps a stored count', () => {
		expect(makeSimWith(20, '2').getWasmConcurrency()).toBe(2);
	});
});

describe('Sim.statWeights', () => {
	it('sends the whole raid, target dummies included, for every spec', async () => {
		const sim = makeSim();
		const raid = RaidProto.create({ targetDummies: 9, numActiveParties: 2 });
		vi.spyOn(sim.raid, 'toProto').mockReturnValue(raid);
		vi.spyOn(sim.encounter, 'toProto').mockReturnValue(EncounterProto.create());
		mocks.statWeightsAsync.mockReset().mockResolvedValue(StatWeightsResult.create());
		const player = {
			getParty: () => ({ getBuffs: () => undefined }),
			getRaidIndex: () => 0,
			toProto: () => PlayerProto.create(),
		} as never;
		await sim.statWeights(player, [Stat.StatHealingPower], [], Stat.StatHealingPower, vi.fn());
		const request = mocks.statWeightsAsync.mock.calls[0][0];
		expect(request.raid).toEqual(raid);
		expect(request.hpsReferenceStat).toBe(Stat.StatHealingPower);
	});
});

describe('Sim.getUnitMetadata', () => {
	it("lends a target dummy slot, and a random friendly target, the context player's metadata", () => {
		const sim = new Sim({ env: makeEnv() });
		const metadata = {};
		const contextPlayer = { getMetadata: () => metadata } as never;
		const lookUp = (type: UnitType, index = 0) =>
			sim.getUnitMetadata(UnitReference.create({ type, index }), contextPlayer, UnitReference.create({ type: UnitType.Self }));

		expect(lookUp(UnitType.RandomFriendlyTarget)).toBeUndefined();
		sim.raid.setTargetDummies(2);
		expect(lookUp(UnitType.Player, 1)).toBe(metadata);
		expect(lookUp(UnitType.Player, 2)).toBeUndefined();
		expect(lookUp(UnitType.RandomFriendlyTarget)).toBe(metadata);
	});
});

describe('Sim.runSim', () => {
	beforeEach(() => {
		mocks.raidSimAsync.mockReset().mockResolvedValue(RaidSimResult.create());
		mocks.runFixedSim.mockReset().mockResolvedValue(RaidSimResult.create());
		mocks.runPrecisionTargetSim.mockReset().mockResolvedValue(RaidSimResult.create());
	});

	it('rejects before registering anything when the raid is empty', async () => {
		const sim = makeSim();
		vi.spyOn(sim.raid, 'isEmpty').mockReturnValue(true);

		await expect(sim.runSim({ raw: true })).rejects.toThrow('sim.run_errors.raid_empty');
		expect(runningSignals(sim).size).toBe(0);
		expect(mocks.raidSimAsync).not.toHaveBeenCalled();
	});

	it('rejects when the encounter has no targets', async () => {
		const sim = makeSim();
		vi.spyOn(sim.encounter, 'getTargets').mockReturnValue([]);

		await expect(sim.runSim({ raw: true })).rejects.toThrow('sim.run_errors.no_targets');
	});

	it('substitutes the gear option onto the player, stripping ring enchants for a non-enchanter', async () => {
		const sim = makeSim();
		const gear = makeGear('gear');

		await sim.runSim({ gear, raw: true });

		expect(gear.withoutEnchanting).toHaveBeenCalled();
		const [request] = mocks.raidSimAsync.mock.calls[0];
		const player = request.raid.parties[0].players[0];
		expect(player.database).toEqual({ label: 'gear-stripped' });
		expect(player.equipment).toEqual({ label: 'gear-stripped' });
	});

	it('keeps the ring enchants when the player is an enchanter', async () => {
		const sim = makeSim({ profession: Profession.Enchanting });
		const gear = makeGear('gear');

		await sim.runSim({ gear, raw: true });

		expect(gear.withoutEnchanting).not.toHaveBeenCalled();
		const [request] = mocks.raidSimAsync.mock.calls[0];
		expect(request.raid.parties[0].players[0].database).toEqual({ label: 'gear' });
	});

	it('leaves the player untouched when no gear option is given', async () => {
		const sim = makeSim();

		await sim.runSim({ raw: true });

		const [request] = mocks.raidSimAsync.mock.calls[0];
		const player = request.raid.parties[0].players[0];
		expect(player.database).toBeUndefined();
		expect(player.equipment).toBeUndefined();
	});

	it('returns the raw request/result pair without building or emitting a SimResult', async () => {
		const sim = makeSim();
		const result = RaidSimResult.create();
		mocks.raidSimAsync.mockResolvedValue(result);
		const emitted = vi.fn();
		sim.simResultEmitter.on(emitted);

		const returned = await sim.runSim({ raw: true });

		expect(Array.isArray(returned)).toBe(true);
		const [request, raw] = returned as [RaidSimRequest, RaidSimResult];
		expect(request).toBe(mocks.raidSimAsync.mock.calls[0][0]);
		expect(raw).toBe(result);
		expect(emitted).not.toHaveBeenCalled();
	});

	it('returns an aborted outcome instead of throwing, and unregisters its signals', async () => {
		const sim = makeSim();
		const aborted = RaidSimResult.create({ error: ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted, message: 'aborted' }) });
		mocks.raidSimAsync.mockResolvedValue(aborted);

		const returned = await sim.runSim();

		expect(returned).toBe(aborted.error);
		expect(runningSignals(sim).size).toBe(0);
	});

	it('still throws a SimError for a real error outcome', async () => {
		const sim = makeSim();
		mocks.raidSimAsync.mockResolvedValue(
			RaidSimResult.create({ error: ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeError, message: 'boom' }) }),
		);

		await expect(sim.runSim()).rejects.toThrow(SimError);
		expect(runningSignals(sim).size).toBe(0);
	});

	it('sends a count of one block or less to one worker whole even with wasm concurrency available', async () => {
		for (const iterations of [1, 100]) {
			mocks.raidSimAsync.mockClear();
			const sim = makeSim({ iterations, concurrent: true });

			await sim.runSim({ raw: true });

			expect(mocks.raidSimAsync).toHaveBeenCalledTimes(1);
		}
		expect(mocks.runFixedSim).not.toHaveBeenCalled();
	});

	it('runs a count above one block in blocks when wasm concurrency is available', async () => {
		const sim = makeSim({ iterations: 101, concurrent: true });

		await sim.runSim({ raw: true });

		expect(mocks.runFixedSim).toHaveBeenCalledTimes(1);
		expect(mocks.raidSimAsync).not.toHaveBeenCalled();
	});

	it('sends a count above one block to one worker whole without wasm concurrency', async () => {
		const sim = makeSim({ iterations: 3000, concurrent: false });

		await sim.runSim({ raw: true });

		expect(mocks.raidSimAsync).toHaveBeenCalledTimes(1);
		expect(mocks.runFixedSim).not.toHaveBeenCalled();
	});

	it('runs a Target ± request in blocks when wasm concurrency is available', async () => {
		const sim = makeSim({ concurrent: true });
		const request = makeRequest(0);
		request.simOptions!.precision = SimPrecision.create({ targetErrorPct: 0.2, metric: PrecisionMetric.PrecisionMetricDps });
		vi.mocked(sim.makeRaidSimRequest).mockReturnValue(request);

		await sim.runSim({ precision: true, raw: true });

		expect(mocks.runPrecisionTargetSim).toHaveBeenCalledTimes(1);
		expect(mocks.runPrecisionTargetSim.mock.calls[0][0]).toBe(request);
		expect(mocks.runFixedSim).not.toHaveBeenCalled();
		expect(mocks.raidSimAsync).not.toHaveBeenCalled();
	});

	it('sends a Target ± request to one worker whole, precision kept, without wasm concurrency', async () => {
		const sim = makeSim({ concurrent: false });
		const request = makeRequest(0);
		request.simOptions!.precision = SimPrecision.create({ targetErrorPct: 0.2, metric: PrecisionMetric.PrecisionMetricDps });
		vi.mocked(sim.makeRaidSimRequest).mockReturnValue(request);

		await sim.runSim({ precision: true, raw: true });

		expect(mocks.raidSimAsync).toHaveBeenCalledTimes(1);
		expect(mocks.raidSimAsync.mock.calls[0][0].simOptions.precision).toEqual(
			SimPrecision.create({ targetErrorPct: 0.2, metric: PrecisionMetric.PrecisionMetricDps }),
		);
		expect(mocks.runPrecisionTargetSim).not.toHaveBeenCalled();
		expect(mocks.runFixedSim).not.toHaveBeenCalled();
	});

	it('builds its request from its options as given', async () => {
		const sim = makeSim();

		await sim.runSim({ raw: true });
		await sim.runSim({ precision: true, raw: true });

		expect(vi.mocked(sim.makeRaidSimRequest).mock.calls.map(([options]) => options?.precision)).toEqual([undefined, true]);
	});

	it('forwards the progress callback option to the worker', async () => {
		const sim = makeSim();
		const onProgress = vi.fn();

		await sim.runSim({ onProgress, raw: true });

		expect(mocks.raidSimAsync.mock.calls[0][1]).toBe(onProgress);
	});
});

describe('Sim.updateCharacterStats', () => {
	const statsResult = (health: number) => ({
		errorResult: '',
		raidStats: { parties: [{ players: [{ finalStats: { stats: [health] } }] }] },
		encounterStats: { targets: [] },
	});

	const makeStatsSim = () => {
		const sim = makeSim();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue({} as any);
		vi.spyOn(sim.encounter, 'toProto').mockReturnValue({} as any);
		vi.spyOn(sim.encounter.targetsMetadata, 'update').mockResolvedValue(false);
		return sim;
	};

	beforeEach(() => {
		mocks.computeStats.mockReset();
	});

	// Without a guard the older reply can land last and overwrite the newer stats.
	it('discards a reply that a newer recompute has already superseded', async () => {
		const sim = makeStatsSim();
		const player = { setCurrentStats: vi.fn(), updateMetadata: vi.fn(async () => false) };
		vi.spyOn(sim.raid, 'getPlayers').mockReturnValue([player] as any);

		let settleFirst!: (value: unknown) => void;
		mocks.computeStats
			.mockImplementationOnce(() => new Promise(resolve => (settleFirst = resolve)))
			.mockImplementationOnce(() => Promise.resolve(statsResult(200)));

		const stale = sim.updateCharacterStats();
		const fresh = sim.updateCharacterStats();
		await fresh;
		settleFirst(statsResult(100));
		await stale;

		expect(player.setCurrentStats).toHaveBeenCalledTimes(1);
		expect(player.setCurrentStats.mock.calls[0][0]).toEqual({ finalStats: { stats: [200] } });
	});

	it('writes when nothing has superseded it', async () => {
		const sim = makeStatsSim();
		const player = { setCurrentStats: vi.fn(), updateMetadata: vi.fn(async () => false) };
		vi.spyOn(sim.raid, 'getPlayers').mockReturnValue([player] as any);
		mocks.computeStats.mockResolvedValue(statsResult(300));

		await sim.updateCharacterStats();

		expect(player.setCurrentStats).toHaveBeenCalledWith({ finalStats: { stats: [300] } });
	});

	// A stale error would otherwise raise a crash toast for work whose result nobody wants.
	it('does not report an error from a superseded reply', async () => {
		const sim = makeStatsSim();
		vi.spyOn(sim.raid, 'getPlayers').mockReturnValue([] as any);
		const crashes: unknown[] = [];
		sim.crashEmitter.on(e => crashes.push(e));

		let settleFirst!: (value: unknown) => void;
		mocks.computeStats
			.mockImplementationOnce(() => new Promise(resolve => (settleFirst = resolve)))
			.mockImplementationOnce(() => Promise.resolve(statsResult(400)));

		const stale = sim.updateCharacterStats();
		const fresh = sim.updateCharacterStats();
		await fresh;
		settleFirst({ errorResult: 'boom' });
		await stale;

		expect(crashes).toEqual([]);
	});
});

describe('Sim stats for an edited player', () => {
	const hit = (value: number) => Stats.fromMap({ [Stat.StatHitRating]: value });

	const makeBonusSim = () => {
		const sim = makeSim();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{ bonusStats: hit(5).toProto() }] }] }));
		vi.spyOn(sim.encounter, 'toProto').mockReturnValue({} as any);
		return sim;
	};

	beforeEach(() => {
		mocks.computeStats.mockReset();
	});

	it('reports an error result for a gear set as a crash and still returns the stats', async () => {
		const sim = makeBonusSim();
		const crashes: unknown[] = [];
		sim.crashEmitter.on(e => crashes.push(e));
		mocks.computeStats.mockResolvedValue({ errorResult: 'boom', raidStats: { parties: [{ players: [{ finalStats: hit(7).toProto() }] }] } } as any);

		const playerStats = await sim.getCharacterStatsForGear(makeGear('candidate'));

		expect(crashes).toEqual([new SimError('boom')]);
		expect(Stats.fromProto(playerStats.finalStats).getStat(Stat.StatHitRating)).toBe(7);
	});

	it('hands back the stats of the raid it is given, an error result included, and reports no crash', async () => {
		const sim = makeBonusSim();
		const crashes: unknown[] = [];
		sim.crashEmitter.on(e => crashes.push(e));
		const result = { errorResult: 'boom', raidStats: { parties: [{ players: [{ finalStats: hit(7).toProto() }] }] } };
		mocks.computeStats.mockResolvedValue(result as any);
		const raid = RaidProto.create({ parties: [{ players: [{ bonusStats: hit(15).toProto() }] }] });

		expect(await sim.computeRaidStats(raid)).toBe(result);
		const [request] = mocks.computeStats.mock.calls[0] as unknown as [{ raid: RaidProto }];
		expect(request.raid).toEqual(raid);
		expect(crashes).toEqual([]);
	});
});

describe('Sim.statSweep', () => {
	beforeEach(() => {
		mocks.statSweepAsync.mockReset();
		mocks.runConcurrentStatSweep.mockReset();
	});

	it('runs the request whole on one worker, on worker concurrency with two or more, and emits no result', async () => {
		const sim = makeSim();
		const emitted = vi.fn();
		sim.simResultEmitter.on(emitted);
		const result = StatSweepResult.create({ lanes: [{ dropped: true }] });
		mocks.statSweepAsync.mockResolvedValue(result);
		const request = StatSweepRequest.create({ baseRequest: makeRequest(2) });

		expect(await sim.statSweep(request, vi.fn())).toBe(result);
		expect(mocks.statSweepAsync.mock.calls[0][0]).toBe(request);
		expect(emitted).not.toHaveBeenCalled();

		mocks.runConcurrentStatSweep.mockResolvedValue(result);
		expect(await makeSim({ concurrent: true }).statSweep(request, vi.fn())).toBe(result);
		expect(mocks.runConcurrentStatSweep.mock.calls[0][0]).toBe(request);
	});

	it('is stopped by an abort of its own type and not by an abort of the plain sims, and comes back with the abort', async () => {
		const sim = makeSim();
		const aborted = ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted });
		mocks.statSweepAsync.mockImplementation(
			(_request, _onProgress, signals) =>
				new Promise(resolve => signals.abort.onTrigger(async () => resolve(StatSweepResult.create({ error: aborted })))),
		);
		const run = sim.statSweep(StatSweepRequest.create({ baseRequest: makeRequest(2) }), vi.fn());
		await vi.waitFor(() => expect(mocks.statSweepAsync).toHaveBeenCalled());

		await sim.signalManager.abortType(RequestTypes.IndividualSim | RequestTypes.BulkSim);
		let settled = false;
		void run.then(() => (settled = true));
		await Promise.resolve();
		expect(settled).toBe(false);

		await sim.signalManager.abortType(RequestTypes.StatSweep);
		expect((await run).error).toEqual(aborted);
	});
});

describe('Sim.makeRaidSimRequest seed', () => {
	const seedOf = (sim: Sim) => {
		vi.mocked(sim.makeRaidSimRequest).mockRestore();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create());
		vi.spyOn(sim.encounter, 'toProto').mockReturnValue({} as any);
		return sim.makeRaidSimRequest().simOptions!.randomSeed;
	};

	it('never draws 0, which the sim would replace with the clock', () => {
		const random = vi.spyOn(Math, 'random').mockReturnValue(0);
		try {
			expect(seedOf(makeSim())).toBeGreaterThan(0n);
		} finally {
			random.mockRestore();
		}
	});

	it('takes the fixed seed when one is set', () => {
		const sim = makeSim();
		sim.setFixedRngSeed(42);

		expect(seedOf(sim)).toBe(42n);
	});
});

describe('Sim.reforgeOptimize', () => {
	it('ships every row of each enchant the optimizer may pick, beside the equipped ones', async () => {
		const crusader = UIEnchant.create({ effectId: 1900, itemId: 1, name: 'Enchant Weapon - Crusader', type: ItemType.ItemTypeWeapon });
		const lesserImpact = UIEnchant.create({
			effectId: 1897,
			itemId: 2,
			name: 'Enchant 2H Weapon - Lesser Impact',
			type: ItemType.ItemTypeWeapon,
			enchantType: EnchantType.EnchantTypeTwoHand,
		});
		const superiorStriking = UIEnchant.create({ effectId: 1897, itemId: 3, name: 'Enchant Weapon - Superior Striking', type: ItemType.ItemTypeWeapon });
		Object.assign(mocks.db, {
			getItemEffectRandPropPoints: () => undefined,
			getEnchantsByEffectId: (effectId: number) => [crusader, lesserImpact, superiorStriking].filter(enchant => enchant.effectId === effectId),
		});
		mocks.reforgeOptimizeAsync.mockReset().mockResolvedValue(ReforgeOptimizeResult.create());
		const sim = makeSim();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{}] }] }));

		await sim.reforgeOptimize({
			gear: new Gear({ [ItemSlot.ItemSlotMainHand]: makeEquippedItem({ enchant: crusader }) }),
			preCapEPWeights: new Stats(),
			undershootCaps: new Stats(),
			settings: ReforgeSettings.create(),
			softCaps: [],
			enchantOptions: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotMainHand, effectIds: [1897] })],
			epChannels: [],
		});

		const [request] = mocks.reforgeOptimizeAsync.mock.calls[0];
		const shipped = request.raid.parties[0].players[0].database.enchants.map((enchant: { name: string }) => enchant.name).sort();
		expect(shipped).toEqual([crusader.name, lesserImpact.name, superiorStriking.name].sort());
	});

	it('ships the consumables the player uses beside the gear', async () => {
		const flask = Consumable.create({ id: 13512, name: 'Flask of Supreme Power' });
		Object.assign(mocks.db, {
			getItemEffectRandPropPoints: () => undefined,
			getEnchantsByEffectId: () => [],
			getConsumable: (id: number) => (id === flask.id ? flask : undefined),
		});
		mocks.reforgeOptimizeAsync.mockReset().mockResolvedValue(ReforgeOptimizeResult.create());
		const sim = makeSim();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{ consumables: { flaskId: flask.id } }] }] }));

		await sim.reforgeOptimize({
			gear: new Gear({}),
			preCapEPWeights: new Stats(),
			undershootCaps: new Stats(),
			settings: ReforgeSettings.create(),
			softCaps: [],
			enchantOptions: [],
			epChannels: [],
		});

		const [request] = mocks.reforgeOptimizeAsync.mock.calls[0];
		expect(request.raid.parties[0].players[0].database.consumables).toEqual([flask]);
	});

	it('sends the channel percents the spec shows, which decide the percents EP falls back on', async () => {
		Object.assign(mocks.db, { getItemEffectRandPropPoints: () => undefined, getEnchantsByEffectId: () => [] });
		mocks.reforgeOptimizeAsync.mockReset().mockResolvedValue(ReforgeOptimizeResult.create());
		const sim = makeSim();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{}] }] }));
		const epChannels = [PseudoStat.PseudoStatSpellCritPercent, PseudoStat.PseudoStatSpellHastePercent, PseudoStat.PseudoStatSpellHitPercent];

		await sim.reforgeOptimize({
			gear: new Gear({}),
			preCapEPWeights: new Stats(),
			undershootCaps: new Stats(),
			settings: ReforgeSettings.create(),
			softCaps: [],
			enchantOptions: [],
			epChannels,
		});

		const [request] = mocks.reforgeOptimizeAsync.mock.calls[0];
		expect(request.epChannels).toEqual(epChannels);
	});
});

describe('Sim.runBulkSim', () => {
	const equipmentWithBack = (back: ItemSpec) =>
		EquipmentSpec.create({
			items: Array.from({ length: ItemSlot.ItemSlotRanged + 1 }, (_, slot) => (slot === ItemSlot.ItemSlotBack ? back : ItemSpec.create())),
		});

	it('ships every item, suffix and enchant a candidate can carry, from the baseline and the settings alone', async () => {
		const cloakAgility = UIEnchant.create({ effectId: 849, itemId: 1, name: 'Enchant Cloak - Minor Agility', type: ItemType.ItemTypeBack });
		const cloakResistance = UIEnchant.create({ effectId: 1889, itemId: 2, name: 'Enchant Cloak - Superior Defense', type: ItemType.ItemTypeBack });
		const cloakDodge = UIEnchant.create({ effectId: 2622, itemId: 3, name: 'Enchant Cloak - Dodge', type: ItemType.ItemTypeBack });
		const baselineCloak = new EquippedItem({
			item: UIItem.create({ id: 20, type: ItemType.ItemTypeBack, scalingOptions: { 0: { ilvl: 60 } } }),
			enchant: cloakAgility,
			randomSuffix: ItemRandomSuffix.create({ id: 7 }),
		});
		const selectedCloak = new EquippedItem({
			item: UIItem.create({ id: 30, type: ItemType.ItemTypeBack, scalingOptions: { 0: { ilvl: 60 } } }),
			enchant: cloakDodge,
			randomSuffix: ItemRandomSuffix.create({ id: 8 }),
		});
		Object.assign(mocks.db, {
			lookupItemSpec: (spec: ItemSpec) => (spec.id === 30 ? selectedCloak : null),
			getItemEffectRandPropPoints: () => undefined,
			getEnchantsByEffectId: (effectId: number) => [cloakAgility, cloakResistance, cloakDodge].filter(enchant => enchant.effectId === effectId),
		});
		mocks.isWasm.mockResolvedValue(true);
		mocks.runConcurrentBulkSim.mockReset().mockResolvedValue(BulkSimResult.create());
		const sim = makeSim({ concurrent: true });
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([{ getGear: () => new Gear({ [ItemSlot.ItemSlotBack]: baselineCloak }) }] as any);
		const backSpecs = [
			ItemSpec.create({ id: 20, randomSuffix: 7, enchant: 849 }),
			ItemSpec.create({ id: 20, randomSuffix: 7, enchant: 1889 }),
			ItemSpec.create({ id: 30, randomSuffix: 8, enchant: 2622 }),
			ItemSpec.create({ id: 30, randomSuffix: 8, enchant: 1889 }),
		];
		mocks.bulkCandidates
			.mockReset()
			.mockResolvedValue(BulkCandidatesResult.create({ candidates: backSpecs.map((back, index) => ({ index, gear: equipmentWithBack(back) })) }));

		await sim.runBulkSim(
			() => {},
			BulkSettings.create({
				items: [ItemSpec.create({ id: 30, randomSuffix: 8, enchant: 2622 })],
				enchants: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [1889] })],
			}),
		);

		const [request] = mocks.runConcurrentBulkSim.mock.calls[0];
		const database = request.baseRequest.raid.parties[0].players[0].database;
		const shipped = {
			items: new Set(database.items.map((item: { id: number }) => item.id)),
			suffixes: new Set(database.randomSuffixes.map((suffix: { id: number }) => suffix.id)),
			enchants: new Set(database.enchants.map((enchant: { effectId: number }) => enchant.effectId)),
		};
		for (const back of backSpecs) {
			expect(shipped.items).toContain(back.id);
			expect(shipped.suffixes).toContain(back.randomSuffix);
			expect(shipped.enchants).toContain(back.enchant);
		}
	});

	const makeEmptyBulkSim = (profession = Profession.ProfessionUnknown, concurrent = false) => {
		Object.assign(mocks.db, { lookupItemSpec: () => null, getItemEffectRandPropPoints: () => undefined, getEnchantsByEffectId: () => [] });
		mocks.runConcurrentBulkSim.mockReset().mockResolvedValue(BulkSimResult.create());
		mocks.bulkSimAsync.mockReset().mockResolvedValue(BulkSimResult.create());
		mocks.bulkCandidates.mockReset();
		const sim = makeSim({ profession, concurrent });
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([{ getGear: () => new Gear({}) }] as any);
		return sim;
	};

	it('ranks on the workers with worker concurrency, and hands one wasm worker the whole run with the candidates without it', async () => {
		const candidates = BulkCandidatesResult.create({ candidates: [{ index: 0, gear: equipmentWithBack(ItemSpec.create({ id: 30 })) }] });
		mocks.isWasm.mockResolvedValue(true);

		const concurrent = makeEmptyBulkSim(undefined, true);
		mocks.bulkCandidates.mockResolvedValue(candidates);
		await concurrent.runBulkSim(() => {}, BulkSettings.create());
		expect(mocks.runConcurrentBulkSim).toHaveBeenCalledTimes(1);
		expect(mocks.bulkSimAsync).not.toHaveBeenCalled();

		const oneWorker = makeEmptyBulkSim();
		mocks.bulkCandidates.mockResolvedValue(candidates);
		await oneWorker.runBulkSim(() => {}, BulkSettings.create());
		expect(mocks.runConcurrentBulkSim).not.toHaveBeenCalled();
		expect(mocks.bulkSimAsync.mock.calls[0][0].candidates).toHaveLength(1);
	});

	it('sends the native sim no candidates, so it generates them itself', async () => {
		const sim = makeEmptyBulkSim();

		await sim.runBulkSim(() => {}, BulkSettings.create());

		expect(mocks.bulkCandidates).not.toHaveBeenCalled();
		expect(mocks.bulkSimAsync.mock.calls[0][0].candidates).toEqual([]);
		expect(mocks.bulkSimAsync.mock.calls[0][0].bulkSettings).toEqual(BulkSettings.create());
	});

	it('asks for the top results the overrides name, for the sim’s default without them, and for every result at 0', async () => {
		const sim = makeEmptyBulkSim();

		await sim.runBulkSim(() => {}, BulkSettings.create());
		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { topResults: 7 });
		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { topResults: 0 });

		expect(mocks.bulkSimAsync.mock.calls.map(call => [call[0].topResults, call[0].allResults])).toEqual([
			[0, false],
			[7, false],
			[0, true],
		]);
	});

	it('sends an override encounter whole and leaves the live encounter as it is', async () => {
		const sim = makeEmptyBulkSim();
		const live = sim.encounter.toProto();
		const override = EncounterProto.create({
			duration: 90,
			durationVariation: 10,
			executeProportion20: 0.5,
			targets: [Target.create(), Target.create()],
		});

		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { encounter: override });

		const sent = mocks.bulkSimAsync.mock.calls[0][0].baseRequest.encounter;
		expect(sent).toEqual(override);
		expect(sent).not.toBe(override);
		expect(sim.encounter.toProto()).toEqual(live);
	});

	it('sends override talents, their rotation and bonus stats on the request copy', async () => {
		const sim = makeEmptyBulkSim();
		const rotation = APLRotation.create({ type: APLRotationType.TypeAuto, priorityList: [APLListItem.create({ hide: true })] });
		const bonusStats = new Stats().withStat(Stat.StatAgility, 25).toProto();

		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { build: { talentsString: '05-3', rotation, bonusStats } });

		const sent = mocks.bulkSimAsync.mock.calls[0][0].baseRequest.raid.parties[0].players[0];
		expect(sent.talentsString).toBe('05-3');
		expect(sent.rotation).toEqual(rotation);
		expect(sent.rotation).not.toBe(rotation);
		expect(sent.bonusStats).toEqual(bonusStats);
		expect(sent.bonusStats).not.toBe(bonusStats);
	});

	it('sends a Simple build’s defensive threshold in place of the live one, and keeps the live one for another rotation', async () => {
		const sentThreshold = async (type: APLRotationType) => {
			const sim = makeEmptyBulkSim();
			const live = makeRequest(100);
			live.raid!.parties[0].players[0].cooldowns = Cooldowns.create({ hpPercentForDefensives: 0.6 });
			vi.spyOn(sim, 'makeRaidSimRequest').mockReturnValue(live);
			const simple = { specRotationJson: '{}', cooldowns: Cooldowns.create({ hpPercentForDefensives: 0.4 }) };
			const build = { talentsString: '05-3', rotation: APLRotation.create({ type, simple }), bonusStats: UnitStats.create() };
			await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { build });
			return mocks.bulkSimAsync.mock.calls[0][0].baseRequest.raid.parties[0].players[0].cooldowns.hpPercentForDefensives;
		};

		expect(await sentThreshold(APLRotationType.TypeSimple)).toBe(0.4);
		expect(await sentThreshold(APLRotationType.TypeAPL)).toBe(0.6);
	});

	it('draws the same content seed with and without a build override', async () => {
		const sim = makeEmptyBulkSim();

		await sim.runBulkSim(() => {}, BulkSettings.create());
		const plain = sim.getLastUsedRngSeed();
		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, {
			build: { talentsString: '05-3', rotation: APLRotation.create(), bonusStats: new Stats().withStat(Stat.StatAgility, 25).toProto() },
		});

		expect(sim.getLastUsedRngSeed()).toBe(plain);
	});

	// The request is built for real, so its seed is drawn as a run draws it.
	const makeSeededBulkSim = () => {
		const sim = makeEmptyBulkSim();
		vi.mocked(sim.makeRaidSimRequest).mockRestore();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{}] }] }));
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([{ getGear: () => new Gear({}), getPlayerSpec: () => undefined }] as any);
		return sim;
	};
	const recordedSeed = (sim: Sim) => {
		const { lastUsedRngSeed, lastUsedRngSeedVersion } = sim.store.getState().sim;
		return { lastUsedRngSeed, lastUsedRngSeedVersion };
	};

	const sentSeed = () => Number(mocks.bulkSimAsync.mock.calls[0][0].baseRequest.simOptions.randomSeed);

	it('records the seed a run sends after it asks the workers for candidates', async () => {
		mocks.isWasm.mockResolvedValue(true);
		const sim = makeSeededBulkSim();
		mocks.bulkCandidates.mockResolvedValue(BulkCandidatesResult.create());

		await sim.runBulkSim(() => {}, BulkSettings.create());

		expect(mocks.bulkCandidates).toHaveBeenCalled();
		expect(sim.getLastUsedRngSeed()).toBe(sentSeed());
	});

	it('records no seed for a request it builds or counts but does not run', async () => {
		const sim = makeSeededBulkSim();
		mocks.bulkCombinationCount.mockReset().mockResolvedValue({ combinations: 1 });
		const drops = BulkSettings.create({ singleChange: true, items: [ItemSpec.create({ id: 30 })] });
		await sim.runBulkSim(() => {}, drops, undefined, { rankToBaseline: true });
		const ran = recordedSeed(sim);
		expect(ran.lastUsedRngSeed).toBe(sentSeed());

		// What the Drops recount does after a run: its cache read builds the run's request, then it counts.
		sim.makeBulkSimRequest(drops, { rankToBaseline: true });
		await sim.getBulkCombinationCount(drops);

		expect(recordedSeed(sim)).toEqual(ran);
	});

	it('records the fixed seed a run sends', async () => {
		const sim = makeSeededBulkSim();
		sim.setFixedRngSeed(42);

		await sim.runBulkSim(() => {}, BulkSettings.create());

		expect(mocks.bulkSimAsync.mock.calls[0][0].baseRequest.simOptions.randomSeed).toBe(42n);
		expect(sim.getLastUsedRngSeed()).toBe(42);
	});

	it('runs an override target in Target ± with Simulate’s cap whatever Simulate’s mode, and Simulate’s precision without one', () => {
		const sim = makeEmptyBulkSim();
		vi.mocked(sim.makeRaidSimRequest).mockRestore();
		vi.spyOn(sim, 'getModifiedRaidProto').mockReturnValue(RaidProto.create({ parties: [{ players: [{}] }] }));
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([{ getGear: () => new Gear({}), getPlayerSpec: () => undefined }] as any);
		sim.setShowPowerTools(true);
		sim.setPrecisionMode('iterations');
		sim.setIterations(3000);
		sim.setPrecisionTarget(0.2);
		sim.setMaxIterationMultiplier(40);

		const sentOptions = (overrides: BulkSimOverrides) => sim.makeBulkSimRequest(BulkSettings.create(), overrides).baseRequest!.simOptions!;

		expect(sentOptions({ targetErrorPct: 0.35 })).toMatchObject({
			iterations: 0,
			precision: { targetErrorPct: 0.35, metric: PrecisionMetric.PrecisionMetricDps, maxIterationMultiplier: 40 },
		});
		expect(sentOptions({}).iterations).toBe(3000);
		expect(sentOptions({}).precision).toBeUndefined();
		sim.setPrecisionMode('target');
		expect(sentOptions({}).precision).toMatchObject({ targetErrorPct: 0.2, maxIterationMultiplier: 40 });
	});

	const cloakGear = (id: number, enchant?: UIEnchant) =>
		new Gear({
			[ItemSlot.ItemSlotBack]: new EquippedItem({
				item: UIItem.create({ id, type: ItemType.ItemTypeBack, scalingOptions: { 0: { ilvl: 60 } } }),
				enchant,
			}),
		});

	it('sends explicit candidates as they are on both paths, without asking the workers for candidates', async () => {
		const cloak = cloakGear(30);
		mocks.isWasm.mockResolvedValue(true);
		const wasmSim = makeEmptyBulkSim(undefined, true);

		await wasmSim.runBulkSim(() => {}, BulkSettings.create(), undefined, { candidates: [cloak] });

		expect(mocks.bulkCandidates).not.toHaveBeenCalled();
		expect(mocks.runConcurrentBulkSim.mock.calls[0][0].candidates).toEqual([{ index: 0, gear: cloak.asSpec() }]);

		mocks.isWasm.mockResolvedValue(false);
		const nativeSim = makeEmptyBulkSim();

		await nativeSim.runBulkSim(() => {}, BulkSettings.create(), undefined, { candidates: [cloak] });

		expect(mocks.bulkSimAsync.mock.calls[0][0].candidates).toEqual([{ index: 0, gear: cloak.asSpec() }]);
		expect(mocks.bulkSimAsync.mock.calls[0][0].bulkSettings).toBeUndefined();
	});

	it('drops an explicit candidate that repeats the baseline', async () => {
		const sim = makeEmptyBulkSim();
		const cloak = cloakGear(30);

		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { candidates: [new Gear({}), cloak] });

		expect(mocks.bulkSimAsync.mock.calls[0][0].candidates).toEqual([{ index: 0, gear: cloak.asSpec() }]);
	});

	it('sends the native sim no bulk settings when every explicit candidate repeats the baseline, so it generates none', async () => {
		const sim = makeEmptyBulkSim();

		await sim.runBulkSim(() => {}, BulkSettings.create({ items: [ItemSpec.create({ id: 30 })] }), undefined, { candidates: [new Gear({})] });

		const request = mocks.bulkSimAsync.mock.calls[0][0];
		expect(request.candidates).toEqual([]);
		expect(request.bulkSettings).toBeUndefined();
	});

	it('strips the ring enchants of an explicit candidate without Enchanting, as it does the baseline’s', async () => {
		const ringEnchant = UIEnchant.create({ effectId: 2930, itemId: 4, name: 'Enchant Ring - Striking', type: ItemType.ItemTypeFinger });
		const ringed = new Gear({
			[ItemSlot.ItemSlotFinger1]: new EquippedItem({
				item: UIItem.create({ id: 40, type: ItemType.ItemTypeFinger, scalingOptions: { 0: { ilvl: 60 } } }),
				enchant: ringEnchant,
			}),
		});
		const sentRingEnchant = async (profession: Profession) => {
			const sim = makeEmptyBulkSim(profession);
			await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { candidates: [ringed] });
			return mocks.bulkSimAsync.mock.calls[0][0].candidates[0].gear.items[ItemSlot.ItemSlotFinger1].enchant;
		};

		expect(await sentRingEnchant(Profession.ProfessionUnknown)).toBeFalsy();
		expect(await sentRingEnchant(Profession.Enchanting)).toBe(2930);
	});

	it('ships every item and enchant the explicit candidates wear', async () => {
		const sim = makeEmptyBulkSim();
		const cloakDodge = UIEnchant.create({ effectId: 2622, itemId: 3, name: 'Enchant Cloak - Dodge', type: ItemType.ItemTypeBack });
		const cloakResistance = UIEnchant.create({ effectId: 1889, itemId: 2, name: 'Enchant Cloak - Superior Defense', type: ItemType.ItemTypeBack });
		Object.assign(mocks.db, {
			getEnchantsByEffectId: (effectId: number) => [cloakDodge, cloakResistance].filter(enchant => enchant.effectId === effectId),
		});

		await sim.runBulkSim(
			() => {},
			BulkSettings.create({ enchants: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [1889] })] }),
			undefined,
			{ candidates: [cloakGear(30, cloakDodge)] },
		);

		const database = mocks.bulkSimAsync.mock.calls[0][0].baseRequest.raid.parties[0].players[0].database;
		expect(database.items.map((item: { id: number }) => item.id)).toContain(30);
		expect(database.enchants.map((enchant: { effectId: number }) => enchant.effectId)).toEqual(expect.arrayContaining([2622, 1889]));
	});

	it('keeps the Gear-mode seed without candidates and draws another for another candidate list', async () => {
		const sim = makeEmptyBulkSim();
		const seedWith = async (overrides: BulkSimOverrides = {}) => {
			await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, overrides);
			return sim.getLastUsedRngSeed();
		};
		const gearModeHash = hashString(
			hashString(EquipmentSpec.toJsonString(new Gear({}).asSpec())) + hashString(BulkSettings.toJsonString(BulkSettings.create())),
		);

		const plain = await seedWith();
		const withCloakA = await seedWith({ candidates: [cloakGear(30)] });

		expect(plain).toBe(Number(BigInt('0x' + gearModeHash.slice(0, 8))));
		expect(withCloakA).not.toBe(plain);
		expect(await seedWith({ candidates: [cloakGear(31)] })).not.toBe(withCloakA);
		expect(await seedWith({ candidates: [cloakGear(30)] })).toBe(withCloakA);
	});

	it('draws one Drops seed whatever the selected items, the baseline alone on an empty candidate list included, and another for other settings', async () => {
		const sim = makeEmptyBulkSim();
		const drops = (ids: number[], enchants: BulkEnchantSlotOptions[] = []) =>
			BulkSettings.create({ singleChange: true, items: ids.map(id => ItemSpec.create({ id })), enchants });
		const seedWith = async (settings: BulkSettings, overrides: BulkSimOverrides = {}) => {
			await sim.runBulkSim(() => {}, settings, undefined, overrides);
			return mocks.bulkSimAsync.mock.calls.at(-1)![0].baseRequest.simOptions.randomSeed;
		};
		const dropsHash = hashString(hashString(EquipmentSpec.toJsonString(new Gear({}).asSpec())) + hashString(BulkSettings.toJsonString(drops([]))));

		const one = await seedWith(drops([30]));

		expect(one).toBe(BigInt(Number(BigInt('0x' + dropsHash.slice(0, 8)))));
		expect(sim.getLastUsedRngSeed()).toBe(Number(one));
		expect(await seedWith(drops([30, 31]))).toBe(one);
		expect(await seedWith(drops([]), { candidates: [] })).toBe(one);
		expect(await seedWith(drops([30], [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [1889] })]))).not.toBe(one);
		expect(await seedWith(BulkSettings.create({ items: [ItemSpec.create({ id: 30 })] }))).not.toBe(await seedWith(BulkSettings.create()));
	});

	it('runs Drops on the fixed seed when one is set', async () => {
		const sim = makeEmptyBulkSim();
		vi.spyOn(sim, 'getFixedRngSeed').mockReturnValue(42);
		vi.spyOn(sim, 'makeRaidSimRequest').mockImplementation(() =>
			RaidSimRequest.create({ ...makeRequest(100), simOptions: { iterations: 100, randomSeed: 42n } }),
		);

		await sim.runBulkSim(() => {}, BulkSettings.create({ singleChange: true, items: [ItemSpec.create({ id: 30 })] }));

		expect(mocks.bulkSimAsync.mock.calls[0][0].baseRequest.simOptions.randomSeed).toBe(42n);
	});

	it('builds the request it runs, with the seed it runs on and without the bulk gear database', async () => {
		const sim = makeEmptyBulkSim();
		const settings = BulkSettings.create({ singleChange: true, items: [ItemSpec.create({ id: 30 })] });

		const built = sim.makeBulkSimRequest(settings, { topResults: 0, rankToBaseline: true });
		await sim.runBulkSim(() => {}, settings, undefined, { topResults: 0, rankToBaseline: true });

		const sent = mocks.bulkSimAsync.mock.calls[0][0];
		expect(sent.rankToBaseline).toBe(true);
		expect(built.baseRequest!.simOptions!.randomSeed).toBe(sent.baseRequest.simOptions.randomSeed);
		expect({ ...built, baseRequest: undefined }).toEqual({ ...sent, baseRequest: undefined });
		expect(built.baseRequest!.raid!.parties[0].players[0].database).toBeUndefined();
		expect(sent.baseRequest.raid.parties[0].players[0].database).toBeDefined();
	});

	it('sends a DPS ranking as the bytes of a request with no ranking metric, and another metric as the last field on the same seed', () => {
		const sim = makeSeededBulkSim();
		const settings = BulkSettings.create({ singleChange: true, items: [ItemSpec.create({ id: 30 })] });
		const built = (overrides: BulkSimOverrides) => {
			const request = sim.makeBulkSimRequest(settings, { rankToBaseline: true, ...overrides });
			request.requestId = '';
			request.baseRequest!.requestId = '';
			return request;
		};
		const plain = built({});
		const dps = built({ rankingMetric: PrecisionMetric.PrecisionMetricDps });
		const tmi = built({ rankingMetric: PrecisionMetric.PrecisionMetricTmi });

		expect(BulkSimRequest.toBinary(dps)).toEqual(BulkSimRequest.toBinary(plain));
		expect(BulkSimRequest.toJsonString(dps)).not.toContain('rankingMetric');
		// Field 10 as a varint: its tag 10 << 3 = 0x50, then the enum's 4.
		expect(BulkSimRequest.toBinary(tmi)).toEqual(new Uint8Array([...BulkSimRequest.toBinary(dps), 0x50, PrecisionMetric.PrecisionMetricTmi]));
		expect(tmi.baseRequest!.simOptions!.randomSeed).toBe(dps.baseRequest!.simOptions!.randomSeed);
	});

	const armsGear = (enchant?: UIEnchant) => cloakGear(50, enchant);

	const makeLiveGearBulkSim = (liveGear: Gear, profession = Profession.ProfessionUnknown, concurrent = false) => {
		const sim = makeEmptyBulkSim(profession, concurrent);
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([{ getGear: () => liveGear }] as any);
		return sim;
	};

	it('sims the given baseline gear in place of the live gear on both paths', async () => {
		const liveGear = cloakGear(20);
		const arms = armsGear();
		const cloak = cloakGear(30);

		mocks.isWasm.mockResolvedValue(true);
		await makeLiveGearBulkSim(liveGear, undefined, true).runBulkSim(() => {}, BulkSettings.create(), undefined, {
			baselineGear: arms,
			candidates: [cloak, liveGear],
		});

		const wasmRequest = mocks.runConcurrentBulkSim.mock.calls[0][0];
		expect(wasmRequest.baseRequest.raid.parties[0].players[0].equipment).toEqual(arms.asSpec());
		expect(wasmRequest.candidates).toEqual([
			{ index: 0, gear: cloak.asSpec() },
			{ index: 1, gear: liveGear.asSpec() },
		]);

		mocks.isWasm.mockResolvedValue(false);
		await makeLiveGearBulkSim(liveGear).runBulkSim(() => {}, BulkSettings.create(), undefined, {
			baselineGear: arms,
			candidates: [cloak, liveGear],
		});

		const nativeRequest = mocks.bulkSimAsync.mock.calls[0][0];
		expect(nativeRequest.baseRequest.raid.parties[0].players[0].equipment).toEqual(arms.asSpec());
		expect(nativeRequest.candidates).toEqual([
			{ index: 0, gear: cloak.asSpec() },
			{ index: 1, gear: liveGear.asSpec() },
		]);
	});

	it('drops an explicit candidate that repeats the given baseline', async () => {
		const cloak = cloakGear(30);

		await makeLiveGearBulkSim(cloakGear(20)).runBulkSim(() => {}, BulkSettings.create(), undefined, {
			baselineGear: armsGear(),
			candidates: [armsGear(), cloak],
		});

		expect(mocks.bulkSimAsync.mock.calls[0][0].candidates).toEqual([{ index: 0, gear: cloak.asSpec() }]);
	});

	it('ships every item and enchant the given baseline wears', async () => {
		const cloakDodge = UIEnchant.create({ effectId: 2622, itemId: 3, name: 'Enchant Cloak - Dodge', type: ItemType.ItemTypeBack });
		const sim = makeLiveGearBulkSim(new Gear({}));
		Object.assign(mocks.db, {
			getEnchantsByEffectId: (effectId: number) => (effectId === cloakDodge.effectId ? [cloakDodge] : []),
		});

		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { baselineGear: armsGear(cloakDodge) });

		const database = mocks.bulkSimAsync.mock.calls[0][0].baseRequest.raid.parties[0].players[0].database;
		expect(database.items.map((item: { id: number }) => item.id)).toContain(50);
		expect(database.enchants.map((enchant: { effectId: number }) => enchant.effectId)).toContain(2622);
	});

	it('strips the given baseline’s ring enchants without Enchanting, as it does the live gear’s', async () => {
		const ringEnchant = UIEnchant.create({ effectId: 2930, itemId: 4, name: 'Enchant Ring - Striking', type: ItemType.ItemTypeFinger });
		const ringed = new Gear({
			[ItemSlot.ItemSlotFinger1]: new EquippedItem({
				item: UIItem.create({ id: 40, type: ItemType.ItemTypeFinger, scalingOptions: { 0: { ilvl: 60 } } }),
				enchant: ringEnchant,
			}),
		});
		const sentRingEnchant = async (profession: Profession) => {
			const sim = makeLiveGearBulkSim(new Gear({}), profession);
			await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { baselineGear: ringed });
			return mocks.bulkSimAsync.mock.calls[0][0].baseRequest.raid.parties[0].players[0].equipment.items[ItemSlot.ItemSlotFinger1].enchant;
		};

		expect(await sentRingEnchant(Profession.ProfessionUnknown)).toBeFalsy();
		expect(await sentRingEnchant(Profession.Enchanting)).toBe(2930);
	});

	it('draws the live-gear seed when the given baseline is the live gear, and another seed for other gear', async () => {
		const liveGear = cloakGear(20);
		const sim = makeLiveGearBulkSim(liveGear);
		const candidates = [cloakGear(30)];
		const seedWith = async (overrides: BulkSimOverrides) => {
			await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, overrides);
			return sim.getLastUsedRngSeed();
		};

		const live = await seedWith({ candidates });

		expect(await seedWith({ candidates, baselineGear: liveGear })).toBe(live);
		expect(await seedWith({ candidates, baselineGear: armsGear() })).not.toBe(live);
	});

	it('leaves the player’s gear as it is', async () => {
		const liveGear = cloakGear(20);
		const player = { getGear: vi.fn(() => liveGear) };
		const sim = makeEmptyBulkSim();
		vi.spyOn(sim.raid, 'getActivePlayers').mockReturnValue([player] as any);

		await sim.runBulkSim(() => {}, BulkSettings.create(), undefined, { baselineGear: armsGear() });

		expect(liveGear.asSpec()).toEqual(cloakGear(20).asSpec());
	});

	it('drops the WASM candidates that repeat the baseline or one another', async () => {
		mocks.isWasm.mockResolvedValue(true);
		const sim = makeEmptyBulkSim(undefined, true);
		const cloak = equipmentWithBack(ItemSpec.create({ id: 30 }));
		mocks.bulkCandidates.mockResolvedValue(
			BulkCandidatesResult.create({
				candidates: [new Gear({}).asSpec(), cloak, cloak].map((gear, index) => ({ index, gear })),
			}),
		);

		await sim.runBulkSim(() => {}, BulkSettings.create());

		expect(mocks.runConcurrentBulkSim.mock.calls[0][0].candidates).toEqual([{ index: 0, gear: cloak }]);
	});
});

describe('Sim.fromProto', () => {
	it('reads a saved phase past Unknown as Unknown', () => {
		const sim = new Sim({ env: makeEnv() });
		sim.fromProto(SimSettings.create({ phase: ContentPhase.ContentPhaseUnknown + 3 }));
		expect(sim.getPhase()).toBe(ContentPhase.ContentPhaseUnknown);
	});
});

describe('Sim.getMinConsumableLvl', () => {
	it('takes the default for a type the filters leave unset, and the filters where they set one, 0 included', () => {
		const sim = new Sim({ env: makeEnv() });
		expect(sim.getMinConsumableLvl(ConsumableType.ConsumableTypePotion)).toBe(Sim.DEFAULT_MIN_CONSUMABLE_LVL[ConsumableType.ConsumableTypePotion]);
		expect(sim.getMinConsumableLvl(ConsumableType.ConsumableTypeFood)).toBe(0);

		const filters = sim.getFilters();
		filters.minConsumableLvl[ConsumableType.ConsumableTypePotion] = 0;
		filters.minConsumableLvl[ConsumableType.ConsumableTypeFood] = 45;
		sim.setFilters(filters);
		expect(sim.getMinConsumableLvl(ConsumableType.ConsumableTypePotion)).toBe(0);
		expect(sim.getMinConsumableLvl(ConsumableType.ConsumableTypeFood)).toBe(45);
	});
});
