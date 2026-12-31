import { saveEnchantPreset, setEnchantPresetChecked } from '@features/enchant-presets/model/enchant_presets';
import { savedGroupStorageKey } from '@features/settings/model/settings_groups';
import {
	BulkEnchantSlotOptions,
	BulkMetricResult,
	BulkRankingStep,
	BulkSettings,
	BulkSimRequest,
	PrecisionMetric,
	ProgressMetrics,
	RaidSimRequest,
} from '@generated/proto/api';
import { APLListItem, APLRotation, APLRotation_Type as APLRotationType } from '@generated/proto/apl';
import {
	Encounter,
	EncounterPlan,
	type EquipmentSpec,
	Faction,
	HealingModel,
	ItemRandomSuffix,
	ItemSlot,
	ItemSpec,
	ItemType,
	PlanDowntime,
	Profession,
	Race,
	Stat,
	Target,
} from '@generated/proto/common';
import {
	BulkBuildBundle,
	BulkEnchantPreset,
	BulkEncounterRef,
	BulkGearSetRef,
	BulkRankingMetrics,
	BulkRotationRef,
	BulkSettingsRef,
	BulkTalentRef,
	ContentPhase,
	DatabaseFilters,
	SavedEncounter,
	SavedGearSet,
	SavedRotation,
	SavedSettings,
	SavedTalents,
	UIEnchant,
	UIItem,
	UIItem_FactionRestriction,
	UIItemSource,
} from '@generated/proto/ui';
import type { BulkEncounterResults, BulkSimOverrides } from '@sim/bulk/types';
import { PlayerSpecs } from '@sim/player/specs';
import { Gear } from '@sim/proto/gear';
import { getGearIdentityKey } from '@sim/proto/items';
import { Stats } from '@sim/proto/stats';
import { raceToFaction } from '@sim/proto/utils';
import { bulkState, loadStoredBulkDropsSettings, loadStoredBulkRankingMetrics, patchBulkState, storeBulkRankingMetrics } from '@sim/settings/bulk_settings';
import type { IndividualSimHost } from '@sim/sim_host';
import { type BulkMode, patchKeyed, patchSlice, PLAYER_FIELDS, seedKeyed, type SimStore, zeroVersions } from '@sim/state/sim_store';
import { MY_ENCOUNTERS_STORAGE_KEY } from '@sim/state/storage_keys';
import { ROUND_DEFAULT_TARGET_ERROR_PCT, ROUND_Z95 } from '@sim/wasm/rounds_constants_auto_gen';
import { RELEASE, withRelease } from '@testing/build_info';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { dropSource } from '@testing/storybook/fixtures/bulk-drops';
import { makeEquippedItem } from '@testing/storybook/fixtures/gear';
import { makeUIEnchant, makeUIItem } from '@testing/storybook/fixtures/protos';
import { toastManager } from '@ui-kit/Toast';
import { afterEach, beforeEach, describe, expect, it, type MockInstance, vi } from 'vitest';

import { trackSimOutcome } from '../../../../tracking/utils';
import { dropsRequest } from '../drops/request';
import { setDropsCombinedGain, setDropsFilters, setDropsMetric, setDropsSources, setDropsTarget } from '../drops/settings';
import { initBulk } from '../init';
import { setBulkMode } from '../mode';
import { compareMatrix } from '../results/compare';
import { canRunDropsBatch } from '../selectors';
import { runCoreBulkSim } from './core_sim';
import { rankingMetricOf, setRankingMetric } from './metric';
import { bulkProgress, cancelBulkBatch, refreshBulkCombinations, runBulkBatch } from './run';
import { setBulkTopResults } from './top_results';

// i18n is not mocked: the test loader has no resources, so every label reads as its key.
vi.mock('./core_sim', () => ({ runCoreBulkSim: vi.fn() }));
// The test DOM has no IndexedDB. The Drops cache's key and switch stay real.
const cachedRows = vi.hoisted(() => new Map<string, unknown>());
vi.mock('@sim/cache/drops_cache', async importOriginal => ({
	...(await importOriginal<object>()),
	readDropsCache: async (keys: readonly string[]) => new Map(keys.flatMap(key => (cachedRows.has(key) ? [[key, cachedRows.get(key)]] : []))),
	writeDropsCache: async (entries: ReadonlyArray<{ key: string; rows: unknown }>) => {
		for (const { key, rows } of entries) cachedRows.set(key, rows);
	},
}));
vi.mock('../../../../tracking/utils', () => ({ trackEvent: () => {}, trackSimOutcome: vi.fn() }));
// The stub host has none of the getters the live settings are read from, so they read as the defaults.
vi.mock('@features/settings/model/saved_settings', async importOriginal => {
	const { SavedSettings: Settings } = await import('@generated/proto/ui');
	return { ...(await importOriginal<object>()), readSavedSettings: () => Settings.create() };
});

const AGILITY = 10;
const DPS = PrecisionMetric.PrecisionMetricDps;

describe('bulk requests', () => {
	it('carry the enchant pool', async () => {
		const player = makeBulkPlayer({
			getGear: () => ({ getEquippedItem: () => null }),
			getEnchants: (slot: ItemSlot) => (slot === ItemSlot.ItemSlotBack ? [UIEnchant.create({ effectId: AGILITY })] : []),
		});
		patchBulkState(player, { mode: 'gear' });
		saveEnchantPreset(player, { name: 'Undead', slots: [{ slot: ItemSlot.ItemSlotBack, effectIds: [AGILITY] }] });
		setEnchantPresetChecked(player, 'Undead', true);
		const getBulkCombinationCount = vi.fn(async (_settings: BulkSettings) => ({ combinations: 2 }));

		await refreshBulkCombinations({
			player,
			sim: { getBulkCombinationCount, getShowPowerTools: () => false },
			handleCrash: (e: unknown) => Promise.reject(e),
		} as unknown as IndividualSimHost<any>);

		expect(getBulkCombinationCount.mock.calls[0][0].enchants).toEqual([
			BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [AGILITY] }),
		]);
	});

	it('keep a selection with no combination as its reason beside the count, not a crash, and clear it once it gives some', async () => {
		const player = makeBulkPlayer({ getGear: () => ({ getEquippedItem: () => null }) });
		patchBulkState(player, { mode: 'gear' });
		const reason = 'selected bulk item 12345 is missing from the database';
		const getBulkCombinationCount = vi.fn(async () => ({ combinations: 0, error: { type: 0, message: reason } }));
		const handleCrash = vi.fn();
		const host = { player, sim: { getBulkCombinationCount, getShowPowerTools: () => false }, handleCrash } as unknown as IndividualSimHost<any>;

		await refreshBulkCombinations(host);
		expect(handleCrash).not.toHaveBeenCalled();
		expect(bulkState(player)).toMatchObject({ combinations: 0, combinationsError: reason, combinationsPending: false });

		getBulkCombinationCount.mockResolvedValue({ combinations: 4, error: undefined } as never);
		await refreshBulkCombinations(host);
		expect(bulkState(player)).toMatchObject({ combinations: 4, combinationsError: null });
	});

	it('keep the later count when two overlapping counts come back out of order', async () => {
		const player = makeBulkPlayer({ getGear: () => ({ getEquippedItem: () => null }) });
		patchBulkState(player, { mode: 'gear' });
		const replies: Array<(reply: { combinations: number }) => void> = [];
		const getBulkCombinationCount = vi.fn(() => new Promise(resolve => replies.push(resolve)));
		const host = { player, sim: { getBulkCombinationCount, getShowPowerTools: () => false }, handleCrash: vi.fn() } as unknown as IndividualSimHost<any>;

		const earlier = refreshBulkCombinations(host);
		const later = refreshBulkCombinations(host);
		replies[1]({ combinations: 7 });
		await later;
		replies[0]({ combinations: 3 });
		await earlier;

		expect(bulkState(player)).toMatchObject({ combinations: 7, combinationsPending: false });
	});
});

const CORE_RESULT = { referenceDpsMetrics: { avg: 1000, stdev: 1 }, topGearResults: [], iterations: 100, metrics: {} };
const dropsRow = (id: number, avg: number) => ({
	gear: new Gear({ [ItemSlot.ItemSlotChest]: makeEquippedItem({ item: { id, type: ItemType.ItemTypeChest, unique: false } }) }),
	dpsMetrics: { avg, stdev: 1 },
	pairedErrorToBaseline: 1,
	pairedDiffToBaseline: avg - 1000,
});
// Seven rows, five of them above the current gear.
const DROPS_CORE_RESULT = {
	...CORE_RESULT,
	topGearResults: [
		dropsRow(201, 1100),
		dropsRow(202, 1050),
		dropsRow(203, 1020),
		dropsRow(204, 1010),
		dropsRow(205, 1005),
		dropsRow(206, 990),
		dropsRow(207, 980),
	],
};
const SAVED_KEY = 'saved-encounters';
const SAVED_TALENTS_KEY = 'saved-talents';
const SAVED_GEAR_KEY = 'saved-gear';
const SAVED_ROTATIONS_KEY = 'saved-rotations';
const MY_ENCOUNTERS_KEY = `test-${MY_ENCOUNTERS_STORAGE_KEY}`;
const LIVE = '30305001302';
const ARMS = '3030500130';
const FURY = '-0505000540501';
const FURY_EDITED = '-0505000530501';

const CURRENT = Encounter.create({ duration: 180, durationVariation: 5, targets: [Target.create()] });
const PATCHWERK = Encounter.create({ duration: 300, durationVariation: 30, targets: [Target.create()] });
const COUNCIL = Encounter.create({ duration: 90, durationVariation: 10, targets: [Target.create()] });
const WITH_PLAN = Encounter.create({
	duration: 240,
	durationVariation: 5,
	targets: [Target.create()],
	plan: EncounterPlan.create({ downtimes: [PlanDowntime.create({ name: 'Phase two' })] }),
});

const HEALER = SavedSettings.create({ race: Race.RaceTroll, professions: [Profession.Alchemy, Profession.Herbalism] });

const CLOAK_AGILITY = makeUIEnchant({ effectId: 849, name: 'Cloak agility', type: ItemType.ItemTypeBack });
const CLOAK_ARMOR = makeUIEnchant({ effectId: 884, name: 'Cloak armor', type: ItemType.ItemTypeBack });
const RING_STAMINA = makeUIEnchant({ effectId: 7301, name: 'Ring stamina', type: ItemType.ItemTypeFinger, requiredProfession: Profession.Enchanting });
const SLOT_ENCHANTS = (slot: ItemSlot) =>
	slot === ItemSlot.ItemSlotBack ? [CLOAK_AGILITY, CLOAK_ARMOR] : slot === ItemSlot.ItemSlotFinger1 ? [RING_STAMINA] : [];

const cloak = (enchant?: UIEnchant) => makeEquippedItem({ item: { id: 101, type: ItemType.ItemTypeBack, unique: false }, enchant });
const chest = () => makeEquippedItem({ item: { id: 102, type: ItemType.ItemTypeChest, unique: false } });
const ring = () => makeEquippedItem({ item: { id: 103, type: ItemType.ItemTypeFinger, unique: false } });

