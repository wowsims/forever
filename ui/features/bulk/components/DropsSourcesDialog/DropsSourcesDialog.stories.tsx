import type { Meta, StoryObj } from '@storybook/react-vite';
import { BLACKROCK_SPIRE, DRAKKISATH, dropsAllSourcesTreeFixture, REND, RIVENDARE, STRATHOLME } from '@testing/storybook/fixtures/bulk-drops';
import { fn } from 'storybook/test';

import { DropsSourcesDialogView } from './DropsSourcesDialog';

const meta = {
	title: 'Features/Bulk/DropsSourcesDialog',
	component: DropsSourcesDialogView,
	tags: ['autodocs'],
	args: {
		open: true,
		onOpenChange: fn(),
		tree: dropsAllSourcesTreeFixture(),
		ticked: new Set([
			`drop:${BLACKROCK_SPIRE}:${REND}`,
			`drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`,
			`drop:${STRATHOLME}:${RIVENDARE}`,
			'drop:0:other:World Drop',
		]),
		onTick: fn(),
	},
	argTypes: { tree: { control: false }, ticked: { control: false } },
} satisfies Meta<typeof DropsSourcesDialogView>;

export default meta;
type Story = StoryObj<typeof meta>;

// Dungeons open, with both dungeons part ticked.
export const Default: Story = {};

// Opened from Blackrock Spire's chip: its tile starts with its bosses folded out, and its box has focus.
export const FromChip: Story = { args: { target: `drop:${BLACKROCK_SPIRE}` } };

export const NothingTicked: Story = { args: { ticked: new Set() } };

// A phone's width: the dialog fills the screen and the tiles stack in one column.
export const Phone: Story = { globals: { viewport: { value: 'mobile1', isRotated: false } } };

export const NoSources: Story = { args: { tree: [] } };
