import { PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import { ArmorType } from '@generated/proto/common';
import { BulkBuildBundle, BulkBuildBundles, BulkGearSetRef, BulkRankingMetrics, BulkSettingsRef, BulkTopResults, DatabaseFilters } from '@generated/proto/ui';
import { memoryEnv } from '@testing/sim/memory_env';
import { describe, expect, it } from 'vitest';

import type { Player } from '../player/player';
import { PlayerSpecs } from '../player/specs';
import { createSimStore } from '../state/sim_store';
import { specStorageKey } from '../state/storage_keys';
import { BULK_SIM_DEFAULT_TOP_RESULTS } from '../wasm/bulk_sim/constants_auto_gen';
import {
	type BulkDropsStored,
	convertStoredBulkBundles,
	loadStoredBulkBundles,
	loadStoredBulkDropsSettings,
	loadStoredBulkMode,
	loadStoredBulkRankingMetrics,
	loadStoredBulkTopResults,
	patchBulkState,
	seedBulkSettings,
	storeBulkDropsSettings,
	storeBulkMode,
	storeBulkRankingMetrics,
	storeBulkTopResults,
} from './bulk_settings';

const playerOn = () => ({ sim: { env: memoryEnv() }, getPlayerSpec: () => PlayerSpecs.DpsWarrior }) as unknown as Player<any>;

describe('loadStoredBulkTopResults', () => {
	it('loads a stored negative top results as its mode’s default', () => {
		const player = playerOn();

		storeBulkTopResults(player, BulkTopResults.create({ gear: -3, builds: -1 }));

		expect(loadStoredBulkTopResults(player)).toEqual(BulkTopResults.create({ gear: BULK_SIM_DEFAULT_TOP_RESULTS, builds: 0 }));
	});
});

const setRaw = (player: Player<any>, key: string, value: string) => player.sim.env.storage.setItem(specStorageKey(PlayerSpecs.DpsWarrior, key), value);

describe('loadStoredBulkRankingMetrics', () => {
	it('round-trips the Gear and Builds metrics, the Score’s mix and its single sim switch, and loads nothing stored or a blob that does not parse as null', () => {
		const player = playerOn();
		Object.assign(player.sim, { store: createSimStore() });
		seedBulkSettings(player);
		expect(loadStoredBulkRankingMetrics(player)).toBeNull();

		const scoreWeights = ScoreWeights.create({ tps: 3, tmi: 1 });
		const scoreSlider = ScoreWeights.create({ dps: 30, chanceOfDeath: 70 });
		patchBulkState(player, {
			gearMetric: PrecisionMetric.PrecisionMetricTps,
			buildsMetric: PrecisionMetric.PrecisionMetricTmi,
			scoreWeights,
			scoreSlider,
			scoreCustom: true,
			singleScore: true,
		});
		storeBulkRankingMetrics(player);
		expect(loadStoredBulkRankingMetrics(player)).toEqual(
			BulkRankingMetrics.create({
				gear: PrecisionMetric.PrecisionMetricTps,
				builds: PrecisionMetric.PrecisionMetricTmi,
				scoreWeights,
				scoreSlider,
				scoreCustom: true,
				singleScore: true,
			}),
		);

		setRaw(player, 'bulk-ranking-metrics.v1', '{');
		expect(loadStoredBulkRankingMetrics(player)).toBeNull();
	});
});

describe('convertStoredBulkBundles', () => {
	const ref = BulkSettingsRef.create({ name: 'Raid night' });
	const bundle = { gearSet: BulkGearSetRef.create({ name: 'P1' }), checked: true, name: 'Main' };
	const seed = (player: Player<any>, value: BulkBuildBundles) => setRaw(player, 'bulk-build-bundles.v1', BulkBuildBundles.toJsonString(value));

	it('gives the whole-settings pick to the groups that hold it and keeps the order, the other parts and the Current tick', () => {
		const player = playerOn();
		seed(
			player,
			BulkBuildBundles.create({
				bundles: [{ ...bundle, settings: ref }, bundle, { ...bundle, settings: BulkSettingsRef.create() }],
				currentUnchecked: true,
			}),
		);

		expect(convertStoredBulkBundles(player, group => group !== 'character')).toBe(true);

		expect(loadStoredBulkBundles(player)).toEqual(
			BulkBuildBundles.create({
				bundles: [{ ...bundle, consumables: ref, buffs: ref }, bundle, bundle].map(value => BulkBuildBundle.create(value)),
				currentUnchecked: true,
			}),
		);
	});

	it('gives a pick no group holds to Character', () => {
		const player = playerOn();
		seed(player, BulkBuildBundles.create({ bundles: [{ ...bundle, settings: ref }] }));

		convertStoredBulkBundles(player, () => false);

		expect(loadStoredBulkBundles(player)?.bundles).toEqual([BulkBuildBundle.create({ ...bundle, character: ref })]);
	});

	it('writes nothing when no bundles are stored or the blob does not parse', () => {
		const player = playerOn();
		expect(convertStoredBulkBundles(player, () => true)).toBe(true);

		setRaw(player, 'bulk-build-bundles.v1', '{');
		expect(convertStoredBulkBundles(player, () => true)).toBe(true);

		expect(loadStoredBulkBundles(player)).toBeNull();
	});

	it('answers false when storage refuses the write', () => {
		const player = playerOn();
		seed(player, BulkBuildBundles.create({ bundles: [bundle] }));
		player.sim.env.storage.setItem = () => {
			throw new DOMException('full', 'QuotaExceededError');
		};

		expect(convertStoredBulkBundles(player, () => true)).toBe(false);
	});
});

describe('Drops storage', () => {
	it('loads a stored Drops mode and drops an unknown one', () => {
		const player = playerOn();
		storeBulkMode(player, 'drops');
		expect(loadStoredBulkMode(player)).toBe('drops');

		setRaw(player, 'bulk-mode.v1', 'raid');

		expect(loadStoredBulkMode(player)).toBeNull();
	});

	it('round-trips every Drops setting under one key per spec', () => {
		const player = playerOn();
		expect(loadStoredBulkDropsSettings(player)).toBeNull();
		const drops: BulkDropsStored = {
			dropsSources: ['drop:1584:9019', 'quest:other'],
			dropsExcluded: [3, 17],
			dropsView: 'items',
			dropsOrder: 'zone',
			dropsItemOrder: 'slot',
			dropsHideDowngrades: true,
			dropsFilters: DatabaseFilters.create({ armorTypes: [ArmorType.ArmorTypePlate], minIlvl: 58, oneHandedWeapons: true }),
			dropsCombinedGain: true,
			dropsTarget: 0.25,
			dropsMetric: PrecisionMetric.PrecisionMetricTmi,
		};

		storeBulkDropsSettings(player, drops);

		expect(loadStoredBulkDropsSettings(player)).toEqual(drops);
		expect(player.sim.env.storage.getItem(specStorageKey(PlayerSpecs.DpsWarrior, 'bulk-drops.v1'))).not.toBeNull();
	});

	it('loads a Drops blob that does not parse, or holds a value of the wrong type, as nothing stored', () => {
		const player = playerOn();
		for (const blob of ['{', '', '{"sources":[1]}', '{"excluded":["a"]}', '{"excluded":[1.5]}', '{"target":"far"}']) {
			setRaw(player, 'bulk-drops.v1', blob);
			expect(loadStoredBulkDropsSettings(player), blob).toBeNull();
		}
	});

	it('leaves out an empty or unknown view or order and a target of 0 or below, and loads unset filters as unset', () => {
		const player = playerOn();
		const kept = {
			dropsSources: [],
			dropsExcluded: [],
			dropsHideDowngrades: false,
			dropsFilters: null,
			dropsCombinedGain: false,
			dropsMetric: PrecisionMetric.PrecisionMetricDps,
		};
		setRaw(player, 'bulk-drops.v1', '{}');
		expect(loadStoredBulkDropsSettings(player)).toEqual(kept);

		for (const target of [0, -0.2]) {
			setRaw(player, 'bulk-drops.v1', JSON.stringify({ view: 'cards', order: 'boss', itemOrder: 'zone', target }));
			expect(loadStoredBulkDropsSettings(player), String(target)).toEqual(kept);
		}
	});

	it('loads filters stored empty as set, apart from unset ones', () => {
		const player = playerOn();
		storeBulkDropsSettings(player, {
			dropsSources: [],
			dropsExcluded: [],
			dropsView: 'sources',
			dropsOrder: 'recommended',
			dropsItemOrder: 'gain',
			dropsHideDowngrades: false,
			dropsFilters: DatabaseFilters.create(),
			dropsCombinedGain: false,
			dropsTarget: 0.5,
			dropsMetric: PrecisionMetric.PrecisionMetricDps,
		});

		expect(loadStoredBulkDropsSettings(player)?.dropsFilters).toEqual(DatabaseFilters.create());
	});
});