// The current gear already wears the Agility preset's cloak enchant. The Raid set does not.
const CURRENT_GEAR = new Gear({ [ItemSlot.ItemSlotBack]: cloak(CLOAK_AGILITY) });
const CURRENT_WITH_ARMOR = new Gear({ [ItemSlot.ItemSlotBack]: cloak(CLOAK_ARMOR) });
const RAID_GEAR = new Gear({ [ItemSlot.ItemSlotBack]: cloak(), [ItemSlot.ItemSlotChest]: chest(), [ItemSlot.ItemSlotFinger1]: ring() });
const RAID_WITH_AGILITY = new Gear({ [ItemSlot.ItemSlotBack]: cloak(CLOAK_AGILITY), [ItemSlot.ItemSlotChest]: chest(), [ItemSlot.ItemSlotFinger1]: ring() });
const RAID_WITH_ARMOR = new Gear({ [ItemSlot.ItemSlotBack]: cloak(CLOAK_ARMOR), [ItemSlot.ItemSlotChest]: chest(), [ItemSlot.ItemSlotFinger1]: ring() });
const KNOWN_GEAR = [CURRENT_GEAR, RAID_GEAR];

const STRENGTH_BONUS = new Stats().withStat(Stat.StatStrength, 10);

const AGILITY_PRESET = BulkEnchantPreset.create({
	name: 'Agility',
	slots: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY.effectId] })],
});
const ARMOR_PRESET = BulkEnchantPreset.create({
	name: 'Armor',
	slots: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_ARMOR.effectId] })],
});
const RINGS_PRESET = BulkEnchantPreset.create({
	name: 'Rings',
	slots: [BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotFinger1, effectIds: [RING_STAMINA.effectId] })],
});

const LIVE_ROTATION = APLRotation.create({ type: APLRotationType.TypeAPL, priorityList: [APLListItem.create({ notes: 'live' })] });
const OPENER = APLRotation.create({ type: APLRotationType.TypeAPL, priorityList: [APLListItem.create({ notes: 'opener' })] });

const resolvedFor = (notes: string) => APLRotation.create({ priorityList: [APLListItem.create({ notes })] });

const CURRENT_ENCOUNTER_REF = BulkEncounterRef.create();
const eref = (name: string, preset = false) => BulkEncounterRef.create({ name, preset });
const COUNCIL_REF = eref('Council');
const myRef = (name: string) => BulkEncounterRef.create({ name, myEncounter: true });

const RAID_SET = BulkGearSetRef.create({ name: 'Raid', preset: true });
const BUFFED_SET = BulkGearSetRef.create({ name: 'Buffed' });
const ARMS_REF = BulkTalentRef.create({ name: 'Arms', preset: true });
const HEALER_REF = BulkSettingsRef.create({ name: 'Healer' });
// A bundle on the saved Character entry "Healer" and the current consumables and buffs.
const HEALER_LABEL = 'Healer / bulk_tab.results.current_settings / bulk_tab.results.current_settings';

// A part left out is the current one.
const bundleOf = (parts: Partial<Pick<BulkBuildBundle, 'gearSet' | 'talents' | 'rotation' | 'character'>>) =>
	BulkBuildBundle.create({ ...parts, checked: true });

const RAID_BUNDLE = bundleOf({ gearSet: RAID_SET });
const ARMS_BUNDLE = bundleOf({ talents: ARMS_REF });

const writeSaved = <T extends object>(host: IndividualSimHost<any>, key: string, type: { toJson: (message: T) => unknown }, record: Record<string, T>) =>
	host.sim.env.storage.setItem(key, JSON.stringify(Object.fromEntries(Object.entries(record).map(([name, data]) => [name, type.toJson(data)]))));

const writeSavedTalents = (host: IndividualSimHost<any>, record: Record<string, string>) =>
	writeSaved(
		host,
		SAVED_TALENTS_KEY,
		SavedTalents,
		Object.fromEntries(Object.entries(record).map(([name, talentsString]) => [name, SavedTalents.create({ talentsString })])),
	);

const BUFFED = SavedGearSet.create({ gear: RAID_GEAR.asSpec(), bonusStatsStats: STRENGTH_BONUS.toProto() });

const DRAKKISATH = 'drop:1583:10363';
const dropItem = (id: number, type: ItemType, fields: Partial<UIItem> = {}) =>
	makeUIItem({
		id,
		name: `Drop ${id}`,
		type,
		phase: ContentPhase.ContentPhase1,
		sources: [dropSource(1583, 10363)],
		...fields,
	});
// The worn cloak, a chest, a ring of the Unknown phase and a Horde-only ring, all from General Drakkisath.
const DROP_ITEMS = [
	dropItem(101, ItemType.ItemTypeBack),
	dropItem(102, ItemType.ItemTypeChest),
	dropItem(103, ItemType.ItemTypeFinger, { phase: ContentPhase.ContentPhaseUnknown }),
	dropItem(104, ItemType.ItemTypeFinger, { factionRestriction: UIItem_FactionRestriction.HORDE_ONLY }),
];

interface BatchOptions {
	mode?: BulkMode;
	powerTools?: boolean;
	bundles?: BulkBuildBundle[];
	currentBundleChecked?: boolean;
	encounters?: BulkEncounterRef[];
	buildEnchantPresets?: string[];
	enchanter?: boolean;
}

// A non-enchanter unless `enchanter`, with live bonus stats of zero. The resolver gives a rotation by the talents alone.
const batchHost = ({
	mode = 'builds',
	powerTools = true,
	bundles = [RAID_BUNDLE],
	currentBundleChecked = true,
	encounters = [CURRENT_ENCOUNTER_REF],
	buildEnchantPresets = ['Agility'],
	enchanter = false,
}: BatchOptions = {}) => {
	const party = { setBuffs: vi.fn() };
	const player = makeBulkPlayer({
		getGear: () => CURRENT_GEAR,
		getTalentsString: () => LIVE,
		aplRotation: LIVE_ROTATION,
		getBonusStats: () => new Stats(),
		getHealingModel: () => HealingModel.create({ hps: 550, cadenceSeconds: 1 }),
		hasProfession: (profession: Profession) => enchanter && profession === Profession.Enchanting,
		getEnchants: SLOT_ENCHANTS,
		getResolvedAplRotationForBuild: vi.fn(({ talentsString }: { talentsString: string }) => resolvedFor(talentsString)),
		getParty: () => party,
		setGearAsync: vi.fn(async () => {}),
		setGear: vi.fn(),
		setTalentsString: vi.fn(),
		setAplRotation: vi.fn(),
		setBonusStats: vi.fn(),
		setRace: vi.fn(),
		setProfessions: vi.fn(),
		setConsumes: vi.fn(),
		setBuffs: vi.fn(),
		getSpec: () => player.getPlayerSpec().specID,
		getClass: () => player.getPlayerSpec().classID,
		getEquippedItems: () => player.getGear().asArray(),
		getFaction: () => raceToFaction[player.sim.store.getState().players[player.storeKey].race as Race],
		sim: {
			getFilters(this: { store: SimStore }) {
				return DatabaseFilters.clone(this.store.getState().sim.filters);
			},
			getPhase(this: { store: SimStore }) {
				return this.store.getState().sim.phase;
			},
			db: {
				getAllItems: () => DROP_ITEMS,
				getAllPresetTargets: () => [],
				getZone: () => undefined,
				getNpc: () => undefined,
				getRepFaction: () => undefined,
				getEnchants: SLOT_ENCHANTS,
				lookupEquipmentSpec: (spec: EquipmentSpec) =>
					KNOWN_GEAR.find(known => getGearIdentityKey(known.asSpec()) === getGearIdentityKey(spec)) ?? new Gear({}),
			},
		},
	});
	patchSlice(player.sim.store, 'ui', { showPowerTools: powerTools });
	patchSlice(player.sim.store, 'sim', { phase: ContentPhase.ContentPhase1 });
	// The player sits in the raid, as on a spec page, so a change to it is a sim change.
	const { composition } = player.sim.store.getState().raid;
	patchSlice(player.sim.store, 'raid', { composition: [[player.storeKey, ...composition[0].slice(1)], ...composition.slice(1)] });
	seedKeyed(player.sim.store, 'players', player.storeKey, { race: Race.RaceHuman, v: zeroVersions(PLAYER_FIELDS) } as never);
	patchBulkState(player, { mode, bundles, currentBundleChecked, encounters, enchantPresets: [AGILITY_PRESET], buildEnchantPresets });
	const host = {
		player,
		sim: {
			store: player.sim.store,
			env: player.sim.env,
			encounter: { toProto: () => Encounter.clone(CURRENT) },
			waitForInit: async () => {},
			signalManager: { abortType: vi.fn(async () => {}) },
			getBulkCombinationCount: vi.fn(async () => ({ combinations: 1 })),
			getShowPowerTools: () => player.sim.store.getState().ui.showPowerTools,
			getShowDamageMetrics: () => player.sim.store.getState().ui.showDamageMetrics,
			getShowHealingMetrics: () => player.sim.store.getState().ui.showHealingMetrics,
			getShowThreatMetrics: () => player.sim.store.getState().ui.showThreatMetrics,
			raid: { setBuffs: vi.fn(), getPlayer: () => ({ playerSpec: player.getPlayerSpec() }) },
		},
		individualConfig: {
			presets: {
				encounters: [{ name: 'Patchwerk', encounter: PATCHWERK }],
				talents: [{ name: 'Arms', data: SavedTalents.create({ talentsString: ARMS }) }],
				gear: [{ name: 'Raid', gear: RAID_GEAR.asSpec() }],
				rotations: [{ name: 'Opener', rotation: SavedRotation.create({ rotation: OPENER }) }],
			},
		},
		getStorageKey: (key: string) => `test-${key}`,
		getSavedEncounterStorageKey: () => SAVED_KEY,
		getSavedTalentsStorageKey: () => SAVED_TALENTS_KEY,
		getSavedGearStorageKey: () => SAVED_GEAR_KEY,
		getSavedRotationStorageKey: () => SAVED_ROTATIONS_KEY,
		handleCrash: (e: unknown) => Promise.reject(e),
	} as unknown as IndividualSimHost<any>;
	writeSaved(host, SAVED_KEY, SavedEncounter, { Council: SavedEncounter.create({ encounter: COUNCIL }) });
	writeSavedTalents(host, { Fury: FURY });
	writeSaved(host, SAVED_GEAR_KEY, SavedGearSet, { Buffed: BUFFED });
	writeSaved(host, savedGroupStorageKey(host, 'character'), SavedSettings, { Healer: HEALER });
	return host;
};

const calls = () => vi.mocked(runCoreBulkSim).mock.calls;

const sentEncounters = () => calls().map(call => call[3].encounter);

const sentTalents = () => calls().map(call => call[3].build?.talentsString);

const specsOf = (gears: readonly Gear[] | undefined) => (gears ?? []).map(gear => gear.asSpec());

