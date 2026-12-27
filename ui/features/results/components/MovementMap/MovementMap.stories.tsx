import type { Meta, StoryObj } from '@storybook/react-vite';
import { airPhase, apart, casting, weave } from '@testing/storybook/fixtures/movement';

import { MovementMap } from './MovementMap';

const meta = {
	title: 'Features/Results/Movement/MovementMap',
	component: MovementMap,
	tags: ['autodocs'],
	args: { run: airPhase, time: 24, targetName: 'Onyxia', className: 'h-84' },
	argTypes: { run: { control: false }, time: { control: { type: 'range', min: 0, max: 60, step: 0.1 } } },
} satisfies Meta<typeof MovementMap>;

export default meta;
type Story = StoryObj<typeof meta>;

// The whelps are half way in and Onyxia is down.
export const Adds: Story = {};

export const SelectedWave: Story = { args: { selectedWave: 0 } };

export const EnemiesApart: Story = { args: { run: apart, time: 21.5 } };

// No enemy has a place of its own, so all stand on one spot.
export const Weave: Story = { args: { run: weave, time: 3 } };

export const Casting: Story = { args: { run: casting, time: -1 } };
