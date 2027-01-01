import {
	AuraStats as AuraStatsProto,
	type MeleeCritCapInfo,
	Player as PlayerProto,
	PlayerStats,
	SpellStats as SpellStatsProto,
	StatWeightsResult,
	UnitMetadata as UnitMetadataProto,
} from '@generated/proto/api';
import { APLRotation, APLRotation_Type as APLRotationType, SimpleRotation } from '@generated/proto/apl';
import { IndividualBuffs } from '@generated/proto/buffs';
import {
	Class,
	ConsumesSpec,
	Cooldowns,
	Faction,
	HandType,
	HealingModel,
	ItemRandomSuffix,
	ItemSlot,
	Profession,
	PseudoStat,
	Race,
	Spec,
	Stat,
	Target,
	UnitReference,
	UnitStats,
	WeaponSkill,
	WeaponSkillValue,
} from '@generated/proto/common';
import { SimDatabase } from '@generated/proto/db';
import {
	DatabaseFilters,
	DungeonDifficulty,
	FactionFilter,
	SourceFilterOption,
	UIEnchant as Enchant,
	UIItem as Item,
	UIItem_FactionRestriction,
	UIItemSource as ItemSource,
} from '@generated/proto/ui';

import * as Mechanics from '../constants/mechanics';
import { CURRENT_API_VERSION } from '../constants/other';
import { coversCategory, SimSettingCategories } from '../constants/sim_settings';
import type { PresetEpWeights } from '../presets/types';
import { ActionId } from '../proto/action_id';
import { addRaidBuffItems } from '../proto/buff_items';
import { Database } from '../proto/database';
import { enchantWeaponDamageEP, EquippedItem, weaponDamageStatsBySlot } from '../proto/equipped_item';
import { Gear, ItemSwapGear } from '../proto/gear';
import { isNewlyDiscovered } from '../proto/item_first_seen';
import { baseIlvl, canEquipEnchant, canEquipItem, enchantAppliesToItem, itemCarriesStats } from '../proto/items';
import { simpleSpecRotationFromJson, specTypeFunctions, withSpec } from '../proto/spec_functions';
import type { ClassOptions, ClassSpecs, SpecClasses, SpecOptions, SpecRotation, SpecTalents, SpecTypeFunctions } from '../proto/spec_types';
import { epChannelsOf, pseudoStatArrayOf, statArrayOf, Stats, UnitStat } from '../proto/stats';
import { emptyUnitReference, getTalentTreePoints, newUnitReference, raceToFaction } from '../proto/utils';
import { encounterAreaTypes, encounterMobTypes } from '../raid/encounter';
import { MAX_PARTY_SIZE, Party } from '../raid/party';
import { Raid } from '../raid/raid';
import { ConsumableSlot, isEnchantRelevantFor, relevantConsumableIds } from '../settings/consumables';
import { ItemSwapSettings } from '../settings/item_swap_settings';
import { Sim, type StatWeightsOptions } from '../sim';
import { batch } from '../state/batch';
import type { RefStatKind } from '../state/serialization';
import { deleteKeyed, patchKeyed, PLAYER_FIELDS, PlayerField, PlayerSlice, seedKeyed, zeroVersions } from '../state/sim_store';
import { playerBrokenTalentNames, playerNormalizedTalentsString, playerTalentStringToProto } from '../talents/factory';
import { arrayEquals, omitDeep, stringComparator } from '../utils/collections';
import { WorkerProgressCallback } from '../workers/worker_pool';
import { PlayerClass } from './player_class';
import { PlayerSpec } from './player_spec';
import { PlayerSpecs } from './specs';
import { isHandWeapon, MELEE_HANDS, meleeWeaponSkillOf } from './weapon_skill_groups';

export const MAX_WEAPON_SKILL = Mechanics.CHARACTER_LEVEL * 5;

// The burst window, in seconds, a tank's healing model starts with.
export const TANK_BURST_WINDOW = 6;

export const weaponSkillValue = (weaponSkills: ReadonlyArray<WeaponSkillValue>, skill: WeaponSkill): number =>
	weaponSkills.find(entry => entry.skill == skill)?.value ?? MAX_WEAPON_SKILL;

/**
 * The two slots a list of professions loads into. A list leaves an empty slot out, so one that equals the live
 * professions keeps the live slots, whose ranks then stay.
 */
export const professionSlots = (professions: Array<Profession>, live: [Profession, Profession]): [Profession, Profession] =>
	arrayEquals(
		professions,
		live.filter(p => p != Profession.ProfessionUnknown),
	)
		? live
		: [professions[0] || Profession.ProfessionUnknown, professions[1] || Profession.ProfessionUnknown];

export interface AuraStats {
	data: AuraStatsProto;
	id: ActionId;
}
export interface SpellStats {
	data: SpellStatsProto;
	id: ActionId;
}

/**
 * Drops the rank from every id no other entry shares at another rank, so only a spell the sim
 * registers at several ranks reads "(Rank N)" and gets a rank submenu.
 */
const dropLoneRanks = <T extends { id: ActionId }>(entries: Array<T>): Array<T> => {
	const keyOf = (id: ActionId) => `${id.baseName}|${id.tag}`;
	const ranks = new Map<string, Set<number>>();
	for (const { id } of entries) {
		if (!id.hasRank) continue;
		const key = keyOf(id);
		if (!ranks.has(key)) ranks.set(key, new Set());
		ranks.get(key)!.add(id.rank);
	}
	return entries.map(entry => (entry.id.hasRank && ranks.get(keyOf(entry.id))!.size < 2 ? { ...entry, id: entry.id.withoutRank() } : entry));
};

/** The toggle that governs a source, or undefined when none does. */
const sourceOption = ({ source }: ItemSource): SourceFilterOption | undefined => {
	switch (source.oneofKind) {
		case 'crafted':
			return SourceFilterOption.SourceCrafting;
		case 'quest':
			return SourceFilterOption.SourceQuest;
		case 'rep':
			return SourceFilterOption.SourceReputation;
		case 'soldBy':
			return SourceFilterOption.SourceSoldBy;
		case 'drop':
			if (source.drop.difficulty == DungeonDifficulty.DifficultyRaid) return SourceFilterOption.SourceRaid;
			if (source.drop.difficulty == DungeonDifficulty.DifficultyDungeon) return SourceFilterOption.SourceDungeon;
			return undefined;
		default:
			return undefined;
	}
};

const sourceTicked = (itemSrc: ItemSource, filters: DatabaseFilters, untickedRaidZones: Set<number | undefined>): boolean => {
	const option = sourceOption(itemSrc);
	if (option !== undefined && !filters.sources.includes(option)) return false;
	if (itemSrc.source.oneofKind != 'drop') return true;
	// A drop with no difficulty is a world drop or an open-world NPC's, which the World Drop toggle governs.
	if (option === undefined && filters.hideWorldDrops) return false;
	return !untickedRaidZones.has(itemSrc.source.drop.zoneId);
};

export class UnitMetadata {
	private name: string;
	private auras: Array<AuraStats>;
	// ICD triggers with no aura of their own. Only icd_is_ready finds them.
	private icdAuras: Array<AuraStats>;
	private spells: Array<SpellStats>;
	private talents: Array<ActionId>;
	private menuGroupOrder: Array<string>;

	constructor() {
		this.name = '';
		this.auras = [];
		this.icdAuras = [];
		this.spells = [];
		this.talents = [];
		this.menuGroupOrder = [];
	}

	getName(): string {
		return this.name;
	}

	getAuras(): Array<AuraStats> {
		return this.auras.slice();
	}

	getIcdAuras(): Array<AuraStats> {
		return this.icdAuras.slice();
	}

	getSpells(): Array<SpellStats> {
		return this.spells.slice();
	}

	/** The talents the unit has points in, each at the rank it holds. */
	getTalents(): Array<ActionId> {
		return this.talents.slice();
	}

	/** The order of the unit's APL menu groups, by full path. A group not listed follows them. */
	getMenuGroupOrder(): Array<string> {
		return this.menuGroupOrder.slice();
	}