// Each call's talents, candidates and baseline gear, by spec: a request without Enchanting sends a copy of each.
const sentBuilds = () =>
	calls().map(call => [call[3].build?.talentsString, specsOf(call[3].candidates), call[3].baselineGear ? call[3].baselineGear.asSpec() : undefined]);

const steps = (host: IndividualSimHost<any>) => bulkProgress(host.player)!.steps;

// Each encounter's length and target count as the step row words them: CURRENT, COUNCIL, its twin, PATCHWERK and WITH_PLAN.
const ENCOUNTER_SUMMARIES: Record<string, string> = {
	'bulk_tab.settings.encounters.current': '3:00 ±5s · settings_tab.encounter.summary_targets',
	'common.custom': '3:00 ±5s · settings_tab.encounter.summary_targets',
	Council: '1:30 ±10s · settings_tab.encounter.summary_targets',
	'Council twin': '1:30 ±10s · settings_tab.encounter.summary_targets',
	Patchwerk: '5:00 ±30s · settings_tab.encounter.summary_targets',
	'Add waves': '4:00 ±5s · settings_tab.encounter.summary_targets',
};

const step = (
	encounter = 'bulk_tab.settings.encounters.current',
	settings = 'bulk_tab.results.current_settings',
	talents = 'bulk_tab.results.current_talents',
	rotation = 'bulk_tab.results.current_rotation',
) => ({ encounter, encounterSummary: ENCOUNTER_SUMMARIES[encounter], settings, talents, rotation });

const rowsOf = (host: IndividualSimHost<any>) => bulkState(host.player).buildsResults![0].results.chains.flat();

// The sim's rows are the candidates it was sent, each below the reference.
const echoCandidates = async (_context: unknown, _signal: unknown, _settings: unknown, overrides: BulkSimOverrides) => ({
	...CORE_RESULT,
	topGearResults: (overrides.candidates ?? []).map((gear, index) => ({ gear, dpsMetrics: { avg: 900 - index, stdev: 1 } })),
});

const ONYXIA = Encounter.create({ duration: 240, durationVariation: 10, targets: [Target.create()] });
const ONYXIA_HEALING = HealingModel.create({ hps: 900, cadenceSeconds: 1 });
const ONYXIA_REF = eref('Onyxia', true);

// Onyxia joins the preset encounters with a healing model, and the player is a Protection warrior when `tank`.
const withOnyxia = (host: IndividualSimHost<any>, tank: boolean) => {
	host.individualConfig.presets.encounters!.push({ name: 'Onyxia', encounter: ONYXIA, healingModel: ONYXIA_HEALING });
	if (tank) vi.spyOn(host.player, 'getPlayerSpec').mockReturnValue(PlayerSpecs.ProtectionWarrior);
	return host;
};

