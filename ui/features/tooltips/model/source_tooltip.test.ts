import { AreaType, Faction, ItemQuality, Profession } from '@generated/proto/common';
import { DungeonDifficulty, RepLevel, UIItem as Item, type UIItemSource as ItemSource } from '@generated/proto/ui';
import { describe, expect, it } from 'vitest';

import { type SourceDatabase, sourceTooltip } from './source_tooltip';

const drop = (npcId: number, zoneId: number, otherName = '', difficulty = DungeonDifficulty.DifficultyDungeon): ItemSource => ({
	source: { oneofKind: 'drop', drop: { npcId, zoneId, otherName, difficulty, category: '' } },
});
const quest = (id: number, zoneId: number, faction = Faction.Unknown): ItemSource => ({
	source: { oneofKind: 'quest', quest: { id, name: 'The Fury Runs Deep', faction, zoneId } },
});
const rep = (repLevel: RepLevel): ItemSource => ({ source: { oneofKind: 'rep', rep: { repFactionId: 509, repLevel, factionId: Faction.Alliance } } });

const item = (id: number, sources: Array<ItemSource>, quality = ItemQuality.ItemQualityRare) =>
	Item.create({ id, name: `Item ${id}`, quality, ilvl: 60, sources });

const db = (items: Array<Item>): SourceDatabase =>
	({
		getAllItems: () => items,
		getZone: (id: number) =>
			id === 1584 ? { id, name: 'Blackrock Depths', expansion: 0, areaTypes: [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic] } : null,
		getNpc: (id: number) => (id === 9019 ? { id, name: 'Emperor Dagran Thaurissan', zoneId: 1584 } : null),
		getRepFaction: (id: number) => (id === 509 ? { id, name: 'The League of Arathor' } : null),
	}) as unknown as SourceDatabase;

const names = (parts: ReturnType<typeof sourceTooltip>) => parts!.lines.flatMap(line => line.segments?.map(segment => segment.text) ?? []);

describe('sourceTooltip', () => {
	it("shows a boss's place, its tags and its drops, the shown item first and lit, six rows and the rest counted", () => {
		const items = Array.from({ length: 8 }, (_unused, at) =>
			item(at + 1, [drop(9019, 1584)], at === 4 ? ItemQuality.ItemQualityEpic : ItemQuality.ItemQualityRare),
		);
		const parts = sourceTooltip({ source: drop(9019, 1584), itemId: 7, recipeSkill: () => undefined, db: db(items) })!;

		expect(parts.name).toBe('Emperor Dagran Thaurissan');
		expect(parts.subline).toBe('Blackrock Depths');
		expect(parts.tags).toHaveLength(3);
		expect(names(parts)).toEqual(['Item 7', 'Item 5', 'Item 1', 'Item 2', 'Item 3', 'Item 4']);
		expect(parts.lines.filter(line => line.highlight).map(line => line.segments?.[0].text)).toEqual(['Item 7']);
		expect(parts.lines.at(-1)?.left).toMatch(/more/);
	});

	it('lists what drops in a zone under the same name only, and an item with two such sources once', () => {
		const trash = drop(0, 1584, 'Trash');
		const items = [item(1, [trash, trash]), item(2, [drop(0, 1584, 'Multiple NPCs')]), item(3, [drop(9019, 1584)]), item(4, [trash])];
		const parts = sourceTooltip({ source: trash, itemId: 1, recipeSkill: () => undefined, db: db(items) })!;

		expect(parts.name).toBe('Blackrock Depths');
		expect(parts.subline).toBe('Trash');
		expect(names(parts)).toEqual(['Item 1', 'Item 4']);
	});

	it('names a trainer under its zone and side, with no list', () => {
		const trainer: ItemSource = {
			source: { oneofKind: 'trainer', trainer: { npcId: 7406, npcName: 'Oglethorpe Obnoticus', zoneId: 1584, faction: Faction.Horde, spellId: 13939 } },
		};
		const parts = sourceTooltip({ source: trainer, itemId: 0, recipeSkill: () => undefined, db: db([]) })!;

		expect(parts.name).toBe('Oglethorpe Obnoticus');
		expect(parts.subline).toBe('trainer · Blackrock Depths');
		expect(parts.tags).toEqual(['horde']);
		expect(parts.lines).toEqual([]);
	});

	it('names a world drop with no list', () => {
		const world = drop(0, 0, 'World Drop', DungeonDifficulty.DifficultyUnknown);
		const parts = sourceTooltip({ source: world, itemId: 1, recipeSkill: () => undefined, db: db([item(1, [world])]) })!;

		expect(parts.name).toBe('World Drop');
		expect(parts.tags).toEqual([]);
		expect(parts.lines).toEqual([]);
	});

	it("puts a quest's zone in the subline only when it is a zone, and its side in the tags", () => {
		const inZone = sourceTooltip({
			source: quest(378, 1584, Faction.Alliance),
			itemId: 1,
			recipeSkill: () => undefined,
			db: db([item(1, [quest(378, 1584)])]),
		})!;
		const sorted = sourceTooltip({ source: quest(378, -81), itemId: 1, recipeSkill: () => undefined, db: db([item(1, [quest(378, -81)])]) })!;

		expect(inZone.subline).toMatch(/· Blackrock Depths$/);
		expect(inZone.tags).toHaveLength(1);
		expect(sorted.subline).not.toContain('·');
		expect(sorted.tags).toEqual([]);
	});

	it('names a craft by its profession, with the skill the recipe asks for when the tooltip files give one', () => {
		const crafted: ItemSource = { source: { oneofKind: 'crafted', crafted: { profession: Profession.Blacksmithing, spellId: 2675 } } };
		const skills: Record<number, { n: string; r: number }> = { 2675: { n: 'Blacksmithing', r: 135 } };
		const ranked = sourceTooltip({ source: crafted, itemId: 1, recipeSkill: id => skills[id], db: db([]) })!;
		const unranked = sourceTooltip({ source: crafted, itemId: 1, recipeSkill: () => undefined, db: db([]) })!;

		expect(ranked.subline).toMatch(/requires_skill|135/);
		expect(ranked.lines).toEqual([]);
		expect(unranked.subline).toBeUndefined();
	});

	it("shows by each of a faction's rewards the standing it asks for", () => {
		const items = [item(1, [rep(RepLevel.RepLevelHonored)]), item(2, [rep(RepLevel.RepLevelExalted)])];
		const parts = sourceTooltip({ source: rep(RepLevel.RepLevelHonored), itemId: 1, recipeSkill: () => undefined, db: db(items) })!;
		const rights = parts.lines.filter(line => line.segments).map(line => line.right);

		expect(parts.name).toBe('The League of Arathor');
		expect(new Set(rights).size).toBe(2);
	});
});
