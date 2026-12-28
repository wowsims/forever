import type { IconEnumValueConfig } from '@features/inputs/configs';
import * as InputHelpers from '@features/inputs/input_helpers';
import type { StatFilterScope } from '@features/stat-filters/model/stat_filters';
import { STAT_GROUPS } from '@features/stat-filters/model/stat_groups';
import { Class, ConsumableType, ConsumesSpec, PseudoStat, Stat } from '@generated/proto/common';
import { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { translateGivenStat, translatePseudoStat, translateStat } from '@i18n/localization';
import { BOSS_LEVEL } from '@sim/constants/mechanics';
import type { StoreField } from '@sim/hooks/useStoreField';
import { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { Database } from '@sim/proto/database';
import { channelRatingOf, pseudoStatArrayOf, statArrayOf, UnitStat, unitStatsOf } from '@sim/proto/stats';
import { consumableAllowed, consumableOrderOf, consumablePseudoStatsOf, consumableStatsOf, consumableUniverse, orderedByEp } from '@sim/settings/consumables';
import { pushTo } from '@sim/utils/collections';
import { formatList } from '@sim/utils/format';
import { memoLast } from '@sim/utils/misc';

import { ArcaneIntellect, GENERATED_OVERWRITING_BUFFS } from './buffs_debuffs_auto_gen';

export type ConsumableIdField =
	| 'resourcePotId'
	| 'defensivePotId'
	| 'offensivePotId'
	| 'conjuredId'
	| 'flaskId'
	| 'foodId'
	| 'explosiveId'
	| 'mhImbueId'
	| 'ohImbueId'
	| 'mhWeaponImbueId'
	| 'ohWeaponImbueId'
	| 'swapMhImbueId'
	| 'swapOhImbueId'
	| 'swapMhWeaponImbueId'
	| 'swapOhWeaponImbueId';

export interface ConsumableRelevance {
	// The stat rule, which the consumables stat filter moves.
	relevant: (consumable: Consumable, player: Player<any>) => boolean;
}

export interface ConsumableInputOptions {
	consumesFieldName: ConsumableIdField;
	// A condition on top of relevance, for the one picker a consumable's kind shares with another.
	includeIf?: (consumable: Consumable, player: Player<any>) => boolean;
	// While this holds, the picker also hides a consumable when it offers an upgrade to it (`upgradesOf`).
	hideOutclassedWhen?: (player: Player<any>) => boolean;
	showWhen?: (player: Player<any>) => boolean;
	tooltip?: string;
}

// The class, race and profession decide whether a consumable is offered at all, picked or not. The
// minimum level and the stat rule only trim what is offered: a consumable already picked stays
// offered below the level or with its stats hidden, marked as kept.
const trimmed = (consumable: Consumable, relevance: ConsumableRelevance, player: Player<any>) =>
	belowMinLvl(consumable, player) || !relevance.relevant(consumable, player);

const belowMinLvl = (consumable: Consumable, player: Player<any>): boolean =>
	consumable.lvl < player.sim.getMinConsumableLvl(consumable.type) && !player.getSpecConfig().consumablesAtAnyLevel?.includes(consumable.id);

// Whether every amount in `a` is at least the one at its index in `b`, a missing one counting as 0.
const atLeast = (a: ReadonlyArray<number>, b: ReadonlyArray<number>): boolean => {
	for (let i = 0; i < Math.max(a.length, b.length); i++) if ((a[i] ?? 0) < (b[i] ?? 0)) return false;
	return true;
};

const grantsAtLeast = (a: Consumable, b: Consumable): boolean =>
	atLeast(statArrayOf(a.unitStats), statArrayOf(b.unitStats)) && atLeast(pseudoStatArrayOf(a.unitStats), pseudoStatArrayOf(b.unitStats));

// A consumable all of whose worth is in its stats and percents. One granting a stat only against some
// mob types or in some zones, or granting no stat or percent, is never compared.
const comparable = (consumable: Consumable): boolean =>
	!consumable.mobTypeStats.length &&
	!consumable.zoneStats.length &&
	(statArrayOf(consumable.unitStats).some(value => value !== 0) || pseudoStatArrayOf(consumable.unitStats).some(value => value !== 0));

// The upgrades to each consumable: those granting as much or more of every stat and percent, and more of at least
// one. Of two consumables granting exactly the same, neither is an upgrade to the other.
const upgradesOf = (consumables: ReadonlyArray<Consumable>): Map<Consumable, Array<Consumable>> => {
	const candidates = consumables.filter(comparable);
	const isUpgrade = (a: Consumable, b: Consumable) => grantsAtLeast(a, b) && !grantsAtLeast(b, a);
	return new Map(candidates.map(consumable => [consumable, candidates.filter(other => isUpgrade(other, consumable))]));
};

const offeredTo =
	(consumable: Consumable, relevance: ConsumableRelevance, picked: (player: Player<any>) => boolean, includeIf?: ConsumableInputOptions['includeIf']) =>
	(player: Player<any>) =>
		consumableAllowed(consumable, player) && (!trimmed(consumable, relevance, player) || picked(player)) && (!includeIf || includeIf(consumable, player));

// Defaults are the stats and percents the spec weighs consumables by and the stats it displays (a
// pseudo-stat by its root rating). The universe adds every one a consumable grants. A default no
// consumable grants stays in the universe, so the defaults show in full.
const grantedByDatabase = new WeakMap<Database, UnitStat[]>();
const scopeByPlayer = new WeakMap<Player<any>, { db: Database; scope: StatFilterScope }>();

export const consumableFilterScope = (player: Player<any>, db: Database): StatFilterScope => {
	const cached = scopeByPlayer.get(player);
	if (cached?.db === db) return cached.scope;
	let granted = grantedByDatabase.get(db);
	if (!granted) {
		granted = consumableUniverse(db.getConsumables(), db);
		grantedByDatabase.set(db, granted);
	}
	const specConfig = player.getSpecConfig();
	const displayed = (specConfig.displayStats ?? []).filter(unitStat => unitStat.hasRootStat()).map(unitStat => unitStat.getRootStat());
	const stats = consumableStatsOf({ epStats: [...specConfig.epStats, ...displayed], consumableStats: specConfig.consumableStats });
	const defaults = unitStatsOf({ stats, pseudoStats: consumablePseudoStatsOf(specConfig) });
	const pool = new Set([...defaults, ...granted].map(stat => stat.getKey()));
	const scope = { defaults, universe: UnitStat.getAll().filter(stat => pool.has(stat.getKey())) };
	scopeByPlayer.set(player, { db, scope });
	return scope;
};

const STORE_FIELDS: Array<StoreField> = ['consumables', 'gear', 'profession1', 'profession2', 'prof1Rank', 'prof2Rank', 'race', 'sim:filters'];

// Every field a consumable picker reads: `itemSwap` because the swap imbues' includeIf reads the swap
// weapons and their showWhen whether item swap is on.
const CONSUMABLE_PICKER_FIELDS: ReadonlyArray<StoreField> = [...STORE_FIELDS, 'itemSwap'];

// The fields the inputs with an overwritten badge read. The badges follow the raid buffs' inputs, since a raid buff
// turned on overwrites the scrolls and elixirs of its stat.
export const OVERWRITTEN_PICKER_FIELDS: ReadonlyArray<StoreField> = [...CONSUMABLE_PICKER_FIELDS, 'raid:buffs'];

// The fields the explosive inputs read. A stun explosive's badge follows the encounter's targets.
export const EXPLOSIVE_PICKER_FIELDS: ReadonlyArray<StoreField> = [...CONSUMABLE_PICKER_FIELDS, 'encounter:targets'];

export const makeConsumableInput = (consumables: ReadonlyArray<Consumable>, relevance: ConsumableRelevance, options: ConsumableInputOptions) =>
	consumablePicker(
		consumables,
		relevance,
		options,
		consumes => consumes[options.consumesFieldName],
		(consumes, newValue) => ({ ...consumes, [options.consumesFieldName]: newValue }),
	);

// The spec's list a grouped consumable is picked into: an elixir's elixir ids, anything else's extra ids.
const idListOf = (consumable: Consumable): 'elixirIds' | 'extraIds' => (consumable.type === ConsumableType.ConsumableTypeElixir ? 'elixirIds' : 'extraIds');

// What a consumable grants of the stats and percents that every one of the consumables grants, summed.
const sharedAmountOf = (consumables: ReadonlyArray<Consumable>): ((consumable: Consumable) => number) => {
	const sharedIn = (amountsOf: (consumable: Consumable) => ReadonlyArray<number>): Array<number> => {
		const [first] = consumables;
		if (!first) return [];
		return amountsOf(first).flatMap((_, index) => (consumables.every(consumable => (amountsOf(consumable)[index] ?? 0) > 0) ? [index] : []));
	};
	const total = (amounts: ReadonlyArray<number>, indices: ReadonlyArray<number>) => indices.reduce((sum, index) => sum + amounts[index], 0);
	const stats = sharedIn(consumable => statArrayOf(consumable.unitStats));
	const pseudoStats = sharedIn(consumable => pseudoStatArrayOf(consumable.unitStats));
	return consumable => total(statArrayOf(consumable.unitStats), stats) + total(pseudoStatArrayOf(consumable.unitStats), pseudoStats);
};

// One exclusive group's pick: at most one of the group's consumables in the spec's elixir and extra ids. Its options
// go by the stat they all grant before their EP, so the Strength pick puts Juju Power's 30 Strength above Elixir of
// Ferocity's 18 Strength and 18 Agility.
export const makeConsumableGroupInput = (consumables: ReadonlyArray<Consumable>, relevance: ConsumableRelevance, tooltip: string) => {
	const ids = new Set(consumables.map(consumable => consumable.id));
	const lists = new Map(consumables.map(consumable => [consumable.id, idListOf(consumable)]));
	return consumablePicker(
		consumables,
		relevance,
		{ tooltip, rankOf: sharedAmountOf(consumables) },
		consumes => consumes.elixirIds.find(id => ids.has(id)) ?? consumes.extraIds.find(id => ids.has(id)) ?? 0,
		(consumes, newValue) => {
			const picked = {
				...consumes,
				elixirIds: consumes.elixirIds.filter(id => !ids.has(id)),
				extraIds: consumes.extraIds.filter(id => !ids.has(id)),
			};
			if (newValue) picked[lists.get(newValue)!].push(newValue);
			return picked;
		},
	);
};

function consumablePicker(
	consumables: ReadonlyArray<Consumable>,
	relevance: ConsumableRelevance,
	options: Omit<ConsumableInputOptions, 'consumesFieldName'> & { rankOf?: (consumable: Consumable) => number },
	pickOf: (consumes: ConsumesSpec) => number,
	withPick: (consumes: ConsumesSpec, newValue: number) => ConsumesSpec,
): InputHelpers.TypedIconEnumPickerConfig<Player<any>, number> {
	const byId = new Map(consumables.map(consumable => [consumable.id, consumable]));
	const pickedOf = (consumable: Consumable) => (player: Player<any>) => pickOf(player.getConsumes()) === consumable.id;
	const offered = new Map(consumables.map(consumable => [consumable, offeredTo(consumable, relevance, pickedOf(consumable), options.includeIf)]));
	const { hideOutclassedWhen } = options;
	const upgrades = hideOutclassedWhen ? upgradesOf(consumables) : new Map<Consumable, Array<Consumable>>();
	// A trim like the level and the stat rule, so a picked outclassed consumable stays offered, marked as kept.
	const outclassed = (consumable: Consumable, player: Player<any>) =>
		!!hideOutclassedWhen?.(player) && !!upgrades.get(consumable)?.some(upgrade => offered.get(upgrade)!(player));
	const values: Array<IconEnumValueConfig<Player<any>, number>> = consumables.map(consumable => ({
		value: consumable.id,
		actionId: ActionId.fromItemId(consumable.id),
		showWhen: player => offered.get(consumable)!(player) && (pickedOf(consumable)(player) || !outclassed(consumable, player)),
	}));
	const none: IconEnumValueConfig<Player<any>, number> = { value: 0 };
	const ordered = memoLast<Array<IconEnumValueConfig<Player<any>, number>>>();
	return {
		type: 'iconEnum',
		tooltip: options.tooltip,
		values: (player: Player<any>) => {
			const order = consumableOrderOf(player);
			return ordered([order.weights, order.epChannels, order.mobType, order.zoneId], () => [
				none,
				...orderedByEp(values, value => byId.get(value.value)!, order).sort(
					(a, b) => (options.rankOf?.(byId.get(b.value)!) ?? 0) - (options.rankOf?.(byId.get(a.value)!) ?? 0),
				),
			]);
		},
		equals: (a: number, b: number) => a === b,
		zeroValue: 0,
		storeField: CONSUMABLE_PICKER_FIELDS,
		showWhen: options.showWhen,
		keptBy: (player: Player<any>, value: number) => {
			const picked = byId.get(value);
			return !!picked && (trimmed(picked, relevance, player) || outclassed(picked, player));
		},
		getValue: (player: Player<any>) => pickOf(player.getConsumes()),
		setValue: (player: Player<any>, newValue: number) => {
			const consumes = player.getConsumes();
			if (pickOf(consumes) === newValue) return;
			player.setConsumes(withPick(consumes, newValue));
		},
	};
}

// The consumable rides along so a row of these can be ordered by the EP it adds.
export type ConsumeToggle = InputHelpers.TypedIconPickerConfig<Player<any>, boolean> & { consumable: Consumable };

// A consumable picked any number at a time into the spec's extra ids. It reads as picked from the elixir ids too, and
// leaves both lists when unpicked, since a saved setting may hold it there.
export function makeIdListInput(consumable: Consumable, relevance: ConsumableRelevance, includeIf?: ConsumableInputOptions['includeIf']): ConsumeToggle {
	const picked = (player: Player<any>) => {
		const { elixirIds, extraIds } = player.getConsumes();
		return elixirIds.includes(consumable.id) || extraIds.includes(consumable.id);
	};
	return {
		consumable,
		type: 'icon',
		actionId: ActionId.fromItemId(consumable.id),
		states: 2,
		storeField: STORE_FIELDS,
		showWhen: offeredTo(consumable, relevance, picked, includeIf),
		keptBy: (player: Player<any>, value: boolean) => value && trimmed(consumable, relevance, player),
		getValue: picked,
		setValue: (player: Player<any>, newValue: boolean) => {
			const consumes = player.getConsumes();
			const lists = { elixirIds: consumes.elixirIds.filter(id => id !== consumable.id), extraIds: consumes.extraIds.filter(id => id !== consumable.id) };
			if (newValue) lists.extraIds.push(consumable.id);
			player.setConsumes({ ...consumes, ...lists });
		},
	};
}

// The keys of the stats and percents the consumable grants. Its armor of either kind counts as Armor too, the row the
// character stats panel shows it in.
const grantedKeys = (consumable: Consumable): Set<string> => {
	const stats = new Set(statArrayOf(consumable.unitStats).flatMap((value, stat) => (value > 0 ? [stat as Stat] : [])));
	if (stats.has(Stat.StatArmorNoMods) || stats.has(Stat.StatBonusArmor)) stats.add(Stat.StatArmor);
	const pseudoStats = new Set(pseudoStatArrayOf(consumable.unitStats).flatMap((value, pseudoStat) => (value > 0 ? [pseudoStat as PseudoStat] : [])));
	return new Set(unitStatsOf({ stats, pseudoStats }).map(stat => stat.getKey()));
};

// The groups in the order the spec's character stats panel shows the stat every consumable of a group grants. The
// panel's headed groups (`STAT_GROUPS`) come first and its health and mana after them. A group whose consumables share
// no stat the spec shows goes last, and groups that tie keep their order.
export const inDisplayOrder = <T extends ReadonlyArray<Consumable>>(groups: ReadonlyArray<T>, displayStats: ReadonlyArray<UnitStat>): Array<T> => {
	const panel = [...STAT_GROUPS.filter(group => group.key !== 'primary'), ...STAT_GROUPS.filter(group => group.key === 'primary')];
	const shown = new Set(displayStats.map(stat => stat.getKey()));
	const order = new Map(
		panel
			.flatMap(group => group.stats)
			.filter(stat => shown.has(stat.getKey()))
			.map((stat, index) => [stat.getKey(), index]),
	);
	const rankOf = (group: T) => Math.min(Number.MAX_SAFE_INTEGER, ...sharedKeys(group).map(key => order.get(key) ?? Number.MAX_SAFE_INTEGER));
	const ranks = new Map(groups.map(group => [group, rankOf(group)]));
	return [...groups].sort((a, b) => ranks.get(a)! - ranks.get(b)!);
};

// The keys of the stats and percents every consumable of the group grants.
const sharedKeys = (group: ReadonlyArray<Consumable>): Array<string> => {
	const [first, ...rest] = group.map(grantedKeys);
	return [...(first ?? [])].filter(key => rest.every(keys => keys.has(key)));
};

// The index of the first group whose shared stat the consumable grants, or -1.
export const groupGrantingTheSame = (consumable: Consumable, groups: ReadonlyArray<ReadonlyArray<Consumable>>): number => {
	const granted = grantedKeys(consumable);
	return groups.findIndex(group => sharedKeys(group).some(key => granted.has(key)));
};

export const countsWithTheElixirs = (consumable: Consumable): boolean =>
	consumable.type === ConsumableType.ConsumableTypeElixir ||
	(consumable.type === ConsumableType.ConsumableTypeScroll && !consumable.stacksWithElixirs) ||
	consumable.countsWithElixirs;

interface Grants {
	name: string;
	// Each stat and percent the pick or buff grants, by stat or percent.
	amounts: Map<string, number>;
}

interface PickGrants extends Grants {
	consumable: Consumable;
}

const grantsOf = (consumable: Consumable): PickGrants => {
	const amounts = new Map<string, number>();
	statArrayOf(consumable.unitStats).forEach((value, stat) => value > 0 && amounts.set(`stat ${stat}`, value));
	pseudoStatArrayOf(consumable.unitStats).forEach((value, pseudoStat) => value > 0 && amounts.set(`percent ${pseudoStat}`, value));
	return { consumable, name: consumable.name, amounts };
};

// The raid buffs that overwrite picks, each with its input and what it grants.
const OVERWRITING_BUFFS = GENERATED_OVERWRITING_BUFFS.map(buff => ({
	config: buff.config,
	grants: {
		name: buff.config.label ?? '',
		amounts: new Map(Object.entries(buff.stats ?? {}).map(([stat, amount]): [string, number] => [`stat ${stat}`, amount!])),
	},
}));

// Whether the picks grant at least as much of every amount, false for no amounts at all.
const matchedBy = (amounts: Map<string, number>, picks: ReadonlyArray<Grants>): boolean =>
	amounts.size > 0 && [...amounts].every(([key, value]) => picks.some(pick => (pick.amounts.get(key) ?? 0) >= value));

// What a pick loses to one other pick or raid buff: the names of the stats and percents that one outbids.
interface Lost {
	by: Grants;
	stats: Array<string>;
}

// The names of the stats and percents behind amount keys, a rating's three channel percents as the rating, one Crit.
const statNamesOf = (keys: ReadonlyArray<string>): Array<string> => {
	const names = keys.map(key => {
		const [kind, id] = key.split(' ');
		if (kind === 'stat') return translateGivenStat(Number(id));
		const rating = channelRatingOf(Number(id));
		return rating === undefined ? translatePseudoStat(Number(id)) : translateStat(rating);
	});
	return [...new Set(names)];
};

// What the amounts lose to the rivals, one entry per rival that outbids some of them, with those stats and percents,
// each under the rival granting the most of it, in the order the amounts list them. A rival with `ties` outbids an
// equal amount too.
function lostTo(amounts: Map<string, number>, rivals: ReadonlyArray<{ other: Grants; ties: boolean }>): Array<Lost> {
	const lost = new Map<Grants, Array<string>>();
	for (const [key, value] of amounts) {
		let by: Grants | undefined;
		for (const { other, ties } of rivals) {
			const amount = other.amounts.get(key) ?? 0;
			if ((amount > value || (ties && amount === value)) && (!by || amount > by.amounts.get(key)!)) by = other;
		}
		if (by) pushTo(lost, by, key);
	}
	return [...lost].map(([by, keys]) => ({ by, stats: statNamesOf(keys) }));
}

const tying = (rivals: ReadonlyArray<Grants>) => rivals.map(other => ({ other, ties: true }));

// Elixir stacking in R-0054. A pick is set aside when the other picks and the raid buffs grant as much of
// everything it grants. The picks are set aside one at a time, those granting the fewest stats and
// percents first and, among those, the one later in the spec's lists first, so of two that grant the same
// only one is. One granting nothing the picker can read is never set aside. A pick left loses to a raid
// buff of an equal amount, and to a pick of an equal amount earlier in the lists.
function elixirOverwrites(
	picks: ReadonlyArray<PickGrants>,
	buffs: ReadonlyArray<Grants>,
): { full: Map<number, Array<Lost>>; partly: Map<number, Array<Lost>> } {
	const order = picks.map((entry, index) => ({ entry, index })).sort((a, b) => a.entry.amounts.size - b.entry.amounts.size || b.index - a.index);
	let counted = [...picks];
	const setAside: Array<PickGrants> = [];
	for (const { entry } of order) {
		const others = counted.filter(other => other !== entry);
		if (!matchedBy(entry.amounts, [...others, ...buffs])) continue;
		counted = others;
		setAside.push(entry);
	}
	const partly = new Map<number, Array<Lost>>();
	counted.forEach((entry, index) => {
		const rivals = [...counted.flatMap((other, i) => (other === entry ? [] : [{ other, ties: i < index }])), ...tying(buffs)];
		const lost = lostTo(entry.amounts, rivals);
		if (lost.length) partly.set(entry.consumable.id, lost);
	});
	const full = new Map(setAside.map(entry => [entry.consumable.id, lostTo(entry.amounts, tying([...counted, ...buffs]))]));
	return { full, partly };
}

// One line per pick or buff that overwrites some of what the pick grants.
const overwrittenTooltipOf = (lost: ReadonlyArray<Lost>): string =>
	lost.map(({ by, stats }) => i18n.t('settings_tab.consumables.overwritten_tooltip', { stats: formatList(stats), name: by.name })).join('\n');

// The overwriting raid buff the sim turns on whatever the inputs say (`AddRaidBuffs`): Arcane Intellect for every
// mage (sim/mage/mage.go).
const turnedOnBySim = (player: Player<any>, config: (typeof OVERWRITING_BUFFS)[number]['config']): boolean =>
	config === ArcaneIntellect && player.getClass() === Class.ClassMage;

// The grants of the overwriting raid buffs that are on, by their input or because the sim turns them on.
const buffsOn = (player: Player<any>) =>
	OVERWRITING_BUFFS.filter(buff => buff.config.getValue(player) || turnedOnBySim(player, buff.config)).map(buff => buff.grants);

/** What a pick or an option loses, and to what. */
export interface Overwritten {
	tooltip: string;
	// Whether the pick keeps some of what it grants while it loses the rest.
	partly: boolean;
}

/**
 * What a field's elixirs and scrolls lose to the raid buffs that are on and to the picks (R-0054), before one is picked.
 * Food, flasks and the other consumables stack, so nothing overwrites them. `field` holds the ids of all its options,
 * filtered or not: a pick in the field clears the others, so picks among them do not count. The buffs and the picks are
 * read once, for the whole list.
 */
export const besideOtherPicks = (player: Player<any>, field: ReadonlyArray<unknown>) => {
	const db = Database.getSync();
	const counted = (id: unknown): PickGrants | undefined => {
		const consumable = typeof id === 'number' ? db.getConsumable(id) : undefined;
		return consumable && countsWithTheElixirs(consumable) ? grantsOf(consumable) : undefined;
	};
	const { elixirIds, extraIds } = player.getConsumes();
	const listed = [...elixirIds, ...extraIds].flatMap(id => counted(id) ?? []);
	// Of each exclusive group only the first pick counts, as the sim selects them.
	const picks = listed.filter(
		({ consumable: { id, groupKey } }, index) =>
			!field.includes(id) && (!groupKey || listed.findIndex(other => other.consumable.groupKey === groupKey) === index),
	);
	const rivals: Array<Grants> = [...picks, ...buffsOn(player)];
	return {
		overwritten: (id: unknown): Overwritten | undefined => {
			const amounts = counted(id)?.amounts ?? new Map<string, number>();
			const lost = lostTo(amounts, tying(rivals));
			return lost.length ? { tooltip: overwrittenTooltipOf(lost), partly: !matchedBy(amounts, rivals) } : undefined;
		},
		/**
		 * The name of the pick or the raid buff that gives as much of the stat the field's options share as any of those
		 * offered: Elixir of the Mongoose for the Agility field. Undefined where one of them would add to it.
		 */
		coverOf: (offered: ReadonlyArray<unknown>): string | undefined => {
			const [first, ...rest] = field.flatMap(id => counted(id)?.amounts ?? []);
			const shared = [...(first?.keys() ?? [])].filter(key => rest.every(amounts => amounts.has(key)));
			// One that stacks with the picks adds to it whatever they give.
			const most = new Map(shared.map(key => [key, Math.max(...offered.map(id => counted(id)?.amounts.get(key) ?? Infinity))]));
			return matchedBy(most, rivals) ? lostTo(most, tying(rivals))[0].by.name : undefined;
		},
	};
};

// The overwritten badges of the elixir and scroll picks, read off the picks among `counted` in the spec's elixir and
// extra ids and the raid buffs that are on. A badge answers for a consumable as if it were picked in place of its
// group's pick. Of each exclusive group only the first pick counts, as the sim selects them
// (`selectedConsumableIDs` in sim/core/consumes.go).
export function overwrittenTooltips(counted: ReadonlyArray<Consumable>) {
	const grants = new Map(counted.map(consumable => [consumable.id, grantsOf(consumable)]));
	const groupOf = new Map(counted.map(consumable => [consumable.id, consumable.groupKey]));
	// The elixir pass of each set of picks asked for since the picks or the raid buffs last changed.
	const memo = memoLast<Map<string, ReturnType<typeof elixirOverwrites>>>();
	const elixirPass = (player: Player<any>, id: number) => {
		const { elixirIds, extraIds } = player.getConsumes();
		const listed = [...new Set([...elixirIds, ...extraIds])].filter(pick => grants.has(pick));
		const buffs = buffsOn(player);
		const cache = memo([listed.join(), buffs.map(buff => buff.name).join()], () => new Map());
		const group = groupOf.get(id);
		const withId = listed.map(pick => (group && groupOf.get(pick) === group ? id : pick));
		if (!withId.includes(id)) withId.push(id);
		const picked = withId.filter((pick, index) => {
			const pickGroup = groupOf.get(pick);
			return !pickGroup || withId.findIndex(other => groupOf.get(other) === pickGroup) === index;
		});
		const key = picked.join();
		const picks = picked.flatMap(pick => grants.get(pick) ?? []);
		if (!cache.has(key)) cache.set(key, elixirOverwrites(picks, buffs));
		return cache.get(key)!;
	};
	const pick = (player: Player<any>, id: number): Overwritten | undefined => {
		if (!id) return undefined;
		const { full, partly } = elixirPass(player, id);
		const lost = full.get(id) ?? partly.get(id);
		return lost && { tooltip: overwrittenTooltipOf(lost), partly: partly.has(id) };
	};
	return {
		pick,
		// The same for a toggle of a consumable that counts with the elixirs, picked or not.
		toggle: (consumable: Consumable) => ({ overwritten: (player: Player<any>) => pick(player, consumable.id) }),
	};
}

// The badge of a stun explosive, one line for each stun-immune target by name and level. A target is immune at the boss
// level or above, a level of 0 counting as the boss level, as the sim sets `StunImmune` (sim/core/target.go, EV-0088).
// The swatch dims while every target is immune.
export const stunImmuneOf = (consumable: Consumable | undefined, player: Player<any>): Overwritten | undefined => {
	if (!consumable?.stun) return undefined;
	const targets = player.sim.encounter.getTargets();
	const lines = targets.flatMap((target, index) => {
		const level = target.level || BOSS_LEVEL;
		if (level < BOSS_LEVEL) return [];
		const name = target.name || `${i18n.t('settings_tab.encounter.target')} ${index + 1}`;
		return [i18n.t('settings_tab.consumables.stun_immune_tooltip', { name, level })];
	});
	if (!lines.length) return undefined;
	return { tooltip: [...new Set(lines)].join('\n'), partly: lines.length < targets.length };
};
