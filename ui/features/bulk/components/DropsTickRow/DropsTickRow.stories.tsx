import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';

import { DropsTickRow } from './DropsTickRow';

const meta = {
	title: 'Features/Bulk/DropsTickRow',
	component: DropsTickRow,
	tags: ['autodocs'],
	args: {
		label: 'Blackrock Spire',
		ticked: 4,
		total: 5,
		onTick: fn(),
		expanded: false,
		onClick: fn(),
	},
	decorators: [
		Story => (
			<div className="w-72">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsTickRow>;

export default meta;
type Story = StoryObj<typeof meta>;

// A picked parent on the items dialog's rail, with its ticked and listed counts.
export const Rail: Story = { args: { active: true } };

// A rail row by slot, which has no chevron, every item of it worn.
export const RailNothingToTick: Story = { args: { label: 'Hands', ticked: 0, total: 0, expanded: undefined } };
