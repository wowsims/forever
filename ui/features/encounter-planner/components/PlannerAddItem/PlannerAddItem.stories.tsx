import type { Meta, StoryObj } from '@storybook/react-vite';
import { Menu } from '@ui-kit/Menu';
import { fn } from 'storybook/test';

import { PlannerAddItem } from './PlannerAddItem';

const meta = {
	title: 'Features/EncounterPlanner/PlannerAddItem',
	component: PlannerAddItem,
	tags: ['autodocs'],
	args: { kind: 'wave', label: 'Wave', onClick: fn() },
	decorators: [
		Story => (
			<Menu surface="menu" trigger="Add" open>
				<Story />
			</Menu>
		),
	],
} satisfies Meta<typeof PlannerAddItem>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Wave: Story = {};

export const Downtime: Story = { args: { kind: 'downtime', label: 'Downtime' } };

export const Target: Story = { args: { kind: 'target', label: 'Target' } };
