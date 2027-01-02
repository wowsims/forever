import type { Meta, StoryObj } from '@storybook/react-vite';
import { airPhase, apart, casting, weave } from '@testing/storybook/fixtures/movement';

import { MovementView } from './Movement';

const meta = {
	title: 'Features/Results/Movement/Movement',
	component: MovementView,
	tags: ['autodocs'],
	args: { run: weave, targetName: 'Target 1', active: true },
	argTypes: { run: { control: false } },
} satisfies Meta<typeof MovementView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Weave: Story = {};

export const NoWalks: Story = { args: { run: null } };

export const Casting: Story = { args: { run: casting } };

// Opens at 24 s, with the whelps half way in and Onyxia down.
export const Adds: Story = { args: { run: { ...airPhase, start: 24 }, targetName: 'Onyxia' } };

export const EnemiesApart: Story = { args: { run: apart, targetName: 'Boss' } };