	// Returns whether any updates were made.
	async update(metadata: UnitMetadataProto): Promise<boolean> {
		let newSpells = metadata!.spells.map(spell => {
			return {
				data: spell,
				id: ActionId.fromProto(spell.id!),
			};
		});
		let newAuras = metadata!.auras.map(aura => {
			return {
				data: aura,
				id: ActionId.fromProto(aura.id!),
			};
		});

		const talentsFill = Promise.all(metadata.talents.map(talent => ActionId.fromProto(talent).fill()));
		let newIcdAuras = metadata!.icdAuras.map(aura => ({ data: aura, id: ActionId.fromProto(aura.id!) }));

		await Promise.all([...newSpells, ...newAuras, ...newIcdAuras].map(newSpell => newSpell.id.fill().then(newId => (newSpell.id = newId))));
		const newTalents = (await talentsFill).sort((a, b) => stringComparator(a.name, b.name));

		newSpells = dropLoneRanks(newSpells).sort((a, b) => stringComparator(a.id.name, b.id.name));
		newAuras = dropLoneRanks(newAuras).sort((a, b) => stringComparator(a.id.name, b.id.name));
		newIcdAuras = dropLoneRanks(newIcdAuras).sort((a, b) => stringComparator(a.id.name, b.id.name));

		let anyUpdates = false;
		if (metadata.name != this.name) {
			this.name = metadata.name;
			anyUpdates = true;
		}
		if (!arrayEquals(newSpells, this.spells, (a, b) => a.id.equals(b.id))) {
			this.spells = newSpells;
			anyUpdates = true;
		}
		if (!arrayEquals(newAuras, this.auras, (a, b) => a.id.equals(b.id))) {
			this.auras = newAuras;
			anyUpdates = true;
		}
		if (!arrayEquals(newIcdAuras, this.icdAuras, (a, b) => a.id.equals(b.id))) {
			this.icdAuras = newIcdAuras;
			anyUpdates = true;
		}
		if (!arrayEquals(newTalents, this.talents, (a, b) => a.equalsAtRank(b))) {
			this.talents = newTalents;
			anyUpdates = true;
		}
		if (metadata.menuGroupOrder.join() != this.menuGroupOrder.join()) {
			this.menuGroupOrder = metadata.menuGroupOrder.slice();
			anyUpdates = true;
		}

		return anyUpdates;
	}
}

export class UnitMetadataList {
	private metadatas: Array<UnitMetadata>;

	constructor() {
		this.metadatas = [];
	}

	async update(newMetadatas: Array<UnitMetadataProto>): Promise<boolean> {
		const oldLen = this.metadatas.length;

		if (newMetadatas.length > oldLen) {
			for (let i = oldLen; i < newMetadatas.length; i++) {
				this.metadatas.push(new UnitMetadata());
			}
		} else if (newMetadatas.length < oldLen) {
			this.metadatas = this.metadatas.slice(0, newMetadatas.length);
		}

		const anyUpdates = await Promise.all(newMetadatas.map((metadata, i) => this.metadatas[i].update(metadata)));

		return oldLen != this.metadatas.length || anyUpdates.some(v => v);
	}

	asList(): Array<UnitMetadata> {
		return this.metadatas.slice();
	}
}

export type AutoRotationGenerator<SpecType extends Spec> = (player: Player<SpecType>) => APLRotation;
export type SimpleRotationGenerator<SpecType extends Spec> = (
	player: Player<SpecType>,
	simpleRotation: SpecRotation<SpecType>,
	cooldowns: Cooldowns,
) => APLRotation;

export interface PlayerConfig<SpecType extends Spec> {
	autoRotation: AutoRotationGenerator<SpecType>;
	simpleRotation?: SimpleRotationGenerator<SpecType>;
	hiddenMCDs?: Array<number>; // spell IDs for any MCDs that should be omitted from the Simple Cooldowns UI
}

// The subset of the per-spec UI config (IndividualSimUIConfig) that the domain
// layer consumes.
export interface SpecConfigData<SpecType extends Spec> extends PlayerConfig<SpecType> {
	// Override for required talent rows. If unset, all rows [0..5] are required.
	requiredTalentRows?: number[];
	epStats: Array<Stat>;
	epPseudoStats?: Array<PseudoStat>;
	// Seconds between the main-hand swings of the spec's druid form, the speed flat weapon damage counts at.
	formSwingSpeed?: number;
	consumableStats?: Array<Stat>;
	consumablesAtAnyLevel?: ReadonlyArray<number>;
	// Per-spec override for the default EP ratios. It must be exactly numEpRatios long.
	epRatios?: Array<number>;
	displayStats?: Array<UnitStat>;
	includeBuffDebuffInputs?: Array<Stat | PseudoStat>;
	excludeBuffDebuffInputs?: Array<Stat | PseudoStat>;
	presets: {
		epWeights: Array<PresetEpWeights>;
	};
}

const SPEC_CONFIGS: Partial<Record<Spec, PlayerConfig<any>>> = {};

export function registerSpecConfig<SpecType extends Spec>(spec: SpecType, config: PlayerConfig<SpecType>) {
	SPEC_CONFIGS[spec] = config;
}

function getSpecConfig<SpecType extends Spec>(spec: SpecType): PlayerConfig<SpecType> {
	const config = SPEC_CONFIGS[spec] as PlayerConfig<SpecType>;
	if (!config) {
		throw new Error('No config registered for Spec: ' + spec);
	}
	return config;
}

// Manages all the gear / consumes / other settings for a single Player.
export class Player<SpecType extends Spec> {
	readonly sim: Sim;
	private party: Party | null;
	private raid: Raid | null;

	readonly playerSpec: PlayerSpec<SpecType>;
	readonly playerClass: PlayerClass<SpecClasses<SpecType>>;

	// Settings fields live in the sim store (players[storeKey]). See PlayerSlice.
	//private bulkEquipmentSpec: BulkEquipmentSpec = BulkEquipmentSpec.create();
	itemSwapSettings: ItemSwapSettings;
	private aplRotation_: APLRotation = APLRotation.create();

	// Read-only access: the returned rotation is the live object, so do NOT mutate
	// it directly. Route writes through setAplRotation/modifyAplRotation.
	get aplRotation(): APLRotation {
		return this.aplRotation_;
	}

	private healingEnabled = false;

	private readonly autoRotationGenerator: AutoRotationGenerator<SpecType> | null = null;
	private readonly simpleRotationGenerator: SimpleRotationGenerator<SpecType> | null = null;
	readonly hiddenMCDs: Array<number>;

	private itemEPCache = new Array<Map<string, number>>();
	private randomSuffixEPCache = new Map<string, number>();
	private enchantEPCache = new Map<number, number>();
	// The potions and conjured items getConsumes(true) lists, by the spec, class, race and
	// professions they were worked out for.
	private relevantConsumablesCache: { key: string; db: Database; potions: Array<number>; conjuredItems: Array<number> } | null = null;
	private talents: SpecTalents<SpecType> | null = null;
	private specConfig: SpecConfigData<SpecType>;
	private readonly epChannels: ReadonlyArray<PseudoStat>;

	readonly specTypeFunctions: SpecTypeFunctions<SpecType>;

	private static readonly numEpRatios = 6;
	private metadata: UnitMetadata = new UnitMetadata();
	private petMetadatas: UnitMetadataList = new UnitMetadataList();

	private static nextStoreKey = 0;
	// Key of this player's slice in sim.store, unique per Player instance.
	// When an instance is discarded, call dispose() (see state/README.md).
	readonly storeKey = Player.nextStoreKey++;
	private readonly unsubscribers: Array<() => void> = [];
	private disposed = false;

	private slice() {
		return this.sim.store.getState().players[this.storeKey];
	}

	// Writes `patch` and bumps the given version counters in one store write.
	// The bump is what subscribers watch, so a setter notifies exactly when it
	// calls write(). Guard logic stays in the setters.
	private write(patch: Partial<Omit<PlayerSlice, 'v'>>, bumps: ReadonlyArray<PlayerField>) {
		patchKeyed(this.sim.store, 'players', this.storeKey, patch, bumps);
	}

	// Writes one field and bumps its version.
	private patch<F extends Exclude<PlayerField, 'rotation' | 'itemSwap' | 'epRefStat'>>(field: F, value: PlayerSlice[F]) {
		this.write({ [field]: value } as Partial<Omit<PlayerSlice, 'v'>>, [field]);
	}

	// Signals a rotation change made in place on `aplRotation` (APL editor).
	touchRotation() {
		this.write({}, ['rotation']);
	}

	// Item-swap fields share one version counter (ItemSwapSettings facade).
	patchItemSwap(patch: { itemSwapEnabled?: boolean; itemSwapGear?: ItemSwapGear; itemSwapBonusStats?: Stats }) {
		// The swap weapons' stone imbues are corrected in the same write as the swap gear, as setGear does for the main weapons.
		const adjustedConsumes = patch.itemSwapGear?.adjustSwapImbues(this.slice().consumables);
		if (adjustedConsumes && adjustedConsumes !== this.slice().consumables) {
			this.write({ ...patch, consumables: adjustedConsumes }, ['itemSwap', 'consumables']);
		} else {
			this.write(patch, ['itemSwap']);
		}
	}

	getItemSwapField<F extends 'itemSwapEnabled' | 'itemSwapGear' | 'itemSwapBonusStats'>(field: F): PlayerSlice[F] {
		return this.slice()[field];
	}

