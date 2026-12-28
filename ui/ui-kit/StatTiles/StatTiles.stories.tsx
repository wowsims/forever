import type { Meta, StoryObj } from '@storybook/react-vite';

import { StatTiles } from './StatTiles';

const meta = {
	title: 'Kit/StatTiles',
	component: StatTiles,
	tags: ['autodocs'],
	args: {
		items: [
			{ value: '3:00', label: '± 5 s' },
			{ value: '20%', label: 'Below 20%' },
			{ value: '35%', label: 'Below 35%' },
			{ value: '2', label: 'Targets' },
		],
	},
	argTypes: { items: { control: false } },
	render: args => (
		<div className="w-md">
			<StatTiles {...args} />
		</div>
	),
} satisfies Meta<typeof StatTiles>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Four: Story = {};

export const Two: Story = {
	args: {
		items: [
			{ value: '12', label: 'Combinations' },
			{ value: '120,000', label: 'Iterations' },
		],
	},
};

/** Past six tiles the rest wrap onto a second row. */
export const Eight: Story = {
	args: { items: Array.from({ length: 8 }, (_, index) => ({ value: String(index + 1), label: `Tile ${index + 1}` })) },
};
