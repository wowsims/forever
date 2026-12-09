import type { Profession } from '@generated/proto/common';
import { DungeonDifficulty, type UIItem, type UIItemSource } from '@generated/proto/ui';
import i18n from '@i18n/config';
import type { Database } from '@sim/proto/database';
import { professionNames } from '@sim/proto/names';
import { pushTo } from '@sim/utils/collections';

/** The three drop categories share the `drop:` leaf keys. A drop's difficulty picks its category, so a stored tick keeps its key. */
export type DropsCategory = 'drop_dungeon' | 'drop_raid' | 'drop_world' | 'quest' | 'crafted' | 'rep' | 'soldBy';

export interface DropsNames {
	zone: (id: number) => string | null;
	npc: (id: number) => string | null;
	faction: (id: number) => string | null;
}

export const dropsNamesOf = (db: Database): DropsNames => ({
	zone: id => db.getZone(id)?.name ?? null,
	npc: id => db.getNpc(id)?.name ?? null,
	faction: id => db.getRepFaction(id)?.name ?? null,
});

const CATEGORIES: readonly DropsCategory[] = ['drop_dungeon', 'drop_raid', 'drop_world', 'quest', 'crafted', 'rep', 'soldBy'];
const DROP_CATEGORIES: ReadonlyMap<DungeonDifficulty, DropsCategory> = new Map([
	[DungeonDifficulty.DifficultyDungeon, 'drop_dungeon'],
	[DungeonDifficulty.DifficultyRaid, 'drop_raid'],
]);
const WORLD_DROP_KEY = 'drop:0:other:World Drop';
const OTHER_QUEST_KEY = 'quest:other';
const OTHER_VENDOR_KEY = 'soldBy:0';

const t = (key: string) => i18n.t(`bulk_tab.drops.sources.${key}`);

/** The leaf key a source counts under, or null for PvP and for a source with nothing to key on. */
const dropsSourceKey = (source: UIItemSource, names: DropsNames): string | null => {
	switch (source.source.oneofKind) {
		case 'drop': {
			const { zoneId, npcId, otherName } = source.source.drop;
			if (npcId > 0) return `drop:${zoneId}:${npcId}`;
			return otherName ? `drop:${zoneId}:other:${otherName}` : null;
		}
		case 'quest': {
			const { zoneId } = source.source.quest;
			return zoneId > 0 && names.zone(zoneId) !== null ? `quest:${zoneId}` : OTHER_QUEST_KEY;
		}
		case 'crafted':
			return `crafted:${source.source.crafted.profession}`;
		case 'rep':
			return `rep:${source.source.rep.repFactionId}`;
		case 'soldBy': {
			const { zoneId } = source.source.soldBy;
			return zoneId > 0 && names.zone(zoneId) !== null ? `soldBy:${zoneId}` : OTHER_VENDOR_KEY;
		}
		default:
			return null;
	}
};

/** Each key of the item once, in item order. */
export const dropsItemSourceKeys = (item: UIItem, names: DropsNames): string[] => {
	const keys = new Set<string>();
	for (const source of item.sources) {
		const key = dropsSourceKey(source, names);
		if (key !== null) keys.add(key);
	}
	return [...keys];
};

export const dropCategory = (difficulty: DungeonDifficulty): DropsCategory => DROP_CATEGORIES.get(difficulty) ?? 'drop_world';

// A zone's drops share one difficulty, so a drop leaf takes the category of the first source that keys to it.
const sourceCategory = (source: UIItemSource, key: string): DropsCategory =>
	source.source.oneofKind === 'drop' ? dropCategory(source.source.drop.difficulty) : (key.slice(0, key.indexOf(':')) as DropsCategory);

export interface DropsSourceLabel {
	label: string;
	/** The zone or the category, under the label. */
	detail: string;
}

export const dropsSourceLabel = (key: string, names: DropsNames): DropsSourceLabel => {
	const [category, first, second] = key.split(':');
	// A drop's key holds no difficulty, so a drop with no zone reads as a world drop. Only the other kinds name their category.
	const categoryLabel = () => t(`categories.${category}`);
	const id = Number(first);
	switch (category) {
		case 'drop': {
			if (second === 'other') {
				const name = key.slice(`drop:${first}:other:`.length);
				return { label: key === WORLD_DROP_KEY ? t('world_drop') : name, detail: id > 0 ? (names.zone(id) ?? String(id)) : t('categories.drop_world') };
			}
			return { label: names.npc(Number(second)) ?? `#${second}`, detail: names.zone(id) ?? String(id) };
		}
		case 'quest':
			return { label: key === OTHER_QUEST_KEY ? t('other_quests') : (names.zone(id) ?? String(id)), detail: categoryLabel() };
		case 'crafted':
			return { label: professionNames.get(id as Profession) ?? String(id), detail: categoryLabel() };
		case 'rep':
			return { label: names.faction(id) ?? String(id), detail: categoryLabel() };
		default:
			return { label: key === OTHER_VENDOR_KEY ? t('other_vendors') : (names.zone(id) ?? String(id)), detail: categoryLabel() };
	}
};

