import type { Meta, StoryObj } from '@storybook/react-vite';
import { airPhase } from '@testing/storybook/fixtures/movement';
import { cssVars } from '@ui-kit/utils/css';

import { PlannerPreview } from './PlannerPreview';

// The planner's timeline gives the marker its places: the EncounterPlanner's Preview story shows it with one.
const meta = {
	title: 'Features/EncounterPlanner/PlannerPreview',
	component: PlannerPreview,
	tags: ['autodocs'],
	args: { preview: { movement: { run: airPhase, targetName: 'Onyxia' } }, ruler: null, rulerTrack: null, rows: null, pixelsPerSecond: () => 10 },
	argTypes: { preview: { control: false } },
	decorators: [
		Story => (
			<div className="flex h-84 flex-col" style={cssVars({ '--label-w': '12rem' })}>
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof PlannerPreview>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OneFight: Story = {};

export const FirstFightRunning: Story = { args: { preview: { movement: null } } };

export const NobodyWalks: Story = { args: { preview: { movement: { run: null, targetName: 'Onyxia' } } } };

// The last fight stays under the error.
export const Failed: Story = { args: { preview: { ...meta.args.preview, error: 'No DB data for enchant' } } };
