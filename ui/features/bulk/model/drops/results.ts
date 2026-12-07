import type { Faction, ItemSlot } from '@generated/proto/common';
import type { UIItem } from '@generated/proto/ui';
import type { BulkDropsCombined, BulkRankedResult, BulkResults, TopGearResult } from '@sim/bulk/types';
import { type BulkSimItemSlot, getBulkItemSlotFromSlot } from '@sim/bulk/utils';
import type { Database } from '@sim/proto/database';
import type { EquippedItem } from '@sim/proto/equipped_item';
import type { Gear } from '@sim/proto/gear';
import type { BulkDropsOrder } from '@sim/state/sim_store';
import { pushTo } from '@sim/utils/collections';
import { percentOf } from '@sim/utils/math';

import { buildTieChains, hasPairedDiffToBaseline, isTiedWithBaseline, pairedMargin95, rowConf95, simsAsBaseline } from '../results/tie_chains';
import { dropsFactionItems, wornIdSet } from './items';
import { dropsLevelItemById } from './settings';
import { dropsItemSourceKeys, type DropsNames, dropsNamesOf, type DropsSourceLabel, dropsSourceLabel } from './sources';

/** Resolves through the faction filter but not the phase filter, as `dropsItemLookup` builds it. */
export type DropsItemLookup = (id: number) => UIItem | undefined;

/** Each item as the faction filter leaves it, phase ignored, so a run's rows and the worn gear stay resolvable after a phase switch. */
const dropsItemLookup = (itemById: (id: number) => UIItem | undefined, faction: Faction): DropsItemLookup => {
	const resolved = new Map<number, UIItem | undefined>();
	return id => {
		if (!resolved.has(id)) {
			const item = itemById(id);
			resolved.set(id, item && dropsFactionItems([item], faction)[0]);
		}
		return resolved.get(id);
	};
};

/** The item's name, or `#<id>` for an item the lookup does not resolve. */
export const dropsItemName = (id: number, itemById: DropsItemLookup): string => itemById(id)?.name ?? `#${id}`;

// The first entry with the largest value.
const largest = <T>(entries: readonly T[], value: (entry: T) => number): T | undefined =>
	entries.reduce<T | undefined>((top, entry) => (top === undefined || value(entry) > value(top) ? entry : top), undefined);

/** The one item a single-change row wears that is not among the current gear's `wornIdSet`, or null for the current gear's row. */
export const dropsNewItem = (gear: Gear, worn: ReadonlySet<number>): EquippedItem | null =>
	gear.asArray().find(equipped => equipped !== null && !worn.has(equipped.id)) ?? null;

/**
 * DPS over the current gear's. On a row with a paired difference it is that difference, which may come from a run the
 * cache stored or end at another count than the current gear's, so the averages never decide it. It is 0 on a row that
 * sims as the current gear, and the gap between the averages on any other row.
 */
export const dropsGap = (row: TopGearResult, current: TopGearResult): number => {
	if (hasPairedDiffToBaseline(row)) return row.pairedDpsDiffToBaseline;
	return simsAsBaseline(row, current) ? 0 : row.dpsMetrics.avg - current.dpsMetrics.avg;
};

/**
 * The DPS and 95% ± a row shows. A row paired with the current gear shows the current gear's DPS plus `dropsGap`, ± its
 * paired error at 95%, so it reads its paired gain at whatever count it ended on. A row that sims as the current gear
 * shows the current gear's DPS. The current gear's row and a row with no paired difference show their own mean and ±.
 */
export const dropsRowDps = (row: TopGearResult, current: TopGearResult, iterations: number): { avg: number; plusMinus: number } =>
	hasPairedDiffToBaseline(row) || simsAsBaseline(row, current)
		? { avg: current.dpsMetrics.avg + dropsGap(row, current), plusMinus: pairedMargin95(row) }
		: { avg: row.dpsMetrics.avg, plusMinus: rowConf95(row, iterations) };

/** Above the current gear by `dropsGap` and told apart from it. */
const isDropsUpgrade = (row: TopGearResult, current: TopGearResult, iterations: number): boolean =>
	dropsGap(row, current) > 0 && !isTiedWithBaseline(row, current, iterations);

export interface DropsResultItem {
	itemId: number;
	/** The item's best row: slot, hand and enchant. Its proven upgrade with the largest gain, else its row with the largest gain. */
	best: BulkRankedResult;
	/** Every row of the item that is a proven upgrade, largest gain first. It is empty when none is. */
	upgradeRows: readonly BulkRankedResult[];
	upgrade: boolean;
	/** `dropsGap` of the best row, negative for a loss. */
	gain: number;
}