	constructor(spec: PlayerSpec<SpecType>, sim: Sim) {
		this.sim = sim;
		this.party = null;
		this.raid = null;

		this.playerSpec = spec;
		this.playerClass = PlayerSpecs.getPlayerClass(spec);

		this.specTypeFunctions = specTypeFunctions[this.getSpec()] as SpecTypeFunctions<SpecType>;

		// Seed this player's slice (field initialization, not a change).
		seedKeyed(this.sim.store, 'players', this.storeKey, {
			name: '',
			race: this.playerClass.races[0],
			profession1: 0,
			profession2: 0,
			prof1Rank: 0,
			prof2Rank: 0,
			buffs: IndividualBuffs.create(),
			consumables: ConsumesSpec.create(),
			bonusStats: new Stats(),
			gear: new Gear({}),
			talentsString: '',
			specOptions: this.specTypeFunctions.optionsCreate(),
			reactionTime: 0,
			reactionTimeMax: 0,
			channelClipDelay: 0,
			channelClipDelayMax: 0,
			inFrontOfTarget: false,
			distanceFromTarget: 0,
			weaponSkills: [],
			healingModel: HealingModel.create(),
			epWeights: new Stats(),
			epRatios: new Array<number>(Player.numEpRatios).fill(0),
			currentStats: PlayerStats.create(),
			itemSwapEnabled: false,
			itemSwapGear: new ItemSwapGear({}),
			itemSwapBonusStats: new Stats(),
			dpsRefStat: undefined,
			healRefStat: undefined,
			tankRefStat: undefined,
			v: zeroVersions(PLAYER_FIELDS),
		});

		this.specConfig = getSpecConfig<SpecType>(this.getSpec()) as SpecConfigData<SpecType>;

		this.autoRotationGenerator = this.specConfig.autoRotation;
		if (this.specConfig.simpleRotation) {
			this.simpleRotationGenerator = this.specConfig.simpleRotation;
		} else {
			this.simpleRotationGenerator = null;
		}
		this.hiddenMCDs = this.specConfig.hiddenMCDs || new Array<number>();
		this.epChannels = epChannelsOf(this.specConfig.displayStats ?? []);

		for (let i = 0; i < ItemSlot.ItemSlotRanged + 1; ++i) {
			this.itemEPCache[i] = new Map();
		}

		this.itemSwapSettings = new ItemSwapSettings(this);
	}

	// Releases this instance's store subscriptions and slices. Only call when
	// the Player is genuinely discarded. A player moved between parties is NOT discarded.
	dispose() {
		if (this.disposed) return;
		this.disposed = true;
		this.unsubscribers.splice(0).forEach(u => u());
		// Drop the slices on the next tick: pickers bound to this player are
		// replaced first, so they are already off the DOM when their selectors see
		// the slice disappear.
		setTimeout(() => deleteKeyed(this.sim.store, this.storeKey), 0);
	}

	isDisposed(): boolean {
		return this.disposed;
	}

	// Stat-weight reference stats, persisted with the settings and sharing one
	// 'epRefStat' version counter.
	getRefStat(kind: RefStatKind): Stat | undefined {
		return this.slice()[kind] as Stat | undefined;
	}

	setRefStat(kind: RefStatKind, stat: Stat | undefined) {
		if (this.slice()[kind] === stat) return;
		this.write({ [kind]: stat }, ['epRefStat']);
	}

	getSpecIcon(): string {
		return this.playerSpec.getIcon('medium');
	}

	getPlayerSpec(): PlayerSpec<SpecType> {
		return this.playerSpec;
	}

	getSpec(): SpecType {
		return this.getPlayerSpec().specID;
	}

	getPlayerClass(): PlayerClass<SpecClasses<SpecType>> {
		return this.playerClass;
	}

	getClass(): SpecClasses<SpecType> {
		return this.playerSpec.classID;
	}

	getClassColor(): string {
		return this.playerClass.hexColor;
	}

	canEnableTargetDummies(): boolean {
		const healingSpellClasses: Class[] = [Class.ClassDruid, Class.ClassPaladin, Class.ClassPriest, Class.ClassShaman];
		return healingSpellClasses.includes(this.getClass());
	}

	shouldEnableTargetDummies(): boolean {
		if (this.getPlayerSpec().isHealingSpec) {
			return true;
		}

		// Balance keeps one ally so Innervate and other helpful spells can land on another unit.
		if (this.getSpec() === Spec.SpecBalanceDruid) {
			return true;
		}

		if (!this.itemSwapSettings.getEnableItemSwap()) {
			return false;
		}

		// Not comprehensive, add other relevant IDs here as needed.
		const healingProcTrinkets: number[] = [72898, 77969, 77204, 77989];

		return this.itemSwapSettings.getGear().hasTrinketFromOptions(healingProcTrinkets);
	}

	// TODO: Cata - Check this
	isSpec<T extends Spec>(specId: T): this is Player<T> {
		return (this.getSpec() as unknown) == specId;
	}

	isClass<T extends Class>(classId: T): this is Player<ClassSpecs<T>> {
		return (this.getClass() as unknown) == classId;
	}

	getParty(): Party | null {
		return this.party;
	}

	getRaid(): Raid | null {
		return this.raid;
	}

	// Returns this player's index within its party [0-4].
	getPartyIndex(): number {
		if (this.party == null) {
			throw new Error("Can't get party index for player without a party!");
		}

		return this.party.getPlayers().indexOf(this);
	}

	// Returns this player's index within its raid [0-24].
	getRaidIndex(): number {
		if (this.party == null) {
			throw new Error("Can't get raid index for player without a party!");
		}

		return this.party.getIndex() * MAX_PARTY_SIZE + this.getPartyIndex();
	}

	// This should only ever be called from party.
	setParty(newParty: Party | null) {
		if (newParty == null) {
			this.party = null;
			this.raid = null;
		} else {
			this.party = newParty;
			this.raid = newParty.raid;
		}
	}

	getOtherPartyMembers(): Array<Player<any>> {
		if (this.party == null) {
			return [];
		}

		return this.party.getPlayers().filter(player => player != null && player != this) as Array<Player<any>>;
	}

	// Returns all items that this player can wear in the given slot.
	getItems(slot: ItemSlot): Array<Item> {
		return this.sim.db.getItems(slot).filter(item => canEquipItem(item, this.playerSpec, slot));
	}

	// Returns all random suffixes the given base item can roll.
	getRandomSuffixes(item: Item): Array<ItemRandomSuffix> {
		return item.randomSuffixOptions.map(id => this.sim.db.getRandomSuffixById(id)).filter((suffix): suffix is ItemRandomSuffix => !!suffix);
	}

	// The suffix an item ranks by in the picker and equips with: the one its options rate highest, the first on a tie.
	getBestRandomSuffix(item: Item): ItemRandomSuffix | null {
		const randPropPoints = item.scalingOptions[0]?.randPropPoints ?? 0;
		let best: ItemRandomSuffix | null = null;
		let bestEP = -Infinity;
		for (const suffix of this.getRandomSuffixes(item)) {
			const ep = this.computeRandomSuffixEP(suffix, randPropPoints);
			if (ep > bestEP) {
				best = suffix;
				bestEP = ep;
			}
		}
		return best;
	}

	// Returns all enchants that this player can wear in the given slot.
	getEnchants(slot: ItemSlot): Array<Enchant> {
		return this.sim.db.getEnchants(slot).filter(enchant => canEquipEnchant(enchant, this.playerSpec, this.hasProfession(Profession.Enchanting)));
	}

	getEpWeights(): Stats {
		return this.slice().epWeights;
	}

	setEpWeights(newEpWeights: Stats) {
		this.enchantEPCache = new Map();
		this.randomSuffixEPCache = new Map();
		for (let i = 0; i < ItemSlot.ItemSlotRanged + 1; ++i) {
			this.itemEPCache[i] = new Map();
		}

		this.patch('epWeights', newEpWeights);
	}

	getDefaultEpRatios(isTankSpec: boolean, isHealingSpec: boolean): Array<number> {
		const defaultRatios = new Array(Player.numEpRatios).fill(0);
		if (this.specConfig?.epRatios) {
			if (this.specConfig.epRatios.length != Player.numEpRatios) {
				throw new Error(
					`Invalid number of EP ratios in spec config for spec ${this.getSpec()}. Expected ${Player.numEpRatios}, got ${this.specConfig.epRatios.length}`,
				);
			}
			this.specConfig.epRatios.forEach((ratio, index) => (defaultRatios[index] = ratio));
			return defaultRatios;
		}
		if (isHealingSpec) {
			// By default only value HPS EP for healing spec
			defaultRatios[1] = 1;
		} else if (isTankSpec) {
			// By default value TPS and DTPS EP equally for tanking spec
			defaultRatios[2] = 1;
			defaultRatios[3] = 1;
		} else {
			// By default only value DPS EP
			defaultRatios[0] = 1;
		}

		return defaultRatios;
	}

