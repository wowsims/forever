// The per-page Zustand store for sim state. One Sim = one store. Facade classes
// (Sim/Raid/Encounter/Player) write it via store.setState(...), and consumers
// subscribe through the helpers in subscriptions.ts. A slice absent from this
// file still lives in its class.
import type { PlayerStats, PrecisionMetric, ScoreWeights } from '@generated/proto/api';
import { Debuffs, IndividualBuffs, PartyBuffs, RaidBuffs } from '@generated/proto/buffs';
import {
	AreaType,
	ConsumesSpec,
	Faction,
	HealingModel,
	type ItemSlot,
	type ItemSpec,
	Target as TargetProto,
	UnitReference,
	type WeaponSkillValue,
	type WeaponType,
} from '@generated/proto/common';
import { type BulkBuildBundle, type BulkEnchantPreset, type BulkEncounterRef, DatabaseFilters, HealingSimSettings } from '@generated/proto/ui';
import { subscribeWithSelector } from 'zustand/middleware';
import { createStore } from 'zustand/vanilla';

import type { BulkSimItemSlot } from '../bulk/constants_auto_gen';
import type { BulkDropsCombined, BulkEncounterResults, BulkPickerEntry } from '../bulk/types';
import { ENCOUNTER_DEFAULTS } from '../constants/encounter';
import { CURRENT_PHASE } from '../constants/other';
import type { EquippedItem } from '../proto/equipped_item';
import type { Gear, ItemSwapGear } from '../proto/gear';
import type { StatCap, Stats, UnitStat } from '../proto/stats';
import { ROUND_DEFAULT_TARGET_ERROR_PCT } from '../wasm/rounds_constants_auto_gen';

// Presentation flags (owned by UISettings).
export interface UISlice {
	showDamageMetrics: boolean;
	showThreatMetrics: boolean;
	showHealingMetrics: boolean;
	showExperimental: boolean;
	showPowerTools: boolean;
	/** Tooltips show the game files' base values instead of the player's. */
	staticTooltips: boolean;
	wasmConcurrency: number;
	showQuickSwap: boolean;
	showEPValues: boolean;
	language: string;
}

// Encounter settings (owned by Encounter). `targets` is replace-on-write, so
// subscribers can use reference equality.
export interface EncounterSlice {
	duration: number;
	durationVariation: number;
	executeProportion20: number;
	executeProportion35: number;
	areaTypes: Array<AreaType>;
	zoneId: number;
	timeOfDay: AreaType;
	season: AreaType;
	inWater: boolean;
	targets: Array<TargetProto>;
}

// Raid-wide settings (owned by Raid, with partyBuffs entries owned by each Party).
// Protos are replace-on-write (setters store clones), so subscribers use
// reference equality.
export interface RaidSlice {
	buffs: RaidBuffs;
	debuffs: Debuffs;
	tanks: Array<UnitReference>;
	targetDummies: number;
	healingSettings: HealingSimSettings;
	numActiveParties: number;
	// One entry per party. The length equals MAX_NUM_PARTIES (5).
	partyBuffs: Array<PartyBuffs>;
	// Player storeKeys per party slot (5×5), null = empty. Replace-on-write
	// (outer and inner arrays) so party/raid composition selectors can use
	// reference equality. The Party↔Player object graph stays class-side.
	composition: Array<Array<number | null>>;
}

// Domain-level sim settings (owned by Sim).
export interface SimSettingsSlice {
	iterations: number;
	precisionMode: PrecisionMode;
	target: number; // The 95% ± of the run's metric to reach, in percent of its average.
	maxIterationMultiplier: number; // Caps a Target ± run at this many thousand iterations. A 0 means no cap.
	phase: number;
	faction: Faction;
	fixedRngSeed: number;
	filters: DatabaseFilters;
	// Seed of the last sim run, written unconditionally per run, so
	// subscribers watch the version counter, not the value.
	lastUsedRngSeed: number;
	lastUsedRngSeedVersion: number;
	// Bumped when any unit's metadata (spells/auras) changed after a compute-stats round trip.
	metadataVersion: number;
}

