import { Faction, Profession } from '@generated/proto/common';
import { DungeonDifficulty, UIItem, UIItemSource } from '@generated/proto/ui';
import { professionNames } from '@sim/proto/names';
import { describe, expect, it, vi } from 'vitest';

import {
	DROPS_ENDGAME_LEVEL,
	dropsItemSourceKeys,
	type DropsNames,
	dropsNodeSelection,
	dropsNodeSelectionState,
	dropsQuickPicks,
	dropsSelectionAfter,
	dropsSourceChips,
	dropsSourceLabel,
	type DropsSourceNode,
	dropsSourceSearch,
	dropsSourceTree,
	dropsZoneGroups,
	selectionState,
} from './sources';

vi.mock('@i18n/config', () => ({
	default: { t: (key: string) => key },
}));

const SETUP_PICKS = 'bulk_tab.drops.setup.quick_picks';

const ZONES = new Map([
	[1583, 'Blackrock Spire'],
	[1584, 'Blackrock Depths'],
	[2557, 'Dire Maul'],
	[491, 'Razorfen Kraul'],
	[139, 'Eastern Plaguelands'],
	[2717, 'Molten Core'],
	[2677, 'Blackwing Lair'],
]);
const NPCS = new Map([
	[10363, 'General Drakkisath'],
	[9568, 'Overlord Wyrmthalak'],
	[9016, 'Bael’Gar'],
	[11502, 'Ragnaros'],
	[12118, 'Lucifron'],
	[11583, 'Nefarian'],
	[1847, 'Foulmane'],
]);
const FACTIONS = new Map([[529, 'Argent Dawn']]);
const NAMES: DropsNames = {
	zone: id => ZONES.get(id) ?? null,
	npc: id => NPCS.get(id) ?? null,
	faction: id => FACTIONS.get(id) ?? null,
};

// A dungeon drop unless `difficulty` says otherwise. A world drop is difficulty 0.
const drop = (fields: { zoneId?: number; npcId?: number; otherName?: string; difficulty?: DungeonDifficulty }) =>
	UIItemSource.create({
		source: { oneofKind: 'drop', drop: { difficulty: DungeonDifficulty.DifficultyDungeon, npcId: 0, zoneId: 0, otherName: '', category: '', ...fields } },
	});
const worldDrop = (fields: { zoneId?: number; npcId?: number; otherName?: string }) => drop({ ...fields, difficulty: DungeonDifficulty.DifficultyUnknown });
const quest = (fields: { zoneId: number; faction?: Faction }) =>
	UIItemSource.create({ source: { oneofKind: 'quest', quest: { id: 1, name: 'q', faction: Faction.Unknown, ...fields } } });
const crafted = (profession: Profession) => UIItemSource.create({ source: { oneofKind: 'crafted', crafted: { profession, spellId: 0 } } });
const rep = (repFactionId: number) => UIItemSource.create({ source: { oneofKind: 'rep', rep: { repFactionId, repLevel: 0, factionId: Faction.Unknown } } });
const soldBy = (fields: { zoneId: number }) =>
	UIItemSource.create({ source: { oneofKind: 'soldBy', soldBy: { npcId: 1, npcName: 'v', faction: Faction.Unknown, ...fields } } });
const pvp = (rankGear = false) => UIItemSource.create({ source: { oneofKind: 'pvp', pvp: { rankGear, faction: Faction.Unknown } } });

const item = (id: number, ...sources: UIItemSource[]) => UIItem.create({ id, sources });
const treeNode = (key: string, items: UIItem[] = [item(1, quest({ zoneId: 139 }), crafted(Profession.Alchemy))]): DropsSourceNode =>
	dropsSourceTree(items, NAMES).find(node => node.key === key)!;