	getEpRatios() {
		return this.slice().epRatios.slice();
	}

	setEpRatios(newRatios: Array<number>) {
		this.patch('epRatios', newRatios);
	}

	hasCustomEPWeights(): boolean {
		return !this.getSpecConfig().presets.epWeights.some(epw => epw.epWeights.equals(this.getEpWeights()));
	}

	// Error display (toasts) is the caller's responsibility. The UI layer must handle a result with
	// result.error set or a thrown error.
	async computeStatWeights(
		epStats: Array<Stat>,
		epPseudoStats: Array<PseudoStat>,
		epReferenceStat: Stat,
		onProgress: WorkerProgressCallback,
		options?: StatWeightsOptions,
	): Promise<StatWeightsResult> {
		return await this.sim.statWeights(this, epStats, epPseudoStats, epReferenceStat, onProgress, options);
	}

	getCurrentStats(): PlayerStats {
		return PlayerStats.clone(this.slice().currentStats);
	}

	setCurrentStats(newStats: PlayerStats) {
		this.patch('currentStats', newStats);
	}

	getMetadata(): UnitMetadata {
		return this.metadata;
	}

	getPetMetadatas(): UnitMetadataList {
		return this.petMetadatas;
	}

	async updateMetadata(): Promise<boolean> {
		const currentStats = this.slice().currentStats;
		const playerPromise = this.metadata.update(currentStats.metadata!);
		const petsPromise = this.petMetadatas.update(currentStats.pets.map(p => p.metadata!));
		const playerUpdated = await playerPromise;
		const petsUpdated = await petsPromise;
		return playerUpdated || petsUpdated;
	}

	getName(): string {
		return this.slice().name;
	}
	setName(newName: string) {
		if (newName != this.getName()) {
			this.patch('name', newName);
		}
	}

	getLabel(): string {
		if (this.party) {
			return `${this.getName()} (#${this.getRaidIndex() + 1})`;
		} else {
			return this.getName();
		}
	}

	getRace(): Race {
		return this.slice().race;
	}
	setRace(newRace: Race) {
		// A save or link can hold a number that is no race here, which has no name to show.
		if (newRace in Race && newRace != this.getRace()) {
			this.patch('race', newRace);
		}
	}

	getProfession1(): Profession {
		return this.slice().profession1 as Profession;
	}
	setProfession1(newProfession: Profession) {
		if (newProfession != this.getProfession1()) {
			this.write({ profession1: newProfession, prof1Rank: 0 }, ['profession1', 'prof1Rank']);
		}
	}
	getProfession2(): Profession {
		return this.slice().profession2 as Profession;
	}
	setProfession2(newProfession: Profession) {
		if (newProfession != this.getProfession2()) {
			this.write({ profession2: newProfession, prof2Rank: 0 }, ['profession2', 'prof2Rank']);
		}
	}
	getProfessions(): Array<Profession> {
		return [this.getProfession1(), this.getProfession2()].filter(p => p != Profession.ProfessionUnknown);
	}
	setProfessions(newProfessions: Array<Profession>) {
		const [profession1, profession2] = professionSlots(newProfessions, [this.getProfession1(), this.getProfession2()]);
		batch(() => {
			this.setProfession1(profession1);
			this.setProfession2(profession2);
		});
	}
	// Skill ranks in profession1 and profession2, where 0 is the maximum.
	setProfessionRanks(prof1Rank: number, prof2Rank: number) {
		const current = this.slice();
		const changed = [...(prof1Rank != current.prof1Rank ? ['prof1Rank' as const] : []), ...(prof2Rank != current.prof2Rank ? ['prof2Rank' as const] : [])];
		if (changed.length) this.write({ prof1Rank, prof2Rank }, changed);
	}
	hasProfession(prof: Profession, rank = 0): boolean {
		const { profession1, profession2, prof1Rank, prof2Rank } = this.slice();
		const meets = (held: number, heldRank: number) => held == prof && prof != Profession.ProfessionUnknown && (heldRank == 0 || heldRank >= rank);
		return meets(profession1, prof1Rank) || meets(profession2, prof2Rank);
	}

	getFaction(): Faction {
		return raceToFaction[this.getRace()];
	}

	getBuffs(): IndividualBuffs {
		// Make a defensive copy
		return IndividualBuffs.clone(this.slice().buffs);
	}

	setBuffs(newBuffs: IndividualBuffs) {
		if (IndividualBuffs.equals(this.slice().buffs, newBuffs)) return;

		// Make a defensive copy
		this.patch('buffs', IndividualBuffs.clone(newBuffs));
	}

	getConsumes(forSimming?: boolean): ConsumesSpec {
		if (forSimming) {
			const db = this.sim.db;
			const { prof1Rank, prof2Rank } = this.slice();
			const key = [this.getSpec(), this.getClass(), this.getRace(), this.getProfession1(), this.getProfession2(), prof1Rank, prof2Rank].join(':');
			let cache = this.relevantConsumablesCache;
			if (cache?.key !== key || cache.db !== db) {
				const consumables = db.getConsumables();
				cache = this.relevantConsumablesCache = {
					key,
					db,
					potions: relevantConsumableIds(consumables, ConsumableSlot.Potion, this, db),
					conjuredItems: relevantConsumableIds(consumables, ConsumableSlot.Conjured, this, db),
				};
			}
			return ConsumesSpec.create({ ...this.slice().consumables, potions: [...cache.potions], conjuredItems: [...cache.conjuredItems] });
		}
		// Make a defensive copy
		return ConsumesSpec.clone(this.slice().consumables);
	}

	/** Matches each hand's imbue to the weapon already in that hand, so the gear and the swap gear go in before the consumes. */
	setConsumes(newConsumes: ConsumesSpec) {
		const adjustedConsumes = this.itemSwapSettings.getGear().adjustSwapImbues(this.getGear().adjustImbues(newConsumes));
		if (ConsumesSpec.equals(this.slice().consumables, adjustedConsumes)) return;

		// Make a defensive copy
		this.patch('consumables', ConsumesSpec.clone(adjustedConsumes));
	}

	equipItem(slot: ItemSlot, newItem: EquippedItem | null) {
		this.setGear(this.getGear().withEquippedItem(slot, newItem));
	}

	getEquippedItem(slot: ItemSlot): EquippedItem | null {
		return this.getGear().getEquippedItem(slot);
	}

	getEquippedItems(): Array<EquippedItem | null> {
		return this.getGear().getEquippedItems();
	}

	getGear(): Gear {
		return this.slice().gear;
	}

	setGear(newGear: Gear, forceUpdate?: boolean) {
		if (newGear.equals(this.getGear()) && !forceUpdate) return;

		// Weapon stone imbues are corrected in the same write as the gear, so that a subscriber
		// never sees the pair disagree.
		const adjustedConsumes = newGear.adjustImbues(this.slice().consumables);
		if (adjustedConsumes !== this.slice().consumables) {
			this.write({ gear: newGear, consumables: adjustedConsumes }, ['gear', 'consumables']);
		} else {
			this.patch('gear', newGear);
		}
	}

	async setGearAsync(newGear: Gear, forceUpdate?: boolean) {
		if (newGear.equals(this.getGear()) && !forceUpdate) return;
		const statsUpdatePromise = new Promise<void>(resolve => {
			const unsub = this.sim.store.subscribe(
				s => s.players[this.storeKey]?.v.currentStats,
				() => {
					unsub();
					resolve();
				},
			);
		});
		this.setGear(newGear);
		await statsUpdatePromise;
	}

	getBonusStats(): Stats {
		return this.slice().bonusStats;
	}

	setBonusStats(newBonusStats: Stats) {
		if (newBonusStats.equals(this.getBonusStats())) return;

		this.patch('bonusStats', newBonusStats);
	}

	// The raid debuffs that the character sheet attributes as their own stage. Not one of the
	// server's cumulative stat stages, so it is derived here and fed to computeStatAttribution.
	getDebuffStats(): Stats {
		let debuffStats = new Stats();
		const debuffs = this.sim.raid.getDebuffs();

		// The value is spell 14325's, which HuntersMarkValue in sim/core/debuffs_auto_gen.go states.
		// Nothing exports that value to TypeScript, so this is the second place to change.
		// TestHuntersMarkOnTheCharacterSheetMatchesTheSim holds the two together.
		if (debuffs.huntersMark) {
			debuffStats = debuffStats.addStat(Stat.StatRangedAttackPower, 90);
		}

		return debuffStats;
	}

