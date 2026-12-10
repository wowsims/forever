import { BulkEncounterRef } from '@generated/proto/ui';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { bulkRunEncounterProps } from '@testing/storybook/fixtures/bulk-builds';
import { expect, within } from 'storybook/test';

import { BulkRunEncounterView } from './BulkRunEncounter';

const defaults = bulkRunEncounterProps();

const meta = {
	title: 'Features/Bulk/BulkRunEncounter',
	component: BulkRunEncounterView,
	tags: ['autodocs'],
	args: defaults,
	argTypes: {
		options: { control: false },
		picked: { control: false },
	},
	decorators: [
		Story => (
			<div className="w-80">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof BulkRunEncounterView>;

export default meta;
type Story = StoryObj<typeof meta>;

// Current encounter is picked: the batch uses the Encounter tab.
export const Current: Story = {};

export const Picked: Story = {
	args: { picked: BulkEncounterRef.create({ name: 'Patchwerk', preset: true }), summary: '5:00 ±30s · 1 target' },
	play: async ({ canvasElement }) => {
		await expect(within(canvasElement).getByRole('combobox').textContent).toBe('Patchwerk');
	},
};

export const CurrentOnly: Story = { args: { options: defaults.options.slice(0, 1) } };
