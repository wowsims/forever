import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pill } from '@ui-kit/Pill';
import { fn } from 'storybook/test';

import { DropsTickRow } from './DropsTickRow';

const railCount = (ticked: number, total: number) => (
	<span className="shrink-0 tabular-nums">
		{ticked}/{total}
	</span>
);

const meta = {
	title: 'Features/Bulk/DropsTickRow',
	component: DropsTickRow,
	tags: ['autodocs'],
	args: {
		label: 'Blackrock Spire',
		state: 'mixed',
		onTick: fn(),
		count: (
			<Pill size="xs" count className="shrink-0">
				6
			</Pill>
		),
		expanded: false,
		onClick: fn(),
	},
	argTypes: { count: { control: false } },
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

// A Sources tree parent, part ticked and closed, with its item count.
export const Default: Story = {};

export const Open: Story = { args: { state: 'checked', expanded: true } };

// A picked parent on the items dialog's rail, with its ticked and listed counts.
export const Rail: Story = { args: { compact: true, active: true, count: railCount(4, 5) } };

// A rail row by slot, which has no chevron, every item of it worn.
export const RailNothingToTick: Story = {
	args: { label: 'Hands', compact: true, state: 'unchecked', disabled: true, expanded: undefined, count: railCount(0, 0) },
};