describe('drops source tree', () => {
	it('keys each source kind as the shared contract names them, and PvP only for rank gear', () => {
		const keys = (source: UIItemSource) => dropsItemSourceKeys(UIItem.create({ id: 1, sources: [source] }), NAMES);
		expect(keys(drop({ zoneId: 1583, npcId: 10363 }))).toEqual(['drop:1583:10363']);
		expect(keys(drop({ zoneId: 491, otherName: 'Trash' }))).toEqual(['drop:491:other:Trash']);
		expect(keys(worldDrop({ otherName: 'World Drop' }))).toEqual(['drop:0:other:World Drop']);
		expect(keys(quest({ zoneId: 139 }))).toEqual(['quest:139']);
		expect(keys(quest({ zoneId: -264 }))).toEqual(['quest:other']);
		expect(keys(quest({ zoneId: 99999 }))).toEqual(['quest:other']);
		expect(keys(crafted(Profession.Blacksmithing))).toEqual([`crafted:${Profession.Blacksmithing}`]);
		expect(keys(rep(529))).toEqual(['rep:529']);
		expect(keys(soldBy({ zoneId: 0 }))).toEqual(['soldBy:0']);
		expect(keys(soldBy({ zoneId: 99999 }))).toEqual(['soldBy:0']);
		expect(keys(soldBy({ zoneId: 491 }))).toEqual(['soldBy:491']);
		expect(keys(pvp())).toEqual([]);
		expect(keys(pvp(true))).toEqual(['pvp:rank']);
	});

	it('lists each key of an item once, in item order', () => {
		const sources = [quest({ zoneId: 139 }), drop({ zoneId: 1583, npcId: 10363 }), quest({ zoneId: 139 })];
		expect(dropsItemSourceKeys(UIItem.create({ id: 1, sources }), NAMES)).toEqual(['quest:139', 'drop:1583:10363']);
	});

	it('groups dungeon drops by zone and boss, and counts each item once', () => {
		const tree = dropsSourceTree(
			[
				item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 })),
				item(2, drop({ zoneId: 1583, otherName: 'Trash' })),
				item(3, drop({ zoneId: 1584, npcId: 9016 })),
			],
			NAMES,
		);
		expect(tree.map(node => node.key)).toEqual(['drop_dungeon']);
		const dungeons = tree[0];
		expect(dungeons.label).toBe('bulk_tab.drops.sources.categories.drop_dungeon');
		expect(dungeons.children.map(node => node.key)).toEqual(['drop:1584', 'drop:1583']);
		const spire = dungeons.children[1];
		expect(spire.itemIds).toEqual([1, 2]);
		expect(spire.leafKeys).toEqual(['drop:1583:10363', 'drop:1583:9568', 'drop:1583:other:Trash']);
		expect(spire.children.map(node => node.label)).toEqual(['General Drakkisath', 'Overlord Wyrmthalak', 'Trash']);
		expect(dungeons.itemIds).toEqual([3, 1, 2]);
	});

	it('splits drops into Raids, Dungeons and World drops by their difficulty, with the zoneless world drop after the zones', () => {
		const tree = dropsSourceTree(
			[
				item(1, drop({ zoneId: 1583, npcId: 10363 })),
				item(2, drop({ zoneId: 2717, npcId: 11502, difficulty: DungeonDifficulty.DifficultyRaid })),
				item(3, worldDrop({ otherName: 'World Drop' })),
				item(4, worldDrop({ zoneId: 139, npcId: 1847 })),
			],
			NAMES,
		);
		expect(tree.map(node => [node.key, node.label])).toEqual([
			['drop_raid', 'bulk_tab.drops.sources.categories.drop_raid'],
			['drop_dungeon', 'bulk_tab.drops.sources.categories.drop_dungeon'],
			['drop_world', 'bulk_tab.drops.sources.categories.drop_world'],
		]);
		expect(tree[0].children.map(node => node.key)).toEqual(['drop:2717']);
		expect(tree[0].leafKeys).toEqual(['drop:2717:11502']);
		expect(tree[2].children.map(node => node.key)).toEqual(['drop:139', 'drop:0:other:World Drop']);
		expect(tree[2].leafKeys).toEqual(['drop:139:1847', 'drop:0:other:World Drop']);
	});

	it('reads a stored drop leaf under its new category', () => {
		const tree = dropsSourceTree([item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 }))], NAMES);
		expect(dropsNodeSelectionState(tree[0], new Set(['drop:1583:10363']))).toBe('mixed');
		expect(dropsNodeSelectionState(tree[0].children[0], new Set(['drop:1583:10363', 'drop:1583:9568']))).toBe('checked');
	});

	it('orders the categories and puts the catch-all quest and vendor leaves last', () => {
		const tree = dropsSourceTree(
			[
				item(1, soldBy({ zoneId: 0 }), soldBy({ zoneId: 491 })),
				item(2, rep(529), crafted(Profession.Alchemy)),
				item(3, quest({ zoneId: 99999 }), quest({ zoneId: 139 }), drop({ zoneId: 491, otherName: 'Trash' })),
				item(4, pvp(true)),
			],
			NAMES,
		);
		expect(tree.map(node => node.key)).toEqual(['drop_dungeon', 'quest', 'crafted', 'rep', 'soldBy', 'pvp']);
		expect(tree[1].children.map(node => node.key)).toEqual(['quest:139', 'quest:other']);
		expect(tree[4].children.map(node => node.key)).toEqual(['soldBy:491', 'soldBy:0']);
		expect(tree[4].leafKeys).toEqual(['soldBy:491', 'soldBy:0']);
	});

	it('leaves out a category no item reaches', () => {
		const tree = dropsSourceTree([item(1, crafted(Profession.Alchemy), pvp())], NAMES);
		expect(tree.map(node => node.key)).toEqual(['crafted']);
		expect(dropsSourceTree([item(2, pvp())], NAMES)).toEqual([]);
	});

	it('reads a node as checked, unchecked or mixed from its leaves', () => {
		const zone = dropsSourceTree([item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 }))], NAMES)[0].children[0];
		expect(dropsNodeSelectionState(zone, new Set())).toBe('unchecked');
		expect(dropsNodeSelectionState(zone, new Set(['drop:1583:10363']))).toBe('mixed');
		expect(dropsNodeSelectionState(zone, new Set(['drop:1583:10363', 'drop:1583:9568', 'quest:139']))).toBe('checked');
	});

	it('reads a box over nothing as unchecked, and one over some selected things as mixed', () => {
		expect(selectionState(0, 0)).toBe('unchecked');
		expect(selectionState(0, 3)).toBe('unchecked');
		expect(selectionState(2, 3)).toBe('mixed');
		expect(selectionState(3, 3)).toBe('checked');
	});

	it('selects and deselects a whole zone, sorted and each once, keeping the selection of other nodes', () => {
		const zone = dropsSourceTree([item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 }))], NAMES)[0].children[0];
		const selected = dropsSelectionAfter(['quest:139', 'drop:1583:9568', 'crafted:1'], zone, true);
		expect(selected).toEqual(['crafted:1', 'drop:1583:10363', 'drop:1583:9568', 'quest:139']);
		expect(dropsSelectionAfter([...selected, 'drop:1583:10363'], zone, false)).toEqual(['crafted:1', 'quest:139']);
	});

	it('keeps a selected key whose node the tree does not list', () => {
		expect(dropsSelectionAfter(['drop:2717:11502'], treeNode('quest'), true)).toContain('drop:2717:11502');
	});

	it('counts the items and leaves under a node’s selected leaves, each item once', () => {
		const spire = dropsSourceTree(
			[item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 })), item(2, drop({ zoneId: 1583, npcId: 9568 }))],
			NAMES,
		)[0];
		expect(dropsNodeSelection(spire, new Set())).toEqual({ items: 0, leaves: 0 });
		expect(dropsNodeSelection(spire, new Set(['drop:1583:9568']))).toEqual({ items: 2, leaves: 1 });
		expect(dropsNodeSelection(spire, new Set(['drop:1583:9568', 'drop:1583:10363', 'quest:139']))).toEqual({ items: 2, leaves: 2 });
	});
});

