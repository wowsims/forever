import type { Meta, StoryObj } from '@storybook/react-vite';

import { SegmentBar } from './SegmentBar';

const meta = {
	title: 'Kit/SegmentBar',
	component: SegmentBar,
	tags: ['autodocs'],
	args: {
		label: 'All targets',
		segments: [
			{ left: 65, width: 15, tone: 'warning' },
			{ left: 80, width: 20, tone: 'danger' },
		],
		ticks: [
			{ left: 0, label: '0:00' },
			{ left: 33.33, label: '1:00' },
			{ left: 66.67, label: '2:00' },
			{ left: 100, label: '3:00' },
		],
		legend: [
			{ tone: 'warning', label: 'Below 35%' },
			{ tone: 'danger', label: 'Below 20%' },
		],
	},
	argTypes: { segments: { control: false }, ticks: { control: false }, legend: { control: false } },
	render: args => (
		<div className="w-md p-2">
			<SegmentBar {...args} />
		</div>
	),
} satisfies Meta<typeof SegmentBar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const NoLegend: Story = {
	args: {
		label: 'Phases',
		segments: [
			{ left: 10, width: 20, tone: 'warning' },
			{ left: 50, width: 10, tone: 'danger' },
		],
		legend: [],
	},
};

export const Empty: Story = {
	args: { segments: [], ticks: [{ left: 0, label: '0:00' }], legend: [] },
};
