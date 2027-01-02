import type { Meta, StoryObj } from '@storybook/react-vite';

import { ScorePoints } from './ScorePoints';

const meta = {
	title: 'Features/Components/ScorePoints',
	component: ScorePoints,
	tags: ['autodocs'],
	args: { points: 9.2, scale: 9.2 },
	decorators: [
		Story => (
			<div className="w-14 text-xs">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof ScorePoints>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The largest of its row fills the cell. */
export const Gain: Story = {};

/** A third as much, taken away. */
export const Loss: Story = { args: { points: -3.1 } };

export const NoChange: Story = { args: { points: 0 } };

/** Outdated results. */
export const NoColor: Story = { args: { noColor: true } };
