import type { Meta, StoryObj } from '@storybook/react-vite';

import { ScoreBar } from './ScoreBar';

const meta = {
	title: 'Features/Components/ScoreBar',
	component: ScoreBar,
	tags: ['autodocs'],
	args: {
		points: [
			{ key: 'dps', points: 1.4 },
			{ key: 'tps', points: 9.6 },
			{ key: 'dtps', points: -2.3 },
			{ key: 'tmi', points: -3 },
		],
	},
	decorators: [
		Story => (
			<div className="w-64">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof ScoreBar>;

export default meta;
type Story = StoryObj<typeof meta>;

/** More damage and threat at the cost of more damage taken. */
export const Trade: Story = {};

/** Every metric gains, so there is no loss to draw. */
export const Gain: Story = {
	args: {
		points: [
			{ key: 'tps', points: 5 },
			{ key: 'dtps', points: 4 },
		],
	},
};

/** Nothing changed. */
export const Level: Story = { args: { points: [] } };