// Raids: Molten Core.
// Dungeons: Blackrock Spire with three bosses, Blackrock Depths with one, Dire Maul and Razorfen Kraul with their trash.
// Then a quest zone, two professions and a faction.
const wideTree = () =>
	dropsSourceTree(
		[
			item(1, drop({ zoneId: 1583, npcId: 10363 }), drop({ zoneId: 1583, npcId: 9568 })),
			item(2, drop({ zoneId: 1583, otherName: 'Trash' })),
			item(3, drop({ zoneId: 1584, npcId: 9016 })),
			item(4, drop({ zoneId: 2557, otherName: 'Trash' })),
			item(5, drop({ zoneId: 491, otherName: 'Trash' })),
			item(6, drop({ zoneId: 2717, npcId: 11502, difficulty: DungeonDifficulty.DifficultyRaid })),
			item(7, quest({ zoneId: 139 }), crafted(Profession.Alchemy), crafted(Profession.Blacksmithing), rep(529)),
		],
		NAMES,
	);
const SPIRE = ['drop:1583:10363', 'drop:1583:9568', 'drop:1583:other:Trash'];
const LEVELS = new Map([
	[1583, 60],
	[1584, DROPS_ENDGAME_LEVEL],
	[2557, 58],
	[491, DROPS_ENDGAME_LEVEL - 1],
	[2717, 60],
]);
const chipsOf = (selectedKeys: string[]) =>
	dropsSourceChips(wideTree(), new Set(selectedKeys)).map(
		({ node, detail, selection }) =>
			`${node.key}${detail ? ` (${detail})` : ''}${selection ? ` ${selection.leaves}/${node.leafKeys.length} items=${selection.items}` : ''}`,
	);

