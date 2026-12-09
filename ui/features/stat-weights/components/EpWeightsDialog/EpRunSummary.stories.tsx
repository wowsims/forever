import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';

import { EpRunSummary } from './EpRunSummary';

const TANK_RUN = {
	iterations: 573900,
	seconds: 44,
	target: { ci: '0.10', targeted: ['DPS', 'TPS'], notTargeted: ['DTPS', 'TMI', 'Chance of Death'] },
	setupChanged: false,
};

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpRunSummary',
	component: EpRunSummary,
	tags: ['autodocs'],
	args: {
		calculate: { label: 'Calculate · DPS and TPS to ±0.10', disabled: false, onClick: fn() },
	},
} satisfies Meta<typeof EpRunSummary>;

export default meta;
type Story = StoryObj<typeof meta>;

export const BeforeARun: Story = {};

/** A tank's Target ± run, which aims DPS and TPS at the target and no other metric. */
export const AfterATargetRun: Story = {
	args: { lastRun: TANK_RUN },
};

export const AfterAFixedRun: Story = {
	args: {
		lastRun: { iterations: 5000, seconds: 3, setupChanged: false },
		calculate: { label: 'Calculate · 5,000 iterations', disabled: false, onClick: fn() },
	},
};

export const SetupChanged: Story = {
	args: { lastRun: { ...TANK_RUN, setupChanged: true } },
};

export const Running: Story = {
	args: { lastRun: TANK_RUN, calculate: { label: 'Calculate · DPS and TPS to ±0.10', disabled: true, onClick: fn() } },
};
