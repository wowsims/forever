import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';

import { PlannerPanelHead } from './PlannerPanelHead';

const meta = {
	title: 'Features/EncounterPlanner/PlannerPanelHead',
	component: PlannerPanelHead,
	tags: ['autodocs'],
	args: { kind: 'wave', name: 'Lair Guards', onRemove: fn() },
} satisfies Meta<typeof PlannerPanelHead>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Wave: Story = {};

export const Downtime: Story = { args: { kind: 'downtime', name: 'Air phase' } };

// The planner never removes the first target.
export const FirstTarget: Story = { args: { kind: 'target', name: 'Onyxia', onRemove: undefined } };