describe('drops source chips', () => {
	it('shows a fully selected category as one chip and nothing for no selection or a key the tree does not list', () => {
		expect(chipsOf([])).toEqual([]);
		expect(chipsOf(['drop:2717:11502', 'drop:9999:1'])).toEqual(['drop_raid']);
	});

	it('shows a fully selected zone as one chip, and a partly selected zone as one chip counting its selected leaves and their items', () => {
		expect(chipsOf(SPIRE)).toEqual(['drop:1583']);
		expect(chipsOf(SPIRE.slice(0, 2))).toEqual(['drop:1583 2/3 items=1']);
		expect(chipsOf(SPIRE.slice(1))).toEqual(['drop:1583 2/3 items=2']);
		expect(chipsOf(SPIRE.slice(0, 1))).toEqual(['drop:1583 1/3 items=1']);
	});

	it('deselects every selected leaf of a partly selected zone when its chip is removed, keeping the rest of the selection', () => {
		const selectedKeys = ['quest:139', ...SPIRE.slice(0, 2)];
		const [zone] = dropsSourceChips(wideTree(), new Set(selectedKeys));
		expect(zone.node.key).toBe('drop:1583');
		expect(dropsSelectionAfter(selectedKeys, zone.node, false)).toEqual(['quest:139']);
	});

	it('shows a selected source with no zone above it under its category', () => {
		expect(chipsOf(['quest:139', `crafted:${Profession.Alchemy}`])).toEqual([
			'quest',
			`crafted:${Profession.Alchemy} (bulk_tab.drops.sources.categories.crafted)`,
		]);
	});

	it('gives one chip per dungeon for the endgame dungeons, since a category not fully selected never collapses', () => {
		const endgame = dropsQuickPicks(wideTree(), { dungeonLevels: LEVELS, professions: [] }).find(pick => pick.id === 'endgame_dungeons')!;
		expect(chipsOf([...endgame.keys])).toEqual(['drop:1584', 'drop:1583', 'drop:2557']);
	});
});

describe('drops source search', () => {
	const search = (query: string) =>
		dropsSourceSearch(wideTree(), query).map(({ category, hits }) => [
			category.key,
			hits.map(({ node, detail }) => `${node.key}${detail ? ` (${detail})` : ''}`),
		]);

	it('finds zones and bosses by any part of their label, case aside, grouped by category in tree order with a boss’s zone', () => {
		expect(search('BLACKROCK')).toEqual([['drop_dungeon', ['drop:1584', 'drop:1583']]]);
		expect(search('  trash ')).toEqual([
			['drop_dungeon', ['drop:1583:other:Trash (Blackrock Spire)', 'drop:2557:other:Trash (Dire Maul)', 'drop:491:other:Trash (Razorfen Kraul)']],
		]);
		expect(search('ra')).toEqual([
			['drop_raid', ['drop:2717:11502 (Molten Core)']],
			[
				'drop_dungeon',
				[
					'drop:1583:10363 (Blackrock Spire)',
					'drop:1583:other:Trash (Blackrock Spire)',
					'drop:2557:other:Trash (Dire Maul)',
					'drop:491',
					'drop:491:other:Trash (Razorfen Kraul)',
				],
			],
		]);
	});

	it('marks where the query first sits in each hit’s label, case aside', () => {
		const matches = (query: string) => dropsSourceSearch(wideTree(), query).flatMap(({ hits }) => hits.map(({ node, match }) => [node.label, match]));
		expect(matches(' KRAUL')).toEqual([['Razorfen Kraul', [9, 14]]]);
		expect(matches('ra').slice(0, 3)).toEqual([
			['Ragnaros', [0, 2]],
			['General Drakkisath', [4, 6]],
			['Trash', [1, 3]],
		]);
	});

	it('never lists a category itself and finds nothing for a query shorter than two letters', () => {
		expect(search('bulk_tab')).toEqual([]);
		expect(search('b')).toEqual([]);
		expect(search(' ')).toEqual([]);
	});

	it('lists fewer than all hits of a category with many, the first ones in tree order', () => {
		const labels = Array.from({ length: 20 }, (_unused, index) => `Trash ${String(index).padStart(2, '0')}`);
		const tree = dropsSourceTree(
			labels.map((label, index) => item(index + 1, drop({ zoneId: 1583, otherName: label }))),
			NAMES,
		);
		const shown = dropsSourceSearch(tree, 'trash')[0].hits.map(({ node }) => node.label);
		expect(shown.length).toBeGreaterThan(1);
		expect(shown.length).toBeLessThan(labels.length);
		expect(shown).toEqual(labels.slice(0, shown.length));
	});
});

