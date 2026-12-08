import { HandType, ItemType, MobType, ScalingItemProperties, Target } from '@generated/proto/common';
import { DungeonDifficulty, UIDatabase, type UIItemSource } from '@generated/proto/ui';
import { ActionId } from '@sim/proto/action_id';
import { Database } from '@sim/proto/database';
import { sourceTooltipAnchor, tooltipIconData, tooltipPlayer } from '@sim/proto/tooltips';
import { makeUIItem } from '@testing/storybook/fixtures/protos';
import { render, screen } from '@testing-library/react';
import { beforeAll, describe, expect, it, vi } from 'vitest';

import { anchorTarget, AnchorTooltip, type TooltipSurroundings } from './AnchorTooltip';

const FIREBALL = 133;
const DESTINY = 647;
const SEAL_OF_THE_DAWN = 13209;
const BALNAZZAR = 10558;
const STRATHOLME = 2017;

const DROP: UIItemSource = {
	source: { oneofKind: 'drop', drop: { npcId: BALNAZZAR, zoneId: STRATHOLME, otherName: '', difficulty: DungeonDifficulty.DifficultyDungeon, category: '' } },
};

const DATABASE = UIDatabase.create({
	items: [
		makeUIItem({
			id: DESTINY,
			name: 'Destiny',
			icon: 'inv_sword_23',
			handType: HandType.HandTypeTwoHand,
			sources: [DROP],
			scalingOptions: { 0: ScalingItemProperties.create({ ilvl: 57, weaponDamageMin: 112, weaponDamageMax: 168 }) },
		}),
		makeUIItem({
			id: SEAL_OF_THE_DAWN,
			name: 'Seal of the Dawn',
			icon: '',
			type: ItemType.ItemTypeTrinket,
			mobTypes: [MobType.MobTypeUndead, MobType.MobTypeDemon],
			scalingOptions: { 0: ScalingItemProperties.create({ ilvl: 63 }) },
		}),
	],
	npcs: [{ id: BALNAZZAR, name: 'Balnazzar', zoneId: STRATHOLME }],
	zones: [{ id: STRATHOLME, name: 'Stratholme' }],
});

// Fireball's range as the game files write it: 35 yards, and 3 or 6 more with points in Flame Throwing.
const TOOLTIPS = {
	spells: {
		[FIREBALL]: {
			n: 'Fireball',
			r: 'Rank 1',
			h: [['30 Mana', [{ n: { fx: { b: 35, m: [{ t: 11100, v: [3, 6], f: true }] } }, p: 2, t: true }, ' yd range']]],
			d: ['Hurls a fiery ball.'],
		},
	},
	items: {},
	sets: {},
};

const anchor = (attributes: Record<string, string>) => {
	const element = document.createElement('a');
	Object.entries(attributes).forEach(([name, value]) => element.setAttribute(name, value));
	return element;
};

// The game files' values alone: no player, no talents, no gear and no targets.
const SURROUNDINGS: TooltipSurroundings = {
	reader: tooltipPlayer(undefined, undefined, new Map()),
	talents: new Map(),
	worn: new Set(),
	encounter: { targets: [], areaTypes: [] },
};

const renderStatic = (element: Element) => render(<AnchorTooltip target={anchorTarget(element)!} surroundings={SURROUNDINGS} />);

// No sim host and no mocked sim module: the tooltip runs on the tooltip files and the database alone.
describe('AnchorTooltip without the sim', () => {
	beforeAll(async () => {
		vi.stubGlobal('fetch', async (url: string) => ({
			ok: true,
			json: async () => (url.endsWith('/tooltips.json') ? TOOLTIPS : url.endsWith('/db.json') ? UIDatabase.toJson(DATABASE) : []),
		}));
		// Fireball's icon waits for the first tooltip file.
		await Promise.all([Database.get(), tooltipIconData('spell', FIREBALL)]);
	});

	it('shows a spell link at the game files’ values, with no mode switch', () => {
		renderStatic(anchor({ href: ActionId.makeSpellUrl(FIREBALL) }));
		const tooltip = screen.getByTestId('spell-tooltip');
		expect(tooltip.textContent).toContain('Fireball');
		expect(tooltip.textContent).toContain('35 yd range');
		expect(screen.queryByTestId('tooltip-mode-switch')).toBeNull();
	});

	it('shows an item link from the database, with no mode switch', () => {
		renderStatic(anchor({ href: ActionId.makeItemUrl(DESTINY) }));
		expect(screen.getByTestId('item-tooltip').textContent).toContain('Destiny');
		expect(screen.queryByTestId('tooltip-mode-switch')).toBeNull();
	});

	it("shows an item's own icon, and the picture of its empty slot when neither file names one", () => {
		const iconOf = (itemId: number) => {
			const { container, unmount } = renderStatic(anchor({ href: ActionId.makeItemUrl(itemId) }));
			const icon = (container.querySelector('[data-testid="game-tooltip-icon"]') as HTMLElement | null)?.style.backgroundImage;
			unmount();
			return icon;
		};

		expect(iconOf(DESTINY)).toContain('inv_sword_23');
		expect(iconOf(SEAL_OF_THE_DAWN)).toContain('/item_slots/trinket.jpg');
	});

	it("matches the versus chips an item names against the encounter's targets", () => {
		const seal = anchorTarget(anchor({ href: ActionId.makeItemUrl(SEAL_OF_THE_DAWN) }))!;
		const encounter = { targets: [Target.create({ mobType: MobType.MobTypeUndead })], areaTypes: [] };
		render(<AnchorTooltip target={seal} surroundings={{ ...SURROUNDINGS, encounter }} />);
		expect(screen.getAllByTestId('versus-tag').map(tag => tag.dataset.state)).toEqual(['on', 'off']);
	});

	it('shows the boss and zone of a source link', () => {
		renderStatic(anchor(sourceTooltipAnchor(DROP, DESTINY)));
		const tooltip = screen.getByTestId('source-tooltip');
		expect(tooltip.textContent).toContain('Balnazzar');
		expect(tooltip.textContent).toContain('Stratholme');
	});
});