describe('runBulkBatch', () => {
	let consoleError: MockInstance;

	beforeEach(() => {
		vi.mocked(runCoreBulkSim).mockReset();
		consoleError = vi.spyOn(console, 'error').mockImplementation(() => {});
	});

	it('runs Gear mode as one request with the stored settings and no build or settings override', async () => {
		const host = batchHost({ mode: 'gear', bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		patchBulkState(host.player, { items: [ItemSpec.create({ id: 5 })] });
		setEnchantPresetChecked(host.player, 'Agility', true);
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		expect(calls()[0][3]).toEqual({ encounter: CURRENT, topResults: 5, rankingMetric: DPS });
		expect(calls()[0][2].items).toEqual([ItemSpec.create({ id: 5 })]);
		expect(calls()[0][2].enchants).toEqual([BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY.effectId] })]);
		expect(host.sim.getBulkCombinationCount).toHaveBeenCalled();
		expect(steps(host).rows).toEqual([step('common.custom')]);
		const [entry] = bulkState(host.player).gearResults!;
		expect([entry.name, entry.isCurrent, entry.results.originalGearResults.settings]).toEqual(['common.custom', false, null]);
		expect(entry.results.originalGearResults.rotation.rotation).toEqual(LIVE_ROTATION);
		expect(entry.results.originalGearResults.rotation.rotation).not.toBe(LIVE_ROTATION);
		expect(bulkState(host.player).bundles).toEqual([ARMS_BUNDLE]);
		expect(bulkState(host.player).encounters).toEqual([CURRENT_ENCOUNTER_REF, COUNCIL_REF]);
	});

	it('runs Gear mode on the encounter loaded when the batch starts, under the name of the saved encounter it equals', async () => {
		const host = batchHost({ mode: 'gear' });
		host.sim.encounter.toProto = () => Encounter.clone(COUNCIL);
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()[0][3]).toEqual({ encounter: COUNCIL, topResults: 5, rankingMetric: DPS });
		const [entry] = bulkState(host.player).gearResults!;
		expect([entry.name, entry.isCurrent, entry.duration]).toEqual(['Council', false, COUNCIL.duration]);
		expect(steps(host).rows[0].encounter).toBe('Council');
	});

	it('names a Gear-mode run after the entry of My encounters the loaded encounter is marked as, over a saved encounter it equals', async () => {
		const host = batchHost({ mode: 'gear' });
		writeSaved(host, MY_ENCOUNTERS_KEY, Encounter, { 'Short fight': { ...COUNCIL, name: 'Short fight' } });
		host.sim.encounter.toProto = () => Encounter.create({ ...COUNCIL, name: 'Short fight', myEncounter: true });
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(bulkState(host.player).gearResults![0].name).toBe('Short fight');
		expect(steps(host).rows[0].encounter).toBe('Short fight');
	});

	it('sends every gear setup as a candidate with empty settings in Builds mode', async () => {
		const host = batchHost();
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		const [call] = calls();
		expect(call[2]).toEqual(BulkSettings.create());
		// The current gear set with its own enchants, and with the preset's, which it already wears, is the baseline.
		expect(specsOf(call[3].candidates)).toEqual(specsOf([RAID_GEAR, RAID_WITH_AGILITY]));
		expect(call[3].baselineGear).toBeUndefined();
		const backEnchant = (gear: Gear) => gear.getEquippedItem(ItemSlot.ItemSlotBack)?.enchant?.effectId ?? null;
		expect(rowsOf(host).map(row => [row.gearSetup?.gearSet ?? null, backEnchant(row.gear)])).toEqual([
			[null, CLOAK_AGILITY.effectId],
			['Raid', null],
			['Raid', CLOAK_AGILITY.effectId],
		]);
	});

	it('runs each bundle’s gear set with its own enchants with no enchant preset ticked, the live gear as the reference row alone', async () => {
		const host = batchHost({ buildEnchantPresets: [] });
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		expect(specsOf(calls()[0][3].candidates)).toEqual(specsOf([RAID_GEAR]));
		expect(rowsOf(host).map(row => row.gearSetup?.gearSet ?? null)).toEqual([null, 'Raid']);
	});

	it('runs each encounter × bundle group, the Current bundle first, with the bundle’s settings, build override and baseline gear', async () => {
		const host = batchHost({
			bundles: [bundleOf({ gearSet: RAID_SET, talents: ARMS_REF, character: HEALER_REF })],
			encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF],
		});
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls().map(call => [call[3].encounter?.duration, call[3].settings?.race, call[3].build?.talentsString])).toEqual([
			[180, undefined, LIVE],
			[180, Race.RaceTroll, ARMS],
			[90, undefined, LIVE],
			[90, Race.RaceTroll, ARMS],
		]);
		const [reference, arms] = calls();
		expect(reference[3].baselineGear).toBeUndefined();
		expect(reference[3].settings).toBeUndefined();
		expect(reference[3].candidates).toEqual([]);
		expect(arms[3].baselineGear?.asSpec()).toEqual(RAID_GEAR.asSpec());
		expect(specsOf(arms[3].candidates)).toEqual(specsOf([RAID_WITH_AGILITY]));
		expect(arms[3].settings).toEqual(HEALER);
		expect(arms[3].build).toEqual({ talentsString: ARMS, rotation: resolvedFor(ARMS), bonusStats: new Stats().toProto() });
		const results = bulkState(host.player).buildsResults!;
		const settingsOf = (entry: BulkEncounterResults) => [...new Set(entry.results.chains.flat().map(row => row.settings?.name ?? null))].sort();
		expect(results.map(entry => [entry.name, entry.isCurrent, settingsOf(entry)])).toEqual([
			['', true, ['', HEALER_LABEL]],
			['Council', false, ['', HEALER_LABEL]],
		]);
		expect(results.map(entry => [entry.duration, entry.durationVariation])).toEqual([
			[180, 5],
			[90, 10],
		]);
	});

	it('sims no live gear while the Current bundle is unticked, each other bundle’s request its own first setup as the baseline', async () => {
		const options = { bundles: [bundleOf({ gearSet: RAID_SET, talents: ARMS_REF })], buildEnchantPresets: ['Armor'] };
		const run = async (currentBundleChecked: boolean) => {
			vi.mocked(runCoreBulkSim).mockClear();
			const host = batchHost({ ...options, currentBundleChecked });
			patchBulkState(host.player, { enchantPresets: [ARMOR_PRESET] });
			await runBulkBatch(host);
			return sentBuilds();
		};
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);
		const arms = [ARMS, specsOf([RAID_WITH_ARMOR]), RAID_GEAR.asSpec()];

		expect(await run(true)).toEqual([[LIVE, specsOf([CURRENT_WITH_ARMOR]), undefined], arms]);
		expect(await run(false)).toEqual([arms]);
		// Each request sends its candidates, so the sim never generates any from its baseline gear.
		expect(calls().map(call => Array.isArray(call[3].candidates))).toEqual([true]);
	});

	it('ranks every encounter against its best set while the Current bundle is unticked, with no current row in Compare', async () => {
		const host = batchHost({
			bundles: [bundleOf({ gearSet: RAID_SET, character: HEALER_REF })],
			currentBundleChecked: false,
			encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF],
		});
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		const results = bulkState(host.player).buildsResults!;
		const reference = ({ results: { originalGearResults, referenceIsCurrent } }: BulkEncounterResults) => [
			referenceIsCurrent,
			originalGearResults.gearSetup?.gearSet,
		];
		expect(results.map(reference)).toEqual([
			[false, 'Raid'],
			[false, 'Raid'],
		]);
		expect(rowsOf(host).map(row => [row.dpsMetrics.avg, row.settings?.name])).toEqual([
			[1000, HEALER_LABEL],
			[900, HEALER_LABEL],
		]);
		const { rows } = compareMatrix(results);
		expect(rows.map(row => row.set?.number)).toEqual([1, 2]);
		expect(rows.map(row => row.cells.map(cell => cell && [cell.rank, cell.gainPct]))).toEqual([
			[
				[1, 0],
				[1, 0],
			],
			[
				[2, -10],
				[2, -10],
			],
		]);
	});

	it('sends no settings for the current settings', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(sentEncounters()).toEqual([CURRENT, COUNCIL]);
		expect(calls().map(call => call[3].settings)).toEqual([undefined, undefined]);
		expect(bulkState(host.player).buildsResults!.map(entry => entry.results.originalGearResults.settings?.isCurrent)).toEqual([true, true]);
	});

	it('sends a tank’s Builds requests on a preset with its healing model under any settings, and on the other encounters with none', async () => {
		const run = async (tank: boolean) => {
			vi.mocked(runCoreBulkSim).mockClear();
			const host = batchHost({
				bundles: [bundleOf({ gearSet: RAID_SET, talents: ARMS_REF, character: HEALER_REF })],
				encounters: [CURRENT_ENCOUNTER_REF, ONYXIA_REF, COUNCIL_REF],
			});
			await runBulkBatch(withOnyxia(host, tank));
			return calls().map(call => [call[3].encounter?.duration, call[3].settings?.race, call[3].healingModel]);
		};
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		expect(await run(true)).toEqual([
			[180, undefined, undefined],
			[180, Race.RaceTroll, undefined],
			[240, undefined, ONYXIA_HEALING],
			[240, Race.RaceTroll, ONYXIA_HEALING],
			[90, undefined, undefined],
			[90, Race.RaceTroll, undefined],
		]);
		expect((await run(false)).map(([, , healingModel]) => healingModel)).toEqual(Array(6).fill(undefined));
	});

	it('runs a tank’s preset once when it equals the current encounter in its targets and its healing model', async () => {
		const run = async (liveHealing: HealingModel) => {
			vi.mocked(runCoreBulkSim).mockClear();
			const host = withOnyxia(batchHost({ encounters: [CURRENT_ENCOUNTER_REF, ONYXIA_REF] }), true);
			host.sim.encounter.toProto = () => Encounter.clone(ONYXIA);
			host.player.getHealingModel = () => HealingModel.clone(liveHealing);
			await runBulkBatch(host);
			return calls().map(call => call[3].healingModel);
		};
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		const twice = await run(HealingModel.create({ hps: 550, cadenceSeconds: 1 }));
		const once = await run(ONYXIA_HEALING);

		expect(once.length).toBeGreaterThan(0);
		expect(once).toEqual(once.map(() => undefined));
		expect(twice).toEqual([...once, ...once.map(() => ONYXIA_HEALING)]);
	});

	it.each(['gear', 'drops'] as const)('sends a tank’s %s request on the loaded encounter with no healing model of its own', async mode => {
		const host = withOnyxia(batchHost({ mode }), true);
		host.sim.encounter.toProto = () => Encounter.clone(ONYXIA);
		setDropsSources(host.player, [DRAKKISATH]);
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls().map(call => [call[3].encounter, call[3].healingModel])).toEqual([[ONYXIA, undefined]]);
	});

	it('skips an encounter that sims like the ticked current one, whatever it is named, and runs it by name while that is unticked', async () => {
		const run = async (encounters: BulkEncounterRef[]) => {
			vi.mocked(runCoreBulkSim).mockClear();
			const host = batchHost({ encounters });
			writeSaved(host, SAVED_KEY, SavedEncounter, {
				Council: SavedEncounter.create({ encounter: COUNCIL }),
				'Three minutes': SavedEncounter.create({ encounter: CURRENT }),
			});
			await runBulkBatch(host);
			return host;
		};
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		const ticked = await run([CURRENT_ENCOUNTER_REF, eref('Three minutes'), COUNCIL_REF]);
		expect(sentEncounters()).toEqual([CURRENT, COUNCIL]);
		expect(steps(ticked).rows).toEqual([step(), step('Council')]);

		// The saved encounters list Council before "Three minutes", and the batch runs them in list order.
		const unticked = await run([eref('Three minutes'), COUNCIL_REF]);
		expect(sentEncounters()).toEqual([COUNCIL, CURRENT]);
		expect(bulkState(unticked.player).buildsResults!.map(entry => [entry.name, entry.isCurrent])).toEqual([
			['Council', false],
			['Three minutes', false],
		]);
	});

	describe('with My encounters', () => {
		const runWith = async (encounters: BulkEncounterRef[], mine: Record<string, Encounter>) => {
			vi.mocked(runCoreBulkSim).mockClear();
			vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);
			const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, ...encounters] });
			writeSaved(host, MY_ENCOUNTERS_KEY, Encounter, mine);
			await runBulkBatch(host);
			return host;
		};

		it('runs a ticked entry with its plan under its name', async () => {
			const host = await runWith([myRef('Add waves')], { 'Add waves': WITH_PLAN });

			expect(sentEncounters()).toEqual([CURRENT, WITH_PLAN]);
			expect(steps(host).rows).toEqual([step(), step('Add waves')]);
		});

		it('keeps an entry and a saved encounter of one name apart', async () => {
			await runWith([myRef('Council')], { Council: WITH_PLAN });
			expect(sentEncounters()).toEqual([CURRENT, WITH_PLAN]);

			await runWith([COUNCIL_REF], { Council: WITH_PLAN });
			expect(sentEncounters()).toEqual([CURRENT, COUNCIL]);

			await runWith([myRef('Council'), COUNCIL_REF], { Council: WITH_PLAN });
			expect(sentEncounters()).toEqual([CURRENT, WITH_PLAN, COUNCIL]);
		});

		it('drops a deleted entry from the batch, leaving the saved encounter of its name unticked', async () => {
			await runWith([myRef('Council')], {});

			expect(sentEncounters()).toEqual([CURRENT]);
		});

		it('runs an entry and a saved encounter with one content once', async () => {
			const host = await runWith([myRef('Council twin'), COUNCIL_REF], { 'Council twin': COUNCIL });

			expect(sentEncounters()).toEqual([CURRENT, COUNCIL]);
			expect(steps(host).rows).toEqual([step(), step('Council twin')]);
		});
	});

	it('runs a saved talents entry with the talents it holds when the batch starts', async () => {
		const host = batchHost({ bundles: [bundleOf({ talents: BulkTalentRef.create({ name: 'Fury' }) })] });
		writeSavedTalents(host, { Fury: FURY_EDITED });
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(sentTalents()).toEqual([LIVE, FURY_EDITED]);
	});

	it('asks the sim for every candidate of each Builds request by default, and ranks every row', async () => {
		const host = batchHost({ bundles: [RAID_BUNDLE, bundleOf({ gearSet: BUFFED_SET })] });
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls().map(call => [call[3].candidates?.length, call[3].topResults])).toEqual([
			[2, 0],
			[1, 0],
		]);
		// Two candidates, the Buffed split's baseline and its candidate, and the reference.
		expect(rowsOf(host)).toHaveLength(5);
	});

	it('sends the Builds top results to every request and ranks that many rows besides the reference', async () => {
		const host = batchHost({ bundles: [RAID_BUNDLE, bundleOf({ gearSet: BUFFED_SET })] });
		setBulkTopResults(host.player, 'builds', 1);
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls().map(call => call[3].topResults)).toEqual([1, 1]);
		expect(rowsOf(host)).toHaveLength(2);
	});

	it.each([
		[true, 2],
		[false, 5],
	])('sends Gear mode its stored top results with power tools %s, and 5 without', async (powerTools, sent) => {
		const host = batchHost({ mode: 'gear', powerTools });
		setBulkTopResults(host.player, 'gear', 2);
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()[0][3].topResults).toBe(sent);
	});

	it('runs one request per split inside a run’s single step', async () => {
		const host = batchHost({ bundles: [RAID_BUNDLE, bundleOf({ gearSet: BUFFED_SET })] });
		const running: number[] = [];
		vi.mocked(runCoreBulkSim).mockImplementation(async (...args) => {
			running.push(steps(host).running);
			const result = await echoCandidates(...args);
			// The second request's baseline ranks below the reference, so the rows read in a fixed order.
			return { ...result, referenceDpsMetrics: { avg: running.length === 1 ? 1000 : 950, stdev: 1 } } as never;
		});

		await runBulkBatch(host);

		expect(calls().map(call => call[3].build?.bonusStats)).toEqual([new Stats().toProto(), STRENGTH_BONUS.toProto()]);
		expect(sentBuilds().map(([, candidates, baseline]) => [candidates, baseline])).toEqual([
			[specsOf([RAID_GEAR, RAID_WITH_AGILITY]), undefined],
			[specsOf([RAID_WITH_AGILITY]), RAID_GEAR.asSpec()],
		]);
		expect(running).toEqual([0, 0]);
		expect(steps(host).rows).toHaveLength(1);
		// The reference row once and with no gear setup. The Buffed split's baseline is a row of its own.
		expect(rowsOf(host).map(row => row.gearSetup?.gearSet ?? null)).toEqual([null, 'Buffed', 'Raid', 'Buffed', 'Raid']);
	});

	it('moves the running step’s progress with the iterations its requests sim, each weighted by its estimate, and never back', async () => {
		// Two groups of two splits each, every split three setups: a baseline and two candidates.
		const gearSets = [BulkGearSetRef.create(), RAID_SET, BUFFED_SET, BulkGearSetRef.create({ name: 'Buffed live' })];
		const host = batchHost({
			bundles: [...gearSets.slice(1).map(gearSet => bundleOf({ gearSet })), ...gearSets.map(gearSet => bundleOf({ gearSet, talents: ARMS_REF }))],
		});
		writeSaved(host, SAVED_GEAR_KEY, SavedGearSet, {
			Buffed: BUFFED,
			'Buffed live': SavedGearSet.create({ gear: CURRENT_GEAR.asSpec(), bonusStatsStats: STRENGTH_BONUS.toProto() }),
		});
		const seen: Array<[number, number]> = [];
		const record = () => seen.push([steps(host).running, Math.round(steps(host).progress * 1000) / 1000]);
		const bars: Array<string | undefined> = [];
		const framesAtStart: string[] = [];
		vi.mocked(runCoreBulkSim).mockImplementation(async (...args) => {
			framesAtStart.push(bulkProgress(host.player)!.stage);
			const sims = (args[3].candidates?.length ?? 0) + 1;
			const tick = (rankingStep: BulkRankingStep, completedIterations: number, totalIterations: number) => {
				args[0].setSimProgress(ProgressMetrics.create({ rankingStep, completedIterations, totalIterations, totalSims: sims }), 'title');
				record();
				const { current, total, readout } = bulkProgress(host.player)!;
				bars.push(`${Math.ceil(current!)}/${total} ${readout}`);
			};
			record();
			// The runner's counts against the estimate's 30,000, then a total raised past it when the rows take longer to
			// settle, whose first tick reads lower and leaves the progress where it was.
			tick(BulkRankingStep.BulkRankingStepNarrow, 0, sims * 10_000);
			tick(BulkRankingStep.BulkRankingStepNarrow, 7_500, sims * 10_000);
			tick(BulkRankingStep.BulkRankingStepSort, 9_000, sims * 15_000);
			tick(BulkRankingStep.BulkRankingStepSort, 30_000, sims * 15_000);
			tick(BulkRankingStep.BulkRankingStepSort, sims * 15_000, sims * 15_000);
			return echoCandidates(...args) as never;
		});

		await runBulkBatch(host);

		expect(calls().map(call => call[3].candidates?.length)).toEqual([2, 2, 2, 2]);
		// Two splits of 30,000 estimated iterations each, so each is half of its step.
		const step = (running: number) => [
			[running, 0],
			[running, 0],
			[running, 0.125],
			[running, 0.125],
			[running, 0.333],
			[running, 0.5],
			[running, 0.5],
			[running, 0.5],
			[running, 0.625],
			[running, 0.625],
			[running, 0.833],
			[running, 1],
		];
		expect(seen).toEqual([...step(0), ...step(1)]);
		// The bar reads the batch: half of it once the first of two steps is done.
		expect([bars[4], bars[9], bars[10], bars.at(-1)]).toEqual(['250/1000 25%', '500/1000 50%', '500/1000 50%', '1000/1000 100%']);
		// A later request starts on the last request's frame, so the bar keeps its readout line.
		expect(framesAtStart).toEqual(['preparing', 'sim', 'sim', 'sim']);
		// Each step names its bundle group and plans both splits. The last frame went out while the second step ran, with
		// the first step's time.
		const { groups, weights, seconds } = steps(host);
		expect(groups).toEqual([0, 1]);
		expect(weights).toEqual([60_000, 60_000]);
		expect(seconds).toHaveLength(1);
	});

	it('shows a one-step batch’s bar at its request’s iteration fraction, and its time left by the projection', async () => {
		const host = batchHost({ mode: 'gear', bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF] });
		patchBulkState(host.player, { items: [ItemSpec.create({ id: 5 })] });
		const frames: Array<ReturnType<typeof bulkProgress>> = [];
		const clock = vi.spyOn(Date.prototype, 'getTime').mockReturnValue(0);
		vi.mocked(runCoreBulkSim).mockImplementation(async (...args) => {
			clock.mockReturnValue(30_000);
			const tick = (completedIterations: number, totalIterations: number, projectedIterations: number) => {
				args[0].setSimProgress(ProgressMetrics.create({ completedIterations, totalIterations, projectedIterations }), 'title');
				frames.push(bulkProgress(host.player));
			};
			// A total held at 40,000 while the rule projects 120,000: 30 s for 10,000, so 330 s for the other 110,000.
			tick(10_000, 40_000, 120_000);
			tick(39_840, 40_000, 40_000);
			clock.mockRestore();
			return CORE_RESULT as never;
		});

		await runBulkBatch(host);

		expect(frames[0]).toMatchObject({ current: 250, total: 1000, readout: '25%', secondsRemaining: 330 });
		expect(frames[0]!.steps.projectedProgress).toBeCloseTo(1 / 12);
		// The batch is not done until it is: 99.6 % reads 99 %.
		expect(frames[1]).toMatchObject({ current: 996, total: 1000, readout: '99%' });
	});

	it('gives a setup one Compare row when a bundle without Enchanting sends it without its ring enchants', async () => {
		const host = batchHost({
			enchanter: true,
			bundles: [RAID_BUNDLE, bundleOf({ gearSet: RAID_SET, character: HEALER_REF })],
			encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF],
			buildEnchantPresets: ['Rings'],
		});
		patchBulkState(host.player, { enchantPresets: [RINGS_PRESET] });
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		const ringEnchant = (gear: Gear | undefined) => gear?.getEquippedItem(ItemSlot.ItemSlotFinger1)?.enchant?.effectId ?? null;
		// Without Enchanting the ring enchant variant equals the set's own and runs as it, the request's baseline.
		expect(calls().map(call => [call[3].candidates?.map(ringEnchant), ringEnchant(call[3].baselineGear)])).toEqual([
			[[null, RING_STAMINA.effectId], null],
			[[], null],
			[[null, RING_STAMINA.effectId], null],
			[[], null],
		]);
		const healerRows = compareMatrix(bulkState(host.player).buildsResults!).rows.filter(row => row.settings?.name === HEALER_LABEL);
		expect(healerRows.map(row => [row.gearSetup?.gearSet, ringEnchant(row.set?.gear), row.cells.map(cell => cell !== null)])).toEqual([
			['Raid', null, [true, true]],
		]);
	});

	it('lists one step per encounter and bundle group from the start, encounter outer', async () => {
		const host = batchHost({ bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		const seen: Array<[number, number]> = [];
		const record = () => {
			const { rows, running } = steps(host);
			seen.push([rows.length, running]);
		};
		// The batch is marked running before it waits for the sim, so this is what the progress dialog finds as it mounts.
		host.sim.waitForInit = async () => record();
		vi.mocked(runCoreBulkSim).mockImplementation(async () => {
			record();
			return CORE_RESULT as never;
		});

		await runBulkBatch(host);

		expect(seen).toEqual([
			[4, 0],
			[4, 0],
			[4, 1],
			[4, 2],
			[4, 3],
		]);
		expect(steps(host).rows).toEqual([step(), step(undefined, undefined, 'Arms'), step('Council'), step('Council', undefined, 'Arms')]);
	});

	it('lists every encounter as a step from the start, skipping a deleted entry, and moves the running one along', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, eref('Patchwerk', true), eref('Gone'), COUNCIL_REF] });
		const seen: Array<[number, number]> = [];
		const record = () => {
			const { rows, running } = steps(host);
			seen.push([rows.length, running]);
		};
		host.sim.waitForInit = async () => record();
		vi.mocked(runCoreBulkSim).mockImplementation(async () => {
			record();
			return CORE_RESULT as never;
		});

		await runBulkBatch(host);

		expect(sentEncounters()).toEqual([CURRENT, PATCHWERK, COUNCIL]);
		expect(seen).toEqual([
			[3, 0],
			[3, 0],
			[3, 1],
			[3, 2],
		]);
		expect(steps(host).rows[1]).toEqual(step('Patchwerk'));
	});

	it('never writes the player, party or raid while running', async () => {
		const opener = { talents: ARMS_REF, rotation: BulkRotationRef.create({ name: 'Opener', preset: true }), character: HEALER_REF };
		const host = batchHost({
			bundles: [RAID_BUNDLE, bundleOf({ gearSet: BUFFED_SET }), bundleOf({ ...opener, gearSet: RAID_SET }), bundleOf({ ...opener, gearSet: BUFFED_SET })],
			encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF],
		});
		vi.mocked(runCoreBulkSim).mockImplementation(echoCandidates as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(8);
		const { player } = host;
		for (const write of [
			player.setGear,
			player.setTalentsString,
			player.setAplRotation,
			player.setBonusStats,
			player.setRace,
			player.setProfessions,
			player.setConsumes,
			player.setBuffs,
			player.getParty()!.setBuffs,
			host.sim.raid.setBuffs,
		]) {
			expect(write).not.toHaveBeenCalled();
		}
		expect(player.setGearAsync).toHaveBeenCalledExactlyOnceWith(CURRENT_GEAR);
	});

	it('does not count Gear-mode combinations in Builds mode', async () => {
		const host = batchHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(host.sim.getBulkCombinationCount).not.toHaveBeenCalled();
		expect(bulkState(host.player).combinationsPending).toBe(false);
	});

	it('runs only the current encounter with power tools off, keeping the stored bundles and encounters for when they are back on', async () => {
		const host = batchHost({ powerTools: false, bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, eref('Patchwerk', true), COUNCIL_REF] });
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls().map(call => call[3])).toEqual([{ encounter: CURRENT, topResults: 5, rankingMetric: DPS }]);
		expect(steps(host).rows).toHaveLength(1);
		expect(bulkState(host.player).encounters).toHaveLength(3);
		expect(bulkState(host.player).bundles).toEqual([ARMS_BUNDLE]);

		vi.mocked(runCoreBulkSim).mockClear();
		patchSlice(host.player.sim.store, 'ui', { showPowerTools: true });
		await runBulkBatch(host);

		expect(sentEncounters()).toEqual([CURRENT, CURRENT, PATCHWERK, PATCHWERK, COUNCIL, COUNCIL]);
		expect(sentTalents()).toEqual([LIVE, ARMS, LIVE, ARMS, LIVE, ARMS]);
	});

	it('runs the stored bundles once Gear mode turns to Builds', async () => {
		const host = batchHost({ mode: 'gear', bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

		await runBulkBatch(host);
		expect(sentEncounters()).toEqual([CURRENT]);

		vi.mocked(runCoreBulkSim).mockClear();
		setBulkMode(host.player, 'builds');
		await runBulkBatch(host);

		expect(sentEncounters()).toEqual([CURRENT, CURRENT, COUNCIL, COUNCIL]);
		expect(sentTalents()).toEqual([LIVE, ARMS, LIVE, ARMS]);
	});

	it('clears and writes only its own mode’s results, leaving the other mode’s results in place', async () => {
		const host = batchHost();
		const gearResults: BulkEncounterResults[] = [];
		patchBulkState(host.player, { gearResults });
		let whileRunning = bulkState(host.player);
		vi.mocked(runCoreBulkSim).mockImplementation(async () => {
			whileRunning = bulkState(host.player);
			return CORE_RESULT as never;
		});

		await runBulkBatch(host);
		const firstBuildsResults = bulkState(host.player).buildsResults;
		await runBulkBatch(host);

		expect(whileRunning.gearResults).toBe(gearResults);
		expect(whileRunning.buildsResults).toBeNull();
		expect(bulkState(host.player).gearResults).toBe(gearResults);
		expect(bulkState(host.player).buildsResults).toHaveLength(1);
		expect(bulkState(host.player).buildsResults).not.toBe(firstBuildsResults);

		const buildsResults = bulkState(host.player).buildsResults;
		setBulkMode(host.player, 'gear');
		await runBulkBatch(host);

		expect(whileRunning.buildsResults).toBe(buildsResults);
		expect(whileRunning.gearResults).toBeNull();
		expect(bulkState(host.player).buildsResults).toBe(buildsResults);
		expect(bulkState(host.player).gearResults).toHaveLength(1);
	});

	it('keeps the finished encounters when cancelled', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockImplementationOnce(async () => {
				await cancelBulkBatch(host);
				throw new Error('Bulk Sim Aborted');
			});

		await runBulkBatch(host);

		expect(bulkState(host.player).buildsResults!.map(entry => entry.isCurrent)).toEqual([true]);
		expect(bulkState(host.player).isRunning).toBe(false);
	});

	it('keeps the finished encounters when a later one fails', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockRejectedValueOnce(new Error('worker crashed'));

		await runBulkBatch(host);

		expect(consoleError).toHaveBeenCalled();
		expect(bulkState(host.player).buildsResults!.map(entry => entry.isCurrent)).toEqual([true]);
	});

	it('leaves no results when the first encounter fails', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim).mockRejectedValueOnce(new Error('worker crashed'));

		await runBulkBatch(host);

		expect(consoleError).toHaveBeenCalled();
		expect(bulkState(host.player).buildsResults).toBeNull();
	});

	it('tracks the error beneath the generic message of a failed bulk sim', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF] });
		vi.mocked(runCoreBulkSim).mockRejectedValueOnce(new Error('sim.run_errors.bulk_sim_failed', { cause: new Error('memory access out of bounds') }));

		await runBulkBatch(host);

		expect(trackSimOutcome).toHaveBeenCalledWith('simulate', 'batch_error', expect.any(Number), 'memory access out of bounds', expect.anything());
	});

	it('shows a refused run without the mark that keeps it out of the error reports', async () => {
		const host = batchHost({ encounters: [CURRENT_ENCOUNTER_REF] });
		const addToast = vi.spyOn(toastManager, 'add').mockReturnValue('');
		vi.mocked(runCoreBulkSim).mockRejectedValueOnce(new Error('[USER_ERROR] A run needs iterations.'));

		await runBulkBatch(host);

		expect(addToast).toHaveBeenCalledWith({ variant: 'error', body: 'A run needs iterations.' });
		addToast.mockRestore();
	});

	it('runs Drops as one request showing every candidate, ranking every row it returns', async () => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, [DRAKKISATH]);
		vi.mocked(runCoreBulkSim).mockResolvedValue(DROPS_CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		expect(calls()[0][3]).toEqual({ encounter: CURRENT, rankToBaseline: true, targetErrorPct: ROUND_DEFAULT_TARGET_ERROR_PCT, rankingMetric: DPS });
		expect(calls()[0][2].singleChange).toBe(true);
		expect(calls()[0][2].items.map(spec => spec.id)).toEqual([102]);
		expect(host.sim.getBulkCombinationCount).toHaveBeenCalledWith(calls()[0][2]);
		const [entry] = bulkState(host.player).dropsResults!;
		expect(entry.results.chains.flat()).toHaveLength(7 + 1); // every row and the current gear
		expect(bulkState(host.player).gearResults).toBeNull();
		expect(bulkState(host.player).dropsRunSources).toEqual([DRAKKISATH]);
	});

	it('takes the gear a Drops run starts on as its baseline, an item just equipped among it, and puts that gear back', async () => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, [DRAKKISATH]);
		const equipped = CURRENT_GEAR.withEquippedItem(ItemSlot.ItemSlotChest, makeEquippedItem({ item: DROP_ITEMS[1] }));
		vi.spyOn(host.player, 'getGear').mockReturnValue(equipped);
		vi.mocked(runCoreBulkSim).mockResolvedValue(DROPS_CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()[0][2].items).toEqual([]);
		expect(bulkState(host.player).runGear).toBe(equipped);
		expect(bulkState(host.player).dropsResults![0].results.currentGear).toBe(equipped);
		expect(host.player.setGearAsync).toHaveBeenLastCalledWith(equipped);
	});

	it('runs a stored Drops with power tools off, at the default target whatever target is stored', async () => {
		const host = batchHost({ mode: 'drops', powerTools: false });
		setDropsSources(host.player, [DRAKKISATH]);
		setDropsTarget(host.player, 0.35);
		vi.mocked(runCoreBulkSim).mockResolvedValue(DROPS_CORE_RESULT as never);

		await runBulkBatch(host);

		expect(calls()[0][3]).toEqual({ encounter: CURRENT, rankToBaseline: true, targetErrorPct: ROUND_DEFAULT_TARGET_ERROR_PCT, rankingMetric: DPS });
		expect(bulkState(host.player).dropsResults).toHaveLength(1);
	});

	it('sends Drops the stored target with power tools on, and Gear no target of its own', async () => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, [DRAKKISATH]);
		setDropsTarget(host.player, 0.35);
		vi.mocked(runCoreBulkSim).mockResolvedValue(DROPS_CORE_RESULT as never);

		await runBulkBatch(host);
		setBulkMode(host.player, 'gear');
		await runBulkBatch(host);

		expect(calls()[0][3].targetErrorPct).toBe(0.35);
		expect(calls()[1][3]).toEqual({ encounter: CURRENT, topResults: 5, rankingMetric: DPS });
	});

	it('ranks Drops on the stored metric while the display settings offer it, else on DPS, and keeps it with the results', async () => {
		const host = batchHost({ mode: 'drops' });
		vi.spyOn(host.player, 'getPlayerSpec').mockReturnValue(PlayerSpecs.ProtectionWarrior);
		setDropsSources(host.player, [DRAKKISATH]);
		setDropsMetric(host.player, PrecisionMetric.PrecisionMetricDtps);
		vi.mocked(runCoreBulkSim).mockResolvedValue(DROPS_CORE_RESULT as never);

		await runBulkBatch(host);
		patchSlice(host.player.sim.store, 'ui', { showThreatMetrics: true });
		await runBulkBatch(host);

		expect(calls().map(call => call[3].rankingMetric)).toEqual([PrecisionMetric.PrecisionMetricDps, PrecisionMetric.PrecisionMetricDtps]);
		expect(bulkState(host.player).dropsResults![0].results.metric).toBe(PrecisionMetric.PrecisionMetricDtps);
	});

	it.each([
		['gear', 'gearMetric', 'gearResults'],
		['builds', 'buildsMetric', 'buildsResults'],
	] as const)(
		'asks every %s request to rank on its stored metric while the display settings offer it, else on DPS, and keeps it with the results',
		async (mode, field, results) => {
			const host = batchHost({ mode, bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
			patchBulkState(host.player, { [field]: PrecisionMetric.PrecisionMetricTps });
			vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);

			await runBulkBatch(host);
			expect(bulkState(host.player)[results]![0].results.metric).toBe(DPS);
			patchSlice(host.player.sim.store, 'ui', { showThreatMetrics: true });
			vi.mocked(runCoreBulkSim).mockClear();
			await runBulkBatch(host);

			expect(calls().length).toBeGreaterThan(0);
			expect(calls().map(call => call[3].rankingMetric)).toEqual(calls().map(() => PrecisionMetric.PrecisionMetricTps));
			expect(bulkState(host.player)[results]![0].results.metric).toBe(PrecisionMetric.PrecisionMetricTps);
			expect(bulkState(host.player)[field]).toBe(PrecisionMetric.PrecisionMetricTps);
		},
	);

	it('stores the Gear and the Builds metric apart, and loads both back on the next page load', () => {
		const host = batchHost({ mode: 'gear' });
		setRankingMetric(host.player, 'gear', PrecisionMetric.PrecisionMetricTps);
		setRankingMetric(host.player, 'builds', PrecisionMetric.PrecisionMetricTmi);

		initBulk(host);

		expect([bulkState(host.player).gearMetric, bulkState(host.player).buildsMetric, bulkState(host.player).dropsMetric]).toEqual([
			PrecisionMetric.PrecisionMetricTps,
			PrecisionMetric.PrecisionMetricTmi,
			DPS,
		]);
	});

	it('shows DPS for a stored metric number no metric has, and leaves the stored blob as it was', () => {
		const host = batchHost({ mode: 'gear' });
		const stored = BulkRankingMetrics.create({ gear: 99 as PrecisionMetric, builds: 99 as PrecisionMetric });
		storeBulkRankingMetrics(host.player, stored);

		initBulk(host);

		expect(rankingMetricOf(host, 'gear')).toBe(DPS);
		expect(rankingMetricOf(host, 'builds')).toBe(DPS);
		expect(loadStoredBulkRankingMetrics(host.player)).toEqual(stored);
	});

	it('ranks Gear on DTPS for a tank with threat metrics shown, and on DPS for a DPS spec that stored it', () => {
		const host = batchHost({ mode: 'gear' });
		patchBulkState(host.player, { gearMetric: PrecisionMetric.PrecisionMetricDtps });
		patchSlice(host.player.sim.store, 'ui', { showThreatMetrics: true });

		expect(rankingMetricOf(host, 'gear')).toBe(DPS);
		vi.spyOn(host.player, 'getPlayerSpec').mockReturnValue(PlayerSpecs.ProtectionWarrior);
		expect(rankingMetricOf(host, 'gear')).toBe(PrecisionMetric.PrecisionMetricDtps);
		expect(rankingMetricOf(host, 'builds')).toBe(DPS);
	});

	it('ranks Drops on a stored HPS for a healing spec with healing metrics shown, and on DPS for any other spec, a tank with threat metrics shown too', () => {
		const host = batchHost({ mode: 'drops' });
		setDropsMetric(host.player, PrecisionMetric.PrecisionMetricHps);
		const spec = vi.spyOn(host.player, 'getPlayerSpec');
		const ranksOn = () => dropsRequest(host).overrides.rankingMetric;

		patchSlice(host.player.sim.store, 'ui', { showHealingMetrics: true });
		expect(ranksOn()).toBe(PrecisionMetric.PrecisionMetricDps);
		spec.mockReturnValue(PlayerSpecs.HealerPriest);
		expect(ranksOn()).toBe(PrecisionMetric.PrecisionMetricHps);
		spec.mockReturnValue(PlayerSpecs.ProtectionWarrior);
		patchSlice(host.player.sim.store, 'ui', { showHealingMetrics: false, showThreatMetrics: true });
		expect(ranksOn()).toBe(PrecisionMetric.PrecisionMetricDps);
	});

	it('drops an encounter whose requests did not all finish', async () => {
		const host = batchHost({ bundles: [ARMS_BUNDLE], encounters: [CURRENT_ENCOUNTER_REF, COUNCIL_REF] });
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockImplementationOnce(async () => {
				await cancelBulkBatch(host);
				throw new Error('Bulk Sim Aborted');
			});

		await runBulkBatch(host);

		expect(calls()).toHaveLength(4);
		expect(bulkState(host.player).buildsResults!.map(entry => entry.isCurrent)).toEqual([true]);
	});
});