describe('drops quick picks', () => {
	const picks = (professions: Profession[] = []) =>
		Object.fromEntries(dropsQuickPicks(wideTree(), { dungeonLevels: LEVELS, professions }).map(pick => [pick.id, [...pick.keys].sort()]));

	it('selects the dungeons at the endgame level, every dungeon, each raid, the crafted sources of the player’s professions and every faction', () => {
		expect(picks([Profession.Blacksmithing, Profession.Mining])).toEqual({
			endgame_dungeons: ['drop:1583:10363', 'drop:1583:9568', 'drop:1583:other:Trash', 'drop:1584:9016', 'drop:2557:other:Trash'],
			all_dungeons: ['drop:1583:10363', 'drop:1583:9568', 'drop:1583:other:Trash', 'drop:1584:9016', 'drop:2557:other:Trash', 'drop:491:other:Trash'],
			'drop:2717': ['drop:2717:11502'],
			my_professions: [`crafted:${Profession.Blacksmithing}`],
			reputation: ['rep:529'],
		});
	});

	it('offers no pick the tree has nothing for: no world drops here, no professions without one the tree lists, and no raid pick without a raid', () => {
		expect(Object.keys(picks())).toEqual(['drop:2717', 'endgame_dungeons', 'all_dungeons', 'reputation']);
		expect(Object.keys(picks([Profession.Mining]))).not.toContain('my_professions');
		const noRaid = dropsSourceTree([item(1, drop({ zoneId: 1583, npcId: 10363 }))], NAMES);
		expect(dropsQuickPicks(noRaid, { dungeonLevels: LEVELS, professions: [] }).map(pick => pick.id)).toEqual(['endgame_dungeons', 'all_dungeons']);
	});

	it('gives each raid zone a pick named as the tree names it, in tree order ahead of the dungeon picks, and none to a raid drop with no zone', () => {
		const raid = (fields: { zoneId?: number; npcId?: number; otherName?: string }) => drop({ ...fields, difficulty: DungeonDifficulty.DifficultyRaid });
		const tree = dropsSourceTree(
			[
				item(1, raid({ zoneId: 2717, npcId: 11502 }), drop({ zoneId: 1583, npcId: 10363 })),
				item(2, raid({ zoneId: 2677, npcId: 11583 }), raid({ zoneId: 2717, npcId: 12118 }), raid({ otherName: 'Raid Trash' })),
				item(3, crafted(Profession.Blacksmithing)),
			],
			NAMES,
		);
		expect(tree.find(node => node.key === 'drop_raid')!.children.map(node => node.key)).toEqual(['drop:2677', 'drop:2717', 'drop:0:other:Raid Trash']);
		expect(dropsQuickPicks(tree, { dungeonLevels: LEVELS, professions: [Profession.Blacksmithing] })).toEqual([
			{ id: 'drop:2677', label: 'Blackwing Lair', keys: ['drop:2677:11583'] },
			{ id: 'drop:2717', label: 'Molten Core', keys: ['drop:2717:12118', 'drop:2717:11502'] },
			{ id: 'endgame_dungeons', label: `${SETUP_PICKS}.endgame_dungeons`, keys: ['drop:1583:10363'] },
			{ id: 'all_dungeons', label: `${SETUP_PICKS}.all_dungeons`, keys: ['drop:1583:10363'] },
			{ id: 'my_professions', label: `${SETUP_PICKS}.my_professions`, keys: [`crafted:${Profession.Blacksmithing}`] },
		]);
	});

	it('selects every world drop', () => {
		const tree = dropsSourceTree([item(1, worldDrop({ otherName: 'World Drop' }), worldDrop({ zoneId: 139, npcId: 1847 }))], NAMES);
		expect(dropsQuickPicks(tree, { dungeonLevels: new Map(), professions: [] })).toEqual([
			{ id: 'world_drops', label: `${SETUP_PICKS}.world_drops`, keys: ['drop:139:1847', 'drop:0:other:World Drop'] },
		]);
	});
});