/** Largest `dropsGap` first. Equal gains keep their order. */
export const byGain = <T extends TopGearResult>(rows: readonly T[], current: TopGearResult): T[] =>
	[...rows].sort((a, b) => dropsGap(b, current) - dropsGap(a, current));

// `lookupEquipmentSpec` packs a result's items into the first free slot each fits. So a ring or trinket simmed in the
// second slot beside an empty first one reads as the first slot's candidate, and the two rows show one gear with one
// result. The first row stands for both.
const distinctGear = <T extends TopGearResult>(rows: readonly T[]): T[] =>
	rows.filter((row, index) => !rows.slice(0, index).some(earlier => earlier.gear.equals(row.gear)));

/** By the best row's gain, largest first, with the current gear's row left out. */
const dropsResultItems = (results: BulkResults): DropsResultItem[] => {
	const { originalGearResults: current, iterations } = results;
	const worn = wornIdSet(results.currentGear);
	const rowsById = new Map<number, BulkRankedResult[]>();
	for (const row of results.chains.flat()) {
		const newItem = dropsNewItem(row.gear, worn);
		if (newItem) pushTo(rowsById, newItem.id, row);
	}
	return [...rowsById]
		.map(([itemId, rows]) => {
			const ranked = distinctGear(byGain(rows, current));
			const proven = ranked.filter(row => isDropsUpgrade(row, current, iterations));
			const best = proven[0] ?? ranked[0];
			return { itemId, best, upgradeRows: proven, upgrade: proven.length > 0, gain: dropsGap(best, current) };
		})
		.sort((a, b) => b.gain - a.gain);
};

/** The item's source keys among the run's ticked ones. */
const runSourceKeys = (id: number, runSources: ReadonlySet<string>, names: DropsNames, itemById: DropsItemLookup): string[] => {
	const item = itemById(id);
	return item ? dropsItemSourceKeys(item, names).filter(key => runSources.has(key)) : [];
};

export interface DropsSourceGroup {
	key: string;
	label: DropsSourceLabel;
	/** Best first. */
	items: readonly DropsResultItem[];
	/** Worn items this source drops, shown as "worn". */
	wornIds: readonly number[];
	upgrades: number;
}

/** A drop names its zone as the card's detail. Any other source names its category, so a quest or vendor zone is not read as a drop zone. */
export const dropsSourceText = (key: string, names: DropsNames): string => {
	const { label, detail } = dropsSourceLabel(key, names);
	return key.startsWith('drop:') ? label : `${label} (${detail})`;
};

export interface DropsRowDetails {
	/** Null on the current gear's row. */
	newItem: EquippedItem | null;
	/** The slot the new item sits in, or undefined on the current gear's row. */
	slot: ItemSlot | undefined;
	/** The run's sources of the new item as `dropsSourceText` names them. The list is empty on the current gear's row. */
	sources: string[];
}

/** By row, each row's new item, its slot and the run's sources of it. */
export const dropsRowDetails = (
	results: BulkResults,
	runSources: ReadonlySet<string>,
	names: DropsNames,
	itemById: DropsItemLookup,
): Map<BulkRankedResult, DropsRowDetails> => {
	const worn = wornIdSet(results.currentGear);
	return new Map(
		results.chains.flat().map(row => {
			const newItem = dropsNewItem(row.gear, worn);
			const slot = newItem ? row.gear.getItemSlots().find(candidate => row.gear.getEquippedItem(candidate)?.id === newItem.id) : undefined;
			const sources = newItem ? runSourceKeys(newItem.id, runSources, names, itemById).map(key => dropsSourceText(key, names)) : [];
			return [row, { newItem, slot, sources }];
		}),
	);
};

/** The upgrade with the largest gain, or undefined when none upgrades. */
export const topUpgrade = (items: readonly DropsResultItem[]) =>
	largest(
		items.filter(entry => entry.upgrade),
		entry => entry.gain,
	);

// The largest gain among a card's upgrades, so a tied row above them does not lead the card. On a card with none it is its first item's.
const bestGain = (group: DropsSourceGroup) => (topUpgrade(group.items) ?? group.items[0]).gain;

// Best gain first, groups with no upgrade last.
const byBestGain = (a: DropsSourceGroup, b: DropsSourceGroup) => Number(b.upgrades > 0) - Number(a.upgrades > 0) || bestGain(b) - bestGain(a);

