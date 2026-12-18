import { Faction } from '@generated/proto/common';
import { DungeonDifficulty, type UIItem as Item, type UIItemSource as ItemSource, type UIZone } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateAreaType } from '@i18n/localization';
import type { Database } from '@sim/proto/database';
import { difficultyNames, professionNames, REP_LEVEL_NAMES } from '@sim/proto/names';
import type { GameTooltipLine } from '@ui-kit/GameTooltip';
import { itemQualityClassName } from '@ui-kit/utils/css';

import { itemSlotName } from './item_tooltip';

const joined = (parts: ReadonlyArray<string | undefined>) => parts.filter(Boolean).join(' · ') || undefined;

/** What the tooltip reads from the item database. */
export type SourceDatabase = Pick<Database, 'getAllItems' | 'getZone' | 'getNpc' | 'getRepFaction'>;

export interface SourceTooltipInput {
	source: ItemSource;
	/** The item the source was shown for, lit among the source's items. */
	itemId: number;
	db: SourceDatabase;
	/** The profession and skill a recipe asks for, by its spell id, from the tooltip files. */
	recipeSkill: (spellId: number) => { n: string; r?: number } | undefined;
}

export interface SourceTooltipParts {
	name: string;
	subline?: string;
	tags: Array<string>;
	lines: Array<GameTooltipLine>;
}

// The rows a list shows before the rest go into "+N more".
const SHOWN = 6;

const t = (key: string, values: Record<string, unknown> = {}): string => i18n.t(`source.${key}`, { ns: 'tooltips', defaultValue: key, ...values });

// The sources that list what else they give, under one key per boss, zone drop, quest, vendor or faction. A world drop,
// a craft and PvP list nothing.
const sourceKey = ({ source }: ItemSource): string | undefined => {
	switch (source.oneofKind) {
		case 'drop': {
			const { npcId, zoneId, otherName } = source.drop;
			if (npcId) return `npc:${npcId}`;
			return zoneId ? `zone:${zoneId}:${otherName}` : undefined;
		}
		case 'quest':
			return `quest:${source.quest.id}`;
		case 'soldBy':
			return `vendor:${source.soldBy.npcId}`;
		case 'rep':
			return `rep:${source.rep.repFactionId}`;
		default:
			return undefined;
	}
};

// Every item by the keys of its sources, built once per database.
const indexes = new WeakMap<SourceDatabase, Map<string, Array<Item>>>();
const itemsBySource = (db: SourceDatabase): Map<string, Array<Item>> => {
	let index = indexes.get(db);
	if (index) return index;
	index = new Map();
	for (const item of db.getAllItems()) {
		for (const key of new Set(item.sources.map(sourceKey))) {
			if (!key) continue;
			const list = index.get(key) ?? [];
			list.push(item);
			index.set(key, list);
		}
	}
	indexes.set(db, index);
	return index;
};

const factionTags = (faction: Faction): Array<string> => (faction === Faction.Alliance ? [t('alliance')] : faction === Faction.Horde ? [t('horde')] : []);

const zoneTags = (zone: UIZone | null, difficulty: DungeonDifficulty): Array<string> => [
	...(difficulty !== DungeonDifficulty.DifficultyUnknown ? [difficultyNames.get(difficulty) ?? ''] : []),
	...(zone?.areaTypes.map(translateAreaType) ?? []),
];

// The standing a faction's reward asks for, which the list shows where the others show the slot.
const repLevel = (item: Item, factionId: number) => {
	const entry = item.sources.find(({ source }) => source.oneofKind === 'rep' && source.rep.repFactionId === factionId);
	return entry?.source.oneofKind === 'rep' ? REP_LEVEL_NAMES[entry.source.rep.repLevel] : undefined;
};

// The source's items, the one it was shown for first, then by quality and item level.
const itemLines = (heading: string, items: ReadonlyArray<Item>, itemId: number, right: (item: Item) => string | undefined): Array<GameTooltipLine> => {
	const sorted = [...items].sort(
		(a, b) => Number(b.id === itemId) - Number(a.id === itemId) || b.quality - a.quality || b.ilvl - a.ilvl || a.name.localeCompare(b.name),
	);
	return [
		{ left: t(heading, { count: items.length }), tone: 'gold', spaced: 'gap' },
		...sorted.slice(0, SHOWN).map((item): GameTooltipLine => ({
			segments: [{ text: item.name, className: itemQualityClassName(item.quality) }],
			right: right(item),
			tone: 'grey',
			highlight: item.id === itemId,
		})),
		...(sorted.length > SHOWN ? [{ left: t('more', { count: sorted.length - SHOWN }), tone: 'grey' as const }] : []),
	];
};

// A vendor or a trainer: its name, what it does and where, and its side.
const npcParts = (
	role: 'vendor' | 'trainer',
	{ npcName, zoneId, faction }: { npcName: string; zoneId: number; faction: Faction },
	db: SourceDatabase,
	lines: Array<GameTooltipLine>,
): SourceTooltipParts => ({ name: npcName, subline: joined([t(role), zoneId ? db.getZone(zoneId)?.name : undefined]), tags: factionTags(faction), lines });

/** What a link to an item's source shows: the boss, zone, quest, vendor, faction, craft or trainer, and the other items it gives. */
export const sourceTooltip = ({ source: entry, itemId, db, recipeSkill }: SourceTooltipInput): SourceTooltipParts | undefined => {
	const key = sourceKey(entry);
	const listed = (key && itemsBySource(db).get(key)) || [];
	const { source } = entry;
	switch (source.oneofKind) {
		case 'drop': {
			const { npcId, zoneId, otherName, difficulty } = source.drop;
			if (!zoneId) return { name: otherName, subline: t('any_zone'), tags: [], lines: [] };
			const place = db.getZone(zoneId);
			const tags = zoneTags(place, difficulty);
			const lines = itemLines('drops', listed, itemId, itemSlotName);
			if (npcId) return { name: db.getNpc(npcId)?.name ?? place?.name ?? '', subline: place?.name, tags, lines };
			return { name: place?.name ?? '', subline: otherName || undefined, tags, lines };
		}
		case 'quest': {
			const { name, faction, zoneId } = source.quest;
			const place = zoneId > 0 ? db.getZone(zoneId)?.name : undefined;
			return {
				name,
				subline: joined([t('quest'), place]),
				tags: factionTags(faction),
				lines: itemLines('rewards', listed, itemId, itemSlotName),
			};
		}
		case 'soldBy':
			return npcParts('vendor', source.soldBy, db, itemLines('sells', listed, itemId, itemSlotName));
		case 'trainer':
			return npcParts('trainer', source.trainer, db, []);
		case 'rep': {
			const { repFactionId, factionId } = source.rep;
			return {
				name: db.getRepFaction(repFactionId)?.name ?? '',
				subline: t('reputation'),
				tags: factionTags(factionId),
				lines: itemLines('rewards', listed, itemId, item => repLevel(item, repFactionId)),
			};
		}
		case 'crafted': {
			const skill = professionNames.get(source.crafted.profession) ?? '';
			const rank = recipeSkill(source.crafted.spellId)?.r;
			return { name: skill, subline: rank ? i18n.t('requires_skill', { ns: 'tooltips', skill, rank }) : undefined, tags: [], lines: [] };
		}
		default:
			return undefined;
	}
};