// Per-player settings. Values are the source of truth. The parallel `v`
// version counters are what subscribers watch: a setter bumps a field's
// version exactly when it counts as a change, so notification semantics
// survive reference-identity quirks (unconditional setters, forceUpdate).
export interface PlayerSlice {
	name: string;
	race: number;
	profession1: number;
	profession2: number;
	prof1Rank: number;
	prof2Rank: number;
	buffs: IndividualBuffs;
	consumables: ConsumesSpec;
	bonusStats: Stats;
	gear: Gear;
	talentsString: string;
	// Per-spec proto. The generic is only known on Player<SpecType>.
	specOptions: unknown;
	reactionTime: number;
	// Above reactionTime, each reaction the sim draws lies between the two. A 0 keeps every one at reactionTime.
	reactionTimeMax: number;
	channelClipDelay: number;
	// Above channelClipDelay, each channel's clip delay is drawn between the two. A 0 keeps every one at channelClipDelay.
	channelClipDelayMax: number;
	inFrontOfTarget: boolean;
	distanceFromTarget: number;
	// Only the skills not at the maximum for the level are listed, and a missing skill is at the maximum.
	weaponSkills: Array<WeaponSkillValue>;
	healingModel: HealingModel;
	epWeights: Stats;
	epRatios: Array<number>;
	currentStats: PlayerStats;
	// Item-swap settings (facade: ItemSwapSettings).
	itemSwapEnabled: boolean;
	itemSwapGear: ItemSwapGear;
	itemSwapBonusStats: Stats;
	// Stat-weight reference stats (persisted in the settings envelope).
	dpsRefStat: number | undefined;
	healRefStat: number | undefined;
	tankRefStat: number | undefined;
	v: Record<PlayerField, number>;
}

export const PLAYER_FIELDS = [
	'name',
	'race',
	'profession1',
	'profession2',
	'prof1Rank',
	'prof2Rank',
	'buffs',
	'consumables',
	'bonusStats',
	'gear',
	'talentsString',
	'specOptions',
	'reactionTime',
	'reactionTimeMax',
	'channelClipDelay',
	'channelClipDelayMax',
	'inFrontOfTarget',
	'distanceFromTarget',
	'weaponSkills',
	'healingModel',
	'epWeights',
	'epRatios',
	'currentStats',
	// Counter-only fields: the value stays class-side (aplRotation) or is
	// spread over several fields (itemSwap*, *RefStat). The counter is what
	// subscribers watch.
	'rotation',
	'itemSwap',
	'epRefStat',
] as const;
export type PlayerField = (typeof PLAYER_FIELDS)[number];

// Gear-optimizer settings, one slice per player (keyed by storeKey).
export const REFORGE_FIELDS = [
	'statCaps',
	'useCustomEPValues',
	'useSoftCapBreakpoints',
	'softCapBreakpoints',
	'breakpointLimits',
	'freezeItemSlots',
	'useEnchantPresets',
] as const;
export type ReforgeField = (typeof REFORGE_FIELDS)[number];

export interface ReforgeSlice {
	statCaps: Stats;
	breakpointLimits: Stats;
	useCustomEPValues: boolean;
	useSoftCapBreakpoints: boolean;
	softCapBreakpoints: Array<StatCap>;
	freezeItemSlots: boolean;
	frozenItemSlots: Array<number>;
	useEnchantPresets: boolean;
	// Written silently by the optimizer (no counter).
	undershootCaps: Stats;
	v: Record<ReforgeField, number>;
}

// A fixed iteration count, or simulating the run, each EP stat or each sweep step until its ± reaches a target.
export type PrecisionMode = 'iterations' | 'target';

// Stat-weight modal settings, one slice per player (keyed by storeKey).
export interface StatWeightsSlice {
	excludedStats: Array<number>;
	excludedPseudoStats: Array<number>;
	precisionMode: PrecisionMode;
	iterations: number; // 0 runs the global sim iteration count.
	target: number; // The 90% ± of each EP to reach.
	maxIterationMultiplier: number; // Caps a stat's iterations, both sides together, at this many thousand. A 0 means no cap.
	v: { settings: number };
}

// The metrics a stat sweep records at every step.
export type StatSweepMetric = 'dps' | 'hps' | 'tps' | 'dtps' | 'tmi';

// Stat sweep settings, one slice per player (keyed by storeKey).
export interface StatSweepSlice {
	stats: UnitStat[] | null; // null, or only ones the spec does not offer, means the first one offered, and [] means none.
	range: number; // In percent.
	step: number; // In percent.
	metric: StatSweepMetric; // Plotted when offered, else DPS. A run's Target ± follows the one plotted when it starts.
	showSpread: boolean; // Shades ± 1 standard deviation around each line.
	precisionMode: PrecisionMode;
	iterations: number; // 0 runs the global sim iteration count.
	target: number; // In the units of the run's metric.
	maxIterationMultiplier: number; // Caps a step's iterations at this many thousand. A 0 means no cap.
	v: { settings: number };
}

