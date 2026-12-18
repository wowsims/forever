import type { Meta, StoryObj } from '@storybook/react-vite';
import { expect, fn, within } from 'storybook/test';

import { SimEncounterPickerView } from './SimEncounterPicker';

const ENTRIES = [
	{ name: 'Patchwerk', preset: true },
	{ name: 'Two adds', preset: false, myEncounter: true },
	{ name: 'Council', preset: false },
];

const meta = {
	title: 'Features/Encounter/SimEncounterPicker',
	component: SimEncounterPickerView,
	tags: ['autodocs'],
	args: { entries: ENTRIES, picked: 0, summary: '3:00 ±5s · 1 target', onPick: fn() },
	argTypes: { entries: { control: false } },
	decorators: [
		Story => (
			<div className="w-80">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof SimEncounterPickerView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Picked: Story = {
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole('combobox').textContent).toBe('Patchwerk');
	},
};

// The live encounter matches none of them: it was edited in the Settings tab.
export const Custom: Story = { args: { picked: -1 } };

// A loaded entry of My encounters, edited since it was stored.
export const Edited: Story = { args: { picked: 1, shown: 'Two adds (edited)' } };

export const LongName: Story = { args: { entries: [{ name: 'Patchwerk, three targets, long fight with every add up', preset: true }], picked: 0 } };

export const NoneSaved: Story = { args: { entries: [], picked: -1 } };