/** One card per ticked leaf the run's rows reach, best gain first, groups with no upgrade last. */
const dropsSourceGroups = (
	items: readonly DropsResultItem[],
	runSources: ReadonlySet<string>,
	currentGear: Gear,
	itemById: DropsItemLookup,
	names: DropsNames,
): DropsSourceGroup[] => {
	const itemsByKey = new Map<string, DropsResultItem[]>();
	for (const entry of items) {
		for (const key of runSourceKeys(entry.itemId, runSources, names, itemById)) pushTo(itemsByKey, key, entry);
	}
	const wornByKey = new Map<string, number[]>();
	for (const id of wornIdSet(currentGear)) {
		for (const key of runSourceKeys(id, runSources, names, itemById)) pushTo(wornByKey, key, id);
	}
	return [...itemsByKey]
		.map(([key, groupItems]) => ({
			key,
			label: dropsSourceLabel(key, names),
			items: groupItems,
			wornIds: wornByKey.get(key) ?? [],
			upgrades: groupItems.filter(entry => entry.upgrade).length,
		}))
		.sort(byBestGain);
};

// The card's upgrades over its strip, worn items included, as its "N of M" reads.
const upgradeShare = (group: DropsSourceGroup) => group.upgrades / (group.items.length + group.wornIds.length);

const byShare = (a: DropsSourceGroup, b: DropsSourceGroup) => upgradeShare(b) - upgradeShare(a) || bestGain(b) - bestGain(a);

/**
 * Best gain first, groups with no upgrade last. Cards whose best upgrade ties with the best upgrade of the card leading
 * them go by upgrade share, then best gain. Each tie is with the leader, never chained through a neighbour, so a card can
 * only pass cards within the error of its own gain.
 */
const recommendedOrder = (groups: readonly DropsSourceGroup[], iterations: number): DropsSourceGroup[] => {
	const sorted = [...groups].sort(byBestGain);
	const runs: Array<{ leader: TopGearResult; groups: DropsSourceGroup[] }> = [];
	for (const group of sorted.filter(entry => entry.upgrades > 0)) {
		const top = topUpgrade(group.items)!.best;
		const run = runs.at(-1);
		if (run && buildTieChains([run.leader, top], null, iterations).length === 1) run.groups.push(group);
		else runs.push({ leader: top, groups: [group] });
	}
	return [...runs.flatMap(run => run.groups.sort(byShare)), ...sorted.filter(group => !group.upgrades)];
};

/**
 * The cards of a Drops run, and what built them: the items through the faction the run started on and no phase filter, so
 * a run's items keep their cards after a phase switch. The level cutoff applies, so a stale tick on a source the tree
 * hides makes no card.
 */
export const dropsRunGroups = (db: Database, results: BulkResults, runSources: readonly string[], runFaction: Faction) => {
	const itemById = dropsItemLookup(dropsLevelItemById(db), runFaction);
	const names = dropsNamesOf(db);
	const runKeys: ReadonlySet<string> = new Set(runSources);
	const items = dropsResultItems(results);
	const groups = dropsSourceGroups(items, runKeys, results.currentGear, itemById, names);
	return { itemById, names, runKeys, items, groups };
};

/** A combined set beats the current gear by more than its 95% margin, the rule a single upgrade passes. An unpaired set never does. */
const isProvenCombined = (set: BulkDropsCombined): boolean => set.margin > 0 && set.gain > set.margin;

/**
 * A card's combined gain as it shows: its DPS on the current gear's, and its gain and margin in % of the combined
 * request's own baseline (`marginPct` 0 to leave it out). `proven` is true when the gain clears that margin, as a single
 * upgrade must. `leftOut` names the upgrades a conflict kept out.
 */
export interface DropsCombinedView {
	dps: number;
	pct: number;
	marginPct: number;
	proven: boolean;
	items: readonly string[];
	leftOut: readonly string[];
}

export const dropsCombinedView = (set: BulkDropsCombined, currentDps: number, itemById: DropsItemLookup): DropsCombinedView => ({
	dps: currentDps + set.gain,
	pct: percentOf(set.gain, set.baselineDps),
	marginPct: percentOf(set.margin, set.baselineDps),
	proven: isProvenCombined(set),
	items: set.itemIds.map(id => dropsItemName(id, itemById)),
	leftOut: set.leftOutIds.map(id => dropsItemName(id, itemById)),
});

/**
 * The cards in the Bosses view's order, where `zone` goes by the label's detail, a drop's zone or any other source's
 * category. Groups with no upgrade come last under every order but `zone`, where they come last in their zone.
 */
export const dropsOrderedGroups = (
	groups: readonly DropsSourceGroup[],
	order: BulkDropsOrder,
	iterations: number,
	combined: ReadonlyMap<string, BulkDropsCombined> | null,
): DropsSourceGroup[] => {
	switch (order) {
		case 'recommended':
			return recommendedOrder(groups, iterations);
		case 'gain':
			return [...groups].sort(byBestGain);
		case 'upgrades':
			return [...groups].sort((a, b) => b.upgrades - a.upgrades || byShare(a, b));
		case 'zone':
			return recommendedOrder(groups, iterations).sort((a, b) => a.label.detail.localeCompare(b.label.detail));
		case 'combined': {
			const of = (group: DropsSourceGroup) => combined?.get(group.key);
			return [...groups].sort((a, b) => {
				const [setA, setB] = [of(a), of(b)];
				if (setA === undefined || setB === undefined) return Number(setA === undefined) - Number(setB === undefined) || byBestGain(a, b);
				return Number(isProvenCombined(setB)) - Number(isProvenCombined(setA)) || setB.gain - setA.gain;
			});
		}
	}
};