// Gear runs the current encounter and talents alone. Drops runs each selected item from the selected sources on its own,
// kept when it beats the worn gear. Builds runs the ticked bundles on the ticked encounters.
export const BULK_MODES = ['drops', 'gear', 'builds'] as const;
export type BulkMode = (typeof BULK_MODES)[number];

// Drops lists its results by the sources the items drop from, or by the items.
export const BULK_DROPS_VIEWS = ['sources', 'items'] as const;
export type BulkDropsView = (typeof BULK_DROPS_VIEWS)[number];

// How the Sources view orders its cards. `combined` reads the Combined gain and is offered only with it.
export const BULK_DROPS_ORDERS = ['recommended', 'gain', 'upgrades', 'zone', 'combined'] as const;
export type BulkDropsOrder = (typeof BULK_DROPS_ORDERS)[number];

// How the Items view orders its rows: by gain alone, or in a section per slot group.
export const BULK_DROPS_ITEM_ORDERS = ['gain', 'slot'] as const;
export type BulkDropsItemOrder = (typeof BULK_DROPS_ITEM_ORDERS)[number];

// Bulk (batch) sim tab, one slice per player. The autosave and the combination
// count react to the `v` counters, never to the entry: the run fields are
// written without a bump because the combination count writes them itself.
export interface BulkSlice {
	// A removed item leaves a null, so the picker entries' indexes never shift.
	items: ReadonlyArray<ItemSpec | null>;
	pickerGroups: ReadonlyMap<BulkSimItemSlot, readonly BulkPickerEntry[]>;
	frozenItems: ReadonlyMap<BulkSimItemSlot, EquippedItem | null>;
	frozenWeaponSlot: ItemSlot.ItemSlotMainHand | ItemSlot.ItemSlotOffHand | undefined;
	weaponTypeFilters: ReadonlyMap<ItemSlot.ItemSlotMainHand | ItemSlot.ItemSlotOffHand, WeaponType[]>;
	enchantPresets: readonly BulkEnchantPreset[];
	// The names of the enchant presets Builds mode runs every gear set with, in list order, not the Gear mode's checked
	// ones.
	buildEnchantPresets: readonly string[];
	// The bundles Builds mode lists below the Current bundle, in list order.
	bundles: readonly BulkBuildBundle[];
	// Whether the Current bundle runs. Unticked, each encounter's best row stands as the reference.
	currentBundleChecked: boolean;
	// The checked encounters Builds mode runs, in list order. The current one, read live, is checked by its empty-name
	// ref.
	encounters: readonly BulkEncounterRef[];
	// The leaf keys of the sources Drops has selected, sorted. A key stays when the tree does not list its node.
	dropsSources: readonly string[];
	// The ids of the items under the selected sources that Drops has deselected, sorted.
	dropsExcluded: readonly number[];
	dropsView: BulkDropsView;
	dropsOrder: BulkDropsOrder;
	dropsItemOrder: BulkDropsItemOrder;
	// Whether the Items view leaves out the clear downgrades.
	dropsHideDowngrades: boolean;
	// What the Drops items dialog shows, never what runs. Null until set, which reads as the class's defaults.
	dropsFilters: DatabaseFilters | null;
	// Whether a Drops run sims each source card's upgrades together once the single items are done.
	dropsCombinedGain: boolean;
	// The Target ± in percent a Drops run takes while power tools are on. Without them it takes the default.
	dropsTarget: number;
	// The metric a Drops run ranks on while the display settings offer it. Otherwise it ranks on DPS.
	dropsMetric: PrecisionMetric;
	// Picked in the top navigation. Drops is no power tool, and Builds counts only with power tools on.
	mode: BulkMode;
	// How many results each mode ranks per encounter while power tools are on. A 0 is All. Without power tools Gear ranks 5.
	gearTopResults: number;
	buildsTopResults: number;
	// The metric Gear and Builds each rank on while the display settings offer it. Otherwise they rank on DPS.
	gearMetric: PrecisionMetric;
	buildsMetric: PrecisionMetric;
	// The Score's mix in every mode and in the single sim: the custom weights and the slider's, each null until the player
	// changes it, and whether the custom ones are picked, which counts while power tools are on (`activeScoreWeights`).
	scoreWeights: ScoreWeights | null;
	scoreSlider: ScoreWeights | null;
	scoreCustom: boolean;
	// Whether the single sim shows the Score and its Target ± follows it, for a tank while power tools are on.
	singleScore: boolean;
	// The count request's answer: in Drops the candidates the cache does not hold, otherwise Gear's combinations, the
	// current gear among them, which Builds does not read.
	combinations: number;
	// Why the selection gives no combination (the engine's reason), or null when it gives some.
	combinationsError: string | null;
	combinationsPending: boolean;
	// How many Drops candidate rows the cache holds under the request as it stands. `combinations` counts the uncached rest.
	dropsCached: number;
	isRunning: boolean;
	// One per finished encounter of each mode's last run, the current one first.
	gearResults: readonly BulkEncounterResults[] | null;
	dropsResults: readonly BulkEncounterResults[] | null;
	buildsResults: readonly BulkEncounterResults[] | null;
	// The gear the last batch started from. The set-bonus feasibility check judges against it, not
	// against the candidate gear a run swaps in and out of the player.
	runGear: Gear | null;
	// The selected leaf keys the last Drops run started with. Its source cards group by these, not by the tree as it
	// is now.
	dropsRunSources: readonly string[];
	// The items the last Drops run selected, by ascending id, each with the random suffix it sent. Its results read as
	// out of date once the selection differs.
	dropsRunSelected: readonly ItemSpec[];
	// The key of the last Drops run's request as it started, null when none could be built. Its results read as out of
	// date once `dropsCurrentKey` differs.
	dropsRunKey: string | null;
	// The key of the Drops request as it stands, which the Drops count keeps, null when none could be built.
	dropsCurrentKey: string | null;
	// The side the last Drops run started on. Its item lookup filters by it, not by the race as it is now.
	dropsRunFaction: Faction;
	// The last Drops run's combined sets by source card key, or null when the run simmed none.
	dropsCombined: ReadonlyMap<string, BulkDropsCombined> | null;
	v: { settings: number; items: number };
}

