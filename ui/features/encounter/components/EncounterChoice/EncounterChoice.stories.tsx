import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, fn, within } from 'storybook/test';

import { EncounterChoice } from './EncounterChoice';

const meta = {
	title: 'Features/Encounter/EncounterChoice',
	component: EncounterChoice<string>,
	tags: ['autodocs'],
	args: {
		id: 'encounter-choice',
		label: 'Encounter',
		labelTooltip: 'The encounter the sim runs.',
		options: [
			{ value: 'patchwerk', label: 'Patchwerk' },
			{ value: 'council', label: 'Council' },
		],
		value: 'patchwerk',
		summary: '3:00 ±5s · 1 target',
		onChange: fn(),
	},
	argTypes: { options: { control: false } },
	decorators: [
		Story => (
			<div className="w-80">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof EncounterChoice<string>>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Picked: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole('combobox').textContent).toBe('Patchwerk');
	},
};

export const LongName: Story = {
	args: { options: [{ value: 'long', label: 'Patchwerk, three targets, long fight with every add up' }], value: 'long' },
};