// The rows the Items view shows, largest gain first: the current gear's row and each item's proven upgrade rows, or its
// best row when it has none. When `source` is given, they hold one source's items only, as its card in `groups` holds them.
const dropsItemRows = (
	results: BulkResults,
	items: readonly DropsResultItem[],
	{ source, groups }: { source: string | null; groups: readonly DropsSourceGroup[] },
): BulkRankedResult[] => {
	const shown = source === null ? items : (groups.find(group => group.key === source)?.items ?? []);
	const kept = new Set([results.originalGearResults, ...shown.flatMap(entry => (entry.upgrade ? entry.upgradeRows : [entry.best]))]);
	return byGain(
		results.chains.flat().filter(row => kept.has(row)),
		results.originalGearResults,
	);
};

/** The Items view's chains by gain, over the rows it shows. When `source` is given, they hold one source's items only. */
export const dropsItemChains = (
	results: BulkResults,
	items: readonly DropsResultItem[],
	options: { source: string | null; groups: readonly DropsSourceGroup[] },
): BulkRankedResult[][] => buildTieChains(dropsItemRows(results, items, options), results.originalGearResults, results.iterations);

export interface DropsSlotSection {
	slot: BulkSimItemSlot;
	/** The items with a proven upgrade among the section's rows, counted once however many slots they upgrade. */
	upgrades: number;
	/** Largest gain first, tied rows chained within the section alone. */
	chains: BulkRankedResult[][];
}

/**
 * The Items view by slot: the rows `dropsItemChains` shows but the current gear's, one section per slot group the new
 * item sits in, in equipment order, as the items dialog groups them. A dual wielder's hands are one group.
 */
export const dropsSlotSections = (
	results: BulkResults,
	items: readonly DropsResultItem[],
	options: {
		source: string | null;
		groups: readonly DropsSourceGroup[];
		rowDetails: ReadonlyMap<BulkRankedResult, DropsRowDetails>;
		canDualWield: boolean;
	},
): DropsSlotSection[] => {
	const { rowDetails, canDualWield } = options;
	const upgradeRows = new Set(items.flatMap(entry => entry.upgradeRows));
	const rowsBySlot = new Map<BulkSimItemSlot, BulkRankedResult[]>();
	for (const row of dropsItemRows(results, items, options)) {
		const { slot } = rowDetails.get(row)!;
		if (slot !== undefined) pushTo(rowsBySlot, getBulkItemSlotFromSlot(slot, canDualWield), row);
	}
	return [...rowsBySlot]
		.sort(([a], [b]) => a - b)
		.map(([slot, rows]) => ({
			slot,
			upgrades: new Set(rows.filter(row => upgradeRows.has(row)).map(row => rowDetails.get(row)!.newItem!.id)).size,
			chains: buildTieChains(rows, null, results.iterations),
		}));
};

/**
 * Why a run's results no longer describe the player. `gear`: the worn gear differs from the gear the run started on.
 * `picks`: the gear is the run's, and the picked items went from `from` to `to`.
 */
export type DropsStale = { kind: 'gear' } | { kind: 'picks'; from: number; to: number };

/** Null while the worn gear and the picks are the run's. Both pick lists are sorted, as `dropsPickedItemIds` gives them. */
export const dropsStale = (results: BulkResults, gear: Gear, runPicks: readonly number[], picks: readonly number[]): DropsStale | null => {
	if (!results.currentGear.equals(gear)) return { kind: 'gear' };
	if (runPicks.length !== picks.length || runPicks.some((id, index) => id !== picks[index]))
		return { kind: 'picks', from: runPicks.length, to: picks.length };
	return null;
};

export interface DropsSummary {
	current: BulkRankedResult;
	/** The upgrade with the largest gain, or null when nothing upgrades. */
	best: DropsResultItem | null;
	/** The Recommended order's first card, whatever order the view shows, or null when no card holds an upgrade. */
	farmFirst: DropsSourceGroup | null;
}

export const dropsSummary = (results: BulkResults, items: readonly DropsResultItem[], groups: readonly DropsSourceGroup[]): DropsSummary => {
	const [first] = recommendedOrder(groups, results.iterations);
	return { current: results.originalGearResults, best: topUpgrade(items) ?? null, farmFirst: first?.upgrades ? first : null };
};