	getCritImmunityInfo() {
		const critImmuneCap = 5.6;
		const currentStats = this.slice().currentStats;
		const defense = currentStats.finalStats?.stats[Stat.StatDefenseRating] || 0;

		const defenseContribution = Math.floor(defense / Mechanics.DEFENSE_RATING_PER_DEFENSE_LEVEL) * Mechanics.MISS_DODGE_PARRY_BLOCK_CRIT_CHANCE_PER_DEFENSE;
		// PseudoStatReducedCritTakenPercent includes all sources: defense and talents.
		const total = currentStats.finalStats?.pseudoStats[PseudoStat.PseudoStatReducedCritTakenPercent] || 0;
		const talentContribution = total - defenseContribution;

		return {
			total: total,
			delta: critImmuneCap - total,
			defense: defenseContribution,
			talents: talentContribution,
		};
	}

	getCritImmunity() {
		return this.getCritImmunityInfo().delta;
	}

	getMissChanceInfo() {
		const defense = this.slice().currentStats.finalStats?.stats[Stat.StatDefenseRating] || 0;
		const defenseContribution = Math.floor(defense / Mechanics.DEFENSE_RATING_PER_DEFENSE_LEVEL) * Mechanics.MISS_DODGE_PARRY_BLOCK_CRIT_CHANCE_PER_DEFENSE;
		let debuffs = 0;
		if (this.sim.raid.getDebuffs().scorpidSting) {
			debuffs = 5;
		} else if (this.sim.raid.getDebuffs().insectSwarm) {
			debuffs = 2;
		}

		return {
			base: 5,
			defense: defenseContribution,
			debuffs,
			total: 5 + defenseContribution + debuffs,
		};
	}

	getAvoidanceInfo() {
		const miss = this.getMissChanceInfo().total;
		const currentStats = this.slice().currentStats;
		const dodge = currentStats.finalStats?.pseudoStats[PseudoStat.PseudoStatDodgePercent] || 0;
		const parry = currentStats.finalStats?.pseudoStats[PseudoStat.PseudoStatParryPercent] || 0;
		let block = currentStats.finalStats?.pseudoStats[PseudoStat.PseudoStatBlockPercent] || 0;

		if (this.isSpec(Spec.SpecProtectionPaladin)) {
			block += 30;

			if (this.getEquippedItem(ItemSlot.ItemSlotRanged)?.id === 29388) {
				block += 42 / Mechanics.BLOCK_RATING_PER_BLOCK_PERCENT;
			}
		}

		return {
			miss: miss,
			dodge: dodge,
			parry: parry,
			block: block,
			total: miss + dodge + parry + block,
			shear: dodge + parry + block,
		};
	}

	isDualWielding(): boolean {
		return (this.getGear().getEquippedItem(ItemSlot.ItemSlotOffHand)?.item.weaponSpeed ?? 0) > 0;
	}

	getMeleeCritCapInfo(): MeleeCritCapInfo | undefined {
		return this.slice().currentStats.meleeCritCap;
	}

	getOffHandMeleeCritCapInfo(): MeleeCritCapInfo | undefined {
		return this.slice().currentStats.offHandMeleeCritCap;
	}

	// In-place rotation mutation with a single change event — the write path for
	// the APL editor's per-field edits.
	modifyAplRotation(modify: (rotation: APLRotation) => void) {
		modify(this.aplRotation_);
		this.write({}, ['rotation']);
	}

	setAplRotation(newRotation: APLRotation) {
		if (APLRotation.equals(newRotation, this.aplRotation_)) return;

		this.aplRotation_ = APLRotation.clone(newRotation);
		this.write({}, ['rotation']);
	}

	getSimpleRotation(): SpecRotation<SpecType> {
		return simpleSpecRotationFromJson(this.specTypeFunctions, this.aplRotation_.simple?.specRotationJson || '');
	}

	setSimpleRotation(newRotation: SpecRotation<SpecType>) {
		if (this.specTypeFunctions.rotationEquals(newRotation, this.getSimpleRotation())) return;

		if (!this.aplRotation_.simple) {
			this.aplRotation_.simple = SimpleRotation.create();
		}
		this.aplRotation_.simple.specRotationJson = JSON.stringify(this.specTypeFunctions.rotationToJson(newRotation));

		this.write({}, ['rotation']);
	}

	getSimpleCooldowns(): Cooldowns {
		// Make a defensive copy
		return Cooldowns.clone(this.aplRotation_.simple?.cooldowns || Cooldowns.create());
	}

	setSimpleCooldowns(newCooldowns: Cooldowns) {
		if (Cooldowns.equals(this.getSimpleCooldowns(), newCooldowns)) return;

		if (!this.aplRotation_.simple) {
			this.aplRotation_.simple = SimpleRotation.create();
		}
		this.aplRotation_.simple.cooldowns = newCooldowns;
		this.write({}, ['rotation']);
	}

	getRotationType(): APLRotationType {
		if (this.aplRotation_.type == APLRotationType.TypeUnknown) {
			return APLRotationType.TypeAPL;
		} else {
			return this.aplRotation_.type;
		}
	}

	hasSimpleRotationGenerator(): boolean {
		return this.simpleRotationGenerator != null;
	}

	getResolvedAplRotation(forSimming?: boolean): APLRotation {
		const type = this.getRotationType();
		if (type == APLRotationType.TypeAuto && this.autoRotationGenerator) {
			// Clone to avoid modifying preset rotations, which are often returned directly.
			const rot = APLRotation.clone(this.autoRotationGenerator(this));
			rot.type = APLRotationType.TypeAuto;
			return rot;
		} else if (type == APLRotationType.TypeSimple && this.simpleRotationGenerator) {
			// Clone to avoid modifying preset rotations, which are often returned directly.
			const simpleRot = this.getSimpleRotation();
			const rot = APLRotation.clone(this.simpleRotationGenerator(this, simpleRot, this.getSimpleCooldowns()));
			rot.simple = this.aplRotation_.simple;
			rot.type = APLRotationType.TypeSimple;
			return rot;
		} else if (forSimming) {
			return this.aplRotation_;
		} else {
			return omitDeep(this.aplRotation_, ['uuid']);
		}
	}

	// The rotation for simming `rotation` with `talentsString` and `gear` in place of the player's own. The
	// generators run on a view, so the player itself is never written.
	getResolvedAplRotationForBuild({ talentsString, gear, rotation }: { talentsString: string; gear: Gear; rotation: APLRotation }): APLRotation {
		const view: Player<SpecType> = Object.create(this, {
			slice: { value: () => ({ ...this.slice(), talentsString, gear }) },
			aplRotation_: { value: rotation },
			talents: { value: null, writable: true },
		});
		return view.getResolvedAplRotation(true);
	}

	// The consumables getConsumes(true) gives with `fields` in place of the player's own, worked out on a view whose slice
	// reports them, so the player itself is never written.
	getConsumesFor(fields: Pick<PlayerSlice, 'race' | 'profession1' | 'profession2' | 'prof1Rank' | 'prof2Rank' | 'consumables'>): ConsumesSpec {
		const current = this.slice();
		const view: Player<SpecType> = Object.create(this, {
			slice: { value: () => ({ ...current, ...fields }) },
			relevantConsumablesCache: { value: null, writable: true },
		});
		return view.getConsumes(true);
	}

	getTalents(): SpecTalents<SpecType> {
		if (this.talents == null) {
			this.talents = playerTalentStringToProto(this.playerSpec, this.getTalentsString()) as SpecTalents<SpecType>;
		}
		return this.talents!;
	}

	getTalentsString(): string {
		return this.slice().talentsString;
	}

	setTalentsString(newTalentsString: string) {
		// Capped to the trees, so a build saved before a rework cannot send a rank the talent does not have.
		newTalentsString = playerNormalizedTalentsString(this.playerSpec, newTalentsString);
		if (newTalentsString == this.getTalentsString()) return;

		// Invalidate the parsed-talents cache before the emit fires.
		this.talents = null;
		this.patch('talentsString', newTalentsString);
	}

	// Talents whose points the tier or prerequisite above them do not allow. The sim still applies them, so a build can be tested without a talent it depends on.
	getBrokenTalentNames(): Array<string> {
		return playerBrokenTalentNames(this.playerSpec, this.getTalentsString());
	}

	getTalentTreePoints(): Array<number> {
		return getTalentTreePoints(this.getTalentsString());
	}

	getTalentTreeIcon(): string {
		return this.playerSpec.getIcon('medium');
	}

	getClassOptions(): ClassOptions<SpecType> {
		return this.getSpecOptions().classOptions as ClassOptions<SpecType>;
	}

