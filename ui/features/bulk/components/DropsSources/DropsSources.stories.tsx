import type { Meta, StoryObj } from '@storybook/react-vite';
import {
	BLACKROCK_SPIRE,
	DRAKKISATH,
	dropsQuickPicksFixture,
	dropsTreeFixture,
	MOLTEN_CORE,
	RAGNAROS,
	REND,
	RIVENDARE,
	STRATHOLME,
} from '@testing/storybook/fixtures/bulk-drops';
import { fn } from 'storybook/test';

import { DropsSourcesView } from './DropsSources';

const meta = {
	title: 'Features/Bulk/DropsSources',
	component: DropsSourcesView,
	tags: ['autodocs'],
	args: {
		tree: dropsTreeFixture(),
		ticked: new Set<string>(),
		onTick: fn(),
		quickPicks: dropsQuickPicksFixture(),
		onQuickPick: fn(),
		onBrowse: fn(),
		items: 0,
		searchRef: { current: null },
	},
	argTypes: { tree: { control: false }, ticked: { control: false }, searchRef: { control: false } },
	decorators: [
		Story => (
			<div className="w-full max-w-96">
				<Story />
			</div>
		),
	],
} satisfies Meta<typeof DropsSourcesView>;

export default meta;
type Story = StoryObj<typeof meta>;

// Nothing picked: the line under the search points at the ways to pick.
export const Default: Story = {};

// Two of the three Blackrock Spire bosses, one of the two Stratholme bosses and the only raid boss: each dungeon as one
// chip with its count, and Raids as one chip. The header counts the six items they hold.
export const Picked: Story = {
	args: {
		ticked: new Set([
			`drop:${BLACKROCK_SPIRE}:${REND}`,
			`drop:${BLACKROCK_SPIRE}:${DRAKKISATH}`,
			`drop:${STRATHOLME}:${RIVENDARE}`,
			`drop:${MOLTEN_CORE}:${RAGNAROS}`,
		]),
		items: 6,
	},
};

export const Empty: Story = { args: { tree: [], quickPicks: [] } };