describe('drops source labels', () => {
	it('labels a boss by its NPC under its zone, and a quest zone with no row as Other quests', () => {
		expect(dropsSourceLabel('drop:1583:10363', NAMES)).toEqual({ label: 'General Drakkisath', detail: 'Blackrock Spire' });
		expect(dropsSourceLabel('drop:491:other:Trash', NAMES)).toEqual({ label: 'Trash', detail: 'Razorfen Kraul' });
		expect(dropsSourceLabel('drop:0:other:World Drop', NAMES)).toEqual({
			label: 'bulk_tab.drops.sources.world_drop',
			detail: 'bulk_tab.drops.sources.categories.drop_world',
		});
		expect(dropsSourceLabel('quest:139', NAMES)).toEqual({ label: 'Eastern Plaguelands', detail: 'bulk_tab.drops.sources.categories.quest' });
		expect(dropsSourceLabel('quest:other', NAMES)).toEqual({
			label: 'bulk_tab.drops.sources.other_quests',
			detail: 'bulk_tab.drops.sources.categories.quest',
		});
		expect(dropsSourceLabel(`crafted:${Profession.Alchemy}`, NAMES)).toEqual({
			label: professionNames.get(Profession.Alchemy),
			detail: 'bulk_tab.drops.sources.categories.crafted',
		});
		expect(dropsSourceLabel('rep:529', NAMES)).toEqual({ label: 'Argent Dawn', detail: 'bulk_tab.drops.sources.categories.rep' });
		expect(dropsSourceLabel('soldBy:0', NAMES)).toEqual({
			label: 'bulk_tab.drops.sources.other_vendors',
			detail: 'bulk_tab.drops.sources.categories.soldBy',
		});
		expect(dropsSourceLabel('pvp:rank', NAMES)).toEqual({
			label: 'bulk_tab.drops.sources.rank_gear',
			detail: 'bulk_tab.drops.sources.categories.pvp',
		});
	});
});

describe('drops zone groups', () => {
	it('groups drop keys by zone, a zoneless drop as World, and quest and vendor keys with no zone as Other', () => {
		expect(
			dropsZoneGroups(['drop:1583:10363', 'drop:1583:9568', 'drop:2717:11502', 'drop:0:other:World Drop', 'quest:139', 'quest:other', 'soldBy:0'], NAMES),
		).toEqual([
			{ sourceType: 'drop', name: 'Blackrock Spire', keys: ['drop:1583:10363', 'drop:1583:9568'] },
			{ sourceType: 'drop', name: 'Molten Core', keys: ['drop:2717:11502'] },
			{ sourceType: 'drop', name: 'World', keys: ['drop:0:other:World Drop'] },
			{ sourceType: 'quest', name: 'Eastern Plaguelands', keys: ['quest:139'] },
			{ sourceType: 'quest', name: 'Other', keys: ['quest:other'] },
			{ sourceType: 'soldBy', name: 'Other', keys: ['soldBy:0'] },
		]);
	});

	it('names a crafted key by its profession, a rep key by its faction and the rank gear key as itself', () => {
		expect(dropsZoneGroups([`crafted:${Profession.Alchemy}`, 'rep:529', 'pvp:rank'], NAMES)).toEqual([
			{ sourceType: 'crafted', name: 'Alchemy', keys: [`crafted:${Profession.Alchemy}`] },
			{ sourceType: 'rep', name: 'Argent Dawn', keys: ['rep:529'] },
			{ sourceType: 'pvp', name: 'Rank gear', keys: ['pvp:rank'] },
		]);
	});
});