	setClassOptions(newClassOptions: ClassOptions<SpecType>) {
		const newSpecOptions = this.getSpecOptions();
		newSpecOptions.classOptions = newClassOptions;
		if (this.specTypeFunctions.optionsEquals(newSpecOptions, this.slice().specOptions as SpecOptions<SpecType>)) return;

		this.patch('specOptions', this.specTypeFunctions.optionsCopy(newSpecOptions));
	}

	getSpecOptions(): SpecOptions<SpecType> {
		return this.specTypeFunctions.optionsCopy(this.slice().specOptions as SpecOptions<SpecType>);
	}

	setSpecOptions(newSpecOptions: SpecOptions<SpecType>) {
		// Spec options with no class options (`"options": {}` in saved, shared or imported settings) keep the player's: the class
		// inputs read their fields, and the sim's spec constructors dereference them. The caller's object is left as it is.
		if (!newSpecOptions.classOptions) newSpecOptions = { ...newSpecOptions, classOptions: this.getClassOptions() };
		if (this.specTypeFunctions.optionsEquals(newSpecOptions, this.slice().specOptions as SpecOptions<SpecType>)) return;

		this.patch('specOptions', this.specTypeFunctions.optionsCopy(newSpecOptions));
	}

	getReactionTime(): number {
		return this.slice().reactionTime;
	}

	setReactionTime(newReactionTime: number) {
		if (newReactionTime == this.getReactionTime()) return;

		this.patch('reactionTime', newReactionTime);
	}

	getReactionTimeMax(): number {
		return this.slice().reactionTimeMax;
	}

	setReactionTimeMax(newReactionTimeMax: number) {
		if (newReactionTimeMax == this.getReactionTimeMax()) return;

		this.patch('reactionTimeMax', newReactionTimeMax);
	}

	getChannelClipDelay(): number {
		return this.slice().channelClipDelay;
	}

	setChannelClipDelay(newChannelClipDelay: number) {
		if (newChannelClipDelay == this.getChannelClipDelay()) return;

		this.patch('channelClipDelay', newChannelClipDelay);
	}

	getChannelClipDelayMax(): number {
		return this.slice().channelClipDelayMax;
	}

	setChannelClipDelayMax(newChannelClipDelayMax: number) {
		if (newChannelClipDelayMax == this.getChannelClipDelayMax()) return;

		this.patch('channelClipDelayMax', newChannelClipDelayMax);
	}

	getInFrontOfTarget(): boolean {
		return this.slice().inFrontOfTarget;
	}

	setInFrontOfTarget(newInFrontOfTarget: boolean) {
		if (newInFrontOfTarget == this.getInFrontOfTarget()) return;

		this.patch('inFrontOfTarget', newInFrontOfTarget);
	}

	getDistanceFromTarget(): number {
		return this.slice().distanceFromTarget;
	}

	setDistanceFromTarget(newDistanceFromTarget: number) {
		if (newDistanceFromTarget == this.getDistanceFromTarget()) return;

		this.patch('distanceFromTarget', newDistanceFromTarget);
	}

	getWeaponSkills(): Array<WeaponSkillValue> {
		return this.slice().weaponSkills.map(entry => WeaponSkillValue.clone(entry));
	}

	setWeaponSkills(newWeaponSkills: Array<WeaponSkillValue>) {
		const current = this.slice().weaponSkills;
		const sorted = newWeaponSkills.map(entry => WeaponSkillValue.clone(entry)).sort((a, b) => a.skill - b.skill);
		if (arrayEquals(sorted, current, (a, b) => WeaponSkillValue.equals(a, b))) return;

		this.patch('weaponSkills', sorted);
	}

	getWeaponSkill(skill: WeaponSkill): number {
		return weaponSkillValue(this.slice().weaponSkills, skill);
	}

	setWeaponSkill(skill: WeaponSkill, value: number) {
		const others = this.slice().weaponSkills.filter(entry => entry.skill != skill);
		this.setWeaponSkills(value == MAX_WEAPON_SKILL ? others : [...others, WeaponSkillValue.create({ skill, value })]);
	}

	setDefaultHealingParams(hm: HealingModel, boss: Target = this.sim.encounter.primaryTarget) {
		const dualWield = boss.dualWield;
		if (hm.cadenceSeconds == 0) {
			let maxCadence = 1.5 * boss.swingSpeed;
			if (dualWield) {
				maxCadence /= 2;
			}
			hm.cadenceSeconds = 0.4;
			hm.cadenceVariation = maxCadence - hm.cadenceSeconds;
		}
		if (hm.hps == 0) {
			hm.hps = (0.25 * boss.minBaseDamage) / boss.swingSpeed;
			if (dualWield) {
				hm.hps *= 1.5;
			}
		}
	}

	enableHealing() {
		this.healingEnabled = true;
		const hm = this.getHealingModel();
		if (hm.cadenceSeconds == 0 || hm.hps == 0) {
			this.setDefaultHealingParams(hm);
			this.setHealingModel(hm);
		}
	}

	// Whether the raid's tank list holds the player.
	isTank(): boolean {
		return (this.getRaid()?.getTanks() || []).some(tank => UnitReference.equals(tank, this.makeUnitReference()));
	}

	getHealingModel(): HealingModel {
		// Make a defensive copy
		return HealingModel.clone(this.slice().healingModel);
	}

	// The healing model setHealingModel stores for `healingModel` when `boss` is the primary target.
	getHealingModelFor(healingModel: HealingModel, boss: Target): HealingModel {
		// Make a defensive copy
		const filled = HealingModel.clone(healingModel);
		// If we have enabled healing model and try to set 0s cadence or 0 incoming HPS, then set intelligent defaults instead based on boss parameters.
		// The same holds for any spec while the player tanks.
		if (this.healingEnabled || this.isTank()) {
			this.setDefaultHealingParams(filled, boss);
		}
		return filled;
	}

	setHealingModel(newHealingModel: HealingModel) {
		if (HealingModel.equals(this.slice().healingModel, newHealingModel)) return;

		this.patch('healingModel', this.getHealingModelFor(newHealingModel, this.sim.encounter.primaryTarget));
	}

	computeStatsEP(stats?: Stats): number {
		if (stats == undefined) {
			return 0;
		}
		return stats.computeEP(this.getEpWeights(), this.getEpChannels());
	}

	computeEnchantEP(enchant: Enchant, epPerWeaponDamage = 0): number {
		let ep = this.enchantEPCache.get(enchant.effectId);
		if (ep === undefined) {
			ep = this.computeStatsEP(Stats.fromProto(enchant.unitStats));
			this.enchantEPCache.set(enchant.effectId, ep);
		}
		return ep + enchantWeaponDamageEP(enchant, epPerWeaponDamage);
	}

	// What a point of damage on each hit of the slot's weapon is worth. A form's paw swings at the form's speed.
	computeWeaponDamageEP(slot: ItemSlot, weaponSpeed: number): number {
		const formSpeed = slot === ItemSlot.ItemSlotMainHand ? this.getSpecConfig().formSwingSpeed : undefined;
		return this.computeStatsEP(weaponDamageStatsBySlot(1, formSpeed ?? weaponSpeed, slot));
	}

	isEnchantRelevant(enchant: Enchant): boolean {
		return isEnchantRelevantFor(enchant, this.getSpecConfig());
	}

	// The suffix's stats are allocations per 10000 of the item's random property points, rounded per stat
	// the way they equip. Its pseudo stats are flat.
	computeRandomSuffixEP(randomSuffix: ItemRandomSuffix, randPropPoints: number): number {
		const key = `${randomSuffix.id}:${randPropPoints}`;
		let ep = this.randomSuffixEPCache.get(key);
		if (ep === undefined) {
			const stats = statArrayOf(randomSuffix.unitStats).map(allocation => Math.round((allocation * randPropPoints) / 10000));
			ep = this.computeStatsEP(new Stats(stats, pseudoStatArrayOf(randomSuffix.unitStats)));
			this.randomSuffixEPCache.set(key, ep);
		}
		return ep;
	}