// One user-visible operation, not one worker request: the combustion calculator
// issues ten requests under one bar and one stop button. The values are in-memory store keys only,
// so they are free to change.
export enum SimRunKind {
	IndividualSim = 'individual-sim',
	BulkSim = 'bulk-sim',
	StatWeights = 'stat-weights',
	StatSweep = 'stat-sweep',
	ReforgeOptimize = 'reforge-optimize',
}

export const SIM_RUN_KINDS: ReadonlyArray<SimRunKind> = Object.values(SimRunKind);

export interface RunSlice {
	isRunning: boolean;
	isAborting: boolean;
}

export interface SimState {
	runs: Record<SimRunKind, RunSlice>;
	reforge: { [storeKey: number]: ReforgeSlice };
	statWeights: { [storeKey: number]: StatWeightsSlice };
	statSweep: { [storeKey: number]: StatSweepSlice };
	bulk: { [storeKey: number]: BulkSlice };
	sim: SimSettingsSlice;
	ui: UISlice;
	encounter: EncounterSlice;
	raid: RaidSlice;
	players: { [storeKey: number]: PlayerSlice };
}

const initialState = (): SimState => ({
	runs: Object.fromEntries(SIM_RUN_KINDS.map(kind => [kind, { isRunning: false, isAborting: false }])) as Record<SimRunKind, RunSlice>,
	sim: {
		iterations: 12500,
		precisionMode: 'target',
		target: ROUND_DEFAULT_TARGET_ERROR_PCT,
		maxIterationMultiplier: 0,
		phase: CURRENT_PHASE,
		faction: Faction.Alliance,
		fixedRngSeed: 0,
		filters: DatabaseFilters.create({ oneHandedWeapons: true, twoHandedWeapons: true }),
		lastUsedRngSeed: 0,
		lastUsedRngSeedVersion: 0,
		metadataVersion: 0,
	},
	ui: {
		showDamageMetrics: true,
		showThreatMetrics: false,
		showHealingMetrics: false,
		showExperimental: false,
		showPowerTools: false,
		staticTooltips: false,
		wasmConcurrency: 0,
		showQuickSwap: true,
		showEPValues: false,
		language: '',
	},
	raid: {
		buffs: RaidBuffs.create(),
		debuffs: Debuffs.create(),
		tanks: [],
		targetDummies: 0,
		healingSettings: HealingSimSettings.create({ groupSize: 10 }),
		numActiveParties: 5,
		// 5 = MAX_NUM_PARTIES (raid.ts), not imported to avoid a module cycle.
		partyBuffs: Array.from({ length: 5 }, () => PartyBuffs.create()),
		composition: Array.from({ length: 5 }, () => Array.from({ length: 5 }, () => null)),
	},
	// Targets are seeded empty to avoid importing encounter.ts (cycle), and the
	// Encounter constructor writes the default target on construction.
	encounter: {
		...ENCOUNTER_DEFAULTS,
		areaTypes: [],
		zoneId: 0,
		timeOfDay: AreaType.AreaTypeUnknown,
		season: AreaType.AreaTypeUnknown,
		inWater: false,
		targets: [],
	},
	players: {},
	reforge: {},
	statWeights: {},
	statSweep: {},
	bulk: {},
});

