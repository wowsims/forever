import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect } from 'storybook/test';

import { GameIcon } from './GameIcon';

const meta = {
	title: 'Kit/GameIcon',
	component: GameIcon,
	tags: ['autodocs'],
	args: {
		iconUrl: 'https://wow.zamimg.com/images/wow/icons/large/ability_hunter_killcommand.jpg',
		href: 'https://www.wowhead.com/forever/spell=34026',
		label: 'Kill Command',
		className: 'h-6 w-6',
		testId: 'game-icon-story',
	},
	argTypes: {
		as: { control: 'select', options: ['a', 'div'] },
		tooltip: { control: 'object' },
		children: { control: false },
	},
} satisfies Meta<typeof GameIcon>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Anchor: Story = {};
export const AnchorWithTooltip: Story = {
	args: { tooltip: { 'data-tooltip-id': 'spell-tooltip', 'data-spell-tooltip': '34026' } },
	play: async ({ canvasElement }) => {
		const icon = canvasElement.querySelector('[data-testid="game-icon-story"]')!;
		await expect(icon.tagName).toBe('A');
		await expect(icon.getAttribute('data-spell-tooltip')).toBe('34026');
	},
};
export const Div: Story = { args: { as: 'div', href: undefined } };
export const DivWithTooltip: Story = {
	args: { as: 'div', href: undefined, tooltip: { 'data-tooltip-id': 'spell-tooltip', 'data-item-tooltip': '19019' } },
	play: async ({ canvasElement }) => {
		const icon = canvasElement.querySelector<HTMLElement>('[data-testid="game-icon-story"]')!;
		await expect(icon.tagName).toBe('DIV');
		await expect(icon.style.backgroundImage).toContain('ability_hunter_killcommand.jpg');
	},
};
