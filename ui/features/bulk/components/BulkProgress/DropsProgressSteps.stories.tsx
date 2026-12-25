import type { Meta, StoryObj } from '@storybook/react-vite';

import { DropsProgressSteps } from './DropsProgressSteps';

const meta = {
	title: 'Features/Bulk/DropsProgressSteps',
	component: DropsProgressSteps,
	tags: ['autodocs'],
	args: { running: 0 },
	decorators: [
		Story => (
			<div className="w-full max-w-96">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsProgressSteps>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Comparing: Story = {};

export const CombinedGain: Story = { args: { running: 1 } };