describe('the Drops combined gain', () => {
	beforeEach(() => {
		vi.mocked(runCoreBulkSim).mockReset();
		vi.spyOn(console, 'error').mockImplementation(() => {});
	});

	const REND = 'drop:1583:10429';
	const wearing = (slot: ItemSlot, id: number, type: ItemType) =>
		new Gear({ ...CURRENT_GEAR.asMap(), [slot]: makeEquippedItem({ item: { id, type, unique: false } }) });
	const CHEST_GEAR = wearing(ItemSlot.ItemSlotChest, 102, ItemType.ItemTypeChest);
	const RING_GEAR = wearing(ItemSlot.ItemSlotFinger1, 103, ItemType.ItemTypeFinger);
	const upgrade = (gear: Gear, gain: number) => ({
		gear,
		dpsMetrics: { avg: 1000 + gain, stdev: 1 },
		pairedErrorToBaseline: 1,
		pairedDiffToBaseline: gain,
	});
	// Drakkisath's chest and ring both upgrade.
	const MAIN_RESULT = { ...CORE_RESULT, topGearResults: [upgrade(CHEST_GEAR, 50), upgrade(RING_GEAR, 30)] };
	// The set's paired difference, 37, is neither the single gains' sum nor its average's gap to this request's baseline.
	const combinedResult = async (_context: unknown, _signal: unknown, _settings: unknown, overrides: BulkSimOverrides) => ({
		...CORE_RESULT,
		referenceDpsMetrics: { avg: 1003, stdev: 1 },
		topGearResults: (overrides.candidates ?? []).map(gear => ({
			gear,
			dpsMetrics: { avg: 1100, stdev: 1 },
			pairedErrorToBaseline: 1,
			pairedDiffToBaseline: 37,
		})),
	});
	const dropsHost = (sources = [DRAKKISATH]) => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, sources);
		return host;
	};
	const SET = { itemIds: [102, 103], leftOutIds: [], gain: 37, margin: ROUND_Z95, baselineAvg: 1003 };

	it('is off until set, and a run then sends the one Drops request', async () => {
		const host = dropsHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue(MAIN_RESULT as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		expect(bulkState(host.player).dropsCombined).toBeNull();
	});

	it('sims a card’s upgrades together in one more request that shows every set at the Drops target, reading the gain from its own baseline', async () => {
		const host = dropsHost();
		setDropsCombinedGain(host.player, true);
		setDropsTarget(host.player, 0.35);
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(MAIN_RESULT as never)
			.mockImplementationOnce(combinedResult as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(2);
		const [, , settings, overrides] = calls()[1];
		expect(settings).toEqual(BulkSettings.create());
		expect(overrides).toEqual({ encounter: CURRENT, candidates: [expect.any(Gear)], rankToBaseline: true, targetErrorPct: 0.35, rankingMetric: DPS });
		const ids = overrides.candidates![0].asArray().flatMap(equipped => (equipped ? [equipped.id] : []));
		expect(ids.sort()).toEqual([101, 102, 103]);
		expect(bulkState(host.player).dropsCombined).toEqual(new Map([[DRAKKISATH, SET]]));
		expect(bulkState(host.player).dropsResults).toHaveLength(1);
	});

	it('reads the combined request as the batch’s second step on the bar', async () => {
		const host = dropsHost();
		setDropsCombinedGain(host.player, true);
		const bars: string[] = [];
		const atTick = vi.fn();
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(MAIN_RESULT as never)
			.mockImplementationOnce(async (...args) => {
				args[0].setSimProgress(ProgressMetrics.create({ completedIterations: 2_500, totalIterations: 10_000 }), 'title');
				const { current, total, readout, steps } = bulkProgress(host.player)!;
				bars.push(`${Math.ceil(current!)}/${total} ${readout}`);
				atTick(steps.running);
				return combinedResult(...args) as never;
			});

		await runBulkBatch(host);

		// The Drops request is the first of two steps, and the one set is a quarter through.
		expect(bars).toEqual(['625/1000 62%']);
		expect(atTick).toHaveBeenCalledExactlyOnceWith(1);
	});

	it('sends a set two cards share once and gives it to both', async () => {
		const host = dropsHost([DRAKKISATH, REND]);
		const both = [UIItemSource.create(DROP_ITEMS[0].sources[0]), dropSource(1583, 10429)];
		const items = DROP_ITEMS.map(entry => (entry.id === 102 || entry.id === 103 ? { ...entry, sources: both } : entry));
		host.player.sim.db.getAllItems = () => [...items, dropItem(105, ItemType.ItemTypeHead)];
		setDropsCombinedGain(host.player, true);
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(MAIN_RESULT as never)
			.mockImplementationOnce(combinedResult as never);

		await runBulkBatch(host);

		expect(calls()[1][3].candidates).toHaveLength(1);
		expect(bulkState(host.player).dropsCombined).toEqual(
			new Map([
				[DRAKKISATH, SET],
				[REND, SET],
			]),
		);
	});

	it('keeps the run’s results and restores the gear when the combined request is cancelled, and a new run clears the sets', async () => {
		const host = dropsHost();
		setDropsCombinedGain(host.player, true);
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(MAIN_RESULT as never)
			.mockImplementationOnce(combinedResult as never);
		await runBulkBatch(host);
		expect(bulkState(host.player).dropsCombined).not.toBeNull();

		let combinedWhileRunning: unknown;
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(MAIN_RESULT as never)
			.mockImplementationOnce(async () => {
				combinedWhileRunning = bulkState(host.player).dropsCombined;
				await cancelBulkBatch(host);
				throw new Error('Bulk Sim Aborted');
			});
		await runBulkBatch(host);

		expect(combinedWhileRunning).toBeNull();
		expect(calls()).toHaveLength(4);
		expect(bulkState(host.player).dropsResults).toHaveLength(1);
		expect(bulkState(host.player).dropsCombined).toBeNull();
		expect(bulkState(host.player).isRunning).toBe(false);
		expect(host.player.setGearAsync).toHaveBeenLastCalledWith(CURRENT_GEAR);
	});

	it('skips the combined request when no card has two upgrades', async () => {
		const host = dropsHost();
		setDropsCombinedGain(host.player, true);
		vi.mocked(runCoreBulkSim).mockResolvedValue({ ...CORE_RESULT, topGearResults: [upgrade(CHEST_GEAR, 50)] } as never);

		await runBulkBatch(host);

		expect(calls()).toHaveLength(1);
		expect(bulkState(host.player).dropsCombined).toBeNull();
		expect(bulkProgress(host.player)).toMatchObject({ current: 1000, total: 1000 });
	});
});

