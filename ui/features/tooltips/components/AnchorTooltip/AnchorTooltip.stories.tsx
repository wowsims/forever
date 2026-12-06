import { DungeonDifficulty } from '@generated/proto/ui';
import { ActionId } from '@sim/proto/action_id';
import { Database } from '@sim/proto/database';
import { tooltipIconData, tooltipPlayer } from '@sim/proto/tooltips';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makeUIEnchant } from '@testing/storybook/fixtures/protos';
import { expect, within } from 'storybook/test';

import { AnchorTooltip, type TooltipSurroundings } from './AnchorTooltip';

const CRUSADER = makeUIEnchant();

// The game files' values alone: no player, no talents, no gear and no targets.
const SURROUNDINGS: TooltipSurroundings = {
	reader: tooltipPlayer(undefined, undefined, new Map()),
	talents: new Map(),
	worn: new Set(),
	encounter: { targets: [], areaTypes: [] },
};

// The real tooltip files and database; the story test answers both with empty files, where every tooltip is empty.
// Fireball's icon waits for the first tooltip file.
const loadTooltipData = async () => {
	await Promise.all([Database.get(), tooltipIconData('spell', 133)]);
	return {};
};

const meta = {
	title: 'Features/Tooltips/AnchorTooltip',
	component: AnchorTooltip,
	tags: ['autodocs'],
	args: {
		target: { kind: 'spell', spellId: 133, buff: false, talent: false, pageUrl: ActionId.makeSpellUrl(133) },
		surroundings: SURROUNDINGS,
	},
	argTypes: { target: { control: false }, surroundings: { control: false } },
	loaders: [loadTooltipData],
	decorators: [
		Story => (
			<div className="inline-block w-96">
				<Story />
			</div>
		),
	],
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).queryByTestId('tooltip-mode-switch')).toBeNull();
	},
} satisfies Meta<typeof AnchorTooltip>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Spell: Story = {};

export const Talent: Story = {
	args: { target: { kind: 'spell', spellId: 12797, buff: false, talent: true, pageUrl: ActionId.makeSpellUrl(12797) } },
};

export const Item: Story = {
	args: { target: { kind: 'item', itemId: 19019, randomSuffix: 0, enchant: CRUSADER.effectId } },
};

export const Enchant: Story = {
	args: { target: { kind: 'enchant', effectId: CRUSADER.effectId, spellId: CRUSADER.spellId, itemId: CRUSADER.itemId } },
};

export const Source: Story = {
	args: {
		target: {
			kind: 'source',
			source: {
				source: {
					oneofKind: 'drop',
					drop: { npcId: 10558, zoneId: 2017, otherName: '', difficulty: DungeonDifficulty.DifficultyDungeon, category: '' },
				},
			},
			itemId: 647,
			pageUrl: ActionId.makeNpcUrl(10558),
		},
	},
};