	computeItemEP(item: Item, slot: ItemSlot): number {
		if (item == null) return 0;

		const epWeights = this.getEpWeights();
		const { weaponSkills = [], areaStats = [], mobTypeStats = [] } = item.scalingOptions[0] ?? {};
		const handSkills = weaponSkills.length ? this.handWeaponSkills(item, slot) : [];
		const areaTypes = areaStats.length ? encounterAreaTypes(this.sim.store.getState().encounter) : [];
		const mobTypes = mobTypeStats.length ? encounterMobTypes(this.sim.store.getState().encounter) : [];
		const cacheKey = `${item.id}-${handSkills.join(',')}-${areaTypes.join(',')}-${mobTypes.join(',')}-${JSON.stringify(epWeights)}`;

		const cached = this.itemEPCache[slot].get(cacheKey);
		if (cached !== undefined) return cached;

		const equippedItem = new EquippedItem({ item }).withDynamicStats();
		const itemStats = areaStats
			.filter(entry => areaTypes.includes(entry.areaType))
			.reduce((stats, entry) => stats.add(Stats.fromProto(entry.unitStats)), equippedItem.calcStats(slot));

		// If any target is of a mob type, the stats against it count in full. With targets of several, the best one prices the item.
		const versusStats = mobTypeStats
			.filter(entry => entry.mobTypes.some(mobType => mobTypes.includes(mobType)))
			.map(entry => itemStats.add(Stats.fromProto(entry.unitStats)));
		const statsEP = Math.max(...(versusStats.length ? versusStats : [itemStats]).map(stats => stats.computeEP(epWeights, this.getEpChannels())));

		// A random suffix item ranks at its best suffix, the one it equips with.
		const bestSuffix = item.randomSuffixOptions.length ? this.getBestRandomSuffix(item) : null;
		const suffixEP = bestSuffix ? this.computeRandomSuffixEP(bestSuffix, equippedItem.item.randPropPoints) : 0;

		let ep = statsEP + suffixEP;

		// Weapon skill counts for each melee hand whose weapon uses it, at that hand's weight.
		for (const { skill, value } of weaponSkills) {
			MELEE_HANDS.forEach(({ weaponSkill }, hand) => {
				if (handSkills[hand] === skill) ep += value * epWeights.getPseudoStat(weaponSkill);
			});
		}

		// unique items are slightly worse than non-unique because you can have only one.
		if (item.unique) {
			ep -= 0.01;
		}

		this.itemEPCache[slot].set(cacheKey, ep);
		return ep;
	}

	// The weapon skill of the main hand's and the off hand's weapon with the item in the slot.
	private handWeaponSkills(item: Item, slot: ItemSlot): Array<WeaponSkill | undefined> {
		const equipped = (handSlot: ItemSlot) => this.getEquippedItem(handSlot)?.item;
		const mainHand = slot === ItemSlot.ItemSlotMainHand ? item : equipped(ItemSlot.ItemSlotMainHand);
		const offHand =
			slot === ItemSlot.ItemSlotOffHand
				? item
				: slot === ItemSlot.ItemSlotMainHand && item.handType === HandType.HandTypeTwoHand
					? undefined
					: equipped(ItemSlot.ItemSlotOffHand);
		return [meleeWeaponSkillOf(mainHand), meleeWeaponSkillOf(offHand)];
	}

	// Whether the gear or the enabled item swap puts a weapon in the hand of the slot, the rule stat weights skip a
	// hand's weapon skill by.
	holdsWeaponIn(slot: ItemSlot): boolean {
		const swap = this.itemSwapSettings;
		return isHandWeapon(this.getEquippedItem(slot)?.item, slot) || (swap.getEnableItemSwap() && isHandWeapon(swap.getItem(slot)?.item, slot));
	}

	static ARMOR_SLOTS: Array<ItemSlot> = [
		ItemSlot.ItemSlotHead,
		ItemSlot.ItemSlotShoulder,
		ItemSlot.ItemSlotChest,
		ItemSlot.ItemSlotWrist,
		ItemSlot.ItemSlotHands,
		ItemSlot.ItemSlotLegs,
		ItemSlot.ItemSlotWaist,
		ItemSlot.ItemSlotFeet,
	];

	static WEAPON_SLOTS: Array<ItemSlot> = [ItemSlot.ItemSlotMainHand, ItemSlot.ItemSlotOffHand];

	// The game files give a quest reward no required level, since the quest carries it. Such an item is placed
	// by its item level, which tracks the level that equips it: 60 from item level 60, 5 below it otherwise.
	static requiredLevelOf(item: Item): number {
		if (item.reqLvl != 0) return item.reqLvl;
		const ilvl = baseIlvl(item);
		return ilvl >= Mechanics.CHARACTER_LEVEL ? Mechanics.CHARACTER_LEVEL : Math.max(1, ilvl - 5);
	}

	/** The Filters menu's Min ilvl, Max ilvl and Required level. A 0 leaves a bound unset. */
	static passesLevelFilters(item: Item, { minIlvl, maxIlvl, maxRequiredLevel }: Pick<DatabaseFilters, 'minIlvl' | 'maxIlvl' | 'maxRequiredLevel'>): boolean {
		const ilvl = () => baseIlvl(item);
		return (
			(maxRequiredLevel == 0 || Player.requiredLevelOf(item) <= maxRequiredLevel) &&
			(minIlvl == 0 || ilvl() >= minIlvl) &&
			(maxIlvl == 0 || ilvl() <= maxIlvl)
		);
	}

	/**
	 * The Filters menu's level, bonus, stat, armor, weapon and ranged checks for an item listed under `slot`. `suffixesOf`
	 * gives the random suffixes the item can roll, read only while a stat is picked.
	 */
	static passesItemFilters(item: Item, filters: DatabaseFilters, slot: ItemSlot, suffixesOf: (item: Item) => ReadonlyArray<ItemRandomSuffix>): boolean {
		if (!Player.passesLevelFilters(item, filters)) return false;

		// A picked area, mob type or creature group narrows the list to the items with a bonus in or against a picked one.
		if (
			(filters.areaTypes.length || filters.mobTypes.length || filters.creatureFamilies.length) &&
			!item.areaTypes.some(areaType => filters.areaTypes.includes(areaType)) &&
			!item.mobTypes.some(mobType => filters.mobTypes.includes(mobType)) &&
			!item.creatureFamilies.some(family => filters.creatureFamilies.includes(family))
		) {
			return false;
		}

		if (filters.itemQualities.length && !filters.itemQualities.includes(item.quality)) return false;

		if (filters.itemStats.length && !itemCarriesStats(item, suffixesOf(item), filters.itemStats)) return false;

		if (Player.ARMOR_SLOTS.includes(slot)) return filters.armorTypes.includes(item.armorType);

		if (Player.WEAPON_SLOTS.includes(slot)) {
			const minSpeed = slot == ItemSlot.ItemSlotMainHand ? filters.minMhWeaponSpeed : filters.minOhWeaponSpeed;
			const maxSpeed = slot == ItemSlot.ItemSlotMainHand ? filters.maxMhWeaponSpeed : filters.maxOhWeaponSpeed;
			return (
				filters.weaponTypes.includes(item.weaponType) &&
				!(minSpeed > 0 && item.weaponSpeed < minSpeed) &&
				!(maxSpeed > 0 && item.weaponSpeed > maxSpeed)
			);
		}

		if (slot == ItemSlot.ItemSlotRanged) {
			const { minRangedWeaponSpeed: minSpeed, maxRangedWeaponSpeed: maxSpeed } = filters;
			return (
				filters.rangedWeaponTypes.includes(item.rangedWeaponType) &&
				!(minSpeed > 0 && item.weaponSpeed < minSpeed) &&
				!(maxSpeed > 0 && item.weaponSpeed > maxSpeed)
			);
		}

		return true;
	}

	filterItemData<T>(itemData: Array<T>, getItemFunc: (val: T) => Item, slot: ItemSlot): Array<T> {
		const filters = this.sim.getFilters();

		const filterItems = (itemData: Array<T>, filterFunc: (item: Item) => boolean) => {
			return itemData.filter(itemElem => filterFunc(getItemFunc(itemElem)));
		};

		itemData = filterItems(itemData, item => Player.passesItemFilters(item, filters, slot, suffixed => this.getRandomSuffixes(suffixed)));

		if (Player.WEAPON_SLOTS.includes(slot)) {
			itemData = filterItems(itemData, item => (item.handType == HandType.HandTypeTwoHand ? filters.twoHandedWeapons : filters.oneHandedWeapons));
		}

		if (filters.newlyDiscoveredOnly) {
			itemData = filterItems(itemData, item => {
				const firstSeen = this.sim.db.getItemFirstSeen(item.id);
				return firstSeen !== undefined && isNewlyDiscovered(firstSeen);
			});
		}

		// Any filters nothing, and so does a value the enum does not list, which a binary link can carry.
		const faction = filters.factionFilter == FactionFilter.FactionFilterRace ? this.getFaction() : Faction.Unknown;
		if (faction != Faction.Unknown) {
			const kept = faction == Faction.Horde ? UIItem_FactionRestriction.HORDE_ONLY : UIItem_FactionRestriction.ALLIANCE_ONLY;
			itemData = filterItems(itemData, item => item.factionRestriction == kept || item.factionRestriction == UIItem_FactionRestriction.UNSPECIFIED);
		}

		// An item shows while one of its sources counts as ticked: its kind is ticked and, for a drop in a raid zone, that raid
		// is ticked too. PvP is a tag rather than a place, so unticking PvP hides every PvP item whatever its other sources.
		const pvpTicked = filters.sources.includes(SourceFilterOption.SourcePvp);
		const untickedRaidZones = new Set(filters.hiddenRaidZoneIds);
		itemData = filterItems(itemData, item => {
			if (!item.sources.length) return true;
			if (!pvpTicked && item.sources.some(itemSrc => itemSrc.source.oneofKind == 'pvp')) return false;
			return item.sources.some(itemSrc => sourceTicked(itemSrc, filters, untickedRaidZones));
		});

		return itemData;
	}