describe('the Drops count', () => {
	const sentItems = (host: IndividualSimHost<any>) =>
		vi
			.mocked(host.sim.getBulkCombinationCount)
			.mock.calls.at(-1)![0]
			.items.map(spec => spec.id);

	// The batch's settings as stored, so `initBulk` loads them. It reseeds the slice.
	const initedHost = async (mode: BulkMode) => {
		const host = batchHost({ mode });
		setBulkMode(host.player, mode);
		setDropsSources(host.player, [DRAKKISATH]);
		initBulk(host);
		await vi.waitFor(() => expect(bulkState(host.player).dropsSources).toEqual([DRAKKISATH]));
		return host;
	};

	it('counts the Drops settings in Drops and Gear’s in Gear, recounting on a switch', async () => {
		const host = await initedHost('drops');
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102]));
		expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.at(-1)![0].singleChange).toBe(true);

		setBulkMode(host.player, 'gear');
		await vi.waitFor(() => expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.at(-1)![0].singleChange).toBe(false));

		setBulkMode(host.player, 'drops');
		await vi.waitFor(() => expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.at(-1)![0].singleChange).toBe(true));
	});

	it('keeps the stored Drops selection when a setting changes before the sim is ready', () => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, [DRAKKISATH]);
		initBulk(host);

		setDropsCombinedGain(host.player, true);

		expect(loadStoredBulkDropsSettings(host.player)).toMatchObject({ dropsSources: [DRAKKISATH], dropsCombinedGain: true });
	});

	it('loads the stored Drops filters, and counts the items they hide', async () => {
		const host = batchHost({ mode: 'drops' });
		setBulkMode(host.player, 'drops');
		setDropsSources(host.player, [DRAKKISATH]);
		const hidesEverything = DatabaseFilters.create({ maxIlvl: 1 });
		setDropsFilters(host.player, hidesEverything);

		initBulk(host);

		await vi.waitFor(() => expect(bulkState(host.player).dropsFilters).toEqual(hidesEverything));
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102]));
	});

	it('recounts Drops with the enchants of a preset ticked in Gear', async () => {
		const host = await initedHost('drops');
		saveEnchantPreset(host.player, { name: 'Agility', slots: [{ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY.effectId] }] });
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102]));

		setEnchantPresetChecked(host.player, 'Agility', true);

		await vi.waitFor(() =>
			expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.at(-1)![0].enchants).toEqual([
				BulkEnchantSlotOptions.create({ slot: ItemSlot.ItemSlotBack, effectIds: [CLOAK_AGILITY.effectId] }),
			]),
		);
	});

	it('loads the stored Drops target, and recounts when it changes', async () => {
		const host = batchHost({ mode: 'drops' });
		setBulkMode(host.player, 'drops');
		setDropsTarget(host.player, 0.35);
		initBulk(host);
		await vi.waitFor(() => expect(bulkState(host.player)).toMatchObject({ dropsTarget: 0.35, combinationsPending: false }));
		const counted = vi.mocked(host.sim.getBulkCombinationCount).mock.calls.length;

		setDropsTarget(host.player, 0.5);

		await vi.waitFor(() => expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.length).toBeGreaterThan(counted));
	});

	it('recounts Drops when the phase, the race or the gear changes, whatever the gear picker’s level filters', async () => {
		const host = await initedHost('drops');
		const { store } = host.player.sim;
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102]));

		// The drop items have item level 80, above this Max ilvl, and are sent all the same.
		patchSlice(store, 'sim', { filters: DatabaseFilters.create({ maxIlvl: 1 }) });
		patchSlice(store, 'sim', { phase: ContentPhase.ContentPhaseUnknown });
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102, 103]));

		patchKeyed(store, 'players', host.player.storeKey, { race: Race.RaceOrc }, ['race']);
		expect(host.player.getFaction()).toBe(Faction.Horde);
		await vi.waitFor(() => expect(sentItems(host)).toEqual([102, 103, 104]));

		// The chest goes on: worn, it is no longer sent.
		Object.assign(host.player, { getGear: () => new Gear({ [ItemSlot.ItemSlotBack]: cloak(), [ItemSlot.ItemSlotChest]: chest() }) });
		patchKeyed(store, 'players', host.player.storeKey, {}, ['gear']);
		await vi.waitFor(() => expect(sentItems(host)).toEqual([103, 104]));
	});
});

