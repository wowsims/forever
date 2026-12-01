import type { Meta, StoryObj } from '@storybook/react-vite';

import { EpStatProgress } from './EpStatProgress';

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpStatProgress',
	component: EpStatProgress,
	tags: ['autodocs'],
	args: {
		target: 0.05,
		rows: [
			{ name: 'Strength', epCi: 0.03, done: true },
			{ name: 'Agility', epCi: 0.04, done: true },
			{ name: 'Hit', epCi: 1.28, done: false },
			{ name: 'Crit', epCi: 0.41, done: false },
			{ name: 'Haste', epCi: 0.22, done: false },
		],
	},
	decorators: [
		Story => (
			<div className="w-96 bg-surface p-4">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof EpStatProgress>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Running: Story = {};

/** Before the first round is stepped no stat has a ±. */
export const BeforeTheFirstRound: Story = {
	args: { rows: ['Strength', 'Agility', 'Hit', 'Crit', 'Haste'].map(name => ({ name, epCi: 0, done: false })) },
};

/** A fixed count names no stat, and the list is not there. */
export const FixedCount: Story = { args: { rows: [], target: 0 } };