export type SimStore = ReturnType<typeof createSimStore>;

export function createSimStore() {
	return createStore<SimState>()(subscribeWithSelector(() => initialState()));
}

// ---------------------------------------------------------------------------
// Write helpers shared by the facades. Every logical change is ONE setState so
// subscribers see it once.

// A one-slice state update. Computed keys widen to `{ [x: string]: ... }`, so the
// cast back to Partial<SimState> is unavoidable.
function sliceUpdate<N extends keyof SimState>(slice: N, value: SimState[N]): Partial<SimState> {
	return { [slice]: value } as Partial<SimState>;
}

export function patchRun(store: SimStore, kind: SimRunKind, patch: Partial<RunSlice>) {
	store.setState(s => ({ runs: { ...s.runs, [kind]: { ...s.runs[kind], ...patch } } }));
}

type UnkeyedSlice = 'sim' | 'ui' | 'encounter' | 'raid';
export function patchSlice<N extends UnkeyedSlice>(store: SimStore, slice: N, patch: Partial<SimState[N]>) {
	store.setState(s => sliceUpdate(slice, { ...s[slice], ...patch }));
}

// The slices keyed by a player's storeKey.
export const KEYED_SLICES = ['players', 'reforge', 'statWeights', 'statSweep', 'bulk'] as const;
type KeyedSlice = (typeof KEYED_SLICES)[number];
type KeyedEntry<N extends KeyedSlice> = SimState[N][number];
type Versions<N extends KeyedSlice> = KeyedEntry<N>['v'];

export function zeroVersions<F extends string>(fields: ReadonlyArray<F>): Record<F, number> {
	return Object.fromEntries(fields.map(f => [f, 0])) as Record<F, number>;
}

// A copy of `v` with each named counter incremented.
function bumpVersions<N extends KeyedSlice>(v: Versions<N>, bumps: ReadonlyArray<keyof Versions<N>>): Versions<N> {
	const next = { ...v } as Record<string, number>;
	for (const f of bumps) next[f as string] = (next[f as string] ?? 0) + 1;
	return next as Versions<N>;
}

// Seeds store[slice][key] (initialization, not a change).
export function seedKeyed<N extends KeyedSlice>(store: SimStore, slice: N, key: number, entry: KeyedEntry<N>) {
	store.setState(s => sliceUpdate(slice, { ...s[slice], [key]: entry }));
}

// Writes `patch` into store[slice][key] and bumps the given version counters.
// A bump with an empty patch notifies without a value change, and a patch with no
// bumps is a silent write.
export function patchKeyed<N extends KeyedSlice>(
	store: SimStore,
	slice: N,
	key: number,
	patch: Partial<Omit<KeyedEntry<N>, 'v'>>,
	bumps: ReadonlyArray<keyof Versions<N>> = [],
) {
	store.setState(s => {
		const cur = s[slice][key] as KeyedEntry<N> | undefined;
		// The entry is gone (deleteKeyed ran for a disposed player). A late write from an
		// in-flight callback must be a no-op. Returning the current state object unchanged
		// makes Zustand skip the notification entirely.
		if (!cur) return s;
		return sliceUpdate(slice, { ...s[slice], [key]: { ...cur, ...patch, v: bumpVersions<N>(cur.v, bumps) } });
	});
}

// Removes a player's entries from every keyed slice (Player.dispose).
export function deleteKeyed(store: SimStore, key: number) {
	store.setState(s =>
		KEYED_SLICES.reduce<Partial<SimState>>((out, slice) => {
			const { [key]: _removed, ...rest } = s[slice];
			return Object.assign(out, sliceUpdate(slice, rest));
		}, {}),
	);
}