export interface DropsSourceNode {
	/** A category ('drop_dungeon'), a drop zone ('drop:<zoneId>') or a leaf key. */
	key: string;
	label: string;
	/** Items under the node, each once. */
	itemIds: readonly number[];
	/** Leaf keys under the node. A leaf lists itself. */
	leafKeys: readonly string[];
	children: readonly DropsSourceNode[];
}

/** The zone of a drop key ('drop:<zoneId>' and the leaves under it), 0 for a drop with no zone. */
export const dropsZoneId = (key: string): number => Number(key.split(':')[1]);

// Ties go by key, so siblings that share a label keep one order whatever items the tree is built from.
const byLabel = (a: DropsSourceNode, b: DropsSourceNode) => a.label.localeCompare(b.label) || a.key.localeCompare(b.key);

const parent = (key: string, label: string, children: DropsSourceNode[]): DropsSourceNode => ({
	key,
	label,
	itemIds: [...new Set(children.flatMap(child => child.itemIds))],
	leafKeys: children.flatMap(child => child.leafKeys),
	children,
});

/** Built from the items the phase lets through. A category with no item is left out. */
export const dropsSourceTree = (items: readonly UIItem[], names: DropsNames): DropsSourceNode[] => {
	const itemsByKey = new Map<string, number[]>();
	const categoryByKey = new Map<string, DropsCategory>();
	for (const item of items) {
		for (const key of dropsItemSourceKeys(item, names)) pushTo(itemsByKey, key, item.id);
		for (const source of item.sources) {
			const key = dropsSourceKey(source, names);
			if (key !== null && !categoryByKey.has(key)) categoryByKey.set(key, sourceCategory(source, key));
		}
	}

	const leaf = (key: string): DropsSourceNode => ({
		key,
		label: dropsSourceLabel(key, names).label,
		itemIds: itemsByKey.get(key)!,
		leafKeys: [key],
		children: [],
	});
	const leavesOf = (category: DropsCategory) => [...itemsByKey.keys()].filter(key => categoryByKey.get(key) === category).map(leaf);
	// A catch-all leaf sorts after the named ones.
	const withLastKey = (leaves: DropsSourceNode[], lastKey: string) => [
		...leaves.filter(l => l.key !== lastKey).sort(byLabel),
		...leaves.filter(l => l.key === lastKey),
	];
	// Zones by name, each with its bosses and then its other drops. A drop with no zone comes after the zones.
	const byZone = (leaves: DropsSourceNode[]) => {
		const zoned = new Map<number, DropsSourceNode[]>();
		const unzoned: DropsSourceNode[] = [];
		for (const node of leaves) {
			const zoneId = dropsZoneId(node.key);
			if (zoneId > 0) pushTo(zoned, zoneId, node);
			else unzoned.push(node);
		}
		const zones = [...zoned].map(([zoneId, nodes]) => {
			const bosses = nodes.filter(n => !n.key.includes(':other:')).sort(byLabel);
			const others = nodes.filter(n => n.key.includes(':other:')).sort(byLabel);
			return parent(`drop:${zoneId}`, names.zone(zoneId) ?? String(zoneId), [...bosses, ...others]);
		});
		return [...zones.sort(byLabel), ...unzoned.sort(byLabel)];
	};

	const tree: DropsSourceNode[] = [];
	for (const category of CATEGORIES) {
		const leaves = leavesOf(category);
		if (leaves.length === 0) continue;
		let children: DropsSourceNode[];
		if (category.startsWith('drop_')) {
			children = byZone(leaves);
		} else if (category === 'quest') {
			children = withLastKey(leaves, OTHER_QUEST_KEY);
		} else if (category === 'soldBy') {
			children = withLastKey(leaves, OTHER_VENDOR_KEY);
		} else {
			children = leaves.sort(byLabel);
		}
		tree.push(parent(category, t(`categories.${category}`), children));
	}
	return tree;
};

export type DropsNodeState = 'checked' | 'unchecked' | 'mixed';

/** A box over `total` things of which `ticked` are ticked. None of none reads unchecked. */
export const tickState = (ticked: number, total: number): DropsNodeState => {
	if (ticked === 0) return 'unchecked';
	return ticked === total ? 'checked' : 'mixed';
};

export const dropsNodeState = (node: DropsSourceNode, ticked: ReadonlySet<string>): DropsNodeState =>
	tickState(node.leafKeys.filter(key => ticked.has(key)).length, node.leafKeys.length);

/** The stored ticks after a node is ticked or unticked: sorted, each once, keys not in the tree kept. */
export const dropsTicksAfter = (ticked: readonly string[], node: Pick<DropsSourceNode, 'leafKeys'>, checked: boolean): string[] => {
	const next = new Set(ticked);
	for (const key of node.leafKeys) {
		if (checked) next.add(key);
		else next.delete(key);
	}
	return [...next].sort();
};

