import { setSingleScore } from '@sim/settings/bulk_settings';
import { Sim } from '@sim/sim';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { makePrecisionPlayer, makePrecisionSim } from '@testing/sim/precision_sim';
import { withSimHost } from '@testing/storybook/fixtures/models';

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

const hostOf = (settings: Parameters<typeof makePrecisionSim>[0], { tank = false, score = false } = {}) => {
	const sim = makePrecisionSim(settings);
	const player = makePrecisionPlayer(sim, tank);
	if (score) setSingleScore(player, true);
	return withSimHost({ sim, player });
};

export const Target: Story = {
	decorators: [hostOf({ precisionMode: 'target', target: 0.2, maxIterationMultiplier: 0 })],
};

export const TargetWithMax: Story = {
	decorators: [hostOf({ precisionMode: 'target', target: 0.1, maxIterationMultiplier: 50 })],
};

export const Iterations: Story = {
	decorators: [hostOf({ precisionMode: 'iterations', iterations: Sim.DEFAULT_ITERATIONS })],
};

/** A tank can turn a Score on, which the target then follows in place of TPS. */
export const Tank: Story = { decorators: [hostOf({ precisionMode: 'target', target: 0.1, maxIterationMultiplier: 0 }, { tank: true })] };

/** The Score is on, with its mix. */
export const TankScore: Story = { decorators: [hostOf({ precisionMode: 'target', target: 0.1, maxIterationMultiplier: 0 }, { tank: true, score: true })] };