describe('the Drops cache', () => {
	let restoreRelease: () => void;

	beforeEach(() => {
		vi.mocked(runCoreBulkSim).mockReset();
		vi.spyOn(console, 'error').mockImplementation(() => {});
		cachedRows.clear();
		vi.stubEnv('PROD', true);
		vi.stubEnv('MODE', 'production');
		restoreRelease = withRelease(RELEASE);
	});

	afterEach(() => {
		restoreRelease();
		vi.unstubAllEnvs();
	});

	const wearing = (slot: ItemSlot, id: number, type: ItemType) =>
		new Gear({ ...CURRENT_GEAR.asMap(), [slot]: makeEquippedItem({ item: { id, type, unique: false } }) });
	const CHEST_GEAR = wearing(ItemSlot.ItemSlotChest, 102, ItemType.ItemTypeChest);
	const RING_GEAR = wearing(ItemSlot.ItemSlotFinger1, 103, ItemType.ItemTypeFinger);
	const CHEST_ROW = {
		gear: CHEST_GEAR,
		dpsMetrics: { avg: 1050, stdev: 4, aggregatorData: { n: 300, sumSq: 9 } },
		pairedErrorToBaseline: 1,
		tieGroup: 1,
		pairedDiffToBaseline: 48,
		otherMetrics: [
			BulkMetricResult.create({
				metric: PrecisionMetric.PrecisionMetricTps,
				distribution: { avg: 2100, stdev: 8, aggregatorData: { n: 300, sumSq: 16 } },
				pairedErrorToBaseline: 2,
				pairedDiffToBaseline: 90,
			}),
		],
	};
	const RING_ROW = {
		gear: RING_GEAR,
		dpsMetrics: { avg: 990, stdev: 6, aggregatorData: { n: 80, sumSq: 4 } },
		pairedErrorToBaseline: 3,
		tieGroup: 2,
		pairedDiffToBaseline: -11,
	};

	// The sim's request reads the encounter, the target and the settings it is given, on one seed and a fresh request id
	// each time.
	const cacheHost = () => {
		const host = batchHost({ mode: 'drops' });
		setDropsSources(host.player, [DRAKKISATH]);
		const known = [CURRENT_GEAR, CHEST_GEAR, RING_GEAR];
		Object.assign(host.sim, {
			db: {
				getAllPresetTargets: () => [],
				lookupEquipmentSpec: (spec: EquipmentSpec) => known.find(gear => getGearIdentityKey(gear.asSpec()) === getGearIdentityKey(spec)),
			},
			makeBulkSimRequest: (bulkSettings: BulkSettings, overrides: BulkSimOverrides) =>
				BulkSimRequest.create({
					requestId: `${Math.random()}`,
					baseRequest: RaidSimRequest.create({
						raid: { parties: [{ players: [{ equipment: CURRENT_GEAR.asSpec() }] }] },
						encounter: overrides.encounter,
						simOptions: { randomSeed: 7n, precision: { targetErrorPct: overrides.targetErrorPct } },
					}),
					bulkSettings,
					topResults: overrides.topResults ?? 0,
				}),
			getBulkCombinationCount: vi.fn(async (settings: BulkSettings) => ({ combinations: settings.items.length })),
		});
		return host;
	};
	// The Unknown phase lists the ring beside the chest.
	const listRing = (host: IndividualSimHost<any>) => patchSlice(host.player.sim.store, 'sim', { phase: ContentPhase.ContentPhaseUnknown });
	const rows = (host: IndividualSimHost<any>) => bulkState(host.player).dropsResults![0].results.chains.flat();
	const rowOf = (host: IndividualSimHost<any>, gear: Gear) =>
		rows(host).find(row => getGearIdentityKey(row.gear.asSpec()) === getGearIdentityKey(gear.asSpec()));

	it('sims only the selected items it holds no rows for, and ranks the held rows with their own numbers and no tie to another run’s rows', async () => {
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockResolvedValueOnce({ ...CORE_RESULT, topGearResults: [CHEST_ROW] } as never);
		await runBulkBatch(host);
		listRing(host);
		vi.mocked(runCoreBulkSim).mockResolvedValueOnce({ ...CORE_RESULT, topGearResults: [RING_ROW] } as never);

		await runBulkBatch(host);

		expect(calls()[1][2].items.map(spec => spec.id)).toEqual([103]);
		expect(calls()[1][3]).toEqual({ encounter: CURRENT, rankToBaseline: true, targetErrorPct: ROUND_DEFAULT_TARGET_ERROR_PCT, rankingMetric: DPS });
		expect(rows(host)).toHaveLength(3);
		const chest = rowOf(host, CHEST_GEAR)!;
		expect(chest).toMatchObject({ pairedErrorToBaseline: 1, pairedDiffToBaseline: 48 });
		expect(chest.dpsMetrics).toMatchObject({ avg: 1050, stdev: 4, aggregatorData: { n: 300, sumSq: 9 } });
		expect(chest.otherMetrics).toEqual(CHEST_ROW.otherMetrics);
		expect(chest.tieGroup).toBeUndefined();
		expect(rowOf(host, RING_GEAR)!.tieGroup).toBe(2);
	});

	it('sims the baseline alone on an empty candidate list when it holds every selected item, keeping the held rows', async () => {
		const host = cacheHost();
		listRing(host);
		vi.mocked(runCoreBulkSim).mockResolvedValueOnce({ ...CORE_RESULT, topGearResults: [CHEST_ROW, RING_ROW] } as never);
		await runBulkBatch(host);
		vi.mocked(runCoreBulkSim).mockResolvedValueOnce({ ...CORE_RESULT, referenceDpsMetrics: { avg: 1001, stdev: 1 } } as never);

		await runBulkBatch(host);

		expect(calls()[1][2].items).toEqual([]);
		expect(calls()[1][3]).toEqual({
			encounter: CURRENT,
			rankToBaseline: true,
			targetErrorPct: ROUND_DEFAULT_TARGET_ERROR_PCT,
			candidates: [],
			rankingMetric: DPS,
		});
		expect(bulkState(host.player).dropsResults![0].results.originalGearResults.dpsMetrics.avg).toBe(1001);
		expect(rowOf(host, RING_GEAR)).toMatchObject({ pairedDiffToBaseline: -11 });
		expect(rowOf(host, CHEST_GEAR)!.dpsMetrics.avg).toBe(1050);
	});

	it('holds a selected item that made no candidate, so it is not sent again', async () => {
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);
		await runBulkBatch(host);

		await runBulkBatch(host);

		expect(calls()[1][3].candidates).toEqual([]);
	});

	it('sims every selected item again on another encounter or another enchant pool', async () => {
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue({ ...CORE_RESULT, topGearResults: [CHEST_ROW] } as never);
		await runBulkBatch(host);

		host.sim.encounter.toProto = () => Encounter.clone(COUNCIL);
		await runBulkBatch(host);
		host.sim.encounter.toProto = () => Encounter.clone(CURRENT);
		setEnchantPresetChecked(host.player, 'Agility', true);
		await runBulkBatch(host);

		expect(calls().map(call => call[2].items.map(spec => spec.id))).toEqual([[102], [102], [102]]);
	});

	it('sims a random-suffix item again once the EP weights pick another suffix for it', async () => {
		const host = cacheHost();
		const suffixes = [ItemRandomSuffix.create({ id: 1, name: 'of the Monkey' }), ItemRandomSuffix.create({ id: 2, name: 'of the Bear' })];
		let best = suffixes[0];
		Object.assign(host.player, { getBestRandomSuffix: () => best });
		Object.assign(host.player.sim.db, {
			getAllItems: () => [...DROP_ITEMS, dropItem(105, ItemType.ItemTypeLegs, { randomSuffixOptions: [1, 2] })],
			getRandomSuffixById: (id: number) => suffixes.find(suffix => suffix.id === id),
		});
		vi.mocked(runCoreBulkSim).mockResolvedValue(CORE_RESULT as never);
		await runBulkBatch(host);
		await runBulkBatch(host);
		best = suffixes[1];

		await runBulkBatch(host);

		expect(calls().map(call => call[2].items)).toEqual([
			[ItemSpec.create({ id: 102 }), ItemSpec.create({ id: 105, randomSuffix: 1 })],
			[],
			[ItemSpec.create({ id: 105, randomSuffix: 2 })],
		]);
	});

	it('sims every selected item again at another Drops target', async () => {
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue({ ...CORE_RESULT, topGearResults: [CHEST_ROW] } as never);
		await runBulkBatch(host);

		setDropsTarget(host.player, 0.35);
		await runBulkBatch(host);

		expect(calls().map(call => call[2].items.map(spec => spec.id))).toEqual([[102], [102]]);
	});

	it('builds the Combined gain sets from the held rows, and sends and stores the Combined gain request past the cache', async () => {
		const host = cacheHost();
		listRing(host);
		setDropsCombinedGain(host.player, true);
		const ringUpgrade = { ...RING_ROW, dpsMetrics: { ...RING_ROW.dpsMetrics, avg: 1030 }, pairedDiffToBaseline: 30 };
		const combinedResult = async (_context: unknown, _signal: unknown, _settings: unknown, overrides: BulkSimOverrides) => ({
			...CORE_RESULT,
			topGearResults: (overrides.candidates ?? []).map(gear => ({
				gear,
				dpsMetrics: { avg: 1100, stdev: 1 },
				pairedErrorToBaseline: 1,
				pairedDiffToBaseline: 70,
			})),
		});
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce({ ...CORE_RESULT, topGearResults: [CHEST_ROW, ringUpgrade] } as never)
			.mockImplementationOnce(combinedResult as never);
		await runBulkBatch(host);
		const stored = [...cachedRows.keys()];
		vi.mocked(runCoreBulkSim)
			.mockResolvedValueOnce(CORE_RESULT as never)
			.mockImplementationOnce(combinedResult as never);

		await runBulkBatch(host);

		// Each run's Drops request, the second with every selected item held, then its Combined gain request with its
		// one set.
		expect(calls().map(call => call[3].candidates?.length)).toEqual([undefined, 1, 0, 1]);
		expect(calls()[3][2]).toEqual(BulkSettings.create());
		expect(bulkState(host.player).dropsCombined!.get(DRAKKISATH)).toMatchObject({ itemIds: [102, 103], gain: 70 });
		expect(stored).toHaveLength(2);
		expect([...cachedRows.keys()]).toEqual(stored);
	});

	it.each([
		['on', true],
		['off', false],
	])('leaves the count’s key equal to the run’s key after a run, with the cache %s', async (_, on) => {
		if (!on) vi.stubEnv('PROD', false);
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockResolvedValue({ ...CORE_RESULT, topGearResults: [CHEST_ROW] } as never);

		await runBulkBatch(host);

		const { dropsRunKey, dropsCurrentKey } = bulkState(host.player);
		expect(dropsRunKey).not.toBeNull();
		expect(dropsCurrentKey).toBe(dropsRunKey);
	});

	it('stores nothing from a cancelled or failed run', async () => {
		const host = cacheHost();
		vi.mocked(runCoreBulkSim).mockImplementationOnce(async () => {
			await cancelBulkBatch(host);
			throw new Error('Bulk Sim Aborted');
		});
		await runBulkBatch(host);
		vi.mocked(runCoreBulkSim).mockRejectedValueOnce(new Error('boom'));
		await runBulkBatch(host);

		expect(cachedRows.size).toBe(0);
	});

	it('counts the candidates it holds no rows for apart from the rows it holds, and runs with every selected item held while it holds a row', async () => {
		const host = cacheHost();
		listRing(host);
		vi.mocked(runCoreBulkSim).mockResolvedValue({ ...CORE_RESULT, topGearResults: [CHEST_ROW] } as never);
		await refreshBulkCombinations(host);
		expect(bulkState(host.player)).toMatchObject({ combinations: 2, dropsCached: 0 });

		await runBulkBatch(host);

		expect(vi.mocked(host.sim.getBulkCombinationCount).mock.calls.at(-1)![0].items).toEqual([]);
		// The ring made no candidate: held with no rows, it counts as neither.
		expect(bulkState(host.player)).toMatchObject({ combinations: 0, dropsCached: 1 });
		expect(canRunDropsBatch(bulkState(host.player), 2, 100, 1_000_000)).toBe(true);
		patchBulkState(host.player, { dropsCached: 0 });
		expect(canRunDropsBatch(bulkState(host.player), 2, 100, 1_000_000)).toBe(false);
	});
});