const tickedLeaves = (node: DropsSourceNode, ticked: ReadonlySet<string>): DropsSourceNode[] =>
	node.children.length === 0 ? (ticked.has(node.key) ? [node] : []) : node.children.flatMap(child => tickedLeaves(child, ticked));

interface DropsNodeTicks {
	/** Items under the ticked leaves, each once. */
	items: number;
	leaves: number;
}

export const dropsNodeTicks = (node: DropsSourceNode, ticked: ReadonlySet<string>): DropsNodeTicks => {
	const leaves = tickedLeaves(node, ticked);
	return { items: new Set(leaves.flatMap(leaf => leaf.itemIds)).size, leaves: leaves.length };
};

export interface DropsSourceChip {
	node: DropsSourceNode;
	/** The category of a source with no zone above it. */
	detail: string | null;
	/** What is ticked under a partly ticked zone, or null when the node is fully ticked. */
	ticks: DropsNodeTicks | null;
}

/**
 * One chip per fully ticked category. Under a category that is partly ticked, one chip per zone with a tick, which counts
 * its ticks when the zone is partly ticked, and one per ticked source with no zone above it. Ticks the tree does not
 * list give no chip.
 */
export const dropsSourceChips = (tree: readonly DropsSourceNode[], ticked: ReadonlySet<string>): DropsSourceChip[] => {
	const chips: DropsSourceChip[] = [];
	for (const category of tree) {
		const state = dropsNodeState(category, ticked);
		if (state === 'checked') chips.push({ node: category, detail: null, ticks: null });
		if (state !== 'mixed') continue;
		for (const child of category.children) {
			const childState = dropsNodeState(child, ticked);
			if (childState === 'unchecked') continue;
			chips.push({
				node: child,
				detail: child.children.length === 0 ? category.label : null,
				ticks: childState === 'mixed' ? dropsNodeTicks(child, ticked) : null,
			});
		}
	}
	return chips;
};

export const DROPS_SEARCH_MIN_LENGTH = 2;
const DROPS_SEARCH_GROUP_LIMIT = 8;

export interface DropsSearchHit {
	node: DropsSourceNode;
	/** A boss's zone. */
	detail: string | null;
	/** Where the query first sits in the label, as start and end index. */
	match: readonly [number, number];
}

interface DropsSearchGroup {
	category: DropsSourceNode;
	hits: DropsSearchHit[];
}

/** The nodes under a category whose label holds the query, in tree order. A category is never a hit. */
export const dropsSourceSearch = (tree: readonly DropsSourceNode[], query: string): DropsSearchGroup[] => {
	const needle = query.trim().toLowerCase();
	if (needle.length < DROPS_SEARCH_MIN_LENGTH) return [];
	const groups: DropsSearchGroup[] = [];
	for (const category of tree) {
		const hits: DropsSearchHit[] = [];
		const add = (node: DropsSourceNode, detail: string | null) => {
			const start = node.label.toLowerCase().indexOf(needle);
			if (start >= 0) hits.push({ node, detail, match: [start, start + needle.length] });
		};
		for (const child of category.children) {
			add(child, null);
			for (const leaf of child.children) add(leaf, child.label);
		}
		if (hits.length > 0) groups.push({ category, hits: hits.slice(0, DROPS_SEARCH_GROUP_LIMIT) });
	}
	return groups;
};

// Endgame dungeons ticks every dungeon whose loot reaches this level, rated as `dropsDungeonLevels` rates it.
export const DROPS_ENDGAME_LEVEL = 55;

type DropsQuickPickId = 'endgame_dungeons' | 'all_dungeons' | 'my_professions' | 'reputation' | 'world_drops';

export interface DropsQuickPick {
	id: DropsQuickPickId;
	keys: readonly string[];
}

interface DropsQuickPickContext {
	dungeonLevels: ReadonlyMap<number, number>;
	professions: readonly Profession[];
}

/** The picks that have a leaf to tick, in the card's order. */
export const dropsQuickPicks = (tree: readonly DropsSourceNode[], { dungeonLevels, professions }: DropsQuickPickContext): DropsQuickPick[] => {
	const leavesOf = (category: DropsCategory) => tree.find(node => node.key === category)?.leafKeys ?? [];
	const dungeons = tree.find(node => node.key === 'drop_dungeon')?.children ?? [];
	const crafted = new Set(professions.map(profession => `crafted:${profession}`));
	const picks: Array<[DropsQuickPickId, readonly string[]]> = [
		['endgame_dungeons', dungeons.filter(zone => (dungeonLevels.get(dropsZoneId(zone.key)) ?? 0) >= DROPS_ENDGAME_LEVEL).flatMap(zone => zone.leafKeys)],
		['all_dungeons', leavesOf('drop_dungeon')],
		['my_professions', leavesOf('crafted').filter(key => crafted.has(key))],
		['reputation', leavesOf('rep')],
		['world_drops', leavesOf('drop_world')],
	];
	return picks.filter(([, keys]) => keys.length > 0).map(([id, keys]) => ({ id, keys }));
};
