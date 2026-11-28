import { Sim } from '@sim/sim';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makePrecisionSim } from '@testing/sim/precision_sim';
import { expect, within } from 'storybook/test';

import { SimPrecisionPopover } from './SimPrecisionPopover';

const meta = {
	title: 'Features/Results/SimPrecisionPopover',
	component: SimPrecisionPopover,
	tags: ['autodocs'],
	decorators: [
		Story => (
			<div className="ui-popup-surface ui-popover inline-block">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof SimPrecisionPopover>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Target: Story = {
	args: { sim: makePrecisionSim({ precisionMode: 'target', targetErrorPct: 0.2, maxIterationMultiplier: 0 }) },
};

export const TargetWithMax: Story = {
	args: { sim: makePrecisionSim({ precisionMode: 'target', targetErrorPct: 0.1, maxIterationMultiplier: 50 }) },
};

export const Iterations: Story = {
	args: { sim: makePrecisionSim({ precisionMode: 'iterations', iterations: Sim.DEFAULT_ITERATIONS }) },
	play: async ({ canvasElement }) => {
		const presets = within(canvasElement).getAllByTestId('sim-precision-preset');
		await expect(presets.map(preset => preset.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
	},
};