	filterEnchantData<T>(enchantData: Array<T>, getEnchantFunc: (val: T) => Enchant, slot: ItemSlot, currentEquippedItem: EquippedItem | null): Array<T> {
		if (!currentEquippedItem) {
			return enchantData;
		}

		const filters = this.sim.getFilters();
		const equippedEffectId = currentEquippedItem.enchant?.effectId;

		return enchantData.filter(enchantElem => {
			const enchant = getEnchantFunc(enchantElem);

			if (!enchantAppliesToItem(enchant, currentEquippedItem.item)) {
				return false;
			}

			return filters.showAllEnchants || enchant.effectId === equippedEffectId || this.isEnchantRelevant(enchant);
		});
	}

	makeUnitReference(): UnitReference {
		if (this.party == null) {
			return emptyUnitReference();
		} else {
			return newUnitReference(this.getRaidIndex());
		}
	}

	private toDatabase(): SimDatabase {
		const dbGear = this.getGear().toDatabase(this.sim.db);
		const dbItemSwapGear = this.itemSwapSettings.getGear().toDatabase(this.sim.db);
		const database = Database.mergeSimDatabases(dbGear, dbItemSwapGear);
		addRaidBuffItems(database, this.sim.db, this.getParty()?.getBuffs(), this.sim.raid.getDebuffs());
		return database;
	}

	toProto(forExport?: boolean, forSimming?: boolean, exportCategories?: Array<SimSettingCategories>): PlayerProto {
		const exportCategory = (cat: SimSettingCategories) => coversCategory(exportCategories, cat);

		const gear = this.getGear();
		const aplRotation = forSimming ? this.getResolvedAplRotation(forSimming) : omitDeep(this.aplRotation_, ['uuid']);

		let player = PlayerProto.create({
			apiVersion: CURRENT_API_VERSION,
			class: this.getClass(),
			database: forExport ? undefined : this.toDatabase(),
		});
		if (exportCategory(SimSettingCategories.Gear)) {
			PlayerProto.mergePartial(player, {
				equipment: gear.asSpec(),
				bonusStats: this.getBonusStats().toProto(),
				enableItemSwap: this.itemSwapSettings.getEnableItemSwap(),
				itemSwap: this.itemSwapSettings.toProto(),
			});
		}
		if (exportCategory(SimSettingCategories.Talents)) {
			PlayerProto.mergePartial(player, {
				talentsString: this.getTalentsString(),
			});
		}
		if (exportCategory(SimSettingCategories.Rotation)) {
			PlayerProto.mergePartial(player, {
				cooldowns: Cooldowns.create({
					hpPercentForDefensives: this.getSimpleCooldowns().hpPercentForDefensives,
				}),
				rotation: aplRotation,
			});
		}
		if (exportCategory(SimSettingCategories.Consumes)) {
			PlayerProto.mergePartial(player, {
				consumables: this.getConsumes(forSimming),
			});
		}
		if (exportCategory(SimSettingCategories.Miscellaneous)) {
			PlayerProto.mergePartial(player, {
				name: this.getName(),
				race: this.getRace(),
				profession1: this.getProfession1(),
				profession2: this.getProfession2(),
				prof1Rank: this.slice().prof1Rank,
				prof2Rank: this.slice().prof2Rank,
				reactionTimeMs: this.getReactionTime(),
				reactionTimeMaxMs: this.getReactionTimeMax(),
				channelClipDelayMs: this.getChannelClipDelay(),
				channelClipDelayMaxMs: this.getChannelClipDelayMax(),
				inFrontOfTarget: this.getInFrontOfTarget(),
				distanceFromTarget: this.getDistanceFromTarget(),
				weaponSkills: this.getWeaponSkills(),
				healingModel: this.getHealingModel(),
			});
			player = withSpec(this.getSpec(), player, this.getSpecOptions());
		}
		if (exportCategory(SimSettingCategories.External)) {
			PlayerProto.mergePartial(player, {
				buffs: this.getBuffs(),
			});
		}
		return player;
	}

	fromProto(proto: PlayerProto, includeCategories?: Array<SimSettingCategories>) {
		batch(() => {
			const loadCategory = (cat: SimSettingCategories) => coversCategory(includeCategories, cat);
			if (loadCategory(SimSettingCategories.Gear)) {
				this.setGear(proto.equipment ? this.sim.db.lookupEquipmentSpec(proto.equipment) : new Gear({}));
				this.itemSwapSettings.setItemSwapSettings(
					proto.enableItemSwap,
					proto.itemSwap ? this.sim.db.lookupItemSwap(proto.itemSwap) : new ItemSwapGear({}),
					Stats.fromProto(proto.itemSwap?.prepullBonusStats),
				);
				this.setBonusStats(Stats.fromProto(proto.bonusStats || UnitStats.create()));
				//this.setBulkEquipmentSpec(BulkEquipmentSpec.create()); // Do not persist the bulk equipment settings.
			}
			if (loadCategory(SimSettingCategories.Talents)) {
				this.setTalentsString(proto.talentsString);
			}
			if (loadCategory(SimSettingCategories.Rotation)) {
				if (proto.rotation?.type == APLRotationType.TypeUnknown) {
					if (!proto.rotation) {
						proto.rotation = APLRotation.create();
					}
					proto.rotation.type = APLRotationType.TypeAuto;
				}
				this.setAplRotation(proto.rotation || APLRotation.create());
				// A payload such as a SIML setup can hold the threshold outside the rotation. The timings stay the rotation's,
				// and a zero there, as in `cooldowns: {}`, leaves the rotation's threshold.
				if (proto.cooldowns?.hpPercentForDefensives) {
					this.setSimpleCooldowns({ ...this.getSimpleCooldowns(), hpPercentForDefensives: proto.cooldowns.hpPercentForDefensives });
				}
			}
			if (loadCategory(SimSettingCategories.Consumes)) {
				this.setConsumes(proto.consumables || ConsumesSpec.create());
			}
			if (loadCategory(SimSettingCategories.Miscellaneous)) {
				this.setSpecOptions(this.specTypeFunctions.optionsFromPlayer(proto));
				this.setName(proto.name);
				this.setRace(proto.race);
				this.setProfession1(proto.profession1);
				this.setProfession2(proto.profession2);
				this.setProfessionRanks(proto.prof1Rank, proto.prof2Rank);
				this.setReactionTime(proto.reactionTimeMs);
				this.setReactionTimeMax(proto.reactionTimeMaxMs);
				this.setChannelClipDelay(proto.channelClipDelayMs);
				this.setChannelClipDelayMax(proto.channelClipDelayMaxMs);
				this.setInFrontOfTarget(proto.inFrontOfTarget);
				this.setDistanceFromTarget(proto.distanceFromTarget);
				this.setWeaponSkills(proto.weaponSkills);
				this.setHealingModel(proto.healingModel || HealingModel.create());
			}
			if (loadCategory(SimSettingCategories.External)) {
				this.setBuffs(proto.buffs || IndividualBuffs.create());
			}
		});
	}

	clone(): Player<SpecType> {
		const newPlayer = new Player<SpecType>(this.playerSpec, this.sim);
		newPlayer.fromProto(this.toProto());
		return newPlayer;
	}

	applySharedDefaults() {
		batch(() => {
			// Every spec reacts between 150 and 350 ms (EV-0255).
			this.setReactionTime(150);
			this.setReactionTimeMax(350);
			this.setInFrontOfTarget(this.playerSpec.isTankSpec);
			this.setHealingModel(
				HealingModel.create({
					burstWindow: this.playerSpec.isTankSpec ? TANK_BURST_WINDOW : 0,
				}),
			);
			this.setSimpleCooldowns(
				Cooldowns.create({
					hpPercentForDefensives: this.playerSpec.isTankSpec ? 0.4 : 0,
				}),
			);
			this.setBonusStats(new Stats());
			this.setWeaponSkills([]);
		});
	}

	getBaseDefense(): number {
		return Mechanics.CHARACTER_LEVEL * 5;
	}

	getSpecConfig(): SpecConfigData<SpecType> {
		return this.specConfig;
	}

	// The rating channel percents the spec shows, which EP lets fall back to their rating's weight (Stats.computeEP).
	getEpChannels(): ReadonlyArray<PseudoStat> {
		return this.epChannels;
	}
}
